//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p110"
	"unsafe"
)

func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a8, b, T, n, U, A, V, B, W, C, X, D, a9, ba, E int32
	var Y, F, Z, G, aa, o, bb, bc, bd, H, be, bf, ab, ac, I, J int32
	var bg, K, L, h, i, bh, bi, bj, bk, ad, p, j, bl, ae, af, N int32
	var ag, ah, O, ai, aj, ak, al, bm, e, bn, am, bo, an, bp, bq, f int32
	var br, ao, bs, ap, bt, bu, c, aq, ar, bv, P, bw, as, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, at, g, au, av, aw, ax, bG, bH, bI, q int32
	var ay, az, aA, aB, r, Q, bJ, bK, bL, aC, aD, bM, bN, d, aE, aF int32
	var aG, bO, aH, bP, bQ, bR, bS, s, aI, aJ, aK, bT, bU, k, aL, aM int32
	var aN, aO, aP, aQ, aR, R, aS, aT, aU, t, aV, aW, u, aX, aY, v int32
	var aZ, a0, l, w, bV, bW, bX, x, a1, a2, y, a3, a4, z, a5, a6 int32
	var a7 int32
	var bY, bZ int64
	_, _, _ = bd, bS, bX
	S = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	if l3 == S {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 88664
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29262
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+106450, b+16)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	a7 = m.G1
	Fn1332(m, a7+88634, 87, a7+2799)
	a = m.M
f:
	m.G0 = b + 112
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 88664
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 29262
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, w+106450, b+48)
	a = m.M
	goto d
B:
	l = i + 2
	goto c
C:
	l = i + 3
	goto c
D:
	l = l2 + J
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = m.Env.PyObject_HasAttrWithError(m, p, j)
	a = m.M
	switch bl + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	af = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ag {
		e = N
		goto s
	}
	aj = N
	ak = ag
	al = af + 916800
G:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + 1
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	e = bm
s:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto H
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, p, am)
	a = m.M
	f = bp
I:
	if f == 0 {
		goto a
	}
	br = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ap == 0 {
		goto J
	}
	bt = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bt
K:
	if c != 0 {
		goto L
	}
	s = f
M:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ == 0 {
		R = s
		goto k
	}
a:
	aS = m.G1
	Fn1332(m, aS+88634, 92, aS+2799)
	a = m.M
	if e == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto f
t:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		L = l2
		goto N
	}
	I = b + 80 + l2<<2
	J = 0
O:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		goto D
	}
	K = J + 1
	if ac^K != 3 {
		I = I + 4
		J = K
		goto O
	}
	L = l2 + K
N:
	if uint32(l2) < 3 {
		goto g
	}
	h = b + 80 + L<<2
	i = L
P:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh == 0 {
		l = i
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bi != 0 {
		goto Q
	}
	l = i + 1
	goto c
y:
	H = 0
	be = m.G1
	bf = Fn1408(m, l3, U, b+96, H, b+80, l2, n, be+88664, H)
	a = m.M
	if bf < H {
		goto d
	}
	goto t
p:
	if l2 != 3 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	a9 = m.G1
	ba = Fn1408(m, l3, U, b+96, D, b+80, l2, n, a9+88664, D)
	a = m.M
	if ba < D {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto q
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto r
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bj == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bk == 0 {
		goto C
	}
	ad = i + 4
	if ad != 3 {
		h = h + 16
		i = ad
		goto P
	}
	goto g
F:
	ah = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		e = O
		goto s
	}
	aj = O
	ak = ai
	al = ah + 916804
	goto G
E:
	ae = m.G1
	Fn1332(m, ae+88634, 88, ae+2799)
	a = m.M
	goto h
H:
	bq = m.Env.PyObject_GetAttr(m, p, am)
	a = m.M
	f = bq
	goto I
J:
	bu = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bu
	goto K
k:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto a
	}
	R = c
	goto k
X:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bT = m.G4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	k = Fn1326(m, bU, b+100, -2147483647, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if k == 0 {
		goto a
	}
	aN = 0
	Fn1364(m, k, aN, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP == 0 {
		R = k
		goto k
	}
	goto a
L:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[6])))
	if P == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[7])))
	switch as + -128 {
	case 0:
		goto Z
	default:
		at = as
	case 2:
		goto aa
	}
ab:
	if at&1 == 0 {
		goto o
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[7]))))
	if bG&2 == 0 {
		goto ae
	}
	bH = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, e, g, 0)
	a = m.M
	q = bH
af:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		d = q
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		d = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = q
b:
	if d == 0 {
		goto n
	}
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
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G33
	if aG == bO {
		goto X
	}
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aH+29027, b)
	a = m.M
	s = d
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aA = b + 96 | 4
	aB = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[8])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[9])))
	if Q != bJ {
		goto ag
	}
	aC = 24
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(r+aC)))
	if aD == 0 {
		goto x
	}
	bM = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, aA, -2147483645, 0)
	a = m.M
	d = bM
	goto b
Y:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[8])))
	if bA != 0 {
		goto o
	}
	bB = Fn1424(m)
	a = m.M
	if bB < 0 {
		goto n
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[6])))
	if bD == 0 {
		goto o
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[7])))
	at = bF
	goto ab
aa:
	by = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b+96, 2, 0)
	a = m.M
	d = by
	goto b
Z:
	bx = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, b+96, 2)
	a = m.M
	d = bx
	goto b
ae:
	bI = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	q = bI
	goto af
x:
	bN = m.Env.PyObject_VectorcallDict(m, r, aA, int32(-2147483645), int32(0))
	a = m.M
	d = bN
	goto b
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+85)))
	if bK&8 == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aC = bL
	goto ah
}
func Fn1649(m *base.Module) int32 {
	a := m.M
	var ab, b, z, c, q, ac, ad, ae, af, ag, A, r, ah, ai, aj, ak int32
	var al, B, s, am, an, ao, ap, aq, C, o, ar, as, at, au, av, aw int32
	var ax, D, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, E, p, aI int32
	var aJ, aK, aL, aM, aN, aO, F, l, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, G, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, H, n, bc, bd, be, bf, bg, bh, bi, bj, I, t, bk, bl, bm int32
	var bn, bo, J, u, bp, bq, br, bs, bt, K, v, bu, bv, bw, bx, by int32
	var L, i, bz, bA, bB, bC, bD, N, bE, bF, bG, bH, bI, O, j, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, P, d, bU, bV, bW, bX int32
	var bY, Q, R, bZ, b0, b1, b2, b3, b4, b5, b6, S, e, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, T, h, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, U, f, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, V, W, X, x, Y, y int32
	var Z, aa, w int32
	var cM, cN int64
	ab = m.G0
	b = ab - 144
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	q = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	A = Fn1660(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = A
	if A == 0 {
		goto a
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	B = Fn1660(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))) = B
	if B == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	C = Fn1660(m, b+68, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	D = Fn1660(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	E = Fn1660(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	F = Fn1660(m, b+56, b+80, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	G = Fn1660(m, b+52, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	H = Fn1660(m, b+48, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	I = Fn1660(m, b+44, b+80, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66]))) = I
	if I == 0 {
		goto a
	}
	t = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	J = Fn1660(m, b+40, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70]))) = J
	if J == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	K = Fn1660(m, b+36, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	L = Fn1660(m, b+32, b+80, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bI
	O = Fn1660(m, b+28, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	P = Fn1660(m, b+24, b+80, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cM
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	S = Fn1660(m, b+20, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	cN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cN
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	T = Fn1660(m, b+16, b+80, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	U = Fn1660(m, b+12, b+80, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	V = Fn1660(m, b+8, b+80, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	x = 0
	if X == x {
		aa = x
		goto c
	}
	w = x
b:
	m.G0 = b + 144
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		w = z
		goto b
	}
	y = -1
	Z = Y + y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		w = y
		goto b
	}
	aa = y
	goto c
}
func Fn1898(m *base.Module) int32 {
	a := m.M
	var af, b, C, c, d, ag, ah, ai, aj, ak, al, am, an, D, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, E, s, aC, aD int32
	var aE, aF, aG, F, t, aH, aI, aJ, aK, aL, G, j, aM, aN, aO, aP int32
	var aQ, aR, H, u, aS, aT, aU, aV, aW, I, v, aX, aY, aZ, a0, a1 int32
	var J, g, a2, a3, a4, a5, a6, a7, a8, K, k, a9, ba, bb, bc, bd int32
	var be, L, h, bf, bg, bh, bi, bj, bk, bl, N, l, bm, bn, bo, bp int32
	var bq, br, O, w, bs, bt, bu, bv, bw, P, n, bx, by, bz, bA, bB int32
	var bC, Q, f, bD, bE, bF, bG, bH, bI, bJ, bK, R, x, bL, bM, bN int32
	var bO, bP, S, o, bQ, bR, bS, bT, bU, bV, T, y, bW, bX, bY, bZ int32
	var b0, U, i, b1, b2, b3, b4, b5, b6, b7, V, p, b8, b9, ca, cb int32
	var cc, cd, W, q, ce, cf, cg, ch, ci, cj, X, e, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, Y, r, cx, cy, cz, cA, cB int32
	var cC, Z, aa, ab, A, ac, B, ad, ae, z int32
	var cD int64
	af = m.G0
	b = af - 192
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	cD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	E = Fn1915(m, b+92, b+96, aA, az, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	F = Fn1915(m, b+88, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	G = Fn1915(m, b+84, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	H = Fn1915(m, b+80, b+96, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	I = Fn1915(m, b+76, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164]))) = I
	if I == 0 {
		goto a
	}
	v = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	J = Fn1915(m, b+72, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	K = Fn1915(m, b+68, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	L = Fn1915(m, b+64, b+96, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	N = Fn1915(m, b+60, b+96, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	O = Fn1915(m, b+56, b+96, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187]))) = O
	if O == 0 {
		goto a
	}
	w = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	P = Fn1915(m, b+52, b+96, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	Q = Fn1915(m, b+48, b+96, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	R = Fn1915(m, b+44, b+96, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201]))) = R
	if R == 0 {
		goto a
	}
	x = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	S = Fn1915(m, b+40, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205]))) = S
	if S == 0 {
		goto a
	}
	o = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	T = Fn1915(m, b+36, b+96, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[211])))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212])))
	U = Fn1915(m, b+32, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	V = Fn1915(m, b+28, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	W = Fn1915(m, b+24, b+96, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225])))
	X = Fn1915(m, b+20, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[226]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	Y = Fn1915(m, b+16, b+96, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))) = Y
	if Y == 0 {
		goto a
	}
	r = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236])))
	Z = Fn1915(m, b+12, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[237]))) = Z
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		z = 0
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	A = 0
	if ab == A {
		ae = A
		goto c
	}
	z = A
b:
	m.G0 = b + 192
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ae
	goto b
a:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		z = C
		goto b
	}
	B = -1
	ad = ac + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		z = B
		goto b
	}
	ae = B
	goto c
}
func Fn2237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cf, b, c, cg, ch, aH, ci, cj, ck, l, aI, cl, cm, cn, I, co int32
	var cp, aJ, aK, J, cq, aL, K, L, aM, aN, aO, cr, an, i, n, cs int32
	var aP, ct, ao, aQ, ap, aR, aq, aS, ar, u, aT, as, aU, aV, cu, cv int32
	var cw, v, aW, aX, aY, aZ, a0, d, f, a1, a2, a3, cx, cy, a4, a5 int32
	var N, a6, cz, a7, at, a8, a9, x, cA, cB, cC, cD, au, ba, bb, bc int32
	var cE, cF, cG, O, bd, av, be, bf, aw, bg, y, z, bh, bi, P, e int32
	var bj, bk, cH, ax, j, A, bl, cI, cJ, bm, bn, bo, bp, bq, B, C int32
	var Q, br, bs, R, bt, bu, bv, cK, ay, cL, D, bw, bx, cM, cN, cO int32
	var by, h, cP, bz, cQ, bA, cR, cS, g, az, bB, bC, bD, o, aA, bE int32
	var cT, bF, aB, bG, cU, bH, cV, cW, aC, aD, bI, bJ, bK, bL, bM, w int32
	var E, bN, bO, bP, bQ, bR, bS, bT, bU, S, bV, bW, F, G, H, bX int32
	var bY, bZ, b0, aE, cX, b1, b2, cY, cZ, c0, T, U, V, W, X, Y int32
	var Z, b3, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, b4, b5 int32
	var p, q, r, s, t, b6, b7, b8, b9, ca, cb, cc, cd, k, aF, c1 int32
	var ce, am, aG int32
	_, _, _, _ = cn, cD, cG, c0
	cf = m.G0
	b = cf - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cg {
	case 0:
		goto L
	case 1:
		goto M
	default:
		aG = 0
	}
r:
	m.G0 = b + 64
	return aG
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2082(m, l0)
	a = m.M
	aG = am
	goto r
a:
	aF = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == aF {
		am = aF
		goto c
	}
	ce = m.G1
	Fn2226(m)
	a = m.M
	Fn2071(m, ce+37198, k, ce+2406)
	a = m.M
	am = aF
	goto c
d:
	if p == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if s == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if t == 0 {
		k = r
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		k = r
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = r
	goto a
s:
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b4 {
		p = ag
		q = ah
		r = ai
		s = ak
		t = al
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b5
	if b5 != 0 {
		p = ag
		q = ah
		r = ai
		s = ak
		t = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	p = ag
	q = ah
	r = ai
	s = ak
	t = al
	goto d
l:
	if ad == 0 {
		p = aa
		q = ab
		r = ac
		s = ae
		t = af
		goto d
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
	goto s
e:
	b3 = 0
	aa = d
	ab = b3
	ac = Y
	ad = f
	ae = b3
	af = Z
	goto l
f:
	aa = 0
	ab = T
	ac = U
	ad = V
	ae = W
	af = X
	goto l
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aE = 0
	cX = Fn2165(m)
	a = m.M
	if cX == aE {
		goto N
	}
	T = j
	U = P
	V = f
	W = 0
	X = aE
	goto f
b:
	bX = 0
	T = bX
	U = F
	V = G
	W = bX
	X = H
	goto f
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G13
	if a3 == cx {
		goto O
	}
	cy = m.G11
	if a3 != cy {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 != 2 {
		x = a4
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		a7 = a5
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a6 + 1
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = cz
Q:
	at = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 <= 1073741823 {
		bf = N
		aw = at
		bg = a8
		goto x
	}
	y = N
	z = at
y:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		B = y
		C = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi == 0 {
		bo = d
		bp = y
		bq = z
		goto z
	}
	B = y
	C = z
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	if Q == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if R == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[238])))
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[239])))
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ay, cL)
	a = m.M
	if D == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		h = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	h = D
A:
	cP = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[240])))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bA == 0 {
		goto S
	}
	cR = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, h, bz)
	a = m.M
	g = cR
T:
	az = 569
	if g != 0 {
		goto U
	}
	bB = 0
	T = h
	U = az
	V = f
	W = bB
	X = bB
	goto f
h:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		am = aY
		goto c
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	am = a0
	goto c
C:
	aU = m.T0[as].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aU != 0 {
		d = aU
		f = u
		a1 = aT
		a2 = as
		goto v
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		v = u
		goto h
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn2093(m, aV, cv)
	a = m.M
	if cw != 0 {
		goto V
	}
	F = 570
	G = u
	H = 0
	goto b
o:
	cs = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if an != cs {
		goto W
	}
	if aP <= n {
		v = i
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(ct+n<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aQ < 1073741824 {
		aq = ao
		aS = aQ
		goto D
	}
	ar = ao
E:
	d = ar
	f = i
	a1 = n + 1
	a2 = 0
	goto v
M:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	if l2 != 0 {
		goto X
	}
	F = 569
	G = L
	H = aM
	goto b
L:
	ch = m.G5
	if l2 == ch {
		goto Y
	}
	aH = 569
	if l2 == 0 {
		k = aH
		goto a
	}
	ci = m.G1
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetString(m, ck, ci+38840)
	a = m.M
	k = aH
	goto a
Y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		aI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aI + 98260
		cl = m.G43
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aI+10711, b)
		a = m.M
		k = 570
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	co = m.G11
	if I == co {
		goto Z
	}
	cp = m.G13
	if I != cp {
		goto aa
	}
Z:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		an = I
		i = l
		n = aJ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aK + 1
	an = I
	i = l
	n = aJ
	goto o
aa:
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if J == 0 {
		k = 570
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cq)+112))
	if aL != 0 {
		u = J
		aT = -1
		as = aL
		goto C
	}
	K = 0
	ag = K
	ah = K
	ai = 570
	aj = J
	ak = K
	al = K
	goto s
X:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aO != 0 {
		u = L
		aT = aN
		as = aO
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = cr
	i = L
	n = aN
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
	ar = aq
	goto E
W:
	if aP <= n {
		v = i
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i+n<<2+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		ar = ap
		goto E
	}
	aq = ap
	aS = aR
	goto D
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	v = u
	goto h
z:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	B = bp
	C = bq
	goto g
P:
	P = 570
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ab
	}
	Y = P
	Z = 0
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bg + 1
	y = bf
	z = aw
	goto y
ac:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bd + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= be {
		y = O
		z = av
		goto y
	}
	bf = O
	aw = av
	bg = be
	goto x
w:
	if x < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cA = m.G1
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+106534, b+16)
	a = m.M
	Y = 570
	Z = 0
	goto e
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 == 2 {
		goto ac
	}
	x = a9
	goto w
ae:
	au = 0
	ba = 570
	if x < au {
		Y = ba
		Z = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bb = m.G1
	if x == 1 {
		goto af
	}
	bc = 29262
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + bc
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, bb+55352, b+32)
	a = m.M
	Y = ba
	Z = au
	goto e
af:
	bc = 107070
	goto ag
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cH)+112))
	j = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		bY = 0
		goto t
	}
	A = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if A == 0 {
		bY = 1
		goto t
	}
	bl = 0
	cI = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cJ = Fn2166(m, cI, 2)
	a = m.M
	if cJ < bl {
		aa = bl
		ab = j
		ac = P
		ad = f
		ae = A
		af = e
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		B = j
		C = A
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		B = j
		C = A
		goto g
	}
	bo = e
	bp = j
	bq = A
	goto z
G:
	F = 569
	G = f
	H = 0
	goto b
R:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ah
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, bx, cN)
	a = m.M
	if cO == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	by = Fn2074(m, ay)
	a = m.M
	if by == 0 {
		goto G
	}
	h = by
	goto A
S:
	cS = m.Env.PyObject_GetAttr(m, h, bz)
	a = m.M
	g = cS
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		F = az
		G = f
		H = g
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bE {
		bF = aA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE + 1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = cT
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bF
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bG {
		bH = aB
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = cU
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bH
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G32
	if cV == cW {
		goto ak
	}
	bM = b + 60
	w = 0
	E = g
	bN = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bO = Fn2063(m, E, bM, bN)
	a = m.M
	if w == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto I
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bO != 0 {
		goto am
	}
	F = az
	G = f
	H = 0
	goto b
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bI + 1
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	bM = b + 56
	w = aD
	E = aC
	bN = 2
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = bO
	goto r
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	b1 = m.G1
	if j != 0 {
		goto ap
	}
	b2 = 29262
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1 + b2
	cY = m.G34
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, b1+55352, b+48)
	a = m.M
	T = j
	U = P
	V = f
	W = 0
	X = aE
	goto f
ap:
	b2 = 107070
	goto aq
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, al, bt, G, am, U, an, V, ao, W, bu, bv, X, ap, Y int32
	var aq, H, bw, bx, by, Z, bz, bA, ar, aa, ab, as, bB, at, au, ac int32
	var v, w, bC, bD, bE, bF, av, aw, h, c, bG, ad, bH, x, ax, ay int32
	var bI, bJ, bK, az, p, aA, aB, aC, bL, I, aD, bM, aE, bN, aF, bO int32
	var bP, i, J, j, bQ, aG, bR, aH, bS, bT, q, d, aI, aJ, aK, aL int32
	var bU, bV, bW, bX, aM, aN, aO, aP, r, aQ, bY, aR, bZ, aS, b0, b1 int32
	var k, K, b2, aT, b3, aU, b4, b5, s, aV, e, aW, aX, aY, aZ, b6 int32
	var b7, b8, b9, a0, a1, a2, t, a3, ca, a4, cb, a5, cc, cd, l, ae int32
	var ce, a6, cf, a7, cg, ch, u, n, a8, a9, ba, bb, y, L, af, N int32
	var O, P, ag, ah, ai, aj, bc, bd, be, bf, bg, z, A, B, C, D int32
	var bh, ak, bi, f, g, bj, bk, o, Q, bl, bm, E, R, ci, cj, ck int32
	var S, bn, bo, T, bp, bq, br, F int32
	var cl int64
	_, _ = by, ck
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	cl = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto m
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29262
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, H+106450, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	br = m.G1
	Fn2266(m, br+91357, 94, br+777)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29262
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, R+106450, b+32)
	a = m.M
	goto c
H:
	E = v + 2
	goto b
I:
	E = v + 3
	goto b
f:
	aw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[243])))
	ad = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[244])))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bG, ad, bH)
	a = m.M
	if x == 0 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		p = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	p = x
o:
	aA = m.Env.PyObject_IsInstance(m, h, p)
	a = m.M
	if aA != -1 {
		goto K
	}
	N = p
	O = 0
	P = 95
j:
	ag = 0
	ah = N
	ai = O
	aj = P
p:
	z = ag
	A = ah
	B = ai
	C = 0
	D = aj
g:
	Fn2243(m, A)
	a = m.M
	Fn2243(m, B)
	a = m.M
	Fn2243(m, z)
	a = m.M
	Fn2243(m, C)
	a = m.M
	bh = m.G1
	Fn2266(m, bh+91357, D, bh+777)
	a = m.M
	ak = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == ak {
		o = ak
		goto h
	}
	f = bi
	g = ak
a:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		o = g
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		o = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		F = o
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		F = o
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		F = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = o
	goto e
q:
	ar = (2 - l2) & 3
	if ar == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 72 + l2<<2
	as = ar
M:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bB == 0 {
		E = aa
		goto b
	}
	at = aa + 1
	au = as + -1
	if au != 0 {
		aa = at
		ab = ab + 4
		as = au
		goto M
	}
	ac = at
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = ac
	w = b + 72 + ac<<2
N:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC == 0 {
		E = v
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bD != 0 {
		goto O
	}
	E = v + 1
	goto b
E:
	Z = 0
	bz = m.G1
	bA = Fn2356(m, l3, am, b+56, Z, b+72, l2, G, bz+91714, Z)
	a = m.M
	if bA < Z {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto f
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = 0
	bu = m.G1
	bv = Fn2356(m, l3, am, b+56, W, b+72, l2, G, bu+91714, W)
	a = m.M
	if bv < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto n
O:
	bE = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bE == 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bF == 0 {
		goto I
	}
	av = v + 4
	if av != 2 {
		v = av
		w = w + 16
		goto N
	}
	goto f
r:
	bg = 0
	z = bd
	A = bg
	B = be
	C = bg
	D = bf
	goto g
s:
	bc = 0
	bd = bc
	be = bc
	bf = 95
	goto r
J:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto T
	}
	bI = m.G20
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ay, bJ)
	a = m.M
	if bK == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	az = Fn2273(m, ad)
	a = m.M
	if az == 0 {
		goto s
	}
	p = az
	goto o
K:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if aA != 0 {
		goto U
	}
	bL = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[245])))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
V:
	if c != 0 {
		f = c
		g = I
		goto a
	}
	o = I
	goto h
U:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[246])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto W
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	i = bO
X:
	J = 97
	j = 0
	if i == j {
		af = J
		goto k
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[246])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto Y
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bS
Z:
	if q == 0 {
		N = j
		O = i
		P = J
		goto j
	}
	d = Fn2376(m, i, q)
	a = m.M
	if d == 0 {
		ag = q
		ah = j
		ai = i
		aj = J
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bU = m.G26
	if d == bU {
		goto w
	}
	bV = m.G14
	if d == bV {
		goto w
	}
	bW = m.G5
	if d != bW {
		goto aa
	}
w:
	bX = m.G26
	aP = base.B2i32(d == bX)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 0 {
		goto ac
	}
	if 1073741823 < r {
		goto x
	}
	aQ = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[247])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aS == 0 {
		goto ad
	}
	b0 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	k = b0
ae:
	K = 98
	if k == 0 {
		af = K
		goto k
	}
	b2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[247])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aU == 0 {
		goto af
	}
	b4 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	s = b4
ag:
	if s != 0 {
		goto ah
	}
	aV = 0
	z = aV
	A = j
	B = aV
	C = k
	D = K
	goto g
W:
	bP = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	i = bP
	goto X
k:
	N = j
	O = 0
	P = af
	goto j
Y:
	bT = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bT
	goto Z
aa:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aM <= aN {
		aP = aN
		goto ab
	}
	aO = 0
	z = aO
	A = aO
	B = aM
	C = d
	D = J
	goto g
l:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = c
	g = L
	goto a
af:
	b5 = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	s = b5
	goto ag
ac:
	if 1073741823 < r {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		L = d
		goto l
	}
	f = c
	g = d
	goto a
ad:
	b1 = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	k = b1
	goto ae
ah:
	e = Fn2376(m, k, s)
	a = m.M
	if e == 0 {
		z = s
		A = j
		B = 0
		C = k
		D = K
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	b6 = m.G26
	if e == b6 {
		goto A
	}
	b7 = m.G14
	if e == b7 {
		goto A
	}
	b8 = m.G5
	if e != b8 {
		goto ai
	}
A:
	b9 = m.G26
	a2 = base.B2i32(e == b9)
aj:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto ak
	}
	if 1073741823 < t {
		goto B
	}
	a3 = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ca = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[248])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a5 == 0 {
		goto al
	}
	cc = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	l = cc
am:
	ae = 99
	if l == 0 {
		af = ae
		goto k
	}
	ce = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[248])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a7 == 0 {
		goto an
	}
	cg = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	u = cg
ao:
	if u == 0 {
		N = j
		O = l
		P = ae
		goto j
	}
	n = Fn2376(m, l, u)
	a = m.M
	if n == 0 {
		ag = u
		ah = j
		ai = l
		aj = ae
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	if y == 1073741823 {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y != 0 {
		f = c
		g = n
		goto a
	}
	L = n
	goto l
ai:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto aj
	}
	bd = a0
	be = e
	bf = K
	goto r
an:
	ch = m.Env.PyObject_GetAttr(m, h, a6)
	a = m.M
	u = ch
	goto ao
ak:
	if 1073741823 < t {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		L = e
		goto l
	}
	f = c
	g = e
	goto a
al:
	cd = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	l = cd
	goto am
}
func Fn2431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, K, bA, q, L, N, ad, O, ae, P, af, Q, ag, R, bB int32
	var bC, ah, r, ai, S, aj, s, ak, T, al, bD, am, bE, an, U, bF int32
	var t, bG, bH, bI, u, ao, ap, h, v, aq, ar, w, as, at, au, x int32
	var av, V, W, X, Y, aw, y, ax, Z, z, ay, aa, bJ, az, bK, aA int32
	var f, l, n, d, aB, g, bL, aC, bM, aD, bN, i, bO, aE, aF, aG int32
	var bP, bQ, bR, A, aH, aI, B, aJ, aK, C, aL, aM, aN, bS, aO, D int32
	var aP, bT, aQ, bU, aR, bV, bW, aS, bX, aT, bY, aU, bZ, b0, aV, b1 int32
	var b2, b3, b4, aW, aX, aY, aZ, b5, a0, b6, a1, b7, b8, c, E, a2 int32
	var a3, b9, ab, ca, o, a4, a5, cb, cc, cd, a6, j, ce, cf, F, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ac, bj, bk, bl, bm int32
	var bn, bo, e, bp, k, G, bq, br, H, bs, bt, I, bu, bv, J, bw int32
	var bx, p int32
	var by, cg, ch int64
	_, _, _ = bI, bO, bR
	bz = m.G0
	b = bz - 112
	m.G0 = b
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	K = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	cg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86927
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	aE = i + 7868
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 1 {
		goto J
	}
	aF = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if l2 < 1 {
		goto L
	}
	aG = i + 29262
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, i+106450, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aN = m.G1
	Fn2266(m, aN+82585, 578, aN+777)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		p = k
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		p = k
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = k
	goto c
a:
	bp = m.G1
	Fn2266(m, bp+82585, e, bp+777)
	a = m.M
	k = 0
	goto i
s:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO < 0 {
		goto N
	}
	if 1073741823 < D {
		goto t
	}
	aP = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[253])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aR == 0 {
		goto O
	}
	bV = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, n)
	a = m.M
	aS = bV
P:
	if 0 <= aS {
		goto Q
	}
	e = 591
	goto a
R:
	bS = m.Env.PyObject_SetAttr(m, d, aC, g)
	a = m.M
	aO = bS
	goto s
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = 590
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = aB
		goto a
	}
	bL = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[252])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aD == 0 {
		goto R
	}
	bN = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, aC, g)
	a = m.M
	aO = bN
	goto s
n:
	h = 0
	switch l2 + -1 {
	case 0:
		V = h
		W = h
		X = h
		goto u
	case 1:
		at = h
		au = h
		goto v
	case 2:
		ar = h
		goto w
	case 3:
		goto S
	default:
		goto G
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	R = 0
	bB = m.G1
	bC = Fn2356(m, l3, l1+l2<<2, b+64, R, b+96, l2, L, bB+86927, R)
	a = m.M
	if bC < R {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		S = ah
		goto T
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	S = r
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		T = aj
		goto V
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	T = s
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		U = al
		goto X
	}
	bD = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am {
		goto Y
	}
	bE = m.G26
	*(*int32)(unsafe.Add(a, uint32(bE))) = am + 1
Y:
	an = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	U = an
X:
	if l2 != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+106450, b+32)
	a = m.M
	goto e
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto q
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto r
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if X != 0 {
		Z = X
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	Z = y
ae:
	if W != 0 {
		aa = W
		goto ag
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	aa = z
ag:
	if V != 0 {
		f = V
		l = aa
		n = Z
		goto d
	}
	bJ = m.G26
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < az {
		goto ai
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = az + 1
ai:
	aA = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	f = aA
	l = aa
	n = Z
	goto d
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	V = at
	W = au
	X = x
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	at = ar
	au = w
	goto v
S:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ar = v
	goto w
H:
	aE = i + 8549
	goto I
J:
	aF = 1
	goto K
L:
	aG = i + 107070
	goto M
x:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = bo
	goto a
y:
	if aZ == 0 {
		goto m
	}
	b5 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[252])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a1 == 0 {
		goto am
	}
	b7 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, a0)
	a = m.M
	c = b7
an:
	E = 594
	if c == 0 {
		e = E
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
ao:
	a3 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[243])))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[254])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ab, ca)
	a = m.M
	if o == 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		j = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
	j = o
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if F == 0 {
		e = E
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		k = bf
		goto i
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	k = bh
	goto i
N:
	if 1073741823 < D {
		e = aB
		goto a
	}
	aX = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	aY = 590
	if aX == 0 {
		bn = g
		bo = aY
		goto x
	}
	e = aY
	goto a
O:
	bW = m.Env.PyObject_SetAttr(m, d, aQ, n)
	a = m.M
	aS = bW
	goto P
Q:
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[256])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aU == 0 {
		goto aq
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, l)
	a = m.M
	aV = bZ
ar:
	if 0 <= aV {
		goto as
	}
	e = 592
	goto a
aq:
	b0 = m.Env.PyObject_SetAttr(m, d, aT, l)
	a = m.M
	aV = b0
	goto ar
as:
	b1 = m.G26
	if f == b1 {
		goto D
	}
	b2 = m.G14
	if f == b2 {
		goto D
	}
	b3 = m.G5
	if f != b3 {
		goto at
	}
D:
	b4 = m.G26
	aZ = base.B2i32(f == b4)
	goto y
at:
	aW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aW {
		aZ = aW
		goto y
	}
	e = 593
	goto a
E:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		e = E
		goto a
	}
	ac = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		bk = ac
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		e = E
		goto a
	}
	bk = bj
au:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	bm = 594
	if bl != 0 {
		e = bm
		goto a
	}
	bn = c
	bo = bm
	goto x
am:
	b8 = m.Env.PyObject_GetAttr(m, d, a0)
	a = m.M
	c = b8
	goto an
ap:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto av
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, a5, cc)
	a = m.M
	if cd == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a6 = Fn2273(m, ab)
	a = m.M
	if a6 == 0 {
		goto E
	}
	j = a6
	goto z
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, ad, bn, y, ae, P, af, Q, ag, R, bo, bp, S, ah, T int32
	var ai, z, bq, br, bs, U, bt, bu, aj, V, W, ak, bv, al, am, X int32
	var j, k, bw, bx, by, bz, an, bA, ao, l, e, bB, ap, bC, bD, c int32
	var aq, ar, A, bE, bF, n, as, at, au, bG, av, bH, aw, bI, bJ, o int32
	var bK, bL, d, ax, ay, az, aA, aB, aC, aD, aE, bM, aF, bN, aG, bO int32
	var bP, i, bQ, bR, f, aH, aI, bS, aJ, bT, aK, bU, bV, B, aL, g int32
	var aM, r, C, p, s, D, E, aN, aO, aP, aQ, aR, aS, aT, F, Y int32
	var Z, aa, aU, aV, G, H, I, aW, aX, q, t, aY, aZ, a0, bW, bX int32
	var bY, ab, bZ, b0, a1, b1, a2, b2, b3, b4, b5, ac, a3, a4, a5, a6 int32
	var a7, a8, a9, u, v, ba, bb, bc, h, J, bd, be, K, bf, bg, w int32
	var L, b6, b7, b8, N, bh, bi, O, bj, bk, bl, x int32
	var b9 int64
	_, _ = bs, b8
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	b9 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto l
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29262
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+106450, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bl = m.G1
	Fn2266(m, bl+91993, 602, bl+777)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29262
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, L+106450, b+32)
	a = m.M
	goto b
G:
	w = j + 2
	goto a
H:
	w = j + 3
	goto a
e:
	bA = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[252])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ap == 0 {
		goto I
	}
	bC = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	c = bC
J:
	if c == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
L:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483647), A)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	au = 603
	if n != 0 {
		goto M
	}
	C = 0
	p = c
	s = c
	D = A
	E = au
p:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if p == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if C == 0 {
		q = D
		t = E
		goto f
	}
	aR = C
	aS = D
	aT = E
N:
	F = aR
	Y = 0
	Z = aS
	aa = aT
O:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if Y == 0 {
		q = Z
		t = aa
		goto f
	}
	G = Y
	H = Z
	I = aa
P:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		q = H
		t = I
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		q = H
		t = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = H
	t = I
f:
	aY = m.G1
	Fn2266(m, aY+91993, t, aY+777)
	a = m.M
	aZ = 0
	if q != 0 {
		u = aZ
		v = q
		goto j
	}
	h = aZ
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = h
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		x = h
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = h
	goto d
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		X = l2
		goto Q
	}
	V = l2
	W = b + 56 + l2<<2
	ak = aj
R:
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if bv == 0 {
		w = V
		goto a
	}
	al = V + 1
	am = ak + -1
	if am != 0 {
		V = al
		W = W + 4
		ak = am
		goto R
	}
	X = al
Q:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = X
	k = b + 56 + X<<2
S:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if bw == 0 {
		w = j
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bx != 0 {
		goto T
	}
	w = j + 1
	goto a
D:
	U = 0
	bt = m.G1
	bu = Fn2356(m, l3, ae, b+64, U, b+56, l2, y, bt+92333, U)
	a = m.M
	if bu < U {
		goto b
	}
	goto s
l:
	if l2 != 2 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto e
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = 0
	bo = m.G1
	bp = Fn2356(m, l3, ae, b+64, R, b+56, l2, y, bo+92333, R)
	a = m.M
	if bp < R {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto m
T:
	by = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if by == 0 {
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bz == 0 {
		goto H
	}
	an = j + 4
	if an != 2 {
		j = an
		k = k + 16
		goto S
	}
	goto e
I:
	bD = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	c = bD
	goto J
n:
	bc = m.G1
	Fn2266(m, bc+91993, 603, bc+777)
	a = m.M
	h = 0
	goto g
j:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		h = u
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		h = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = u
	goto g
t:
	a9 = m.G1
	Fn2266(m, a9+91993, 604, a9+777)
	a = m.M
	u = 0
	v = d
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = b + 64 | 4
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[260])))
	bY = m.G8
	ab = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bX != ab {
		goto Z
	}
	a1 = 24
aa:
	b1 = m.G8
	a2 = *(*int32)(unsafe.Add(a, uint32(b1+a1)))
	if a2 == 0 {
		goto u
	}
	b2 = m.G8
	b3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, b2, a0, -2147483645, 0)
	a = m.M
	ac = b3
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if ac != 0 {
		u = ac
		v = d
		goto j
	}
	goto t
M:
	bG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[256])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aw == 0 {
		goto ac
	}
	bI = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	o = bI
ad:
	if o != 0 {
		goto ae
	}
	C = n
	p = c
	s = c
	D = A
	E = au
	goto p
ac:
	bJ = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	o = bJ
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483645), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if d == 0 {
		goto n
	}
	bM = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[262])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aG == 0 {
		goto af
	}
	bO = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	i = bO
ag:
	if i == 0 {
		goto t
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[263])))
	f = m.Env.PyNumber_Add(m, bR, i)
	a = m.M
	if f != 0 {
		goto ah
	}
	G = i
	H = d
	I = 604
	goto P
af:
	bP = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	i = bP
	goto ag
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[253])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aK == 0 {
		goto ai
	}
	bU = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	B = bU
aj:
	aL = 604
	if B == 0 {
		aR = f
		aS = d
		aT = aL
		goto N
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		F = f
		Y = B
		Z = d
		aa = aL
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto Y
	}
	C = f
	p = 0
	s = g
	D = d
	E = 604
	goto p
ai:
	bV = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	B = bV
	goto aj
u:
	b4 = m.G8
	b5 = m.Env.PyObject_VectorcallDict(m, b4, a0, int32(-2147483645), int32(0))
	a = m.M
	ac = b5
	goto ab
Z:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if bZ&8 == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	a1 = b0
	goto aa
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bW, b, bX, af, ag, az, ah, bY, bZ, s, H, b0, b1, b2, I int32
	var aA, z, aB, j, J, b3, b4, b5, aC, aD, b6, aE, b7, aF, b8, b9 int32
	var e, aG, aH, ca, cb, aI, aJ, aK, K, cc, aL, ai, aj, aM, cd, L int32
	var ak, N, O, aN, P, d, A, aO, k, f, g, ce, cf, aP, cg, al int32
	var aQ, am, aR, aS, an, ao, aT, aU, ch, ci, cj, aV, aW, aX, aY, aZ int32
	var a0, a1, ap, c, a2, ck, cl, a3, a4, Q, a5, cm, a6, aq, a7, a8 int32
	var B, cn, co, cp, cq, ar, a9, ba, cr, cs, ct, R, bb, as, bc, bd int32
	var be, at, C, D, bf, bg, h, bh, bi, cu, au, l, E, bj, cv, cw int32
	var bk, bl, bm, bn, bo, i, t, bp, bq, br, bs, cx, av, bt, cy, cz int32
	var S, bu, bv, bw, bx, cA, by, bz, cB, cC, cD, aw, ax, bA, T, bB int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, bC, bD, u, v, w, x int32
	var y, bE, bF, n, o, p, q, r, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, F, ae, bU, bV, G int32
	var cE int64
	_, _, _, _, _ = b2, b5, cq, ct, cD
	ay = 0
	bW = m.G0
	b = bW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	bX = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	if l3 == ay {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto a
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 14880
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 107070
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, J+106450, b+48)
	a = m.M
a:
	bS = m.G1
	Fn2591(m, bS+14858, 474, bS+2886)
	a = m.M
	G = 0
c:
	m.G0 = b + 128
	return G
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		G = F
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		G = F
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	G = F
	goto c
b:
	bT = m.G1
	Fn2591(m, bT+14858, 482, bT+2886)
	a = m.M
	F = aB
	goto w
O:
	b6 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[265])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aF == 0 {
		goto P
	}
	b8 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, z, aE)
	a = m.M
	e = b8
Q:
	if e != 0 {
		goto R
	}
	aG = 0
	ai = aG
	aj = aG
x:
	aM = 0
	n = aM
	o = ai
	p = aj
	q = 0
	r = aM
d:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if o == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
S:
	if s == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	aB = 0
	j = m.Env.PyList_New(m, aB)
	a = m.M
	if j != 0 {
		goto O
	}
	goto b
u:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	z = I
	goto n
v:
	ah = 0
	bY = m.G1
	bZ = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+124, l2, af, bY+14880, ah)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ < ah {
		goto S
	}
	if l2 != 0 {
		z = s
		goto n
	}
	if s != 0 {
		z = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 14880
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 107070
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+106450, b+80)
	a = m.M
	goto a
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	goto v
P:
	b9 = m.Env.PyObject_GetAttr(m, z, aE)
	a = m.M
	e = b9
	goto Q
e:
	aO = 0
	k = P
	f = aO
	g = aO
z:
	if A != 0 {
		goto V
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != cf {
		goto W
	}
	if aP <= k {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cg+k<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aQ < 1073741824 {
		aS = aQ
		an = al
		goto A
	}
	ao = al
B:
	ap = k + 1
	c = ao
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G13
	if a2 == ck {
		goto Y
	}
	cl = m.G11
	if a2 != cl {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 2 {
		B = a3
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		a6 = a4
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5 + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = cm
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a7 <= 1073741823 {
		bd = Q
		be = a7
		at = aq
		goto D
	}
	C = Q
	D = aq
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		i = C
		t = D
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg == 0 {
		bm = C
		bn = c
		bo = D
		goto F
	}
	i = C
	t = D
g:
	if f == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cx <= av {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av + 1
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cy+av<<2))) = i
	k = ap
	f = i
	g = t
	goto z
G:
	if 1073741823 < ak {
		P = L
		d = N
		A = O
		goto e
	}
	aN = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		P = L
		d = N
		A = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	P = L
	d = N
	A = O
	goto e
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	L = -1
	ak = cd
	N = K
	O = aL
	goto G
R:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G11
	if aH == ca {
		goto ae
	}
	cb = m.G13
	if aH != cb {
		goto af
	}
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI <= 1073741823 {
		goto ag
	}
	P = 0
	d = e
	A = 0
	goto e
af:
	K = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if K != 0 {
		goto ah
	}
	ai = e
	aj = 0
	goto x
ag:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = 0
	L = aK
	ak = aJ
	N = e
	O = aK
	goto G
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if aL != 0 {
		goto ad
	}
	ai = e
	aj = K
	goto x
h:
	if y == 0 {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = u
	o = v
	p = d
	q = w
	r = x
	goto d
H:
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		u = Y
		v = Z
		w = ab
		x = ac
		y = ad
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		u = Y
		v = Z
		w = ab
		x = ac
		y = ad
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	u = Y
	v = Z
	w = ab
	x = ac
	y = ad
	goto h
q:
	if f == 0 {
		u = U
		v = V
		w = W
		x = X
		y = g
		goto h
	}
	Y = U
	Z = V
	aa = f
	ab = W
	ac = X
	ad = g
	goto H
i:
	bB = 0
	U = T
	V = c
	W = bB
	X = bB
	goto q
r:
	bA = 0
	U = aw
	V = bA
	W = bA
	X = ax
	goto q
I:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bx = 0
	cA = Fn2729(m)
	a = m.M
	if cA != 0 {
		aw = l
		ax = bx
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	by = m.G1
	if l != 0 {
		goto ai
	}
	bz = 29262
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + bz
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, by+55352, b+32)
	a = m.M
	aw = l
	ax = bx
	goto r
ak:
	S = 0
	Y = S
	Z = S
	aa = i
	ab = S
	ac = S
	ad = t
	goto H
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if f == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto t
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	F = j
	goto w
V:
	aT = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aT != 0 {
		ap = k
		c = aT
		goto X
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto f
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn2615(m, aU, ci)
	a = m.M
	if cj != 0 {
		goto al
	}
	aV = 0
	aw = aV
	ax = aV
	goto r
A:
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
	ao = an
	goto B
W:
	if aP <= k {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		ao = am
		goto B
	}
	aS = aR
	an = am
	goto A
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
F:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	i = bm
	t = bo
	goto g
Z:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto am
	}
	T = 0
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(at))) = be + 1
	C = bd
	D = at
	goto E
an:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
ao:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bc {
		C = R
		D = as
		goto E
	}
	bd = R
	be = bc
	at = as
	goto D
C:
	if B < 3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cn = m.G1
	co = m.G34
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, cn+106534, b)
	a = m.M
	T = 0
	goto i
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 2 {
		goto an
	}
	B = a8
	goto C
ap:
	ar = 0
	if B < ar {
		T = ar
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	a9 = m.G1
	if B == 1 {
		goto aq
	}
	ba = 29262
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + ba
	cr = m.G34
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a9+55352, b+16)
	a = m.M
	T = ar
	goto i
aq:
	ba = 107070
	goto ar
am:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	l = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l == 0 {
		bu = 0
		goto I
	}
	E = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		bu = 1
		goto I
	}
	bj = 0
	cv = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cw = Fn2728(m, cv, 2)
	a = m.M
	if cw < bj {
		U = l
		V = bj
		W = h
		X = E
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		i = l
		t = E
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		i = l
		t = E
		goto g
	}
	bm = l
	bn = h
	bo = E
	goto F
ab:
	cz = m.Env.PyList_Append(m, j, i)
	a = m.M
	if cz == 0 {
		k = ap
		f = i
		g = t
		goto z
	}
	goto ak
ai:
	bz = 107070
	goto aj
}
func Fn2792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, H, bv, I, J, af, K, ag, L, ah, N, ai, O, bw, bx int32
	var aj, by, ak, bz, al, P, am, bA, an, bB, ao, Q, ap, bC, aq, bD int32
	var ar, R, bE, q, bF, bG, bH, r, as, at, h, s, au, av, t, aw int32
	var ax, ay, u, az, S, T, U, V, aA, bI, aB, bJ, aC, W, bK, aD int32
	var bL, aE, X, bM, aF, bN, aG, c, f, v, w, aH, Y, aI, Z, bO int32
	var bP, aJ, bQ, aK, bR, i, bS, aL, aM, aN, bT, bU, bV, x, aO, aP int32
	var y, aQ, aR, z, aS, aT, aU, bW, aa, bX, bY, bZ, aV, ab, aW, aX int32
	var e, b0, b1, aY, b2, aZ, b3, b4, ac, b5, b6, a0, b7, a1, b8, j int32
	var g, b9, ca, cb, a2, a3, a4, A, ad, cc, cd, ce, a5, a6, cf, cg int32
	var d, a7, a8, a9, ba, ch, ci, bb, bc, ae, bd, be, bf, k, l, n int32
	var bg, B, o, C, bh, bi, bj, bk, D, bl, bm, E, bn, bo, F, bp int32
	var bq, G, br, bs, p int32
	var bt, cj, ck int64
	_, _, _ = bH, bS, bV
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	H = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	cj = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 58186
	bS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	aL = i + 7868
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto J
	}
	aM = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto L
	}
	aN = i + 29262
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, i+106450, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn2591(m, aU+58084, 998, aU+2886)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
r:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		p = o
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		p = o
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = o
	goto c
a:
	bg = m.G1
	Fn2591(m, bg+58084, k, bg+2886)
	a = m.M
	B = l
	o = 0
	C = n
	goto r
u:
	b0 = m.G5
	if f != b0 {
		j = f
		goto v
	}
	b1 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[271])))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aZ == 0 {
		goto N
	}
	b3 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	ac = b3
O:
	b5 = m.G5
	if ac != 0 {
		goto P
	}
	k = 1011
	l = e
	n = b5
	goto a
w:
	if 1073741823 < ab {
		goto x
	}
	aX = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	e = aW
	goto u
Q:
	if Z <= 1073741823 {
		goto R
	}
	e = c
	goto u
y:
	bX = m.G5
	if aa != 0 {
		goto S
	}
	k = 1009
	l = bX
	n = f
	goto a
T:
	bW = m.Env.PyObject_GetAttr(m, w, aJ)
	a = m.M
	aa = bW
	goto y
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
U:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		Z = Y
		goto V
	}
	aI = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Z = aI
V:
	bO = m.G5
	if c != bO {
		goto Q
	}
	bP = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[272])))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aK == 0 {
		goto T
	}
	bR = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, w, aJ)
	a = m.M
	aa = bR
	goto y
m:
	h = 0
	switch l2 + -1 {
	case 0:
		S = h
		T = h
		U = h
		goto z
	case 1:
		ax = h
		ay = h
		goto A
	case 2:
		av = h
		goto B
	case 3:
		goto W
	default:
		goto G
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
n:
	O = 0
	bw = m.G1
	bx = Fn2694(m, l3, l1+l2<<2, b+64, O, b+96, l2, I, bw+58186, O)
	a = m.M
	if bx < O {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj != 0 {
		P = aj
		goto X
	}
	by = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ak {
		goto Y
	}
	bz = m.G14
	*(*int32)(unsafe.Add(a, uint32(bz))) = ak + 1
Y:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	P = al
X:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		Q = am
		goto Z
	}
	bA = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < an {
		goto aa
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = an + 1
aa:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	Q = ao
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		R = ap
		goto ab
	}
	bC = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aq {
		goto ac
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	R = ar
ab:
	if l2 != 0 {
		c = R
		f = Q
		v = P
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bE != 0 {
		c = R
		f = Q
		v = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 58186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, q+106450, b+32)
	a = m.M
	goto e
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto n
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto q
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if U != 0 {
		W = U
		goto ai
	}
	bI = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aB {
		goto aj
	}
	bJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aB + 1
aj:
	aC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	W = aC
ai:
	if T != 0 {
		X = T
		goto ak
	}
	bK = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aD {
		goto al
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	X = aE
ak:
	if S != 0 {
		c = S
		f = X
		v = W
		goto d
	}
	bM = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aF {
		goto am
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF + 1
am:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	c = aG
	f = X
	v = W
	goto d
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	S = ax
	T = ay
	U = u
	goto z
B:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	ax = av
	ay = t
	goto A
W:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	av = s
	goto B
H:
	aL = i + 8549
	goto I
J:
	aM = 1
	goto K
L:
	aN = i + 107070
	goto M
S:
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ab = bZ
	aW = aa
	goto w
R:
	aV = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	ab = aV
	aW = c
	goto w
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto aq
	}
	b9 = m.G1
	ca = m.G6
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+52889)
	a = m.M
	k = 1012
	l = e
	n = j
	goto a
N:
	b4 = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	ac = b4
	goto O
P:
	b6 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < a0 {
		goto C
	}
	b7 = m.G5
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = a1
	if a1 != 0 {
		goto C
	}
	b8 = m.G5
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
C:
	j = ac
	goto v
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = b + 68
	a4 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[269])))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[270])))
	if ad != cc {
		goto as
	}
	a5 = 24
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(A+a5)))
	if a6 == 0 {
		goto D
	}
	cf = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, a3, -2147483646, 0)
	a = m.M
	d = cf
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a9 = 1012
	if d == 0 {
		k = a9
		l = e
		n = j
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bb = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483644), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto l
	}
	ae = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		be = ae
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto l
	}
	be = bd
aw:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if bb != 0 {
		B = e
		o = bb
		C = j
		goto r
	}
	k = a9
	l = e
	n = j
	goto a
D:
	cg = m.Env.PyObject_VectorcallDict(m, A, a3, int32(-2147483646), int32(0))
	a = m.M
	d = cg
	goto au
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cd&8 == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	a5 = ce
	goto at
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bC, b, bD, aa, ab, an, bE, bF, t, L, bG, bH, bI, N, ao int32
	var q, z, ap, O, bJ, bK, bL, aq, ar, as, bM, ac, bN, A, at, au int32
	var bO, bP, bQ, av, f, aw, bR, bS, ax, ay, az, aA, aB, P, aC, bT int32
	var aD, bU, ad, Q, R, S, aE, T, e, B, aF, k, d, c, bV, bW int32
	var aG, bX, ae, aH, af, aI, ag, aJ, ah, aK, aL, bY, bZ, b0, aM, aN int32
	var l, b1, aO, b2, aP, b3, b4, u, U, b5, b6, b7, aQ, aR, b8, aS int32
	var b9, aT, ca, cb, v, cc, cd, ce, aU, aV, aW, cf, cg, ch, n, C int32
	var aX, aY, aZ, ci, ai, cj, D, a0, a1, ck, cl, cm, a2, r, cn, a3 int32
	var a4, o, a5, a6, a7, a8, a9, co, aj, cp, E, ba, bb, bc, cq, cr int32
	var cs, ak, ct, F, al, bd, be, cu, bf, bg, V, G, W, X, Y, bh int32
	var bi, bj, bk, bl, bm, g, h, i, j, p, bn, bo, bp, bq, br, w int32
	var x, y, bs, H, I, J, bt, bu, bv, bw, bx, by, s, Z, bz, bA int32
	var bB, K int32
	var cv int64
	_, _ = bI, bL
	am = 0
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	bD = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == am {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 13658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 107070
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, O+106450, b)
	a = m.M
b:
	bB = m.G1
	Fn3552(m, bB+13639, 100, bB+3459)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		K = s
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		K = s
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		K = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = s
	goto e
K:
	as = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[275])))
	ac = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[276])))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bM, ac, bN)
	a = m.M
	if A == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		f = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	f = A
q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G11
	if aw == bR {
		goto M
	}
	bS = m.G13
	if aw != bS {
		goto N
	}
M:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax <= 1073741823 {
		goto O
	}
	T = 0
	e = f
	B = 0
h:
	aF = 0
	k = T
	d = aF
	c = aF
f:
	if B != 0 {
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bV != bW {
		goto Q
	}
	if aG <= k {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bX+k<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aH < 1073741824 {
		ag = ae
		aJ = aH
		goto r
	}
	ah = ae
s:
	n = ah
	C = k + 1
R:
	if d == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[275])))
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[277])))
	cj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ai, cj)
	a = m.M
	if D == 0 {
		goto S
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		r = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	r = D
t:
	cn = m.Env.PyObject_GetOptionalAttr(m, q, n, b+64)
	a = m.M
	if cn != 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3 + 1
U:
	o = r
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if c == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a9 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[275])))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[277])))
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, co, aj, cp)
	a = m.M
	if E == 0 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if ba < 1073741824 {
		goto X
	}
	if o == E {
		k = C
		d = n
		c = o
		goto f
	}
k:
	be = 0
	cu = m.Env.PyDict_SetItem(m, z, n, o)
	a = m.M
	if be <= cu {
		k = C
		d = n
		c = o
		goto f
	}
	bf = be
	bg = 105
Y:
	g = bf
	h = bg
	i = n
	j = o
	p = e
a:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if g == 0 {
		w = h
		x = i
		y = j
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		w = h
		x = i
		y = j
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		w = h
		x = i
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = h
	x = i
	y = j
c:
	bs = m.G1
	Fn3552(m, bs+13639, w, bs+3459)
	a = m.M
	H = x
	I = y
	J = 0
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if H == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if I == 0 {
		s = J
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		s = J
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		s = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = J
	goto d
aa:
	if t == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
m:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto K
	}
	ap = m.G1
	Fn3552(m, ap+13639, 101, ap+3459)
	a = m.M
	s = 0
	goto d
o:
	if l2 != 1 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	q = N
	goto m
p:
	bE = m.G1
	bF = Fn3650(m, l3, l1+l2<<2, b+64, b+76, l2, aa, bE+13658)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bF < 0 {
		goto aa
	}
	if l2 != 0 {
		q = t
		goto m
	}
	if t != 0 {
		q = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 13658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 107070
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, L+106450, b+32)
	a = m.M
	goto b
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto p
x:
	br = 0
	w = 102
	x = br
	y = br
	goto c
L:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, au, bP)
	a = m.M
	if bQ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn3555(m, ac)
	a = m.M
	if av == 0 {
		goto x
	}
	f = av
	goto q
y:
	g = 0
	h = bk
	i = bj
	j = bl
	p = bm
	goto a
z:
	bj = n
	bk = 103
	bl = c
	bm = e
	goto y
n:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Y != 0 {
		bj = V
		bk = W
		bl = X
		bm = Y
		goto y
	}
	w = W
	x = V
	y = X
	goto c
B:
	if 1073741823 < ad {
		T = Q
		e = R
		B = S
		goto h
	}
	aE = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		T = Q
		e = R
		B = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	T = Q
	e = R
	B = S
	goto h
N:
	aA = 0
	aB = 102
	P = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if P != 0 {
		goto ae
	}
	aC = 0
	V = aC
	G = f
	W = aB
	X = aA
	Y = aC
	goto n
O:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	az = 0
	ad = ay
	Q = az
	R = f
	S = az
	goto B
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aD == 0 {
		V = 0
		G = f
		W = aB
		X = aA
		Y = P
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bU
	Q = -1
	R = P
	S = aD
	goto B
C:
	bf = 0
	bg = 104
	goto Y
g:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto af
	}
	w = 107
	x = d
	y = c
	goto c
P:
	aK = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aK != 0 {
		n = aK
		C = k
		goto R
	}
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto g
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = Fn3576(m, aL, bZ)
	a = m.M
	if b0 != 0 {
		goto ag
	}
	g = 0
	h = 102
	i = d
	j = c
	p = e
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
	ah = ag
	goto s
Q:
	if aG <= k {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+16+k<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		ah = af
		goto s
	}
	ag = af
	aJ = aI
	goto r
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
af:
	b1 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[278])))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aP == 0 {
		goto ah
	}
	b3 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, q, aO)
	a = m.M
	u = b3
ai:
	U = 107
	if u != 0 {
		goto aj
	}
	g = 0
	h = U
	i = d
	j = c
	p = l
	goto a
ah:
	b4 = m.Env.PyObject_GetAttr(m, q, aO)
	a = m.M
	u = b4
	goto ai
aj:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[278])))
	b7 = m.Env.PyDict_SetItem(m, l, b6, u)
	a = m.M
	if b7 < 0 {
		g = u
		h = U
		i = d
		j = c
		p = l
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[279])))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aT == 0 {
		goto ak
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, aS)
	a = m.M
	v = ca
al:
	if v != 0 {
		goto am
	}
	g = 0
	h = 108
	i = d
	j = c
	p = l
	goto a
ak:
	cb = m.Env.PyObject_GetAttr(m, q, aS)
	a = m.M
	v = cb
	goto al
am:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[279])))
	ce = m.Env.PyDict_SetItem(m, l, cd, v)
	a = m.M
	if ce < 0 {
		g = v
		h = U
		i = d
		j = c
		p = l
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	aW = 0
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[280])))
	ch = m.Env.PyDict_SetItem(m, l, cg, z)
	a = m.M
	if aW <= ch {
		H = d
		I = c
		J = l
		goto Z
	}
	g = aW
	h = U
	i = d
	j = c
	p = l
	goto a
S:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto an
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a1, cl)
	a = m.M
	if cm == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	a2 = Fn3555(m, ai)
	a = m.M
	if a2 == 0 {
		goto z
	}
	r = a2
	goto t
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a4 != 0 {
		o = a4
		goto V
	}
	V = n
	G = r
	W = 103
	X = c
	Y = e
	goto n
G:
	if 1073741823 < al {
		goto H
	}
	bd = al + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	if o == F {
		k = C
		d = n
		c = o
		goto f
	}
	goto k
W:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ao
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, bc, cr)
	a = m.M
	if cs == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	ak = Fn3555(m, aj)
	a = m.M
	if ak == 0 {
		goto C
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	F = ak
	al = ct
	goto G
X:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	F = E
	al = bb
	goto G
H:
	if o == F {
		k = C
		d = n
		c = o
		goto f
	}
	goto k
	goto k
}
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, S, bj, D, E, T, F, U, bk, bl, V, bm, W, bn, X int32
	var G, bo, u, bp, bq, br, v, Y, Z, w, aa, H, I, ab, bs, ac int32
	var bt, ad, c, bu, ae, bv, bw, bx, by, j, bz, af, ag, ah, bA, bB int32
	var bC, x, ai, aj, ak, al, am, an, ao, ap, k, n, bD, J, y, aq int32
	var d, ar, bE, K, bF, o, as, at, bG, bH, bI, au, f, bJ, bK, L int32
	var N, av, aw, ax, ay, l, p, az, aA, aB, q, aC, aD, aE, aF, aG int32
	var bL, O, bM, r, aH, aI, bN, bO, bP, aJ, g, bQ, bR, P, Q, aK int32
	var aL, aM, aN, h, e, aO, aP, bS, i, aQ, z, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, R, a7, a8, a9, ba int32
	var bb, s, A, bc, bd, B, be, bf, C, bg, bh, t int32
	var bT int64
	_, _, _ = br, bz, bC
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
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
		goto o
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 53521
	bz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	af = j + 7868
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto O
	}
	ag = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto Q
	}
	ah = j + 29262
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, j+106450, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	ak = m.G1
	Fn3552(m, ak+53502, 500, ak+3459)
	a = m.M
	t = 0
b:
	m.G0 = b + 80
	return t
p:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		t = s
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		t = s
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		t = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	goto b
r:
	bb = m.G1
	Fn3552(m, bb+53502, a9, bb+3459)
	a = m.M
	s = 0
	A = ba
	goto p
s:
	a9 = 503
	ba = c
	goto r
t:
	if am == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto T
	}
	d = c
g:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[275])))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[283])))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bE, K, bF)
	a = m.M
	if o == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		f = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	f = o
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = m.G32
	if bJ == bK {
		goto V
	}
	l = 0
	p = f
	az = b + 68
	aA = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aB = 0
	q = Fn3548(m, p, az, aA, aB)
	a = m.M
	if l == aB {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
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
	if q == 0 {
		goto i
	}
	aG = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[275])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[284])))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bL, O, bM)
	a = m.M
	if r == 0 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		g = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	g = r
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = m.G32
	if bQ == bR {
		goto Y
	}
	h = g
	e = 0
	aO = b + 68
	aP = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bS = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[285])))
	if i == 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
ab:
	z = m.Env.PyObject_Vectorcall(m, h, aO, aP, i)
	a = m.M
	if e == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if z != 0 {
		goto ac
	}
	aX = m.G1
	Fn3552(m, aX+53502, 505, aX+3459)
	a = m.M
z:
	R = 0
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	s = R
	A = d
	goto p
ad:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto s
	}
	am = al
	goto t
c:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
ae:
	bv = m.G26
	if c == bv {
		goto C
	}
	bw = m.G14
	if c == bw {
		goto C
	}
	bx = m.G5
	if c != bx {
		goto ad
	}
C:
	by = m.G26
	am = base.B2i32(c == by)
	goto t
m:
	switch l2 + -1 {
	case 0:
		H = 0
		goto D
	case 1:
		goto af
	default:
		goto L
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	bk = m.G1
	bl = Fn3650(m, l3, l1+l2<<2, b+64, b+56, l2, D, bk+53521)
	a = m.M
	if bl < 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		G = V
		goto ag
	}
	bm = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W {
		goto ah
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = W + 1
ah:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	G = X
ag:
	if l2 != 0 {
		c = G
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo != 0 {
		c = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+106450, b+32)
	a = m.M
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto n
K:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		c = H
		goto c
	}
	bs = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ac {
		goto al
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ac + 1
al:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	c = ad
	goto c
af:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto D
M:
	af = j + 8549
	goto N
O:
	ag = 1
	goto P
Q:
	ah = j + 107070
	goto R
E:
	if 1073741823 < J {
		d = y
		goto g
	}
	aq = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		d = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = y
	goto g
S:
	ap = 0
	k = m.Env.PySet_New(m, ap)
	a = m.M
	if k == ap {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
	if n == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	if n != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bD
	y = k
	goto E
T:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	J = ao
	y = c
	goto E
i:
	a9 = 504
	ba = d
	goto r
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto an
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	au = Fn3555(m, K)
	a = m.M
	if au == 0 {
		goto i
	}
	f = au
	goto u
V:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	l = N
	p = L
	az = b + 64
	aA = 2
	goto W
G:
	a6 = m.G1
	Fn3552(m, a6+53502, 505, a6+3459)
	a = m.M
	goto z
X:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto aq
	}
	bN = m.G20
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aI, bO)
	a = m.M
	if bP == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aJ = Fn3555(m, O)
	a = m.M
	if aJ == 0 {
		goto G
	}
	g = aJ
	goto w
Y:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
as:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	h = P
	e = Q
	aO = b + 64
	aP = 2
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if e == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a5 = m.G1
	Fn3552(m, a5+53502, 505, a5+3459)
	a = m.M
	goto z
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto J
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		R = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
	R = d
	goto A
}
func Fn3913(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, C, D, bt, E, F, c, G, H, bu, I, J, d, K, L, bv int32
	var N, O, e, P, Q, bw, R, S, f, T, U, bx, V, W, g, X int32
	var Y, by, Z, aa, h, ab, ac, bz, ad, ae, i, af, ag, bA, ah, ai int32
	var j, aj, ak, bB, al, am, k, an, ao, bC, ap, aq, l, ar, as, bD int32
	var at, au, n, av, aw, bE, ax, ay, o, az, aA, bF, aB, aC, p, aD int32
	var aE, bG, aF, aG, q, aH, aI, bH, aJ, aK, r, aL, aM, bI, aN, aO int32
	var s, aP, aQ, bJ, aR, aS, t, aT, aU, bK, aV, aW, u, aX, aY, bL int32
	var aZ, a0, v, a1, a2, bM, a3, a4, w, a5, a6, bN, a7, a8, x, a9 int32
	var ba, bO, bb, bc, y, bd, be, bP, bf, bg, z, bh, bi, bQ, bj, bk int32
	var A, bl, bm, bR, bn, bo, B, bp, bq, bS, br, bs int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		bt = m.G5
		*(*int32)(unsafe.Add(a, uint32(bt))) = D + 1
	}
	if b == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
	} else {
		bu = m.G5
		*(*int32)(unsafe.Add(a, uint32(bu))) = H + 1
	}
	if c == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		bv = m.G5
		*(*int32)(unsafe.Add(a, uint32(bv))) = L + 1
	}
	if d == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		bw = m.G5
		*(*int32)(unsafe.Add(a, uint32(bw))) = Q + 1
	}
	if e == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		bx = m.G5
		*(*int32)(unsafe.Add(a, uint32(bx))) = U + 1
	}
	if f == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		by = m.G5
		*(*int32)(unsafe.Add(a, uint32(by))) = Y + 1
	}
	if g == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
	} else {
		bz = m.G5
		*(*int32)(unsafe.Add(a, uint32(bz))) = ac + 1
	}
	if h == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = ae
			if ae != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
	} else {
		bA = m.G5
		*(*int32)(unsafe.Add(a, uint32(bA))) = ag + 1
	}
	if i == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ai
			if ai != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
	} else {
		bB = m.G5
		*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
	}
	if j == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = am
			if am != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
	} else {
		bC = m.G5
		*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
	}
	if k == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = aq
			if aq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
	} else {
		bD = m.G5
		*(*int32)(unsafe.Add(a, uint32(bD))) = as + 1
	}
	if l == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = au
			if au != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
	} else {
		bE = m.G5
		*(*int32)(unsafe.Add(a, uint32(bE))) = aw + 1
	}
	if n == 0 {
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ax {
		} else {
			ay = ax + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ay
			if ay != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
	} else {
		bF = m.G5
		*(*int32)(unsafe.Add(a, uint32(bF))) = aA + 1
	}
	if o == 0 {
	} else {
		aB = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aB {
		} else {
			aC = aB + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aC
			if aC != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
	} else {
		bG = m.G5
		*(*int32)(unsafe.Add(a, uint32(bG))) = aE + 1
	}
	if p == 0 {
	} else {
		aF = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aF {
		} else {
			aG = aF + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aG
			if aG != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
	} else {
		bH = m.G5
		*(*int32)(unsafe.Add(a, uint32(bH))) = aI + 1
	}
	if q == 0 {
	} else {
		aJ = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aJ {
		} else {
			aK = aJ + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aK
			if aK != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
	} else {
		bI = m.G5
		*(*int32)(unsafe.Add(a, uint32(bI))) = aM + 1
	}
	if r == 0 {
	} else {
		aN = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aN {
		} else {
			aO = aN + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aO
			if aO != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
	} else {
		bJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bJ))) = aQ + 1
	}
	if s == 0 {
	} else {
		aR = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aR {
		} else {
			aS = aR + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aS
			if aS != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
	} else {
		bK = m.G5
		*(*int32)(unsafe.Add(a, uint32(bK))) = aU + 1
	}
	if t == 0 {
	} else {
		aV = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aV {
		} else {
			aW = aV + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aW
			if aW != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
	} else {
		bL = m.G5
		*(*int32)(unsafe.Add(a, uint32(bL))) = aY + 1
	}
	if u == 0 {
	} else {
		aZ = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aZ {
		} else {
			a0 = aZ + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a0
			if a0 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
	} else {
		bM = m.G5
		*(*int32)(unsafe.Add(a, uint32(bM))) = a2 + 1
	}
	if v == 0 {
	} else {
		a3 = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < a3 {
		} else {
			a4 = a3 + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = a4
			if a4 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
	} else {
		bN = m.G5
		*(*int32)(unsafe.Add(a, uint32(bN))) = a6 + 1
	}
	if w == 0 {
	} else {
		a7 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a7 {
		} else {
			a8 = a7 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a8
			if a8 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
	} else {
		bO = m.G5
		*(*int32)(unsafe.Add(a, uint32(bO))) = ba + 1
	}
	if x == 0 {
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bb {
		} else {
			bc = bb + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bc
			if bc != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
	} else {
		bP = m.G5
		*(*int32)(unsafe.Add(a, uint32(bP))) = be + 1
	}
	if y == 0 {
	} else {
		bf = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bf {
		} else {
			bg = bf + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bg
			if bg != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
	} else {
		bQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bQ))) = bi + 1
	}
	if z == 0 {
	} else {
		bj = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bj {
		} else {
			bk = bj + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bk
			if bk != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
	} else {
		bR = m.G5
		*(*int32)(unsafe.Add(a, uint32(bR))) = bm + 1
	}
	if A == 0 {
	} else {
		bn = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bn {
		} else {
			bo = bn + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bo
			if bo != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
	} else {
		bS = m.G5
		*(*int32)(unsafe.Add(a, uint32(bS))) = bq + 1
	}
	if B == 0 {
	} else {
		br = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < br {
		} else {
			bs = br + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bs
			if bs != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bi, b, ac, w, ad, K, ae, L, af, N, ag, bj, bk, O, ah int32
	var P, ai, Q, aj, x, bl, bm, bn, bo, bp, ak, al, R, S, bq, T int32
	var U, h, i, br, bs, bt, bu, am, an, y, bv, V, bw, l, ao, ap int32
	var bx, by, bz, aq, e, ar, z, as, f, W, bA, at, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, n, g, bN, bO, o, A, au, bP int32
	var bQ, p, av, aw, ax, ay, az, aA, aB, aC, bR, X, bS, q, aD, aE int32
	var bT, bU, bV, aF, aG, aH, aI, aJ, d, aK, bW, Y, bX, r, aL, aM int32
	var bY, bZ, b0, aN, j, b1, b2, Z, aa, aO, aP, aQ, aR, s, k, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, B, C, c, a4, t int32
	var D, a5, a6, E, a7, a8, F, a9, ba, u, G, b3, b4, b5, H, bb int32
	var bc, I, bd, be, J, bf, bg, bh, v int32
	var b6, b7 int64
	_, _ = bn, b5
	ab = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == ab {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 63541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29262
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+106450, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bh = m.G1
	Fn4343(m, bh+63507, 132, bh+2051)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 63541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29262
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+106450, b+32)
	a = m.M
	goto c
H:
	u = i + 2
	goto b
I:
	u = i + 3
	goto b
J:
	u = l2 + S
	goto b
f:
	an = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[288])))
	V = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[289])))
	bw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bv, V, bw)
	a = m.M
	if l == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		e = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	e = l
r:
	ar = m.Env.PyObject_IsInstance(m, y, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == -1 {
		goto L
	}
	if 1073741823 < z {
		goto s
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ar != 0 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = m.G33
	if W != bA {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		g = f
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bB
j:
	if n != 0 {
		g = n
		goto t
	}
	c = 135
a:
	a4 = m.G1
	Fn4343(m, a4+63507, c, a4+2051)
	a = m.M
	t = 0
O:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = t
	goto e
u:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto P
	}
	R = b + 80 + l2<<2
	S = 0
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq == 0 {
		goto J
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto Q
	}
	U = l2 + T
P:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + U<<2
	i = U
R:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br == 0 {
		u = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bs != 0 {
		goto S
	}
	u = i + 1
	goto b
E:
	bo = m.G1
	bp = Fn4449(m, l3, ad, b+64, b+80, l2, w, bo+63541)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bj = m.G1
	bk = Fn4449(m, l3, ad, b+64, b+80, l2, w, bj+63541)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto p
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bu == 0 {
		goto I
	}
	am = i + 4
	if am != 3 {
		h = h + 16
		i = am
		goto R
	}
	goto f
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto v
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ap, by)
	a = m.M
	if bz != 0 {
		goto Z
	}
	c = 134
	goto a
v:
	aq = Fn4346(m, V)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	c = 134
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
g:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
m:
	aK = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[288])))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[290])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Y, bX)
	a = m.M
	if r == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		j = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	j = r
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G32
	if b1 == b2 {
		goto ab
	}
	s = d
	k = 0
	aS = b + 68
	aT = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aU = Fn4342(m, s, aS, aT)
	a = m.M
	if k == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aU != 0 {
		t = aU
		goto O
	}
	c = 136
	goto a
ad:
	if A <= 1073741823 {
		goto ae
	}
	c = 135
	goto a
L:
	if z <= 1073741823 {
		goto af
	}
	c = 134
	goto a
M:
	aC = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[288])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[291])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if q == 0 {
		goto ag
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
	goto m
t:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[292])))
	o = m.Env.PyUnicode_Concat(m, bO, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto ad
	}
	if 1073741823 < A {
		goto z
	}
	au = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bP = m.G34
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn4342(m, bQ, b+68, -2147483647)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	ax = 135
	if p == 0 {
		c = ax
		goto a
	}
	ay = 0
	Fn4375(m, p, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		c = ax
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	aB = 135
	if aA == 0 {
		B = p
		C = aB
		goto g
	}
	c = aB
	goto a
N:
	bC = m.G27
	if W == bC {
		bD = m.G27
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
		bF = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bF
		goto j
	}
	bG = m.G25
	if W == bG {
		bH = m.G25
		bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
		bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bJ
		goto j
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[293])))
	bM = m.Env.PyObject_Format(m, f, bL)
	a = m.M
	n = bM
	goto j
ag:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto B
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aE, bU)
	a = m.M
	if bV != 0 {
		goto ah
	}
	c = 136
	goto a
B:
	aF = Fn4346(m, X)
	a = m.M
	if aF != 0 {
		d = aF
		goto m
	}
	c = 136
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 134
	if aG == 0 {
		B = e
		C = aH
		goto g
	}
	c = aH
	goto a
ae:
	aI = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 135
	if aI != 0 {
		c = aJ
		goto a
	}
	B = g
	C = aJ
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 <= 1073741823 {
		goto ai
	}
	c = 136
	goto a
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aj
	}
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aM, bZ)
	a = m.M
	if b0 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aN = Fn4346(m, Y)
	a = m.M
	if aN == 0 {
		goto C
	}
	j = aN
	goto w
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	s = Z
	k = aa
	aS = b + 64
	aT = 3
	goto ac
ai:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	a3 = 136
	if a2 != 0 {
		c = a3
		goto a
	}
	B = d
	C = a3
	goto g
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, W, a1, t, X, E, Y, F, Z, a2, a3, G, aa, H, ab int32
	var u, a4, a5, a6, a7, a8, ac, I, J, ad, a9, ae, af, K, h, i int32
	var ba, bb, bc, bd, ag, ah, v, L, be, N, bf, k, ai, aj, bg, bh int32
	var bi, ak, g, al, am, an, ao, ap, aq, bj, ar, bk, as, bl, bm, d int32
	var at, bn, au, bo, av, bp, bq, c, l, br, aw, bs, bt, bu, O, bv int32
	var bw, ax, bx, by, ay, bz, w, P, az, aA, aB, aC, n, bA, aD, Q int32
	var R, S, bB, bC, T, aE, bD, U, bE, bF, aF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, aG, bO, bP, aH, bQ, bR, bS, bT, bU, bV, aI, bW, bX int32
	var bY, bZ, b0, b1, aJ, V, b2, b3, j, aK, e, aL, aM, aN, aO, o int32
	var aP, x, y, aQ, f, z, aR, aS, A, aT, aU, p, B, b4, b5, b6 int32
	var C, aV, aW, D, aX, aY, aZ, q int32
	var b7 int64
	var b8, b9, r, s float64
	_, _ = a6, b6
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	W = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	b7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto f
	}
	if t == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29262
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+106450, b)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aZ = m.G1
	Fn4343(m, aZ+91393, 172, aZ+2051)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29262
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+106450, b+32)
	a = m.M
	goto f
B:
	p = h + 2
	goto e
C:
	p = h + 3
	goto e
i:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[288])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[296])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		g = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	g = k
r:
	al = m.Env.PyObject_IsInstance(m, v, g)
	a = m.M
	if al == -1 {
		aP = g
		goto s
	}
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
	if al != 0 {
		goto E
	}
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		f = ao
		goto d
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	f = aq
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = f
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		q = f
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		q = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = f
	goto h
u:
	ac = (2 - l2) & 3
	if ac == 0 {
		K = l2
		goto F
	}
	I = l2
	J = b + 72 + l2<<2
	ad = ac
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		p = I
		goto e
	}
	ae = I + 1
	af = ad + -1
	if af != 0 {
		I = ae
		J = J + 4
		ad = af
		goto G
	}
	K = ae
F:
	if uint32(l2+1) < 3 {
		goto i
	}
	h = K
	i = b + 72 + K<<2
H:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if ba == 0 {
		p = h
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bb != 0 {
		goto I
	}
	p = h + 1
	goto e
y:
	a7 = m.G1
	a8 = Fn4449(m, l3, X, b+56, b+72, l2, t, a7+91714)
	a = m.M
	if a8 < 0 {
		goto f
	}
	goto u
p:
	if l2 != 2 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto i
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a2 = m.G1
	a3 = Fn4449(m, l3, X, b+56, b+72, l2, t, a2+91714)
	a = m.M
	if a3 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto u
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto q
I:
	bc = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bd == 0 {
		goto C
	}
	ag = h + 4
	if ag != 2 {
		h = ag
		i = i + 16
		goto H
	}
	goto i
j:
	Fn4322(m, x)
	a = m.M
	Fn4322(m, y)
	a = m.M
	aQ = m.G1
	Fn4343(m, aQ+91393, 173, aQ+2051)
	a = m.M
	f = 0
	goto d
s:
	x = aP
	y = 0
	goto j
v:
	aP = 0
	goto s
D:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto N
	}
	bg = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, aj, bh)
	a = m.M
	if bi == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ak = Fn4346(m, N)
	a = m.M
	if ak == 0 {
		goto v
	}
	g = ak
	goto r
E:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[297])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto O
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, v, ar)
	a = m.M
	d = bl
P:
	at = 0
	if d != 0 {
		goto Q
	}
	x = 0
	y = at
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, v, ar)
	a = m.M
	d = bm
	goto P
Q:
	bn = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[297])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if av == 0 {
		goto R
	}
	bp = m.T0[av].(func(*base.Module, int32, int32) int32)(m, L, au)
	a = m.M
	c = bp
S:
	if c == 0 {
		x = d
		y = at
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G25
	if l != br {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G25
	if aw != bs {
		goto U
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bt = m.G26
	if base.F64_ne(b9, b8) != 0 {
		goto b
	}
	e = bt
a:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	if o == 1073741823 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		f = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto d
R:
	bq = m.Env.PyObject_GetAttr(m, L, au)
	a = m.M
	c = bq
	goto S
m:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	e = j
	goto a
n:
	b3 = m.G14
	j = b3
	goto m
o:
	b2 = m.G26
	if V == 0 {
		j = b2
		goto m
	}
	goto n
c:
	aJ = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aJ != 0 {
		e = aJ
		goto a
	}
	x = d
	y = c
	goto j
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = b0 - b1
	goto o
W:
	bH = m.G33
	if l != bH {
		goto X
	}
	bI = m.G26
	if d == c {
		e = bI
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G33
	if bJ != bK {
		goto c
	}
	bL = m.G14
	bM = m.G26
	bN = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bN != 0 {
		goto Y
	}
	aG = bL
Z:
	e = aG
	goto a
b:
	bG = m.G14
	e = bG
	goto a
T:
	bx = m.G27
	if l != bx {
		goto W
	}
	by = m.G26
	if d == c {
		e = by
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G27
	if ay != bz {
		goto aa
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != P {
		goto ab
	}
	n = int32(uint32(w) >> 3)
ac:
	bA = m.G26
	if n == 0 {
		j = bA
		goto m
	}
	if n == 1 {
		goto V
	}
	aD = n<<2 + 8
	Q = d + aD
	R = n
	S = c + aD
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bB - bC
	if uint32(R) < 2 {
		V = T
		goto o
	}
	aE = -4
	if T == 0 {
		Q = Q + aE
		R = R + -1
		S = S + aE
		goto ad
	}
	V = T
	goto o
U:
	bu = m.G27
	if aw != bu {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(O) {
		goto ae
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = m.G26
	if base.F64_ne(r, base.F64_convert_i32_s(bv*(1-O&3))) != 0 {
		goto b
	}
	e = bw
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	ax = O & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(ax) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if ax == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bD = m.G25
	if ay != bD {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(U) {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = m.G26
	if base.F64_ne(s, base.F64_convert_i32_s(bE*(1-U&3))) != 0 {
		goto b
	}
	e = bF
	goto a
ab:
	az = 3
	aA = w & az
	if aA != P&az {
		goto n
	}
	aB = 3
	aC = int32(uint32(w) >> (uint(aB) % 32))
	if base.B2i32(aC-int32(uint32(P)>>(uint(aB)%32)) != 0)&base.B2i32(aA != 1) != 0 {
		goto n
	}
	n = aC
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(s)<<1) {
		goto b
	}
	aF = U & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aF) {
		goto b
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aF == 0 {
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bO = m.G42
	if l != bO {
		goto ai
	}
	bP = m.G26
	if d == c {
		e = bP
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G42
	if aH != bQ {
		goto aj
	}
	bR = Fn4472(m, d, c)
	a = m.M
	e = bR
	goto a
Y:
	aG = bM
	goto Z
ai:
	bU = m.G38
	if l != bU {
		goto c
	}
	bV = m.G26
	if d == c {
		e = bV
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G38
	if aI != bW {
		goto ak
	}
	bX = Fn4474(m, d, c)
	a = m.M
	e = bX
	goto a
aj:
	bS = m.G38
	if aH != bS {
		goto c
	}
	bT = Fn4473(m, d, c)
	a = m.M
	e = bT
	goto a
ak:
	bY = m.G42
	if aI != bY {
		goto c
	}
	bZ = Fn4475(m, d, c)
	a = m.M
	e = bZ
	goto a
}
func Fn5973(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, h, i, j int32
	var k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[299])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[300])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[301])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[302])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[303])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[304])))
	W = m.G26
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[305])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[306])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[307])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[308])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[309])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[310])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[311])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[312])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[313])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[314])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[315])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[316])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[317])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[318])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[319])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[320])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[321])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[322])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[323])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[324])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[325])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[326])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[327])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[328])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[329])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5981(m, l+87561, 324, l+1665)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bv, b, O, P, Q, ai, R, aj, S, ak, T, al, U, am, V int32
	var bw, bx, an, by, ao, bz, ap, u, aq, bA, ar, bB, as, v, at, bC int32
	var au, bD, av, w, bE, W, bF, X, x, aw, ax, y, ay, az, aA, z int32
	var aB, Y, Z, aa, ab, aC, ac, aD, bG, aE, bH, aF, ad, bI, aG, bJ int32
	var aH, ae, bK, aI, bL, aJ, p, bM, aK, aL, bN, bO, bP, g, h, i int32
	var aM, A, af, ag, aN, bQ, aO, aP, j, bR, bS, aQ, aR, aS, aT, aU int32
	var c, aV, aW, aX, aY, aZ, B, d, a0, bT, bU, bV, a1, bW, bX, bY int32
	var q, a2, bZ, b0, b1, b2, e, r, s, a3, a4, l, n, a5, k, f int32
	var a6, a7, C, a8, a9, D, ba, bb, E, bc, bd, F, be, bf, G, bg int32
	var bh, bi, H, b3, b4, b5, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, N, br, bs, bt, t int32
	var bu, b6, b7, b8, ah int64
	_, _, _, _ = bM, bP, bR, b5
	o = 0
	bv = m.G0
	b = bv - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	O = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	if l3 == o {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 62496
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29262
	bM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aK = p + 7868
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 2 {
		goto G
	}
	aL = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, p+106450, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bt = m.G1
	Fn6255(m, bt+62385, 3382, bt+2714)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 62496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29262
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+106450, b+32)
	a = m.M
	goto f
b:
	aM = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[333])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[334])))
	if aN < 1 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bQ != 28 {
		goto x
	}
	aO = m.G1
	aP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[334]))) = aP
	j = *(*int32)(unsafe.Add(a, uint32(aO+958836+aP<<2)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(j))) = ah
	bR = m.Env.PyObject_Init(m, j, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aV {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aW + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aX + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ + 1
N:
	B = 3389
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = c
		n = B
		goto a
	}
	a0 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[335])))
	bU = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[336])))
	bV = m.Env.PyDict_SetItem(m, d, bT, bU)
	a = m.M
	if bV < 0 {
		goto k
	}
	a1 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[338])))
	bX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[336])))
	bY = m.Env.PyDict_SetItem(m, d, bW, bX)
	a = m.M
	if bY < 0 {
		goto k
	}
	q = m.G1
	a2 = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[340])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[341])))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[342])))
	e = Fn6233(m, q+818088, a2, bZ, c, b0, b1, b2)
	a = m.M
	if e == a2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= s {
		k = c
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	if s == 1073741823 {
		k = c
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		k = c
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = c
	f = e
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		t = f
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		t = f
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		t = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = f
	goto d
q:
	X = 0
	switch l2 + -2 {
	case 0:
		Y = X
		Z = o
		aa = X
		goto z
	case 1:
		az = o
		aA = X
		goto A
	case 2:
		ax = o
		goto B
	case 3:
		goto O
	default:
		goto D
	}
r:
	V = 0
	bw = m.G1
	bx = Fn6687(m, l3, l1+l2<<2, b+64, V, b+96, l2, P, bw+62496, V)
	a = m.M
	if bx < V {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an != 0 {
		u = an
		goto P
	}
	by = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ao {
		goto Q
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao + 1
Q:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	u = ap
P:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq != 0 {
		v = aq
		goto R
	}
	bA = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto S
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
S:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	v = as
R:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		w = at
		goto T
	}
	bC = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < au {
		goto U
	}
	bD = m.G26
	*(*int32)(unsafe.Add(a, uint32(bD))) = au + 1
U:
	av = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	w = av
T:
	if 1 < uint32(l2) {
		g = v
		h = w
		i = u
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE == 0 {
		bi = l2
		goto w
	}
	W = l2 + 1
	if W == 2 {
		g = v
		h = w
		i = u
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bF == 0 {
		bi = W
		goto w
	}
	g = v
	h = w
	i = u
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto v
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if aa != 0 {
		ad = aa
		goto ac
	}
	bG = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aE {
		goto ad
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aE + 1
ad:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	ad = aF
ac:
	if Y != 0 {
		ae = Y
		goto ae
	}
	bI = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aG {
		goto af
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aG + 1
af:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ae = aH
ae:
	if Z != 0 {
		g = ae
		h = Z
		i = ad
		goto b
	}
	bK = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aI {
		goto ag
	}
	bL = m.G26
	*(*int32)(unsafe.Add(a, uint32(bL))) = aI + 1
ag:
	aJ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	g = ae
	h = aJ
	i = ad
	goto b
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	Y = aA
	Z = az
	aa = z
	goto z
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	az = ax
	aA = y
	goto A
O:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ax = x
	goto B
E:
	aK = p + 8549
	goto F
G:
	aL = 2
	goto H
a:
	a5 = m.G1
	Fn6255(m, a5+62385, n, a5+2714)
	a = m.M
	k = l
	f = 0
	goto e
x:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+152))
	aQ = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if aQ != 0 {
		c = aQ
		goto I
	}
	aR = 3382
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		l = aS
		n = aR
		goto a
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	l = aU
	n = aR
	goto a
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		l = c
		n = B
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		l = c
		n = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = c
	n = B
	goto a
}
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bE, b, bF, aa, ab, as, bG, bH, q, H, bI, bJ, bK, I, at int32
	var J, au, av, aw, ax, K, bL, bM, bN, ay, az, L, ac, bO, bP, bQ int32
	var bR, aA, bS, aB, N, bT, bU, bV, aC, aD, d, ad, aE, aF, aG, bW int32
	var bX, bY, bZ, b0, b1, aH, ae, aI, b2, t, u, aJ, v, i, aK, b3 int32
	var w, aL, aM, r, O, b4, b5, j, aN, aO, aP, b6, b7, aQ, aR, aS int32
	var P, b8, aT, b9, af, Q, R, S, aU, T, c, x, k, l, ca, cb int32
	var aV, cc, ag, aW, ah, aX, aY, ai, U, aj, aZ, cd, ce, cf, a0, a1 int32
	var a2, a3, a4, a5, V, W, a6, cg, ch, ci, cj, n, a7, a8, a9, ba int32
	var ck, ak, cl, y, bb, bc, cm, cn, co, bd, o, cp, cq, al, am, be int32
	var bf, bg, bh, s, z, bi, bj, cr, bk, bl, bm, bn, X, bo, bp, e int32
	var f, g, h, Y, bq, br, A, p, B, C, bs, bt, bu, an, ao, ap int32
	var bv, D, E, F, bw, bx, by, bz, Z, bA, bB, G int32
	var cs, ct, cu, bC, aq, bD int64
	_, _ = bK, bN
	ar = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bF = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ar {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 3581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 107070
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+106450, b)
	a = m.M
b:
	bu = m.G1
	Fn9539(m, bu+3575, 171, bu+2456)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
s:
	if E == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		G = F
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		G = F
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = F
	goto c
i:
	bv = m.G1
	Fn9539(m, bv+3575, ap, bv+2456)
	a = m.M
	D = an
	E = ao
	F = au
	goto s
F:
	L = m.Env.PyLong_FromSsize_t(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ac = 0
	if L == ac {
		an = ac
		ao = ac
		ap = av
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = m.G27
	if bO != bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[344])))
	aD = bR
	d = L
H:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad&1 == 0 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
J:
	v = d
	i = d
K:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	b3 = m.G41
	w = Fn9538(m, b3, b+68, -2147483647)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	r = 179
	if w != 0 {
		goto L
	}
	e = 0
	f = aK
	g = r
	h = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	A = e
	p = f
	B = g
	C = h
d:
	if p == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	an = A
	ao = C
	ap = B
	goto i
M:
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = 173
	aw = m.Env.PyObject_Size(m, J)
	a = m.M
	if aw != -1 {
		goto F
	}
	ax = 0
	an = ax
	ao = ax
	ap = av
	goto i
q:
	if l2 != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	J = I
	goto k
r:
	bG = m.G1
	bH = Fn9618(m, l3, l1+l2<<2, b+64, b+60, l2, aa, bG+3581)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto M
	}
	if l2 != 0 {
		J = q
		goto k
	}
	if q != 0 {
		J = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 3581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 107070
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, H+106450, b+32)
	a = m.M
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto r
e:
	if t != 0 {
		v = t
		i = u
		goto K
	}
	aJ = 0
	e = aJ
	f = aJ
	g = 179
	h = u
	goto a
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF != 0 {
		goto Q
	}
	ae = aH
R:
	aI = base.I32_div_s(ae, int32(2))
	b2 = m.Env.PyLong_FromLong(m, aI-base.B2i32(ae < aI<<1))
	a = m.M
	t = b2
	u = d
	goto e
S:
	b1 = m.Env.PyNumber_FloorDivide(m, N, aC)
	a = m.M
	t = b1
	u = N
	goto e
G:
	aA = 0
	bS = Fn9645(m, b+76)
	a = m.M
	if !(aA <= bS) {
		aB = 0
		e = aB
		f = aA
		g = 173
		h = aB
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = m.G27
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[344])))
	if bT != bU {
		goto S
	}
	aD = aC
	d = N
	goto H
I:
	aF = ad & 2
	aG = int32(uint32(ad) >> 3)
	if aG == 1 {
		goto P
	}
	if aG != 2 {
		goto T
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = ct<<30 | cu
	if aF != 0 {
		goto U
	}
	aq = bC
V:
	bD = base.I64_div_s(aq, int64(2))
	bW = m.Env.PyLong_FromLongLong(m, bD-base.I64_extend_i32_u(base.B2i32(aq < bD<<1)))
	a = m.M
	t = bW
	u = d
	goto e
T:
	bX = m.G27
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+116))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	t = b0
	u = d
	goto e
U:
	aq = 0 - bC
	goto V
Q:
	ae = 0 - aH
	goto R
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	j = Fn9538(m, b5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if j == 0 {
		e = O
		f = 0
		g = r
		h = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G11
	if aP == b6 {
		goto W
	}
	b7 = m.G13
	if aP != b7 {
		goto X
	}
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ <= 1073741823 {
		goto Y
	}
	T = 0
	c = j
	x = 0
l:
	k = 0
	l = T
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if x != 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca != cb {
		goto aa
	}
	if aV <= l {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cc+l<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aW < 1073741824 {
		aY = aW
		ai = ag
		goto v
	}
	U = ag
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
	W = l + 1
ab:
	a6 = m.G5
	if V == a6 {
		n = a6
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ch = m.G27
	if cg == ch {
		n = V
		goto n
	}
	ci = Fn9645(m, b+76)
	a = m.M
	if 0 <= ci {
		goto ac
	}
	e = k
	f = c
	g = r
	h = i
	goto a
x:
	if 1073741823 < af {
		T = Q
		c = R
		x = S
		goto l
	}
	aU = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		T = Q
		c = R
		x = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	T = Q
	c = R
	x = S
	goto l
X:
	P = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if P != 0 {
		goto ad
	}
	e = O
	f = 0
	g = r
	h = i
	goto a
Y:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	aS = 0
	af = aR
	Q = aS
	R = j
	S = aS
	goto x
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	if aT == 0 {
		e = O
		f = P
		g = r
		h = i
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	af = b9
	Q = -1
	R = P
	S = aT
	goto x
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		a5 = a2
		goto ae
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	a5 = a4
ae:
	D = k
	E = i
	F = a5
	goto s
Z:
	aj = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj != 0 {
		V = aj
		W = l
		goto ab
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn9565(m, aZ, ce)
	a = m.M
	if cf != 0 {
		goto af
	}
	e = k
	f = c
	g = r
	h = i
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	U = ai
	goto w
aa:
	if aV <= l {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		U = ah
		goto w
	}
	aY = aX
	ai = ah
	goto v
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
n:
	if k == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[346])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[347])))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ak, cl)
	a = m.M
	if y == a9 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		o = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	o = y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G32
	if cp == cq {
		goto ah
	}
	s = 0
	z = o
	bi = -2147483646
	bj = b + 68
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = Fn9538(m, z, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	if s == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		goto aj
	}
	A = n
	p = c
	B = 180
	C = i
	goto d
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = cj
	goto n
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bc, cn)
	a = m.M
	if co != 0 {
		goto ak
	}
	e = n
	f = c
	g = 180
	h = i
	goto a
B:
	bd = Fn9548(m, ak)
	a = m.M
	if bd != 0 {
		o = bd
		goto z
	}
	e = n
	f = c
	g = 180
	h = i
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ah:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	s = am
	z = al
	bi = 3
	bj = b + 64
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		k = n
		l = W
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		k = n
		l = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	k = n
	l = W
	goto m
}
func Fn9650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bE, b, bF, aa, ab, as, bG, bH, q, H, bI, bJ, bK, I, at int32
	var J, au, av, aw, ax, K, bL, bM, bN, ay, az, L, ac, bO, bP, bQ int32
	var bR, aA, bS, aB, N, bT, bU, bV, aC, aD, d, ad, aE, aF, aG, bW int32
	var bX, bY, bZ, b0, b1, aH, ae, aI, b2, t, u, aJ, v, i, aK, b3 int32
	var w, aL, aM, r, O, b4, b5, j, aN, aO, aP, b6, b7, aQ, aR, aS int32
	var P, b8, aT, b9, af, Q, R, S, aU, T, c, x, k, l, ca, cb int32
	var aV, cc, ag, aW, ah, aX, aY, ai, U, aj, aZ, cd, ce, cf, a0, a1 int32
	var a2, a3, a4, a5, V, W, a6, cg, ch, ci, cj, n, a7, a8, a9, ba int32
	var ck, ak, cl, y, bb, bc, cm, cn, co, bd, o, cp, cq, al, am, be int32
	var bf, bg, bh, s, z, bi, bj, cr, bk, bl, bm, bn, X, bo, bp, e int32
	var f, g, h, Y, bq, br, A, p, B, C, bs, bt, bu, an, ao, ap int32
	var bv, D, E, F, bw, bx, by, bz, Z, bA, bB, G int32
	var cs, ct, cu, bC, aq, bD int64
	_, _ = bK, bN
	ar = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bF = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ar {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 5187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 107070
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+106450, b)
	a = m.M
b:
	bu = m.G1
	Fn9539(m, bu+5181, 211, bu+2456)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
s:
	if E == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		G = F
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		G = F
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = F
	goto c
i:
	bv = m.G1
	Fn9539(m, bv+5181, ap, bv+2456)
	a = m.M
	D = an
	E = ao
	F = au
	goto s
F:
	L = m.Env.PyLong_FromSsize_t(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ac = 0
	if L == ac {
		an = ac
		ao = ac
		ap = av
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = m.G27
	if bO != bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[344])))
	aD = bR
	d = L
H:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad&1 == 0 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
J:
	v = d
	i = d
K:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	b3 = m.G41
	w = Fn9538(m, b3, b+68, -2147483647)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	r = 214
	if w != 0 {
		goto L
	}
	e = 0
	f = aK
	g = r
	h = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	A = e
	p = f
	B = g
	C = h
d:
	if p == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	an = A
	ao = C
	ap = B
	goto i
M:
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = 213
	aw = m.Env.PyObject_Size(m, J)
	a = m.M
	if aw != -1 {
		goto F
	}
	ax = 0
	an = ax
	ao = ax
	ap = av
	goto i
q:
	if l2 != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	J = I
	goto k
r:
	bG = m.G1
	bH = Fn9618(m, l3, l1+l2<<2, b+64, b+60, l2, aa, bG+5187)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto M
	}
	if l2 != 0 {
		J = q
		goto k
	}
	if q != 0 {
		J = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 5187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 107070
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, H+106450, b+32)
	a = m.M
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto r
e:
	if t != 0 {
		v = t
		i = u
		goto K
	}
	aJ = 0
	e = aJ
	f = aJ
	g = 214
	h = u
	goto a
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF != 0 {
		goto Q
	}
	ae = aH
R:
	aI = base.I32_div_s(ae, int32(2))
	b2 = m.Env.PyLong_FromLong(m, aI-base.B2i32(ae < aI<<1))
	a = m.M
	t = b2
	u = d
	goto e
S:
	b1 = m.Env.PyNumber_FloorDivide(m, N, aC)
	a = m.M
	t = b1
	u = N
	goto e
G:
	aA = 0
	bS = Fn9645(m, b+76)
	a = m.M
	if !(aA <= bS) {
		aB = 0
		e = aB
		f = aA
		g = 213
		h = aB
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = m.G27
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[344])))
	if bT != bU {
		goto S
	}
	aD = aC
	d = N
	goto H
I:
	aF = ad & 2
	aG = int32(uint32(ad) >> 3)
	if aG == 1 {
		goto P
	}
	if aG != 2 {
		goto T
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = ct<<30 | cu
	if aF != 0 {
		goto U
	}
	aq = bC
V:
	bD = base.I64_div_s(aq, int64(2))
	bW = m.Env.PyLong_FromLongLong(m, bD-base.I64_extend_i32_u(base.B2i32(aq < bD<<1)))
	a = m.M
	t = bW
	u = d
	goto e
T:
	bX = m.G27
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+116))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	t = b0
	u = d
	goto e
U:
	aq = 0 - bC
	goto V
Q:
	ae = 0 - aH
	goto R
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	j = Fn9538(m, b5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if j == 0 {
		e = O
		f = 0
		g = r
		h = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G11
	if aP == b6 {
		goto W
	}
	b7 = m.G13
	if aP != b7 {
		goto X
	}
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ <= 1073741823 {
		goto Y
	}
	T = 0
	c = j
	x = 0
l:
	k = 0
	l = T
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if x != 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca != cb {
		goto aa
	}
	if aV <= l {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cc+l<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aW < 1073741824 {
		aY = aW
		ai = ag
		goto v
	}
	U = ag
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
	W = l + 1
ab:
	a6 = m.G5
	if V == a6 {
		n = a6
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ch = m.G27
	if cg == ch {
		n = V
		goto n
	}
	ci = Fn9645(m, b+76)
	a = m.M
	if 0 <= ci {
		goto ac
	}
	e = k
	f = c
	g = r
	h = i
	goto a
x:
	if 1073741823 < af {
		T = Q
		c = R
		x = S
		goto l
	}
	aU = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		T = Q
		c = R
		x = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	T = Q
	c = R
	x = S
	goto l
X:
	P = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if P != 0 {
		goto ad
	}
	e = O
	f = 0
	g = r
	h = i
	goto a
Y:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	aS = 0
	af = aR
	Q = aS
	R = j
	S = aS
	goto x
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	if aT == 0 {
		e = O
		f = P
		g = r
		h = i
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	af = b9
	Q = -1
	R = P
	S = aT
	goto x
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		a5 = a2
		goto ae
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	a5 = a4
ae:
	D = k
	E = i
	F = a5
	goto s
Z:
	aj = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj != 0 {
		V = aj
		W = l
		goto ab
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn9565(m, aZ, ce)
	a = m.M
	if cf != 0 {
		goto af
	}
	e = k
	f = c
	g = r
	h = i
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	U = ai
	goto w
aa:
	if aV <= l {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		U = ah
		goto w
	}
	aY = aX
	ai = ah
	goto v
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
n:
	if k == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[346])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[348])))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ak, cl)
	a = m.M
	if y == a9 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		o = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	o = y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G32
	if cp == cq {
		goto ah
	}
	s = 0
	z = o
	bi = -2147483646
	bj = b + 68
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = Fn9538(m, z, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	if s == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		goto aj
	}
	A = n
	p = c
	B = 215
	C = i
	goto d
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = cj
	goto n
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bc, cn)
	a = m.M
	if co != 0 {
		goto ak
	}
	e = n
	f = c
	g = 215
	h = i
	goto a
B:
	bd = Fn9548(m, ak)
	a = m.M
	if bd != 0 {
		o = bd
		goto z
	}
	e = n
	f = c
	g = 215
	h = i
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ah:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	s = am
	z = al
	bi = 3
	bj = b + 64
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		k = n
		l = W
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		k = n
		l = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	k = n
	l = W
	goto m
}
func Fn10263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, by, b, ac, E, F, ad, G, ae, H, bz, bA, af, bB, ag, bC int32
	var ah, I, ai, bD, aj, bE, ak, J, bF, t, bG, bH, bI, u, al, am int32
	var v, an, K, L, ao, bJ, ap, bK, aq, ar, bL, as, bM, at, N, O int32
	var bN, au, c, bO, av, bP, k, bQ, aw, ax, ay, bR, bS, bT, w, az int32
	var aA, x, aB, aC, aD, bU, e, aE, bV, P, bW, l, aF, aG, bX, bY int32
	var bZ, aH, h, aI, Q, aJ, aK, aL, aM, aN, aO, aP, aQ, b0, R, b1 int32
	var n, aR, aS, b2, b3, b4, aT, S, b5, b6, f, b7, b8, T, U, aU int32
	var aV, aW, aX, aY, o, V, aZ, a0, p, a1, a2, W, a3, a4, a5, g int32
	var b9, a6, ca, a7, cb, cc, a8, a9, ba, X, bb, Y, cd, i, bc, ce int32
	var cf, y, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, z, A, bo int32
	var bp, Z, aa, d, bq, ab, br, q, r, bs, bt, j, B, bu, bv, C int32
	var bw, bx, s int32
	var cg, ch int64
	_, _, _ = bI, bQ, bT
	D = 0
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == D {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19634
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	aw = k + 7868
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto G
	}
	ax = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto I
	}
	ay = k + 29262
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, k+106450, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aD = m.G1
	Fn10023(m, aD+19607, 1382, aD+1036)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
m:
	if e != 0 {
		goto K
	}
	d = 1389
a:
	bq = m.G1
	Fn10023(m, bq+19607, d, bq+1036)
	a = m.M
	ab = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == ab {
		j = ab
		goto g
	}
	q = br
	r = ab
n:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		j = r
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		s = j
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		s = j
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		s = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = j
	goto c
L:
	bU = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	e = bU
	goto m
i:
	bN = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[351])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if av == 0 {
		goto L
	}
	bP = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	e = bP
	goto m
j:
	switch l2 + -1 {
	case 0:
		K = D
		goto o
	case 1:
		goto M
	default:
		goto D
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
k:
	H = 0
	bz = m.G1
	bA = Fn10124(m, l3, l1+l2<<2, b+64, H, b+80, l2, E, bz+19634, H)
	a = m.M
	if bA < H {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af != 0 {
		I = af
		goto N
	}
	bB = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ag {
		goto O
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	I = ah
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai != 0 {
		J = ai
		goto P
	}
	bD = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aj {
		goto Q
	}
	bE = m.G14
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj + 1
Q:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	J = ak
P:
	if l2 != 0 {
		N = I
		O = J
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bF != 0 {
		N = I
		O = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 19634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+106450, b+32)
	a = m.M
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto k
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if K != 0 {
		ar = K
		goto U
	}
	bJ = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ap {
		goto V
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ap + 1
V:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = aq
U:
	bL = m.G14
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < as {
		goto W
	}
	bM = m.G14
	*(*int32)(unsafe.Add(a, uint32(bM))) = as + 1
W:
	at = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	N = ar
	O = at
	goto i
M:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	K = v
	goto o
E:
	aw = k + 8549
	goto F
G:
	ax = 1
	goto H
I:
	ay = k + 107070
	goto J
K:
	aE = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[352])))
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[353])))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bV, P, bW)
	a = m.M
	if l == 0 {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		h = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	h = l
p:
	aI = Fn10137(m, e, h)
	a = m.M
	if 0 <= aI {
		goto Z
	}
	Q = h
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aL = 1389
	if Q == 0 {
		d = aL
		goto a
	}
	z = aL
	A = Q
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		d = z
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		d = z
		goto a
	}
	Z = z
	aa = A
r:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = Z
	goto a
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if aI == 0 {
		goto ac
	}
	aQ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[352])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[355])))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, b0, R, b1)
	a = m.M
	if n == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		g = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	g = n
u:
	b9 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[351])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if a7 == 0 {
		goto ae
	}
	cb = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, g)
	a = m.M
	a8 = cb
af:
	if 0 <= a8 {
		goto ag
	}
	z = 1390
	A = g
	goto ab
Y:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ah
	}
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aG, bY)
	a = m.M
	if bZ == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aH = Fn10026(m, P)
	a = m.M
	if aH != 0 {
		h = aH
		goto p
	}
ai:
	Q = 0
	goto aa
ac:
	S = 1392
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[354])))
	f = Fn10004(m, b6)
	a = m.M
	if f == 0 {
		d = S
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = m.G32
	if b7 == b8 {
		goto aj
	}
	aY = b + 68
	o = f
	V = 0
	aZ = -2147483648
ak:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	p = Fn10007(m, o, aY, aZ, a0)
	a = m.M
	Fn9990(m, V)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p == 0 {
		d = S
		goto a
	}
	W = 0
	Fn10060(m, p, W, W, W)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		d = S
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	a5 = 1392
	if a4 == 0 {
		Z = a5
		aa = p
		goto r
	}
	d = a5
	goto a
ad:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto w
	}
	b2 = m.G20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aS, b3)
	a = m.M
	if b4 != 0 {
		goto al
	}
	d = 1390
	goto a
w:
	aT = Fn10026(m, R)
	a = m.M
	if aT != 0 {
		g = aT
		goto u
	}
	d = 1390
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aj:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
an:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aY = b + 64
	o = T
	V = U
	aZ = 1
	goto ak
ae:
	cc = m.Env.PyObject_SetAttr(m, c, a6, g)
	a = m.M
	a8 = cc
	goto af
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		Y = X
		goto ao
	}
	bb = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	Y = bb
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cd = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[356])))
	if i == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
aq:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[357])))
	y = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if y != 0 {
		goto ar
	}
	d = 1393
	goto a
ap:
	if Y <= 1073741823 {
		goto as
	}
	d = 1393
	goto a
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		q = c
		r = bj
		goto n
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	q = c
	r = bl
	goto n
as:
	bm = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1393
	if bm != 0 {
		d = bn
		goto a
	}
	Z = bn
	aa = c
	goto r
}
func Fn11015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bv, b, bw, T, U, ac, V, bx, by, l, B, bz, bA, bB, C int32
	var ad, q, ae, D, af, bC, ag, ah, u, bD, E, bE, bF, bG, ai, aj int32
	var W, bH, ak, al, am, an, ao, ap, d, aq, F, ar, r, as, bI, bJ int32
	var v, c, at, au, j, av, bK, bL, bM, bN, aw, bO, bP, ax, ay, az int32
	var aA, bQ, bR, bS, bT, aB, aC, X, aD, aE, aF, w, bU, bV, bW, bX int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, bY, bZ, i, aP, aQ, aR, G int32
	var aS, b0, aT, aU, n, b1, b2, aV, aW, aX, aY, k, aZ, a0, b3, x int32
	var b4, b5, b6, b7, b8, y, a1, a2, a3, a4, a5, a6, Y, b9, a7, ca int32
	var z, a8, a9, ba, bb, bc, bd, cb, s, be, bf, bg, H, Z, cc, cd int32
	var ce, bh, bi, cf, cg, aa, bj, bk, e, f, g, h, bl, I, J, K int32
	var L, N, O, P, Q, bm, bn, o, t, p, bo, bp, bq, br, R, bs int32
	var bt, A int32
	var ch, bu, S int64
	_, _, _, _ = bB, bD, bG, b1
	ab = 0
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bw = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == ab {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 77636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107070
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, E+106450, b)
	a = m.M
b:
	ap = m.G1
	Fn10735(m, ap+77604, 633, ap+3421)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
d:
	if p == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		A = o
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		A = o
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		A = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = o
	goto c
l:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		o = N
		t = P
		p = Q
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		o = N
		t = P
		p = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	o = N
	t = P
	p = Q
	goto d
f:
	if J == 0 {
		o = I
		t = K
		p = L
		goto d
	}
	N = I
	O = J
	P = K
	Q = L
	goto l
a:
	bl = m.G1
	Fn10735(m, bl+77604, h, bl+3421)
	a = m.M
	I = 0
	J = e
	K = f
	L = g
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		r = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		r = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
	r = F
n:
	as = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	v = 0
	c = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483646), v)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if c != 0 {
		goto D
	}
	e = 0
	f = d
	g = v
	h = 644
	goto a
p:
	W = 0
	bH = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ak = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	if ak != 0 {
		d = ak
		goto m
	}
	al = 633
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an <= 1073741823 {
		goto E
	}
	e = 0
	f = am
	g = W
	h = al
	goto a
F:
	if l == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	ae = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[359])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[360])))
	if af < 1 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bC != 16 {
		goto p
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[360]))) = ah
	u = *(*int32)(unsafe.Add(a, uint32(ag+1016228+ah<<2)+3868))
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(u))) = bu
	bD = m.Env.PyObject_Init(m, u, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	d = u
	goto m
i:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	q = C
	goto g
j:
	V = 0
	bx = m.G1
	by = Fn10924(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bx+77636, V)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by < V {
		goto F
	}
	if l2 != 0 {
		q = l
		goto g
	}
	if l != 0 {
		q = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 77636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107070
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+106450, b+32)
	a = m.M
	goto b
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto j
E:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	e = 0
	f = ao
	g = W
	h = al
	goto a
D:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
I:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[363])))
	bM = m.Env.PyObject_GetOptionalAttr(m, j, bL, b+64)
	a = m.M
	if bM != 0 {
		goto J
	}
	bN = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aw {
		goto K
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aw + 1
K:
	bP = m.G5
	ay = bP
L:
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	bQ = m.G26
	if c == bQ {
		goto r
	}
	bR = m.G14
	if c == bR {
		goto r
	}
	bS = m.G5
	if c != bS {
		goto M
	}
r:
	bT = m.G26
	aF = base.B2i32(c == bT)
N:
	if aF == 0 {
		goto O
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = m.G26
	if w == bU {
		goto s
	}
	bV = m.G14
	if w == bV {
		goto s
	}
	bW = m.G5
	if w != bW {
		goto P
	}
s:
	bX = m.G26
	aI = base.B2i32(w == bX)
Q:
	if aI != 0 {
		goto R
	}
O:
	aJ = 0
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		I = aK
		J = c
		K = d
		L = aJ
		goto f
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	I = aM
	J = c
	K = d
	L = aJ
	goto f
S:
	X = 648
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		e = c
		f = d
		g = v
		h = X
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		e = c
		f = d
		g = v
		h = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = d
	g = v
	h = X
	goto a
J:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto S
	}
	ay = ax
	goto L
M:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aB <= aC {
		aF = aC
		goto N
	}
	e = c
	f = d
	g = aB
	h = 649
	goto a
R:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
T:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i != 0 {
		goto U
	}
	e = c
	f = d
	g = 0
	h = 657
	goto a
P:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if aG <= aH {
		aI = aH
		goto Q
	}
	e = c
	f = d
	g = aG
	h = 649
	goto a
U:
	aR = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[365])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[366])))
	if aS < 1 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b0 != 32 {
		goto u
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[366]))) = aU
	n = *(*int32)(unsafe.Add(a, uint32(aT+1016228+aU<<2)+3904))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(n))) = S
	b1 = m.Env.PyObject_Init(m, n, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	k = n
V:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 + 1
X:
	b3 = m.G2
	x = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[367])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[368])))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[369])))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[370])))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[371])))
	y = Fn10935(m, b4, b3+6096, b5, k, b6, b7, b8)
	a = m.M
	if y == 0 {
		z = k
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[372])))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[373])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if a7 == 0 {
		goto Y
	}
	ca = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, Y, a6)
	a = m.M
	s = ca
Z:
	be = 659
	if s == 0 {
		e = c
		f = d
		g = y
		h = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bf = b + 68
	bg = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[374])))
	Z = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[375])))
	if Z != cc {
		goto aa
	}
	bh = 24
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(H+bh)))
	if bi == 0 {
		goto x
	}
	cf = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, bf, -2147483646, 0)
	a = m.M
	aa = cf
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aa != 0 {
		N = aa
		O = c
		P = d
		Q = y
		goto l
	}
	e = c
	f = d
	g = y
	h = be
	goto a
Y:
	cb = m.Env.PyObject_GetAttr(m, Y, a6)
	a = m.M
	s = cb
	goto Z
h:
	a8 = 656
	a9 = m.G1
	Fn10735(m, a9+36688, a8, a9+3421)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	e = c
	f = d
	g = 0
	h = a8
	goto a
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aV = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aV != 0 {
		k = aV
		goto V
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		z = aW
		goto h
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	z = aY
	goto h
x:
	cg = m.Env.PyObject_VectorcallDict(m, H, bf, int32(-2147483646), int32(0))
	a = m.M
	aa = cg
	goto ac
aa:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if cd&8 == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	bh = ce
	goto ab
}
func Fn11419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, Z, bk, J, K, aa, L, ab, N, bl, bm, ac, bn, ad, bo int32
	var ae, O, bp, z, bq, br, bs, A, af, ag, B, ah, P, Q, ai, bt int32
	var aj, bu, ak, j, al, C, R, am, bv, an, ao, s, bw, o, bx, ap int32
	var aq, ar, by, bz, bA, D, as, at, au, bB, av, aw, ax, ay, az, c int32
	var aA, aB, bC, p, bD, bE, bF, bG, aC, aD, S, aE, bH, aF, bI, T int32
	var bJ, t, aG, aH, bK, bL, bM, aI, e, bN, aJ, bO, aK, bP, bQ, f int32
	var E, aL, bR, bS, U, V, aM, aN, aO, aP, u, aQ, q, aR, aS, g int32
	var aT, aU, aV, aW, v, r, W, aX, aY, w, bT, bU, bV, bW, d, X int32
	var x, bX, bY, bZ, b0, h, b1, aZ, b2, a0, b3, b4, a1, F, a2, a3 int32
	var a4, a5, a6, b5, a7, a8, G, Y, a9, k, l, ba, bb, i, n, bc int32
	var bd, H, be, bf, I, bg, bh, y int32
	var b6, bi int64
	_, _, _, _ = bs, bw, bx, bA
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	b6 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71860
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	ap = o + 7868
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto H
	}
	aq = 2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto J
	}
	ar = o + 29262
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, o+106450, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	au = m.G1
	Fn11359(m, au+71830, 8, au+1730)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
b:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		y = i
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		y = i
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto e
p:
	i = 0
	n = bb
	goto b
a:
	ba = m.G1
	Fn11359(m, ba+71830, k, ba+1730)
	a = m.M
	bb = l
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		p = j
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = bC
M:
	bD = m.G26
	if p == bD {
		goto r
	}
	bE = m.G14
	if p == bE {
		goto r
	}
	bF = m.G5
	if p != bF {
		goto N
	}
r:
	bG = m.G26
	aD = base.B2i32(p == bG)
O:
	if aD == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		r = S
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = bH
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[383])))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[384])))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[380])))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[385])))
	d = Fn11356(m, w+888328, bT, c, bU, bV, bW)
	a = m.M
	if d != 0 {
		goto Q
	}
	k = 77
	l = c
	goto a
t:
	bB = *(*int32)(unsafe.Add(a, uint32(C)+152))
	av = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if av != 0 {
		c = av
		goto q
	}
	aw = 8
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		k = aw
		l = ax
		goto a
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	k = aw
	l = az
	goto a
f:
	al = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[378])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[379])))
	if am < 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bv != 16 {
		goto t
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[379]))) = ao
	s = *(*int32)(unsafe.Add(a, uint32(an+1022164+ao<<2)+444))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(s))) = bi
	bw = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
	goto q
l:
	switch l2 + -1 {
	case 0:
		P = 0
		goto u
	case 1:
		goto R
	default:
		goto E
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
m:
	N = 0
	bl = m.G1
	bm = Fn11420(m, l3, l1+l2<<2, b+56, N, b+72, l2, J, bl+71860, N)
	a = m.M
	if bm < N {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		O = ac
		goto S
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
T:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	O = ae
S:
	if l2 != 0 {
		j = O
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bp != 0 {
		j = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 71860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107070
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+106450, b+32)
	a = m.M
	goto h
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	goto m
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto n
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if P != 0 {
		j = P
		goto f
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto X
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
X:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	j = ak
	goto f
R:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	P = B
	goto u
F:
	ap = o + 8549
	goto G
H:
	aq = 1
	goto I
J:
	ar = o + 107070
	goto K
N:
	aC = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto O
	}
	k = 75
	l = c
	goto a
v:
	if 1073741823 < Y {
		i = G
		n = c
		goto b
	}
	a9 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		i = G
		n = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = G
	n = c
	goto b
Z:
	if 1073741823 < E {
		goto w
	}
	a7 = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	a8 = m.G1
	Fn11359(m, a8+71830, 75, a8+1730)
	a = m.M
	bb = c
	goto p
P:
	aF = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[380])))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[381])))
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, T, bJ)
	a = m.M
	if t == 0 {
		goto aa
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		e = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
	e = t
x:
	bN = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[382])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aK == 0 {
		goto ab
	}
	bP = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	f = bP
ac:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < E {
		goto y
	}
	aL = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = m.G32
	if bR == bS {
		goto ad
	}
	u = f
	aQ = b + 60
	q = 0
	aR = -2147483648
ae:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	g = Fn11358(m, u, aQ, aR)
	a = m.M
	if q == aS {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if g != 0 {
		goto af
	}
	k = 75
	l = c
	goto a
aa:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto A
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aH, bL)
	a = m.M
	if bM != 0 {
		goto ag
	}
	k = 75
	l = c
	goto a
A:
	aI = Fn11366(m, T)
	a = m.M
	if aI != 0 {
		e = aI
		goto x
	}
	k = 75
	l = c
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	bQ = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	f = bQ
	goto ac
ad:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	u = U
	aQ = b + 56
	q = V
	aR = 1
	goto ae
af:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		r = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	if v == 1073741823 {
		r = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = g
	goto c
Q:
	X = 0
	x = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[386])))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[384])))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[380])))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[387])))
	h = Fn11356(m, x+888344, bX, X, bY, bZ, b0)
	a = m.M
	if h == X {
		goto g
	}
	b1 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[388])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if a0 == 0 {
		goto aj
	}
	b3 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, aZ, h)
	a = m.M
	a1 = b3
ak:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 < 0 {
		goto al
	}
	if 1073741823 < F {
		goto C
	}
	a2 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 <= 1073741823 {
		goto am
	}
	i = d
	n = c
	goto b
g:
	a6 = m.G1
	Fn11359(m, a6+71830, 85, a6+1730)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	G = X
	Y = b5
	goto v
aj:
	b4 = m.Env.PyObject_SetAttr(m, d, aZ, h)
	a = m.M
	a1 = b4
	goto ak
al:
	if 1073741823 < F {
		goto g
	}
	a5 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
am:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	G = d
	Y = a4
	goto v
}
func Fn12063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bG, b, as, v, at, S, au, T, av, U, aw, bH, bI, V, ax int32
	var W, ay, X, az, w, bJ, bK, bL, bM, bN, aA, aB, Y, Z, bO, aa int32
	var ab, j, k, bP, bQ, bR, bS, aC, c, ac, x, y, ad, aD, d, aE int32
	var aF, bT, aG, aH, aI, bU, z, ae, aJ, aK, aL, aM, aN, bV, bW, bX int32
	var bY, af, aO, aP, aQ, aR, A, o, aS, ag, ah, ai, bZ, b0, aj, aT int32
	var b1, b2, ak, l, h, aU, aV, b3, al, aW, b4, b5, p, am, b6, b7 int32
	var e, B, b8, aX, b9, aY, ca, cb, C, f, aZ, a0, a1, q, an, a2 int32
	var a3, cc, cd, ao, ap, a4, a5, a6, a7, a8, r, aq, a9, s, ba, bb int32
	var bc, bd, n, be, bf, bg, bh, bi, D, bj, bk, bl, bm, bn, bo, bp int32
	var E, i, F, G, H, I, J, bq, br, bs, g, K, bt, bu, L, bv int32
	var bw, N, bx, by, t, O, ce, cf, cg, P, bz, bA, Q, bB, bC, R int32
	var bD, bE, bF, u int32
	var ch, ci int64
	_, _ = bL, cg
	ar = 0
	bG = m.G0
	b = bG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == ar {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto n
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 18597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29262
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, w+106450, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bF = m.G1
	Fn11792(m, bF+18572, 416, bF+1278)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 18597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29262
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, O+106450, b+32)
	a = m.M
	goto d
E:
	t = k + 2
	goto b
F:
	t = k + 3
	goto b
G:
	t = l2 + Z
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.Env.PyObject_Size(m, y)
	a = m.M
	if ad != -1 {
		goto H
	}
	aE = 417
I:
	aF = 0
	aP = aE
	aQ = aF
	aR = aF
J:
	A = 0
	E = aP
	i = A
	F = A
	G = aQ
	H = aR
	I = A
	J = A
k:
	Fn11751(m, H)
	a = m.M
	Fn11751(m, G)
	a = m.M
	Fn11751(m, J)
	a = m.M
	Fn11751(m, I)
	a = m.M
	Fn11751(m, F)
	a = m.M
	bq = m.G1
	Fn11792(m, bq+18572, E, bq+1278)
	a = m.M
	if i == 0 {
		g = x
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		g = x
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		g = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		u = g
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		u = g
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		u = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	u = g
	goto f
q:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ab = l2
		goto K
	}
	Y = b + 80 + l2<<2
	Z = 0
L:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO == 0 {
		goto G
	}
	aa = Z + 1
	if aB^aa != 3 {
		Y = Y + 4
		Z = aa
		goto L
	}
	ab = l2 + aa
K:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + ab<<2
	k = ab
M:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP == 0 {
		t = k
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bQ != 0 {
		goto N
	}
	t = k + 1
	goto b
B:
	bM = m.G1
	bN = Fn11978(m, l3, at, b+64, b+80, l2, v, bM+18597)
	a = m.M
	if bN < 0 {
		goto d
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto g
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bH = m.G1
	bI = Fn11978(m, l3, at, b+64, b+80, l2, v, bH+18597)
	a = m.M
	if bI < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto q
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto o
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto p
N:
	bR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bR == 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bS == 0 {
		goto F
	}
	aC = k + 4
	if aC != 3 {
		j = j + 16
		k = aC
		goto M
	}
	goto g
a:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if l == 0 {
		goto U
	}
	b3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[391])))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		p = al
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[391])))
	p = b5
V:
	am = 420
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[392])))
	e = Fn11787(m, b7)
	a = m.M
	if e == 0 {
		goto s
	}
	B = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if B != 0 {
		goto W
	}
	bj = e
	bk = 0
X:
	bl = am
	bm = bj
	bn = bk
	bo = 0
Y:
	bp = 0
	E = bl
	i = p
	F = bp
	G = bm
	H = bn
	I = bp
	J = bo
	goto k
t:
	if o == 0 {
		l = aH
		h = c
		goto a
	}
	if o == 1 {
		goto Z
	}
	aS = o<<2 + 8
	ag = o
	ah = c + aS
	ai = d + aS
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = bZ - b0
	if uint32(ag) < 2 {
		ak = aj
		goto u
	}
	aT = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + aT
		ai = ai + aT
		goto aa
	}
	ak = aj
u:
	l = base.B2i32(ak != 0)
	h = c
	goto a
ab:
	bT = m.G5
	if d != bT {
		goto ac
	}
	aG = m.G5
	if c != aG {
		goto v
	}
	l = 0
	h = aG
	goto a
H:
	aD = 418
	d = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if d != 0 {
		goto ab
	}
	aE = aD
	goto I
w:
	aO = 0
	if aO <= af {
		l = af
		h = c
		goto a
	}
	aP = aD
	aQ = aO
	aR = d
	goto J
v:
	bX = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	bY = Fn12007(m, bX)
	a = m.M
	af = bY
	goto w
ac:
	aH = 0
	if d == c {
		l = aH
		h = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G27
	if aI != bU {
		goto ad
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != ae {
		goto ae
	}
	o = int32(uint32(z) >> 3)
	goto t
ad:
	bV = m.G25
	if aI != bV {
		goto v
	}
	bW = Fn12002(m, d, c)
	a = m.M
	af = bW
	goto w
ae:
	aJ = 3
	aK = z & aJ
	if aK != ae&aJ {
		goto af
	}
	aL = 3
	aM = int32(uint32(z) >> (uint(aL) % 32))
	aN = 0
	if base.B2i32(aM-int32(uint32(ae)>>(uint(aL)%32)) != aN)&base.B2i32(aK != 1) == aN {
		o = aM
		goto t
	}
af:
	l = 1
	h = c
	goto a
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = b1 - b2
	goto u
h:
	bj = 0
	bk = D
	goto X
U:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		g = bg
		goto c
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	g = bi
	goto c
ag:
	n = 0
	Fn11826(m, s, n, n, n)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		D = n
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		D = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = n
	goto h
s:
	D = 0
	goto h
W:
	b8 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[393])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aY == 0 {
		goto ah
	}
	ca = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, ac, aX)
	a = m.M
	C = ca
ai:
	if C != 0 {
		goto aj
	}
	bl = 421
	bm = e
	bn = 0
	bo = B
	goto Y
ah:
	cb = m.Env.PyObject_GetAttr(m, ac, aX)
	a = m.M
	C = cb
	goto ai
aj:
	f = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if f == 0 {
		aZ = 0
		E = am
		i = p
		F = aZ
		G = e
		H = aZ
		I = C
		J = B
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	q = m.Env.PyUnicode_Format(m, p, f)
	a = m.M
	if q == 0 {
		an = 0
		E = am
		i = p
		F = f
		G = e
		H = an
		I = an
		J = an
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G32
	if cc == cd {
		goto am
	}
	a8 = b + 68
	r = e
	aq = 0
	a9 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	s = Fn11785(m, r, a8, a9)
	a = m.M
	Fn11751(m, aq)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if s != 0 {
		goto ag
	}
	goto s
am:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a4 + 1
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	a8 = b + 64
	r = ao
	aq = ap
	a9 = 2
	goto an
}
func Fn12177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, z, ai, O, aj, P, ak, bn, bo, Q, al, R, am int32
	var A, bp, bq, br, bs, bt, an, S, T, ao, bu, ap, aq, U, p, q int32
	var bv, bw, bx, by, ar, as, B, C, bz, V, bA, u, at, au, bB, bC int32
	var bD, av, d, bE, aw, bF, ax, bG, bH, e, D, ay, bI, bJ, W, X int32
	var az, aA, aB, aC, v, aD, r, aE, c, aF, aG, aH, aI, bK, bL, bM int32
	var bN, bO, bP, aJ, Y, Z, aK, aL, aM, aN, h, bQ, aa, i, bR, aO int32
	var ab, aP, ac, aQ, bS, E, j, k, bT, aR, bU, aS, bV, bW, l, ad int32
	var bX, aT, bY, aU, bZ, b0, n, w, ae, b1, b2, b3, F, aV, aW, aX int32
	var b4, aY, b5, b6, aZ, a0, a1, a2, a3, G, a4, a5, a6, a7, a8, a9 int32
	var s, t, ba, o, f, b7, af, H, ag, bb, g, I, bc, bd, J, be int32
	var bf, x, K, b8, b9, ca, L, bg, bh, N, bi, bj, bk, y int32
	var cb int64
	_, _ = br, ca
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	cb = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29262
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+106450, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bk = m.G1
	Fn11792(m, bk+91660, 1431, bk+1278)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29262
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, K+106450, b+32)
	a = m.M
	goto d
E:
	x = p + 2
	goto c
F:
	x = p + 3
	goto c
g:
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[396])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[397])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if u == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
r:
	bE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[398])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ax == 0 {
		goto H
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	e = bG
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	ay = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G32
	if bI == bJ {
		goto K
	}
	v = e
	aD = -2147483646
	r = 0
	aE = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn11785(m, v, aE, aD)
	a = m.M
	if r == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if c == 0 {
		goto k
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[399])))
	if c == bL {
		goto M
	}
	bM = m.G26
	if c == bM {
		goto u
	}
	bN = m.G14
	if c == bN {
		goto u
	}
	bO = m.G5
	if c != bO {
		goto N
	}
u:
	bP = m.G26
	aL = base.B2i32(c == bP)
O:
	if aL != 0 {
		goto P
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto Q
	}
	g = c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = g
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		y = g
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = g
	goto f
v:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 56 + l2<<2
	ao = an
S:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		x = S
		goto c
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto S
	}
	U = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = U
	q = b + 56 + U<<2
T:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv == 0 {
		x = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bw != 0 {
		goto U
	}
	x = p + 1
	goto c
B:
	bs = m.G1
	bt = Fn11978(m, l3, ai, b+64, b+56, l2, z, bs+91714)
	a = m.M
	if bt < 0 {
		goto d
	}
	goto v
p:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bn = m.G1
	bo = Fn11978(m, l3, ai, b+64, b+56, l2, z, bn+91714)
	a = m.M
	if bo < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
U:
	bx = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if by == 0 {
		goto F
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto T
	}
	goto g
w:
	if 1073741823 < af {
		g = H
		goto h
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if bb != 0 {
		g = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = H
	goto h
a:
	if f == 0 {
		g = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = b7
	H = o
	ag = f
	goto w
b:
	ba = m.G1
	Fn11792(m, ba+91660, s, ba+1278)
	a = m.M
	o = 0
	f = t
	goto a
k:
	s = 1432
	t = 0
	goto b
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Z
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	av = Fn11799(m, V)
	a = m.M
	if av == 0 {
		goto k
	}
	d = av
	goto r
H:
	bH = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	e = bH
	goto I
P:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aa = bQ
aa:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == 0 {
		goto ab
	}
	bR = m.G5
	if i != bR {
		goto ac
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aO != 0 {
		aa = aO
		goto aa
	}
	ab = 0
	E = ab
	j = ab
	k = ab
ad:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[400])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto ae
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, C, aR)
	a = m.M
	l = bV
af:
	ad = 0
	if l == ad {
		ae = ad
		goto x
	}
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[400])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto ag
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, B, aT)
	a = m.M
	n = bZ
ah:
	if n == 0 {
		ae = ad
		goto x
	}
	w = Fn12080(m, l, n)
	a = m.M
	if w != 0 {
		goto ai
	}
	ae = n
x:
	Fn11751(m, l)
	a = m.M
	Fn11751(m, ae)
	a = m.M
	b1 = m.G4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn11992(m, h, b2)
	a = m.M
	if b3 == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aV
	if F == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	b4 = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aY {
		goto ak
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = aY + 1
ak:
	Fn11986(m, h, j, E, k)
	a = m.M
	b6 = m.G14
	o = b6
	f = c
	goto a
J:
	Y = 1432
	Z = 0
	if 1073741823 < D {
		s = Y
		t = Z
		goto b
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		s = Y
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = Y
	t = Z
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
al:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
am:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	v = W
	aD = 3
	r = X
	aE = b + 64
	goto L
N:
	aJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aJ {
		aL = aJ
		goto O
	}
	s = 1433
	t = c
	goto b
Q:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	af = aN
	H = c
	ag = c
	goto w
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	bS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	E = i
	j = ac
	k = bS
	goto ad
ae:
	bW = m.Env.PyObject_GetAttr(m, C, aR)
	a = m.M
	l = bW
	goto af
aj:
	Fn11986(m, h, j, E, k)
	a = m.M
	s = 1436
	t = c
	goto b
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = E
	if G == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		o = w
		f = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		o = w
		f = c
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		o = w
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = w
	f = c
	goto a
ag:
	b0 = m.Env.PyObject_GetAttr(m, B, aT)
	a = m.M
	n = b0
	goto ah
}
func Fn12204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a8, b, a9, H, I, X, ba, bb, o, w, bc, bd, be, x, Y int32
	var p, Z, bf, aa, bg, ab, bh, y, bi, bj, bk, ac, ad, bl, j, J int32
	var bm, f, bn, bo, bp, ae, af, ag, z, K, bq, br, bs, ah, ai, bt int32
	var bu, i, aj, ak, al, am, an, bv, bw, ao, ap, L, aq, ar, as, N int32
	var bx, by, bz, at, au, av, A, O, bA, bB, bC, aw, ax, bD, bE, g int32
	var ay, az, aA, aB, bF, bG, d, aC, P, aD, aE, aF, aG, aH, aI, Q int32
	var bH, k, t, aJ, u, aK, aL, bI, h, aM, aN, R, bJ, S, aO, aP int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, B, bV, T, aQ, bW int32
	var C, bX, bY, bZ, aR, s, D, U, aS, aT, aU, aV, E, aW, aX, b0 int32
	var b1, b2, b3, b4, e, c, F, aY, aZ, a0, V, l, n, a1, a2, q int32
	var r, a3, a4, G, a5, a6, a7, v int32
	var b5 int64
	_, _, _ = be, bk, b4
	W = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	a9 = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	if l3 == W {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 58360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 107070
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+106450, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn11792(m, a7+58244, 1961, a7+1278)
	a = m.M
	v = 0
d:
	m.G0 = b + 96
	return v
m:
	J = 0
	if j != 0 {
		goto A
	}
	e = 1962
	c = J
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	a0 = m.G1
	Fn11792(m, a0+58244, e, a0+1278)
	a = m.M
	V = 0
	if j == V {
		q = V
		r = c
		goto f
	}
	l = V
	n = c
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		q = l
		r = n
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		q = l
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = l
	r = n
f:
	if r == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		v = q
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		v = q
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		v = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = q
	goto d
B:
	bl = m.Env.PyObject_GetAttr(m, p, aa)
	a = m.M
	j = bl
	goto m
C:
	if o == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[402])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == Z {
		goto B
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	j = bh
	goto m
k:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	p = x
	goto h
l:
	ba = m.G1
	bb = Fn11978(m, l3, l1+l2<<2, b+80, b+76, l2, H, ba+58360)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < 0 {
		goto C
	}
	if l2 != 0 {
		p = o
		goto h
	}
	if o != 0 {
		p = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 58360
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 107070
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+106450, b+48)
	a = m.M
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto l
A:
	bm = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != bm {
		goto F
	}
	if f != 0 {
		goto G
	}
	bn = m.G1
	bo = m.G6
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+52889)
	a = m.M
	e = 1964
	c = J
	goto a
F:
	if f != 0 {
		goto H
	}
	bx = m.G1
	by = m.G6
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+52889)
	a = m.M
	e = 1966
	c = J
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	af = b + 84
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[403])))
	K = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[404])))
	if K != bq {
		goto J
	}
	ah = 24
K:
	ai = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	if ai == 0 {
		goto n
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, af, -2147483646, 0)
	a = m.M
	i = bt
L:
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
	al = 1964
	if i != 0 {
		goto M
	}
	e = al
	c = 0
	goto a
n:
	bu = m.Env.PyObject_VectorcallDict(m, z, af, int32(-2147483646), int32(0))
	a = m.M
	i = bu
	goto L
J:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if br&8 == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ah = bs
	goto K
M:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ao = m.Env.PyObject_VectorcallMethod(m, bw, b+80, int32(-2147483647), an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap < 1073741824 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
i:
	N = 0
	if ao == N {
		e = al
		c = N
		goto a
	}
	l = ao
	n = N
	goto c
O:
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ar = L
Q:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if 1073741823 < aq {
		goto i
	}
	ar = aq
	goto Q
H:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	au = b + 84
	av = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[403])))
	O = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[404])))
	if O != bA {
		goto S
	}
	aw = 24
T:
	ax = *(*int32)(unsafe.Add(a, uint32(A+aw)))
	if ax == 0 {
		goto p
	}
	bD = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, au, -2147483646, 0)
	a = m.M
	g = bD
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g != 0 {
		goto V
	}
	e = 1966
	c = 0
	goto a
p:
	bE = m.Env.PyObject_VectorcallDict(m, A, au, int32(-2147483646), int32(0))
	a = m.M
	g = bE
	goto U
S:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bB&8 == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aw = bC
	goto T
V:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
W:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bG, b+80, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto j
	}
	P = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		aE = P
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD
X:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if d == 0 {
		aG = m.G1
		Fn11792(m, aG+58244, 1966, aG+1278)
		a = m.M
		aH = 0
		l = aH
		n = aH
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	if Q == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bH == 0 {
		goto r
	}
	k = 1967
	t = m.Env.PyLong_FromSsize_t(m, int32(30))
	a = m.M
	if t == 0 {
		e = k
		c = d
		goto a
	}
	aJ = m.G5
	u = m.Env.PySlice_New(m, aJ, t, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		e = k
		c = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if h == 0 {
		e = k
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = m.G33
	if R != bJ {
		goto Y
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		aP = S
		goto Z
	}
	aO = S + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = aO
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	T = aP
aa:
	if 1073741823 < T {
		goto u
	}
	aQ = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bW = m.G1
	C = m.Env.PyObject_Str(m, j)
	a = m.M
	if C == 0 {
		e = k
		c = d
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[406])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = m.G33
	if bY == bZ {
		s = C
		goto ab
	}
	aR = Fn11979(m, C, bX)
	a = m.M
	if aR == 0 {
		e = k
		c = d
		goto a
	}
	s = aR
ab:
	D = Fn11980(m, b+92, s)
	a = m.M
	if D == 0 {
		E = s
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		l = D
		n = d
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		l = D
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = D
	n = d
	goto c
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = m.G1
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, b1+71406, b)
	a = m.M
	e = 1967
	c = d
	goto a
v:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		e = k
		c = d
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		e = k
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = k
	c = d
	goto a
Y:
	bK = m.G27
	if R != bK {
		goto ac
	}
	bL = m.G27
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
	bN = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	B = bN
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == 0 {
		E = h
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	T = bV
	goto aa
ac:
	bO = m.G25
	if R == bO {
		bP = m.G25
		bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
		bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		B = bR
		goto x
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[406])))
	bU = m.Env.PyObject_Format(m, h, bT)
	a = m.M
	B = bU
	goto x
}
func Fn12231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, z, ai, O, aj, P, ak, bn, bo, Q, al, R, am int32
	var A, bp, bq, br, bs, bt, an, S, T, ao, bu, ap, aq, U, p, q int32
	var bv, bw, bx, by, ar, as, B, C, bz, V, bA, u, at, au, bB, bC int32
	var bD, av, d, bE, aw, bF, ax, bG, bH, e, D, ay, bI, bJ, W, X int32
	var az, aA, aB, aC, v, aD, r, aE, c, aF, aG, aH, aI, bK, bL, bM int32
	var bN, bO, bP, aJ, Y, Z, aK, aL, aM, aN, h, bQ, aa, i, bR, aO int32
	var ab, aP, ac, aQ, bS, E, j, k, bT, aR, bU, aS, bV, bW, l, ad int32
	var bX, aT, bY, aU, bZ, b0, n, w, ae, b1, b2, b3, F, aV, aW, aX int32
	var b4, aY, b5, b6, aZ, a0, a1, a2, a3, G, a4, a5, a6, a7, a8, a9 int32
	var s, t, ba, o, f, b7, af, H, ag, bb, g, I, bc, bd, J, be int32
	var bf, x, K, b8, b9, ca, L, bg, bh, N, bi, bj, bk, y int32
	var cb int64
	_, _ = br, ca
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	cb = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29262
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+106450, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bk = m.G1
	Fn11792(m, bk+91629, 2225, bk+1278)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29262
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, K+106450, b+32)
	a = m.M
	goto d
E:
	x = p + 2
	goto c
F:
	x = p + 3
	goto c
g:
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[396])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[407])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if u == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
r:
	bE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[398])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ax == 0 {
		goto H
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	e = bG
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	ay = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G32
	if bI == bJ {
		goto K
	}
	v = e
	aD = -2147483646
	r = 0
	aE = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn11785(m, v, aE, aD)
	a = m.M
	if r == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if c == 0 {
		goto k
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[399])))
	if c == bL {
		goto M
	}
	bM = m.G26
	if c == bM {
		goto u
	}
	bN = m.G14
	if c == bN {
		goto u
	}
	bO = m.G5
	if c != bO {
		goto N
	}
u:
	bP = m.G26
	aL = base.B2i32(c == bP)
O:
	if aL != 0 {
		goto P
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto Q
	}
	g = c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = g
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		y = g
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = g
	goto f
v:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 56 + l2<<2
	ao = an
S:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		x = S
		goto c
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto S
	}
	U = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = U
	q = b + 56 + U<<2
T:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv == 0 {
		x = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bw != 0 {
		goto U
	}
	x = p + 1
	goto c
B:
	bs = m.G1
	bt = Fn11978(m, l3, ai, b+64, b+56, l2, z, bs+91714)
	a = m.M
	if bt < 0 {
		goto d
	}
	goto v
p:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bn = m.G1
	bo = Fn11978(m, l3, ai, b+64, b+56, l2, z, bn+91714)
	a = m.M
	if bo < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
U:
	bx = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if by == 0 {
		goto F
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto T
	}
	goto g
w:
	if 1073741823 < af {
		g = H
		goto h
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if bb != 0 {
		g = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = H
	goto h
a:
	if f == 0 {
		g = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = b7
	H = o
	ag = f
	goto w
b:
	ba = m.G1
	Fn11792(m, ba+91629, s, ba+1278)
	a = m.M
	o = 0
	f = t
	goto a
k:
	s = 2226
	t = 0
	goto b
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Z
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	av = Fn11799(m, V)
	a = m.M
	if av == 0 {
		goto k
	}
	d = av
	goto r
H:
	bH = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	e = bH
	goto I
P:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aa = bQ
aa:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == 0 {
		goto ab
	}
	bR = m.G5
	if i != bR {
		goto ac
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aO != 0 {
		aa = aO
		goto aa
	}
	ab = 0
	E = ab
	j = ab
	k = ab
ad:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[400])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto ae
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, C, aR)
	a = m.M
	l = bV
af:
	ad = 0
	if l == ad {
		ae = ad
		goto x
	}
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[400])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto ag
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, B, aT)
	a = m.M
	n = bZ
ah:
	if n == 0 {
		ae = ad
		goto x
	}
	w = Fn12080(m, l, n)
	a = m.M
	if w != 0 {
		goto ai
	}
	ae = n
x:
	Fn11751(m, l)
	a = m.M
	Fn11751(m, ae)
	a = m.M
	b1 = m.G4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn11992(m, h, b2)
	a = m.M
	if b3 == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aV
	if F == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	b4 = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aY {
		goto ak
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = aY + 1
ak:
	Fn11986(m, h, j, E, k)
	a = m.M
	b6 = m.G14
	o = b6
	f = c
	goto a
J:
	Y = 2226
	Z = 0
	if 1073741823 < D {
		s = Y
		t = Z
		goto b
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		s = Y
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = Y
	t = Z
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
al:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
am:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	v = W
	aD = 3
	r = X
	aE = b + 64
	goto L
N:
	aJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aJ {
		aL = aJ
		goto O
	}
	s = 2227
	t = c
	goto b
Q:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	af = aN
	H = c
	ag = c
	goto w
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	bS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	E = i
	j = ac
	k = bS
	goto ad
ae:
	bW = m.Env.PyObject_GetAttr(m, C, aR)
	a = m.M
	l = bW
	goto af
aj:
	Fn11986(m, h, j, E, k)
	a = m.M
	s = 2230
	t = c
	goto b
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = E
	if G == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		o = w
		f = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		o = w
		f = c
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		o = w
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = w
	f = c
	goto a
ag:
	b0 = m.Env.PyObject_GetAttr(m, B, aT)
	a = m.M
	n = b0
	goto ah
}
