//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p83"
	"unsafe"
)

func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bQ, b, bR, O, P, ad, bS, bT, o, J, bU, bV, bW, K, ae int32
	var f, af, bX, Q, bY, v, ag, L, bZ, b0, b1, ah, ai, aj, b2, b3 int32
	var b4, ak, al, k, b5, b6, R, S, am, an, ao, ap, q, aq, w, ar int32
	var g, as, at, au, av, T, b7, b8, b9, ca, aw, ax, ay, az, aA, aB int32
	var cb, U, cc, x, aC, aD, cd, ce, cf, aE, d, aF, cg, V, ch, y int32
	var aG, aH, ci, cj, ck, aI, l, cl, cm, W, X, aJ, aK, aL, aM, r int32
	var z, aN, aO, A, aP, aQ, aR, aS, cn, co, Y, Z, aT, aU, aV, aW int32
	var s, aX, B, aY, h, aZ, a0, a1, a2, a3, a4, cp, cq, cr, cs, a5 int32
	var a6, a7, a8, a9, ct, ba, cu, bb, cv, cw, n, bc, cx, aa, cy, C int32
	var bd, be, cz, cA, cB, bf, p, bg, bh, bi, bj, bk, cC, bl, cD, bm int32
	var cE, cF, e, bn, bo, bp, cG, cH, i, bq, ab, br, bs, bt, cI, cJ int32
	var cK, cL, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, D, E int32
	var F, bG, bH, G, H, t, u, bI, bJ, c, bK, bL, bM, bN, j, N int32
	var bO, bP, I int32
	var cM int64
	_, _ = bW, b1
	ac = 0
	bQ = m.G0
	b = bQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bR = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	if l3 == ac {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 28580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+88888, b)
	a = m.M
c:
	al = m.G1
	Fn762(m, al+28561, 521, al+2085)
	a = m.M
	I = 0
d:
	m.G0 = b + 64
	return I
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		I = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		I = j
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		I = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	I = j
	goto d
p:
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		j = bL
		goto b
	}
	bN = m.G11
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	j = bN
	goto b
a:
	bK = m.G1
	Fn762(m, bK+28561, c, bK+2085)
	a = m.M
	j = 0
	goto b
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b6 = m.G28
	if b5 == b6 {
		goto P
	}
	q = 0
	aq = b + 60
	w = k
	ar = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	g = Fn768(m, w, aq, ar)
	a = m.M
	if q == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	T = 522
	if g == 0 {
		c = T
		goto a
	}
	b7 = m.G11
	if g == b7 {
		goto r
	}
	b8 = m.G12
	if g == b8 {
		goto r
	}
	b9 = m.G5
	if g != b9 {
		goto R
	}
r:
	ca = m.G11
	ay = base.B2i32(g == ca)
S:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if ay != 0 {
		goto p
	}
	aB = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cb, U, cc)
	a = m.M
	if x == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		d = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	d = x
t:
	aF = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if y == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		l = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	l = y
u:
	cl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G28
	if cl == cm {
		goto V
	}
	r = 0
	z = l
	aN = b + 60
	aO = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	A = Fn768(m, z, aN, aO)
	a = m.M
	if r == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A != 0 {
		goto X
	}
	t = 522
	u = d
i:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		c = t
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
	goto a
Y:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aj, b3)
	a = m.M
	if b4 != 0 {
		goto Z
	}
	c = 522
	goto a
aa:
	if o == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	af = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, Q, bY)
	a = m.M
	if v == 0 {
		goto Y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		k = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	k = v
	goto f
n:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	f = K
	goto j
o:
	bS = m.G1
	bT = Fn860(m, l3, l1+l2<<2, b+56, b+52, l2, O, bS+28580)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT < 0 {
		goto aa
	}
	if l2 != 0 {
		f = o
		goto j
	}
	if o != 0 {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 28580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 89434
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, J+88888, b+32)
	a = m.M
	goto c
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto o
w:
	ak = Fn774(m, Q)
	a = m.M
	if ak != 0 {
		k = ak
		goto f
	}
	c = 522
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
P:
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	q = S
	aq = b + 56
	w = R
	ar = 2
	goto Q
e:
	if H == 0 {
		c = G
		goto a
	}
	t = G
	u = H
	goto i
k:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		G = D
		H = F
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		G = D
		H = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = D
	H = F
	goto e
y:
	D = 522
	E = bE
	F = bF
	goto k
R:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ax < aw {
		bE = g
		bF = aw
		goto y
	}
	ay = ax
	goto S
T:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto af
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aD, ce)
	a = m.M
	if cf == 0 {
		c = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aE = Fn774(m, U)
	a = m.M
	if aE == 0 {
		c = T
		goto a
	}
	d = aE
	goto t
U:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aH, cj)
	a = m.M
	if ck != 0 {
		goto ag
	}
	t = 522
	u = d
	goto i
z:
	aI = Fn774(m, V)
	a = m.M
	if aI != 0 {
		l = aI
		goto u
	}
	t = 522
	u = d
	goto i
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
V:
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	r = X
	z = W
	aN = b + 56
	aO = 2
	goto W
X:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G28
	if cn == co {
		goto aj
	}
	s = 0
	aX = b + 60
	B = d
	aY = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	h = Fn768(m, B, aX, aY)
	a = m.M
	if s == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if h != 0 {
		goto al
	}
	c = 522
	goto a
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	s = Z
	aX = b + 56
	B = Y
	aY = 2
	goto ak
al:
	cp = m.G11
	if h == cp {
		goto E
	}
	cq = m.G12
	if h == cq {
		goto E
	}
	cr = m.G5
	if h != cr {
		goto ao
	}
E:
	cs = m.G11
	a7 = base.B2i32(h == cs)
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a7 != 0 {
		goto p
	}
	ct = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[4])))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if bb == 0 {
		goto aq
	}
	cv = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, f, ba)
	a = m.M
	n = cv
ar:
	if n != 0 {
		goto as
	}
	c = 527
	goto a
ao:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a6 < a5 {
		bE = h
		bF = a5
		goto y
	}
	a7 = a6
	goto ap
aq:
	cw = m.Env.PyObject_GetAttr(m, f, ba)
	a = m.M
	n = cw
	goto ar
as:
	bc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cx, aa, cy)
	a = m.M
	if C == 0 {
		goto at
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		p = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bd + 1
	p = C
G:
	bg = Fn879(m, n, p)
	a = m.M
	if 0 <= bg {
		goto au
	}
	D = 527
	E = n
	F = p
	goto k
H:
	D = 527
	E = n
	F = 0
	goto k
at:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto av
	}
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, be, cA)
	a = m.M
	if cB == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bf = Fn774(m, aa)
	a = m.M
	if bf == 0 {
		goto H
	}
	p = bf
	goto G
au:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if bg == 0 {
		goto K
	}
	cC = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[6])))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bm == 0 {
		goto aw
	}
	cE = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, f, bl)
	a = m.M
	e = cE
ax:
	bn = 527
	if e == 0 {
		c = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
ay:
	bp = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, cH, b+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto m
	}
	ab = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		bs = ab
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto m
	}
	bs = br
az:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if i == 0 {
		c = bn
		goto a
	}
	cI = m.G11
	if i == cI {
		goto L
	}
	cJ = m.G12
	if i == cJ {
		goto L
	}
	cK = m.G5
	if i != cK {
		goto aA
	}
L:
	cL = m.G11
	bv = base.B2i32(i == cL)
aB:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if bv == 0 {
		goto K
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		j = by
		goto b
	}
	bA = m.G11
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	j = bA
	goto b
K:
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		j = bB
		goto b
	}
	bD = m.G12
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	j = bD
	goto b
aw:
	cF = m.Env.PyObject_GetAttr(m, f, bl)
	a = m.M
	e = cF
	goto ax
aA:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aB
	}
	G = 527
	H = i
	goto e
}
func Fn1990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, b, e, b9, w, P, Q, am, R, an, S, ca, cb, ao, cc, ap int32
	var cd, aq, x, ar, ce, as, cf, at, y, au, cg, av, ch, aw, z, ax int32
	var ci, ay, cj, az, A, aA, ck, aB, cl, aC, B, aD, cm, aE, cn, aF int32
	var C, aG, co, aH, cp, aI, D, aJ, cq, aK, cr, aL, E, aM, cs, aN int32
	var ct, aO, F, aP, cu, aQ, cv, aR, G, aS, cw, aT, cx, aU, H, aV int32
	var cy, aW, cz, aX, I, cA, T, cB, U, aY, V, aZ, a0, cC, a1, cD int32
	var a2, W, a3, cE, a4, cF, a5, X, a6, cG, a7, cH, a8, Y, a9, cI int32
	var ba, cJ, bb, Z, bc, cK, bd, cL, be, aa, bf, cM, bg, cN, bh, ab int32
	var bi, cO, bj, cP, bk, ac, bl, cQ, bm, cR, bn, ad, bo, cS, bp, cT int32
	var bq, ae, br, cU, bs, cV, bt, af, bu, cW, bv, cX, bw, ag, bx, cY int32
	var by, cZ, bz, J, c0, c1, c2, i, j, k, l, n, o, p, q, r int32
	var s, t, u, bA, c3, c4, c5, ah, c6, v, bB, bC, c7, c8, c9, bD int32
	var d, da, db, ai, aj, bE, bF, bG, bH, c, f, bI, bJ, bK, dc, g int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, ak, K int32
	var bZ, b0, b1, b2, L, dd, de, df, N, al, O, b3, b4, b5, b6, b7 int32
	var h, dg, dh, di, dj, dk, dl, dm int64
	_, _ = c2, df
	b8 = m.G0
	b = b8 - 192
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	dg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	if l3 == 0 {
		goto h
	}
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < w {
		N = w
		goto c
	}
	if P == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 61350
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, J+88888, b)
	a = m.M
	N = 0
c:
	al = N
r:
	O = *(*int32)(unsafe.Add(a, uint32(b+64+al)))
	if O == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
d:
	b5 = al + 4
	if b5 != 56 {
		al = b5
		goto r
	}
	b6 = m.G1
	Fn1783(m, b6+61324, 3745, b6+2303)
	a = m.M
	b7 = 0
s:
	m.G0 = b + 192
	return b7
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 61350
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 18628
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, L+88888, b+32)
	a = m.M
	N = w
	goto c
b:
	bA = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c5, ah, c6)
	a = m.M
	if v == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		d = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bB + 1
	d = v
l:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G28
	if da == db {
		goto u
	}
	c = 0
	f = d
	bI = b + 128 | 4
	bJ = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	bK = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	g = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[20])))
	if g == 0 {
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bL + 1
x:
	bM = m.Env.PyObject_Vectorcall(m, f, bI, bJ, g)
	a = m.M
	if c == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if bM == 0 {
		goto a
	}
	bY = bM
y:
	ak = 0
z:
	K = *(*int32)(unsafe.Add(a, uint32(b+64+ak)))
	if K == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	b1 = ak + 4
	if b1 != 56 {
		ak = b1
		goto z
	}
	b7 = bY
	goto s
h:
	if l2 != 2 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aY {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 != 0 {
		W = a0
		goto C
	}
	cC = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < a1 {
		goto D
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = a1 + 1
D:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	W = a2
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a3 != 0 {
		X = a3
		goto E
	}
	cE = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a4 {
		goto F
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a4 + 1
F:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	X = a5
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 != 0 {
		Y = a6
		goto G
	}
	cG = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a7 {
		goto H
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a7 + 1
H:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	Y = a8
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 != 0 {
		Z = a9
		goto I
	}
	cI = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ba {
		goto J
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ba + 1
J:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	Z = bb
I:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc != 0 {
		aa = bc
		goto K
	}
	cK = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bd {
		goto L
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = bd + 1
L:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	aa = be
K:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bf != 0 {
		ab = bf
		goto M
	}
	cM = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bg {
		goto N
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bg + 1
N:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	ab = bh
M:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bi != 0 {
		ac = bi
		goto O
	}
	cO = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < bj {
		goto P
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = bj + 1
P:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	ac = bk
O:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bl != 0 {
		ad = bl
		goto Q
	}
	cQ = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < bm {
		goto R
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = bm + 1
R:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	ad = bn
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		ae = bo
		goto S
	}
	cS = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bp {
		goto T
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = bp + 1
T:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	ae = bq
S:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		af = br
		goto U
	}
	cU = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < bs {
		goto V
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = bs + 1
V:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	af = bt
U:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bu != 0 {
		ag = bu
		goto W
	}
	cW = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bv {
		goto X
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = bv + 1
X:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bw
	ag = bw
W:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx != 0 {
		i = W
		j = X
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = ad
		r = ae
		s = af
		t = ag
		u = bx
		goto b
	}
	cY = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < by {
		goto Y
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = by + 1
Y:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	i = W
	j = X
	k = Y
	l = Z
	n = aa
	o = ab
	p = ac
	q = ad
	r = ae
	s = af
	t = ag
	u = bz
	goto b
i:
	S = 0
	ca = m.G1
	cb = Fn1888(m, l3, l1+l2<<2, b+128, S, b+64, l2, P, ca+61350, S)
	a = m.M
	if cb < S {
		N = w
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		x = ao
		goto Z
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto aa
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	x = aq
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		y = ar
		goto ab
	}
	ce = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < as {
		goto ac
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	y = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au != 0 {
		z = au
		goto ad
	}
	cg = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < av {
		goto ae
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	z = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax != 0 {
		A = ax
		goto af
	}
	ci = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ay {
		goto ag
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	A = az
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA != 0 {
		B = aA
		goto ah
	}
	ck = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aB {
		goto ai
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aB + 1
ai:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	B = aC
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD != 0 {
		C = aD
		goto aj
	}
	cm = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aE {
		goto ak
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	C = aF
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		D = aG
		goto al
	}
	co = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aH {
		goto am
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	D = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		E = aJ
		goto an
	}
	cq = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aK {
		goto ao
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	E = aL
an:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		F = aM
		goto ap
	}
	cs = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aN {
		goto aq
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aN + 1
aq:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	F = aO
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP != 0 {
		G = aP
		goto ar
	}
	cu = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aQ {
		goto as
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aQ + 1
as:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	G = aR
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS != 0 {
		H = aS
		goto at
	}
	cw = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aT {
		goto au
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aT + 1
au:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	H = aU
at:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		I = aV
		goto av
	}
	cy = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aW {
		goto aw
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aW + 1
aw:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	I = aX
av:
	if 1 < uint32(l2) {
		i = x
		j = y
		k = z
		l = A
		n = B
		o = C
		p = D
		q = E
		r = F
		s = G
		t = H
		u = I
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cA == 0 {
		b2 = l2
		goto k
	}
	T = l2 + 1
	if T == 2 {
		i = x
		j = y
		k = z
		l = A
		n = B
		o = C
		p = D
		q = E
		r = F
		s = G
		t = H
		u = I
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if cB == 0 {
		b2 = T
		goto k
	}
	i = x
	j = y
	k = z
	l = A
	n = B
	o = C
	p = D
	q = E
	r = F
	s = G
	t = H
	u = I
	goto b
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto i
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto j
a:
	bX = m.G1
	Fn1783(m, bX+61324, 3811, bX+2303)
	a = m.M
	bY = 0
	goto y
t:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto az
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bC, c8)
	a = m.M
	if c9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bD = Fn1799(m, ah)
	a = m.M
	if bD == 0 {
		goto a
	}
	d = bD
	goto l
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bE {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bE + 1
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF + 1
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	c = aj
	f = ai
	bI = b + 128
	bJ = 1
	goto v
w:
	if c == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, e, b5, G, N, O, an, P, ao, Q, ap, R, b6, b7, aq int32
	var b8, ar, b9, as, u, at, ca, au, cb, av, v, aw, cc, ax, cd, ay int32
	var w, az, ce, aA, cf, aB, x, aC, cg, aD, ch, aE, y, aF, ci, aG int32
	var cj, aH, z, aI, ck, aJ, cl, aK, A, aL, cm, aM, cn, aN, B, aO int32
	var co, aP, cp, aQ, C, aR, cq, aS, cr, aT, D, aU, cs, aV, ct, aW int32
	var E, cu, S, cv, T, cw, U, aX, V, aY, W, aZ, a0, cx, a1, cy int32
	var a2, X, a3, cz, a4, cA, a5, Y, a6, cB, a7, cC, a8, Z, a9, cD int32
	var ba, cE, bb, aa, bc, cF, bd, cG, be, ab, bf, cH, bg, cI, bh, ac int32
	var bi, cJ, bj, cK, bk, ad, bl, cL, bm, cM, bn, ae, bo, cN, bp, cO int32
	var bq, af, br, cP, bs, cQ, bt, ag, bu, cR, bv, cS, bw, H, cT, cU int32
	var cV, i, j, k, l, n, o, p, q, r, s, t, bx, cW, cX, cY int32
	var cZ, ah, c0, F, by, bz, c1, c2, c3, bA, d, c4, c5, ai, aj, bB int32
	var bC, bD, bE, c, f, bF, bG, bH, c6, g, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, ak, I, bW, bX, bY, al, J, c7 int32
	var c8, c9, K, am, L, bZ, b0, b1, b2, b3 int32
	var h, da, db, dc, dd, de, df, dg int64
	_, _ = cV, c9
	b4 = m.G0
	b = b4 - 192
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b5
	da = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dg
	if l3 == 0 {
		goto i
	}
	G = 0
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < G {
		K = G
		goto c
	}
	if N == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 60072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 18628
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, H+88888, b)
	a = m.M
	K = 0
c:
	am = K
s:
	L = *(*int32)(unsafe.Add(a, uint32(b+64+am)))
	if L == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
d:
	b1 = am + 4
	if b1 != 56 {
		am = b1
		goto s
	}
	b2 = m.G1
	Fn1783(m, b2+60046, 3983, b2+2303)
	a = m.M
	b3 = 0
t:
	m.G0 = b + 192
	return b3
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 60072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 18628
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+88888, b+32)
	a = m.M
	K = G
	goto c
a:
	bx = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ah, c0)
	a = m.M
	if F == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		d = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	d = F
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = m.G28
	if c4 == c5 {
		goto v
	}
	c = 0
	f = d
	bF = b + 128 | 4
	bG = -2147483648
w:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	bH = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	g = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30])))
	if g == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
y:
	bJ = m.Env.PyObject_Vectorcall(m, f, bF, bG, g)
	a = m.M
	if c == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto n
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if bJ == 0 {
		goto b
	}
	bV = bJ
z:
	ak = 0
A:
	I = *(*int32)(unsafe.Add(a, uint32(b+64+ak)))
	if I == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	bY = ak + 4
	if bY != 56 {
		ak = bY
		goto A
	}
	b3 = bV
	goto t
i:
	if l2 != 3 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aY + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aZ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a0 != 0 {
		X = a0
		goto E
	}
	cx = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < a1 {
		goto F
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = a1 + 1
F:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	X = a2
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 != 0 {
		Y = a3
		goto G
	}
	cz = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < a4 {
		goto H
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4 + 1
H:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	Y = a5
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 != 0 {
		Z = a6
		goto I
	}
	cB = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a7 {
		goto J
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a7 + 1
J:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	Z = a8
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a9 != 0 {
		aa = a9
		goto K
	}
	cD = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ba {
		goto L
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = ba + 1
L:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	aa = bb
K:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bc != 0 {
		ab = bc
		goto M
	}
	cF = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bd {
		goto N
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd + 1
N:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	ab = be
M:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf != 0 {
		ac = bf
		goto O
	}
	cH = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < bg {
		goto P
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = bg + 1
P:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	ac = bh
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bi != 0 {
		ad = bi
		goto Q
	}
	cJ = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < bj {
		goto R
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = bj + 1
R:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	ad = bk
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bl != 0 {
		ae = bl
		goto S
	}
	cL = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < bm {
		goto T
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = bm + 1
T:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	ae = bn
S:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 0 {
		af = bo
		goto U
	}
	cN = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bp {
		goto V
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = bp + 1
V:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	af = bq
U:
	br = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if br != 0 {
		ag = br
		goto W
	}
	cP = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < bs {
		goto X
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bs + 1
X:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	ag = bt
W:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bu != 0 {
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = af
		s = ag
		t = bu
		goto a
	}
	cR = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < bv {
		goto Y
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = bv + 1
Y:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	i = X
	j = Y
	k = Z
	l = aa
	n = ab
	o = ac
	p = ad
	q = ae
	r = af
	s = ag
	t = bw
	goto a
j:
	R = 0
	b6 = m.G1
	b7 = Fn1888(m, l3, l1+l2<<2, b+128, R, b+64, l2, N, b6+60072, R)
	a = m.M
	if b7 < R {
		K = G
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq != 0 {
		u = aq
		goto Z
	}
	b8 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ar {
		goto aa
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	u = as
Z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		v = at
		goto ab
	}
	ca = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < au {
		goto ac
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = au + 1
ac:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	v = av
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw != 0 {
		w = aw
		goto ad
	}
	cc = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ax {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ax + 1
ae:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	w = ay
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if az != 0 {
		x = az
		goto af
	}
	ce = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aA {
		goto ag
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA + 1
ag:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	x = aB
af:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC != 0 {
		y = aC
		goto ah
	}
	cg = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aD {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aD + 1
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	y = aE
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF != 0 {
		z = aF
		goto aj
	}
	ci = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aG {
		goto ak
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	z = aH
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI != 0 {
		A = aI
		goto al
	}
	ck = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aJ {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aJ + 1
am:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	A = aK
al:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL != 0 {
		B = aL
		goto an
	}
	cm = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aM {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aM + 1
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	B = aN
an:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO != 0 {
		C = aO
		goto ap
	}
	co = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aP {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aP + 1
aq:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	C = aQ
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aR != 0 {
		D = aR
		goto ar
	}
	cq = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aS {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aS + 1
as:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	D = aT
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU != 0 {
		E = aU
		goto at
	}
	cs = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aV {
		goto au
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aV + 1
au:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	E = aW
at:
	if 2 < uint32(l2) {
		i = u
		j = v
		k = w
		l = x
		n = y
		o = z
		p = A
		q = B
		r = C
		s = D
		t = E
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cu != 0 {
		goto av
	}
	al = l2
	goto e
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto k
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	goto l
av:
	S = l2 + 1
	if S == 3 {
		i = u
		j = v
		k = w
		l = x
		n = y
		o = z
		p = A
		q = B
		r = C
		s = D
		t = E
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if cv == 0 {
		al = S
		goto e
	}
	T = l2 + 2
	if T == 3 {
		i = u
		j = v
		k = w
		l = x
		n = y
		o = z
		p = A
		q = B
		r = C
		s = D
		t = E
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if cw == 0 {
		al = T
		goto e
	}
	i = u
	j = v
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = C
	s = D
	t = E
	goto a
b:
	bU = m.G1
	Fn1783(m, bU+60046, 4023, bU+2303)
	a = m.M
	bV = 0
	goto z
u:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto az
	}
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bz, c2)
	a = m.M
	if c3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bA = Fn1799(m, ah)
	a = m.M
	if bA == 0 {
		goto b
	}
	d = bA
	goto m
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	c = aj
	f = ai
	bF = b + 128
	bG = 1
	goto w
x:
	if c == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bs, b, ap, x, aq, Q, ar, R, as, S, at, bt, bu, T, au int32
	var U, av, V, aw, y, bv, bw, bx, by, bz, ax, ay, W, X, bA, Y int32
	var Z, j, k, bB, bC, bD, bE, az, bF, z, A, d, bG, bH, bI, aA int32
	var bJ, bK, aB, bL, bM, aC, aD, n, bN, bO, aE, aF, aG, bP, aa, bQ int32
	var o, aH, aI, bR, bS, bT, aJ, e, p, bU, aK, bV, bW, bX, ab, bY int32
	var bZ, aL, b0, b1, aM, b2, B, ac, aN, aO, aP, aQ, q, b3, aR, ad int32
	var ae, af, b4, b5, ag, aS, b6, ah, b7, b8, aT, b9, ca, cb, cc, cd int32
	var ce, cf, cg, aU, ch, ci, aV, cj, ck, cl, cm, cn, co, aW, cp, cq int32
	var cr, cs, ct, cu, aX, ai, cv, cw, l, aY, c, aZ, a0, cx, cy, cz int32
	var cA, a1, a2, a3, h, a4, cB, i, cC, a5, cD, C, aj, D, cE, cF int32
	var ak, a6, cG, E, a7, cH, cI, a8, cJ, a9, ba, bb, cK, cL, bc, cM int32
	var cN, r, bd, F, G, H, al, am, an, be, g, f, I, bf, bg, J int32
	var bh, bi, K, bj, bk, s, L, cO, cP, cQ, N, bl, bm, O, bn, bo int32
	var P, bp, bq, br, t, u int32
	var cR, cS int64
	var cT, cU, v, w float64
	_, _ = bx, cQ
	ao = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ap = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == ao {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto f
	}
	if x == 0 {
		goto u
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 39221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 18628
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, y+88888, b)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	br = m.G1
	Fn2629(m, br+39214, 19, br+2013)
	a = m.M
	t = 0
	u = b
h:
	m.G0 = u + 96
	return t
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 39221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 18628
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, L+88888, b+32)
	a = m.M
	goto f
K:
	s = k + 2
	goto e
L:
	s = k + 3
	goto e
M:
	s = l2 + X
	goto e
i:
	bF = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[33])))
	if bG == 0 {
		goto x
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+87)))
	if bI&8 != 0 {
		goto x
	}
	aA = 0
	bJ = m.G50
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Fn2686(m, bK, aA)
	a = m.M
	G = 26
	H = aA
n:
	al = 0
	am = G
	an = H
y:
	Fn2616(m, al)
	a = m.M
	Fn2616(m, an)
	a = m.M
	be = m.G1
	Fn2629(m, be+39214, am, be+2013)
	a = m.M
	g = 0
	f = b
c:
	I = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if I == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if J == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if K == 0 {
		t = g
		u = f
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		t = g
		u = f
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		t = g
		u = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = g
	u = f
	goto h
z:
	ax = 3
	ay = l2 & ax
	if ay == ax {
		Z = l2
		goto N
	}
	W = b + 80 + l2<<2
	X = 0
O:
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if bA == 0 {
		goto M
	}
	Y = X + 1
	if ay^Y != 3 {
		W = W + 4
		X = Y
		goto O
	}
	Z = l2 + Y
N:
	if uint32(l2) < 3 {
		goto i
	}
	j = b + 80 + Z<<2
	k = Z
P:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB == 0 {
		s = k
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bC != 0 {
		goto Q
	}
	s = k + 1
	goto e
H:
	by = m.G1
	bz = Fn2685(m, l3, aq, b+64, b+80, l2, x, by+39221)
	a = m.M
	if bz < 0 {
		goto f
	}
	goto z
u:
	if l2 != 3 {
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto i
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bt = m.G1
	bu = Fn2685(m, l3, aq, b+64, b+80, l2, x, bt+39221)
	a = m.M
	if bu < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto z
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto v
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto w
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bD == 0 {
		goto K
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bE == 0 {
		goto L
	}
	az = k + 4
	if az != 3 {
		j = j + 16
		k = az
		goto P
	}
	goto i
x:
	aB = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[34])))
	aC = m.Env.PySequence_Contains(m, bM, d)
	a = m.M
	if !(aB <= aC) {
		G = 27
		H = aB
		goto n
	}
	if aC != 1 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		g = A
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	g = A
	f = b
	goto c
X:
	n = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[35])))
	aE = Fn2687(m, d, bO)
	a = m.M
	if !(n <= aE) {
		G = 30
		H = n
		goto n
	}
	if aE == 0 {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if aF <= 1073741823 {
		goto Z
	}
	g = z
	f = b
	goto c
Y:
	aG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[36])))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[37])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bP, aa, bQ)
	a = m.M
	if o == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		e = o
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	e = o
A:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = m.G27
	if p != bU {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G27
	if aK != bV {
		goto ac
	}
	cT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bW = m.G11
	if base.F64_ne(cU, cT) != 0 {
		goto b
	}
	c = bW
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cx = m.G11
	if c == cx {
		goto C
	}
	cy = m.G12
	if c == cy {
		goto C
	}
	cz = m.G5
	if c != cz {
		goto ad
	}
C:
	cA = m.G11
	a3 = base.B2i32(c == cA)
ae:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 != 0 {
		goto af
	}
	if 1073741823 < h {
		goto D
	}
	a4 = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	cB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[38])))
	cC = m.G5
	if i == cC {
		goto E
	}
	if i == d {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G32
	if a5 != cD {
		goto ag
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C < aj {
		goto ah
	}
	D = aj
ai:
	if D != 0 {
		goto aj
	}
	if C == 0 {
		goto j
	}
q:
	cN = m.G11
	r = cN
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		g = r
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
	g = r
	f = b
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(z))) = aF + 1
	g = z
	f = b
	goto c
k:
	G = 32
	H = F
	goto n
aa:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto al
	}
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aI, bS)
	a = m.M
	if bT == 0 {
		F = n
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aJ = Fn2643(m, aa)
	a = m.M
	if aJ == 0 {
		F = n
		goto k
	}
	e = aJ
	goto A
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
	c = l
	goto a
s:
	cw = m.G12
	l = cw
	goto r
t:
	cv = m.G11
	if ai == 0 {
		l = cv
		goto r
	}
	goto s
d:
	aX = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if aX != 0 {
		c = aX
		goto a
	}
	al = e
	am = 32
	an = n
	goto y
am:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = ct - cu
	goto t
an:
	ca = m.G10
	if p != ca {
		goto ao
	}
	cb = m.G11
	if d == e {
		c = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G10
	if cc != cd {
		goto d
	}
	ce = m.G12
	cf = m.G11
	cg = m.Env.PyUnicode_Equal(m, d, e)
	a = m.M
	if cg != 0 {
		goto ap
	}
	aU = ce
aq:
	c = aU
	goto a
b:
	b9 = m.G12
	c = b9
	goto a
ab:
	b0 = m.G26
	if p != b0 {
		goto an
	}
	b1 = m.G11
	if d == e {
		c = b1
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G26
	if aM != b2 {
		goto ar
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != ac {
		goto as
	}
	q = int32(uint32(B) >> 3)
at:
	b3 = m.G11
	if q == 0 {
		l = b3
		goto r
	}
	if q == 1 {
		goto am
	}
	aR = q<<2 + 8
	ad = d + aR
	ae = q
	af = e + aR
au:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = b4 - b5
	if uint32(ae) < 2 {
		ai = ag
		goto t
	}
	aS = -4
	if ag == 0 {
		ad = ad + aS
		ae = ae + -1
		af = af + aS
		goto au
	}
	ai = ag
	goto t
ac:
	bX = m.G26
	if aK != bX {
		goto d
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ab) {
		goto av
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bZ = m.G11
	if base.F64_ne(v, base.F64_convert_i32_s(bY*(1-ab&3))) != 0 {
		goto b
	}
	c = bZ
	goto a
av:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aL = ab & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto aw
	}
	if 1 < uint32(aL) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto b
aw:
	if aL == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto b
ar:
	b6 = m.G27
	if aM != b6 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ah) {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = m.G11
	if base.F64_ne(w, base.F64_convert_i32_s(b7*(1-ah&3))) != 0 {
		goto b
	}
	c = b8
	goto a
as:
	aN = 3
	aO = B & aN
	if aO != ac&aN {
		goto s
	}
	aP = 3
	aQ = int32(uint32(B) >> (uint(aP) % 32))
	if base.B2i32(aQ-int32(uint32(ac)>>(uint(aP)%32)) != 0)&base.B2i32(aO != 1) != 0 {
		goto s
	}
	q = aQ
	goto at
ax:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto b
	}
	aT = ah & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ay
	}
	if 1 < uint32(aT) {
		goto b
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto d
ay:
	if aT == 0 {
		goto b
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto b
ao:
	ch = m.G32
	if p != ch {
		goto az
	}
	ci = m.G11
	if d == e {
		c = ci
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G32
	if aV != cj {
		goto aA
	}
	ck = Fn2688(m, d, e)
	a = m.M
	c = ck
	goto a
ap:
	aU = cf
	goto aq
az:
	cn = m.G41
	if p != cn {
		goto d
	}
	co = m.G11
	if d == e {
		c = co
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G41
	if aW != cp {
		goto aB
	}
	cq = Fn2690(m, d, e)
	a = m.M
	c = cq
	goto a
aA:
	cl = m.G41
	if aV != cl {
		goto d
	}
	cm = Fn2689(m, d, e)
	a = m.M
	c = cm
	goto a
aB:
	cr = m.G32
	if aW != cr {
		goto d
	}
	cs = Fn2691(m, d, e)
	a = m.M
	c = cs
	goto a
ad:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ae
	}
	al = a1
	am = 32
	an = c
	goto y
j:
	bb = 0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[39])))
	bc = Fn2694(m, d, cL)
	a = m.M
	if bc < bb {
		F = bb
		goto k
	}
	cM = m.G12
	if bc != 0 {
		r = cM
		goto ak
	}
	goto q
F:
	if ba == 0 {
		goto q
	}
	goto j
af:
	if 1073741823 < h {
		g = c
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		g = c
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		g = c
		f = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = c
	f = b
	goto c
E:
	a8 = 0
	cJ = m.Env.PyObject_RichCompare(m, i, d, int32(1))
	a = m.M
	a9 = Fn2693(m, cJ)
	a = m.M
	if a9 < a8 {
		F = a8
		goto k
	}
	ba = a9
	goto F
ag:
	cH = m.G41
	if a5 != cH {
		goto E
	}
	cI = Fn2692(m, i, d)
	a = m.M
	ba = cI
	goto F
aj:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ak = cE - cF
	if D < 2 {
		E = ak
		goto G
	}
	if ak != 0 {
		E = ak
		goto G
	}
	a6 = 16
	cG = m.Env.Memcmp(m, i+a6, d+a6, D)
	a = m.M
	E = cG
G:
	if E != 0 {
		goto aC
	}
	a7 = C - aj
aD:
	if 1 <= a7 {
		goto q
	}
	goto j
ah:
	D = C
	goto ai
aC:
	a7 = E
	goto aD
}
func Fn3050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bC, c, bD, N, O, W, bE, bF, t, D, bG, bH, bI, E, X int32
	var A, Y, F, Z, bJ, aa, ab, y, bK, G, bL, bM, bN, ac, ad, bO int32
	var ae, af, ag, ah, ai, aj, d, P, ak, al, am, B, bP, bQ, bR, bS int32
	var b, e, an, bT, Q, bU, bV, bW, ao, bX, bY, i, ap, aq, bZ, ar int32
	var b0, as, b1, b2, at, au, av, f, aw, b3, R, b4, b5, b6, ax, b7 int32
	var b8, j, ay, az, b9, aA, ca, aB, cb, cc, aC, aD, aE, g, aF, cd int32
	var S, ce, cf, cg, aG, ch, ci, k, aH, aI, cj, aJ, ck, aK, cl, cm int32
	var aL, aM, aN, h, aO, cn, T, co, cp, cq, aP, cr, cs, l, aQ, aR int32
	var ct, aS, cu, aT, cv, cw, aU, aV, aW, u, aX, cx, cy, cz, cA, aY int32
	var cB, cC, aZ, v, a0, a1, cD, a2, cE, a3, cF, cG, a4, a5, a6, w int32
	var a7, a8, H, cH, cI, a9, ba, n, bb, bc, cJ, bd, cK, be, cL, cM int32
	var bf, bg, bh, cN, bi, bj, cO, bk, cP, cQ, bl, bm, bn, o, p, bo int32
	var bp, q, r, bq, br, bs, bt, z, bu, cR, U, I, bv, J, K, bw int32
	var x, s, bx, by, L, bz, bA, C int32
	var cS, bB int64
	_, _, _ = bI, bK, bN
	V = 0
	bC = m.G0
	c = bC - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
	bD = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cS
	if l3 == V {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 33145
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + 89434
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+88888, c)
	a = m.M
a:
	aj = m.G1
	Fn2990(m, aj+33122, 12, aj+2285)
	a = m.M
	C = 0
f:
	m.G0 = c + 80
	return C
b:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if L == 0 {
		C = s
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		C = s
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		C = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = s
	goto f
g:
	bw = m.G1
	Fn2990(m, bw+33122, K, bw+2285)
	a = m.M
	x = J
	s = 0
	goto b
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = al + 1
H:
	am = m.Env.PySet_New(m, int32(0))
	a = m.M
	if am != 0 {
		goto I
	}
	J = d
	K = 13
	goto g
m:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+152))
	ae = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	af = 12
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		J = ag
		K = af
		goto g
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	J = ai
	K = af
	goto g
J:
	if t == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
h:
	Y = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[41])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	if Z < 1 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 20 {
		goto m
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[42]))) = ab
	y = *(*int32)(unsafe.Add(a, uint32(aa+781044+ab<<2)+1020))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(y))) = bB
	bK = m.Env.PyObject_Init(m, y, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	d = y
	goto l
i:
	if l2 != 1 {
		goto F
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	A = E
	goto h
j:
	bE = m.G1
	bF = Fn3045(m, l3, l1+l2<<2, c+64, c+76, l2, N, bE+33145)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bF < 0 {
		goto J
	}
	if l2 != 0 {
		A = t
		goto h
	}
	if t != 0 {
		A = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 33145
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 89434
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, D+88888, c+32)
	a = m.M
	goto a
E:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	B = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	b = Fn2985(m, B+639760, bP, d, bQ, bR, bS)
	a = m.M
	if b == 0 {
		J = d
		K = 15
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
M:
	bT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[47])))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+87)))
	if bV&16 == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ao == 0 {
		goto n
	}
	bX = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	i = bX
N:
	if i != 0 {
		goto O
	}
	q = e
	r = 27
c:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		z = r
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		z = r
		goto d
	}
	bs = q
	bt = r
P:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	z = bt
d:
	bu = m.G1
	Fn2990(m, bu+33122, z, bu+2285)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	U = cR
	I = 0
Q:
	if 1073741823 < U {
		x = d
		s = I
		goto b
	}
	bv = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		x = d
		s = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	x = d
	s = I
	goto b
n:
	bY = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	i = bY
	goto N
O:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if as == 0 {
		goto R
	}
	b1 = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, b, ar, i)
	a = m.M
	at = b1
S:
	if 0 <= at {
		goto T
	}
	o = i
	p = 27
e:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		z = p
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		z = p
		goto d
	}
	bs = o
	bt = p
	goto P
R:
	b2 = m.Env.PyObject_SetAttr(m, b, ar, i)
	a = m.M
	at = b2
	goto S
T:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
U:
	b3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[48])))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+87)))
	if b5&16 == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ax == 0 {
		goto q
	}
	b7 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	j = b7
V:
	if j != 0 {
		goto W
	}
	o = f
	p = 28
	goto e
q:
	b8 = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	j = b8
	goto V
W:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	b9 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[48])))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aB == 0 {
		goto X
	}
	cb = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, b, aA, j)
	a = m.M
	aC = cb
Y:
	if 0 <= aC {
		goto Z
	}
	q = j
	r = 28
	goto c
X:
	cc = m.Env.PyObject_SetAttr(m, b, aA, j)
	a = m.M
	aC = cc
	goto Y
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
aa:
	cd = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[49])))
	ce = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+87)))
	if cf&16 == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aG == 0 {
		goto t
	}
	ch = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	k = ch
ab:
	if k != 0 {
		goto ac
	}
	q = g
	r = 29
	goto c
t:
	ci = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	k = ci
	goto ab
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cj = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[49])))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aK == 0 {
		goto ad
	}
	cl = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, b, aJ, k)
	a = m.M
	aL = cl
ae:
	if 0 <= aL {
		goto af
	}
	o = k
	p = 29
	goto e
ad:
	cm = m.Env.PyObject_SetAttr(m, b, aJ, k)
	a = m.M
	aL = cm
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
ag:
	cn = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[50])))
	co = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+87)))
	if cp&16 == 0 {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aP == 0 {
		goto w
	}
	cr = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	l = cr
ah:
	if l != 0 {
		goto ai
	}
	o = h
	p = 30
	goto e
w:
	cs = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	l = cs
	goto ah
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	ct = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[50])))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if aT == 0 {
		goto aj
	}
	cv = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, b, aS, l)
	a = m.M
	aU = cv
ak:
	if 0 <= aU {
		goto al
	}
	q = l
	r = 30
	goto c
aj:
	cw = m.Env.PyObject_SetAttr(m, b, aS, l)
	a = m.M
	aU = cw
	goto ak
al:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
am:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[51])))
	cz = m.Env.PyObject_GetOptionalAttr(m, u, cy, c+64)
	a = m.M
	if cz != 0 {
		goto an
	}
	cA = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aY {
		goto ao
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aY + 1
ao:
	cC = m.G5
	v = cC
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	cD = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[51])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if a3 == 0 {
		goto aq
	}
	cF = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, b, a2, v)
	a = m.M
	a4 = cF
ar:
	if 0 <= a4 {
		goto as
	}
	o = v
	p = 31
	goto e
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aZ != 0 {
		v = aZ
		goto ap
	}
	q = u
	r = 31
	goto c
aq:
	cG = m.Env.PyObject_SetAttr(m, b, a2, v)
	a = m.M
	a4 = cG
	goto ar
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a7 + 1
at:
	a8 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[52])))
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[53])))
	cI = m.Env.PyObject_GetOptionalAttr(m, w, cH, c+64)
	a = m.M
	if cI != 0 {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		n = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
	n = H
B:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	cJ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[53])))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if be == 0 {
		goto av
	}
	cL = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, b, bd, n)
	a = m.M
	bf = cL
aw:
	if 0 <= bf {
		goto ax
	}
	q = n
	r = 32
	goto c
au:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ba != 0 {
		n = ba
		goto B
	}
	o = w
	p = 32
	goto e
av:
	cM = m.Env.PyObject_SetAttr(m, b, bd, n)
	a = m.M
	bf = cM
	goto aw
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cN = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[54])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bk == 0 {
		goto ay
	}
	cP = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, b, bi, bj)
	a = m.M
	bl = cP
az:
	if 0 <= bl {
		goto aA
	}
	z = 33
	goto d
ay:
	cQ = m.Env.PyObject_SetAttr(m, b, bi, bj)
	a = m.M
	bl = cQ
	goto az
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(bm <= 1073741823) {
		x = d
		s = b
		goto b
	}
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	U = bn
	I = b
	goto Q
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bG, b, bH, Q, R, ag, bI, bJ, q, B, bK, bL, bM, C, ah int32
	var i, ai, bN, S, bO, u, aj, D, bP, bQ, bR, ak, al, am, bS, bT int32
	var bU, an, j, bV, bW, ao, bX, bY, ap, d, aq, ar, bZ, as, at, au int32
	var av, l, b0, T, r, b1, aw, U, ax, V, ay, b2, E, g, h, az int32
	var b3, b4, v, w, aA, aB, W, X, aC, aD, n, F, s, G, Y, c int32
	var aE, aF, aG, aH, b5, x, b6, b7, Z, b8, b9, ca, cb, aI, aJ, aK int32
	var aL, aM, k, cc, cd, ce, cf, cg, aa, aN, aO, aP, aQ, aR, ch, ci int32
	var H, aS, aT, aU, aV, aW, aX, cj, ck, I, aY, aZ, a0, a1, a2, cl int32
	var a3, cm, a4, J, a5, a6, a7, a8, cn, a9, co, ba, cp, cq, y, z int32
	var cr, t, o, cs, bb, ct, cu, cv, cw, cx, ab, bc, ac, bd, cy, be int32
	var ad, bf, cz, cA, ae, cB, K, bg, L, bh, bi, cC, bj, cD, bk, N int32
	var bl, bm, bn, bo, cE, bp, cF, bq, cG, cH, br, O, bs, bt, bu, bv int32
	var bw, bx, by, e, f, bz, bA, bB, bC, p, P, bD, bE, bF, A int32
	var cI int64
	_, _ = bM, bR
	af = 0
	bG = m.G0
	b = bG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bH = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == af {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 44685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 89434
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, D+88888, b)
	a = m.M
b:
	bF = m.G1
	Fn3185(m, bF+44675, 568, bF+1049)
	a = m.M
	A = 0
f:
	m.G0 = b + 64
	return A
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		A = p
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		A = p
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		A = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = p
	goto f
a:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if f == 0 {
		p = e
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		p = e
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cr = m.G54
	if z == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	if t != o {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	L = z
P:
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	cC = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bj {
		goto Q
	}
	cD = m.G12
	*(*int32)(unsafe.Add(a, uint32(cD))) = bj + 1
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = E
	if N == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	cE = m.G12
	if h == 0 {
		e = cE
		f = c
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	cF = m.G12
	if 1073741823 < bp {
		e = cF
		f = c
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	cG = m.G12
	if bq != 0 {
		e = cG
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cH = m.G12
	e = cH
	f = c
	goto a
e:
	cl = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < a3 {
		goto R
	}
	cm = m.G11
	*(*int32)(unsafe.Add(a, uint32(cm))) = a3 + 1
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = E
	if J == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	cn = m.G11
	if h == 0 {
		e = cn
		f = c
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	co = m.G11
	if 1073741823 < a9 {
		e = co
		f = c
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	cp = m.G11
	if ba != 0 {
		e = cp
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cq = m.G11
	e = cq
	f = c
	goto a
z:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto e
S:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
T:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if I != 0 {
		goto U
	}
	y = 585
	goto d
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
V:
	aR = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	H = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if H != 0 {
		goto W
	}
	y = 582
	goto d
C:
	if aP == 0 {
		goto S
	}
	goto h
i:
	aM = 580
	k = m.Env.PyObject_RichCompare(m, i, x, int32(2))
	a = m.M
	if k == 0 {
		y = aM
		goto d
	}
	cc = m.G11
	if k == cc {
		goto D
	}
	cd = m.G12
	if k == cd {
		goto D
	}
	ce = m.G5
	if k != ce {
		goto X
	}
D:
	cf = m.G11
	aa = base.B2i32(k == cf)
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if aa < 0 {
		y = aM
		goto d
	}
	aP = aa
	goto C
F:
	p = 0
	goto c
G:
	aL = m.G1
	Fn3185(m, aL+44675, 572, aL+1049)
	a = m.M
	goto F
p:
	bV = m.Env.PyObject_GetOptionalAttr(m, j, i, b+56)
	a = m.M
	if bV != 0 {
		goto Z
	}
	bW = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ao {
		goto aa
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = ao + 1
aa:
	bY = m.G5
	d = bY
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto H
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bZ = m.G5
	if d != bZ {
		goto ac
	}
	as = 0
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		e = at
		f = as
		goto a
	}
	av = m.G12
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	e = av
	f = as
	goto a
ad:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ae
	}
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	an = Fn3191(m, S)
	a = m.M
	if an == 0 {
		goto G
	}
	j = an
	goto p
af:
	if q == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	ai = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[59])))
	S = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[60])))
	bO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bN, S, bO)
	a = m.M
	if u == 0 {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	j = u
	goto p
w:
	if l2 != 1 {
		goto N
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	i = C
	goto q
x:
	bI = m.G1
	bJ = Fn3225(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bI+44685)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bJ < 0 {
		goto af
	}
	if l2 != 0 {
		i = q
		goto q
	}
	if q != 0 {
		i = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 44685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 89434
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, B+88888, b+32)
	a = m.M
	goto b
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto x
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto I
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aK = m.G1
	Fn3185(m, aK+44675, 572, aK+1049)
	a = m.M
	goto F
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto ai
	}
	d = ap
	goto ab
ac:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	T = b0
aj:
	r = *(*int32)(unsafe.Add(a, uint32(T)))
	if r == 0 {
		goto ak
	}
	b1 = m.G5
	if r != b1 {
		goto al
	}
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aw != 0 {
		T = aw
		goto aj
	}
	U = 0
	E = U
	g = U
	h = U
am:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = m.G28
	if b3 != b4 {
		n = 0
		F = b + 60
		s = d
		G = -2147483648
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
ap:
	W = 1
	X = b + 56
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		n = w
		F = X
		s = v
		G = W
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		n = w
		F = X
		s = v
		G = W
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = w
	F = X
	s = v
	G = W
r:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	c = Fn3178(m, s, F, G, Y)
	a = m.M
	if n == Y {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto J
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if c != 0 {
		goto aq
	}
	y = 579
	goto d
al:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ax + 1
ar:
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
as:
	b2 = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	E = r
	g = V
	h = b2
	goto am
aq:
	b5 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58])))
	b6 = m.G5
	if x != b6 {
		goto at
	}
	b7 = m.G5
	if i != b7 {
		goto i
	}
	goto h
at:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = m.G27
	if Z == b8 {
		goto i
	}
	b9 = m.G26
	if Z != b9 {
		goto au
	}
	if i == x {
		goto h
	}
	goto i
au:
	ca = m.G10
	if Z != ca {
		goto i
	}
	if i == x {
		goto h
	}
	cb = m.Env.PyUnicode_Equal(m, i, x)
	a = m.M
	aP = base.B2i32(cb != 0)
	goto C
X:
	cg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aa = cg
	goto Y
W:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV == 0 {
		a2 = H
		goto z
	}
	goto e
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto e
	}
	a2 = I
	goto z
g:
	br = *(*int32)(unsafe.Add(a, uint32(l)+92))
	O = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = E
	if O == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	by = m.G1
	Fn3185(m, by+44675, y, by+1049)
	a = m.M
	e = 0
	f = c
	goto a
O:
	cs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cs)+84))
	if bb&67108864 == 0 {
		goto av
	}
	ct = Fn3226(m, t, o)
	a = m.M
	ae = ct
K:
	if ae == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)+88))
	K = cB
L:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bg
	if K == bg {
		goto k
	}
	L = K
	goto P
av:
	cu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+84))
	if -1 < cv {
		goto j
	}
	if -1 < bb {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cw&1073741824 == 0 {
		goto j
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cx&64 == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ab == 0 {
		goto aw
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bc < 1 {
		goto g
	}
	ac = ab + 16
	bd = bc
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cy == o {
		K = z
		goto L
	}
	be = bd + -1
	if be == 0 {
		goto g
	}
	ac = ac + 4
	bd = be
	goto ax
j:
	cA = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	ae = cA
	goto K
aw:
	ad = t
ay:
	if ad == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if bf != o {
		ad = bf
		goto ay
	}
	K = z
	goto L
az:
	cz = m.G18
	ae = base.B2i32(o == cz)
	goto K
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bL, b, c, L, N, am, O, an, P, ao, Q, ap, R, aq, S int32
	var ar, T, as, U, at, V, au, bM, av, bN, bO, bP, aw, bQ, bR, bS int32
	var bT, ax, bU, bV, bW, bX, W, ay, az, bY, j, aA, k, aB, bZ, aC int32
	var b0, aD, l, aE, b1, aF, b2, aG, n, aH, b3, aI, b4, aJ, o, b5 int32
	var X, b6, Y, aK, Z, aL, aa, aM, ab, aN, ac, aO, ad, aP, ae, aQ int32
	var af, aR, ag, aS, b7, b8, aT, b9, ca, cb, cc, aU, cd, ce, cf, cg int32
	var ah, aV, aW, ch, p, aX, ai, aY, ci, aZ, cj, a0, aj, a1, ck, a2 int32
	var cl, a3, ak, a4, cm, a5, cn, a6, d, co, a7, a8, cp, cq, cr, e int32
	var f, g, h, cs, ct, cu, cv, q, r, a9, ba, s, bb, bc, t, bd int32
	var be, u, bf, bg, v, bh, bi, w, bj, bk, x, bl, bm, y, bn, bo int32
	var z, bp, bq, br, A, cw, cx, cy, B, bs, bt, C, bu, bv, D, bw int32
	var bx, E, by, bz, F, bA, bB, G, bC, bD, H, bE, bF, I, bG, bH int32
	var J, bI, bJ, bK, i int32
	var K, cz, cA, cB, cC, cD int64
	_, _, _ = co, cr, cy
	al = 0
	bL = m.G0
	b = bL - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	c = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == al {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 41394
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 18628
	co = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto O
	}
	a7 = d + 4318
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 2 {
		goto Q
	}
	a8 = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, d+88888, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if D == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bK = m.G1
	Fn3477(m, bK+41387, 1195, bK+1979)
	a = m.M
	i = 0
c:
	m.G0 = b + 160
	return i
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 41394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 18628
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, A+88888, b+32)
	a = m.M
	goto d
a:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = Fn3728(m, cs, ct, cu, cv, e, g, f, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		i = q
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		i = q
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = q
	goto c
u:
	switch l2 + -2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto S
	default:
		goto N
	}
v:
	bM = m.G1
	av = 0
	bN = Fn3620(m, l3, l1+l2<<2, b+64, b+112, l2, L, bM+41394, av)
	a = m.M
	if bN < av {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO != 0 {
		goto T
	}
	bP = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aw {
		goto U
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aw + 1
U:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
T:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bS != 0 {
		goto V
	}
	bT = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ax {
		goto W
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = ax + 1
W:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
V:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bW != 0 {
		goto X
	}
	bX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[66])))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
X:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if az != 0 {
		k = az
		goto Z
	}
	bY = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[66])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	k = j
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB != 0 {
		l = aB
		goto ab
	}
	bZ = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aC {
		goto ac
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	l = aD
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE != 0 {
		n = aE
		goto ad
	}
	b1 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aF {
		goto ae
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aF + 1
ae:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	n = aG
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aH != 0 {
		o = aH
		goto af
	}
	b3 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aI {
		goto ag
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aI + 1
ag:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	o = aJ
af:
	if 1 < uint32(l2) {
		e = k
		f = n
		g = l
		h = o
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b5 == 0 {
		br = l2
		goto E
	}
	X = l2 + 1
	if X == 2 {
		e = k
		f = n
		g = l
		h = o
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+112+X<<2)))
	if b6 == 0 {
		br = X
		goto E
	}
	e = k
	f = n
	g = l
	h = o
	goto a
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	goto z
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	goto A
C:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto B
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	goto C
M:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	goto D
F:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b7 != 0 {
		goto as
	}
	b8 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aT {
		goto at
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aT + 1
at:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
as:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cb != 0 {
		goto au
	}
	cc = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aU {
		goto av
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aU + 1
av:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
au:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cf != 0 {
		goto aw
	}
	cg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[66])))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aW != 0 {
		ai = aW
		goto ay
	}
	ch = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[66])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	ai = p
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY != 0 {
		aj = aY
		goto aA
	}
	ci = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aZ {
		goto aB
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aZ + 1
aB:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	aj = a0
aA:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a1 != 0 {
		ak = a1
		goto aC
	}
	ck = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a2 {
		goto aD
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = a2 + 1
aD:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	ak = a3
aC:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a4 != 0 {
		e = ai
		f = ak
		g = aj
		h = a4
		goto a
	}
	cm = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < a5 {
		goto aE
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = a5 + 1
aE:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	e = ai
	f = ak
	g = aj
	h = a6
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	goto F
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	goto G
I:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	goto H
J:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	goto I
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	goto J
L:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	goto K
S:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	goto L
O:
	a7 = d + 5029
	goto P
Q:
	a8 = 2
	goto R
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bO, b, bP, V, W, at, bQ, au, bR, t, H, bS, bT, bU, I int32
	var av, n, bV, y, bW, bX, J, bY, bZ, b0, aw, ax, X, b1, b2, b3 int32
	var b4, ay, o, b5, b6, b7, b8, b9, Y, az, aA, aB, aC, Z, ca, cb int32
	var c, aD, cc, aE, cd, aF, ce, cf, d, K, v, aa, cg, aG, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, L, aH, aI, cs, ab, ct, z int32
	var aJ, aK, cu, cv, cw, aL, r, cx, ac, aM, N, cy, cz, cA, aN, k int32
	var aO, aP, cB, ad, ae, O, cC, cD, cE, aQ, s, aR, cF, cG, aS, cH int32
	var cI, af, aT, aU, aV, aW, A, aX, aY, aZ, a0, cJ, cK, cL, a1, B int32
	var P, a2, a3, a4, a5, a6, ag, ah, a7, a8, ai, a9, ba, bb, cM, p int32
	var l, Q, bc, R, bd, aj, be, cN, cO, cP, cQ, cR, cS, cT, ak, cU int32
	var cV, bf, bg, bh, cW, cX, bi, cY, al, bj, cZ, c0, am, q, an, bk int32
	var bl, ao, c1, c2, C, bm, c3, bn, c4, c5, S, bo, bp, bq, br, ap int32
	var bs, bt, bu, bv, bw, bx, c6, aq, by, c7, c8, g, e, h, i, bz int32
	var bA, D, E, F, bB, bC, bD, bE, bF, f, j, T, bG, bH, bI, ar int32
	var w, x, bJ, bK, u, U, bL, bM, bN, G int32
	var c9 int64
	_, _ = bU, b0
	as = 0
	bO = m.G0
	b = bO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bP = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == as {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 72022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 89434
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, J+88888, b)
	a = m.M
d:
	bN = m.G1
	Fn3477(m, bN+71934, 1653, bN+1979)
	a = m.M
	G = 0
e:
	m.G0 = b + 96
	return G
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		G = u
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		G = u
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		G = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	G = u
	goto e
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		u = w
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		u = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = w
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	bI = m.G1
	Fn3477(m, bI+71934, j, bI+1979)
	a = m.M
	ar = 0
	if f == ar {
		u = ar
		goto f
	}
	w = ar
	x = f
	goto g
q:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	f = bE
	j = bF
	goto a
l:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		f = E
		j = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		f = E
		j = F
		goto a
	}
	bD = D
	bE = E
	bF = F
	goto q
b:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if g == 0 {
		f = h
		j = i
		goto a
	}
	D = g
	E = h
	F = i
	goto l
s:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	cM = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[69])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q != 0 {
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if bc < 1073741824 {
		aj = p
		be = bc
		goto u
	}
	q = p
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ao = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	C = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C == 0 {
		goto P
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		bn = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bm + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = c3
Q:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[73])))
	S = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483645), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	if S != 0 {
		goto R
	}
	bv = m.G1
	Fn3477(m, bv+71934, 1656, bv+1979)
	a = m.M
	w = bu
	x = c
	goto g
S:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[74])))
	ab = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[75])))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ab, ct)
	a = m.M
	if z == aH {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		r = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	r = z
z:
	cx = m.G1
	ac = 0
	aM = 1663
	N = m.Env.PyObject_Repr(m, r)
	a = m.M
	if N == ac {
		D = r
		E = ac
		F = aM
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[76])))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cA = m.G10
	if cz == cA {
		k = N
		goto U
	}
	aN = Fn3711(m, N, cy)
	a = m.M
	if aN == 0 {
		D = r
		E = ac
		F = aM
		goto l
	}
	k = aN
U:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	cB = m.G1
	ad = 1663
	ae = 0
	O = m.Env.PyObject_Repr(m, n)
	a = m.M
	if O != 0 {
		goto V
	}
	g = 0
	e = k
	h = ae
	i = ad
	goto b
i:
	Z = 0
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[77])))
	c = Fn3474(m, cb, Z, Z)
	a = m.M
	if c != 0 {
		goto W
	}
	f = Z
	j = 1655
	goto a
B:
	if aC == 0 {
		goto S
	}
	goto i
j:
	ay = 1654
	o = m.Env.PyObject_RichCompare(m, n, y, int32(2))
	a = m.M
	if o != 0 {
		goto X
	}
	f = 0
	j = ay
	goto a
Y:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = m.G27
	if X == b1 {
		goto j
	}
	b2 = m.G26
	if X != b2 {
		goto Z
	}
	if n == y {
		goto i
	}
	goto j
aa:
	if t == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bV = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[68])))
	bW = m.G5
	if y != bW {
		goto Y
	}
	bX = m.G5
	if n != bX {
		goto j
	}
	goto i
o:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	n = I
	goto m
p:
	bQ = m.G1
	au = 0
	bR = Fn3620(m, l3, l1+l2<<2, b+64, b+52, l2, V, bQ+72022, au)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < au {
		goto aa
	}
	if l2 != 0 {
		n = t
		goto m
	}
	if t != 0 {
		n = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 72022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 89434
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+88888, b+32)
	a = m.M
	goto d
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto p
Z:
	b3 = m.G10
	if X != b3 {
		goto j
	}
	if n == y {
		goto i
	}
	b4 = m.Env.PyUnicode_Equal(m, n, y)
	a = m.M
	aC = base.B2i32(b4 != 0)
	goto B
X:
	b5 = m.G11
	if o == b5 {
		goto C
	}
	b6 = m.G12
	if o == b6 {
		goto C
	}
	b7 = m.G5
	if o != b7 {
		goto ad
	}
C:
	b8 = m.G11
	Y = base.B2i32(o == b8)
ae:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto D
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	aB = 0
	if Y < aB {
		f = aB
		j = ay
		goto a
	}
	aC = Y
	goto B
ad:
	b9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	Y = b9
	goto ae
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
af:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[78])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto ag
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	d = ce
ah:
	K = 0
	v = 1658
	if d != 0 {
		goto ai
	}
	g = K
	e = c
	h = c
	i = v
	goto b
ag:
	cf = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	d = cf
	goto ah
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G10
	if aa != cg {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	goto s
aj:
	ch = m.G26
	if aa != ch {
		goto al
	}
	ci = m.G26
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
	ck = m.T0[cj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	L = ck
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L != 0 {
		goto s
	}
	g = d
	e = c
	h = c
	i = v
	goto b
al:
	cl = m.G27
	if aa == cl {
		cm = m.G27
		cn = *(*int32)(unsafe.Add(a, uint32(cm)+44))
		co = m.T0[cn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		L = co
		goto E
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[76])))
	cr = m.Env.PyObject_Format(m, d, cq)
	a = m.M
	L = cr
	goto E
F:
	f = 0
	j = 1663
	goto a
T:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aK, cv)
	a = m.M
	if cw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn3501(m, ab)
	a = m.M
	if aL == 0 {
		goto F
	}
	r = aL
	goto z
V:
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[76])))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cE = m.G10
	if cD == cE {
		s = O
		goto G
	}
	aQ = Fn3711(m, O, cC)
	a = m.M
	if aQ != 0 {
		s = aQ
		goto G
	}
	g = 0
	e = k
	h = ae
	i = ad
	goto b
G:
	aR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = 25
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aU = 31
	aV = 2
	aW = 7
	A = Fn3712(m, b+64, 4, cH+cI+af, aT<<(uint(af)%32)>>(uint(aU)%32)+int32(uint32(aT)>>(uint(aV)%32))&aW|(aS<<(uint(af)%32)>>(uint(aU)%32)+int32(uint32(aS)>>(uint(aV)%32))&aW))
	a = m.M
	if A == 0 {
		g = s
		e = k
		h = ae
		i = ad
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = m.G4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a1 = 0
	B = Fn3502(m, cL, b+60, -2147483647, a1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == a1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	a6 = 1663
	ag = 0
	if B == ag {
		f = ag
		j = a6
		goto a
	}
	ah = 0
	Fn3531(m, B, ah, ah, ah)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		f = ag
		j = a6
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	ai = 0
	a9 = 1663
	if a8 == ai {
		bD = B
		bE = ai
		bF = a9
		goto q
	}
	f = ai
	j = a9
	goto a
an:
	if Q <= R^2147483647 {
		goto ao
	}
	cN = m.G1
	cO = m.G23
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+10099)
	a = m.M
	g = K
	e = c
	h = c
	i = v
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	q = aj
	goto h
O:
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if R != 0 {
		goto an
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bd {
		q = l
		goto h
	}
	aj = l
	be = bd
	goto u
ao:
	if l == p {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if cQ != 1 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cR != -1 {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cT = m.G10
	if cS != cT {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ak&3 != 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cV = m.G10
	if cU != cV {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = 2
	bh = 7
	if uint32(int32(uint32(ak)>>(uint(bg)%32))&bh) < uint32(int32(uint32(bf)>>(uint(bg)%32))&bh) {
		goto c
	}
	if ak&64 == 0 {
		goto ap
	}
	if bf&64 == 0 {
		goto c
	}
ap:
	cW = m.Env.PyUnicode_Resize(m, b+92, R+Q)
	a = m.M
	if cW == 0 {
		goto aq
	}
	g = K
	e = c
	h = c
	i = v
	goto b
K:
	if am != 0 {
		q = am
		goto h
	}
	g = K
	e = c
	h = c
	i = v
	goto b
c:
	c0 = m.Env.PyUnicode_Concat(m, l, p)
	a = m.M
	am = c0
	goto K
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = 0
	cY = m.Env.PyUnicode_CopyCharacters(m, cX, Q, p, bi, R)
	a = m.M
	if !(bi <= cY) {
		g = 0
		e = c
		h = c
		i = v
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		q = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = cZ
	goto K
P:
	g = q
	e = c
	h = c
	i = 1656
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	c6 = m.G6
	aq = *(*int32)(unsafe.Add(a, uint32(c6)))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	if !(by <= 1073741823) {
		w = aq
		x = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = by + 1
	c7 = m.G6
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	w = c8
	x = c
	goto g
}
func Fn4018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, U, bV, V, W, ap, X, aq, Y, ar, Z, as, bW, bX, at int32
	var bY, E, au, F, av, bZ, aw, b0, ax, G, b1, aa, b2, ab, H, ay int32
	var az, I, aA, ac, ad, ae, aB, af, aC, b3, J, aD, ag, b4, aE, b5 int32
	var aF, j, b6, aG, aH, b7, b8, b9, k, l, c, aI, ca, aJ, cb, ah int32
	var cc, n, aK, aL, cd, ce, cf, aM, d, aN, cg, ai, ch, o, aO, aP int32
	var ci, cj, ck, aQ, e, cl, aR, cm, aS, cn, co, f, aj, aT, aU, aV int32
	var ak, cp, cq, p, aW, aX, cr, cs, al, am, aY, aZ, a0, a1, q, a2 int32
	var g, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, ct, an int32
	var cu, r, bf, bg, cv, cw, cx, bh, i, cy, cz, bi, bj, bk, bl, bm int32
	var bn, bo, bp, ao, s, t, u, v, w, x, y, z, A, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, B, bA, C, K, bB, bC, L, bD, bE int32
	var N, bF, bG, O, bH, bI, bJ, P, cA, cB, cC, Q, bK, bL, R, bM int32
	var bN, S, bO, bP, T, bQ, bR, bS, D int32
	var bT, cD, cE int64
	_, _, _ = b6, b9, cC
	bU = m.G0
	b = bU - 112
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	U = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	cD = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	if l3 == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50924
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aG = j + 4318
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto S
	}
	aH = 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, j+88888, b)
	a = m.M
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bS = m.G1
	Fn3895(m, bS+50910, 423, bS+820)
	a = m.M
	D = 0
c:
	m.G0 = b + 112
	return D
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 50924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 18628
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, P+88888, b+32)
	a = m.M
	goto f
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
U:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[85])))
	ah = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86])))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ah, cc)
	a = m.M
	if n == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		d = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
	d = n
w:
	aN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	ai = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[87])))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ai, ch)
	a = m.M
	if o == 0 {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		e = o
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
	e = o
x:
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto X
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	f = cn
Y:
	aj = 425
	if f != 0 {
		goto Z
	}
	s = e
	t = d
	u = 0
	v = aj
d:
	w = s
	x = 0
	y = t
	z = u
	A = v
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if z == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if x == 0 {
		B = A
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		B = A
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		B = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	B = A
e:
	bA = m.G1
	Fn3895(m, bA+50910, B, bA+820)
	a = m.M
	C = 0
ab:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		D = C
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		D = C
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		D = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = C
	goto c
q:
	ab = 0
	switch l2 + -2 {
	case 0:
		ac = ab
		ad = ab
		goto z
	case 1:
		az = ab
		goto A
	case 2:
		goto ac
	default:
		goto P
	}
r:
	bW = m.G1
	bX = Fn3974(m, l3, l1+l2<<2, b+80, b+64, l2, V, bW+50924)
	a = m.M
	if bX < 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		F = at
		goto ad
	}
	bY = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[84])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
ad:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av != 0 {
		G = av
		goto af
	}
	bZ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aw {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aw + 1
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	G = ax
af:
	if 1 < uint32(l2) {
		k = F
		l = G
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if b1 == 0 {
		bJ = l2
		goto v
	}
	aa = l2 + 1
	if aa == 2 {
		k = F
		l = G
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if b2 == 0 {
		bJ = aa
		goto v
	}
	k = F
	l = G
	goto a
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	goto r
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	goto s
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	goto t
O:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto u
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	if ac != 0 {
		ag = ac
		goto an
	}
	b3 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[84])))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	ag = J
an:
	if ad != 0 {
		k = ag
		l = ad
		goto a
	}
	b4 = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aE {
		goto ap
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aE + 1
ap:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	k = ag
	l = aF
	goto a
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ac = I
	ad = az
	goto z
ac:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	az = H
	goto A
Q:
	aG = j + 5029
	goto R
S:
	aH = 2
	goto T
B:
	ao = 0
	s = ao
	t = ao
	u = ao
	v = 425
	goto d
V:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto as
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aL, ce)
	a = m.M
	if cf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aM = Fn3919(m, ah)
	a = m.M
	if aM == 0 {
		goto B
	}
	d = aM
	goto w
C:
	bp = 0
	s = bp
	t = d
	u = bp
	v = 425
	goto d
W:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto at
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aP, cj)
	a = m.M
	if ck == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aQ = Fn3919(m, ai)
	a = m.M
	if aQ == 0 {
		goto C
	}
	e = aQ
	goto x
X:
	co = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	f = co
	goto Y
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
au:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, cq, b+80, int32(-2147483647), ak)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if p == 0 {
		w = 0
		x = f
		y = d
		z = ak
		A = aj
		goto aa
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G28
	if cr == cs {
		goto av
	}
	q = d
	a2 = b + 84
	g = 0
	a3 = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	h = Fn3901(m, q, a2, a3)
	a = m.M
	if g == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	bc = 0
	if h != 0 {
		goto ax
	}
	bd = 0
	s = bd
	t = bc
	u = bd
	v = aj
	goto d
av:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aY + 1
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aZ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	q = al
	a2 = b + 80
	g = am
	a3 = 3
	goto aw
ax:
	be = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
	an = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ct, an, cu)
	a = m.M
	if r == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		i = r
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
	i = r
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bi = m.Env.PyObject_VectorcallMethod(m, cz, b+80, int32(-2147483642), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if bi != 0 {
		C = bi
		goto ab
	}
	B = 424
	goto e
N:
	s = 0
	t = bc
	u = h
	v = 426
	goto d
aA:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aB
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, bg, cw)
	a = m.M
	if cx == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bh = Fn3919(m, an)
	a = m.M
	if bh == 0 {
		goto N
	}
	i = bh
	goto J
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, p, q, s, V, W, e, h, X, Y, Z, i, t int32
	var c, aa, u, ab, v, ac, ad, j, ae, af, ag, w, x, ah, ai, y int32
	var z, aj, A, ak, B, al, am, d, k, an, ao, C, l, D, E, F int32
	var ap, aq, n, G, H, I, J, K, L, N, O, f, P, g, Q, R int32
	var S, o int32
	var ar int64
	_, _ = Z, ag
	r = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 89434
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, j+88888, b)
	a = m.M
a:
	S = m.G1
	Fn3895(m, S+45195, 516, S+820)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
h:
	z = 0
	if z <= y {
		goto n
	}
	f = 518
b:
	P = m.G1
	Fn3895(m, P+45195, f, P+820)
	a = m.M
	g = z
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		o = g
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
o:
	ah = m.G11
	ai = m.Env.PyObject_SetAttr(m, c, u, ah)
	a = m.M
	y = ai
	goto h
p:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	if v == 0 {
		goto o
	}
	ac = m.G11
	ad = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, u, ac)
	a = m.M
	y = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = i
	goto c
g:
	V = m.G1
	W = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, p, V+46041)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto p
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 89434
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+88888, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
n:
	aj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if B == 0 {
		goto r
	}
	al = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = al
s:
	k = 519
	if d == 0 {
		f = k
		goto b
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[84])))
	C = Fn4007(m, d, ao)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if C < 0 {
		goto t
	}
	if 1073741823 < l {
		goto j
	}
	D = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if C == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
u:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if n != 0 {
		goto v
	}
	f = 520
	goto b
r:
	am = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = am
	goto s
t:
	if 1073741823 < l {
		f = k
		goto b
	}
	O = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto b
d:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		g = K
		goto i
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	g = N
	goto i
v:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
}
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bK, b, I, J, K, ai, L, aj, N, ak, O, al, P, am, bL int32
	var bM, bN, bO, Q, an, bP, bQ, ao, bR, bS, bT, R, bU, S, bV, T int32
	var U, ap, aq, V, ar, as, at, W, au, X, av, Y, aw, bW, Z, ax int32
	var bX, ay, bY, bZ, q, b0, az, aA, b1, b2, b3, b4, b5, b6, d, aa int32
	var b7, c, aB, aC, aD, b8, ab, b9, r, aE, aF, ca, cb, cc, aG, e int32
	var cd, aH, ce, aI, cf, cg, n, ac, aJ, aK, aL, aM, aN, ch, ad, ci int32
	var s, aO, aP, cj, ck, cl, aQ, f, cm, aR, cn, aS, co, cp, t, aT int32
	var aU, aV, aW, cq, cr, ae, aX, aY, o, p, af, cs, ct, cu, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, g, h, i, j, k, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, u, bl, w, bm, bn, l, x int32
	var bo, bp, y, bq, br, z, bs, bt, A, bu, bv, B, bw, bx, ag, C int32
	var cv, cw, cx, D, by, bz, E, bA, bB, F, bC, bD, G, bE, bF, H int32
	var bG, bH, bI, v int32
	var bJ, cy, cz, cA int64
	_, _, _ = b0, b3, cx
	ah = 0
	bK = m.G0
	b = bK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	I = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == ah {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 17878
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	b0 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto O
	}
	az = q + 4318
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 3 {
		goto Q
	}
	aA = 5
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, q+88888, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bI = m.G1
	Fn3895(m, bI+17871, 567, bI+820)
	a = m.M
	v = 0
c:
	m.G0 = b + 128
	return v
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 17878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 18628
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, C+88888, b+32)
	a = m.M
	goto f
a:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[99])))
	c = Fn3890(m, b7, aa, aa)
	a = m.M
	if c != 0 {
		goto S
	}
	aB = m.G1
	Fn3895(m, aB+17871, 572, aB+820)
	a = m.M
	l = aa
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		v = l
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		v = l
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = l
	goto c
t:
	T = 1
	switch l2 + -3 {
	case 0:
		as = T
		at = T
		goto z
	case 1:
		aq = T
		goto A
	case 2:
		goto T
	default:
		goto N
	}
u:
	bL = m.G1
	bM = Fn3974(m, l3, l1+l2<<2, b+64, b+96, l2, J, bL+17878)
	a = m.M
	if bM < 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		goto U
	}
	bO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[84])))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
U:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bP != 0 {
		goto W
	}
	bQ = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ao {
		goto X
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ao + 1
X:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
W:
	if 2 < uint32(l2) {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT != 0 {
		goto Y
	}
	ag = l2
	goto k
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto v
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto x
M:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto y
Y:
	R = l2 + 1
	if R == 3 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bU == 0 {
		ag = R
		goto k
	}
	S = l2 + 2
	if S == 3 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bV == 0 {
		ag = S
		goto k
	}
	goto a
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if at == 0 {
		goto ah
	}
	bW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
ah:
	if as == 0 {
		goto a
	}
	bX = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ay {
		goto aj
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ay + 1
aj:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
	goto a
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	as = aq
	at = 0
	goto z
T:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	aq = 0
	goto A
O:
	az = q + 5029
	goto P
Q:
	aA = 3
	goto R
S:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
am:
	aD = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[85])))
	ab = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ab, b9)
	a = m.M
	if r == 0 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		e = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	e = r
B:
	cd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[101])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aI == 0 {
		goto ao
	}
	cf = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	n = cf
ap:
	ac = 574
	aJ = 0
	if n != 0 {
		goto aq
	}
	aK = 0
	g = e
	h = aK
	i = aK
	j = ac
	k = aJ
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if g == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if h == 0 {
		u = j
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		u = j
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		u = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = j
e:
	bl = m.G1
	Fn3895(m, bl+17871, u, bl+820)
	a = m.M
	w = 0
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		l = w
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		l = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = w
	goto l
D:
	ba = 0
	g = a7
	h = ba
	i = a8
	j = a9
	k = ba
	goto d
E:
	a6 = 0
	a7 = a6
	a8 = a6
	a9 = 574
	goto D
an:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto as
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aF, cb)
	a = m.M
	if cc == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aG = Fn3919(m, ab)
	a = m.M
	if aG == 0 {
		goto E
	}
	e = aG
	goto B
ao:
	cg = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	n = cg
	goto ap
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[100])))
	ci = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ad, ci)
	a = m.M
	if s == 0 {
		goto at
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		f = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	f = s
G:
	cm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[102])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aS == 0 {
		goto au
	}
	co = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	t = co
av:
	if t == 0 {
		a4 = f
		a5 = aJ
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	aW = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483645), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if ae != 0 {
		goto ay
	}
	a4 = 0
	a5 = t
aw:
	g = a4
	h = 0
	i = n
	j = 575
	k = a5
	goto d
J:
	a7 = 0
	a8 = n
	a9 = 575
	goto D
at:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto az
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aP, ck)
	a = m.M
	if cl == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aQ = Fn3919(m, ad)
	a = m.M
	if aQ == 0 {
		goto J
	}
	f = aQ
	goto G
au:
	cp = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	t = cp
	goto av
ay:
	o = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if o == 0 {
		g = ae
		h = 0
		i = n
		j = ac
		k = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	p = m.Env.PyList_New(m, int32(1))
	a = m.M
	if p == 0 {
		af = 0
		g = af
		h = o
		i = af
		j = ac
		k = af
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(cs))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aZ = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto L
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if aZ != 0 {
		w = aZ
		goto ar
	}
	u = 574
	goto e
}
func Fn4836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, b, aL, cm, J, aM, af, aN, ag, aO, ah, cn, co, ai, aP, aj int32
	var aQ, K, cp, cq, cr, ak, cs, ct, aR, al, am, aS, cu, aT, aU, an int32
	var t, u, cv, cw, cx, cy, aV, cz, ao, ap, j, cA, aW, cB, aX, cC int32
	var cD, e, aY, aZ, cE, cF, a0, a1, a2, L, cG, a3, aq, ar, a4, cH int32
	var as, N, O, P, a5, Q, d, v, a6, l, f, g, cI, cJ, a7, cK int32
	var at, a8, au, a9, ba, av, aw, bb, bc, cL, cM, cN, ax, bd, be, bf int32
	var bg, bh, bi, R, c, bj, cO, cP, bk, bl, S, bm, cQ, bn, ay, bo int32
	var bp, w, cR, cS, cT, cU, az, bq, br, cV, cW, cX, T, bs, aA, bt int32
	var aB, bu, bv, x, y, bw, bx, i, by, bz, cY, aC, s, z, bA, cZ int32
	var c0, bB, bC, bD, bE, bF, h, k, bG, bH, bI, bJ, aD, bK, aE, c1 int32
	var aF, bL, c2, U, c3, bM, bN, bO, c4, bP, bQ, c5, c6, c7, V, bR int32
	var bS, bT, bU, W, X, Y, Z, aG, aH, A, aI, aJ, aK, bV, bW, B int32
	var C, D, E, F, bX, bY, n, o, p, q, r, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, G, aa, cc, cd, ab, ce, cf, H int32
	var ac, c8, c9, da, ad, cg, ch, ae, ci, cj, ck, I int32
	var db int64
	_, _, _, _, _ = cr, cU, cX, c7, da
	cl = m.G0
	b = cl - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aL = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	db = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = db
	if l3 == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto x
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto y
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 4642
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 18628
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, K+88888, b+48)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	ck = m.G1
	Fn4649(m, ck+4557, 308, ck+1526)
	a = m.M
	I = 0
d:
	m.G0 = b + 128
	return I
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	if ch != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac + 4642
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac + 18628
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ac+88888, b+80)
	a = m.M
	goto b
T:
	H = t + 2
	goto a
U:
	H = t + 3
	goto a
e:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = 0
	j = m.Env.PyList_New(m, ap)
	a = m.M
	if j == ap {
		goto f
	}
	cA = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	cB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aX == 0 {
		goto V
	}
	cC = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, ao, aW)
	a = m.M
	e = cC
W:
	if e != 0 {
		goto X
	}
	aY = 0
	aq = aY
	ar = aY
z:
	a4 = 0
	n = aq
	o = ar
	p = 0
	q = a4
	r = a4
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if n == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if q == 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto f
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	cb = m.G1
	Fn4649(m, cb+4557, 309, cb+1526)
	a = m.M
	G = ap
Y:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ab == 0 {
		I = G
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		I = G
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		I = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = G
	goto d
B:
	aR = (2 - l2) & 3
	if aR == 0 {
		an = l2
		goto Z
	}
	al = l2
	am = b + 120 + l2<<2
	aS = aR
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(am)))
	if cu == 0 {
		H = al
		goto a
	}
	aT = al + 1
	aU = aS + -1
	if aU != 0 {
		al = aT
		am = am + 4
		aS = aU
		goto aa
	}
	an = aT
Z:
	if uint32(l2+1) < 3 {
		goto e
	}
	t = an
	u = b + 120 + an<<2
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if cv == 0 {
		H = t
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cw != 0 {
		goto ac
	}
	H = t + 1
	goto a
Q:
	ak = 0
	cs = m.G1
	ct = Fn4767(m, l3, aM, b+104, ak, b+120, l2, J, cs+4642, ak)
	a = m.M
	if ct < ak {
		goto b
	}
	goto B
x:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto e
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = 0
	cn = m.G1
	co = Fn4767(m, l3, aM, b+104, ah, b+120, l2, J, cn+4642, ah)
	a = m.M
	if co < ah {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto B
R:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	goto y
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cx == 0 {
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cy == 0 {
		goto U
	}
	aV = t + 4
	if aV != 2 {
		t = aV
		u = u + 16
		goto ab
	}
	goto e
V:
	cD = m.Env.PyObject_GetAttr(m, ao, aW)
	a = m.M
	e = cD
	goto W
h:
	a6 = 0
	l = Q
	f = a6
	g = a6
r:
	if v != 0 {
		goto ah
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI != cJ {
		goto ai
	}
	if a7 <= l {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(cK+l<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 < 1073741824 {
		ba = a8
		av = at
		goto C
	}
	aw = at
D:
	R = l + 1
	c = aw
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G21
	if bj == cO {
		goto ak
	}
	cP = m.G20
	if bj != cP {
		goto al
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk != 2 {
		w = bk
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		bn = bl
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bm + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = cQ
am:
	ay = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bo <= 1073741823 {
		aB = ay
		bu = S
		bv = bo
		goto F
	}
	x = ay
	y = S
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		h = x
		k = y
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx == 0 {
		bD = x
		bE = c
		bF = y
		goto H
	}
	h = x
	k = y
j:
	if g == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto t
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aD = 0
	bK = Fn4775(m, k, cz)
	a = m.M
	if aD <= bK {
		goto an
	}
	aE = 0
	aG = h
	aH = aD
	A = k
	aI = aE
	aJ = aE
	aK = aE
I:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	B = aH
	C = aG
	D = aI
	E = aJ
	F = aK
ao:
	if C == 0 {
		n = B
		o = d
		p = D
		q = E
		r = F
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		n = B
		o = d
		p = D
		q = E
		r = F
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bY
	if bY != 0 {
		n = B
		o = d
		p = D
		q = E
		r = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = B
	o = d
	p = D
	q = E
	r = F
	goto g
K:
	if 1073741823 < as {
		Q = N
		d = O
		v = P
		goto h
	}
	a5 = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		Q = N
		d = O
		v = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = N
	d = O
	v = P
	goto h
ap:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	as = cH
	N = -1
	O = L
	P = a3
	goto K
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = m.G20
	if aZ == cE {
		goto aq
	}
	cF = m.G21
	if aZ != cF {
		goto ar
	}
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0 <= 1073741823 {
		goto as
	}
	Q = 0
	d = e
	v = 0
	goto h
ar:
	L = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if L != 0 {
		goto at
	}
	aq = e
	ar = 0
	goto z
as:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	a2 = 0
	as = a1
	N = a2
	O = e
	P = a2
	goto K
at:
	cG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if a3 != 0 {
		goto ap
	}
	aq = e
	ar = L
	goto z
u:
	if g == 0 {
		B = W
		C = f
		D = X
		E = Y
		F = Z
		goto ao
	}
	aG = f
	aH = W
	A = g
	aI = X
	aJ = Y
	aK = Z
	goto I
L:
	W = 0
	X = bS
	Y = bT
	Z = bU
	goto u
k:
	bR = 0
	W = c
	X = bR
	Y = bR
	Z = V
	goto u
au:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	c4 = Fn4776(m)
	a = m.M
	if c4 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = m.G1
	if s != 0 {
		goto aw
	}
	bQ = 18628
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	c5 = m.G38
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bP+37992, b+32)
	a = m.M
av:
	bS = s
	bT = 0
	bU = 0
	goto L
i:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if g == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	G = j
	goto Y
ah:
	bb = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bb != 0 {
		R = l
		c = bb
		goto aj
	}
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto i
	}
	cL = m.G37
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn4684(m, bc, cM)
	a = m.M
	if cN != 0 {
		goto ay
	}
	ax = 0
	bS = ax
	bT = ax
	bU = ax
	goto L
C:
	*(*int32)(unsafe.Add(a, uint32(av))) = ba + 1
	aw = av
	goto D
ai:
	if a7 <= l {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		aw = au
		goto D
	}
	ba = a9
	av = au
	goto C
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
O:
	goto au
H:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h = bD
	k = bF
	goto j
al:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i != 0 {
		goto az
	}
	V = 0
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bv + 1
	x = aB
	y = bu
	goto G
aA:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bs + 1
aB:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bt {
		x = aA
		y = T
		goto G
	}
	aB = aA
	bu = T
	bv = bt
	goto F
E:
	if w < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cR = m.G1
	cS = m.G38
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+88972, b)
	a = m.M
	V = 0
	goto k
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == 2 {
		goto aA
	}
	w = bp
	goto E
aC:
	az = 0
	if w < az {
		V = az
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	bq = m.G1
	if w == 1 {
		goto aD
	}
	br = 18628
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq + br
	cV = m.G38
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bq+37992, b+16)
	a = m.M
	V = az
	goto k
aD:
	br = 89434
	goto aE
az:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	s = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if s == 0 {
		bM = 0
		goto O
	}
	z = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if z == 0 {
		bM = 1
		goto O
	}
	bA = 0
	cZ = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c0 = Fn4773(m, cZ, 2)
	a = m.M
	if !(bA <= c0) {
		W = bA
		X = s
		Y = i
		Z = z
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		h = z
		k = s
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		h = z
		k = s
		goto j
	}
	bD = z
	bE = i
	bF = s
	goto H
an:
	if bK == 0 {
		l = R
		f = h
		g = k
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c1 <= aF {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bL + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aF + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c2+aF<<2))) = h
	l = R
	f = h
	g = k
	goto r
aF:
	U = 0
	c3 = m.Env.PyList_Append(m, j, h)
	a = m.M
	if c3 == U {
		l = R
		f = h
		g = k
		goto r
	}
	aG = h
	aH = aD
	A = k
	aI = U
	aJ = U
	aK = U
	goto I
aw:
	bQ = 89434
	goto ax
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bU, b, ar, G, as, W, at, X, au, Y, av, bV, bW, Z, aw int32
	var aa, ax, ab, ay, H, bX, bY, bZ, b0, b1, az, aA, ac, ad, b2, ae int32
	var af, r, s, b3, b4, b5, b6, aB, b7, aC, c, y, b8, b9, ca, aD int32
	var aE, cb, I, cc, J, cd, ce, e, aF, aG, cf, cg, n, aH, ag, aI int32
	var aJ, aK, ch, aL, ci, aM, cj, ck, d, aN, ah, aO, aP, cl, ai, cm int32
	var z, aQ, aR, cn, co, cp, aS, h, cq, aT, cr, aU, cs, ct, t, aV int32
	var aW, cu, cv, u, aX, aY, aZ, a0, a1, a2, a3, K, a4, a5, a6, a7 int32
	var cw, cx, f, a8, a9, cy, cz, j, ba, aj, bb, bc, bd, cA, be, cB int32
	var bf, cC, cD, g, bg, bh, ak, cE, cF, v, bi, al, bj, bk, bl, L int32
	var am, bm, bn, bo, bp, bq, br, an, ao, bs, bt, bu, N, w, A, O int32
	var P, x, bv, bw, bx, by, bz, bA, B, C, D, bB, bC, o, p, bD int32
	var bE, i, bF, ap, bG, k, l, bH, bI, q, Q, bJ, bK, R, bL, bM int32
	var E, S, cG, cH, cI, T, bN, bO, U, bP, bQ, V, bR, bS, bT, F int32
	var cJ, cK int64
	_, _ = bZ, cI
	aq = 0
	bU = m.G0
	b = bU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ar = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	if l3 == aq {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto r
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 2955
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 18628
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, H+88888, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	bT = m.G1
	Fn5875(m, bT+2915, 219, bT+1686)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 2955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 18628
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, S+88888, b+32)
	a = m.M
	goto d
M:
	E = s + 2
	goto b
N:
	E = s + 3
	goto b
O:
	E = l2 + ad
	goto b
g:
	b7 = m.G11
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == y {
		goto u
	}
	b8 = m.G12
	if y == b8 {
		goto u
	}
	b9 = m.G5
	if y != b9 {
		goto P
	}
u:
	ca = m.G11
	aE = base.B2i32(y == ca)
Q:
	cb = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[110])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aE == 0 {
		goto R
	}
	if J == 0 {
		goto S
	}
	cd = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = cd
T:
	aF = 221
	if e == 0 {
		i = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto j
	}
	ag = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		aJ = ag
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI
V:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if n == 0 {
		i = aF
		goto a
	}
	ch = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[110])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aM == 0 {
		goto W
	}
	cj = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	d = cj
X:
	aN = 221
	ah = 0
	if d != 0 {
		goto Y
	}
	an = 0
	ao = ah
v:
	bs = an
	bt = 0
	bu = ao
Z:
	N = 0
	w = bs
	A = n
	O = aN
	P = bt
	x = bu
w:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if w == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if P == 0 {
		o = N
		p = O
		goto m
	}
	B = N
	C = O
	D = P
y:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		o = B
		p = C
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		o = B
		p = C
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = B
	p = C
m:
	if o == 0 {
		i = p
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		i = p
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		i = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
a:
	bF = m.G1
	Fn5875(m, bF+2915, i, bF+1686)
	a = m.M
	ap = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bG == ap {
		q = ap
		goto n
	}
	k = bG
	l = ap
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		q = l
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		q = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = l
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		F = q
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		F = q
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		F = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = q
	goto f
z:
	az = 3
	aA = l2 & az
	if aA == az {
		af = l2
		goto aa
	}
	ac = b + 80 + l2<<2
	ad = 0
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b2 == 0 {
		goto O
	}
	ae = ad + 1
	if aA^ae != 3 {
		ac = ac + 4
		ad = ae
		goto ab
	}
	af = l2 + ae
aa:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 80 + af<<2
	s = af
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 == 0 {
		E = s
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b4 != 0 {
		goto ad
	}
	E = s + 1
	goto b
J:
	b0 = m.G1
	b1 = Fn6007(m, l3, as, b+64, b+80, l2, G, b0+2955)
	a = m.M
	if b1 < 0 {
		goto d
	}
	goto z
r:
	if l2 != 3 {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	goto g
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	bV = m.G1
	bW = Fn6007(m, l3, as, b+64, b+80, l2, G, bV+2955)
	a = m.M
	if bW < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto z
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	goto s
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	goto t
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b5 == 0 {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b6 == 0 {
		goto N
	}
	aB = s + 4
	if aB != 3 {
		r = r + 16
		s = aB
		goto ac
	}
	goto g
P:
	aD = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto Q
	}
	i = 220
	goto a
A:
	bs = d
	bt = d
	bu = ah
	goto Z
B:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	k = c
	l = bq
	goto c
R:
	if J == 0 {
		goto ak
	}
	cw = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	f = cw
al:
	a8 = 222
	if f == 0 {
		i = a8
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	aj = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		bc = aj
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb
an:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if j == 0 {
		i = a8
		goto a
	}
	cA = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[110])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bf == 0 {
		goto ao
	}
	cC = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	g = cC
ap:
	bg = 222
	if g != 0 {
		goto aq
	}
	B = 0
	C = bg
	D = j
	goto y
S:
	ce = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = ce
	goto T
W:
	ck = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	d = ck
	goto X
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ar:
	aP = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[112])))
	ai = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[113])))
	cm = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ai, cm)
	a = m.M
	if z == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		h = z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	h = z
C:
	cq = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[114])))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aU == 0 {
		goto at
	}
	cs = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	t = cs
au:
	if t != 0 {
		goto av
	}
	N = h
	w = d
	A = n
	O = aN
	P = d
	x = ah
	goto w
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aR, co)
	a = m.M
	if cp == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn5878(m, ai)
	a = m.M
	if aS == 0 {
		goto A
	}
	h = aS
	goto C
at:
	ct = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	t = ct
	goto au
av:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	a3 = 0
	if u == 0 {
		an = a3
		ao = 0
		goto v
	}
	K = Fn6048(m, n, u)
	a = m.M
	if K == 0 {
		an = a3
		ao = u
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		k = c
		l = K
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 == 0 {
		bq = K
		br = u
		goto B
	}
	k = c
	l = K
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	f = cx
	goto al
ao:
	cD = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	g = cD
	goto ap
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bh + 1
ax:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, cF, b+64, int32(-2147483647), ak)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto q
	}
	al = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		bk = al
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj
ay:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if v == 0 {
		B = ak
		C = bg
		D = j
		goto y
	}
	L = Fn6048(m, j, v)
	a = m.M
	if L == 0 {
		am = 0
		N = am
		w = am
		A = v
		O = 222
		P = j
		x = am
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		k = c
		l = L
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		k = c
		l = L
		goto c
	}
	bq = L
	br = v
	goto B
}
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ae, bL, E, af, O, ag, P, ah, bM, bN, Q, ai, R, aj int32
	var F, bO, bP, bQ, bR, bS, ak, S, T, al, bT, am, an, U, s, t int32
	var bU, bV, bW, bX, ao, ap, bY, bZ, V, b0, x, aq, ar, b1, b2, b3 int32
	var as, i, b4, b5, W, X, at, au, av, aw, u, ax, y, ay, g, az int32
	var aA, aB, aC, aD, b6, Y, b7, z, aE, aF, b8, b9, ca, aG, j, cb int32
	var aH, cc, aI, cd, ce, c, aJ, aK, aL, aM, aN, cf, Z, cg, A, aO int32
	var aP, ch, ci, cj, aQ, k, ck, aR, cl, aS, cm, cn, l, aT, aU, co int32
	var aV, cp, aW, cq, cr, d, aX, aY, aZ, a0, cs, ct, f, a1, a2, a3 int32
	var cu, cv, a4, a5, a6, cw, G, aa, a7, e, cx, a8, cy, cz, ab, a9 int32
	var cA, cB, cC, cD, ac, ba, B, bb, bc, bd, be, cE, cF, bf, bg, bh int32
	var bi, bj, bk, bl, bm, n, h, o, bn, bo, bp, v, w, bq, ad, br int32
	var bs, bt, p, q, bu, bv, bw, bx, by, H, bz, bA, r, I, bB, bC int32
	var J, bD, bE, C, K, cG, cH, cI, L, bF, bG, N, bH, bI, bJ, D int32
	var cJ int64
	_, _ = bQ, cI
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cJ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto p
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto q
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 38631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 18628
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+88888, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bJ = m.G1
	Fn6677(m, bJ+38578, 107, bJ+1615)
	a = m.M
	D = 0
f:
	m.G0 = b + 80
	return D
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 38631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 18628
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, K+88888, b+32)
	a = m.M
	goto d
O:
	C = s + 2
	goto c
P:
	C = s + 3
	goto c
g:
	ap = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[119])))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, V, b0)
	a = m.M
	if x == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	i = x
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G28
	if b4 == b5 {
		goto R
	}
	u = 0
	ax = b + 60
	y = i
	ay = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	g = Fn6683(m, y, ax, ay)
	a = m.M
	if u == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if g == 0 {
		goto k
	}
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[118])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[120])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if z == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		j = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	j = z
t:
	cb = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[121])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aI == 0 {
		goto U
	}
	cd = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	c = cd
V:
	aJ = 0
	if c != 0 {
		goto W
	}
	n = 0
	h = j
	o = aJ
a:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if c == 0 {
		p = n
		q = o
		goto h
	}
	v = n
	w = o
v:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		p = v
		q = w
		goto h
	}
	ad = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		bs = ad
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		p = v
		q = w
		goto h
	}
	bs = br
X:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		p = v
		q = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = v
	q = w
h:
	if p == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b:
	by = m.G1
	Fn6677(m, by+38578, 113, by+1615)
	a = m.M
	H = 0
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		r = H
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		r = H
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = H
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		D = r
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		D = r
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	D = r
	goto f
w:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto Z
	}
	S = l2
	T = b + 72 + l2<<2
	al = ak
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT == 0 {
		C = S
		goto c
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto aa
	}
	U = am
Z:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = U
	t = b + 72 + U<<2
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if bU == 0 {
		C = s
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bV != 0 {
		goto ac
	}
	C = s + 1
	goto c
L:
	bR = m.G1
	bS = Fn6784(m, l3, af, b+56, b+72, l2, E, bR+38631)
	a = m.M
	if bS < 0 {
		goto d
	}
	goto w
p:
	if l2 != 2 {
		goto N
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bM = m.G1
	bN = Fn6784(m, l3, af, b+56, b+72, l2, E, bM+38631)
	a = m.M
	if bN < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto q
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bW == 0 {
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bX == 0 {
		goto P
	}
	ao = s + 4
	if ao != 2 {
		s = ao
		t = t + 16
		goto ab
	}
	goto g
x:
	bp = 0
	v = bp
	w = bp
	goto v
k:
	bm = m.G1
	Fn6677(m, bm+38578, 112, bm+1615)
	a = m.M
	r = 0
	goto m
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ah
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, ar, b2)
	a = m.M
	if b3 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	as = Fn6680(m, V)
	a = m.M
	if as == 0 {
		goto k
	}
	i = as
	goto r
R:
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
ai:
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
aj:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	u = X
	ax = b + 56
	y = W
	ay = 2
	goto S
T:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ak
	}
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aF, b9)
	a = m.M
	if ca == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aG = Fn6680(m, Y)
	a = m.M
	if aG == 0 {
		goto b
	}
	j = aG
	goto t
U:
	ce = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	c = ce
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
al:
	aN = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[118])))
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cf, Z, cg)
	a = m.M
	if A == 0 {
		goto am
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		k = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
	k = A
A:
	ck = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[121])))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aS == 0 {
		goto an
	}
	cm = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k, aR)
	a = m.M
	l = cm
ao:
	if l != 0 {
		goto ap
	}
	n = 0
	h = k
	o = aJ
	goto a
am:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aP, ci)
	a = m.M
	if cj == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn6680(m, Z)
	a = m.M
	if aQ == 0 {
		goto x
	}
	k = aQ
	goto A
an:
	cn = m.Env.PyObject_GetAttr(m, k, aR)
	a = m.M
	l = cn
	goto ao
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	co = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[122])))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aW == 0 {
		goto ar
	}
	cq = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l, aV)
	a = m.M
	d = cq
as:
	if d != 0 {
		goto at
	}
	v = l
	w = 0
	goto v
ar:
	cr = m.Env.PyObject_GetAttr(m, l, aV)
	a = m.M
	d = cr
	goto as
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
au:
	a0 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	f = m.Env.PyObject_VectorcallMethod(m, ct, b+56, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if f == 0 {
		a3 = 0
		n = a3
		h = d
		o = a3
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = m.G21
	if cu != cv {
		goto av
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto aw
	}
	e = f
o:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if a8 == 0 {
		goto ax
	}
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+9520)
	a = m.M
	if cz == 0 {
		goto ay
	}
	n = 0
	h = d
	o = e
	goto a
E:
	if 1073741823 < aa {
		e = G
		goto o
	}
	a7 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		e = G
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = G
	goto o
av:
	a6 = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if a6 != 0 {
		goto az
	}
	n = f
	h = d
	o = 0
	goto a
aw:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	G = f
	aa = a5
	goto E
az:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	G = a6
	aa = cw
	goto E
F:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, cF, b+56, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if bf != 0 {
		H = bf
		goto Y
	}
	goto b
ax:
	ac = 0
	ba = m.Env.PyObject_Call(m, d, e, ac)
	a = m.M
	if ba == ac {
		n = ac
		h = d
		o = e
		goto a
	}
	B = ba
	goto F
ay:
	ab = 0
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, d, e, ab)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		B = a9
		goto F
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		n = ab
		h = d
		o = e
		goto a
	}
	cB = m.G1
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+36487)
	a = m.M
	n = ab
	h = d
	o = e
	goto a
}
func Fn7671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bz, b, bA, L, N, X, bB, bC, l, x, bD, bE, bF, y, Y int32
	var c, z, bG, Z, bH, aa, bI, A, bJ, bK, bL, ab, ac, bM, e, bN int32
	var bO, bP, bQ, ad, ae, af, ag, bR, ah, bS, ai, bT, bU, bV, bW, aj int32
	var bX, ak, bY, al, bZ, b0, f, am, an, b1, b2, B, ao, O, ap, aq int32
	var ar, as, at, b3, au, b4, av, b5, b6, g, aw, b7, b8, b9, ca, ax int32
	var p, ay, k, P, cb, az, aA, Q, aB, t, aC, R, aD, q, r, S int32
	var cc, aE, cd, aF, ce, cf, h, C, cg, ch, ci, cj, aG, aH, aI, aJ int32
	var ck, aK, cl, aL, cm, cn, i, co, cp, cq, cr, aM, aN, aO, aP, aQ int32
	var T, cs, ct, D, aR, aS, u, v, cu, U, cv, cw, aT, aU, aV, E int32
	var aW, aX, aY, aZ, a0, a1, s, F, G, cx, cy, H, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, cz, bd, cA, be, cB, cC, j, cD, cE int32
	var cF, cG, bf, n, o, bg, bh, bi, bj, bk, bl, bm, bn, bo, cH, cI int32
	var I, bp, bq, br, bs, d, bt, V, bu, cJ, bv, cK, cL, J, K, bw int32
	var bx, by, w int32
	var cM int64
	_, _, _ = bF, bL, cy
	W = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	bA = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	if l3 == W {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, A+88888, b)
	a = m.M
b:
	by = m.G1
	Fn7499(m, by+45497, 525, by+2191)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
r:
	if e != 0 {
		goto M
	}
	d = 526
a:
	bt = m.G1
	Fn7499(m, bt+45497, d, bt+2191)
	a = m.M
	V = 0
	bu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu == V {
		w = V
		goto e
	}
	J = bu
	K = V
N:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		w = K
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		w = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = K
	goto e
O:
	bM = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	e = bM
	goto r
P:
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
h:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	bG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[127])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aa == z {
		goto O
	}
	bI = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	e = bI
	goto r
p:
	if l2 != 1 {
		goto L
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto h
q:
	bB = m.G1
	bC = Fn7624(m, l3, l1+l2<<2, b+56, b+52, l2, L, bB+46041)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bC < 0 {
		goto P
	}
	if l2 != 0 {
		c = l
		goto h
	}
	if l != 0 {
		c = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 89434
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, x+88888, b+32)
	a = m.M
	goto b
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto q
c:
	cJ = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < bv {
		goto S
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = bv + 1
S:
	cL = m.G5
	J = c
	K = cL
	goto N
M:
	bN = m.G11
	if e == bN {
		goto s
	}
	bO = m.G12
	if e == bO {
		goto s
	}
	bP = m.G5
	if e != bP {
		goto T
	}
s:
	bQ = m.G11
	ae = base.B2i32(e == bQ)
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ae != 0 {
		goto c
	}
	bR = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[127])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ai == 0 {
		goto V
	}
	bT = m.G11
	bU = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, bT)
	a = m.M
	aj = bU
W:
	if 0 <= aj {
		goto X
	}
	d = 527
	goto a
u:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if bk == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
Y:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, cI, b+56, int32(-2147483647), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if I != 0 {
		goto Z
	}
	d = 532
	goto a
x:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	goto a
f:
	if o == 0 {
		d = n
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		d = n
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		d = n
		goto a
	}
	bi = n
	bj = o
	goto x
T:
	ad = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto U
	}
	n = 526
	o = e
	goto f
V:
	bV = m.G11
	bW = m.Env.PyObject_SetAttr(m, c, ah, bV)
	a = m.M
	aj = bW
	goto W
X:
	bX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[128])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if al == 0 {
		goto aa
	}
	bZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	f = bZ
ab:
	if f == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
ac:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto i
	}
	O = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		aq = O
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap
ad:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if B == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[131])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if av == 0 {
		goto ae
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	g = b5
af:
	aw = 531
	if g == 0 {
		d = aw
		goto a
	}
	b7 = m.G11
	if g == b7 {
		goto A
	}
	b8 = m.G12
	if g == b8 {
		goto A
	}
	b9 = m.G5
	if g != b9 {
		goto ag
	}
A:
	ca = m.G11
	ba = base.B2i32(g == ca)
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if ba == 0 {
		goto c
	}
	cz = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[132])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if be == 0 {
		goto ai
	}
	cB = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	j = cB
aj:
	if j == 0 {
		d = aw
		goto a
	}
	cD = m.G11
	if j == cD {
		goto C
	}
	cE = m.G12
	if j == cE {
		goto C
	}
	cF = m.G5
	if j != cF {
		goto ak
	}
C:
	cG = m.G11
	bk = base.B2i32(j == cG)
	goto u
aa:
	b0 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	f = b0
	goto ab
y:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(p)+92))
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = P
	if k == P {
		goto al
	}
	cb = m.G5
	if k != cb {
		goto am
	}
al:
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = 0
	q = aD
	r = aD
	S = P
an:
	Fn7500(m, p, b+76, b+72, b+68)
	a = m.M
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[131])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto ao
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	h = ce
ap:
	C = 531
	if h != 0 {
		goto aq
	}
	u = C
	v = 0
g:
	Fn7501(m, p, r, S, q)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7474(m, cu)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	cv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7474(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7474(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	n = u
	o = v
	goto f
ae:
	b6 = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	g = b6
	goto af
ag:
	ax = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ax {
		ba = ax
		goto ah
	}
	n = 531
	o = g
	goto f
am:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
ar:
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t != 0 {
		goto as
	}
	R = 0
D:
	q = R
	r = Q
	S = k
	goto an
as:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		R = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	R = t
	goto D
ao:
	cf = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	h = cf
	goto ap
d:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = S
	if E == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cx == s {
		goto E
	}
	cy = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
E:
	H = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = G
	if H == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if F == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	a6 = 529
	if s == 0 {
		d = a6
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		d = a6
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	a9 = 529
	if a8 != 0 {
		d = a9
		goto a
	}
	bi = a9
	bj = s
	goto x
at:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
aq:
	cg = m.G11
	if h == cg {
		goto F
	}
	ch = m.G12
	if h == ch {
		goto F
	}
	ci = m.G5
	if h != ci {
		goto au
	}
F:
	cj = m.G11
	aH = base.B2i32(h == cj)
av:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if aH == 0 {
		goto d
	}
	ck = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[132])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aL == 0 {
		goto aw
	}
	cm = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	i = cm
ax:
	if i != 0 {
		goto ay
	}
	u = C
	v = 0
	goto g
au:
	aG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aG < 0 {
		u = C
		v = h
		goto g
	}
	aH = aG
	goto av
aw:
	cn = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	i = cn
	goto ax
ay:
	co = m.G11
	if i == co {
		goto H
	}
	cp = m.G12
	if i == cp {
		goto H
	}
	cq = m.G5
	if i != cq {
		goto az
	}
H:
	cr = m.G11
	aN = base.B2i32(i == cr)
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto I
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if aN == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
aB:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ct, b+56, int32(-2147483647), T)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto J
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if D != 0 {
		goto at
	}
	u = 532
	v = T
	goto g
az:
	aM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM < 0 {
		u = C
		v = i
		goto g
	}
	aN = aM
	goto aA
ai:
	cC = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	j = cC
	goto aj
ak:
	bf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bf {
		bk = bf
		goto u
	}
	n = 531
	o = j
	goto f
Z:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
}
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bS, b, au, aa, ab, av, ac, aw, ad, ax, ae, bT, bU, ay, bV int32
	var H, az, af, aA, bW, I, aB, ag, bX, J, bY, bZ, b0, K, aC, aD int32
	var L, aE, aF, N, aG, ah, ai, aj, aH, b1, O, aI, ak, b2, P, aJ int32
	var c, d, j, aK, aL, b3, b4, aM, b5, al, b6, x, aN, r, b7, aO int32
	var aP, aQ, b8, b9, ca, Q, aR, aS, R, aT, aU, aV, aW, cb, cc, cd int32
	var aX, ce, cf, aY, cg, aZ, ch, a0, ci, cj, y, a1, a2, a3, ck, cl int32
	var am, a4, cm, cn, S, co, a5, cp, a6, cq, e, cr, cs, an, a7, ct int32
	var cu, T, cv, a8, cw, a9, cx, f, ba, cy, ao, cz, z, bb, bc, cA int32
	var cB, cC, bd, l, cD, cE, ap, aq, be, bf, bg, bh, A, s, bi, bj int32
	var o, bk, bl, bm, bn, U, cF, cG, V, W, bo, bp, n, cH, cI, ar int32
	var as, bq, br, bs, bt, B, bu, t, bv, k, bw, bx, by, bz, bA, bB int32
	var cJ, cK, bC, bD, at, bE, bF, bG, g, h, i, bH, C, D, E, u int32
	var v, w, bI, bJ, p, q, bK, bL, X, bM, bN, Y, bO, bP, Z, bQ int32
	var bR, F int32
	var cL, cM int64
	_, _, _ = b0, b7, ca
	G = 0
	bS = m.G0
	b = bS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == G {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 42583
	b7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	aO = r + 4318
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto L
	}
	aP = 3
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto N
	}
	aQ = r + 18628
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, r+88888, b)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	aV = m.G1
	Fn8555(m, aV+42570, 836, aV+2168)
	a = m.M
	F = 0
c:
	m.G0 = b + 96
	return F
d:
	if q == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		F = p
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bQ {
		F = p
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bR
	if bR != 0 {
		F = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = p
	goto c
e:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		p = u
		q = w
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		p = u
		q = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = u
	q = w
	goto d
f:
	if D == 0 {
		p = C
		q = E
		goto d
	}
	u = C
	v = D
	w = E
	goto e
a:
	bH = m.G1
	Fn8555(m, bH+42570, g, bH+2168)
	a = m.M
	C = 0
	D = h
	E = i
	goto f
n:
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = m.G28
	if cH == cI {
		goto P
	}
	B = n
	bu = b + 84
	t = 0
	bv = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	k = Fn8545(m, B, bu, bv)
	a = m.M
	if t == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bA = 847
	if k == 0 {
		g = bA
		h = c
		i = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bC = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483645), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto p
	}
	at = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		bF = at
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE
S:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if bC != 0 {
		u = bC
		v = c
		w = d
		goto e
	}
	g = bA
	h = c
	i = d
	goto a
T:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[137])))
	aY = m.Env.PySequence_Contains(m, j, cf)
	a = m.M
	if 0 <= aY {
		goto U
	}
	g = 848
	h = c
	i = d
	goto a
V:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto y
	}
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aW, cc)
	a = m.M
	if cd != 0 {
		goto W
	}
	g = 847
	h = c
	i = d
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
X:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if b4&8 == 0 {
		goto T
	}
	aM = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[138])))
	al = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[142])))
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, al, b6)
	a = m.M
	if x == 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		n = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN + 1
	n = x
	goto n
t:
	switch l2 + -1 {
	case 0:
		ah = 0
		ai = G
		goto z
	case 1:
		aF = G
		goto A
	case 2:
		goto Z
	default:
		goto I
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
u:
	ae = 0
	bT = m.G1
	bU = Fn8685(m, l3, l1+l2<<2, b+80, ae, b+64, l2, aa, bT+42583, ae)
	a = m.M
	if bU < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay != 0 {
		af = ay
		goto aa
	}
	bV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[135])))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	af = H
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		ag = aA
		goto ac
	}
	bW = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[136])))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ag = I
ac:
	if l2 != 0 {
		c = af
		d = ag
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bX != 0 {
		c = af
		d = ag
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 42583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 89434
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, J+88888, b+32)
	a = m.M
	goto h
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto u
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto v
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto w
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if ah != 0 {
		ak = ah
		goto ai
	}
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[135])))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	ak = O
ai:
	if ai != 0 {
		c = ak
		d = ai
		goto g
	}
	b2 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[136])))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	c = ak
	d = P
	goto g
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	ah = N
	ai = aF
	goto z
Z:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aF = L
	goto A
J:
	aO = r + 5029
	goto K
L:
	aP = 1
	goto M
N:
	aQ = r + 89434
	goto O
y:
	aX = Fn8562(m, al)
	a = m.M
	if aX != 0 {
		n = aX
		goto n
	}
	g = 847
	h = c
	i = d
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
U:
	if aY != 0 {
		goto an
	}
	cg = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[143])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a0 == 0 {
		goto ao
	}
	ci = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	y = ci
ap:
	if y != 0 {
		goto aq
	}
	g = 850
	h = c
	i = d
	goto a
an:
	ck = m.G5
	if c != ck {
		e = c
		goto q
	}
	cl = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[135])))
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a4 {
		S = am
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a4 + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[135])))
	S = cn
ar:
	co = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < a5 {
		e = S
		goto q
	}
	cp = m.G5
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = a6
	if a6 != 0 {
		e = S
		goto q
	}
	cq = m.G5
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	e = S
q:
	cr = m.G5
	if d != cr {
		f = d
		goto r
	}
	cs = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[136])))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		T = an
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[136])))
	T = cu
as:
	cv = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < a8 {
		f = T
		goto r
	}
	cw = m.G5
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = a9
	if a9 != 0 {
		f = T
		goto r
	}
	cx = m.G5
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	f = T
r:
	ba = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[138])))
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[139])))
	cz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ao, cz)
	a = m.M
	if z == 0 {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		l = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
	l = z
B:
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cE = m.G28
	if cD == cE {
		goto au
	}
	A = l
	s = 0
	bi = b + 80 | 4
	bj = -2147483645
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	o = Fn8545(m, A, bi, bj)
	a = m.M
	if s == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	U = 856
	if o == 0 {
		g = U
		h = e
		i = f
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[140])))
	V = m.Env.PyUnicode_Join(m, cG, o)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if V == 0 {
		goto aw
	}
	if 1073741823 < W {
		C = V
		D = e
		E = f
		goto f
	}
	bo = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		C = V
		D = e
		E = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	C = V
	D = e
	E = f
	goto f
ao:
	cj = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	y = cj
	goto ap
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		u = j
		v = c
		w = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
	u = j
	v = c
	w = d
	goto e
at:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, bc, cB)
	a = m.M
	if cC != 0 {
		goto ax
	}
	g = 856
	h = e
	i = f
	goto a
E:
	bd = Fn8562(m, ao)
	a = m.M
	if bd != 0 {
		l = bd
		goto B
	}
	g = 856
	h = e
	i = f
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
au:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = be + 1
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	A = ap
	s = aq
	bi = b + 80
	bj = 4
	goto av
aw:
	if 1073741823 < W {
		g = U
		h = e
		i = f
		goto a
	}
	bp = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		g = U
		h = e
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = U
	h = e
	i = f
	goto a
P:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bq + 1
aA:
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	B = ar
	bu = b + 80
	t = as
	bv = 2
	goto Q
}
func Fn9449(m *base.Module) int32 {
	a := m.M
	var bn, b, x, bo, y, z, A, bp, B, g, bq, C, h, br, bs, D int32
	var i, bt, bu, bv, E, F, bw, G, H, e, bx, I, j, J, K, by int32
	var L, N, O, bz, P, Q, R, bA, S, T, U, bB, V, W, X, bC int32
	var Y, k, bD, bE, bF, Z, d, bG, bH, bI, bJ, aa, ab, ac, bK, ad int32
	var ae, af, bL, ag, ah, ai, bM, aj, l, bN, bO, bP, ak, al, bQ, am int32
	var n, bR, bS, bT, an, o, bU, bV, bW, ao, ap, bX, aq, ar, bY, as int32
	var at, bZ, au, av, b0, aw, ax, b1, ay, az, b2, aA, aB, b3, aC, aD int32
	var b4, aE, aF, b5, aG, aH, b6, aI, f, b7, b8, b9, aJ, p, ca, cb int32
	var cc, aK, aL, cd, aM, aN, ce, aO, aP, aQ, cf, aR, aS, cg, aT, q int32
	var ch, ci, aU, r, cj, ck, aV, s, cl, cm, aW, t, cn, co, aX, aY int32
	var aZ, u, cp, cq, a0, v, cr, cs, a1, a2, ct, a3, cu, cv, a4, a5 int32
	var cw, a6, c, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, a7, w, cQ, cR, a8, a9, cS, ba, bb, bc int32
	var cT, bd, cU, be, cV, cW, bf, bg, bh, bi, cX, bj, cY, bk, cZ, bl int32
	var bm int32
	var c0, c1, c2, c3, c4 int64
	bn = m.G0
	b = bn - 96
	m.G0 = b
	x = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, bo, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	C = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	bv = m.G5
	E = m.Env.PySlice_New(m, bt, bu, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	G = m.G5
	H = m.Env.PySlice_New(m, bw, G, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[156]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	J = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[160])))
	L = m.G5
	N = m.Env.PySlice_New(m, L, by, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[160])))
	P = m.G5
	Q = m.Env.PySlice_New(m, bz, P, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[162]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[163])))
	S = m.G5
	T = m.Env.PySlice_New(m, S, bA, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[163])))
	V = m.G5
	W = m.Env.PySlice_New(m, bB, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[165]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[167]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	bF = m.G5
	Z = m.Env.PySlice_New(m, bD, bE, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169]))) = Z
	if Z == 0 {
		goto a
	}
	d = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[158])))
	ad = m.G5
	ae = m.Env.PySlice_New(m, bK, ad, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[176]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[168])))
	ag = m.G5
	ah = m.Env.PySlice_New(m, ag, bL, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[177]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[179]))) = aj
	if aj == 0 {
		goto a
	}
	l = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	bP = m.G5
	ak = m.Env.PySlice_New(m, bN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	am = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[182]))) = am
	if am == 0 {
		goto a
	}
	n = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	bT = m.G5
	an = m.Env.PySlice_New(m, bR, bS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = an
	if an == 0 {
		goto a
	}
	o = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	bW = m.G5
	ao = m.Env.PySlice_New(m, bU, bV, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186]))) = ao
	if ao == 0 {
		goto a
	}
	ap = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	aq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[188]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	as = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[190]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[192]))) = au
	if au == 0 {
		goto a
	}
	av = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[194]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[196]))) = ay
	if ay == 0 {
		goto a
	}
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	aA = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[198]))) = aA
	if aA == 0 {
		goto a
	}
	aB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	aC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[200]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[202]))) = aE
	if aE == 0 {
		goto a
	}
	aF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[204]))) = aG
	if aG == 0 {
		goto a
	}
	aH = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	aI = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[205]))) = aI
	if aI == 0 {
		goto a
	}
	f = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	aJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))) = aJ
	if aJ == 0 {
		goto a
	}
	p = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	cc = m.G5
	aK = m.Env.PySlice_New(m, ca, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210]))) = aK
	if aK == 0 {
		goto a
	}
	aL = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	aM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[212]))) = aM
	if aM == 0 {
		goto a
	}
	aN = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[209])))
	aO = m.G5
	aP = m.Env.PySlice_New(m, ce, aO, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[213]))) = aP
	if aP == 0 {
		goto a
	}
	aQ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	aR = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[215]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[217]))) = aT
	if aT == 0 {
		goto a
	}
	q = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220]))) = aU
	if aU == 0 {
		goto a
	}
	r = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	aV = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223]))) = aV
	if aV == 0 {
		goto a
	}
	s = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	aW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[226]))) = aW
	if aW == 0 {
		goto a
	}
	t = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	aX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[229]))) = aX
	if aX == 0 {
		goto a
	}
	aY = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(c1, int64(32))
	aZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[231]))) = aZ
	if aZ == 0 {
		goto a
	}
	u = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	a0 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234]))) = a0
	if a0 == 0 {
		goto a
	}
	v = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	a1 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237]))) = a1
	if a1 == 0 {
		goto a
	}
	a2 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	a3 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[239]))) = a3
	if a3 == 0 {
		goto a
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	cv = m.G1
	a4 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[240]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cw
	a6 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[241]))) = a6
	if a6 == 0 {
		goto a
	}
	c = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c2
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cP
	a7 = m.Env.PyTuple_FromArray(m, b, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262]))) = a7
	if a7 == 0 {
		goto a
	}
	w = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	a8 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264]))) = a8
	if a8 == 0 {
		goto a
	}
	a9 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	ba = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[266]))) = ba
	if ba == 0 {
		goto a
	}
	bb = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	bc = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[268]))) = bc
	if bc == 0 {
		goto a
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	bd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	be = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[270]))) = be
	if be == 0 {
		goto a
	}
	cV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = m.G1
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[271]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	bh = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[273]))) = bh
	if bh == 0 {
		goto a
	}
	bi = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	bj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[275]))) = bj
	if bj == 0 {
		goto a
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	bk = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	bl = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[277]))) = bl
	if bl != 0 {
		bm = 0
		goto b
	}
a:
	bm = -1
b:
	m.G0 = b + 96
	return bm
}
func Fn9726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bP, c, bQ, W, X, au, bR, bS, o, J, bT, bU, bV, K, av int32
	var p, aw, L, ax, bW, ay, az, q, bX, N, bY, bZ, b0, aA, aB, Y int32
	var b1, aC, aD, aE, aF, aG, aH, b, b2, Z, aI, b3, b4, aJ, b5, aa int32
	var aK, b6, b7, aL, b8, ab, aM, b9, ca, aN, aO, cb, ac, cc, w, aP int32
	var cd, aQ, aR, ce, cf, cg, ad, ch, ae, x, aS, ci, cj, aT, ck, af int32
	var cl, y, aU, aV, cm, cn, co, aW, k, z, cp, cq, cr, ag, A, aX int32
	var O, ah, cs, ct, cu, aY, aZ, cv, cw, g, a0, a1, a2, a3, P, B int32
	var cx, cy, cz, a4, a5, a6, ai, Q, aj, a7, n, a8, a9, cA, cB, cC int32
	var ba, bb, bc, cD, ak, cE, C, bd, be, cF, cG, cH, bf, al, bg, D int32
	var cI, cJ, cK, cL, bh, am, E, cM, cN, cO, cP, bi, bj, cQ, cR, bk int32
	var bl, R, cS, bm, bn, h, an, i, l, cT, cU, bo, cV, ao, bp, ap int32
	var bq, aq, br, ar, bs, bt, cW, cX, cY, bu, bv, F, cZ, c0, c1, c2 int32
	var G, bw, S, r, bx, by, c3, T, bz, bA, s, t, u, bB, bC, as int32
	var bD, bE, bF, d, e, f, bG, v, j, H, bH, bI, bJ, bK, bL, bM int32
	var U, bN, bO, I int32
	var c4, V int64
	_, _, _ = bV, bX, b0
	at = 0
	bP = m.G0
	c = bP - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = at
	bQ = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = c4
	if l3 == at {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 26979
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N + 89434
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, N+88888, c)
	a = m.M
b:
	aH = m.G1
	Fn9467(m, aH+26971, 721, aH+2593)
	a = m.M
	I = 0
d:
	m.G0 = c + 80
	return I
g:
	if v == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if U == 0 {
		I = j
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		I = j
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		I = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = j
	goto d
a:
	bG = m.G1
	Fn9467(m, bG+26971, e, bG+2593)
	a = m.M
	v = d
	j = 0
	H = f
	goto g
r:
	b2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[279])))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		aJ = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[279])))
	aJ = b4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	b5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[280])))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		aL = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[280])))
	aL = b7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	b8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[281])))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		aN = ab
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[281])))
	aN = ca
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[282])))
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[283])))
	cc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ac, cc)
	a = m.M
	if w == 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if aP < 1073741824 {
		goto O
	}
	cd = m.G5
	if w == cd {
		goto j
	}
c:
	bc = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[282])))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[283])))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ak, cE)
	a = m.M
	if C == 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		al = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bd + 1
	al = C
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bg = 0
	D = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[284])))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[285])))
	cK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[282])))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[286])))
	bh = Fn9477(m, D+741936, bg, cI, b, cJ, cK, cL)
	a = m.M
	if bh != 0 {
		goto Q
	}
	d = bg
	e = 731
	f = b
	goto a
t:
	Y = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aC = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, L, Y)
	a = m.M
	if aC != 0 {
		b = aC
		goto r
	}
	aD = 721
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		d = Y
		e = aD
		f = aE
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	d = Y
	e = aD
	f = aG
	goto a
R:
	if o == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
k:
	aw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[287])))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[288])))
	if ax < 1 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bW != 32 {
		goto t
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[288]))) = az
	q = *(*int32)(unsafe.Add(a, uint32(ay+836212+az<<2)+uint32(_consts[289])))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(q))) = V
	bX = m.Env.PyObject_Init(m, q, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	b = q
	goto r
o:
	if l2 != 1 {
		goto J
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	p = K
	goto k
p:
	bR = m.G1
	bS = Fn9620(m, l3, l1+l2<<2, c+64, c+60, l2, W, bR+26979)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bS < 0 {
		goto R
	}
	if l2 != 0 {
		p = o
		goto k
	}
	if o != 0 {
		p = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J + 26979
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+88888, c+32)
	a = m.M
	goto b
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	goto p
u:
	d = 0
	e = 727
	f = b
	goto a
v:
	d = 0
	e = 728
	f = b
	goto a
w:
	d = 0
	e = 729
	f = b
	goto a
U:
	if 1073741823 < ai {
		d = B
		e = P
		f = b
		goto a
	}
	bF = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		d = B
		e = P
		f = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = B
	e = P
	f = b
	goto a
V:
	as = 728
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		d = z
		e = as
		f = b
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		d = z
		e = as
		f = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = z
	e = as
	f = b
	goto a
e:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		d = s
		e = u
		f = b
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		d = s
		e = u
		f = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = s
	e = u
	f = b
	goto a
j:
	aT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[282])))
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[290])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, af, cl)
	a = m.M
	if y == 0 {
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		k = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	k = y
x:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cq
	cr = m.G45
	ag = c + 68
	A = Fn9476(m, cr, ag, -2147483647)
	a = m.M
	if A == z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	aX = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[292])))
	ah = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[293])))
	if ah != cs {
		goto X
	}
	aY = 24
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(O+aY)))
	if aZ == 0 {
		goto y
	}
	cv = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, ag, -2147483646, 0)
	a = m.M
	g = cv
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	P = 728
	B = 0
	if g == B {
		d = B
		e = P
		f = b
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cy = m.G20
	if cx != cy {
		goto B
	}
	cz = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, g)
	a = m.M
	if cz == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 <= 1073741823 {
		goto aa
	}
	n = g
l:
	a8 = 0
	a9 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[282])))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[283])))
	cC = m.Env.PyDict_SetItem(m, cA, cB, n)
	a = m.M
	if a8 <= cC {
		goto ab
	}
	s = a8
	t = n
	u = 728
	goto e
C:
	if 1073741823 < ae {
		goto D
	}
	aS = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ci = m.G5
	if x == ci {
		goto j
	}
	goto c
N:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ac
	}
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aR, cf)
	a = m.M
	if cg == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ad = Fn9486(m, ac)
	a = m.M
	if ad == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ch
	x = ad
	goto C
O:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	ae = aQ
	x = w
	goto C
D:
	cj = m.G5
	if x != cj {
		goto c
	}
	goto j
W:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ad
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aV, cn)
	a = m.M
	if co == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aW = Fn9486(m, af)
	a = m.M
	if aW == 0 {
		goto v
	}
	k = aW
	goto x
y:
	cw = m.Env.PyObject_VectorcallDict(m, O, ag, int32(-2147483646), int32(0))
	a = m.M
	g = cw
	goto Z
X:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+85)))
	if ct&8 == 0 {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	aY = cu
	goto Y
E:
	if 1073741823 < aj {
		n = Q
		goto l
	}
	a7 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = Q
	goto l
B:
	a6 = m.Env.PySequence_List(m, g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 == 0 {
		goto U
	}
	Q = a6
	aj = ai
	goto E
aa:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	Q = g
	aj = a5
	goto E
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
P:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ae
	}
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, be, cG)
	a = m.M
	if cH == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	bf = Fn9486(m, ak)
	a = m.M
	if bf == 0 {
		goto w
	}
	al = bf
	goto s
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	am = 0
	E = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[294])))
	cN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[285])))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[282])))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[295])))
	bi = Fn9477(m, E+741952, am, cM, b, cN, cO, cP)
	a = m.M
	if bi == 0 {
		d = am
		e = 735
		f = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cQ = m.G20
	if bj == cQ {
		goto af
	}
	cR = m.G21
	if bj != cR {
		goto ag
	}
af:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		bl = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bk + 1
	bl = 0
ah:
	bn = bl
	h = p
	an = 0
ai:
	i = 0
	l = bn
m:
	if an != 0 {
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cT != cU {
		goto ak
	}
	if bo <= l {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cV+l<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bp < 1073741824 {
		aq = ao
		br = bp
		goto F
	}
	ar = ao
G:
	S = l + 1
	r = ar
al:
	if i == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = Fn9727(m, c3, r)
	a = m.M
	if T != 0 {
		goto am
	}
	s = r
	t = h
	u = 743
	goto e
an:
	s = 0
	t = R
	u = 742
	goto e
ag:
	R = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if R == 0 {
		d = am
		e = 742
		f = b
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	if bm == 0 {
		goto an
	}
	bn = -1
	h = R
	an = bm
	goto ai
f:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	F = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[296])))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[285])))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[282])))
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[297])))
	G = Fn9477(m, F+741968, 0, cZ, b, c0, c1, c2)
	a = m.M
	if G != 0 {
		goto ao
	}
	d = i
	e = 745
	f = b
	goto a
aj:
	bs = m.T0[an].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bs != 0 {
		S = l
		r = bs
		goto al
	}
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto f
	}
	cW = m.G37
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn9507(m, bt, cX)
	a = m.M
	if cY != 0 {
		goto ap
	}
	s = i
	t = h
	u = 742
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(aq))) = br + 1
	ar = aq
	goto G
ak:
	if bo <= l {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h+16+l<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		ar = ap
		goto G
	}
	aq = ap
	br = bq
	goto F
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		v = i
		j = G
		H = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
	v = i
	j = G
	H = b
	goto g
am:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		i = r
		l = S
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		i = r
		l = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = r
	l = S
	goto m
}
func Fn9759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, ao, bS, V, W, ap, X, aq, bT, bU, ar, bV, H, as, Y int32
	var bW, I, bX, bY, bZ, J, at, au, K, av, Z, aa, aw, b0, L, ax int32
	var w, b1, c, ay, b2, az, aA, q, b3, aB, aC, aD, b4, b5, b6, N int32
	var aE, aF, aG, b7, aH, b8, aI, b9, ca, d, ab, aJ, aK, cb, aL, cc int32
	var aM, cd, ce, r, aN, cf, cg, f, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var ch, ci, s, ac, aW, aX, aY, cj, ck, cl, cm, cn, co, cp, cq, aZ int32
	var ad, a0, a1, cr, t, a2, e, a3, a4, cs, ct, a5, cu, a6, cv, a7 int32
	var cw, cx, g, cy, a8, cz, a9, cA, cB, l, ba, ae, cC, bb, cD, x int32
	var cE, u, bc, bd, be, bf, bg, bh, cF, bi, cG, bj, cH, cI, bk, bl int32
	var cJ, cK, cL, cM, cN, y, z, v, A, bm, bn, B, bo, cO, af, cP int32
	var C, bp, bq, cQ, cR, cS, br, n, cT, bs, cU, bt, cV, cW, h, bu int32
	var bv, bw, cX, cY, ag, bx, by, ah, bz, bA, bB, D, E, F, bC, ai int32
	var aj, bD, ak, bE, bF, O, P, i, j, k, bG, al, am, an, Q, R int32
	var S, bH, bI, o, p, bJ, bK, T, bL, bM, U, bN, bO, G int32
	var cZ, c0, c1, bP, bQ int64
	var c2 float64
	_, _, _, _ = bZ, b3, b6, cN
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	cZ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	if l3 == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto i
	}
	if V == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 49035
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aB = q + 4318
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto M
	}
	aC = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto O
	}
	aD = q + 18628
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, q+88888, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	aG = m.G1
	Fn9467(m, aG+49016, 1055, aG+2593)
	a = m.M
	G = 0
d:
	m.G0 = b + 96
	return G
e:
	if o == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		G = p
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		G = p
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		G = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	G = p
	goto d
s:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		o = R
		p = S
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bI
	if bI != 0 {
		o = R
		p = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	o = R
	p = S
	goto e
t:
	if al == 0 {
		o = am
		p = an
		goto e
	}
	Q = al
	R = am
	S = an
	goto s
a:
	bG = m.G1
	Fn9467(m, bG+49016, k, bG+2593)
	a = m.M
	al = i
	am = j
	an = ay
	goto t
Q:
	if az != 0 {
		goto R
	}
	B = 0
S:
	bo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[282])))
	af = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[302])))
	cP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cO, af, cP)
	a = m.M
	if C == 0 {
		goto T
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		n = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bp + 1
	n = C
u:
	cT = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[303])))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bt == 0 {
		goto U
	}
	cV = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, bs)
	a = m.M
	h = cV
V:
	if h != 0 {
		goto W
	}
	D = B
	E = n
	F = 1069
m:
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		O = D
		P = F
		goto f
	}
	ai = D
	aj = E
	bD = bC
	ak = F
X:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bE
	bF = 0
	if bE != 0 {
		i = ai
		j = bF
		k = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	i = ai
	j = bF
	k = ak
	goto a
g:
	b1 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[151])))
	az = Fn9673(m, w, b2)
	a = m.M
	if ay <= az {
		goto Q
	}
	aA = 0
	i = aA
	j = aA
	k = 1061
	goto a
p:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto v
	case 1:
		goto Y
	default:
		goto J
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
q:
	bT = m.G1
	bU = Fn9620(m, l3, l1+l2<<2, b+80, b+72, l2, V, bT+49035)
	a = m.M
	if bU < 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		Y = ar
		goto Z
	}
	bV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[265])))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Y = H
Z:
	if l2 != 0 {
		w = Y
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bW != 0 {
		w = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 49035
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 89434
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, I+88888, b+48)
	a = m.M
	goto i
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	goto q
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if Z != 0 {
		w = Z
		goto g
	}
	b0 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[265])))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	w = L
	goto g
Y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	Z = K
	goto v
K:
	aB = q + 5029
	goto L
M:
	aC = 1
	goto N
O:
	aD = q + 89434
	goto P
f:
	i = O
	j = 0
	k = P
	goto a
w:
	O = B
	P = 1069
	goto f
R:
	b7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[300])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aI == 0 {
		goto ag
	}
	b9 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	d = b9
ah:
	ab = 1063
	aJ = 0
	if d != 0 {
		goto ai
	}
	i = 0
	j = aJ
	k = ab
	goto a
ag:
	ca = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	d = ca
	goto ah
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
aj:
	cb = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[301])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aM == 0 {
		goto ak
	}
	cd = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	r = cd
al:
	if r == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	aN = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cg, b+80, int32(-2147483645), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aU = 0
	if f != 0 {
		goto an
	}
	i = 0
	j = aU
	k = ab
	goto a
ak:
	ce = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	r = ce
	goto al
A:
	Q = e
	R = u
	S = u
	goto s
h:
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if z != 0 {
		D = y
		E = z
		F = A
		goto m
	}
	i = y
	j = aU
	k = A
	goto a
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[151])))
	a5 = Fn9666(m, e, ct)
	a = m.M
	if 0 <= a5 {
		goto ao
	}
	O = e
	P = 1064
	goto f
b:
	if t != 0 {
		e = t
		goto n
	}
	a2 = 0
	y = a2
	z = a2
	v = f
	A = 1063
	goto h
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aX != 0 {
		goto aq
	}
	a1 = a0
ar:
	cr = m.Env.PyLong_FromLong(m, a1+1)
	a = m.M
	t = cr
	goto b
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		i = 0
		j = aJ
		k = ab
		goto a
	}
	ad = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		goto as
	}
	ai = 0
	aj = d
	bD = ad
	ak = 1063
	goto X
an:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ch = m.G26
	ci = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[158])))
	if aV != ch {
		goto at
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac&1 == 0 {
		goto au
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		e = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
	e = s
	goto n
at:
	co = m.G27
	if aV != co {
		goto av
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cp = m.Env.PyFloat_FromDouble(m, base.F64_add(c2, float64(1)))
	a = m.M
	t = cp
	goto b
au:
	aX = ac & 2
	aY = int32(uint32(ac) >> 3)
	if aY == 1 {
		goto ap
	}
	if aY != 2 {
		goto aw
	}
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	bP = c0<<30 | c1
	if aX != 0 {
		goto ax
	}
	bQ = bP
ay:
	cj = m.Env.PyLong_FromLongLong(m, bQ+1)
	a = m.M
	t = cj
	goto b
aw:
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, f, s)
	a = m.M
	t = cn
	goto b
ax:
	bQ = 0 - bP
	goto ay
av:
	cq = m.Env.PyNumber_Add(m, f, s)
	a = m.M
	t = cq
	goto b
as:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = 0
	E = d
	F = 1063
	goto m
aq:
	a1 = 0 - a0
	goto ar
ao:
	if a5 == 0 {
		B = e
		goto S
	}
	cu = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[300])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if a7 == 0 {
		goto az
	}
	cw = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	g = cw
aA:
	if g != 0 {
		goto aB
	}
	O = e
	P = 1065
	goto f
az:
	cx = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	g = cx
	goto aA
aB:
	cy = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[301])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a9 == 0 {
		goto aC
	}
	cA = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	l = cA
aD:
	if l != 0 {
		goto aE
	}
	D = e
	E = g
	F = 1065
	goto m
aC:
	cB = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	l = cB
	goto aD
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if ae == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if cC == 0 {
		goto D
	}
	bb = 1065
	cD = m.G5
	x = m.Env.PySlice_New(m, l, e, cD)
	a = m.M
	if x == 0 {
		y = e
		z = g
		v = l
		A = bb
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, g, x)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if u == 0 {
		y = e
		z = g
		v = l
		A = bb
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	cF = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[301])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bj == 0 {
		goto aF
	}
	cH = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, e)
	a = m.M
	bk = cH
aG:
	if 0 <= bk {
		goto aH
	}
	i = e
	j = u
	k = 1066
	goto a
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = m.G1
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, cK+52105, b+32)
	a = m.M
	y = e
	z = g
	v = l
	A = 1065
	goto h
aF:
	cI = m.Env.PyObject_SetAttr(m, c, bi, e)
	a = m.M
	bk = cI
	goto aG
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bl + 1
	goto A
T:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aI
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bq, cR)
	a = m.M
	if cS == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	br = Fn9486(m, af)
	a = m.M
	if br == 0 {
		goto w
	}
	n = br
	goto u
U:
	cW = m.Env.PyObject_GetAttr(m, n, bs)
	a = m.M
	h = cW
	goto V
W:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bw + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	ag = 0
	bx = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483645), ag)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto o
	}
	ah = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		bA = ah
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz
aK:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if bx != 0 {
		al = B
		am = ag
		an = bx
		goto t
	}
	i = B
	j = ag
	k = 1069
	goto a
}
func Fn9777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bJ, b, bK, Q, R, ae, bL, bM, l, v, bN, bO, bP, w, af int32
	var c, bQ, ag, bR, ah, bS, x, bT, bU, bV, ai, aj, bW, d, ak, bX int32
	var bY, bZ, b0, al, am, an, ao, b1, ap, b2, aq, b3, b4, e, ar, as int32
	var S, b5, b6, y, at, T, au, av, aw, ax, ay, n, b7, b8, b9, az int32
	var aA, aB, z, U, ca, cb, cc, aC, aD, cd, ce, f, aE, aF, aG, aH int32
	var aI, cf, cg, A, aJ, V, aK, aL, aM, aN, aO, ch, aP, ci, cj, aQ int32
	var p, q, r, B, aR, aS, aT, i, W, ck, aU, aV, X, aW, t, aX int32
	var Y, aY, j, k, Z, o, cl, cm, cn, aZ, a0, a1, C, aa, co, cp int32
	var cq, a2, a3, cr, cs, g, a4, a5, a6, a7, ct, cu, D, a8, ab, a9 int32
	var ba, bb, bc, bd, be, E, bf, bg, bh, bi, bj, bk, s, F, G, cv int32
	var cw, H, bl, bm, bn, bo, bp, bq, br, I, bs, bt, bu, bv, bw, bx int32
	var J, by, bz, K, bA, bB, L, N, bC, bD, h, bE, ac, bF, O, P int32
	var bG, bH, bI, u int32
	var cx int64
	_, _, _ = bP, bV, cw
	ad = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bK = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == ad {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, x+88888, b)
	a = m.M
b:
	bI = m.G1
	Fn9467(m, bI+45741, 1239, bI+2593)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
x:
	ak = 1241
	if d == 0 {
		aQ = ak
		goto y
	}
	bX = m.G11
	if d == bX {
		goto z
	}
	bY = m.G12
	if d == bY {
		goto z
	}
	bZ = m.G5
	if d != bZ {
		goto M
	}
z:
	b0 = m.G11
	am = base.B2i32(d == b0)
N:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto A
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if am == 0 {
		goto d
	}
	b1 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[309])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aq == 0 {
		goto O
	}
	b3 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	e = b3
P:
	ar = 1242
	if e == 0 {
		aQ = ar
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
Q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = m.Env.PyObject_VectorcallMethod(m, b6, b+56, int32(-2147483647), S)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto e
	}
	T = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		av = T
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto e
	}
	av = au
R:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if y == 0 {
		p = S
		q = ar
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto S
	}
	b7 = m.G1
	b8 = m.G6
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+36336)
	a = m.M
	h = 1244
a:
	bE = m.G1
	Fn9467(m, bE+45741, h, bE+2593)
	a = m.M
	ac = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bF == ac {
		u = ac
		goto c
	}
	O = ac
	P = bF
T:
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		u = O
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		u = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	u = O
	goto c
U:
	bW = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bW
	goto x
V:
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
	bQ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[308])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ah == 0 {
		goto U
	}
	bS = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bS
	goto x
v:
	if l2 != 1 {
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto g
w:
	bL = m.G1
	bM = Fn9620(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bL+46041)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < 0 {
		goto V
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 89434
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, v+88888, b+32)
	a = m.M
	goto b
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto w
f:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	if p == B {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(r)+92))
	i = *(*int32)(unsafe.Add(a, uint32(aT)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = W
	if i == W {
		goto Y
	}
	ck = m.G5
	if i != ck {
		goto Z
	}
Y:
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aY = 0
	j = aY
	k = aY
	Z = W
aa:
	Fn9468(m, r, b+76, b+72, b+68)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto ab
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+36336)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(r)+92))
	I = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Z
	if I == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = 1244
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		h = L
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		h = L
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		h = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = L
	goto a
y:
	p = 0
	q = aQ
	goto f
M:
	al = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if al < 0 {
		p = d
		q = ak
		goto f
	}
	am = al
	goto N
O:
	b4 = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	e = b4
	goto P
S:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = b + 60
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[311])))
	U = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[293])))
	if U != ca {
		goto ad
	}
	aC = 24
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(z+aC)))
	if aD == 0 {
		goto C
	}
	cd = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aA, -2147483646, 0)
	a = m.M
	f = cd
af:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	aG = 1244
	if f == 0 {
		h = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
ag:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = m.Env.PyObject_VectorcallMethod(m, cg, b+56, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto o
	}
	V = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		aL = V
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK
ah:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if A == 0 {
		h = aG
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ch = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aP {
		goto ai
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aP + 1
ai:
	cj = m.G5
	O = cj
	P = c
	goto T
C:
	ce = m.Env.PyObject_VectorcallDict(m, z, aA, int32(-2147483646), int32(0))
	a = m.M
	f = ce
	goto af
ad:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if cb&8 == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aC = cc
	goto ae
Z:
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
aj:
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t != 0 {
		goto ak
	}
	Y = 0
F:
	j = Y
	k = X
	Z = i
	goto aa
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		Y = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
	Y = t
	goto F
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a0 = b + 60
	a1 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[311])))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+4))
	co = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[293])))
	if aa != co {
		goto am
	}
	a2 = 24
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(C+a2)))
	if a3 == 0 {
		goto G
	}
	cr = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, a0, -2147483646, 0)
	a = m.M
	g = cr
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if g == 0 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
ap:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	D = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto p
	}
	ab = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		ba = ab
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9
aq:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if D == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(r)+92))
	E = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Z
	if E == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cv == s {
		goto J
	}
	cw = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
J:
	H = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if H == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if s == 0 {
		h = q
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		h = q
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = q
	goto a
G:
	cs = m.Env.PyObject_VectorcallDict(m, C, a0, int32(-2147483646), int32(0))
	a = m.M
	g = cs
	goto ao
am:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if cp&8 == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	a2 = cq
	goto an
}
func Fn9972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bQ, b, bR, V, W, am, X, bS, bT, j, L, bU, bV, bW, N int32
	var an, O, ao, bX, Y, bY, w, ap, P, bZ, b0, b1, aq, ar, as, b2 int32
	var b3, b4, at, e, b5, au, b6, av, b7, b8, c, aw, ax, ay, az, aA int32
	var b9, Z, ca, x, aB, aC, cb, cc, cd, aD, p, aE, aF, Q, aa, ce int32
	var cf, cg, aG, aH, ch, ci, q, aI, aJ, cj, ck, f, aK, aL, aM, aN int32
	var aO, aP, aQ, R, aR, cl, aS, aT, k, cm, cn, aU, aV, aW, aX, aY int32
	var ab, aZ, a0, a1, a2, a3, l, a4, co, y, cp, cq, cr, cs, ct, g int32
	var a5, a6, a7, cu, ac, cv, z, a8, A, S, a9, ad, ba, bb, bc, cw int32
	var cx, cy, bd, d, be, cz, ae, cA, B, bf, bg, cB, cC, cD, bh, h int32
	var cE, cF, af, ag, bi, bj, bk, bl, C, r, bm, bn, D, bo, bp, bq int32
	var br, cG, cH, ah, ai, bs, bt, bu, bv, bw, E, s, bx, by, bz, bA int32
	var bB, bC, bD, bE, t, u, bF, T, v, F, G, bG, bH, bI, aj, H int32
	var I, J, bJ, bK, n, o, bL, bM, i, U, bN, bO, bP, K int32
	var cI, ak int64
	_, _, _ = bW, b1, cm
	al = 0
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bR = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == al {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 12410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, P+88888, b)
	a = m.M
a:
	bP = m.G1
	Fn9872(m, bP+12383, 112, bP+2403)
	a = m.M
	K = 0
d:
	m.G0 = b + 80
	return K
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		K = i
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		K = i
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		K = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = i
	goto d
e:
	if o == 0 {
		i = n
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		i = n
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		i = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = n
	goto c
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		n = H
		o = I
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		n = H
		o = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = H
	o = I
	goto e
f:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bI = m.G1
	Fn9872(m, bI+12383, T, bI+2403)
	a = m.M
	aj = 0
	if G == aj {
		n = aj
		o = F
		goto e
	}
	H = aj
	I = F
	J = G
	goto g
b:
	bF = m.G1
	Fn9872(m, bF+12383, t, bF+2403)
	a = m.M
	H = 0
	I = u
	J = f
	goto g
h:
	be = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[313])))
	ae = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[317])))
	cA = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ae, cA)
	a = m.M
	if B == 0 {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		h = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf + 1
	h = B
t:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cF = m.G28
	if cE == cF {
		goto P
	}
	C = h
	r = 0
	bm = b + 68
	bn = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	D = Fn9866(m, C, bm, bn)
	a = m.M
	if r == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if D != 0 {
		goto R
	}
	T = 116
	v = d
	F = g
	G = f
	goto f
S:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto v
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bc, cx)
	a = m.M
	if cy != 0 {
		goto T
	}
	t = 116
	u = g
	goto b
j:
	S = 115
	a9 = m.G1
	Fn9872(m, a9+20576, S, a9+2403)
	a = m.M
	ad = 0
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		t = S
		u = ad
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		t = S
		u = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = S
	u = ad
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 + 1
U:
	co = m.G2
	y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[318])))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[321])))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[322])))
	g = Fn9963(m, cp, co+5436, cq, l, cr, cs, ct)
	a = m.M
	if g == 0 {
		A = l
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a7 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[313])))
	ac = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[323])))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ac, cv)
	a = m.M
	if z == 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		d = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a8 + 1
	d = z
	goto h
y:
	i = 0
	goto c
k:
	a3 = m.G1
	Fn9872(m, a3+12383, 114, a3+2403)
	a = m.M
	goto y
l:
	b5 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[315])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if av == 0 {
		goto V
	}
	b7 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	c = b7
W:
	if c != 0 {
		goto X
	}
	aw = 0
	T = 114
	v = e
	F = aw
	G = aw
	goto f
Y:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Z
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, as, b3)
	a = m.M
	if b4 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	at = Fn9879(m, Y)
	a = m.M
	if at == 0 {
		goto k
	}
	e = at
	goto l
aa:
	if j == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
m:
	ao = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[313])))
	Y = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[314])))
	bY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bX, Y, bY)
	a = m.M
	if w == 0 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		e = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + 1
	e = w
	goto l
q:
	if l2 != 1 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = N
	goto m
r:
	X = 0
	bS = m.G1
	bT = Fn9955(m, l3, l1+l2<<2, b+64, X, b+60, l2, V, bS+12410, X)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT < X {
		goto aa
	}
	if l2 != 0 {
		O = j
		goto m
	}
	if j != 0 {
		O = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 12410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, L+88888, b+32)
	a = m.M
	goto a
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto r
V:
	b8 = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	c = b8
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ad:
	aA = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[313])))
	Z = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[316])))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b9, Z, ca)
	a = m.M
	if x == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		p = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
	p = x
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aE = b + 68
	aF = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[324])))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[325])))
	if aa != ce {
		goto af
	}
	aG = 24
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(Q+aG)))
	if aH == 0 {
		goto B
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, aE, -2147483646, 0)
	a = m.M
	q = ch
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if f == 0 {
		goto k
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[327])))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[328])))
	if aR < 1 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cl != 28 {
		goto G
	}
	aS = m.G1
	aT = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[328]))) = aT
	k = *(*int32)(unsafe.Add(a, uint32(aS+841764+aT<<2)+1520))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(k))) = ak
	cm = m.Env.PyObject_Init(m, k, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	l = k
	goto w
n:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto o
	}
	ab = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		a0 = ab
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ
ai:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a2 = m.G1
	Fn9872(m, a2+12383, 114, a2+2403)
	a = m.M
	goto y
ae:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto aj
	}
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aC, cc)
	a = m.M
	if cd == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aD = Fn9879(m, Z)
	a = m.M
	if aD == 0 {
		goto n
	}
	p = aD
	goto A
B:
	ci = m.Env.PyObject_VectorcallDict(m, Q, aE, int32(-2147483646), int32(0))
	a = m.M
	q = ci
	goto ah
af:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if cf&8 == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aG = cg
	goto ag
G:
	cn = *(*int32)(unsafe.Add(a, uint32(R)+152))
	aU = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if aU != 0 {
		l = aU
		goto w
	}
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		A = aV
		goto j
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	A = aX
	goto j
v:
	bd = Fn9879(m, ac)
	a = m.M
	if bd != 0 {
		d = bd
		goto h
	}
	t = 116
	u = g
	goto b
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
O:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto H
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, bg, cC)
	a = m.M
	if cD != 0 {
		goto ak
	}
	T = 116
	v = d
	F = g
	G = f
	goto f
H:
	bh = Fn9879(m, ae)
	a = m.M
	if bh != 0 {
		h = bh
		goto t
	}
	T = 116
	v = d
	F = g
	G = f
	goto f
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
P:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bi {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi + 1
al:
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bj + 1
am:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	C = af
	r = ag
	bm = b + 64
	bn = 3
	goto Q
R:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = m.G28
	if cG == cH {
		goto an
	}
	bw = b + 68
	E = d
	s = 0
	bx = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	by = Fn9866(m, E, bw, bx)
	a = m.M
	if s == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if by != 0 {
		H = by
		I = g
		J = f
		goto g
	}
	t = 116
	u = g
	goto b
an:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bw = b + 64
	E = ah
	s = ai
	bx = 2
	goto ao
}
