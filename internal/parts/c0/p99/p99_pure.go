//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p98"
	"unsafe"
)

func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56619
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+123345, b)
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
	Fn388(m, aZ+56567, 4340, aZ+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 56619
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30434
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+123345, b+32)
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
	Fn388(m, aK+56567, h, aK+2422)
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
	a7 = Fn524(m, l3, W, b+64, L, b+80, l2, s, a6+56619, L)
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
	a2 = Fn524(m, l3, W, b+64, H, b+80, l2, s, a1+56619, H)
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
	ak = Fn410(m, R)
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
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 64914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+123345, b)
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
	Fn388(m, aZ+64858, 4369, aZ+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 64914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30434
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+123345, b+32)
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
	Fn388(m, aK+64858, h, aK+2422)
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
	a7 = Fn524(m, l3, W, b+64, L, b+80, l2, s, a6+64914, L)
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
	a2 = Fn524(m, l3, W, b+64, H, b+80, l2, s, a1+64914, H)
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
	ak = Fn410(m, R)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+123345, b)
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
	Fn388(m, aZ+51490, 4417, aZ+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30434
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+123345, b+32)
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
	Fn388(m, aK+51490, h, aK+2422)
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
	a7 = Fn524(m, l3, W, b+64, L, b+80, l2, s, a6+51538, L)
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
	a2 = Fn524(m, l3, W, b+64, H, b+80, l2, s, a1+51538, H)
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
	ak = Fn410(m, R)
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
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52273
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+123345, b)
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
	Fn388(m, aZ+52222, 5471, aZ+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 52273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30434
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+123345, b+32)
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
	Fn388(m, aK+52222, h, aK+2422)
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
	a7 = Fn524(m, l3, W, b+64, L, b+80, l2, s, a6+52273, L)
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
	a2 = Fn524(m, l3, W, b+64, H, b+80, l2, s, a1+52273, H)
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
	ak = Fn410(m, R)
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
func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 42989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 123923
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, L+123345, b)
	a = m.M
a:
	a4 = m.G1
	Fn936(m, a4+42969, 54, a4+789)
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
	i = Fn961(m, h, D, C)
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
	Fn936(m, aV+42969, aO, aV+789)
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
	a8 = Fn1068(m, l3, l1+l2<<2, b+56, b+52, l2, N, a7+42989)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 42989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 123923
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b+32)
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
	Fn912(m, d)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn912(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	bt = m.G54
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn1083(m, A, bu)
	a = m.M
	if bv != 0 {
		goto V
	}
	w = 57
c:
	Fn1084(m, A, p, o, q)
	a = m.M
	V = l
	aO = w
	goto M
H:
	bp = Fn1091(m, d)
	a = m.M
	c = bp
	goto t
I:
	bo = Fn1090(m, d)
	a = m.M
	c = bo
	goto t
V:
	S = m.G1
	Fn936(m, S+42969, 57, S+789)
	a = m.M
	Fn1079(m, A, b+72, b+76, b+68)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	bw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	B = 59
	bx = m.G54
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	v = Fn961(m, by, b+60, -2147483647)
	a = m.M
	if v == aw {
		w = B
		goto c
	}
	ax = 0
	bz = m.G5
	Fn970(m, v, ax, ax, bz)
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
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 113924
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+123345, b)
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
	Fn936(m, a0+113904, 86, a0+789)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 113924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+123345, b+32)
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
	a9 = Fn1068(m, l3, U, b+56, b+72, l2, s, a8+113924)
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
	a4 = Fn1068(m, l3, U, b+56, b+72, l2, s, a3+113924)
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
	Fn936(m, aQ+113904, f, aQ+789)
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
	Fn936(m, aJ+33491, p, aJ+789)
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
	h = *(*int32)(unsafe.Add(a, uint32(ar+907492+as<<2)+1036))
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
	n = Fn1077(m, br, bq+426, bs, i, bt, bu, bv)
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
	bu = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 123923
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+123345, b)
	a = m.M
a:
	aC = m.G1
	Fn4778(m, aC+106019, 45, aC+2490)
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
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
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
	Fn4778(m, az+106019, 46, az+2490)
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
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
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
	aG = Fn4864(m, l3, l1+l2<<2, b+64, b+60, l2, B, aF+106629)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+123345, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[27])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[28])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[26])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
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
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+123345, b)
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
	Fn5024(m, a4+15547, 302, a4+2224)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 15581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+123345, b+32)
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
	e = *(*int32)(unsafe.Add(a, uint32(ar+936884+as<<2)+2116))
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
	p = Fn5250(m, bn, bm+3171, bo, c, bp, bq, br)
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
	bd = Fn5240(m, l3, X, b+64, b+96, l2, l, bc+15581, aj)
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
	a8 = Fn5240(m, l3, X, b+64, b+96, l2, l, a7+15581, ad)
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
	Fn5024(m, aE+15547, 302, aE+2224)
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
func Fn6193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, V, aX, I, J, W, K, X, L, aY, aZ, Y, a0, Z, a1 int32
	var aa, N, a2, x, a3, a4, a5, y, ab, ac, z, ad, O, P, ae, a6 int32
	var af, a7, a8, n, a9, ag, ah, ai, ba, bb, bc, A, aj, ak, al, i int32
	var bd, be, bf, am, an, ao, bg, bh, bi, bj, ap, bk, bl, aq, ar, B int32
	var g, bm, bn, bo, bp, as, bq, br, at, Q, j, R, c, au, e, av int32
	var aw, r, d, ax, bs, bt, bu, bv, ay, az, bw, S, aA, bx, by, f int32
	var aB, aC, aD, bz, bA, bB, aE, bC, aF, bD, T, bE, aG, bF, aH, aI int32
	var aJ, aK, bG, bH, C, aL, aM, s, t, D, E, u, v, F, aN, U int32
	var o, p, q, aO, aP, k, l, aQ, aR, h, G, aS, aT, H, aU, aV int32
	var w int32
	var bI int64
	_, _, _ = a5, a9, bc
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto h
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79436
	a9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ag = n + 6331
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto F
	}
	ah = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto H
	}
	ai = n + 30434
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, n+123345, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	al = m.G1
	Fn6074(m, al+79419, 42, al+1687)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		w = h
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		w = h
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		w = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = h
	goto c
d:
	if l == 0 {
		h = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		h = k
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = k
	goto a
e:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		k = o
		l = p
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		k = o
		l = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = o
	l = p
	goto d
f:
	Fn6052(m, D)
	a = m.M
	Fn6052(m, F)
	a = m.M
	aN = m.G1
	Fn6074(m, aN+79419, E, aN+1687)
	a = m.M
	U = 0
	if v == U {
		k = U
		l = u
		goto d
	}
	o = U
	p = u
	q = v
	goto e
q:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[45])))
	bo = m.Env.PyObject_GetOptionalAttr(m, ao, bn, b+56)
	a = m.M
	if bo != 0 {
		goto J
	}
	bp = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < as {
		goto K
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = as + 1
K:
	br = m.G5
	j = br
L:
	R = 0
	c = m.Env.PyList_New(m, R)
	a = m.M
	if c != 0 {
		goto M
	}
	s = 0
	t = R
g:
	Fn6052(m, s)
	a = m.M
	D = c
	E = 48
	u = j
	v = g
	F = t
	goto f
r:
	B = 0
	D = B
	E = ar
	u = B
	v = B
	F = B
	goto f
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	bi = m.Env.PyObject_GetOptionalAttr(m, ao, bh, b+56)
	a = m.M
	if bi != 0 {
		goto N
	}
	bj = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ap {
		goto O
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ap + 1
O:
	bl = m.G5
	g = bl
	goto q
k:
	bd = m.G5
	if i == bd {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bf = m.G17
	if be != bf {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	h = i
	goto a
n:
	switch l2 + -1 {
	case 0:
		O = 0
		goto t
	case 1:
		goto Q
	default:
		goto C
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	L = 0
	aY = m.G1
	aZ = Fn6186(m, l3, l1+l2<<2, b+56, L, b+72, l2, I, aY+79436, L)
	a = m.M
	if aZ < L {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		N = Y
		goto R
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto S
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
S:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	N = aa
R:
	if l2 != 0 {
		i = N
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2 != 0 {
		i = N
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 79436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 123923
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+123345, b+32)
	a = m.M
	goto h
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto o
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto p
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if O != 0 {
		i = O
		goto k
	}
	a6 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < af {
		goto W
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = af + 1
W:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	goto s
Q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	O = z
	goto t
D:
	ag = n + 7301
	goto E
F:
	ah = 1
	goto G
H:
	ai = n + 123923
	goto I
P:
	an = m.Env.PyObject_Str(m, i)
	a = m.M
	if an != 0 {
		h = an
		goto a
	}
	ar = 44
	goto r
N:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq != 0 {
		g = aq
		goto q
	}
	ar = 46
	goto r
J:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at != 0 {
		j = at
		goto L
	}
	Q = 0
	D = Q
	E = 47
	u = Q
	v = g
	F = Q
	goto f
M:
	au = 0
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == au {
		s = au
		t = R
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
aa:
	bs = m.G31
	if d == bs {
		goto u
	}
	bt = m.G30
	if d == bt {
		goto u
	}
	bu = m.G5
	if d != bu {
		goto ab
	}
u:
	bv = m.G31
	az = base.B2i32(d == bv)
ac:
	if az == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bw <= S {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bx+S<<2))) = d
v:
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
af:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bz = m.G31
	if f == bz {
		goto m
	}
	bA = m.G30
	if f == bA {
		goto m
	}
	bB = m.G5
	if f == bB {
		goto m
	}
	aE = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto x
	}
ag:
	s = f
	t = e
	goto g
ab:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ay {
		az = ay
		goto ac
	}
	s = d
	t = e
	goto g
ad:
	by = m.Env.PyList_Append(m, c, d)
	a = m.M
	if by == 0 {
		goto v
	}
	s = d
	t = e
	goto g
x:
	if aF == 0 {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T < bD {
		goto ah
	}
	bE = m.Env.PyList_Append(m, c, f)
	a = m.M
	if bE != 0 {
		goto ag
	}
y:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	C = m.Env.PyUnicode_Join(m, bH, c)
	a = m.M
	if C != 0 {
		goto ai
	}
	D = c
	E = 48
	u = j
	v = g
	F = 0
	goto f
m:
	bC = m.G31
	aF = base.B2i32(f == bC)
	goto x
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bF+T<<2))) = f
	goto y
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		o = C
		p = j
		q = g
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		o = C
		p = j
		q = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = C
	p = j
	q = g
	goto e
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bS = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 123923
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+123345, b)
	a = m.M
b:
	a4 = m.G1
	Fn7739(m, a4+27083, 154, a4+2712)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[48])))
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
	Fn7739(m, aY+27083, w, aY+2712)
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
	Fn7739(m, ag+27083, 156, ag+2712)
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
	a8 = Fn7877(m, l3, l1+l2<<2, b+64, b+56, l2, T, a7+27508)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 27508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 123923
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, z+123345, b+32)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[49])))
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
	bs = Fn7775(m, az, br)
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
	I = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[50])))
	if I == 0 {
		goto W
	}
	by = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[51])))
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
	L = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[53])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[50])))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[51]))))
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
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[52])))
	if bC != 0 {
		goto o
	}
	bD = Fn7919(m)
	a = m.M
	if bD < 0 {
		goto n
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[50])))
	if bF == 0 {
		goto o
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51])))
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
func Fn8812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bK = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[54])))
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
	a7 = Fn8746(m, l3, l1+l2<<2, b+40, t, b+32, t, F, a6+76558, t)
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
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	if ae < 1 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bf != 20 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[56]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+961236+ag<<2)+2088))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	an = Fn8626(m, bj, b+44, -2147483648, 0)
	a = m.M
	if an != 0 {
		goto E
	}
	q = 452
	r = c
c:
	aU = m.G1
	Fn8628(m, aU+76478, q, aU+775)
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
	Fn8628(m, ab+76478, 436, ab+775)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 76558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30434
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+123345, b)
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
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	ao = Fn8619(m, k+803440, 0, bk, c, bl, bm, bn)
	a = m.M
	if ao == 0 {
		q = 454
		r = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	l = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	n = Fn8619(m, l+803456, 0, bo, c, bp, bq, br)
	a = m.M
	if n == 0 {
		q = 477
		r = c
		goto c
	}
	o = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	j = Fn8619(m, o+803472, 0, bs, c, bt, bu, bv)
	a = m.M
	if j != 0 {
		goto H
	}
	B = 494
k:
	aP = m.G1
	Fn8628(m, aP+76478, B, aP+775)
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
	e = Fn8813(m, n, L, K)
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
	Fn8628(m, aO+76478, aL, aO+775)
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
	f = Fn8814(m, j, L, K)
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
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ba, a8+78268)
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
	Fn9279(m)
	a = m.M
	Fn8947(m, a3+75283, b, a3+967)
	a = m.M
	u = H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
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
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+123345, b)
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
	Fn8947(m, a4+68306, 963, a4+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+123345, b+32)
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
	e = *(*int32)(unsafe.Add(a, uint32(ar+963908+as<<2)+uint32(_consts[80])))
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
	p = Fn9271(m, bn, bm+5617, bo, c, bp, bq, br)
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
	bd = Fn9245(m, l3, Z, b+64, O, b+96, l2, l, bc+68340, O)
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
	a8 = Fn9245(m, l3, Z, b+64, H, b+96, l2, l, a7+68340, H)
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
	Fn8947(m, aE+68306, 963, aE+967)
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
func Fn9394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59693
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+123345, b)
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
	Fn8947(m, a4+59659, 970, a4+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 59693
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+123345, b+32)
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
	d = *(*int32)(unsafe.Add(a, uint32(ar+963908+as<<2)+uint32(_consts[88])))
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
	q = Fn9271(m, bn, bm+5618, bo, c, bp, bq, br)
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
	bd = Fn9245(m, l3, Z, b+64, P, b+96, l2, n, bc+59693, P)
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
	a8 = Fn9245(m, l3, Z, b+64, I, b+96, l2, n, a7+59693, I)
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
	Fn8947(m, aE+59659, 970, aE+967)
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
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+123345, b)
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
	Fn8947(m, a4+68546, 1297, a4+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+123345, b+32)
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
	e = *(*int32)(unsafe.Add(a, uint32(ar+963908+as<<2)+uint32(_consts[97])))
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
	p = Fn9271(m, bn, bm+5627, bo, c, bp, bq, br)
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
	bd = Fn9245(m, l3, Z, b+64, O, b+96, l2, l, bc+68580, O)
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
	a8 = Fn9245(m, l3, Z, b+64, H, b+96, l2, l, a7+68580, H)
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
	Fn8947(m, aE+68546, 1297, aE+967)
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
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, B, k, Y, C, Z, D, aa, E, ab, F, ac, G, ad int32
	var H, a6, a7, I, ae, J, af, K, ag, L, ah, N, ai, l, a8, a9 int32
	var ba, O, bb, bc, aj, P, ak, Q, bd, al, am, R, e, f, be, bf int32
	var bg, bh, an, ao, n, S, T, U, V, W, ap, bi, aq, ar, o, bj int32
	var bk, as, at, au, av, c, aw, ax, ay, az, aA, bl, g, bm, bn, bo int32
	var bp, bq, p, aB, aC, h, aD, aE, aF, aG, aH, aI, d, q, aJ, aK int32
	var r, aL, aM, s, aN, aO, t, aP, aQ, u, aR, aS, i, v, br, bs int32
	var bt, w, aT, aU, x, aV, aW, y, aX, aY, z, aZ, a0, A, a1, a2 int32
	var a3, j int32
	var a4, bu, bv, bw int64
	_, _, _ = ba, bj, bt
	X = 0
	a5 = m.G0
	b = a5 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	B = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == X {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto p
	}
	Y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, l+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a3 = m.G1
	Fn8947(m, a3+59778, 1301, a3+967)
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
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 59812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+123345, b+32)
	a = m.M
	goto b
A:
	i = f + 2
	goto a
B:
	i = f + 3
	goto a
e:
	ao = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[101])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[102])))
	if ap < 1 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bi != 88 {
		goto u
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[102]))) = ar
	o = *(*int32)(unsafe.Add(a, uint32(aq+963908+ar<<2)+uint32(_consts[103])))
	base.MemoryFill(m, o, int32(0), int32(88))
	bj = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
C:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
H:
	bl = m.G2
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	p = Fn9271(m, bm, bl+5628, bn, c, bo, bp, bq)
	a = m.M
	if p == 0 {
		h = c
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		d = p
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		aI = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		j = d
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto d
w:
	aj = (1 - l2) & 3
	if aj == 0 {
		R = l2
		goto I
	}
	P = b + 96 + l2<<2
	ak = aj
	Q = l2
J:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		i = Q
		goto a
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		P = P + 4
		ak = am
		Q = al
		goto J
	}
	R = al
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	e = b + 96 + R<<2
	f = R
K:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be == 0 {
		i = f
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bf != 0 {
		goto L
	}
	i = f + 1
	goto a
x:
	O = 0
	bb = m.G1
	bc = Fn9245(m, l3, Y, b+64, O, b+96, l2, k, bb+59812, O)
	a = m.M
	if bc < O {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = 0
	a6 = m.G1
	a7 = Fn9245(m, l3, Y, b+64, H, b+96, l2, k, a6+59812, H)
	a = m.M
	if a7 < H {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	bg = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bh == 0 {
		goto B
	}
	an = f + 4
	if an != 5 {
		e = e + 16
		f = an
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = aI
	goto f
k:
	aD = m.G1
	Fn8947(m, aD+59778, 1301, aD+967)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		d = 0
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	aG = 0
	if aF != 0 {
		d = aG
		goto f
	}
	aH = h
	aI = aG
	goto v
u:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+152))
	as = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if as != 0 {
		c = as
		goto C
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
	goto k
}
func Fn9442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, n+123345, b)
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
	Fn8947(m, a4+47378, 1532, a4+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 47412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+123345, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[110])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[111])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bj != 32 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[111]))) = as
	e = *(*int32)(unsafe.Add(a, uint32(ar+963908+as<<2)+uint32(_consts[112])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	p = Fn9271(m, bn, bm+5633, bo, c, bp, bq, br)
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
	bd = Fn9245(m, l3, Z, b+64, P, b+96, l2, l, bc+47412, P)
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
	a8 = Fn9245(m, l3, Z, b+64, I, b+96, l2, l, a7+47412, I)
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
	Fn8947(m, aE+47378, 1532, aE+967)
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
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10033(m, l0)
	a = m.M
	goto j
a:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bL == 0 {
		goto b
	}
	aK = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, aK+14406, e, aK+1738)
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
	Fn10214(m, l, b+20, b+16, b+12)
	a = m.M
	Fn10204(m, l, b+32, b+28, b+24)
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
	Fn10215(m, l, bz, bA, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10050(m, l, bC, bD, bE)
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
	m.Env.PyErr_SetString(m, aR, aP+78268)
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
	ah = Fn10201(m, l0, bh, b+36)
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
	Fn10215(m, l, bF, bG, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9988(m, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9988(m, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9988(m, bK)
	a = m.M
	d = l
	e = 216
	goto a
}
func Fn10992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = Fn10947(m, l3, l1+l2<<2, b+64, b+80, W, B, a0+41729)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 41729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+123345, b+32)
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
	Fn10781(m, aY+41683, 351, aY+933)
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
	Fn10781(m, aH+41683, o, aH+933)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 41729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+123345, b)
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
	bi = m.Env.Py_EnterRecursiveCall(m, bh+19374)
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
	m.Env.PyErr_SetString(m, bm, bk+55649)
	a = m.M
	f = N
	g = e
	goto b
}
func Fn10994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = Fn10947(m, l3, l1+l2<<2, b+64, b+80, W, B, a0+36848)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 36848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+123345, b+32)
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
	Fn10781(m, aY+36802, 361, aY+933)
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
	o = 363
a:
	aH = m.G1
	Fn10781(m, aH+36802, o, aH+933)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 36848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+123345, b)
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
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[126])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto V
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = be
W:
	p = 364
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
	bi = m.Env.Py_EnterRecursiveCall(m, bh+19374)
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
	m.Env.PyErr_SetString(m, bm, bk+55649)
	a = m.M
	f = N
	g = e
	goto b
}
func Fn11029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a4, b, C, l, X, D, Y, E, Z, F, aa, G, ab, H, ac int32
	var a5, a6, I, ad, J, ae, K, af, L, ag, N, ah, n, a7, a8, a9 int32
	var ba, bb, ai, O, aj, P, bc, ak, al, Q, f, g, bd, be, bf, bg int32
	var am, an, o, R, S, T, U, V, ao, bh, ap, aq, e, bi, bj, ar int32
	var as, at, au, c, av, aw, ax, ay, az, bk, h, bl, bm, bn, bo, bp int32
	var p, aA, aB, i, aC, aD, aE, aF, aG, aH, d, q, aI, aJ, r, aK int32
	var aL, s, aM, aN, t, aO, aP, u, aQ, aR, j, v, bq, br, bs, w int32
	var aS, aT, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, a2, k int32
	var a3, bt, bu, bv, B int64
	_, _, _ = a9, bi, bs
	W = 0
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	C = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, n+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a2 = m.G1
	Fn10781(m, a2+68483, 735, a2+933)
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
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, v+123345, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	an = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[130])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[131])))
	if ao < 1 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bh != 32 {
		goto u
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[131]))) = aq
	e = *(*int32)(unsafe.Add(a, uint32(ap+978324+aq<<2)+3152))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	bi = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = az + 1
H:
	bk = m.G2
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	p = Fn10980(m, bl, bk+6703, bm, c, bn, bo, bp)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		d = p
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		k = d
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ai = (1 - l2) & 3
	if ai == 0 {
		Q = l2
		goto I
	}
	O = b + 96 + l2<<2
	aj = ai
	P = l2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if bc == 0 {
		j = P
		goto a
	}
	ak = P + 1
	al = aj + -1
	if al != 0 {
		O = O + 4
		aj = al
		P = ak
		goto J
	}
	Q = ak
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + Q<<2
	g = Q
K:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		j = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	ba = m.G1
	bb = Fn10947(m, l3, X, b+64, b+96, l2, l, ba+68580)
	a = m.M
	if bb < 0 {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto e
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	a5 = m.G1
	a6 = Fn10947(m, l3, X, b+64, b+96, l2, l, a5+68580)
	a = m.M
	if a6 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	goto t
L:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto B
	}
	am = g + 4
	if am != 5 {
		f = f + 16
		g = am
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = aH
	goto f
k:
	aC = m.G1
	Fn10781(m, aC+68483, 735, aC+933)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		d = 0
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 0
	if aE != 0 {
		d = aF
		goto f
	}
	aG = i
	aH = aF
	goto v
u:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ar = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto C
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		i = as
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	i = au
	goto k
}
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, s, P, C, Q, D, R, aU, aV, E, S, F, T int32
	var t, aW, aX, aY, aZ, a0, U, G, H, V, a1, W, X, I, h, i int32
	var a2, a3, a4, a5, Y, a6, k, l, a7, a8, a9, Z, aa, ab, ba, bb int32
	var u, bc, bd, n, ac, ad, ae, be, J, bf, o, af, ag, bg, bh, bi int32
	var ah, d, bj, ai, bk, aj, bl, bm, e, v, ak, bn, bo, K, L, al int32
	var am, an, ao, p, ap, j, aq, ar, c, as, at, au, av, bp, bq, br int32
	var bs, aw, ax, ay, az, bt, aA, bu, aB, bv, bw, bx, by, aC, aD, aE int32
	var bz, aF, aG, w, N, aH, f, aI, g, x, aJ, aK, y, aL, aM, q int32
	var z, bA, bB, bC, A, aN, aO, B, aP, aQ, aR, r int32
	var bD int64
	_, _ = aY, bC
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bD = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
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
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto l
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 5121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+123345, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn11106(m, aR+5104, 47, aR+2272)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 5121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30434
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+123345, b+32)
	a = m.M
	goto c
C:
	q = h + 2
	goto b
D:
	q = h + 3
	goto b
f:
	a6 = m.G31
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == l {
		goto m
	}
	a7 = m.G30
	if l == a7 {
		goto m
	}
	a8 = m.G5
	if l != a8 {
		goto E
	}
m:
	a9 = m.G31
	aa = base.B2i32(l == a9)
F:
	if aa == 0 {
		goto G
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	u = 49
	bc = m.G25
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = Fn11117(m, bd, b+60, -2147483647)
	a = m.M
	if n == ab {
		f = u
		goto a
	}
	Fn11178(m, n)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		f = u
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = u
a:
	aI = m.G1
	Fn11106(m, aI+5104, f, aI+2272)
	a = m.M
H:
	g = 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		r = g
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		r = g
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = g
	goto e
n:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto I
	}
	G = l2
	H = b + 72 + l2<<2
	V = U
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a1 == 0 {
		q = G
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
	h = I
	i = b + 72 + I<<2
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2 == 0 {
		q = h
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a3 != 0 {
		goto L
	}
	q = h + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn11177(m, l3, P, b+56, b+72, l2, s, aZ+5121)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto n
k:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aU = m.G1
	aV = Fn11177(m, l3, P, b+56, b+72, l2, s, aU+5121)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto l
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a5 == 0 {
		goto D
	}
	Y = h + 4
	if Y != 2 {
		h = Y
		i = i + 16
		goto K
	}
	goto f
E:
	Z = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= Z {
		aa = Z
		goto F
	}
	f = 48
	goto a
G:
	ae = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[140])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[141])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if o == 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
	d = o
o:
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto R
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = bl
S:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto T
	}
	if 1073741823 < v {
		goto p
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G43
	if bn == bo {
		goto U
	}
	p = e
	ap = b + 60
	j = 0
	aq = -2147483648
V:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn11117(m, p, ap, aq)
	a = m.M
	if j == ar {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if c != 0 {
		goto W
	}
	f = 55
	goto a
Q:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto r
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ag, bh)
	a = m.M
	if bi != 0 {
		goto X
	}
	f = 55
	goto a
r:
	ah = Fn11122(m, J)
	a = m.M
	if ah != 0 {
		d = ah
		goto o
	}
	f = 55
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
R:
	bm = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bm
	goto S
s:
	if 1073741823 < N {
		g = w
		goto g
	}
	aH = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		g = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = w
	goto g
t:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Y
	}
	g = c
	goto g
u:
	aE = m.G1
	Fn11106(m, aE+5104, aD, aE+2272)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	N = bz
	goto s
v:
	if az != 0 {
		goto t
	}
	bt = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[143])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if aB == 0 {
		goto Z
	}
	bv = m.G30
	bw = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, bv)
	a = m.M
	aC = bw
aa:
	if 0 <= aC {
		goto t
	}
	aD = 57
	goto u
T:
	if 1073741823 < v {
		goto w
	}
	ax = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ay = m.G1
	Fn11106(m, ay+5104, 55, ay+2272)
	a = m.M
	goto H
U:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ab:
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ac:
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
	p = K
	ap = b + 56
	j = L
	aq = 1
	goto V
W:
	bp = m.G31
	if k == bp {
		goto y
	}
	bq = m.G30
	if k == bq {
		goto y
	}
	br = m.G5
	if k != br {
		goto ad
	}
y:
	bs = m.G31
	az = base.B2i32(k == bs)
	goto v
ad:
	aw = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aw {
		az = aw
		goto v
	}
	aD = 56
	goto u
Z:
	bx = m.G30
	by = m.Env.PyObject_SetAttr(m, c, aA, bx)
	a = m.M
	aC = by
	goto aa
Y:
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	w = c
	N = aG
	goto s
}
func Fn12622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+123345, b)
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
	Fn12445(m, a4+68241, 355, a4+903)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 68340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+123345, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[147])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[148])))
	if aq < 1 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bj != 44 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[148]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+991460+as<<2)+2632))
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
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	q = Fn12597(m, bn, bm+7696, bo, c, bp, bq, br)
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
	bd = Fn12564(m, l3, Z, b+64, P, b+96, l2, n, bc+68340, P)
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
	a8 = Fn12564(m, l3, Z, b+64, I, b+96, l2, n, a7+68340, I)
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
	Fn12445(m, aE+68241, 355, aE+903)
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
func Fn12655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 73337
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+123345, b)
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
	Fn12445(m, a0+73294, 614, a0+903)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 73337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, x+123345, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[156])))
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
	Fn12445(m, aQ+73294, f, aQ+903)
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
	a9 = Fn12564(m, l3, U, b+64, F, b+56, l2, s, a8+73337, F)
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
	a4 = Fn12564(m, l3, U, b+64, C, b+56, l2, s, a3+73337, C)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[157])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[158])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[159])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[160])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[161])))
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
func Fn12799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[163])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 82969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 123923
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+123345, b)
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
	Fn12714(m, ah+82962, 398, ah+3029)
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
	Fn12714(m, aU+82962, 405, aU+3029)
	a = m.M
	o = 0
	goto p
j:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[167])))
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
	br = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[165])))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[166])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[168])))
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
	j = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[169])))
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
	aj = Fn12720(m, I)
	a = m.M
	if aj == 0 {
		goto a
	}
	f = aj
	goto j
l:
	ab = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[165])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[166])))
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
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[164])))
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
	a3 = Fn12760(m, l3, l1+l2<<2, b+80, b+64, l2, B, a2+82969)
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
	q = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 82969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+123345, b+32)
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
	ar = Fn12720(m, J)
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
func Fn13142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 58689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+123345, b)
	a = m.M
b:
	aZ = m.G1
	Fn13086(m, aZ+58649, 24, aZ+1379)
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
	Fn13086(m, aV+58649, c, aV+1379)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[173])))
	g = Fn13078(m, bh)
	a = m.M
	if g == 0 {
		c = y
		goto a
	}
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[174])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	n = Fn13089(m, l, aj, ak)
	a = m.M
	Fn13069(m, J)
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
	Fn13134(m, n)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[171])))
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
	a3 = Fn13133(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, a2+58689, G)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 58689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+123345, b+32)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[173])))
	i = Fn13078(m, bx)
	a = m.M
	if i == 0 {
		c = A
		goto a
	}
	by = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[174])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	p = Fn13089(m, o, aH, aI)
	a = m.M
	Fn13069(m, N)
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
	Fn13134(m, p)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[172])))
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
func Fn13390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bN = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[177])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 123923
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+123345, b)
	a = m.M
b:
	Q = m.G1
	Fn13203(m, Q+102360, 323, Q+2568)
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
	Fn13203(m, aS+102360, d, aS+2568)
	a = m.M
	p = 0
	goto e
f:
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[180])))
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
	i = Fn13193(m, r, Y, Z)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[178])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[179])))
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
	aY = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, z, aX+103078, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+123345, b+32)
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
	P = Fn13206(m, B)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[183])))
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
	af = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[181])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[178])))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[182])))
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
	an = Fn13206(m, E)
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
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[184])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[185])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[186])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[187])))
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
func Fn13539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 51432
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	W = p + 6331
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
	Y = p + 30434
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+123345, b)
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
	Fn13446(m, af+51396, 195, af+2870)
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
	Fn13446(m, aZ+51396, k, aZ+2870)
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
	ba = Fn13492(m, l3, l1+l2<<2, b+32, c, b+24, Q, D, a9+51432, 1)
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
	W = p + 7301
	goto H
I:
	X = 1
	goto J
K:
	Y = p + 123923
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
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[188])))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[189])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[190])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[191])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[192])))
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
	as = Fn13448(m, J)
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
func Fn13741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bE = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[194])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 85083
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	a8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ac = l + 6331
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
	bb = m.Env.PyErr_Format(m, ba, l+123345, b)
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
	Fn13657(m, aY+85045, 135, aY+1762)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 85083
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30434
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+123345, b+32)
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[195])))
	if bd == 0 {
		goto q
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[196])))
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
	Fn13719(m, bh, 0)
	a = m.M
	j = ag
	k = d
b:
	aI = m.G1
	Fn13657(m, aI+85045, j, aI+1762)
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
	a1 = Fn13703(m, l3, l1+l2<<2, b+64, b+80, l2, D, a0+85083)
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
	ac = l + 7301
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
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[197])))
	L = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[198])))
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
	ar = Fn13652(m, o, ap, aq)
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
	ak = Fn13659(m, L)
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
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[196])))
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
	Fn13657(m, aG+85045, 140, aG+1762)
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
