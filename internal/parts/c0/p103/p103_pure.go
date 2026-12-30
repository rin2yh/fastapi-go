//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p102"
	"unsafe"
)

func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 47272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+98279, b)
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
	Fn393(m, aZ+47220, 4340, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 47272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+98279, b+32)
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
	Fn393(m, aK+47220, h, aK+1936)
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
	a7 = Fn529(m, l3, W, b+64, L, b+80, l2, s, a6+47272, L)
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
	a2 = Fn529(m, l3, W, b+64, H, b+80, l2, s, a1+47272, H)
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
	ak = Fn415(m, R)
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
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 54746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+98279, b)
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
	Fn393(m, aZ+54690, 4369, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 54746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+98279, b+32)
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
	Fn393(m, aK+54690, h, aK+1936)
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
	a7 = Fn529(m, l3, W, b+64, L, b+80, l2, s, a6+54746, L)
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
	a2 = Fn529(m, l3, W, b+64, H, b+80, l2, s, a1+54746, H)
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
	ak = Fn415(m, R)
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
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+98279, b)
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
	Fn393(m, aZ+43276, 4417, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 43324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+98279, b+32)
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
	Fn393(m, aK+43276, h, aK+1936)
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
	a7 = Fn529(m, l3, W, b+64, L, b+80, l2, s, a6+43324, L)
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
	a2 = Fn529(m, l3, W, b+64, H, b+80, l2, s, a1+43324, H)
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
	ak = Fn415(m, R)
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
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43916
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+98279, b)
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
	Fn393(m, aZ+43865, 5471, aZ+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 43916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+98279, b+32)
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
	Fn393(m, aK+43865, h, aK+1936)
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
	a7 = Fn529(m, l3, W, b+64, L, b+80, l2, s, a6+43916, L)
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
	a2 = Fn529(m, l3, W, b+64, H, b+80, l2, s, a1+43916, H)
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
	ak = Fn415(m, R)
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
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bC = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 90841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+98279, b)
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
	Fn941(m, a0+90821, 86, a0+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 90841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+98279, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[12])))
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
	a9 = Fn1073(m, l3, U, b+56, b+72, l2, s, a8+90841)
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
	a4 = Fn1073(m, l3, U, b+56, b+72, l2, s, a3+90841)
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
	Fn941(m, aQ+90821, f, aQ+825)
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
	Fn941(m, aJ+29305, p, aJ+825)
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
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
	if aq < 1 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bn != 28 {
		goto q
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[14]))) = as
	h = *(*int32)(unsafe.Add(a, uint32(ar+779428+as<<2)+1036))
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
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	n = Fn1082(m, br, bq+426, bs, i, bt, bu, bv)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[20])))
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
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bK = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[21])))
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
	a7 = Fn1757(m, l3, l1+l2<<2, b+40, t, b+32, t, F, a6+62569, t)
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
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23])))
	if ae < 1 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bf != 20 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+785300+ag<<2)+2088))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[24])))
	an = Fn1637(m, bj, b+44, -2147483648, 0)
	a = m.M
	if an != 0 {
		goto E
	}
	q = 452
	r = c
c:
	aU = m.G1
	Fn1639(m, aU+62489, q, aU+787)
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
	Fn1639(m, ab+62489, 436, ab+787)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 62569
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+98279, b)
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
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	ao = Fn1630(m, k+637776, 0, bk, c, bl, bm, bn)
	a = m.M
	if ao == 0 {
		q = 454
		r = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	l = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	n = Fn1630(m, l+637792, 0, bo, c, bp, bq, br)
	a = m.M
	if n == 0 {
		q = 477
		r = c
		goto c
	}
	o = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	j = Fn1630(m, o+637808, 0, bs, c, bt, bu, bv)
	a = m.M
	if j != 0 {
		goto H
	}
	B = 494
k:
	aP = m.G1
	Fn1639(m, aP+62489, B, aP+787)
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
	e = Fn1824(m, n, L, K)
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
	Fn1639(m, aO+62489, aL, aO+787)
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
	f = Fn1825(m, j, L, K)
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
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	by = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 76758
	bi = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ae = h + 5792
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
	ag = h + 24710
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, h+98279, b)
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
	Fn1639(m, a5+76745, 623, a5+787)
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
	Fn1639(m, aU+76745, 624, aU+787)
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
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[37])))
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
	j = Fn1637(m, o, ar, as, P)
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
	ai = Fn1646(m, K)
	a = m.M
	if ai == 0 {
		goto a
	}
	c = ai
	goto j
e:
	ac = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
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
	a9 = Fn1757(m, l3, l1+l2<<2, b+64, d, b+56, l2, E, a8+76758, 1)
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
	s = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+98279, b+32)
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
	w = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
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
	ae = h + 6863
	goto F
G:
	af = 1
	goto H
I:
	ag = h + 98896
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
	am = Fn1646(m, L)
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
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ba, a8+64609)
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
	Fn2290(m)
	a = m.M
	Fn1958(m, a3+62165, b, a3+1003)
	a = m.M
	u = H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	a4 = u
t:
	m.G0 = d + 16
	return a4
u:
	bb = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[38])))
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
	N = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[39])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[40])))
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
	X = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[41])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[38])))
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[42])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[43])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[43])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[44])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[45])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[39])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[46])))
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
func Fn2403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+98279, b)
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
	Fn1958(m, a4+56781, 963, a4+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 56815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+98279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[50])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 28 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+787972+as<<2)+uint32(_consts[52])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	p = Fn2282(m, bn, bm+1068, bo, c, bp, bq, br)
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
	bd = Fn2256(m, l3, Z, b+64, O, b+96, l2, l, bc+56815, O)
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
	a8 = Fn2256(m, l3, Z, b+64, H, b+96, l2, l, a7+56815, H)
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
	Fn1958(m, aE+56781, 963, aE+1003)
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
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 49560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+98279, b)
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
	Fn1958(m, a4+49526, 970, a4+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49560
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+98279, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[59])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bj != 48 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[59]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+787972+as<<2)+uint32(_consts[60])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	q = Fn2282(m, bn, bm+1069, bo, c, bp, bq, br)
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
	bd = Fn2256(m, l3, Z, b+64, P, b+96, l2, n, bc+49560, P)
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
	a8 = Fn2256(m, l3, Z, b+64, I, b+96, l2, n, a7+49560, I)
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
	Fn1958(m, aE+49526, 970, aE+1003)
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
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+98279, b)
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
	Fn1958(m, a4+57021, 1297, a4+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 57055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+98279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[67])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[68])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 28 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[68]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+787972+as<<2)+uint32(_consts[69])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	p = Fn2282(m, bn, bm+1078, bo, c, bp, bq, br)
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
	bd = Fn2256(m, l3, Z, b+64, O, b+96, l2, l, bc+57055, O)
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
	a8 = Fn2256(m, l3, Z, b+64, H, b+96, l2, l, a7+57055, H)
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
	Fn1958(m, aE+57021, 1297, aE+1003)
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
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+98279, b)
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
	Fn1958(m, a4+39443, 1532, a4+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 39477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+98279, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[76])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[77])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 32 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+787972+as<<2)+uint32(_consts[78])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	p = Fn2282(m, bn, bm+1084, bo, c, bp, bq, br)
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
	bd = Fn2256(m, l3, Z, b+64, P, b+96, l2, l, bc+39477, P)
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
	a8 = Fn2256(m, l3, Z, b+64, I, b+96, l2, l, a7+39477, I)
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
	Fn1958(m, aE+39443, 1532, aE+1003)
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
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3044(m, l0)
	a = m.M
	goto j
a:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bL == 0 {
		goto b
	}
	aK = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, aK+13557, e, aK+1449)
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
	Fn3225(m, l, b+20, b+16, b+12)
	a = m.M
	Fn3215(m, l, b+32, b+28, b+24)
	a = m.M
	bs = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[85])))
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[86])))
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
	Fn3226(m, l, bz, bA, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3061(m, l, bC, bD, bE)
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[86])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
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
	m.Env.PyErr_SetString(m, aR, aP+64609)
	a = m.M
	d = l1
	e = E
	goto a
J:
	aS = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[82])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[83])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[84])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[85])))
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
	ah = Fn3212(m, l0, bh, b+36)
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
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
	Fn3226(m, l, bF, bG, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2999(m, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2999(m, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2999(m, bK)
	a = m.M
	d = l
	e = 216
	goto a
}
func Fn4234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, G, aX, x, y, H, z, I, aY, aZ, J, a0, K, a1, L int32
	var A, a2, o, a3, a4, a5, p, N, O, q, P, B, C, Q, a6, R int32
	var a7, S, i, a8, T, c, a9, U, ba, k, bb, V, W, X, bc, bd int32
	var be, r, Y, Z, aa, bf, l, ab, ac, bg, ad, ae, af, bh, ag, bi int32
	var ah, bj, bk, e, n, ai, aj, bl, bm, d, ak, D, al, am, an, bn int32
	var bo, bp, bq, ao, ap, aq, ar, br, bs, s, bt, t, bu, bv, f, as int32
	var at, bw, bx, u, au, E, av, aw, ax, ay, az, by, bz, g, aA, aB int32
	var bA, bB, bC, v, aC, F, aD, aE, aF, aG, aH, aI, bD, aJ, bE, aK int32
	var bF, bG, bH, bI, aL, aM, aN, aO, aP, aQ, h, aR, j, aS, aT, aU int32
	var aV, w int32
	var bJ int64
	_, _, _ = a5, bb, be
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto f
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 32158
	bb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	V = k + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 1 {
		goto z
	}
	W = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if l2 < 1 {
		goto B
	}
	X = k + 24710
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, k+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aa = m.G1
	Fn4117(m, aa+32129, 364, aa+1880)
	a = m.M
	w = 0
h:
	m.G0 = b + 80
	return w
o:
	if l != 0 {
		goto D
	}
	h = 365
a:
	aR = m.G1
	Fn4117(m, aR+32129, h, aR+1880)
	a = m.M
	j = 0
d:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		w = j
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		w = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = j
	goto h
E:
	bf = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	l = bf
	goto o
e:
	a8 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[90])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if U == 0 {
		goto E
	}
	ba = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	l = ba
	goto o
l:
	switch l2 + -1 {
	case 0:
		B = 0
		goto q
	case 1:
		goto F
	default:
		goto w
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
m:
	aY = m.G1
	aZ = Fn4188(m, l3, l1+l2<<2, b+56, b+72, l2, x, aY+32158)
	a = m.M
	if aZ < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		A = J
		goto G
	}
	a0 = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < K {
		goto H
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = K + 1
H:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	A = L
G:
	if l2 != 0 {
		i = A
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2 != 0 {
		i = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 32158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, o+98279, b+32)
	a = m.M
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto m
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto n
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if B != 0 {
		i = B
		goto e
	}
	a6 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < R {
		goto L
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = R + 1
L:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	i = S
	goto e
F:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	B = q
	goto q
x:
	V = k + 6863
	goto y
z:
	W = 1
	goto A
B:
	X = k + 98896
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bg = m.G5
	if l != bg {
		goto N
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto d
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
	goto d
N:
	bh = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ah == 0 {
		goto O
	}
	bj = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	e = bj
P:
	n = 367
	if e == 0 {
		h = n
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
Q:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bm, b+56, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto i
	}
	D = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		am = D
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto i
	}
	am = al
R:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		h = n
		goto a
	}
	bn = m.G31
	if d == bn {
		goto s
	}
	bo = m.G30
	if d == bo {
		goto s
	}
	bp = m.G5
	if d != bp {
		goto S
	}
s:
	bq = m.G31
	ap = base.B2i32(d == bq)
T:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if ap != 0 {
		goto b
	}
	br = m.G5
	bs = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[90])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if i == br {
		goto U
	}
	if t == 0 {
		goto V
	}
	bu = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	f = bu
W:
	as = 369
	if f == 0 {
		h = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	u = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto j
	}
	E = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		aw = E
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto j
	}
	aw = av
Y:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if u == 0 {
		h = as
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az == 0 {
		aI = u
		goto u
	}
b:
	bD = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[90])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if aK == 0 {
		goto Z
	}
	bF = m.G5
	bG = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, bF)
	a = m.M
	aL = bG
aa:
	if 0 <= aL {
		goto ab
	}
	h = 372
	goto a
O:
	bk = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	e = bk
	goto P
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		h = n
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = n
	goto a
S:
	ao = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ao < 0 {
		goto ac
	}
	ap = ao
	goto T
u:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto b
U:
	if t == 0 {
		goto ad
	}
	by = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	g = by
ae:
	aA = 371
	if g == 0 {
		h = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
af:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	v = m.Env.PyObject_VectorcallMethod(m, bC, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto k
	}
	F = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		aE = F
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD
ag:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if v == 0 {
		h = aA
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto b
	}
	aI = v
	goto u
V:
	bv = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	f = bv
	goto W
ad:
	bz = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	g = bz
	goto ae
Z:
	bH = m.G5
	bI = m.Env.PyObject_SetAttr(m, c, aJ, bH)
	a = m.M
	aL = bI
	goto aa
ab:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		j = aM
		goto d
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	j = aO
	goto d
}
func Fn4904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, A, ao, r, s, B, t, ap, aq, C, ar, D, as, E, u int32
	var at, j, au, av, aw, k, F, G, v, H, ax, I, ay, J, w, K int32
	var az, aA, x, aB, f, L, l, aC, aD, aE, n, N, O, P, Q, aF int32
	var aG, aH, R, c, aI, S, aJ, T, aK, aL, d, o, U, aM, aN, y int32
	var z, V, W, X, Y, Z, g, e, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, h, p, aj, ak, q, al, am, i int32
	var aO int64
	_, _ = aw, aE
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	aO = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+98279, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	P = m.G1
	Fn4709(m, P+49357, 158, P+1425)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		i = h
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		i = h
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = h
	goto c
a:
	ai = m.G1
	Fn4709(m, ai+49357, 179, ai+1425)
	a = m.M
	h = 0
	goto l
g:
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[98])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if T == 0 {
		goto r
	}
	aK = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	d = aK
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < o {
		goto m
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G43
	if aM == aN {
		goto u
	}
	Z = b + 68
	g = d
	e = 0
	aa = -2147483646
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ab = 0
	ac = Fn4697(m, g, Z, aa, ab)
	a = m.M
	if e == ab {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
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
	if ac == 0 {
		goto a
	}
	h = ac
	goto l
w:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto x
	}
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, Q, aG)
	a = m.M
	if aH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	R = Fn4712(m, x)
	a = m.M
	if R == 0 {
		goto a
	}
	c = R
	goto g
i:
	K = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[97])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aA, x, aB)
	a = m.M
	if f == 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	c = f
	goto g
j:
	if l2 != 1 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	ax = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto z
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = I + 1
z:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	w = J
	goto i
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
k:
	t = 0
	ap = m.G1
	aq = Fn4877(m, l3, l1+l2<<2, b+64, t, b+56, l2, r, ap+49376, t)
	a = m.M
	if aq < t {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C != 0 {
		u = C
		goto A
	}
	ar = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < D {
		goto B
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = D + 1
B:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	u = E
A:
	if l2 != 0 {
		w = u
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at != 0 {
		w = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 49376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, j+98279, b+32)
	a = m.M
	goto d
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto k
r:
	aL = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	d = aL
	goto s
t:
	if 1073741823 < o {
		goto a
	}
	ah = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
D:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
E:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	Z = b + 64
	g = y
	e = z
	aa = 3
	goto v
}
func Fn4960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aT, b, P, q, Q, z, R, A, S, B, aU, aV, C, aW, aX int32
	var aY, aZ, r, a0, a1, a2, D, a3, a4, T, E, F, U, a5, V, W int32
	var G, h, i, a6, a7, a8, a9, X, j, Y, ba, bb, bc, bd, be, bf int32
	var k, d, bg, bh, bi, bj, H, f, bk, bl, bm, Z, aa, ab, s, I int32
	var bn, bo, bp, ac, ad, bq, br, c, ae, af, l, J, ag, K, bs, g int32
	var ah, bt, bu, t, ai, aj, ak, al, am, an, ao, ap, bv, aq, bw, ar int32
	var bx, by, as, at, bz, au, bA, av, bB, bC, bD, bE, aw, ax, ay, az int32
	var L, aA, aB, aC, e, aD, N, aE, aF, n, aG, aH, o, aI, aJ, aK int32
	var aL, p, u, bF, bG, bH, v, aM, aN, w, aO, aP, x, aQ, aR, aS int32
	var y int32
	var bI, bJ int64
	_, _, _, _ = aZ, a2, be, bH
	O = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	P = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+98279, b+16)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	aS = m.G1
	Fn4709(m, aS+81491, 770, aS+1425)
	a = m.M
	y = 0
g:
	m.G0 = b + 128
	return y
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 24710
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, u+98279, b+64)
	a = m.M
	goto b
z:
	p = h + 2
	goto c
A:
	p = h + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j != 0 {
		goto B
	}
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, Y+90986, b+48)
	a = m.M
	goto b
n:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 112 + l2<<2
	U = T
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a5 == 0 {
		p = E
		goto c
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto D
	}
	G = V
C:
	if uint32(l2+1) < 3 {
		goto h
	}
	h = G
	i = b + 112 + G<<2
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 == 0 {
		p = h
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a7 != 0 {
		goto F
	}
	p = h + 1
	goto c
w:
	D = 0
	a3 = m.G1
	a4 = Fn4877(m, l3, Q, b+96, D, b+112, l2, q, a3+81865, D)
	a = m.M
	if a4 < D {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto y
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 81865
	aW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, C+90986, b)
	a = m.M
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	B = 0
	aU = m.G1
	aV = Fn4877(m, l3, Q, b+96, B, b+112, l2, q, aU+81865, B)
	a = m.M
	if aV < B {
		goto b
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	goto m
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a9 == 0 {
		goto A
	}
	X = h + 4
	if X != 2 {
		h = X
		i = i + 16
		goto E
	}
	goto h
B:
	bf = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[102])))
	if bg == 0 {
		goto o
	}
	bh = m.G5
	if j != bh {
		goto o
	}
	bi = m.G23
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	H = 0
	Fn4743(m, bj, H, H, H)
	a = m.M
	e = 771
a:
	aD = m.G1
	Fn4709(m, aD+81491, e, aD+1425)
	a = m.M
	N = 0
	if d == N {
		o = N
		goto i
	}
	n = N
j:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		o = n
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		o = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = n
i:
	if k == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		y = o
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		y = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = o
	goto g
p:
	aF = m.G1
	Fn4709(m, aF+81491, aE, aF+1425)
	a = m.M
	n = at
	goto j
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		bk = m.G1
		bl = m.G6
		bm = *(*int32)(unsafe.Add(a, uint32(bl)))
		m.Env.PyErr_SetString(m, bm, bk+46286)
		a = m.M
		e = 772
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aa = b + 100
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104])))
	if I != bn {
		goto J
	}
	ac = 24
K:
	ad = *(*int32)(unsafe.Add(a, uint32(s+ac)))
	if ad == 0 {
		goto q
	}
	bq = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, aa, -2147483646, 0)
	a = m.M
	c = bq
L:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	l = 772
	if c == 0 {
		e = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		K = J
		goto M
	}
	ag = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	K = ag
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bs = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[105])))
	if g == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
O:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[106])))
	t = m.Env.PyObject_VectorcallMethod(m, bu, b+96, int32(-2147483647), g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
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
	if t == 0 {
		e = l
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bv = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[107])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ar == 0 {
		goto P
	}
	bx = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, d, aq, k)
	a = m.M
	as = bx
Q:
	at = 0
	if at <= as {
		goto R
	}
	aE = 773
	goto p
q:
	br = m.Env.PyObject_VectorcallDict(m, s, aa, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto L
J:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bo&8 == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ac = bp
	goto K
N:
	if 1073741823 < K {
		e = l
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		aB = L
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		e = l
		goto a
	}
	aB = aA
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
	goto a
P:
	by = m.Env.PyObject_SetAttr(m, d, aq, k)
	a = m.M
	as = by
	goto Q
R:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[108])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if av == 0 {
		goto T
	}
	bB = m.G30
	bC = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, d, au, bB)
	a = m.M
	aw = bC
U:
	if 0 <= aw {
		goto V
	}
	aE = 774
	goto p
T:
	bD = m.G30
	bE = m.Env.PyObject_SetAttr(m, d, au, bD)
	a = m.M
	aw = bE
	goto U
V:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		n = ax
		goto j
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	n = az
	goto j
}
func Fn5604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	bl = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	as = i + 5792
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
	bo = m.Env.PyErr_Format(m, bn, i+98279, b)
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
	Fn5456(m, a5+8258, 190, a5+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+98279, b+32)
	a = m.M
	goto d
a:
	au = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[112])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[113])))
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
	aF = Fn5445(m, k, aC, aD, aE)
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
	Fn5456(m, aK+8258, 192, aK+939)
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
	a9 = Fn5575(m, l3, l1+l2<<2, b+96, J, b+64, l2, D, a8+8361, J)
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
	as = i + 6863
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
	ax = Fn5459(m, T)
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
func Fn5605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8231
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	bl = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	as = i + 5792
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
	bo = m.Env.PyErr_Format(m, bn, i+98279, b)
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
	Fn5456(m, a5+8127, 194, a5+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+98279, b+32)
	a = m.M
	goto d
a:
	au = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[112])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[114])))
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
	aF = Fn5445(m, k, aC, aD, aE)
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
	Fn5456(m, aK+8127, 196, aK+939)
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
	a9 = Fn5575(m, l3, l1+l2<<2, b+96, J, b+64, l2, D, a8+8231, J)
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
	as = i + 6863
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
	ax = Fn5459(m, T)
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
func Fn5633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+98279, b)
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
	Fn5456(m, a4+56716, 355, a4+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 56815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+98279, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[119])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bj != 44 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[119]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+815524+as<<2)+2632))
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
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	q = Fn5608(m, bn, bm+3147, bo, c, bp, bq, br)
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
	bd = Fn5575(m, l3, Z, b+64, P, b+96, l2, n, bc+56815, P)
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
	a8 = Fn5575(m, l3, Z, b+64, I, b+96, l2, n, a7+56815, I)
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
	Fn5456(m, aE+56716, 355, aE+939)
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
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 60806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+98279, b)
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
	Fn5456(m, a0+60763, 614, a0+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 60806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, x+98279, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[127])))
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
	Fn5456(m, aQ+60763, f, aQ+939)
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
	a9 = Fn5575(m, l3, U, b+64, F, b+56, l2, s, a8+60806, F)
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
	a4 = Fn5575(m, l3, U, b+64, C, b+56, l2, s, a3+60806, C)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[128])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[129])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[130])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[128])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[132])))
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
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+98279, b)
	a = m.M
b:
	aZ = m.G1
	Fn6097(m, aZ+48888, 24, aZ+1329)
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
	Fn6097(m, aV+48888, c, aV+1329)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[136])))
	g = Fn6089(m, bh)
	a = m.M
	if g == 0 {
		c = y
		goto a
	}
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[137])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	n = Fn6100(m, l, aj, ak)
	a = m.M
	Fn6080(m, J)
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
	Fn6145(m, n)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[134])))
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
	a3 = Fn6144(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, a2+48928, G)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 48928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+98279, b+32)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[136])))
	i = Fn6089(m, bx)
	a = m.M
	if i == 0 {
		c = A
		goto a
	}
	by = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[137])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	p = Fn6100(m, o, aH, aI)
	a = m.M
	Fn6080(m, N)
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
	Fn6145(m, p)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[135])))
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
func Fn6401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bN = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+98279, b)
	a = m.M
b:
	Q = m.G1
	Fn6214(m, Q+81531, 323, Q+2050)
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
	Fn6214(m, aS+81531, d, aS+2050)
	a = m.M
	p = 0
	goto e
f:
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[143])))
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
	i = Fn6204(m, r, Y, Z)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[141])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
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
	aY = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, z, aX+81865, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+98279, b+32)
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
	P = Fn6217(m, B)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[146])))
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
	af = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[144])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[141])))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[145])))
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
	an = Fn6217(m, E)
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
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[147])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[148])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[149])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[150])))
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
func Fn6550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43209
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	W = p + 5792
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
	Y = p + 24710
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+98279, b)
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
	Fn6457(m, af+43173, 195, af+2252)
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
	Fn6457(m, aZ+43173, k, aZ+2252)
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
	ba = Fn6503(m, l3, l1+l2<<2, b+32, c, b+24, Q, D, a9+43209, 1)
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
	W = p + 6863
	goto H
I:
	X = 1
	goto J
K:
	Y = p + 98896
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
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[151])))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[152])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[153])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[154])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[155])))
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
	as = Fn6459(m, J)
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
func Fn7643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a9, b, ba, E, F, R, G, bb, bc, j, x, bd, be, bf, y int32
	var S, h, bg, T, bh, U, bi, z, bj, bk, bl, V, W, bm, f, X int32
	var bn, H, bo, s, Y, Z, bp, bq, br, aa, d, ab, bs, I, bt, t int32
	var ac, ad, bu, bv, bw, ae, e, bx, af, by, ag, bz, bA, g, J, ah int32
	var ai, aj, ak, bB, bC, bD, bE, k, al, am, an, ao, bF, bG, K, L int32
	var ap, aq, ar, as, at, n, u, au, av, c, aw, ax, ay, az, aA, aB int32
	var N, aC, bH, bI, aD, O, aE, aF, aG, aH, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, v, bR, P, A, aI, i, aJ, B, aK, aL, aM, aN, aO, aP int32
	var aQ, C, aR, aS, aT, o, p, q, r, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, l, D, a5, a6, a7, w int32
	var bS int64
	var a8 float64
	_, _ = bf, bl
	Q = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	ba = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	if l3 == Q {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 13999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 98896
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+98279, b)
	a = m.M
a:
	a7 = m.G1
	Fn7465(m, a7+13983, 416, a7+1473)
	a = m.M
	w = 0
b:
	m.G0 = b + 64
	return w
o:
	if f == 0 {
		goto c
	}
	X = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[158])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[159])))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, H, bo)
	a = m.M
	if s == 0 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
	d = s
p:
	ab = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[158])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[160])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bs, I, bt)
	a = m.M
	if t == 0 {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		e = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
	e = t
q:
	bx = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[161])))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ag == 0 {
		goto I
	}
	bz = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, h, af)
	a = m.M
	g = bz
J:
	J = 0
	if g == J {
		aO = J
		aP = e
		aQ = d
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto s
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	k = bB
t:
	if k == 0 {
		o = J
		p = e
		q = d
		r = g
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G43
	if bF == bG {
		goto K
	}
	at = b + 60
	n = 0
	u = d
	au = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	av = 0
	c = Fn7449(m, u, at, au, av)
	a = m.M
	if n == av {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	N = 0
	if c == N {
		C = N
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G36
	bI = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[162])))
	if aC != bH {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O&1 == 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto O
	}
	i = c
g:
	aJ = 0
	B = Fn7637(m, f, i, aJ)
	a = m.M
	if B != 0 {
		goto P
	}
	aR = aJ
	aS = i
Q:
	aT = 0
	o = aT
	p = aR
	q = aS
	r = aT
u:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if o == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if q == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if r == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	a4 = m.G1
	Fn7465(m, a4+13983, 419, a4+1473)
	a = m.M
	l = 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		w = l
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		w = l
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		w = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = l
	goto b
R:
	bm = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	f = bm
	goto o
S:
	if j == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	bg = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[157])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if U == 0 {
		goto R
	}
	bi = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	f = bi
	goto o
m:
	if l2 != 1 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	h = y
	goto l
n:
	G = 0
	bb = m.G1
	bc = Fn7598(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, bb+13999, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < G {
		goto S
	}
	if l2 != 0 {
		h = j
		goto l
	}
	if j != 0 {
		h = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 13999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+98279, b+32)
	a = m.M
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto n
d:
	aR = 0
	aS = C
	goto Q
A:
	C = 0
	goto d
G:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto V
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, Z, bq)
	a = m.M
	if br == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aa = Fn7466(m, H)
	a = m.M
	if aa == 0 {
		goto A
	}
	d = aa
	goto p
H:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto W
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ad, bv)
	a = m.M
	if bw == 0 {
		C = d
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ae = Fn7466(m, I)
	a = m.M
	if ae == 0 {
		C = d
		goto d
	}
	e = ae
	goto q
I:
	bA = m.Env.PyObject_GetAttr(m, h, af)
	a = m.M
	g = bA
	goto J
r:
	o = aO
	p = aP
	q = aQ
	r = 0
	goto u
s:
	if ai == 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bC != 0 {
		bD = Fn7617(m, e, g)
		a = m.M
		k = bD
		goto t
	}
X:
	bE = Fn7618(m, e, g)
	a = m.M
	k = bE
	goto t
K:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	at = b + 56
	n = L
	u = K
	au = 2
	goto L
C:
	if 1073741823 < P {
		i = A
		goto g
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = A
	goto g
e:
	if v != 0 {
		goto aa
	}
	aO = c
	aP = 0
	aQ = N
	goto r
M:
	bO = m.G35
	if aC != bO {
		goto ab
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bP = m.Env.PyFloat_FromDouble(m, base.F64_add(a8, a8))
	a = m.M
	v = bP
	goto e
N:
	if O&-8 != 8 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O&2 != 0 {
		goto ad
	}
	aH = aG
ae:
	bJ = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aH)<<1)
	a = m.M
	v = bJ
	goto e
O:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	P = aF
	A = c
	goto C
ac:
	bK = m.G36
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	v = bN
	goto e
ad:
	aH = 0 - aG
	goto ae
ab:
	bQ = m.Env.PyNumber_Multiply(m, c, aD)
	a = m.M
	v = bQ
	goto e
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bR
	A = v
	goto C
P:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		l = B
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		l = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = B
	goto k
}
func Fn7677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a1, b, X, s, Y, C, Z, D, aa, E, ab, F, a2, a3, G int32
	var ac, H, ad, I, ae, t, a4, a5, a6, J, a7, a8, af, ag, K, L int32
	var a9, N, O, g, h, ba, bb, bc, bd, ah, ai, be, bf, bg, bh, P int32
	var bi, j, aj, ak, bj, bk, bl, al, d, bm, bn, Q, R, am, an, ao int32
	var ap, k, i, aq, ar, as, c, at, au, av, aw, ax, bo, S, bp, l int32
	var ay, az, aA, bq, br, bs, T, bt, n, U, aB, aC, aD, bu, V, aE int32
	var bv, bw, f, u, aF, aG, aH, aI, aJ, o, p, aK, aL, aM, aN, e int32
	var v, aO, aP, w, aQ, aR, x, aS, aT, q, y, bx, by, bz, z, aU int32
	var aV, A, aW, aX, B, aY, aZ, a0, r int32
	var bA, bB int64
	_, _ = a6, bz
	W = 0
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	if l3 == W {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto o
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 39708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+98279, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a0 = m.G1
	Fn7465(m, a0+39704, 710, a0+1473)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+98279, b+32)
	a = m.M
	goto b
D:
	q = h + 2
	goto a
E:
	q = h + 3
	goto a
F:
	q = l2 + L
	goto a
e:
	ai = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[158])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[165])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if j == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		d = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	d = j
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G43
	if bm == bn {
		goto H
	}
	k = d
	i = 0
	aq = b + 80 | 4
	ar = -2147483645
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	as = 0
	c = Fn7449(m, k, aq, ar, as)
	a = m.M
	if i == as {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if c == 0 {
		goto j
	}
	ax = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[158])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[166])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bo, S, bp)
	a = m.M
	if l == 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if ay < 1073741824 {
		goto K
	}
	if c != l {
		goto k
	}
t:
	bu = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[167])))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		f = V
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[167])))
	f = bw
u:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto L
	}
	aH = f
	aI = 720
M:
	aJ = m.G1
	Fn7465(m, aJ+39704, aI, aJ+1473)
	a = m.M
	o = 0
	p = aH
N:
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
	if p == 0 {
		e = o
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		e = o
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		r = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		r = e
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto d
w:
	af = 3
	ag = l2 & af
	if ag == af {
		O = l2
		goto O
	}
	K = b + 64 + l2<<2
	L = 0
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		goto F
	}
	N = L + 1
	if ag^N != 3 {
		K = K + 4
		L = N
		goto P
	}
	O = l2 + N
O:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 64 + O<<2
	h = O
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba == 0 {
		q = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bb != 0 {
		goto R
	}
	q = h + 1
	goto a
A:
	J = 0
	a7 = m.G1
	a8 = Fn7598(m, l3, Y, b+80, J, b+64, l2, s, a7+39708, J)
	a = m.M
	if a8 < J {
		goto b
	}
	goto w
o:
	if l2 != 3 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = 0
	a2 = m.G1
	a3 = Fn7598(m, l3, Y, b+80, F, b+64, l2, s, a2+39708, F)
	a = m.M
	if a3 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto q
R:
	bc = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bd == 0 {
		goto E
	}
	ah = h + 4
	if ah != 3 {
		g = g + 16
		h = ah
		goto Q
	}
	goto e
n:
	aH = 0
	aI = 719
	goto M
j:
	aD = m.G1
	Fn7465(m, aD+39704, 718, aD+1473)
	a = m.M
	e = 0
	goto f
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto Y
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ak, bk)
	a = m.M
	if bl == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	al = Fn7466(m, P)
	a = m.M
	if al == 0 {
		goto j
	}
	d = al
	goto r
H:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
aa:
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
	k = Q
	i = R
	aq = b + 80
	ar = 4
	goto I
k:
	aC = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aC == 0 {
		goto n
	}
	f = aC
	goto u
y:
	if 1073741823 < U {
		goto z
	}
	aB = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if c == n {
		goto t
	}
	goto k
J:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, aA, br)
	a = m.M
	if bs == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	T = Fn7466(m, S)
	a = m.M
	if T == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	n = T
	U = bt
	goto y
K:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	n = l
	U = az
	goto y
z:
	if c == n {
		goto t
	}
	goto k
L:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = f
	o = u
	p = f
	goto N
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a0, b, a1, D, E, P, F, a2, a3, j, v, a4, a5, a6, w int32
	var Q, l, R, S, T, U, V, f, a7, a8, W, X, x, a9, ba, bb int32
	var Y, Z, aa, ab, bc, bd, be, bf, G, bg, bh, bi, bj, bk, ac, ad int32
	var H, c, d, bl, bm, ae, af, ag, ah, bn, bo, bp, bq, I, g, br int32
	var bs, bt, bu, ai, aj, ak, al, bv, bw, bx, am, J, an, ao, ap, aq int32
	var by, bz, bA, bB, ar, n, as, bC, bD, bE, o, bF, K, y, at, h int32
	var au, av, aw, ax, ay, e, az, aA, bG, bH, aB, aC, aD, aE, bI, bJ int32
	var bK, bL, L, bM, bN, bO, bP, bQ, k, z, aF, aG, aH, aI, aJ, aK int32
	var A, aL, aM, aN, aO, p, q, r, aP, aQ, aR, s, B, t, aS, aT int32
	var aU, aV, i, C, aW, aX, u int32
	var bR, bS, bT, aY, aZ, N int64
	_, _, _, _ = a6, bb, bk, bQ
	O = 0
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a1 = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == O {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 9918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+98279, b+32)
	a = m.M
a:
	ad = m.G1
	Fn7465(m, ad+9914, 736, ad+1473)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		u = i
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		u = i
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
m:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if s == 0 {
		i = t
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		i = t
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto b
o:
	s = aQ
	B = aR
	t = 0
	goto m
c:
	aP = m.G1
	Fn7465(m, aP+9914, r, aP+1473)
	a = m.M
	aQ = p
	aR = q
	goto o
f:
	c = H
	d = f
g:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G36
	if bl != bm {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae&1 == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	g = d
p:
	br = m.G31
	if g == br {
		goto q
	}
	bs = m.G30
	if g == bs {
		goto q
	}
	bt = m.G5
	if g != bt {
		goto H
	}
q:
	bu = m.G31
	aj = base.B2i32(g == bu)
I:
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
	if aj == 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G36
	bx = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[169])))
	if bv != bw {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&1 == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto L
	}
	h = c
i:
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if av == 0 {
		goto M
	}
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aw != 0 {
		e = aw
		goto N
	}
	ax = 0
	ay = Fn7680(m, ax)
	a = m.M
	if ay == ax {
		goto s
	}
	e = ay
N:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G36
	if bG != bH {
		goto O
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB&1 == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		k = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
	k = e
u:
	z = Fn7681(m, h, k, 1)
	a = m.M
	if z != 0 {
		goto Q
	}
	aJ = h
	aK = e
	A = k
	aL = 742
R:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aO = m.G1
	Fn7465(m, aO+9914, aL, aO+1473)
	a = m.M
	aQ = aJ
	aR = aK
	goto o
w:
	ac = m.G1
	Fn7465(m, ac+9914, 737, ac+1473)
	a = m.M
	i = 0
	goto b
S:
	bg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = m.G1
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, bh+30277, b)
	a = m.M
	goto w
x:
	if G != 0 {
		H = G
		goto f
	}
	p = 0
	q = f
	r = 738
	goto c
T:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[170])))
	bf = m.Env.PyNumber_And(m, f, be)
	a = m.M
	G = bf
	goto x
U:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W&2 == 0 {
		ab = aa
		goto V
	}
	ab = 1073741824 - aa
V:
	bc = m.Env.PyLong_FromLong(m, ab&63)
	a = m.M
	G = bc
	goto x
W:
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+112))
	if S == 0 {
		goto S
	}
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if T != 0 {
		f = T
		goto X
	}
	U = 0
	V = Fn7680(m, U)
	a = m.M
	if V == U {
		goto w
	}
	f = V
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = m.G36
	if a7 != a8 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W&1 == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		H = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	H = f
	goto f
k:
	if l2 != 1 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	l = w
	goto j
l:
	F = 0
	a2 = m.G1
	a3 = Fn7598(m, l3, l1+l2<<2, b+96, F, b+108, l2, D, a2+9918, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 < F {
		goto W
	}
	if l2 != 0 {
		l = j
		goto j
	}
	if j != 0 {
		l = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 9918
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 98896
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+98279, b+64)
	a = m.M
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto l
aa:
	p = h
	q = d
	r = 741
	goto c
y:
	if I != 0 {
		g = I
		goto p
	}
	p = c
	q = d
	r = 739
	goto c
F:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[171])))
	bq = m.Env.PyNumber_And(m, d, bp)
	a = m.M
	I = bq
	goto y
G:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae&2 == 0 {
		ah = ag
		goto ab
	}
	ah = 1073741824 - ag
ab:
	bn = m.Env.PyLong_FromLong(m, ah&64)
	a = m.M
	I = bn
	goto y
H:
	ai = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto I
	}
	aJ = c
	aK = d
	A = g
	aL = 739
	goto R
z:
	if 1073741823 < K {
		h = y
		goto i
	}
	at = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		h = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = y
	goto i
e:
	if o != 0 {
		goto ac
	}
	p = c
	q = d
	r = 740
	goto c
ad:
	bE = m.Env.PyLong_FromLong(m, n<<6)
	a = m.M
	o = bE
	goto e
h:
	bD = m.Env.PyNumber_InPlaceLshift(m, c, am)
	a = m.M
	o = bD
	goto e
A:
	if 288230376151711743 < uint64(N+144115188075855872) {
		goto h
	}
	bC = m.Env.PyLong_FromLongLong(m, N<<6)
	a = m.M
	o = bC
	goto e
ae:
	if uint32(n) < 33554432 {
		goto ad
	}
	N = base.I64_extend_i32_u(n)
	goto A
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
af:
	s = c
	B = d
	t = c
	goto m
K:
	ap = J & 2
	aq = int32(uint32(J) >> 3)
	if aq == 1 {
		goto ag
	}
	if aq != 2 {
		goto ah
	}
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aY = bS<<30 | bT
	if ap != 0 {
		goto ai
	}
	aZ = aY
aj:
	N = aZ
	goto A
L:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	K = ao
	y = c
	goto z
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != 0 {
		goto ak
	}
	n = ar
al:
	if 0 <= n {
		goto ae
	}
	goto h
ah:
	by = m.G36
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	o = bB
	goto e
ai:
	aZ = 0 - aY
	goto aj
ak:
	n = 0 - ar
	goto al
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bF
	y = o
	goto z
s:
	goto aa
M:
	bM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+30277, b+16)
	a = m.M
	goto s
B:
	if L != 0 {
		k = L
		goto u
	}
	p = h
	q = e
	r = 742
	goto c
O:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[170])))
	bL = m.Env.PyNumber_And(m, e, bK)
	a = m.M
	L = bL
	goto B
P:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB&2 == 0 {
		aE = aD
		goto am
	}
	aE = 1073741824 - aD
am:
	bI = m.Env.PyLong_FromLong(m, aE&63)
	a = m.M
	L = bI
	goto B
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		c = z
		d = e
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		c = z
		d = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = z
	d = e
	goto g
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a1, c, a2, I, J, V, K, a3, a4, r, B, a5, a6, a7, C int32
	var W, s, X, d, Y, D, a8, a9, ba, Z, aa, ab, bb, bc, ac, ad int32
	var E, bd, ae, af, ag, e, L, h, f, be, bf, ah, bg, N, ai, O int32
	var aj, ak, P, Q, al, am, bh, bi, bj, an, ao, bk, bl, ap, t, b int32
	var aq, ar, bm, as, bn, at, bo, bp, g, R, au, bq, w, br, bs, S int32
	var bt, bu, bv, o, bw, bx, by, bz, bA, T, av, aw, bB, x, ax, ay int32
	var bC, bD, az, aA, bE, aB, bF, aC, bG, bH, i, aD, aE, F, aF, bI int32
	var bJ, aG, aH, j, aI, G, aJ, bK, bL, aK, aL, aM, aN, aO, k, p int32
	var l, n, aP, aQ, aR, aS, u, v, aT, y, z, aU, aV, aW, aX, q int32
	var H, aY, aZ, a0, A int32
	var bM int64
	_, _ = a7, ba
	U = 0
	a1 = m.G0
	c = a1 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	a2 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bM
	if l3 == U {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 57365
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 98896
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, D+98279, c)
	a = m.M
a:
	a0 = m.G1
	Fn7966(m, a0+57325, 256, a0+1698)
	a = m.M
	A = 0
f:
	m.G0 = c + 80
	return A
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if H == 0 {
		A = q
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		A = q
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		A = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = q
	goto f
C:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = m.G20
	if ab == bb {
		goto D
	}
	bc = m.G21
	if ab != bc {
		goto E
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		ad = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	ad = 0
F:
	ag = 0
	e = s
	L = ad
G:
	h = ag
	f = 0
d:
	if L != 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G20
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be != bf {
		goto I
	}
	if ah <= h {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bg+h<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if ai < 1073741824 {
		ak = ai
		P = N
		goto n
	}
	Q = N
o:
	t = h + 1
	b = Q
J:
	if f == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[173])))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if at == 0 {
		goto K
	}
	bo = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	g = bo
L:
	R = 0
	au = 260
	if g != 0 {
		goto M
	}
	k = b
	p = e
	l = au
	n = R
b:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if n == 0 {
		u = k
		v = l
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		u = k
		v = l
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		u = k
		v = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = k
	v = l
e:
	aT = m.G1
	Fn7966(m, aT+57325, v, aT+1698)
	a = m.M
	y = 0
	z = u
N:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if z == 0 {
		q = y
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		q = y
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		q = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = y
	goto c
O:
	if r == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	X = 0
	d = m.Env.PyList_New(m, X)
	a = m.M
	if d != 0 {
		goto C
	}
	Y = m.G1
	Fn7966(m, Y+57325, 258, Y+1698)
	a = m.M
	q = X
	goto c
l:
	if l2 != 1 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	s = C
	goto k
m:
	K = 0
	a3 = m.G1
	a4 = Fn8112(m, l3, l1+l2<<2, c+64, K, c+76, l2, I, a3+57365, K)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a4 < K {
		goto O
	}
	if l2 != 0 {
		s = r
		goto k
	}
	if r != 0 {
		s = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 57365
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 98896
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, B+98279, c+32)
	a = m.M
	goto a
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	goto m
E:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if E == 0 {
		u = 0
		v = 259
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ae != 0 {
		ag = -1
		e = E
		L = ae
		goto G
	}
	af = 0
	k = af
	p = E
	l = 259
	n = af
	goto b
R:
	k = b
	p = e
	l = au
	n = g
	goto b
g:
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
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[174])))
	ap = m.Env.PyUnicode_Join(m, bl, d)
	a = m.M
	if ap != 0 {
		y = ap
		z = f
		goto N
	}
	u = f
	v = 264
	goto e
H:
	al = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if al != 0 {
		t = h
		b = al
		goto J
	}
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto g
	}
	bh = m.G22
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn7990(m, am, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	k = f
	p = e
	l = 259
	n = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
	Q = P
	goto o
I:
	if ah <= h {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		Q = O
		goto o
	}
	ak = aj
	P = O
	goto n
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
K:
	bp = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	g = bp
	goto L
M:
	bq = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[175])))
	br = m.G5
	if w != br {
		goto T
	}
	bs = m.G5
	if g != bs {
		goto h
	}
	x = 1
i:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if x == 0 {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G17
	if bC != bD {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		j = b
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 1
	j = b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI <= G {
		goto u
	}
	if G <= aI>>1 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+G<<2))) = j
X:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		h = t
		f = b
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		h = t
		f = b
		goto d
	}
	aO = j
Y:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = t
	f = b
	goto d
v:
	goto R
Z:
	bB = m.Env.PyUnicode_Equal(m, g, w)
	a = m.M
	x = base.B2i32(bB != 0)
	goto i
h:
	o = m.Env.PyObject_RichCompare(m, g, w, int32(2))
	a = m.M
	if o == 0 {
		goto v
	}
	bw = m.G31
	if o == bw {
		goto w
	}
	bx = m.G30
	if o == bx {
		goto w
	}
	by = m.G5
	if o != by {
		goto aa
	}
w:
	bz = m.G31
	T = base.B2i32(o == bz)
ab:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if T < 0 {
		goto v
	}
	x = T
	goto i
T:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G35
	if S == bt {
		goto h
	}
	bu = m.G36
	if S != bu {
		goto ac
	}
	if g != w {
		goto h
	}
	x = 1
	goto i
ac:
	bv = m.G17
	if S != bv {
		goto h
	}
	if g != w {
		goto Z
	}
	x = 1
	goto i
aa:
	bA = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	T = bA
	goto ab
y:
	k = b
	p = e
	l = aL
	n = aK
	goto b
U:
	bE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[176])))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aC == 0 {
		goto ad
	}
	bG = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, aB)
	a = m.M
	i = bG
ae:
	aD = 263
	if i != 0 {
		goto af
	}
	k = b
	p = e
	l = aD
	n = R
	goto b
V:
	aA = m.Env.PyObject_Str(m, b)
	a = m.M
	if aA != 0 {
		j = aA
		goto t
	}
	k = b
	p = e
	l = 261
	n = R
	goto b
ad:
	bH = m.Env.PyObject_GetAttr(m, b, aB)
	a = m.M
	i = bH
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE <= F {
		goto z
	}
	if F <= aE>>1 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+F<<2))) = i
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		h = t
		f = b
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		h = t
		f = b
		goto d
	}
	aO = i
	goto Y
z:
	bJ = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bJ == -1 {
		aK = i
		aL = aD
		goto y
	}
	goto ah
u:
	bL = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bL != -1 {
		goto X
	}
	aK = j
	aL = 261
	goto y
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a9, b, ba, L, N, ac, O, bb, bc, n, y, bd, be, bf, z int32
	var ad, c, s, A, bg, bh, bi, ae, af, bj, P, ag, bk, bl, ah, bm int32
	var B, o, g, ai, bn, bo, aj, ak, al, C, bp, am, Q, d, D, j int32
	var e, bq, br, an, bs, R, ao, S, ap, T, aq, U, ar, as, bt, bu int32
	var bv, at, au, av, aw, ax, E, V, bw, W, ay, bx, by, az, bz, p int32
	var X, u, aA, aB, F, Y, bA, bB, bC, aC, aD, bD, bE, k, aE, aF int32
	var aG, aH, aI, bF, bG, G, H, aJ, aK, aL, Z, t, aM, aN, aO, bH int32
	var bI, q, aP, aQ, bJ, aa, bK, bL, aR, aS, v, w, aT, aU, f, h int32
	var i, aV, aW, aX, aY, aZ, a0, I, J, a1, a2, a3, a4, l, a5, r int32
	var K, a6, a7, a8, x int32
	var bM int64
	_, _ = bf, bi
	ab = 0
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ba = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == ab {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 98896
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+98279, b)
	a = m.M
c:
	a8 = m.G1
	Fn7966(m, a8+83562, 289, a8+1698)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = r
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		x = r
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		x = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = r
	goto d
a:
	a5 = m.G1
	Fn7966(m, a5+83562, l, a5+1698)
	a = m.M
	r = 0
	goto e
C:
	bj = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[177])))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		ah = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[177])))
	ah = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah
	B = 0
	o = 292
	g = m.Env.PyList_New(m, B)
	a = m.M
	if g != 0 {
		goto E
	}
	f = 0
	h = B
	i = o
b:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		l = i
		goto a
	}
	I = h
	J = i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		l = J
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		l = J
		goto a
	}
	a3 = I
	a4 = J
G:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	l = a4
	goto a
H:
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	s = m.Env.PyList_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto C
	}
	l = 291
	goto a
l:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto i
m:
	O = 0
	bb = m.G1
	bc = Fn8112(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bb+84124, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc < O {
		goto H
	}
	if l2 != 0 {
		c = n
		goto i
	}
	if n != 0 {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+98279, b+32)
	a = m.M
	goto c
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G20
	if ai == bn {
		goto K
	}
	bo = m.G21
	if ai != bo {
		goto L
	}
K:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		Q = aj
		d = c
		D = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	al = 0
	Q = al
	d = c
	D = al
o:
	j = Q
	e = 0
p:
	if D != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq != br {
		goto N
	}
	if an <= j {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao < 1073741824 {
		T = R
		aq = ao
		goto q
	}
	U = R
r:
	Z = j + 1
	t = U
O:
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if q != 0 {
		goto Q
	}
	v = t
	w = 0
t:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		f = d
		h = w
		i = o
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		f = d
		h = w
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = d
	h = w
	i = o
	goto b
L:
	C = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if C == 0 {
		f = 0
		h = B
		i = o
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if am == 0 {
		f = C
		h = B
		i = o
		goto b
	}
	Q = -1
	d = C
	D = am
	goto o
u:
	v = t
	w = q
	goto t
R:
	bw = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[179])))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		az = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[179])))
	az = by
S:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(bz))) = az
	p = m.Env.PyList_New(m, int32(3))
	a = m.M
	if p != 0 {
		goto T
	}
	f = E
	h = ax
	i = 290
	goto b
U:
	V = 0
	if e == V {
		f = d
		h = V
		i = o
		goto b
	}
	v = e
	w = V
	goto t
f:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = 0
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto R
	}
	f = 0
	h = ax
	i = 293
	goto b
M:
	ar = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		Z = j
		t = ar
		goto O
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto f
	}
	bt = m.G22
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn7990(m, as, bu)
	a = m.M
	if bv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
	U = T
	goto r
N:
	if an <= j {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		U = S
		goto r
	}
	T = S
	aq = ap
	goto q
T:
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		I = p
		J = 294
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = b + 68
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[180])))
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[181])))
	if Y != bA {
		goto V
	}
	aC = 24
W:
	aD = *(*int32)(unsafe.Add(a, uint32(F+aC)))
	if aD == 0 {
		goto w
	}
	bD = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aA, -2147483646, 0)
	a = m.M
	k = bD
X:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aI = 290
	if k == 0 {
		l = aI
		goto a
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[174])))
	G = m.Env.PyUnicode_Join(m, bG, k)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		goto Y
	}
	if 1073741823 < H {
		r = G
		goto e
	}
	aJ = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		r = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = G
	goto e
w:
	bE = m.Env.PyObject_VectorcallDict(m, F, aA, int32(-2147483646), int32(0))
	a = m.M
	k = bE
	goto X
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bB&8 == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aC = bC
	goto W
Y:
	if 1073741823 < H {
		l = aI
		goto a
	}
	aK = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 290
	if aK != 0 {
		l = aL
		goto a
	}
	a3 = k
	a4 = aL
	goto G
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(bJ <= aa) {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa + 1
		bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(bK+aa<<2))) = q
		j = Z
		e = t
		goto p
	}
	bL = m.Env.PyList_Append(m, g, q)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if bL == 0 {
		j = Z
		e = t
		goto p
	}
	goto u
	goto u
}
func Fn9987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, bd, b, e, S, T, o, U, V, W, be, J, K, X, Y, Z int32
	var bf, bg, aa, bh, ab, bi, ac, B, ad, L, N, ae, bj, af, ag, O int32
	var u, v, bk, bl, bm, bn, ah, P, ai, bo, aj, bp, ak, q, w, al int32
	var bq, br, am, bs, an, bt, C, bu, bv, bw, bx, h, by, ao, Q, bz int32
	var ap, bA, aq, bB, bC, x, bD, ar, as, bE, at, bF, au, bG, c, bH int32
	var av, bI, aw, bJ, bK, d, p, R, r, ax, f, ay, az, g, bL, aA int32
	var bM, bN, aB, bO, bP, bQ, bR, aC, D, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, i, j, k, l, n, aS, y, z int32
	var aT, aU, E, aV, aW, F, aX, aY, aZ, a0, a1, a2, a3, A, G, bS int32
	var bT, bU, H, a4, a5, I, a6, a7, a8, a9, ba, bb, bc, s int32
	var bV int64
	_, _ = bw, bU
	t = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	o = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if o != 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		s = t
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		a3 = t
		goto l
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Fn9771(m, bc+10356, 1142, bc+2156)
	a = m.M
	s = t
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 10466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 98896
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, G+98279, b+32)
	a = m.M
	goto h
D:
	A = v + 2
	goto d
E:
	A = v + 3
	goto d
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = a3
	goto b
C:
	W = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto o
	}
	if l2 == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
F:
	Y = 1
	if l2 < Y {
		goto H
	}
	Z = Y
I:
	bf = m.G1
	bg = Fn9873(m, l3, l1+l2<<2, b+56, e, b+72, Z, J, bf+10466, 1)
	a = m.M
	if bg < 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		B = aa
		goto J
	}
	bh = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ab {
		goto K
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab + 1
K:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	B = ac
J:
	if 0 < l2 {
		q = B
		goto e
	}
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 72 + l2<<2
	ae = ad
M:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		A = L
		goto d
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		L = af
		N = N + 4
		ae = ag
		goto M
	}
	O = af
L:
	if uint32(l2+2) < 3 {
		q = B
		goto e
	}
	u = b + 72 + O<<2
	v = O
N:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if bk == 0 {
		A = v
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bl != 0 {
		goto O
	}
	A = v + 1
	goto d
A:
	T = l2
	goto B
i:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		s = z
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		s = z
		goto b
	}
	a3 = z
	goto l
a:
	Fn9747(m, j)
	a = m.M
	Fn9747(m, k)
	a = m.M
	Fn9747(m, n)
	a = m.M
	aS = m.G1
	Fn9771(m, aS+10356, l, aS+2156)
	a = m.M
	y = i
	z = 0
	goto i
r:
	aR = 0
	i = aO
	j = aR
	k = aP
	l = aQ
	n = aR
	goto a
f:
	bH = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[184])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aw == 0 {
		goto P
	}
	bJ = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	d = bJ
Q:
	p = 1145
	if d != 0 {
		goto R
	}
	R = 0
	i = c
	j = R
	k = R
	l = p
	n = R
	goto a
s:
	by = m.G5
	ao = 1144
	Q = 0
	if h == Q {
		aO = by
		aP = Q
		aQ = ao
		goto r
	}
	bz = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[185])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aq == 0 {
		goto S
	}
	bB = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	x = bB
T:
	bD = m.G5
	if x != 0 {
		goto U
	}
	i = bD
	j = h
	k = Q
	l = ao
	n = 0
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, w, am)
	a = m.M
	h = bx
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+98279, b)
	a = m.M
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
X:
	bq = m.G5
	if q != bq {
		c = q
		goto f
	}
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[186])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto V
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, w, am)
	a = m.M
	h = bt
	goto s
o:
	if l2 < 1 {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bo = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < aj {
		goto Z
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj + 1
Z:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	q = ak
	goto e
H:
	Z = l2
	goto I
O:
	bm = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bm == 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bn == 0 {
		goto E
	}
	ah = v + 4
	if ah != 1 {
		u = u + 16
		v = ah
		goto N
	}
	q = B
	goto e
S:
	bC = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	x = bC
	goto T
U:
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
	bE = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < at {
		c = x
		goto f
	}
	bF = m.G5
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	if au != 0 {
		c = x
		goto f
	}
	bG = m.G5
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	c = x
	goto f
P:
	bK = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	d = bK
	goto Q
R:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		aO = c
		aP = d
		aQ = p
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	f = m.Env.PyNumber_Add(m, r, o)
	a = m.M
	if f == 0 {
		i = c
		j = r
		k = d
		l = p
		n = 0
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		i = c
		j = 0
		k = d
		l = p
		n = f
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aA == 0 {
		goto ab
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+15237)
	a = m.M
	if bN != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		D = aB
		goto v
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	bP = m.G1
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+46857)
	a = m.M
	i = c
	j = g
	k = d
	l = p
	n = f
	goto a
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		y = c
		z = aL
		goto i
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	y = c
	z = aN
	goto i
ab:
	aC = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aC == 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	D = aC
	goto v
}
