//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p102"
	"unsafe"
)

func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bJ, b, bK, Q, R, af, bL, bM, r, C, bN, bO, bP, D, ag int32
	var c, bQ, ah, bR, ai, bS, E, bT, bU, bV, aj, ak, bW, f, al, am int32
	var an, bX, bY, F, ao, S, ap, aq, ar, as, at, au, av, bZ, b0, G int32
	var aw, ax, ay, az, aA, aB, b1, b2, d, aC, aD, b3, b4, b5, aE, b6 int32
	var aF, b7, b8, g, aG, b9, ca, cb, cc, aH, aI, aJ, aK, T, cd, ce int32
	var aL, U, cf, cg, e, aM, aN, ch, y, ci, cj, V, ck, cl, cm, aO int32
	var n, cn, co, cp, cq, cr, W, aP, aQ, cs, z, aR, aS, aT, X, ct int32
	var cu, l, aU, aV, aW, cv, cw, cx, cy, aX, aY, aZ, a0, cz, a1, cA int32
	var a2, cB, cC, h, cD, cE, cF, cG, a3, a4, a5, a6, H, Y, cH, cI int32
	var o, cJ, a7, cK, a8, cL, cM, p, I, a9, cN, cO, Z, aa, ba, bb int32
	var bc, bd, ab, be, A, bf, s, bg, bh, cP, bi, cQ, bj, cR, cS, i int32
	var bk, bl, cT, cU, J, bm, ac, bn, bo, bp, bq, br, t, bs, bt, bu int32
	var bv, u, v, bw, bx, by, bz, bA, K, j, k, bB, cV, ad, L, N int32
	var bC, w, x, bD, bE, O, bF, q, P, bG, bH, bI, B int32
	var cW int64
	_, _ = bP, bV
	ae = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bK = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == ae {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 64719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 106588
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+105968, b)
	a = m.M
b:
	bI = m.G1
	Fn1910(m, bI+64548, 184, bI+2217)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
q:
	al = 186
	if f == 0 {
		O = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto k
	}
	S = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		aq = S
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap
O:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if F == 0 {
		O = al
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
P:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if G != 0 {
		goto Q
	}
	O = 187
j:
	bF = m.G1
	Fn1910(m, bF+64548, O, bF+2217)
	a = m.M
	q = 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		B = q
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		B = q
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		B = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = q
	goto e
R:
	bW = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bW
	goto q
S:
	if r == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
l:
	bQ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ai == 0 {
		goto R
	}
	bS = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bS
	goto q
o:
	if l2 != 1 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto l
p:
	bL = m.G1
	bM = Fn1996(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bL+64719)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bM < 0 {
		goto S
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 64719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 106588
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+105968, b+32)
	a = m.M
	goto b
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto p
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
V:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		O = 188
		goto j
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[5])))
	if b4 == 0 {
		goto v
	}
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[6])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto W
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	g = b7
X:
	aG = 189
	if g == 0 {
		K = aG
		goto g
	}
	b9 = m.G26
	if g == b9 {
		goto w
	}
	ca = m.G14
	if g == ca {
		goto w
	}
	cb = m.G5
	if g != cb {
		goto Y
	}
w:
	cc = m.G26
	aI = base.B2i32(g == cc)
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aI == 0 {
		goto v
	}
	T = 0
	cd = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	Fn1944(m, ce, T, T)
	a = m.M
	j = T
	k = aG
a:
	bB = m.G1
	Fn1910(m, bB+64548, k, bB+2217)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = cV
	L = 0
	N = j
aa:
	if 1073741823 < ad {
		w = L
		x = N
		goto m
	}
	bC = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		w = L
		x = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = L
	x = N
m:
	if x == 0 {
		q = w
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		q = w
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		q = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = w
	goto f
g:
	j = 0
	k = K
	goto a
y:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	K = bA
	goto g
c:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		j = bw
		k = v
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		j = bw
		k = v
		goto a
	}
	bz = u
	bA = v
	goto y
v:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
ab:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483647), U)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e != 0 {
		goto ac
	}
	j = U
	k = 191
	goto a
W:
	b8 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	g = b8
	goto X
Y:
	aH = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto Z
	}
	u = g
	v = 189
	goto c
ac:
	ch = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[8])))
	ci = m.G5
	if y != ci {
		goto ad
	}
	cj = m.G5
	if e != cj {
		goto h
	}
	z = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if z != 0 {
		goto ae
	}
	t = 0
d:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs <= 1073741823 {
		goto af
	}
	w = d
	x = t
	goto m
ag:
	cs = m.Env.PyUnicode_Equal(m, e, y)
	a = m.M
	z = base.B2i32(cs != 0)
	goto i
h:
	aO = 191
	n = m.Env.PyObject_RichCompare(m, e, y, int32(2))
	a = m.M
	if n == 0 {
		u = e
		v = aO
		goto c
	}
	cn = m.G26
	if n == cn {
		goto B
	}
	co = m.G14
	if n == co {
		goto B
	}
	cp = m.G5
	if n != cp {
		goto ah
	}
B:
	cq = m.G26
	W = base.B2i32(n == cq)
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if W < 0 {
		u = e
		v = aO
		goto c
	}
	z = W
	goto i
ad:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G25
	if V == ck {
		goto h
	}
	cl = m.G27
	if V != cl {
		goto aj
	}
	if e != y {
		goto h
	}
	z = 1
	goto i
aj:
	cm = m.G33
	if V != cm {
		goto h
	}
	if e != y {
		goto ag
	}
	z = 1
	goto i
ah:
	cr = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	W = cr
	goto ai
ak:
	if 1073741823 < I {
		j = H
		k = Y
		goto a
	}
	bu = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	bv = 193
	if bu != 0 {
		j = H
		k = bv
		goto a
	}
	bz = o
	bA = bv
	goto y
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
al:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483647), X)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	aW = 192
	if l == 0 {
		j = X
		k = aW
		goto a
	}
	cv = m.G26
	if l == cv {
		goto E
	}
	cw = m.G14
	if l == cw {
		goto E
	}
	cx = m.G5
	if l != cx {
		goto am
	}
E:
	cy = m.G26
	aY = base.B2i32(l == cy)
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if aY == 0 {
		goto ao
	}
	t = 0
	goto d
am:
	aX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto an
	}
	u = l
	v = 192
	goto c
ao:
	cz = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[10])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if a2 == 0 {
		goto ap
	}
	cB = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	h = cB
aq:
	if h == 0 {
		K = aW
		goto g
	}
	cD = m.G26
	if h == cD {
		goto G
	}
	cE = m.G14
	if h == cE {
		goto G
	}
	cF = m.G5
	if h != cF {
		goto ar
	}
G:
	cG = m.G26
	a4 = base.B2i32(h == cG)
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if a4 == 0 {
		goto at
	}
	t = 0
	goto d
ap:
	cC = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	h = cC
	goto aq
ar:
	a3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto as
	}
	u = h
	v = 192
	goto c
at:
	H = 0
	Y = 193
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[11])))
	o = Fn1901(m, cI)
	a = m.M
	if o == H {
		j = H
		k = Y
		goto a
	}
	cJ = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[12])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a8 == 0 {
		goto au
	}
	cL = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, o, a7)
	a = m.M
	p = cL
av:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto ak
	}
	if 1073741823 < I {
		goto I
	}
	a9 = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cO = m.G32
	if cN == cO {
		goto aw
	}
	ab = 0
	be = b + 68
	A = p
	bf = -2147483648
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	s = Fn1902(m, A, be, bf)
	a = m.M
	Fn1889(m, ab)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if s == 0 {
		K = Y
		goto g
	}
	cP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[13])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bj == 0 {
		goto ay
	}
	cR = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	i = cR
az:
	bk = 194
	if i == 0 {
		j = s
		k = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	J = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto n
	}
	ac = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		bo = ac
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn
aB:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if J == 0 {
		j = s
		k = bk
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		t = s
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = s
	goto d
au:
	cM = m.Env.PyObject_GetAttr(m, o, a7)
	a = m.M
	p = cM
	goto av
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	ab = aa
	be = b + 64
	A = Z
	bf = 1
	goto ax
ay:
	cS = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	i = cS
	goto az
af:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	ad = bt
	L = d
	N = t
	goto aa
}
func Fn2434(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, d, bE, ac, bF, bG, bH, ad, ae, A, H, af, ag, ah, ai, aj int32
	var ak, I, bI, bJ, bK, bL, J, al, K, am, bM, an, L, bN, ao, bO int32
	var ap, aq, ar, as, N, at, au, O, B, P, Q, av, bP, aw, ax, C int32
	var bQ, D, bR, ay, az, aA, E, aB, o, p, bS, aC, bT, aD, bU, aE int32
	var R, bV, bW, bX, aF, u, bY, aG, S, bZ, aH, b0, aI, b1, aJ, v int32
	var aK, aL, aM, aN, b2, b3, T, b4, b5, b6, aO, aP, aQ, b7, b8, b9 int32
	var ca, U, cb, cc, cd, ce, V, cf, cg, aR, ch, ci, cj, ck, cl, cm int32
	var cn, co, k, cp, W, cq, cr, cs, q, aS, aT, ct, cu, cv, aU, aV int32
	var F, cw, cx, r, aW, cy, cz, cA, aX, aY, aZ, cB, cC, l, a0, cD int32
	var a1, s, cE, cF, cG, a2, a3, a4, a5, w, cH, cI, cJ, cK, n, cL int32
	var a6, a7, cM, cN, cO, a8, a9, x, cP, cQ, cR, cS, h, cT, cU, X int32
	var ba, bb, bc, cV, cW, cX, bd, be, y, cY, cZ, c0, c1, i, c2, c3 int32
	var Y, bf, bg, bh, c4, c5, c6, bi, bj, z, c7, c8, c9, da, j, db int32
	var dc, Z, bk, bl, bm, dd, de, df, bn, bo, t, bp, bq, dg, dh, di int32
	var br, bs, g, e, f, bt, bu, bv, bw, bx, b, c, dj, by, dk, dl int32
	var aa, bz, G, dm, bA, bB, dn, do, dp, dq, dr, ds, bC, ab int32
	_, _, _, _, _ = bM, cL, cT, c2, db
	bD = m.G0
	d = bD - 256
	m.G0 = d
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[15])))
	if ac == 0 {
		goto q
	}
	if ac != l0 {
		goto r
	}
	ab = 0
e:
	m.G0 = d + 256
	return ab
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
s:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15]))) = l0
	A = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[16]))) = A
	H = 0
	if A != 0 {
		goto t
	}
	b = H
	c = 1
a:
	dj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[15])))
	if by == 0 {
		goto u
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[16])))
	if b^1|base.B2i32(dl == 0) != 0 {
		G = by
		goto v
	}
	aa = m.G1
	Fn2447(m, aa+18651, c, aa+1298)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	if bz == 0 {
		goto c
	}
	G = bz
v:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[15]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[15])))
	if ds != 0 {
		goto w
	}
	bC = -1
x:
	ab = bC
	goto e
r:
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+100465)
	a = m.M
	ab = -1
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
y:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17]))) = ah
	if ah == 0 {
		b = H
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18]))) = aj
	if aj == 0 {
		b = H
		c = 1
		goto a
	}
	ak = 0
	I = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	bK = m.Env.PyObject_SetAttrString(m, bI, I+87779, bJ)
	a = m.M
	if !(ak <= bK) {
		b = ak
		c = 1
		goto a
	}
	bL = m.G7
	J = *(*int32)(unsafe.Add(a, uint32(bL)))
	if J&-65536 == 51314688 {
		goto z
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(J) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(J)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + 18656
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K + 57446
	am = d + 48
	bM = m.Env.PyOS_snprintf(m, am, int32(200), K+78798, d+al)
	a = m.M
	an = 1
	L = 0
	bN = m.Env.PyErr_WarnEx(m, L, am, an)
	a = m.M
	if bN < L {
		b = L
		c = an
		goto a
	}
z:
	ao = 0
	bO = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+106588, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	N = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+106588, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21]))) = au
	if au == N {
		b = N
		c = 1
		goto a
	}
	O = 0
	B = O
	P = O
	Q = O
A:
	av = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av+227056+B))))
	aw = bP & 31
	ax = 0
	C = m.Env.PyUnicode_DecodeUTF8(m, av+227312+P, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	if C == ax {
		D = C
		goto f
	}
	if uint32(Q) < 10 {
		D = C
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	D = bQ
f:
	if D != 0 {
		goto B
	}
	b = 0
	c = 1
	goto a
C:
	aA = m.G1
	E = aA + 227312 + ay
	aB = m.Env.PyBytes_FromStringAndSize(m, E, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22]))) = aB
	o = 0
	p = 1
	if aB == o {
		b = o
		c = p
		goto a
	}
	bS = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, E+2, int32(133))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[23]))) = aC
	if aC == 0 {
		b = o
		c = p
		goto a
	}
	bT = m.G1
	aD = m.Env.PyBytes_FromStringAndSize(m, E+135, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[24]))) = aD
	if aD == 0 {
		b = o
		c = p
		goto a
	}
	bU = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, E+140, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[25]))) = aE
	if aE == 0 {
		b = o
		c = p
		goto a
	}
	R = 148
D:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+923364+R)))
	bX = m.Env.PyObject_Hash(m, bW)
	a = m.M
	if bX == -1 {
		b = o
		c = p
		goto a
	}
	aF = R + 4
	if aF != 408 {
		R = aF
		goto D
	}
	u = 0
	bY = m.G1
	aG = m.Env.PyLong_FromLong(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[26]))) = aG
	if aG == u {
		b = u
		c = p
		goto a
	}
	S = 1
	bZ = m.G1
	aH = m.Env.PyLong_FromLong(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[27]))) = aH
	if aH == 0 {
		b = u
		c = S
		goto a
	}
	b0 = m.G1
	aI = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[28]))) = aI
	if aI == 0 {
		b = u
		c = S
		goto a
	}
	b1 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	aJ = 1
	v = m.Env.PyTuple_Pack(m, aJ, d)
	a = m.M
	if v == 0 {
		goto E
	}
	aK = m.G1
	aL = Fn2435(m, 0, aK+735520, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		T = aL
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[29])))
	T = b3
F:
	if T != 0 {
		aO = T
		goto g
	}
E:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto H
	}
	b = 1
	c = aJ
	goto a
B:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+923364+B+148))) = D
	ay = P + aw
	az = Q + 1
	if az != 61 {
		B = B + 4
		P = ay
		Q = az
		goto A
	}
	goto C
g:
	aP = m.G1
	aQ = Fn2435(m, aO, aP+735608, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[30]))) = aQ
	if aQ != 0 {
		goto I
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto b
	}
I:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		goto b
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[31])))
	if ca == 0 {
		goto J
	}
	U = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33])))
	ce = m.Env.PyObject_SetAttr(m, cb, cc, cd)
	a = m.M
	if ce < 0 {
		goto b
	}
J:
	V = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if V == 0 {
		goto b
	}
	cf = m.G1
	cg = m.Env.PyDict_GetItemString(m, V, cf+18656)
	a = m.M
	if cg != 0 {
		goto K
	}
	aR = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[15])))
	ci = m.Env.PyDict_SetItemString(m, V, aR+18656, ch)
	a = m.M
	if ci < 0 {
		goto b
	}
K:
	cj = Fn2436(m)
	a = m.M
	if cj < 0 {
		goto b
	}
	ck = Fn2437(m)
	a = m.M
	if ck < 0 {
		goto b
	}
	cl = Fn2438(m)
	a = m.M
	if cl < 0 {
		goto b
	}
	cm = Fn2439(m)
	a = m.M
	if cm < 0 {
		goto b
	}
	cn = Fn2440(m)
	a = m.M
	if cn < 0 {
		goto b
	}
	co = Fn2441(m)
	a = m.M
	if co < 0 {
		goto b
	}
	k = 1
	cp = Fn2442(m)
	a = m.M
	if 0 <= cp {
		goto L
	}
	b = k
	c = 1
	goto a
H:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	aO = b6
	goto g
b:
	bx = 1
	b = bx
	c = bx
	goto a
L:
	W = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cs
	q = Fn2443(m, d+48, 3)
	a = m.M
	if q == 0 {
		b = k
		c = 7
		goto a
	}
	aS = 0
	aT = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16])))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37])))
	cv = m.Env.PyDict_SetItem(m, ct, cu, q)
	a = m.M
	if aS <= cv {
		goto M
	}
	g = q
	e = 7
	f = aS
d:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		b = k
		c = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		b = k
		c = e
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		b = k
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	c = e
	goto a
M:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	F = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[38])))
	r = Fn2444(m, cx, F, F)
	a = m.M
	if r == 0 {
		b = k
		c = 14
		goto a
	}
	aW = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16])))
	cz = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	cA = m.Env.PyDict_SetItem(m, cy, cz, r)
	a = m.M
	if !(0 <= cA) {
		g = r
		e = 14
		f = F
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
	l = Fn2444(m, cC, d+48, 1)
	a = m.M
	if l == 0 {
		b = 1
		c = 15
		goto a
	}
	a0 = 15
	cD = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[39])))
	s = Fn2445(m, l, a1)
	a = m.M
	if s == 0 {
		g = l
		e = a0
		f = F
		goto d
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[16])))
	cG = m.Env.PyDict_SetItem(m, cF, a1, s)
	a = m.M
	if !(0 <= cG) {
		g = l
		e = a0
		f = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	w = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	n = Fn2446(m, w+735456, cH, cI, cJ, cK)
	a = m.M
	if n == 0 {
		b = 1
		c = 19
		goto a
	}
	cL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	a6 = 0
	a7 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[36])))
	cO = m.Env.PyDict_SetItem(m, cM, cN, n)
	a = m.M
	if !(a6 <= cO) {
		g = n
		e = 19
		f = a6
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	x = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	h = Fn2446(m, x+735472, cP, cQ, cR, cS)
	a = m.M
	if h == 0 {
		b = 1
		c = 32
		goto a
	}
	cT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	cU = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = X
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
N:
	bb = 0
	bc = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[16])))
	cW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[34])))
	cX = m.Env.PyDict_SetItem(m, cV, cW, h)
	a = m.M
	if !(bb <= cX) {
		g = h
		e = 32
		f = bb
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	y = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	i = Fn2446(m, y+735488, cY, cZ, c0, c1)
	a = m.M
	if i == 0 {
		b = 1
		c = 43
		goto a
	}
	c2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	c3 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = Y
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
O:
	bg = 0
	bh = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[16])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
	c6 = m.Env.PyDict_SetItem(m, c4, c5, i)
	a = m.M
	if !(bg <= c6) {
		g = i
		e = 43
		f = bg
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	z = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	da = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	j = Fn2446(m, z+735504, c7, c8, c9, da)
	a = m.M
	if j == 0 {
		b = 1
		c = 56
		goto a
	}
	db = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	dc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
P:
	bl = 0
	bm = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[16])))
	de = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[47])))
	df = m.Env.PyDict_SetItem(m, dd, de, j)
	a = m.M
	if !(bl <= df) {
		g = j
		e = 56
		f = bl
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto b
	}
	bp = 0
	bq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[16])))
	dh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[50])))
	di = m.Env.PyDict_SetItem(m, dg, dh, t)
	a = m.M
	if !(bp <= di) {
		g = t
		e = 1
		f = bp
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
u:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn != 0 {
		goto c
	}
	do = m.G1
	dp = m.G3
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+18651)
	a = m.M
	goto c
w:
	bC = 0
	goto x
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, bN, b, ae, Q, R, af, S, ag, T, ah, U, bO, bP, ai, bQ int32
	var aj, bR, ak, A, bS, V, bT, B, al, W, X, am, Y, an, bU, ao int32
	var bV, ap, t, bW, aq, ar, bX, bY, bZ, g, as, q, r, b0, Z, b1 int32
	var u, at, au, b2, b3, b4, av, e, b5, aw, b6, ax, b7, b8, f, b9 int32
	var ay, ca, az, cb, cc, h, cd, ce, C, n, aA, aB, aC, aD, cf, aE int32
	var aa, cg, aF, o, v, w, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, ch, ci, cj, ck, aT, aU, aV, aW, s, p, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, ab, cl, cm, D, a7, a8, a9, ba int32
	var i, bb, bc, cn, co, c, bd, be, E, bf, bg, bh, cp, cq, cr, cs int32
	var ct, bi, ac, ad, bj, bk, F, cu, cv, G, bl, bm, bn, bo, bp, cw int32
	var cx, bq, br, bs, bt, j, k, bu, x, y, bv, bw, bx, by, l, H int32
	var bz, bA, I, bB, bC, J, bD, bE, bF, K, cy, cz, cA, L, bG, bH int32
	var N, bI, bJ, O, bK, bL, bM, z int32
	var cB, cC int64
	_, _, _ = bW, bZ, cA
	P = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	if l3 == P {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto g
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29034
	bW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aq = t + 7696
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 2 {
		goto U
	}
	ar = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, t+105968, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bM = m.G1
	Fn2832(m, bM+64026, 41, bM+2281)
	a = m.M
	z = 0
d:
	m.G0 = b + 96
	return z
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 64411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29034
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, K+105968, b+32)
	a = m.M
	goto g
b:
	as = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	Z = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Z, b1)
	a = m.M
	if u == 0 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		e = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	e = u
x:
	b5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[55])))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ax == 0 {
		goto X
	}
	b7 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, r, aw)
	a = m.M
	f = b7
Y:
	if f != 0 {
		goto Z
	}
	s = e
	p = 0
j:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if f == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a3 = m.G1
	Fn2832(m, a3+64026, 49, a3+2281)
	a = m.M
aa:
	l = 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		z = l
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		z = l
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		z = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = l
	goto d
s:
	switch l2 + -2 {
	case 0:
		W = P
		goto z
	case 1:
		goto ab
	default:
		goto R
	}
t:
	U = 0
	bO = m.G1
	bP = Fn2879(m, l3, l1+l2<<2, b+64, U, b+80, l2, Q, bO+64411, U)
	a = m.M
	if bP < U {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai != 0 {
		A = ai
		goto ac
	}
	bQ = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aj {
		goto ad
	}
	bR = m.G14
	*(*int32)(unsafe.Add(a, uint32(bR))) = aj + 1
ad:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	A = ak
ac:
	if 1 < uint32(l2) {
		g = A
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bS == 0 {
		bF = l2
		goto w
	}
	V = l2 + 1
	if V == 2 {
		g = A
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+80+V<<2)))
	if bT == 0 {
		bF = V
		goto w
	}
	g = A
	goto b
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto u
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto v
z:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	if W != 0 {
		g = W
		goto b
	}
	bU = m.G14
	ao = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ao {
		goto aj
	}
	bV = m.G14
	*(*int32)(unsafe.Add(a, uint32(bV))) = ao + 1
aj:
	ap = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	g = ap
	goto b
ab:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	W = B
	goto z
S:
	aq = t + 8377
	goto T
U:
	ar = 2
	goto V
A:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if x == 0 {
		l = y
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		l = y
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		l = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = y
	goto e
a:
	bu = m.G1
	Fn2832(m, bu+64026, k, bu+2281)
	a = m.M
	x = j
	y = 0
	goto A
C:
	if a5 == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
al:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483647), ab)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if D != 0 {
		goto am
	}
	j = ab
	k = 51
	goto a
o:
	a4 = m.G1
	Fn2832(m, a4+64026, 49, a4+2281)
	a = m.M
	goto aa
W:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto an
	}
	b2 = m.G20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, au, b3)
	a = m.M
	if b4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	av = Fn2838(m, Z)
	a = m.M
	if av == 0 {
		goto o
	}
	e = av
	goto x
X:
	b8 = m.Env.PyObject_GetAttr(m, r, aw)
	a = m.M
	f = b8
	goto Y
Z:
	b9 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[57])))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if az == 0 {
		goto ao
	}
	cb = m.T0[az].(func(*base.Module, int32, int32) int32)(m, r, ay)
	a = m.M
	h = cb
ap:
	if h != 0 {
		goto aq
	}
	s = e
	p = 0
	goto j
ao:
	cc = m.Env.PyObject_GetAttr(m, r, ay)
	a = m.M
	h = cc
	goto ap
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = m.G32
	if cd != ce {
		goto ar
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
as:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
at:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cf = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[58])))
	if aE == 0 {
		goto au
	}
	o = aE
	v = C
	w = n
	aG = b + 64
	aH = 2
av:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
aw:
	d = m.Env.PyObject_Vectorcall(m, v, aG, aH, o)
	a = m.M
	if w == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if d == 0 {
		goto o
	}
	ch = m.G26
	if g == ch {
		goto J
	}
	ci = m.G14
	if g == ci {
		goto J
	}
	cj = m.G5
	if g != cj {
		goto ax
	}
J:
	ck = m.G26
	a5 = base.B2i32(g == ck)
	goto C
au:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	s = C
	p = h
	goto j
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cg = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[58])))
	if aF == aa {
		s = e
		p = h
		goto j
	}
	o = aF
	v = e
	w = aa
	aG = b + 68
	aH = -2147483647
	goto av
ax:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aT <= aU {
		a5 = aU
		goto C
	}
	j = aT
	k = 50
	goto a
f:
	i = 0
q:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
ay:
	bc = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	E = 52
	if c != 0 {
		goto az
	}
	j = i
	k = E
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
aA:
	if 1073741823 < ac {
		j = c
		k = E
		goto a
	}
	bt = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		j = c
		k = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	k = E
	goto a
aB:
	if 1073741823 < F {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
aC:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bq = m.Env.PyObject_VectorcallMethod(m, cx, b+64, int32(-2147483647), bp)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if bq != 0 {
		x = c
		y = bq
		goto A
	}
	j = c
	k = 54
	goto a
az:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
aD:
	if i == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	cp = m.G26
	if c == cp {
		goto N
	}
	cq = m.G14
	if c == cq {
		goto N
	}
	cr = m.G5
	if c != cr {
		goto aE
	}
N:
	cs = m.G26
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ct
	bj = base.B2i32(c == cs)
aF:
	if 1073741823 < ad {
		goto O
	}
	bk = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj == 0 {
		goto aB
	}
	if 1073741823 < F {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	G = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if G != 0 {
		goto aH
	}
	j = c
	k = 53
	goto a
aE:
	bi = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi < 0 {
		goto aA
	}
	ad = ac
	bj = bi
	goto aF
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		i = c
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		i = c
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = c
	goto q
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, ae, b5, Y, af, b6, b7, ag, b8, ah, b9, ai, B, c, aj int32
	var ca, cb, cc, cd, ce, Z, cf, cg, ch, ci, O, ak, al, am, P, an int32
	var cj, ao, ap, C, ck, cl, aq, ar, as, at, au, Q, cm, cn, co, e int32
	var av, cp, aw, cq, ax, aa, ay, az, cr, cs, s, t, aA, ct, cu, u int32
	var k, aB, aC, cv, aD, D, aE, aF, ab, aG, cw, aH, cx, aI, cy, cz int32
	var f, cA, cB, cC, cD, aJ, aK, aL, aM, aN, aO, aP, cE, aQ, cF, aR int32
	var cG, cH, v, aS, aT, cI, aU, aV, aW, aX, cJ, ac, cK, E, aY, aZ int32
	var cL, cM, cN, a0, g, cO, cP, R, o, a1, a2, a3, a4, cQ, a5, ad int32
	var cR, a6, p, F, G, a7, a8, a9, h, ba, bb, bc, bd, be, bf, cS int32
	var cT, cU, cV, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cW, bq, cX int32
	var br, cY, cZ, q, w, bs, bt, S, bu, bv, d, l, bw, bx, c0, c1 int32
	var by, bz, bA, H, I, bB, bC, bD, bE, bF, J, K, L, bG, bH, bI int32
	var bJ, bK, x, y, bL, i, j, bM, bN, z, A, bO, bP, bQ, bR, bS int32
	var bT, T, U, bU, r, n, bV, bW, V, bX, bY, W, bZ, b0, X, b1 int32
	var b2, b3, N int32
	var c2 int64
	_, _, _, _ = ce, ci, ck, co
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	if l3 == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	af = 0
	b6 = m.G1
	b7 = Fn4565(m, l3, l1+l2<<2, b+56, b+72, af, Y, b6+25768)
	a = m.M
	if b7 < af {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		B = ag
		goto P
	}
	b8 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ah {
		goto Q
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ah + 1
Q:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	B = ai
P:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c != 0 {
		goto R
	}
	aj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 25768
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	cc = m.G16
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aj+96123, b+48)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	b3 = m.G1
	Fn4479(m, b3+25740, 104, b3+1938)
	a = m.M
	N = 0
f:
	m.G0 = b + 80
	return N
e:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		N = n
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		N = n
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		N = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	N = n
	goto f
g:
	bU = m.G1
	Fn4479(m, bU+25740, U, bU+1938)
	a = m.M
	r = T
	n = 0
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		aw = B
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = cp
S:
	cq = m.G5
	if aw != cq {
		goto h
	}
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax != 0 {
		goto T
	}
	T = e
	U = 108
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 25768
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 29034
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, Q+105968, b+16)
	a = m.M
	goto c
R:
	am = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[66])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[67])))
	if an < 1 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cj != 12 {
		goto s
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67]))) = ap
	C = *(*int32)(unsafe.Add(a, uint32(ao+939780+ap<<2)+880))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	ck = m.Env.PyObject_Init(m, C, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	e = C
	goto r
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
o:
	if l2 != 0 {
		goto p
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 25768
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Z+96123, b)
	a = m.M
	goto c
s:
	cl = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aq = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	ar = 104
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		T = as
		U = ar
		goto g
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	T = au
	U = ar
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[68])))
	s = Fn4477(m, cs, b+60, -2147483647)
	a = m.M
	if s != 0 {
		goto U
	}
	T = e
	U = 109
	goto g
T:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
U:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = 0
	k = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483646), u)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if k != 0 {
		goto W
	}
	i = 110
	j = u
a:
	bM = m.G1
	Fn4479(m, bM+25740, i, bM+1938)
	a = m.M
	bN = j
X:
	z = 0
	A = bN
u:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if k == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if A == 0 {
		r = e
		n = z
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		r = e
		n = z
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		r = e
		n = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = e
	n = z
	goto e
W:
	cv = m.G5
	if k == cv {
		goto w
	}
	aD = 0
	D = Fn4572(m, k, aD, aD)
	a = m.M
	if D != 0 {
		goto Y
	}
	i = 111
	j = 0
	goto a
w:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto Z
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	f = cy
aa:
	if f != 0 {
		goto ab
	}
	i = 113
	j = u
	goto a
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if D != c {
		goto w
	}
	ab = 0
	aG = Fn4572(m, k, 1, ab)
	a = m.M
	if aG != 0 {
		z = aG
		A = ab
		goto u
	}
	i = 112
	j = ab
	goto a
Z:
	cz = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	f = cz
	goto aa
ab:
	cA = m.G26
	if f == cA {
		goto y
	}
	cB = m.G14
	if f == cB {
		goto y
	}
	cC = m.G5
	if f != cC {
		goto ac
	}
y:
	cD = m.G26
	aK = base.B2i32(f == cD)
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aK == 0 {
		goto ae
	}
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		d = aN
		goto b
	}
	aP = m.G26
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	d = aP
b:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto af
	}
	i = 124
	j = d
	goto a
d:
	bL = m.G1
	Fn4479(m, bL+25740, x, bL+1938)
	a = m.M
	bN = y
	goto X
A:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	x = bI
	y = bK
	goto d
l:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		x = J
		y = L
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		x = J
		y = L
		goto d
	}
	bI = J
	bJ = K
	bK = L
	goto A
B:
	J = bE
	K = bF
	L = 0
	goto l
ac:
	aJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto ad
	}
	bE = 113
	bF = f
	goto B
m:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if bB <= 1073741823 {
		goto ag
	}
	x = H
	y = 0
	goto d
ae:
	cE = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[71])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aR == 0 {
		goto ah
	}
	cG = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	v = cG
ai:
	if v != 0 {
		goto aj
	}
	i = 115
	j = u
	goto a
ah:
	cH = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	v = cH
	goto ai
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	cI = m.G5
	if v == cI {
		goto ak
	}
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		d = aU
		goto b
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	d = aW
	goto b
ak:
	aX = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[72])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[73])))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ac, cK)
	a = m.M
	if E == 0 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		g = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aY + 1
	g = E
D:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = m.G32
	if cO != cP {
		goto am
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + 1
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a2 + 1
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cQ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[74])))
	if a5 == 0 {
		goto ap
	}
	p = a5
	F = R
	G = o
	a7 = b + 56
	a8 = 1
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a9 + 1
ar:
	h = m.Env.PyObject_Vectorcall(m, F, a7, a8, p)
	a = m.M
	if G == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if h != 0 {
		goto as
	}
	x = 117
	y = 0
	goto d
al:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto H
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aZ, cM)
	a = m.M
	if cN != 0 {
		goto at
	}
	i = 117
	j = u
	goto a
H:
	a0 = Fn4482(m, ac)
	a = m.M
	if a0 != 0 {
		g = a0
		goto D
	}
	i = 117
	j = u
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
I:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if bk == 0 {
		goto au
	}
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		d = bn
		goto b
	}
	bp = m.G26
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	d = bp
	goto b
av:
	H = 117
	I = g
	goto m
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	H = 117
	I = R
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	cR = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[74])))
	if a6 == ad {
		goto av
	}
	p = a6
	F = g
	G = ad
	a7 = b + 60
	a8 = -2147483648
	goto aq
as:
	cS = m.G26
	if h == cS {
		goto L
	}
	cT = m.G14
	if h == cT {
		goto L
	}
	cU = m.G5
	if h != cU {
		goto aw
	}
L:
	cV = m.G26
	bk = base.B2i32(h == cV)
	goto I
aw:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bg <= bh {
		bk = bh
		goto I
	}
	J = 117
	K = h
	L = bg
	goto l
au:
	cW = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[75])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if br == 0 {
		goto ax
	}
	cY = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	q = cY
ay:
	if q != 0 {
		goto az
	}
	i = 122
	j = 0
	goto a
ax:
	cZ = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	q = cZ
	goto ay
az:
	w = Fn4582(m, e, q)
	a = m.M
	if w == 0 {
		bE = 121
		bF = q
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	S = Fn4583(m, w)
	a = m.M
	if S == 0 {
		H = 121
		I = w
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		d = S
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		d = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = S
	goto b
af:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = m.Env.PyObject_SetItem(m, c0, s, l)
	a = m.M
	if !(0 <= c1) {
		J = 124
		K = l
		L = d
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
aC:
	z = d
	A = d
	goto u
ag:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	bD = 0
	if bC != 0 {
		x = H
		y = bD
		goto d
	}
	bI = H
	bJ = I
	bK = bD
	goto A
}
func Fn5557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bO, b, Z, aa, bP, bQ, bR, ap, bS, y, aq, g, ar, bT, z int32
	var as, h, at, bU, au, bV, av, q, e, i, aw, ax, bW, bX, bY, bZ int32
	var b0, s, ay, az, ab, b1, b2, b3, b4, ac, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, A, B, ch, ci, cj, aA, j, aB, ck, cl int32
	var aC, cm, aD, aE, aF, aG, cn, co, cp, cq, aH, aI, cr, cs, aJ, ad int32
	var aK, aL, ae, ct, aM, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var C, d, af, cF, aN, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var D, f, ag, cR, aO, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var E, k, F, c3, c4, c5, c6, aP, G, c7, c8, c9, aQ, ah, ai, aj int32
	var aR, n, aS, aT, aU, aV, aW, aX, aY, H, aZ, ak, a0, a1, a2, da int32
	var al, db, t, a3, a4, dc, dd, de, a5, a6, a7, l, df, dg, am, an int32
	var a8, a9, ba, bb, bc, r, u, bd, dh, be, bf, bg, bh, bi, v, I int32
	var J, K, bj, bk, L, N, O, bl, bm, o, p, bn, bo, bp, bq, c int32
	var br, w, P, bs, bt, Q, bu, bv, R, bw, bx, S, by, bz, T, bA int32
	var bB, U, bC, bD, V, bE, bF, W, bG, bH, X, bI, bJ, Y, bK, bL int32
	var bM, x int32
	var bN, di, dj, dk int64
	_, _, _ = b0, b4, cj
	ao = 0
	bO = m.G0
	b = bO - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	Z = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	if l3 == ao {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	bP = m.G1
	bQ = Fn5542(m, l3, l1+l2<<2, b+96, b+64, 0, aa, bP+52611)
	a = m.M
	if -1 < bQ {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = bR
O:
	if s == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	bM = m.G1
	Fn5502(m, bM+52590, 197, bM+2186)
	a = m.M
	x = 0
c:
	m.G0 = b + 144
	return x
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		x = w
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		x = w
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = w
	goto c
a:
	br = m.G1
	Fn5502(m, br+52590, c, br+2186)
	a = m.M
	w = 0
	goto s
n:
	aB = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	aC = 0
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = Fn5549(m, b+128, 3, cm+208, aD<<25>>31+int32(uint32(aD)>>2)&7)
	a = m.M
	if aE != 0 {
		goto P
	}
	v = j
	I = 0
	J = 264
	K = aC
t:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if I == 0 {
		o = J
		p = K
		goto o
	}
	L = I
	N = J
	O = K
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		o = N
		p = O
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		o = N
		p = O
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = N
	p = O
o:
	if p == 0 {
		c = o
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		c = o
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		c = o
		goto a
	}
	bp = o
	bq = p
R:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	c = bp
	goto a
S:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		j = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aA + 1
	j = i
	goto n
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 52611
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 29034
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, B+105968, b+16)
	a = m.M
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G33
	if ac == b5 {
		goto S
	}
	b6 = m.G27
	if ac != b6 {
		goto U
	}
	b7 = m.G27
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	A = b9
v:
	if A != 0 {
		j = A
		goto n
	}
	c = 268
	goto a
q:
	if l2 != 0 {
		goto r
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 52611
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, ab+96123, b)
	a = m.M
	goto b
N:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		g = ap
		goto V
	}
	bS = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[82])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	g = y
V:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		h = ar
		goto X
	}
	bT = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[83])))
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	h = z
X:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		q = at
		goto Z
	}
	bU = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < au {
		goto aa
	}
	bV = m.G26
	*(*int32)(unsafe.Add(a, uint32(bV))) = au + 1
aa:
	av = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	q = av
Z:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e != 0 {
		goto ab
	}
	aw = b + 96
ac:
	ax = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 52611
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, ax+96123, b+48)
	a = m.M
	s = e
	goto O
ab:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i != 0 {
		goto T
	}
	aw = b + 96 | 4
	goto ac
U:
	ca = m.G25
	if ac == ca {
		cb = m.G25
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		A = cd
		goto v
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[84])))
	cg = m.Env.PyObject_Format(m, i, cf)
	a = m.M
	A = cg
	goto v
P:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	cn = m.G26
	if q == cn {
		goto x
	}
	co = m.G14
	if q == co {
		goto x
	}
	cp = m.G5
	if q != cp {
		goto ad
	}
x:
	cq = m.G26
	aI = base.B2i32(q == cq)
ae:
	if aI == 0 {
		goto d
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[85])))
	aJ = Fn5551(m, b+140, cs)
	a = m.M
	if aJ != 0 {
		goto af
	}
	c = 274
	goto a
ad:
	aH = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto ae
	}
	c = 273
	goto a
d:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ct = m.G33
	if ae != ct {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		d = h
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	d = h
y:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G33
	if af != cF {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		f = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
	f = e
z:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cR = m.G33
	if ag != cR {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		k = g
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
	k = g
A:
	F = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	G = 7
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = 25
	ai = 31
	aj = 2
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = Fn5549(m, b+96, G, c7+c8+c9+422, aQ<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aQ)>>(uint(aj)%32))&G|(aP<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aP)>>(uint(aj)%32))&G)|(aR<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aR)>>(uint(aj)%32))&G))
	a = m.M
	if n != 0 {
		goto aj
	}
	v = f
	I = d
	J = 277
	K = k
	goto t
af:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
ag:
	cu = m.G27
	if ae != cu {
		goto ak
	}
	cv = m.G27
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = cx
B:
	if C != 0 {
		d = C
		goto y
	}
	c = 278
	goto a
ak:
	cy = m.G25
	if ae == cy {
		cz = m.G25
		cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
		cB = m.T0[cA].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		C = cB
		goto B
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[84])))
	cE = m.Env.PyObject_Format(m, h, cD)
	a = m.M
	C = cE
	goto B
ah:
	cG = m.G27
	if af != cG {
		goto al
	}
	cH = m.G27
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+44))
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = cJ
C:
	if D != 0 {
		f = D
		goto z
	}
	L = d
	N = 293
	O = 0
	goto Q
al:
	cK = m.G25
	if af == cK {
		cL = m.G25
		cM = *(*int32)(unsafe.Add(a, uint32(cL)+44))
		cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		D = cN
		goto C
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[84])))
	cQ = m.Env.PyObject_Format(m, e, cP)
	a = m.M
	D = cQ
	goto C
ai:
	cS = m.G27
	if ag != cS {
		goto am
	}
	cT = m.G27
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+44))
	cV = m.T0[cU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = cV
D:
	if E != 0 {
		k = E
		goto A
	}
	v = f
	I = d
	J = 294
	K = aC
	goto t
am:
	cW = m.G25
	if ag == cW {
		cX = m.G25
		cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
		cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		E = cZ
		goto D
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[84])))
	c2 = m.Env.PyObject_Format(m, g, c1)
	a = m.M
	E = c2
	goto D
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	aY = Fn5551(m, b+140, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY == 0 {
		goto an
	}
	if 1073741823 < H {
		goto H
	}
	aZ = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	a2 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[90])))
	al = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[91])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, da, al, db)
	a = m.M
	if t == 0 {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		l = t
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	l = t
J:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = m.G32
	if df == dg {
		goto ap
	}
	bc = -2147483647
	r = 0
	u = l
	bd = b + 92
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	be = Fn5522(m, u, bd, bc)
	a = m.M
	if r == 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if be != 0 {
		w = be
		goto s
	}
	c = 298
	goto a
an:
	if H <= 1073741823 {
		goto ar
	}
	c = 277
	goto a
ao:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto L
	}
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a4, dd)
	a = m.M
	if de != 0 {
		goto as
	}
	c = 298
	goto a
L:
	a5 = Fn5543(m, al)
	a = m.M
	if a5 != 0 {
		l = a5
		goto J
	}
	c = 298
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ar:
	a6 = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 277
	if a6 != 0 {
		c = a7
		goto a
	}
	bp = a7
	bq = n
	goto R
ap:
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
au:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	bc = 2
	r = an
	u = am
	bd = b + 88
	goto aq
}
func Fn5843(m *base.Module) int32 {
	a := m.M
	var F, b, q, j, g, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, r, h, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, s, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, t, i, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, u, d, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, v, e, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, w, f, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, x, k, di, dj, dk, dl, dm, dn, do, y int32
	var l, dp, dq, dr, ds, dt, du, z, A, B, o, C, p, D, E, n int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS int64
	F = m.G0
	b = F - 224
	m.G0 = b
	q = -1
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		n = q
		goto b
	}
	g = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	dx = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	r = Fn5859(m, b+72, b+80, ak, aj, ai, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	dA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	s = Fn5859(m, b+64, b+80, aO, aN, aM, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	dD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	t = Fn5859(m, b+56, b+80, bj, bi, bh, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	dE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dF
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	dG = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	u = Fn5859(m, b+48, b+80, bN, bM, bL, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138]))) = u
	if u == 0 {
		goto a
	}
	d = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	dI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cb
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = base.I64_rotl(dJ, int64(32))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	dK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dK
	v = Fn5859(m, b+40, b+80, ch, cg, cf, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	dM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dM
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	dN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	w = Fn5859(m, b+32, b+80, cM, cL, cK, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	dP = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dP
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	dQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	x = Fn5859(m, b+24, b+80, dh, dg, df, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	dR = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
	dm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	y = Fn5859(m, b+16, b+80, dm, dn, do, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	dS = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dS
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	z = Fn5859(m, b+8, b+80, ds, dt, du, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 224
	return n
c:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn6133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, al, bU, H, am, U, an, V, ao, bV, bW, W, ap, X, aq int32
	var I, bX, bY, bZ, b0, b1, ar, Y, Z, as, b2, at, au, aa, u, v int32
	var b3, b4, b5, b6, av, b7, aw, b8, ax, b9, ca, w, ay, az, cb, cc int32
	var cd, ce, cf, aA, cg, ab, ch, x, aB, aC, ci, cj, ck, aD, g, cl int32
	var aE, cm, aF, cn, co, e, aG, aH, aI, cp, ac, cq, y, aJ, aK, cr int32
	var cs, ct, aL, h, cu, aM, cv, aN, cw, cx, c, aO, aP, aQ, cy, ad int32
	var cz, z, aR, aS, cA, cB, cC, aT, i, cD, aU, cE, aV, cF, cG, d int32
	var aW, aX, cH, cI, aY, cJ, aZ, cK, a0, a1, a2, cL, a3, a4, cM, cN int32
	var a5, cO, a6, a7, cP, a8, a9, cQ, ba, cR, bb, cS, bc, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, A, ae, af, c3, J, ag, bd, f, be int32
	var bf, c4, c5, K, k, bg, bh, bi, bj, c6, bk, ah, c7, bl, l, bm int32
	var B, C, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ai int32
	var aj, L, N, D, O, bA, bB, ak, bC, n, o, p, q, bD, bE, r int32
	var s, t, bF, bG, bH, bI, j, bJ, E, P, bK, bL, Q, bM, bN, F int32
	var R, c8, c9, da, S, bO, bP, T, bQ, bR, bS, G int32
	var db int64
	_, _, _ = bZ, c1, da
	bT = m.G0
	b = bT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	db = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	if l3 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 43491
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 29034
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, I+105968, b+16)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	bS = m.G1
	Fn6080(m, bS+43458, 94, bS+2023)
	a = m.M
	G = 0
e:
	m.G0 = b + 96
	return G
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 43491
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 29034
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, R+105968, b+48)
	a = m.M
	goto c
T:
	F = u + 2
	goto b
U:
	F = u + 3
	goto b
f:
	b7 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[167])))
	if b8 == 0 {
		goto s
	}
	ax = 95
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[168])))
	w = Fn6071(m, ca)
	a = m.M
	if w == 0 {
		j = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	cb = m.G5
	if w != cb {
		goto s
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[169])))
	ce = m.G12
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	Fn6132(m, cf, cd)
	a = m.M
	j = ax
a:
	bJ = m.G1
	Fn6080(m, bJ+43458, j, bJ+2023)
	a = m.M
	E = 0
V:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		G = E
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		G = E
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		G = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = E
	goto e
u:
	ar = (2 - l2) & 3
	if ar == 0 {
		aa = l2
		goto W
	}
	Y = l2
	Z = b + 72 + l2<<2
	as = ar
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b2 == 0 {
		F = Y
		goto b
	}
	at = Y + 1
	au = as + -1
	if au != 0 {
		Y = at
		Z = Z + 4
		as = au
		goto X
	}
	aa = at
W:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aa
	v = b + 72 + aa<<2
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b3 == 0 {
		F = u
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b4 != 0 {
		goto Z
	}
	F = u + 1
	goto b
Q:
	b0 = m.G1
	b1 = Fn6124(m, l3, am, b+80, b+72, l2, H, b0+43491)
	a = m.M
	if b1 < 0 {
		goto c
	}
	goto u
q:
	if l2 != 2 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto f
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bV = m.G1
	bW = Fn6124(m, l3, am, b+80, b+72, l2, H, bV+43491)
	a = m.M
	if bW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
R:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b5 == 0 {
		goto T
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b6 == 0 {
		goto U
	}
	av = u + 4
	if av != 2 {
		u = av
		v = v + 16
		goto Y
	}
	goto f
s:
	aA = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[170])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[168])))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ab, ch)
	a = m.M
	if x == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		g = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
	g = x
v:
	cl = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[171])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aF == 0 {
		goto af
	}
	cn = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	e = cn
ag:
	if e != 0 {
		goto ah
	}
	ai = 0
	aj = g
w:
	L = 0
	N = ai
	D = aj
	O = 96
x:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	ak = 0
	if N == ak {
		r = L
		s = ak
		t = O
		goto m
	}
	n = L
	o = N
	p = ak
	q = O
g:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = n
		s = p
		t = q
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = n
		s = p
		t = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = n
	s = p
	t = q
m:
	if r == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		j = t
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		j = t
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	goto a
ae:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	ci = m.G20
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aC, cj)
	a = m.M
	if ck != 0 {
		goto ai
	}
	j = 96
	goto a
z:
	aD = Fn6084(m, ab)
	a = m.M
	if aD != 0 {
		g = aD
		goto v
	}
	j = 96
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	co = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	e = co
	goto ag
A:
	bC = 0
	n = bC
	o = e
	p = bC
	q = 97
	goto g
B:
	n = c
	o = e
	p = 0
	q = 97
	goto g
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aI = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[170])))
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[168])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if y == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		h = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	h = y
D:
	cu = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[172])))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aN == 0 {
		goto ak
	}
	cw = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	c = cw
al:
	if c != 0 {
		goto am
	}
	L = 0
	N = e
	D = h
	O = 97
	goto x
aj:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto an
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aK, cs)
	a = m.M
	if ct == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aL = Fn6084(m, ac)
	a = m.M
	if aL == 0 {
		goto A
	}
	h = aL
	goto D
ak:
	cx = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	c = cx
	goto al
am:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	aQ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[168])))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ad, cz)
	a = m.M
	if z == 0 {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		i = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aR + 1
	i = z
F:
	cD = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[173])))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aV == 0 {
		goto ap
	}
	cF = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, aU)
	a = m.M
	d = cF
aq:
	if d != 0 {
		goto ar
	}
	L = c
	N = e
	D = i
	O = 97
	goto x
ao:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aS, cB)
	a = m.M
	if cC == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn6084(m, ad)
	a = m.M
	if aT == 0 {
		goto B
	}
	i = aT
	goto F
ap:
	cG = m.Env.PyObject_GetAttr(m, i, aU)
	a = m.M
	d = cG
	goto aq
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G27
	if cH != cI {
		goto at
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if aY != cJ {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aZ) {
		goto au
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = cK * (1 - aZ&3)
	if a0 != 0 {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		af = d
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
	af = d
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	J = af
	ag = c3
aw:
	if 1073741823 < ag {
		f = J
		goto h
	}
	bd = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		f = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = J
h:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G32
	if c4 != c5 {
		goto ax
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
az:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c6 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[174])))
	if bk == 0 {
		goto aA
	}
	l = bk
	bm = b + 80
	B = K
	C = k
	bn = 2
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aC:
	bp = m.Env.PyObject_Vectorcall(m, B, bm, bn, l)
	a = m.M
	if C == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if bp != 0 {
		E = bp
		goto V
	}
	j = 96
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	J = c
	ag = ae
	goto aw
i:
	if A != 0 {
		af = A
		goto H
	}
	n = c
	o = e
	p = d
	q = 97
	goto g
at:
	c2 = m.Env.PyNumber_Or(m, c, d)
	a = m.M
	A = c2
	goto i
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if a8 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+60))
	if a9 == 0 {
		goto j
	}
	cQ = m.G39
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cQ != ba {
		A = ba
		goto i
	}
	cR = m.G39
	bb = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < bb {
		goto j
	}
	cS = m.G39
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = bc
	if bc != 0 {
		goto j
	}
	cT = m.G39
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 124
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+106368, b)
	a = m.M
	n = c
	o = e
	p = d
	q = 97
	goto g
O:
	cO = m.G27
	a6 = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	if a6 == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	if a7 == 0 {
		goto o
	}
	cP = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	A = cP
	goto i
au:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cN&1 == 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 1073741823 {
		goto aD
	}
	f = c
	goto h
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a2) {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = cL * (1 - a2&3)
	if a3 != 0 {
		goto aE
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto aF
	}
	f = c
	goto h
aE:
	cM = m.Env.PyLong_FromSsize_t(m, a3|a0)
	a = m.M
	A = cM
	goto i
aF:
	ae = a4 + 1
	goto N
aD:
	ae = a5 + 1
	goto N
aA:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ai = K
	aj = f
	goto w
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	c7 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[174])))
	if bl == ah {
		ai = e
		aj = f
		goto w
	}
	l = bl
	bm = b + 84
	B = e
	C = ah
	bn = -2147483647
	goto aB
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bI, b, am, B, an, K, ao, L, ap, N, aq, O, bJ, bK, P int32
	var ar, Q, as, R, at, C, bL, bM, bN, S, bO, bP, au, av, T, U int32
	var bQ, V, W, j, k, bR, bS, bT, bU, aw, ax, bV, bW, bX, X, bY int32
	var r, ay, az, bZ, b0, b1, aA, g, b2, b3, Y, Z, aB, aC, aD, aE int32
	var s, l, aF, aG, aH, f, aI, aJ, aK, aL, aM, b4, aa, b5, t, aN int32
	var aO, b6, b7, b8, aP, h, b9, ca, ab, ac, aQ, aR, aS, aT, u, aU int32
	var n, aV, aW, c, aX, aY, aZ, a0, cb, cc, a1, a2, a3, v, cd, a4 int32
	var ce, cf, cg, ad, ch, ci, cj, a5, ck, cl, cm, a6, cn, w, ae, a7 int32
	var af, a8, co, a9, ba, bb, x, bc, ag, ah, ai, cp, cq, aj, bd, cr int32
	var ak, cs, ct, cu, be, cv, cw, cx, cy, cz, bf, cA, cB, cC, bg, cD int32
	var bh, cE, cF, cG, cH, cI, bi, cJ, cK, cL, cM, cN, cO, bj, cP, bk int32
	var y, bl, bm, cQ, cR, o, bn, bo, bp, bq, d, e, br, bs, bt, bu int32
	var i, D, bv, bw, E, bx, by, F, bz, bA, z, G, cS, cT, cU, H int32
	var bB, bC, I, bD, bE, J, bF, bG, bH, A int32
	var cV, cW int64
	var cX, cY, p, q float64
	_, _ = bN, cU
	al = 0
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	am = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == al {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto u
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 79094
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29034
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+105968, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bH = m.G1
	Fn6231(m, bH+79068, 3373, bH+2714)
	a = m.M
	A = 0
g:
	m.G0 = b + 96
	return A
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 79094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29034
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, G+105968, b+32)
	a = m.M
	goto e
L:
	z = k + 2
	goto d
M:
	z = k + 3
	goto d
N:
	z = l2 + U
	goto d
h:
	ax = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[177])))
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[178])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bX, X, bY)
	a = m.M
	if r == 0 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		g = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	g = r
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = m.G32
	if b2 == b3 {
		goto P
	}
	s = g
	l = 0
	aF = b + 68
	aG = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aH = 0
	f = Fn6211(m, s, aF, aG, aH)
	a = m.M
	if l == aH {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if f == 0 {
		goto n
	}
	aM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[177])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[178])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b4, aa, b5)
	a = m.M
	if t == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		h = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
	h = t
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = m.G32
	if b9 == ca {
		goto S
	}
	u = h
	aU = b + 68
	n = 0
	aV = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aW = 0
	c = Fn6211(m, u, aU, aV, aW)
	a = m.M
	if n == aW {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if c == 0 {
		goto p
	}
	cb = m.G5
	if f == cb {
		goto U
	}
	cc = m.G5
	if c != cc {
		goto V
	}
U:
	a1 = m.G14
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		d = a1
		e = c
		goto a
	}
	a3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	d = a3
	e = c
a:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if e == 0 {
		i = d
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		i = d
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		i = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		A = i
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		A = i
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		A = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	A = i
	goto g
C:
	au = 3
	av = l2 & au
	if av == au {
		W = l2
		goto W
	}
	T = b + 80 + l2<<2
	U = 0
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bQ == 0 {
		goto N
	}
	V = U + 1
	if av^V != 3 {
		T = T + 4
		U = V
		goto X
	}
	W = l2 + V
W:
	if uint32(l2) < 3 {
		goto h
	}
	j = b + 80 + W<<2
	k = W
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if bR == 0 {
		z = k
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bS != 0 {
		goto Z
	}
	z = k + 1
	goto d
I:
	S = 0
	bO = m.G1
	bP = Fn6662(m, l3, an, b+64, S, b+80, l2, B, bO+79094, S)
	a = m.M
	if bP < S {
		goto e
	}
	goto C
u:
	if l2 != 3 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto h
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = 0
	bJ = m.G1
	bK = Fn6662(m, l3, an, b+64, O, b+80, l2, B, bJ+79094, O)
	a = m.M
	if bK < O {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto v
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto w
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bT == 0 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bU == 0 {
		goto M
	}
	aw = k + 4
	if aw != 3 {
		j = j + 16
		k = aw
		goto Y
	}
	goto h
D:
	bq = m.G1
	Fn6231(m, bq+79068, bo, bq+2714)
	a = m.M
	d = 0
	e = bp
	goto a
p:
	bo = 3377
	bp = 0
	goto D
s:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		d = o
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
	d = o
	e = c
	goto a
j:
	cR = m.G14
	o = cR
	goto s
E:
	cQ = m.G26
	if 0 < bm {
		o = cQ
		goto s
	}
	goto j
t:
	if y == 0 {
		goto j
	}
	if w&2 != 0 {
		goto ag
	}
	bl = y
ah:
	bm = bl
	goto E
F:
	bo = 3380
	bp = c
	goto D
c:
	bk = m.Env.PyObject_RichCompare(m, f, c, int32(4))
	a = m.M
	if bk != 0 {
		d = bk
		e = c
		goto a
	}
	goto F
b:
	cP = m.G14
	d = cP
	e = c
	goto a
n:
	bj = m.G1
	Fn6231(m, bj+79068, 3376, bj+2714)
	a = m.M
	i = 0
	goto i
O:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto ai
	}
	bZ = m.G20
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, az, b0)
	a = m.M
	if b1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aA = Fn6234(m, X)
	a = m.M
	if aA == 0 {
		goto n
	}
	g = aA
	goto x
P:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto G
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	s = Y
	l = Z
	aF = b + 64
	aG = 2
	goto Q
R:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto al
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aO, b7)
	a = m.M
	if b8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aP = Fn6234(m, aa)
	a = m.M
	if aP == 0 {
		goto p
	}
	h = aP
	goto z
S:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
an:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	u = ab
	aU = b + 64
	n = ac
	aV = 2
	goto T
V:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G25
	if v != cd {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G25
	if a4 != ce {
		goto ap
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cf = m.G26
	if base.F64_gt(cY, cX) == 0 {
		goto b
	}
	d = cf
	e = c
	goto a
ao:
	cm = m.G27
	if v != cm {
		goto aq
	}
	if f == c {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G27
	if a6 != cn {
		goto ar
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != ae {
		goto as
	}
	x = int32(uint32(w) >> 3)
at:
	if x == 0 {
		goto j
	}
	if x == 1 {
		goto au
	}
	bc = x<<2 + 8
	ag = x
	ah = f + bc
	ai = c + bc
av:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = cp - cq
	if uint32(ag) < 2 {
		y = aj
		goto t
	}
	bd = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + bd
		ai = ai + bd
		goto av
	}
	y = aj
	goto t
ap:
	cg = m.G27
	if a4 != cg {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ad) {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = m.G26
	if base.F64_gt(p, base.F64_convert_i32_s(ch*(1-ad&3))) == 0 {
		goto b
	}
	d = ci
	e = c
	goto a
aw:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ax
	}
	cj = m.G26
	if base.F64_gt(p, float64(0)) == 0 {
		goto b
	}
	d = cj
	e = c
	goto a
ax:
	a5 = ad & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto ay
	}
	ck = m.G26
	if 1 < uint32(a5) {
		d = ck
		e = c
		goto a
	}
	if base.F64_lt(p, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ay:
	if a5 == 0 {
		goto b
	}
	cl = m.G26
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = cl
	e = c
	goto a
au:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = cN - cO
	goto t
aq:
	cx = m.G33
	if v != cx {
		goto az
	}
	if f == c {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G33
	if cy != cz {
		goto c
	}
	bf = m.Env.PyUnicode_Compare(m, f, c)
	a = m.M
	if bf != -1 {
		goto aA
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto F
	}
aA:
	cB = m.G14
	cC = m.G26
	if 0 < bf {
		goto aB
	}
	bg = cB
aC:
	d = bg
	e = c
	goto a
ar:
	cr = m.G25
	if a6 != cr {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ak) {
		goto aD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ct = m.G26
	if base.F64_lt(q, base.F64_convert_i32_s(cs*(1-ak&3))) == 0 {
		goto b
	}
	d = ct
	e = c
	goto a
as:
	a7 = 3
	af = w & a7
	a8 = ae & a7
	if uint32(a8) < uint32(af) {
		goto j
	}
	co = m.G26
	if uint32(af) < uint32(a8) {
		o = co
		goto s
	}
	a9 = 3
	ba = int32(uint32(w) >> (uint(a9) % 32))
	bb = (ba - int32(uint32(ae)>>(uint(a9)%32))) * (1 - af)
	if bb != 0 {
		bm = bb
		goto E
	}
	x = ba
	goto at
aD:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto aE
	}
	cu = m.G26
	if base.F64_lt(q, float64(0)) == 0 {
		goto b
	}
	d = cu
	e = c
	goto a
aE:
	be = ak & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto aF
	}
	if 1 < uint32(be) {
		goto b
	}
	cv = m.G26
	if base.F64_lt(q, float64(1.073741824e+09)) != 0 {
		d = cv
		e = c
		goto a
	}
	goto c
aF:
	cw = m.G26
	if be == 0 {
		d = cw
		e = c
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
az:
	cD = m.G42
	if v != cD {
		goto aG
	}
	if f == c {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G42
	if bh != cE {
		goto aH
	}
	cF = Fn6926(m, f, c)
	a = m.M
	d = cF
	e = c
	goto a
aB:
	bg = cC
	goto aC
aG:
	cI = m.G38
	if v != cI {
		goto c
	}
	if f == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G38
	if bi != cJ {
		goto aI
	}
	cK = Fn6928(m, f, c)
	a = m.M
	d = cK
	e = c
	goto a
aH:
	cG = m.G38
	if bh != cG {
		goto c
	}
	cH = Fn6927(m, f, c)
	a = m.M
	d = cH
	e = c
	goto a
aI:
	cL = m.G42
	if bi != cL {
		goto c
	}
	cM = Fn6929(m, f, c)
	a = m.M
	d = cM
	e = c
	goto a
ag:
	bl = 0 - y
	goto ah
}
func Fn8999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, ce, b, aH, aI, ag, ah, aJ, ai, aK, aj, aL, ak, cf, cg, aM int32
	var G, aN, H, ch, al, ci, I, aO, am, an, aP, ao, aQ, J, aR, s int32
	var cj, aS, aT, ck, cl, cm, d, f, cn, K, c, aU, co, ap, cp, t int32
	var aV, aW, aX, cq, cr, cs, aY, L, ct, u, aq, aZ, N, cu, ar, j int32
	var cv, a0, as, a1, at, a2, cw, o, p, q, a3, a4, v, a5, a6, a7 int32
	var a8, a9, ba, bb, cx, cy, cz, cA, cB, bc, cC, cD, cE, au, bd, cF int32
	var O, cG, cH, w, be, cI, bf, bg, x, bh, h, bi, cJ, cK, bj, bk int32
	var bl, P, av, bm, cL, bn, aw, ax, Q, k, g, l, e, cM, cN, bo int32
	var cO, ay, bp, az, bq, br, aA, R, aB, bs, cP, cQ, cR, bt, bu, bv int32
	var S, bw, bx, by, bz, cS, cT, r, y, bA, bB, aC, aD, bC, bD, n int32
	var i, T, U, aE, bE, bF, bG, bH, bI, bJ, cU, z, A, B, V, bK int32
	var bL, aF, aG, bM, bN, bO, W, bP, bQ, X, bR, bS, bT, C, D, E int32
	var bU, bV, bW, bX, bY, bZ, Y, b0, b1, Z, b2, b3, aa, b4, b5, b6 int32
	var ab, cV, cW, cX, ac, b7, b8, ad, b9, ca, ae, cb, cc, cd, F int32
	var cY, cZ int64
	_, _, _, _ = cj, cm, cB, cX
	af = 0
	ce = m.G0
	b = ce - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aH = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == af {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto h
	}
	if ag == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73133
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29034
	cj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	aS = s + 7696
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 2 {
		goto T
	}
	aT = 3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, s+105968, b)
	a = m.M
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	cd = m.G1
	Fn8790(m, cd+73123, 237, cd+1770)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 73133
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 29034
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ab+105968, b+48)
	a = m.M
	goto h
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	c = m.Env.PyObject_GetIter(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto V
	}
	aF = K
	aG = 251
D:
	bM = 0
	bN = aF
	bO = aG
W:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bT = m.G1
	Fn8790(m, bT+73123, bO, bT+1770)
	a = m.M
	C = bM
	D = bN
	E = 0
X:
	if c == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if D == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		F = E
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		F = E
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		F = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	F = E
	goto d
y:
	switch l2 + -2 {
	case 0:
		am = af
		goto E
	case 1:
		goto Y
	default:
		goto Q
	}
z:
	ak = 0
	cf = m.G1
	cg = Fn8950(m, l3, l1+l2<<2, b+80, ak, b+104, l2, ag, cf+73133, ak)
	a = m.M
	if cg < ak {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != 0 {
		H = aM
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = G
Z:
	if 1 < uint32(l2) {
		d = H
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if ch == 0 {
		b6 = l2
		goto C
	}
	al = l2 + 1
	if al == 2 {
		d = H
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+104+al<<2)))
	if ci == 0 {
		b6 = al
		goto C
	}
	d = H
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto A
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	goto B
E:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	if am != 0 {
		d = am
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	d = J
	goto a
Y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	am = I
	goto E
R:
	aS = s + 8377
	goto S
T:
	aT = 2
	goto U
V:
	aU = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[181])))
	ap = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[182])))
	cp = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, co, ap, cp)
	a = m.M
	if t == 0 {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if aV < 1073741824 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d == t {
		goto r
	}
F:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
	h = d
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G11
	if bi == cJ {
		goto ak
	}
	cK = m.G13
	if bi != cK {
		goto al
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		aw = c
		ax = bj
		Q = bj
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
	bl = 0
	aw = c
	ax = bl
	Q = bl
G:
	k = 0
	g = aw
	l = ax
	e = h
am:
	if Q != 0 {
		goto an
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cM != cN {
		goto ao
	}
	if bo <= l {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cO+l<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bp < 1073741824 {
		br = bp
		aA = ay
		goto H
	}
	R = ay
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	S = R
	bw = l + 1
ap:
	if k == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
aq:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = m.G32
	if cS == cT {
		goto ar
	}
	n = f
	i = 0
	T = -2147483646
	U = b + 84
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aE = Fn8778(m, n, U, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if i == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if aE != 0 {
		goto as
	}
	z = S
	A = e
	B = 263
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	bM = z
	bN = A
	bO = B
	goto W
r:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ar = cu
at:
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	if j == 0 {
		goto au
	}
	cv = m.G5
	if j != cv {
		goto av
	}
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a0 != 0 {
		ar = a0
		goto at
	}
	as = 0
	o = as
	p = as
	q = as
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	if a4 == 0 {
		goto ax
	}
	v = m.T0[a4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if v != 0 {
		goto ay
	}
	Fn9000(m)
	a = m.M
az:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = Fn8780(m, N, cD)
	a = m.M
	if cE != 0 {
		goto aA
	}
	x = 255
g:
	Fn8781(m, N, p, o, q)
	a = m.M
	z = bc
	A = 0
	B = x
	goto f
K:
	if 1073741823 < aq {
		goto L
	}
	aZ = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != u {
		goto F
	}
	goto r
ai:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto M
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aX, cr)
	a = m.M
	if cs != 0 {
		goto aB
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	aF = aY
	aG = 253
	goto D
aj:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	u = t
	aq = aW
	goto K
M:
	L = Fn8788(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	if L != 0 {
		goto aC
	}
	aF = K
	aG = 253
	goto D
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	u = L
	aq = ct
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != u {
		goto F
	}
	goto r
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
aD:
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
aE:
	cw = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	o = j
	p = at
	q = cw
	goto aw
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = m.G1
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+38401, b+32)
	a = m.M
	goto az
ay:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	if p == a5 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if q == 0 {
		h = v
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		h = v
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		h = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = v
	goto b
aA:
	au = m.G1
	Fn8790(m, au+73123, 255, au+1770)
	a = m.M
	Fn9001(m, N, b+124, b+120, b+116)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	cF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	O = 257
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	w = Fn8778(m, cH, b+84, -2147483647)
	a = m.M
	if w == bd {
		x = O
		goto g
	}
	be = 0
	cI = m.G5
	Fn8823(m, w, be, be, cI)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		x = O
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		x = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = O
	goto g
al:
	P = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	av = 0
	bm = 262
	if P == av {
		z = av
		A = h
		B = bm
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	if bn == 0 {
		z = av
		A = h
		B = bm
		goto f
	}
	aw = P
	ax = -1
	Q = bn
	goto G
e:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
aF:
	C = k
	D = e
	E = e
	goto X
an:
	aB = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB != 0 {
		S = aB
		bw = l
		goto ap
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto e
	}
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = Fn8814(m, bs, cQ)
	a = m.M
	if cR != 0 {
		goto aG
	}
	z = k
	A = e
	B = 262
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
	R = aA
	goto I
ao:
	if bo <= l {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+l<<2+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bq {
		R = az
		goto I
	}
	br = bq
	aA = az
	goto H
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ar:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bA + 1
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bB + 1
aI:
	aC = 3
	aD = b + 80
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		n = y
		i = r
		T = aC
		U = aD
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		n = y
		i = r
		T = aC
		U = aD
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = y
	i = r
	T = aC
	U = aD
	goto t
as:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = S
	g = cU
	l = bw
	e = aE
	goto am
}
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bM, b, bN, O, P, ah, Q, bO, bP, n, E, bQ, bR, bS, F int32
	var ai, u, aj, G, ak, bT, al, am, j, bU, H, bV, bW, bX, an, ao int32
	var bY, ap, aq, ar, as, at, au, d, R, bZ, b0, g, S, T, av, aw int32
	var ax, U, b1, b2, ay, az, aA, b3, aB, b4, b5, aC, v, b6, b7, b8 int32
	var b9, aD, V, w, ca, cb, cc, cd, aE, aF, x, ce, cf, cg, ch, W int32
	var ci, X, aG, y, cj, ck, cl, cm, c, aH, I, cn, co, aI, aJ, Y int32
	var cp, cq, cr, cs, ct, aK, aL, cu, aM, cv, cw, aN, cx, aO, aP, cy int32
	var aQ, cz, cA, aR, aS, cB, Z, cC, z, aT, aU, cD, cE, cF, aV, h int32
	var cG, cH, aa, ab, aW, aX, aY, aZ, A, a0, q, a1, cI, o, a2, a3 int32
	var a4, a5, cJ, a6, cK, a7, cL, cM, a8, a9, ba, cN, bb, ac, cO, bc int32
	var cP, cQ, k, cR, bd, cS, be, cT, cU, bf, bg, bh, bi, cV, ad, cW int32
	var B, bj, bk, cX, cY, cZ, bl, i, c0, c1, ae, af, bm, bn, bo, bp int32
	var C, r, bq, br, J, bs, bt, bu, bv, bw, bx, by, bz, K, bA, bB int32
	var bC, e, f, bD, s, t, bE, bF, bG, bH, p, l, bI, bJ, L, bK int32
	var bL, D int32
	var c2, N int64
	_, _, _ = bS, bU, bX
	ag = 0
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bN = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == ag {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 57045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 106588
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, H+105968, b)
	a = m.M
b:
	au = m.G1
	Fn8790(m, au+57035, 896, au+1770)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
c:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		D = l
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		D = l
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		D = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = l
	goto d
F:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw != 0 {
		goto G
	}
	e = R
	f = 910
a:
	bD = m.G1
	Fn8790(m, bD+57035, f, bD+1770)
	a = m.M
	s = e
	t = 0
l:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if s == 0 {
		p = d
		l = t
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		p = d
		l = t
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		p = d
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = d
	l = t
	goto c
e:
	av = m.G1
	Fn8790(m, av+57035, S, av+1770)
	a = m.M
	p = T
	l = 0
	goto c
n:
	R = 0
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[187])))
	g = Fn8772(m, b0, R, R)
	a = m.M
	if g != 0 {
		goto F
	}
	S = 908
	T = d
	goto e
o:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+152))
	ap = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if ap != 0 {
		d = ap
		goto n
	}
	aq = 896
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		S = aq
		T = ar
		goto e
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	S = aq
	T = at
	goto e
H:
	if n == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[185])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[186])))
	if ak < 1 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bT != 36 {
		goto o
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[186]))) = am
	j = *(*int32)(unsafe.Add(a, uint32(al+979956+am<<2)+2868))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(j))) = N
	bU = m.Env.PyObject_Init(m, j, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto n
i:
	if l2 != 1 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	u = F
	goto f
j:
	Q = 0
	bO = m.G1
	bP = Fn8950(m, l3, l1+l2<<2, b+64, Q, b+60, l2, O, bO+57045, Q)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bP < Q {
		goto H
	}
	if l2 != 0 {
		u = n
		goto f
	}
	if n != 0 {
		u = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 57045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 106588
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+105968, b+32)
	a = m.M
	goto b
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
K:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), U)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ay == 0 {
		e = U
		f = 911
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ay
	b3 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aB {
		goto L
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aB + 1
L:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b5
	aC = 0
	v = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	aD = Fn8774(m, v+850920, aC, b6, d, b7, b8, b9)
	a = m.M
	if aD == 0 {
		e = aC
		f = 914
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	V = 0
	w = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[192])))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193])))
	aE = Fn8774(m, w+850936, V, ca, V, cb, cc, cd)
	a = m.M
	if aE == 0 {
		e = V
		f = 937
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	aF = 0
	x = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	W = Fn8774(m, x+850952, aF, ce, d, cf, cg, ch)
	a = m.M
	if W == 0 {
		e = aF
		f = 943
		goto a
	}
	ci = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = X
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	y = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[197])))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
	c = Fn8774(m, y+850968, 0, cj, d, ck, cl, cm)
	a = m.M
	if c == 0 {
		e = 0
		f = 999
		goto a
	}
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[199])))
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[200])))
	co = m.Env.PyObject_GetOptionalAttr(m, u, cn, b+64)
	a = m.M
	if co != 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aI {
		Y = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aI + 1
	Y = I
q:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[201])))
	cs = m.Env.PyDict_SetItem(m, cq, cr, u)
	a = m.M
	if 0 <= cs {
		goto O
	}
	e = c
	f = 1006
	goto a
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ != 0 {
		Y = aJ
		goto q
	}
	e = c
	f = 1005
	goto a
O:
	ct = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[202])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if aM == 0 {
		goto P
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, aL)
	a = m.M
	aN = cv
Q:
	if 0 <= aN {
		goto R
	}
	e = c
	f = 1007
	goto a
P:
	cw = m.Env.PyObject_SetAttr(m, c, aK, aL)
	a = m.M
	aN = cw
	goto Q
R:
	cx = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[203])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aQ == 0 {
		goto S
	}
	cz = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, aP)
	a = m.M
	aR = cz
T:
	if 0 <= aR {
		goto U
	}
	e = c
	f = 1008
	goto a
S:
	cA = m.Env.PyObject_SetAttr(m, c, aO, aP)
	a = m.M
	aR = cA
	goto T
U:
	aS = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[181])))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[204])))
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cB, Z, cC)
	a = m.M
	if z == 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		h = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	h = z
r:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = m.G32
	if cG == cH {
		goto W
	}
	A = h
	a0 = b + 68
	q = 0
	a1 = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	o = Fn8778(m, A, a0, a1)
	a = m.M
	if q == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if o != 0 {
		goto Y
	}
	e = c
	f = 1009
	goto a
V:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto t
	}
	cD = m.G20
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aU, cE)
	a = m.M
	if cF != 0 {
		goto Z
	}
	e = c
	f = 1009
	goto a
t:
	aV = Fn8788(m, Z)
	a = m.M
	if aV != 0 {
		h = aV
		goto r
	}
	e = c
	f = 1009
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
W:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aW {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	A = aa
	a0 = b + 64
	q = ab
	a1 = 2
	goto X
Y:
	cJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[205])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if a7 == 0 {
		goto ac
	}
	cL = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, o)
	a = m.M
	a8 = cL
ad:
	if 0 <= a8 {
		goto ae
	}
	bz = 1009
	K = o
af:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	bC = m.G1
	Fn8790(m, bC+57035, bz, bC+1770)
	a = m.M
	s = c
	t = 0
	goto l
ac:
	cM = m.Env.PyObject_SetAttr(m, c, a6, o)
	a = m.M
	a8 = cM
	goto ad
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	cN = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[206])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bc == 0 {
		goto ag
	}
	cP = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	k = cP
ah:
	if k != 0 {
		goto ai
	}
	e = c
	f = 1010
	goto a
ag:
	cQ = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	k = cQ
	goto ah
ai:
	cR = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[207])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if be == 0 {
		goto aj
	}
	cT = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = cT
ak:
	if 0 <= bf {
		goto al
	}
	bz = 1010
	K = k
	goto af
aj:
	cU = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = cU
	goto ak
al:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bi = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[181])))
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[208])))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ad, cW)
	a = m.M
	if B == 0 {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		i = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bj + 1
	i = B
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G32
	if c0 == c1 {
		goto an
	}
	C = i
	r = 0
	bq = b + 68
	br = -2147483646
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	J = Fn8778(m, C, bq, br)
	a = m.M
	if r == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if J != 0 {
		goto ap
	}
	e = c
	f = 1011
	goto a
am:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto A
	}
	cX = m.G20
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bk, cY)
	a = m.M
	if cZ != 0 {
		goto aq
	}
	e = c
	f = 1011
	goto a
A:
	bl = Fn8788(m, ad)
	a = m.M
	if bl != 0 {
		i = bl
		goto y
	}
	e = c
	f = 1011
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bm {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 1
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
as:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	C = ae
	r = af
	bq = b + 64
	br = 3
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
at:
	s = c
	t = c
	goto l
}
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, au, cb, C, av, R, aw, S, ax, cc, cd, T, ay, U, az int32
	var D, ce, cf, cg, ch, ci, aA, V, W, aB, cj, aC, aD, X, t, u int32
	var ck, cl, cm, cn, aE, co, aF, aG, aH, cp, Y, cq, x, aI, aJ, cr int32
	var cs, ct, aK, v, cu, Z, q, cv, aL, aa, aM, ab, aN, cw, ac, j int32
	var k, aO, cx, ad, cy, y, aP, aQ, cz, cA, cB, aR, g, cC, aS, cD int32
	var aT, cE, cF, l, E, aU, cG, cH, ae, af, aV, aW, aX, aY, p, h int32
	var aZ, a0, cI, r, a1, F, a2, a3, a4, a5, a6, a7, a8, a9, ag, ba int32
	var bb, bc, bd, be, bf, bg, bh, cJ, c, cK, s, cL, e, cM, cN, cO int32
	var z, ah, ai, bi, bj, aj, ak, bk, al, cP, am, bl, cQ, bm, an, bn int32
	var ao, ap, bo, bp, aq, bq, cR, d, G, cS, cT, br, H, bs, bt, bu int32
	var ar, bv, bw, I, bx, by, bz, bA, bB, bC, bD, bE, bF, as, w, bG int32
	var J, bH, bI, bJ, bK, bL, bM, i, cU, bN, cV, bO, cW, cX, f, K int32
	var bP, bQ, cY, cZ, bR, bS, at, bT, bU, bV, bW, bX, bY, bZ, n, b0 int32
	var o, L, b1, b2, N, b3, b4, A, O, c0, c1, c2, P, b5, b6, Q int32
	var b7, b8, b9, B int32
	var c3 int64
	_, _ = cg, c2
	ca = m.G0
	b = ca - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	c3 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	if l3 == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
		goto u
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto v
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 15406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29034
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, D+105968, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	b9 = m.G1
	Fn9133(m, b9+15401, 214, b9+3054)
	a = m.M
	B = 0
h:
	m.G0 = b + 80
	return B
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto g
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 15406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29034
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, O+105968, b+32)
	a = m.M
	goto f
O:
	A = t + 2
	goto d
P:
	A = t + 3
	goto d
i:
	co = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != aG {
		goto Q
	}
	aH = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[211])))
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[212])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cp, Y, cq)
	a = m.M
	if x == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		i = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	i = x
w:
	cU = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[213])))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bO == 0 {
		goto S
	}
	cW = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, i, bN)
	a = m.M
	f = cW
T:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto U
	}
	if 1073741823 < K {
		goto x
	}
	bP = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bR = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto k
	}
	at = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bU = at
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT
W:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if bR != 0 {
		o = bR
		goto e
	}
	n = 217
c:
	b0 = m.G1
	Fn9133(m, b0+15401, n, b0+3054)
	a = m.M
	o = 0
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		B = o
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		B = o
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		B = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = o
	goto h
y:
	aA = (2 - l2) & 3
	if aA == 0 {
		X = l2
		goto X
	}
	V = l2
	W = b + 56 + l2<<2
	aB = aA
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if cj == 0 {
		A = V
		goto d
	}
	aC = V + 1
	aD = aB + -1
	if aD != 0 {
		V = aC
		W = W + 4
		aB = aD
		goto Y
	}
	X = aC
X:
	if uint32(l2+1) < 3 {
		goto i
	}
	t = X
	u = b + 56 + X<<2
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if ck == 0 {
		A = t
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cl != 0 {
		goto aa
	}
	A = t + 1
	goto d
L:
	ch = m.G1
	ci = Fn9283(m, l3, av, b+64, b+56, l2, C, ch+15406)
	a = m.M
	if ci < 0 {
		goto f
	}
	goto y
u:
	if l2 != 2 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto i
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cc = m.G1
	cd = Fn9283(m, l3, av, b+64, b+56, l2, C, cc+15406)
	a = m.M
	if cd < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto y
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto v
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cm == 0 {
		goto O
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cn == 0 {
		goto P
	}
	aE = t + 4
	if aE != 2 {
		t = aE
		u = u + 16
		goto Z
	}
	goto i
z:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	n = bY
	goto c
Q:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Z = cu
af:
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	if q == 0 {
		goto ag
	}
	cv = m.G5
	if q != cv {
		goto ah
	}
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aL != 0 {
		Z = aL
		goto af
	}
	aa = 0
	ac = aa
	j = aa
	k = aa
ai:
	aO = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[211])))
	ad = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[212])))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ad, cy)
	a = m.M
	if y == 0 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		g = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	g = y
A:
	cC = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[215])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aT == 0 {
		goto ak
	}
	cE = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, g, aS)
	a = m.M
	l = cE
al:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto am
	}
	if 1073741823 < E {
		goto B
	}
	aU = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = m.G32
	if cG == cH {
		goto an
	}
	p = l
	h = 0
	aZ = b + 68
	a0 = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cI = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[216])))
	if r == 0 {
		goto ap
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
aq:
	F = m.Env.PyObject_Vectorcall(m, p, aZ, a0, r)
	a = m.M
	if h == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if F == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	ag = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= ba {
		w = ag
		goto F
	}
	bF = ba
	as = ag
ar:
	*(*int32)(unsafe.Add(a, uint32(as))) = bF + 1
	w = as
F:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ac
	if J == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		o = w
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		o = w
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		o = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = w
	goto e
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto G
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aJ, cs)
	a = m.M
	if ct != 0 {
		goto as
	}
	n = 217
	goto c
G:
	aK = Fn9140(m, Y)
	a = m.M
	if aK != 0 {
		i = aK
		goto w
	}
	n = 217
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aM + 1
at:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
au:
	cw = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	ac = q
	j = cw
	k = ab
	goto ai
b:
	bh = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bh != 0 {
		goto av
	}
	c = 0
aw:
	cK = m.G71
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = m.G34
	if c == s {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	if c == e {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	if -1 < cN {
		goto H
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cO&64 == 0 {
		goto H
	}
	if s == 0 {
		goto ax
	}
	z = 1
	if c == s {
		d = z
		goto a
	}
	if c == e {
		d = z
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ah != 0 {
		goto ay
	}
	ai = c
az:
	if ai == 0 {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if bi != s {
		ai = bi
		goto az
	}
	d = z
a:
	G = d
q:
	br = G
aB:
	if br == 0 {
		goto aC
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(v)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = bs
	if H == bs {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	ar = m.G14
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bv < 1073741824 {
		bF = bv
		as = ar
		goto ar
	}
	w = ar
	goto F
aj:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aD
	}
	cz = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aQ, cA)
	a = m.M
	if cB == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	aR = Fn9140(m, ad)
	a = m.M
	if aR == 0 {
		goto b
	}
	g = aR
	goto A
ak:
	cF = m.Env.PyObject_GetAttr(m, g, aS)
	a = m.M
	l = cF
	goto al
I:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto b
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if h == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto b
	}
	bg = h
	goto I
am:
	if 1073741823 < E {
		goto b
	}
	bb = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb == 0 {
		bg = g
		goto I
	}
	goto b
an:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	p = ae
	h = af
	aZ = b + 64
	a0 = 2
	goto ao
av:
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	c = cJ
	goto aw
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(v)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ac
	if I == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bB = 219
	if j == 0 {
		n = bB
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		n = bB
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	bE = 219
	if bD == 0 {
		bY = bE
		bZ = j
		goto z
	}
	n = bE
	goto c
H:
	cS = m.Env.PyErr_GivenExceptionMatches(m, c, s)
	a = m.M
	if cS != 0 {
		goto p
	}
	cT = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	br = cT
	goto aB
ax:
	bm = 1
	if c == e {
		d = bm
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if an == 0 {
		goto aG
	}
	bn = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if 1 <= bn {
		goto aH
	}
	G = 0
	goto q
aA:
	cP = m.G23
	if s == cP {
		d = z
		goto a
	}
	am = c
aI:
	if am == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if bl != e {
		am = bl
		goto aI
	}
	d = z
	goto a
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if !(1 <= bj) {
		G = 0
		goto q
	}
	aj = ah + 16
	ak = bj + -1
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = base.B2i32(bk == s) | base.B2i32(bk == e)
	if al != 0 {
		d = al
		goto a
	}
	if ak != 0 {
		aj = aj + 4
		ak = ak + -1
		goto aK
	}
	d = al
	goto a
aJ:
	cQ = m.G23
	G = base.B2i32(e == cQ)
	goto q
aG:
	aq = c
aL:
	if aq == 0 {
		goto aM
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if bq != e {
		aq = bq
		goto aL
	}
	d = bm
	goto a
aH:
	ao = an + 16
	ap = bn + -1
aN:
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	bp = base.B2i32(bo == e)
	if bo == e {
		d = bp
		goto a
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap + -1
		goto aN
	}
	d = bp
	goto a
aM:
	cR = m.G23
	d = base.B2i32(e == cR)
	goto a
S:
	cX = m.Env.PyObject_GetAttr(m, i, bN)
	a = m.M
	f = cX
	goto T
U:
	if !(K <= 1073741823) {
		n = 217
		goto c
	}
	bW = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	bX = 217
	if bW != 0 {
		n = bX
		goto c
	}
	bY = bX
	bZ = i
	goto z
}
func Fn9742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, L, bQ, z, ad, N, ae, O, af, P, ag, Q, ah, bR, bS int32
	var R, ai, S, aj, T, ak, U, al, A, bT, bU, bV, bW, bX, am, an int32
	var V, ao, W, bY, ap, aq, X, o, p, bZ, b0, b1, b2, ar, as, at int32
	var b3, b4, b5, c, b6, Y, b7, s, au, av, b8, b9, ca, aw, e, cb int32
	var ax, cc, ay, cd, ce, g, B, az, cf, cg, Z, aa, aA, aB, aC, aD int32
	var aE, q, f, aF, ch, l, aG, n, aH, aI, aJ, aK, aL, aM, ci, aN int32
	var cj, aO, ck, cl, aP, aQ, aR, cm, aS, cn, aT, co, cp, cq, cr, aU int32
	var aV, cs, aW, ct, aX, cu, cv, cw, cx, aY, cy, aZ, cz, a0, cA, cB int32
	var h, cC, a1, cD, a2, cE, cF, j, a3, a4, cG, a5, cH, a6, cI, cJ int32
	var a7, a8, a9, cK, ba, cL, bb, cM, cN, i, cO, bc, cP, bd, cQ, cR int32
	var k, be, bf, cS, bg, cT, bh, cU, cV, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, t, u, bs, bt, v, w, bu, bv, ab, ac, d, bw, r int32
	var C, bx, by, D, bz, bA, E, bB, bC, F, bD, bE, x, G, cW, cX int32
	var cY, H, bF, bG, I, bH, bI, J, bJ, bK, K, bL, bM, bN, y int32
	var bO, cZ, c0 int64
	_, _ = bV, cY
	bP = m.G0
	b = bP - 112
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	L = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 79536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29034
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+105968, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bN = m.G1
	Fn9627(m, bN+79526, 125, bN+3039)
	a = m.M
	y = 0
e:
	m.G0 = b + 112
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 79536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29034
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, G+105968, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto b
M:
	x = p + 3
	goto b
f:
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[220])))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[221])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if s == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	e = s
v:
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[222])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ay == 0 {
		goto O
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = cd
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < B {
		goto w
	}
	az = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G32
	if cf == cg {
		goto R
	}
	aE = b + 64 | 4
	q = g
	f = 0
	aF = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[223])))
	if l == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
U:
	n = m.Env.PyObject_Vectorcall(m, q, aE, aF, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if n != 0 {
		goto V
	}
	d = 126
a:
	bw = m.G1
	Fn9627(m, bw+79526, d, bw+3039)
	a = m.M
	r = 0
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		y = r
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		y = r
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = r
	goto e
A:
	am = 0
	an = (am - l2) & 3
	if an == am {
		X = l2
		goto W
	}
	V = b + 96 + l2<<2
	ao = an
	W = l2
X:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if bY == 0 {
		x = W
		goto b
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		V = V + 4
		ao = aq
		W = ap
		goto X
	}
	X = ap
W:
	if uint32(l2+-1) < 3 {
		goto f
	}
	o = b + 96 + X<<2
	p = X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bZ == 0 {
		x = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b0 != 0 {
		goto Z
	}
	x = p + 1
	goto b
I:
	bW = m.G1
	bX = Fn9728(m, l3, ad, b+64, b+96, l2, z, bW+79536)
	a = m.M
	if bX < 0 {
		goto c
	}
	goto A
r:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bR = m.G1
	bS = Fn9728(m, l3, ad, b+64, b+96, l2, z, bR+79536)
	a = m.M
	if bS < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto A
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b1 == 0 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b2 == 0 {
		goto M
	}
	ar = 4
	as = p + ar
	if as != ar {
		o = o + 16
		p = as
		goto Y
	}
	goto f
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto B
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, av, b9)
	a = m.M
	if ca != 0 {
		goto ai
	}
	d = 126
	goto a
B:
	aw = Fn9639(m, Y)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	d = 126
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	ce = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = ce
	goto P
n:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	goto a
o:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		d = w
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		d = w
		goto a
	}
	ab = v
	ac = w
	goto n
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt == 0 {
		ab = t
		ac = u
		goto n
	}
	d = u
	goto a
Q:
	if B <= 1073741823 {
		goto aj
	}
	d = 126
	goto a
R:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
al:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aE = b + 64
	q = Z
	f = aa
	aF = 3
	goto S
T:
	if f == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = q
	u = 126
	goto p
V:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[224])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aO == 0 {
		goto am
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, n)
	a = m.M
	aP = ck
an:
	if 0 <= aP {
		goto ao
	}
	v = n
	w = 126
	goto o
am:
	cl = m.Env.PyObject_SetAttr(m, c, aN, n)
	a = m.M
	aP = cl
	goto an
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[225])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aT == 0 {
		goto ap
	}
	co = m.G5
	cp = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, co)
	a = m.M
	aU = cp
aq:
	aV = 127
	if aU < 0 {
		d = aV
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[226])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aX == 0 {
		goto ar
	}
	cu = m.G5
	cv = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, cu)
	a = m.M
	aY = cv
as:
	if aY < 0 {
		d = aV
		goto a
	}
	cy = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[224])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a0 == 0 {
		goto at
	}
	cA = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	h = cA
au:
	if h != 0 {
		goto av
	}
	d = 128
	goto a
ap:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aS, cq)
	a = m.M
	aU = cr
	goto aq
ar:
	cw = m.G5
	cx = m.Env.PyObject_SetAttr(m, c, aW, cw)
	a = m.M
	aY = cx
	goto as
at:
	cB = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	h = cB
	goto au
av:
	cC = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[227])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a2 == 0 {
		goto aw
	}
	cE = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	j = cE
ax:
	if j != 0 {
		goto ay
	}
	v = h
	w = 128
	goto o
aw:
	cF = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	j = cF
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cG = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[227])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a6 == 0 {
		goto az
	}
	cI = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, j)
	a = m.M
	a7 = cI
aA:
	if 0 <= a7 {
		goto aB
	}
	t = j
	u = 128
	goto p
az:
	cJ = m.Env.PyObject_SetAttr(m, c, a5, j)
	a = m.M
	a7 = cJ
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[224])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bb == 0 {
		goto aC
	}
	cM = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	i = cM
aD:
	if i != 0 {
		goto aE
	}
	d = 129
	goto a
aC:
	cN = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	i = cN
	goto aD
aE:
	cO = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[228])))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bd == 0 {
		goto aF
	}
	cQ = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	k = cQ
aG:
	if k != 0 {
		goto aH
	}
	t = i
	u = 129
	goto p
aF:
	cR = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	k = cR
	goto aG
aH:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[228])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto aI
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, k)
	a = m.M
	bi = cU
aJ:
	if 0 <= bi {
		goto aK
	}
	v = k
	w = 129
	goto o
aI:
	cV = m.Env.PyObject_SetAttr(m, c, bg, k)
	a = m.M
	bi = cV
	goto aJ
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		r = bl
		goto z
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	r = bn
	goto z
aj:
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	br = 126
	if bq != 0 {
		d = br
		goto a
	}
	ab = e
	ac = br
	goto n
}
func Fn9743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, L, bQ, z, ad, N, ae, O, af, P, ag, Q, ah, bR, bS int32
	var R, ai, S, aj, T, ak, U, al, A, bT, bU, bV, bW, bX, am, an int32
	var V, ao, W, bY, ap, aq, X, o, p, bZ, b0, b1, b2, ar, as, at int32
	var b3, b4, b5, c, b6, Y, b7, s, au, av, b8, b9, ca, aw, e, cb int32
	var ax, cc, ay, cd, ce, g, B, az, cf, cg, Z, aa, aA, aB, aC, aD int32
	var aE, q, f, aF, ch, l, aG, n, aH, aI, aJ, aK, aL, aM, ci, aN int32
	var cj, aO, ck, cl, aP, aQ, aR, cm, aS, cn, aT, co, cp, cq, cr, aU int32
	var aV, cs, aW, ct, aX, cu, cv, cw, cx, aY, cy, aZ, cz, a0, cA, cB int32
	var h, cC, a1, cD, a2, cE, cF, j, a3, a4, cG, a5, cH, a6, cI, cJ int32
	var a7, a8, a9, cK, ba, cL, bb, cM, cN, i, cO, bc, cP, bd, cQ, cR int32
	var k, be, bf, cS, bg, cT, bh, cU, cV, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, t, u, bs, bt, v, w, bu, bv, ab, ac, d, bw, r int32
	var C, bx, by, D, bz, bA, E, bB, bC, F, bD, bE, x, G, cW, cX int32
	var cY, H, bF, bG, I, bH, bI, J, bJ, bK, K, bL, bM, bN, y int32
	var bO, cZ, c0 int64
	_, _ = bV, cY
	bP = m.G0
	b = bP - 112
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	L = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 79507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29034
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+105968, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bN = m.G1
	Fn9627(m, bN+79497, 133, bN+3039)
	a = m.M
	y = 0
e:
	m.G0 = b + 112
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 79507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29034
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, G+105968, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto b
M:
	x = p + 3
	goto b
f:
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[220])))
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[224])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if s == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	e = s
v:
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[229])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ay == 0 {
		goto O
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = cd
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < B {
		goto w
	}
	az = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G32
	if cf == cg {
		goto R
	}
	aE = b + 64 | 4
	q = g
	f = 0
	aF = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[223])))
	if l == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
U:
	n = m.Env.PyObject_Vectorcall(m, q, aE, aF, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if n != 0 {
		goto V
	}
	d = 134
a:
	bw = m.G1
	Fn9627(m, bw+79497, d, bw+3039)
	a = m.M
	r = 0
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		y = r
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		y = r
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = r
	goto e
A:
	am = 0
	an = (am - l2) & 3
	if an == am {
		X = l2
		goto W
	}
	V = b + 96 + l2<<2
	ao = an
	W = l2
X:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if bY == 0 {
		x = W
		goto b
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		V = V + 4
		ao = aq
		W = ap
		goto X
	}
	X = ap
W:
	if uint32(l2+-1) < 3 {
		goto f
	}
	o = b + 96 + X<<2
	p = X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bZ == 0 {
		x = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b0 != 0 {
		goto Z
	}
	x = p + 1
	goto b
I:
	bW = m.G1
	bX = Fn9728(m, l3, ad, b+64, b+96, l2, z, bW+79507)
	a = m.M
	if bX < 0 {
		goto c
	}
	goto A
r:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bR = m.G1
	bS = Fn9728(m, l3, ad, b+64, b+96, l2, z, bR+79507)
	a = m.M
	if bS < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto A
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b1 == 0 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b2 == 0 {
		goto M
	}
	ar = 4
	as = p + ar
	if as != ar {
		o = o + 16
		p = as
		goto Y
	}
	goto f
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto B
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, av, b9)
	a = m.M
	if ca != 0 {
		goto ai
	}
	d = 134
	goto a
B:
	aw = Fn9639(m, Y)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	d = 134
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	ce = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = ce
	goto P
n:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	goto a
o:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		d = w
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		d = w
		goto a
	}
	ab = v
	ac = w
	goto n
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt == 0 {
		ab = t
		ac = u
		goto n
	}
	d = u
	goto a
Q:
	if B <= 1073741823 {
		goto aj
	}
	d = 134
	goto a
R:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
al:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aE = b + 64
	q = Z
	f = aa
	aF = 3
	goto S
T:
	if f == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = q
	u = 134
	goto p
V:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[224])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aO == 0 {
		goto am
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, n)
	a = m.M
	aP = ck
an:
	if 0 <= aP {
		goto ao
	}
	v = n
	w = 134
	goto o
am:
	cl = m.Env.PyObject_SetAttr(m, c, aN, n)
	a = m.M
	aP = cl
	goto an
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[225])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aT == 0 {
		goto ap
	}
	co = m.G5
	cp = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, co)
	a = m.M
	aU = cp
aq:
	aV = 135
	if aU < 0 {
		d = aV
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[226])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aX == 0 {
		goto ar
	}
	cu = m.G5
	cv = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, cu)
	a = m.M
	aY = cv
as:
	if aY < 0 {
		d = aV
		goto a
	}
	cy = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[224])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a0 == 0 {
		goto at
	}
	cA = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	h = cA
au:
	if h != 0 {
		goto av
	}
	d = 136
	goto a
ap:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aS, cq)
	a = m.M
	aU = cr
	goto aq
ar:
	cw = m.G5
	cx = m.Env.PyObject_SetAttr(m, c, aW, cw)
	a = m.M
	aY = cx
	goto as
at:
	cB = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	h = cB
	goto au
av:
	cC = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[227])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a2 == 0 {
		goto aw
	}
	cE = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	j = cE
ax:
	if j != 0 {
		goto ay
	}
	v = h
	w = 136
	goto o
aw:
	cF = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	j = cF
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cG = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[227])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a6 == 0 {
		goto az
	}
	cI = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, j)
	a = m.M
	a7 = cI
aA:
	if 0 <= a7 {
		goto aB
	}
	t = j
	u = 136
	goto p
az:
	cJ = m.Env.PyObject_SetAttr(m, c, a5, j)
	a = m.M
	a7 = cJ
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[224])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bb == 0 {
		goto aC
	}
	cM = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	i = cM
aD:
	if i != 0 {
		goto aE
	}
	d = 137
	goto a
aC:
	cN = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	i = cN
	goto aD
aE:
	cO = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[228])))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bd == 0 {
		goto aF
	}
	cQ = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	k = cQ
aG:
	if k != 0 {
		goto aH
	}
	t = i
	u = 137
	goto p
aF:
	cR = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	k = cR
	goto aG
aH:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[228])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto aI
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, k)
	a = m.M
	bi = cU
aJ:
	if 0 <= bi {
		goto aK
	}
	v = k
	w = 137
	goto o
aI:
	cV = m.Env.PyObject_SetAttr(m, c, bg, k)
	a = m.M
	bi = cV
	goto aJ
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		r = bl
		goto z
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	r = bn
	goto z
aj:
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	br = 134
	if bq != 0 {
		d = br
		goto a
	}
	ab = e
	ac = br
	goto n
}
func Fn10066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, b, aJ, ck, J, aK, af, aL, ag, aM, ah, cl, cm, ai, aN, aj int32
	var aO, K, cn, co, cp, ak, cq, cr, aP, al, am, aQ, cs, aR, aS, an int32
	var v, w, ct, cu, cv, cw, aT, g, L, r, aU, cx, cy, s, aV, aW int32
	var cz, cA, e, ao, aX, aY, aZ, a0, ap, c, cB, a1, cC, cD, cE, a2 int32
	var cF, cG, a3, cH, a4, a5, a6, a7, t, a8, cI, cJ, aq, ar, a9, ba int32
	var cK, N, O, B, as, at, f, bb, bc, bd, o, P, cL, d, be, bf int32
	var bg, bh, au, av, cM, Q, C, bi, D, bj, bk, cN, p, bl, bm, bn int32
	var bo, cO, cP, u, bp, aw, bq, br, bs, bt, bu, bv, bw, ax, bx, by int32
	var bz, cQ, cR, q, bA, bB, cS, cT, n, bC, ay, bD, bE, bF, cU, cV int32
	var cW, cX, bG, bH, bI, bJ, bK, cY, az, aA, aB, R, S, cZ, c0, c1 int32
	var c2, c3, bL, bM, bN, bO, bP, bQ, T, bR, c4, c5, bS, U, V, E int32
	var W, X, Y, bT, bU, h, i, j, k, l, bV, bW, x, y, z, F int32
	var bX, bY, aC, bZ, b0, c6, aD, aE, b1, b2, b3, b4, A, aF, aG, b5 int32
	var b6, aH, aI, b7, Z, G, b8, b9, aa, ca, cb, ab, cc, cd, H, ac int32
	var c7, c8, c9, ad, ce, cf, ae, cg, ch, ci, I int32
	var da int64
	_, _, _, _ = cp, cE, c3, c9
	cj = m.G0
	b = cj - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	da = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto s
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 19389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29034
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, K+105968, b+32)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto j
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	ci = m.G1
	Fn9954(m, ci+19365, 201, ci+1036)
	a = m.M
	I = 0
e:
	m.G0 = b + 128
	return I
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 19389
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 29034
	c7 = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ac+105968, b+64)
	a = m.M
	goto c
T:
	H = v + 2
	goto b
U:
	H = v + 3
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	if L == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 2
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	s = m.Env.PyObject_VectorcallMethod(m, cy, b+96, int32(-2147483647), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if s != 0 {
		goto V
	}
	aH = g
	aI = 211
v:
	b7 = m.G1
	Fn9954(m, b7+19365, aI, b7+1036)
	a = m.M
	Z = aH
	G = 0
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		I = G
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		I = G
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		I = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = G
	goto e
x:
	aP = (2 - l2) & 3
	if aP == 0 {
		an = l2
		goto X
	}
	al = l2
	am = b + 112 + l2<<2
	aQ = aP
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if cs == 0 {
		H = al
		goto b
	}
	aR = al + 1
	aS = aQ + -1
	if aS != 0 {
		al = aR
		am = am + 4
		aQ = aS
		goto Y
	}
	an = aR
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = an
	w = b + 112 + an<<2
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if ct == 0 {
		H = v
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cu != 0 {
		goto aa
	}
	H = v + 1
	goto b
Q:
	ak = 0
	cq = m.G1
	cr = Fn10054(m, l3, aK, b+96, ak, b+112, l2, J, cq+19389, ak)
	a = m.M
	if cr < ak {
		goto c
	}
	goto x
r:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	goto f
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = 0
	cl = m.G1
	cm = Fn10054(m, l3, aK, b+96, ah, b+112, l2, J, cl+19389, ah)
	a = m.M
	if cm < ah {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
R:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	goto s
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cv == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cw == 0 {
		goto U
	}
	aT = v + 4
	if aT != 2 {
		v = aT
		w = w + 16
		goto Z
	}
	goto f
V:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[233])))
	e = m.Env.PyNumber_Add(m, s, cA)
	a = m.M
	if e != 0 {
		goto af
	}
	ao = 0
	U = ao
	V = ao
	E = s
	W = ao
	X = g
	Y = 211
y:
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto z
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if W == 0 {
		x = U
		y = V
		z = X
		F = Y
		goto g
	}
	h = U
	i = V
	j = W
	k = X
	l = Y
a:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		x = h
		y = i
		z = k
		F = l
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		x = h
		y = i
		z = k
		F = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = h
	y = i
	z = k
	F = l
g:
	bX = m.G1
	Fn9954(m, bX+19365, F, bX+1036)
	a = m.M
	if y == 0 {
		goto ag
	}
	aC = y
	bZ = x
	b0 = z
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = c6
	aE = aC
	b1 = 0
	b2 = bZ
	b3 = b0
ai:
	if 1073741823 < aD {
		goto A
	}
	b4 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	A = b2
	aF = b1
	aG = b3
B:
	if A == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	Z = aG
	G = aF
	goto W
m:
	bY = m.G1
	Fn9954(m, bY+19365, 215, bY+1036)
	a = m.M
	aC = c
	bZ = 0
	b0 = e
	goto ah
af:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	ap = m.Env.PyObject_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	if ap == -1 {
		aH = e
		aI = 212
		goto v
	}
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		aH = e
		aI = 213
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cB = m.G5
	if r == cB {
		a1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = a1 + 14684
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, a1+106228, b)
		a = m.M
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = m.G9
	cG = m.G1
	if a2 == cF {
		goto aj
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[234])))
	cH = m.G10
	if a2 != cH {
		goto ak
	}
aj:
	a4 = m.Env.PyDict_Size(m, r)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		B = r
		as = a4
		at = 1
		goto E
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + a6
	B = r
	as = a4
	at = a6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		goto m
	}
	f = B
	bb = as
	bc = at
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	o = bd
	P = 1
n:
	cL = Fn9937(m, f, bb, b+120, b+124, 0, bc)
	a = m.M
	switch cL + 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if o == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = 216
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if av == bg {
		R = au
		S = bh
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if cM == 0 {
		R = au
		S = bh
		goto h
	}
	Q = 216
	C = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if C == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bi = m.G5
	D = m.Env.PySlice_New(m, bi, C, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	if D == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	p = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if p == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
ao:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, cP, b+96, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto p
	}
	aw = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		br = aw
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto p
	}
	br = bq
ap:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if u == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bt = Fn10067(m, u, e)
	a = m.M
	if 0 <= bt {
		goto aq
	}
	U = d
	V = c
	E = u
	W = f
	X = e
	Y = 216
	goto y
H:
	f = t
	bb = 0
	bc = a7
	goto al
ak:
	if a3 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	a7 = 0
	t = m.Env.PyObject_VectorcallMethod(m, a3, b+96, int32(-2147483647), a7)
	a = m.M
	if t != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto m
i:
	B = N
	as = O
	at = 0
	goto E
ar:
	cK = m.Env.PyObject_GetIter(m, r)
	a = m.M
	N = cK
	O = 0
	goto i
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cI = m.G13
	if a8 == cI {
		goto H
	}
	cJ = m.G11
	if a8 == cJ {
		goto H
	}
	aq = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ar = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		N = aq
		O = ar
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		N = aq
		O = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	N = aq
	O = ar
	goto i
at:
	bS = 221
	if f != 0 {
		h = d
		i = c
		j = f
		k = e
		l = bS
		goto a
	}
	x = d
	y = c
	z = e
	F = bS
	goto g
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bQ <= T {
		goto J
	}
	if T <= bQ>>1 {
		goto J
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c4+T<<2))) = d
	o = d
	P = 0
	goto n
K:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = 1
	if (P|base.B2i32(bL == bO))&bP != 0 {
		o = d
		P = bP
		goto n
	}
	goto I
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = m.G1
	c1 = m.G16
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, c0+71074, b+16)
	a = m.M
	h = d
	i = c
	j = f
	k = e
	l = S
	goto a
M:
	if aA == 0 {
		h = az
		i = c
		j = f
		k = e
		l = aB
		goto a
	}
	U = az
	V = c
	E = aA
	W = f
	X = e
	Y = aB
	goto y
am:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	az = o
	aA = cY
	aB = 215
	goto M
an:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ <= 1073741823 {
		goto av
	}
	A = o
	aF = c
	aG = e
	goto B
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bt != 0 {
		goto I
	}
	bw = 218
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if bx == 0 {
		R = ax
		S = bw
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		R = ax
		S = bw
		goto h
	}
	bz = 218
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[235])))
	q = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	if q == 0 {
		h = d
		i = c
		j = f
		k = e
		l = bz
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bA + 1
aw:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	n = m.Env.PyObject_VectorcallMethod(m, cT, b+96, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto q
	}
	ay = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		bE = ay
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
ax:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if n == 0 {
		h = d
		i = c
		j = f
		k = e
		l = bz
		goto a
	}
	cU = m.G26
	if n == cU {
		goto P
	}
	cV = m.G14
	if n == cV {
		goto P
	}
	cW = m.G5
	if n != cW {
		goto ay
	}
P:
	cX = m.G26
	bL = base.B2i32(n == cX)
	goto K
ay:
	bG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bG {
		bL = bG
		goto K
	}
	az = d
	aA = n
	aB = 218
	goto M
av:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	aD = bK
	aE = c
	b1 = c
	b2 = o
	b3 = e
	goto ai
J:
	c5 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if c5 != -1 {
		o = d
		P = 0
		goto n
	}
	goto at
ag:
	A = x
	aF = 0
	aG = z
	goto B
}
func Fn10149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, aD, co, H, aE, X, aF, Y, aG, Z, cp, cq, aa, aH, ab int32
	var aI, I, cr, cs, ct, ac, cu, cv, aJ, ad, ae, aK, cw, aL, aM, af int32
	var s, t, cx, cy, cz, cA, aN, j, k, cB, ag, q, cC, aO, ah, aP int32
	var ai, aQ, cD, r, e, f, aR, aS, cE, cF, o, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, cG, cH, aj, a1, cI, cJ, p, a2, w, a3, x, a4, i int32
	var c, a5, cK, ak, cL, y, a6, a7, cM, cN, cO, a8, cP, a9, cQ, ba int32
	var cR, cS, g, bb, cT, cU, l, bc, al, bd, be, bf, bg, am, cV, bh int32
	var bi, z, cW, J, bj, bk, bl, bm, cX, cY, cZ, c0, c1, bn, d, c2 int32
	var c3, c4, c5, bo, c6, bp, an, bq, ao, ap, br, bs, aq, bt, c7, A int32
	var bu, ar, as, bv, c8, bw, at, u, c9, da, db, K, au, bx, av, by int32
	var dc, bz, aw, bA, dd, bB, B, ax, de, L, bC, bD, df, dg, N, bE int32
	var bF, bG, bH, bI, bJ, ay, O, bK, bL, bM, dh, az, bN, di, dj, C int32
	var bO, P, bP, bQ, bR, bS, bT, bU, aA, D, E, aB, bV, Q, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, v, R, b7, b8, b9, aC, n int32
	var ca, cb, cc, cd, h, S, ce, cf, T, cg, ch, F, U, dk, dl, dm int32
	var V, ci, cj, W, ck, cl, cm, G int32
	var dn int64
	_, _, _, _ = ct, c1, dg, dm
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	dn = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	if l3 == 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto G
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto H
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 77456
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 29034
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+105968, b+16)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	cm = m.G1
	Fn9954(m, cm+77431, 764, cm+1036)
	a = m.M
	G = 0
i:
	m.G0 = b + 96
	return G
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 77456
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 29034
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, U+105968, b+48)
	a = m.M
	goto g
X:
	F = s + 2
	goto c
Y:
	F = s + 3
	goto c
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ag = cB
Z:
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		goto aa
	}
	cC = m.G5
	if q != cC {
		goto ab
	}
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aO != 0 {
		ag = aO
		goto Z
	}
	ah = 0
	r = ah
	e = ah
	f = ah
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
ad:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	o = m.Env.PyObject_VectorcallMethod(m, cF, b+72, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if o == 0 {
		goto ae
	}
	if f == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	cG = m.G5
	if o != cG {
		goto af
	}
	cH = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[240])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		n = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[240])))
	n = cJ
b:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		h = n
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		h = n
		goto a
	}
	cc = o
	cd = n
ag:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	h = cd
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		G = h
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		G = h
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		G = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = h
	goto i
J:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		af = l2
		goto ah
	}
	ad = l2
	ae = b + 88 + l2<<2
	aK = aJ
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cw == 0 {
		F = ad
		goto c
	}
	aL = ad + 1
	aM = aK + -1
	if aM != 0 {
		ad = aL
		ae = ae + 4
		aK = aM
		goto ai
	}
	af = aL
ah:
	if uint32(l2+1) < 3 {
		goto j
	}
	s = af
	t = b + 88 + af<<2
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if cx == 0 {
		F = s
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cy != 0 {
		goto ak
	}
	F = s + 1
	goto c
U:
	ac = 0
	cu = m.G1
	cv = Fn10054(m, l3, aE, b+72, ac, b+88, l2, H, cu+77456, ac)
	a = m.M
	if cv < ac {
		goto g
	}
	goto J
G:
	if l2 != 2 {
		goto W
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	goto j
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = 0
	cp = m.G1
	cq = Fn10054(m, l3, aE, b+72, Z, b+88, l2, H, cp+77456, Z)
	a = m.M
	if cq < Z {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
V:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	goto H
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cz == 0 {
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cA == 0 {
		goto Y
	}
	aN = s + 4
	if aN != 2 {
		s = aN
		t = t + 16
		goto aj
	}
	goto j
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aQ + 1
aq:
	cD = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	e = cD
	f = ai
	goto ac
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto K
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b9 = m.G1
	Fn9954(m, b9+77431, R, b9+1036)
	a = m.M
	aC = 0
	if o == aC {
		h = aC
		goto a
	}
	n = aC
	goto b
L:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = r
	if Q == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if aA != 0 {
		v = aA
		R = aB
		goto k
	}
	b6 = m.G1
	Fn9954(m, b6+77431, aB, b6+1036)
	a = m.M
	h = 0
	goto a
v:
	if c == d {
		L = 1
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < c3 {
		goto x
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c4&64 == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c5)+84))
	if -1 < bo {
		goto M
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c6&64 == 0 {
		goto M
	}
	bp = 1
	if c == d {
		A = bp
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if an == 0 {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if 1 <= bq {
		goto as
	}
	bu = 0
at:
	L = bu
w:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if p == 0 {
		goto O
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if df == i {
		goto O
	}
	dg = m.Env.PyException_SetTraceback(m, p, i)
	a = m.M
O:
	N = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = p
	if N == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if L != 0 {
		goto au
	}
	ay = 0
	aA = ay
	D = ay
	E = ay
	aB = 768
	goto L
P:
	aA = i
	D = p
	E = c
	aB = 769
	goto L
af:
	cP = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[241])))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if ba == 0 {
		goto av
	}
	cR = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	g = cR
aw:
	if g == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	l = m.Env.PyObject_VectorcallMethod(m, cU, b+72, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto B
	}
	al = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		be = al
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto B
	}
	be = bd
ay:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if l == 0 {
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if am == 0 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if cV == 0 {
		goto R
	}
	bh = 775
	bi = m.G5
	z = m.Env.PySlice_New(m, bi, o, bi)
	a = m.M
	if z == 0 {
		v = l
		R = bh
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	J = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, z)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto S
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if J == 0 {
		v = l
		R = bh
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		n = J
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		n = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = J
	goto b
ae:
	p = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	if p != 0 {
		goto az
	}
	a2 = 0
	i = a2
	c = a2
C:
	a5 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[243])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[244])))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ak, cL)
	a = m.M
	if y == 0 {
		goto aA
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		d = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
	d = y
	goto v
az:
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a3 + 1
aB:
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if x == 0 {
		i = 0
		c = w
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		i = x
		c = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
	i = x
	c = w
	goto C
aA:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aC
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a7, cN)
	a = m.M
	if cO == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a8 = Fn9957(m, ak)
	a = m.M
	if a8 != 0 {
		d = a8
		goto v
	}
	goto P
av:
	cS = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	g = cS
	goto aw
Q:
	bn = m.G1
	Fn9954(m, bn+77431, 775, bn+1036)
	a = m.M
	n = 0
	goto b
R:
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = m.G1
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+71074, b)
	a = m.M
	v = l
	R = 775
	goto k
x:
	de = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	L = de
	goto w
M:
	if bo&67108864 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ar {
		goto aD
	}
	ax = 0
T:
	L = ax
	goto w
d:
	bu = A
	goto at
ar:
	aq = c
aE:
	if aq == 0 {
		goto aF
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if bt != d {
		aq = bt
		goto aE
	}
	A = bp
	goto d
as:
	ao = an + 16
	ap = bq + -1
aG:
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	bs = base.B2i32(br == d)
	if br == d {
		A = bs
		goto d
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap + -1
		goto aG
	}
	A = bs
	goto d
aF:
	c7 = m.G23
	A = base.B2i32(d == c7)
	goto d
aD:
	as = d + 16
	bv = ar
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c == c8 {
		goto aI
	}
	bw = bv + -1
	if bw != 0 {
		as = as + 4
		bv = bw
		goto aH
	}
	at = 0
aJ:
	u = *(*int32)(unsafe.Add(a, uint32(d+16+at<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+84))
	if -1 < da {
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if db&64 == 0 {
		goto e
	}
	K = 1
	if c == u {
		B = K
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if au == 0 {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bx < 1 {
		goto e
	}
	av = au + 16
	by = bx
aL:
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if dc == u {
		B = K
		goto f
	}
	bz = by + -1
	if bz == 0 {
		goto e
	}
	av = av + 4
	by = bz
	goto aL
aI:
	ax = 1
	goto T
f:
	ax = B
	goto T
aM:
	B = 0
	goto f
e:
	bB = at + 1
	if bB != ar {
		at = bB
		goto aJ
	}
	goto aM
aK:
	aw = c
aN:
	if aw == 0 {
		goto aO
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bA != u {
		aw = bA
		goto aN
	}
	B = K
	goto f
aO:
	dd = m.G23
	if u == dd {
		B = K
		goto f
	}
	goto e
au:
	O = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = bK
	if O == bK {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dh = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[240])))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		C = az
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[240])))
	C = dj
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(k)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = r
	if P == 0 {
		goto E
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto F
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if e == 0 {
		h = C
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		h = C
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU == 0 {
		cc = e
		cd = C
		goto ag
	}
	h = C
	goto a
}
func Fn10178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bO, b, bP, U, V, af, W, bQ, bR, k, x, bS, bT, bU, y int32
	var ag, c, z, ah, bV, X, bW, u, ai, A, bX, bY, bZ, aj, ak, al int32
	var b0, b1, b2, am, g, b3, an, b4, ao, b5, b6, ap, B, C, aq, b7 int32
	var ar, b8, as, b9, ca, d, cb, cc, cd, ce, at, Y, au, av, cf, aw int32
	var cg, ax, ch, ci, cj, ck, ay, az, aA, cl, cm, D, aB, aC, aD, aE int32
	var cn, aF, co, aG, cp, cq, e, cr, cs, ct, cu, aH, aI, cv, aJ, cw int32
	var aK, cx, cy, cz, cA, aL, aM, aN, cB, cC, E, aO, aP, aQ, aR, aS int32
	var aT, aU, F, p, aV, h, Z, cD, aW, aX, aa, aY, v, aZ, ab, a0 int32
	var i, ac, j, cE, a1, cF, a2, cG, cH, f, cI, cJ, cK, cL, a3, a4 int32
	var cM, a5, cN, a6, cO, cP, cQ, cR, a7, a8, a9, cS, cT, G, ba, bb int32
	var bc, bd, be, H, bf, bg, bh, bi, bj, bk, q, I, J, cU, cV, K int32
	var bl, bm, bn, bo, bp, bq, ad, L, br, N, bs, bt, bu, bv, bw, bx int32
	var O, by, bz, bA, P, bB, bC, bD, Q, bE, bF, R, S, l, n, o int32
	var bG, r, s, t, bH, bI, bJ, bK, T, bL, bM, bN, w int32
	var cW int64
	_, _, _ = bU, bZ, cV
	ae = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	bP = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == ae {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 64719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 106588
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, A+105968, b)
	a = m.M
b:
	bN = m.G1
	Fn9954(m, bN+64582, 1075, bN+1036)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
h:
	if s == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T == 0 {
		w = t
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		w = t
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = t
	goto c
a:
	bG = m.G1
	Fn9954(m, bG+64582, o, bG+1036)
	a = m.M
	r = l
	s = n
	t = 0
	goto h
d:
	l = 0
	n = R
	o = S
	goto a
D:
	R = 0
	S = 1077
	goto d
k:
	b3 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[247])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ao == 0 {
		goto Q
	}
	b5 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, g)
	a = m.M
	ap = b5
R:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < B {
		goto S
	}
	if 1073741823 < C {
		goto E
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	b7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[248])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if as == 0 {
		goto T
	}
	b9 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	d = b9
U:
	if d != 0 {
		goto V
	}
	F = 1079
l:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z
	if h == Z {
		goto W
	}
	cD = m.G5
	if h != cD {
		goto X
	}
W:
	if h == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a0 = 0
	i = a0
	ac = Z
	j = a0
Y:
	Fn10055(m, p, b+76, b+72, b+68)
	a = m.M
	cE = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[249])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a2 == 0 {
		goto Z
	}
	cG = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	f = cG
aa:
	if f != 0 {
		goto ab
	}
	L = 1084
n:
	br = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ac
	if N == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == bD {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	l = f
	n = d
	o = L
	goto a
ac:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto ad
	}
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, al, b1)
	a = m.M
	if b2 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	am = Fn9957(m, X)
	a = m.M
	if am == 0 {
		goto D
	}
	g = am
	goto k
ae:
	if k == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
u:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ah = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[243])))
	X = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[246])))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bV, X, bW)
	a = m.M
	if u == z {
		goto ac
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		g = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	g = u
	goto k
B:
	if l2 != 1 {
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto u
C:
	W = 0
	bQ = m.G1
	bR = Fn10054(m, l3, l1+l2<<2, b+56, W, b+52, l2, U, bQ+64719, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < W {
		goto ae
	}
	if l2 != 0 {
		c = k
		goto u
	}
	if k != 0 {
		c = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 64719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 106588
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, x+105968, b+32)
	a = m.M
	goto b
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	goto C
Q:
	b6 = m.Env.PyObject_SetAttr(m, c, an, g)
	a = m.M
	ap = b6
	goto R
F:
	if av == 0 {
		goto e
	}
	cf = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[248])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if ax == 0 {
		goto ah
	}
	ch = m.G5
	ci = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, ch)
	a = m.M
	ay = ci
ai:
	if 0 <= ay {
		goto aj
	}
	F = 1081
	goto l
S:
	Y = 1077
	if 1073741823 < C {
		R = B
		S = Y
		goto d
	}
	au = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		R = B
		S = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = B
	S = Y
	goto d
T:
	ca = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	d = ca
	goto U
V:
	cb = m.G26
	if d == cb {
		goto G
	}
	cc = m.G14
	if d == cc {
		goto G
	}
	cd = m.G5
	if d != cd {
		goto ak
	}
G:
	ce = m.G26
	av = base.B2i32(d == ce)
	goto F
ak:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= at {
		av = at
		goto F
	}
	F = 1080
	goto l
e:
	cn = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[249])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aG == 0 {
		goto al
	}
	cp = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	e = cp
am:
	if e != 0 {
		goto an
	}
	l = 0
	n = d
	o = 1084
	goto a
ah:
	cj = m.G5
	ck = m.Env.PyObject_SetAttr(m, c, aw, cj)
	a = m.M
	ay = ck
	goto ai
aj:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ao:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto H
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if D == 0 {
		F = 1082
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
al:
	cq = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	e = cq
	goto am
an:
	cr = m.G26
	if e == cr {
		goto I
	}
	cs = m.G14
	if e == cs {
		goto I
	}
	ct = m.G5
	if e != ct {
		goto ap
	}
I:
	cu = m.G26
	aI = base.B2i32(e == cu)
aq:
	if aI == 0 {
		goto f
	}
	cv = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[249])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aK == 0 {
		goto ar
	}
	cx = m.G5
	cy = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, cx)
	a = m.M
	aL = cy
as:
	if 0 <= aL {
		goto at
	}
	l = e
	n = d
	o = 1086
	goto a
ap:
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto aq
	}
	l = e
	n = d
	o = 1085
	goto a
f:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		r = e
		s = d
		t = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	r = e
	s = d
	t = aU
	goto h
ar:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aJ, cz)
	a = m.M
	aL = cA
	goto as
at:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
au:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	E = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if E == 0 {
		l = e
		n = d
		o = 1087
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
X:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY + 1
av:
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v != 0 {
		goto aw
	}
	ab = 0
K:
	i = ab
	ac = h
	j = aa
	goto Y
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		ab = v
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	ab = v
	goto K
Z:
	cH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	f = cH
	goto aa
ab:
	cI = m.G26
	if f == cI {
		goto L
	}
	cJ = m.G14
	if f == cJ {
		goto L
	}
	cK = m.G5
	if f != cK {
		goto ax
	}
L:
	cL = m.G26
	a4 = base.B2i32(f == cL)
ay:
	if a4 == 0 {
		goto g
	}
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[249])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto az
	}
	cO = m.G5
	cP = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, cO)
	a = m.M
	a7 = cP
aA:
	if 0 <= a7 {
		goto aB
	}
	L = 1086
	goto n
ax:
	a3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto ay
	}
	L = 1085
	goto n
g:
	be = *(*int32)(unsafe.Add(a, uint32(p)+92))
	H = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	if H == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if cU == q {
		goto M
	}
	cV = m.Env.PyException_SetTraceback(m, J, q)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = J
	if K == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	l = f
	n = d
	o = F
	goto a
az:
	cQ = m.G5
	cR = m.Env.PyObject_SetAttr(m, c, a5, cQ)
	a = m.M
	a7 = cR
	goto aA
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aC:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	G = m.Env.PyObject_VectorcallMethod(m, cT, b+56, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if G == 0 {
		L = 1087
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
}
func Fn10597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b3, b, aq, ar, c, b4, V, W, as, at, au, b5, b6, g, av int32
	var aw, ax, ay, az, aA, aB, aC, H, aD, d, I, X, aE, aF, b7, Y int32
	var w, Z, e, f, aG, aH, aI, aJ, b8, b9, x, aK, aL, aa, aM, aN int32
	var aO, ca, ab, cb, y, aP, cc, aQ, aR, cd, ce, cf, aS, J, aT, cg int32
	var ac, z, aU, ch, ci, A, cj, ad, j, ck, aV, ae, aW, af, aX, cl int32
	var k, l, n, aY, cm, ag, cn, B, aZ, a0, co, cp, cq, a1, ah, a2 int32
	var h, cr, a3, cs, a4, ct, cu, i, cv, cw, cx, a5, cy, cz, o, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, K, C, cA int32
	var cB, cC, cD, ai, aj, cE, p, cF, bk, cG, bl, cH, cI, q, bm, bn int32
	var bo, bp, bq, cJ, cK, cL, r, br, cM, cN, D, bs, bt, bu, bv, bw int32
	var E, bx, cO, cP, ak, al, am, by, bz, bA, bB, bC, an, ao, ap, s int32
	var t, L, N, bD, bE, O, bF, bG, P, bH, bI, Q, bJ, bK, bL, bM int32
	var bN, bO, bP, F, u, v, bQ, bR, bS, bT, R, bU, bV, bW, bX, bY int32
	var bZ, S, cQ, cR, cS, T, cT, cU, cV, b0, b1, b2, G int32
	var cW int64
	_, _ = cS, cV
	U = 0
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	aq = 1
	if aq < l2 {
		goto Q
	}
	ar = aq
R:
	c = m.Env.PyTuple_FromArray(m, l1+4, ar+-1)
	a = m.M
	if c == 0 {
		G = U
		goto c
	}
	b4 = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto a
	}
	if V == 0 {
		goto v
	}
	if l2 == 0 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
S:
	at = 1
	if l2 < at {
		goto U
	}
	au = at
V:
	b5 = m.G1
	b6 = Fn10598(m, l3, l1+l2<<2, b+56, b+52, au, V, b5+40552)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b6 < 0 {
		goto W
	}
	if 0 < l2 {
		d = g
		goto d
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto X
	}
	aw = l2
	ax = av
Y:
	if g == 0 {
		goto w
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto Y
	}
	aA = ay
X:
	if uint32(l2+6) < 7 {
		d = g
		goto d
	}
	aB = aA + -1
Z:
	if g == 0 {
		goto w
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto Z
	}
	d = g
d:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		aF = X
		goto aa
	}
	aE = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = aE
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b7 < 1 {
		ak = aF
		al = 0
		am = I
		goto x
	}
	Y = 0
	w = Y
	Z = Y
	e = Y
ab:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+Z<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ac:
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, b9, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if x != 0 {
		goto ae
	}
	s = 0
	t = aa
	L = e
	N = 27
f:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if s == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bP = m.G1
	Fn10542(m, bP+40538, N, bP+3015)
	a = m.M
	F = 0
	u = f
	v = L
A:
	if u == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if v == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		G = F
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = F
c:
	m.G0 = b + 80
	return G
Q:
	ar = l2
	goto R
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto B
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	b2 = m.G1
	Fn10542(m, b2+40538, 25, b2+3015)
	a = m.M
	G = U
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 40552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 106588
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, T+105968, b+32)
	a = m.M
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 40552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 106588
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, S+105968, b)
	a = m.M
	goto a
W:
	if g == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
v:
	if l2 < 1 {
		goto af
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	d = H
	goto d
U:
	au = l2
	goto V
o:
	Fn10547(m, A, l, k, n)
	a = m.M
	s = an
	t = ao
	L = e
	N = ap
	goto f
C:
	an = C
	ao = 0
	ap = bC
	goto o
x:
	if 1073741823 < ak {
		goto D
	}
	by = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		F = bz
		u = al
		v = am
		goto A
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	F = bB
	u = al
	v = am
	goto A
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cP
	al = f
	am = E
	goto x
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aO = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[253])))
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[254])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ab, cb)
	a = m.M
	if y == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP < 1073741824 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cc = m.G5
	if y != cc {
		goto p
	}
	E = e
q:
	bx = Z + 1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx < cO {
		w = f
		Z = bx
		e = E
		goto ab
	}
	goto ah
p:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ad = cj
ak:
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	if j == 0 {
		goto al
	}
	ck = m.G5
	if j != ck {
		goto am
	}
al:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aV != 0 {
		ad = aV
		goto ak
	}
	ae = 0
	k = ae
	l = ae
	n = ae
an:
	aY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[253])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[254])))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ag, cn)
	a = m.M
	if B == 0 {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	h = B
aq:
	cr = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[255])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a4 == 0 {
		goto ar
	}
	ct = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	i = ct
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto at
	}
	K = h
r:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	Fn10531(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10531(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	cB = m.G4
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = Fn10541(m, A, cC)
	a = m.M
	if cD != 0 {
		goto au
	}
	bC = 30
	goto C
F:
	if 1073741823 < ac {
		goto G
	}
	aU = ac + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ch = m.G5
	if z != ch {
		goto p
	}
	E = e
	goto q
ai:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto H
	}
	cd = m.G20
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aR, ce)
	a = m.M
	if cf != 0 {
		goto av
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = aS
aw:
	s = 0
	t = aT
	L = e
	N = 28
	goto f
aj:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	ac = aQ
	z = y
	goto F
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = cg
	z = J
	goto F
H:
	J = Fn10559(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if J != 0 {
		goto ax
	}
	aT = aa
	goto aw
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ci = m.G5
	if z == ci {
		E = e
		goto q
	}
	goto p
am:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aW + 1
ay:
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
az:
	cl = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = af
	n = cl
	goto an
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cN, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if D != 0 {
		goto aB
	}
	s = 0
	t = bu
	L = r
	N = 33
	goto f
ao:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto J
	}
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, a0, cp)
	a = m.M
	if cq != 0 {
		goto aC
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	K = a1
	goto r
J:
	ah = Fn10559(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	a2 = 0
	if ah == a2 {
		K = a2
		goto r
	}
	h = ah
	goto aq
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cu = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	i = cu
	goto as
at:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+87)))
	if cw&16 == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a5 == 0 {
		goto K
	}
	cy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	o = cy
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	if o != 0 {
		goto aE
	}
	K = h
	goto r
K:
	cz = m.Env.PyObject_GetAttr(m, h, i)
	a = m.M
	o = cz
	goto aD
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	if e == ba {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	if l == bd {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if n == 0 {
		r = o
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		r = o
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		r = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = o
	goto b
au:
	ai = m.G1
	Fn10542(m, ai+40538, 30, ai+3015)
	a = m.M
	Fn10543(m, A, b+68, b+72, b+76)
	a = m.M
	aj = 32
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[256])))
	p = Fn10544(m, cE)
	a = m.M
	if p == 0 {
		bC = aj
		goto C
	}
	cF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[255])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bl == 0 {
		goto aF
	}
	cH = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, f, bk)
	a = m.M
	q = cH
aG:
	if q == 0 {
		an = C
		ao = p
		ap = aj
		goto o
	}
	bm = Fn10599(m, p, q)
	a = m.M
	if bm != 0 {
		goto aH
	}
	an = q
	ao = p
	ap = aj
	goto o
aF:
	cI = m.Env.PyObject_GetAttr(m, f, bk)
	a = m.M
	q = cI
	goto aG
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	Fn10531(m, e)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10531(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10531(m, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10531(m, cL)
	a = m.M
	Fn10547(m, A, l, k, n)
	a = m.M
	r = bm
	goto b
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	E = r
	goto q
}
func Fn12038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aL, cw, K, aM, aa, aN, ab, aO, cx, cy, ac, aP, ad, aQ int32
	var L, cz, cA, cB, cC, cD, aR, ae, af, aS, cE, aT, aU, ag, B, C int32
	var cF, cG, cH, cI, aV, aW, d, c, cJ, ah, cK, E, aX, aY, cL, cM int32
	var cN, aZ, r, a0, a1, a2, cO, N, a3, cP, a4, cQ, a5, cR, cS, h int32
	var ai, aj, cT, a6, cU, a7, cV, cW, s, a8, a9, ba, bb, bc, bd, cX int32
	var be, O, P, cY, cZ, c0, bf, g, c1, Q, c2, c3, c4, bg, i, bh int32
	var c5, c6, bi, F, c7, c8, bj, bk, bl, bm, bn, G, bo, bp, bq, br int32
	var bs, c9, da, H, bt, bu, D, bv, bw, bx, db, by, dc, bz, dd, de int32
	var j, ak, al, df, bA, dg, bB, dh, di, t, bC, bD, bE, bF, bG, bH int32
	var dj, R, dk, bI, dl, dm, k, am, S, dn, bJ, do, bK, dp, dq, u int32
	var T, bL, bM, bN, bO, dr, bP, ds, dt, l, an, ao, du, bQ, dv, bR int32
	var dw, dx, v, bS, bT, bU, bV, bW, bX, dy, bY, dz, bZ, dA, dB, n int32
	var ap, U, dC, b0, dD, b1, dE, dF, w, b2, b3, b4, b5, V, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aq, ar, as, at, ci, au int32
	var av, aw, ax, o, p, cj, ay, x, y, z, A, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, ck, aK, cl, e, f, cm, cn, q, W, co int32
	var cp, I, X, dG, dH, dI, Y, cq, cr, Z, cs, ct, cu, J int32
	var dJ int64
	_, _ = cB, dI
	cv = m.G0
	b = cv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aL = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	dJ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	if l3 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto m
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto n
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 29034
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, L+105968, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cu = m.G1
	Fn11719(m, cu+81525, 708, cu+1278)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29034
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, X+105968, b+32)
	a = m.M
	goto e
M:
	I = B + 2
	goto d
N:
	I = B + 3
	goto d
h:
	aW = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[259])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[260])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ah, cK)
	a = m.M
	if E == 0 {
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		r = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
	r = E
o:
	a0 = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if a0 != -1 {
		goto P
	}
	au = r
	av = 0
	aw = 709
p:
	ax = 0
	aE = ax
	aF = au
	aG = ax
	aH = ax
	aI = av
	aJ = aw
q:
	Fn11678(m, aF)
	a = m.M
	Fn11678(m, aE)
	a = m.M
	Fn11678(m, aG)
	a = m.M
	Fn11678(m, aI)
	a = m.M
	Fn11678(m, aH)
	a = m.M
	ck = m.G1
	Fn11719(m, ck+81525, aJ, ck+1278)
	a = m.M
	aK = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cl == aK {
		q = aK
		goto i
	}
	e = aK
	f = cl
a:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		q = e
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		q = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		J = q
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		J = q
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		J = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	J = q
	goto g
r:
	aR = (2 - l2) & 3
	if aR == 0 {
		ag = l2
		goto Q
	}
	ae = l2
	af = b + 64 + l2<<2
	aS = aR
R:
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if cE == 0 {
		I = ae
		goto d
	}
	aT = ae + 1
	aU = aS + -1
	if aU != 0 {
		ae = aT
		af = af + 4
		aS = aU
		goto R
	}
	ag = aT
Q:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = ag
	C = b + 64 + ag<<2
S:
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if cF == 0 {
		I = B
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cG != 0 {
		goto T
	}
	I = B + 1
	goto d
J:
	cC = m.G1
	cD = Fn11904(m, l3, aM, b+80, b+64, l2, K, cC+81683)
	a = m.M
	if cD < 0 {
		goto e
	}
	goto r
m:
	if l2 != 2 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto h
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	cx = m.G1
	cy = Fn11904(m, l3, aM, b+80, b+64, l2, K, cx+81683)
	a = m.M
	if cy < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto n
T:
	cH = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cH == 0 {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cI == 0 {
		goto N
	}
	aV = B + 4
	if aV != 2 {
		B = aV
		C = C + 16
		goto S
	}
	goto h
k:
	aE = az
	aF = 0
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	goto q
c:
	az = 0
	aA = x
	aB = y
	aC = z
	aD = A
	goto k
s:
	ay = 0
	x = ay
	y = ay
	z = ay
	A = 709
	goto c
O:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto Y
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aY, cM)
	a = m.M
	if cN == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aZ = Fn11726(m, ah)
	a = m.M
	if aZ == 0 {
		goto s
	}
	r = aZ
	goto o
b:
	cj = 0
	x = cj
	y = cj
	z = o
	A = p
	goto c
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if a0 != 0 {
		goto Z
	}
	cO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[261])))
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
aa:
	if c != 0 {
		e = N
		f = c
		goto a
	}
	q = N
	goto i
Z:
	cP = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[262])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a5 == 0 {
		goto ab
	}
	cR = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	h = cR
ac:
	ai = 711
	aj = 0
	if h == aj {
		o = aj
		p = ai
		goto b
	}
	cT = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[262])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a7 == 0 {
		goto ad
	}
	cV = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, d, a6)
	a = m.M
	s = cV
ae:
	if s == 0 {
		au = h
		av = aj
		aw = ai
		goto p
	}
	a8 = 0
	a9 = Fn11925(m, h, s)
	a = m.M
	if a9 < a8 {
		aq = s
		ar = h
		as = a8
		at = ai
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if a9 == 0 {
		goto af
	}
	cX = m.G1
	be = 713
	O = 0
	P = m.Env.PyObject_Str(m, c)
	a = m.M
	if P == O {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[263])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c0 = m.G33
	if cZ == c0 {
		g = P
		goto ag
	}
	bf = Fn11905(m, P, cY)
	a = m.M
	if bf == 0 {
		goto w
	}
	g = bf
ag:
	c1 = m.G1
	Q = m.Env.PyObject_Str(m, d)
	a = m.M
	if Q == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[263])))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c4 = m.G33
	if c3 == c4 {
		i = Q
		goto ah
	}
	bg = Fn11905(m, Q, c2)
	a = m.M
	if bg == 0 {
		goto x
	}
	i = bg
ah:
	bh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	F = 712
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = 25
	bl = 31
	bm = 2
	bn = 7
	G = Fn11948(m, b+80, 4, c7+c8+33, bj<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bj)>>(uint(bm)%32))&bn|(bi<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bi)>>(uint(bm)%32))&bn))
	a = m.M
	if G == 0 {
		x = g
		y = O
		z = i
		A = F
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	H = Fn11712(m, da, b+76, -2147483647)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if H == 0 {
		o = bs
		p = F
		goto b
	}
	D = 0
	Fn11753(m, H, D, D, D)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		o = D
		p = F
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		o = D
		p = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bx = 0
	x = bx
	y = bx
	z = D
	A = F
	goto c
ab:
	cS = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	h = cS
	goto ac
ad:
	cW = m.Env.PyObject_GetAttr(m, d, a6)
	a = m.M
	s = cW
	goto ae
l:
	ci = 0
	aE = aq
	aF = ar
	aG = ci
	aH = ci
	aI = as
	aJ = at
	goto q
w:
	ch = 0
	x = ch
	y = O
	z = ch
	A = be
	goto c
x:
	x = g
	y = O
	z = 0
	A = be
	goto c
af:
	db = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[266])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bz == 0 {
		goto ai
	}
	dd = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	j = dd
aj:
	ak = 714
	al = 0
	if j == al {
		o = al
		p = ak
		goto b
	}
	df = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[266])))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bB == 0 {
		goto ak
	}
	dh = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, bA)
	a = m.M
	t = dh
al:
	if t == 0 {
		b2 = j
		b3 = al
		b4 = ak
		goto B
	}
	bC = 0
	bD = Fn11925(m, j, t)
	a = m.M
	if bD < bC {
		cd = j
		ce = t
		cf = bC
		cg = ak
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bD == 0 {
		goto am
	}
	dk = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[266])))
	if R == 0 {
		goto an
	}
	dl = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	k = dl
ao:
	am = 715
	S = 0
	if k == S {
		o = S
		p = am
		goto b
	}
	dn = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[266])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bK == 0 {
		goto ap
	}
	dp = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	u = dp
aq:
	if u != 0 {
		goto ar
	}
	x = 0
	y = k
	z = S
	A = am
	goto c
ai:
	de = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	j = de
	goto aj
ak:
	di = m.Env.PyObject_GetAttr(m, d, bA)
	a = m.M
	t = di
	goto al
C:
	az = cd
	aA = 0
	aB = ce
	aC = cf
	aD = cg
	goto k
as:
	ca = m.G14
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		e = ca
		f = c
		goto a
	}
	cc = m.G14
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	e = cc
	f = c
	goto a
at:
	V = Fn12012(m, n, w)
	a = m.M
	if V == 0 {
		aq = n
		ar = w
		as = U
		at = ap
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		e = V
		f = c
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		e = V
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = V
	f = c
	goto a
B:
	b5 = 0
	az = b2
	aA = b5
	aB = b5
	aC = b3
	aD = b4
	goto k
am:
	dr = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[267])))
	if R == 0 {
		goto au
	}
	ds = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	l = ds
av:
	an = 716
	ao = 0
	if l == ao {
		o = ao
		p = an
		goto b
	}
	du = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[267])))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bR == 0 {
		goto aw
	}
	dw = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	v = dw
ax:
	if v == 0 {
		au = l
		av = ao
		aw = an
		goto p
	}
	bS = 0
	bT = Fn11925(m, l, v)
	a = m.M
	if bT < bS {
		aq = v
		ar = l
		as = bS
		at = an
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if bT == 0 {
		goto as
	}
	dy = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[267])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bZ == 0 {
		goto ay
	}
	dA = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	n = dA
az:
	ap = 717
	U = 0
	if n == U {
		o = U
		p = ap
		goto b
	}
	dC = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[267])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if b1 == 0 {
		goto aA
	}
	dE = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	w = dE
aB:
	if w != 0 {
		goto at
	}
	b2 = n
	b3 = U
	b4 = ap
	goto B
an:
	dm = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	k = dm
	goto ao
ap:
	dq = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	u = dq
	goto aq
ar:
	T = Fn12012(m, k, u)
	a = m.M
	if T == 0 {
		cd = u
		ce = k
		cf = S
		cg = am
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		e = T
		f = c
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		e = T
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = T
	f = c
	goto a
au:
	dt = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	l = dt
	goto av
aw:
	dx = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	v = dx
	goto ax
ay:
	dB = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	n = dB
	goto az
aA:
	dF = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	w = dF
	goto aB
}
func Fn12131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bT, b, bU, Z, aa, at, bV, bW, j, O, bX, bY, bZ, P, au int32
	var k, ab, b0, av, b1, aw, b2, Q, b3, b4, b5, ax, ay, b6, e, ac int32
	var b7, c, b8, b9, ca, az, aA, aB, R, ad, cb, cc, cd, aC, aD, ce int32
	var cf, f, aE, aF, aG, aH, cg, aI, ae, ch, ci, aJ, S, aK, aL, aM int32
	var aN, l, cj, ck, cl, aO, aP, aQ, T, af, cm, cn, co, aR, aS, cp int32
	var cq, ag, aT, aU, cr, s, aV, cs, t, ah, ct, cu, n, aW, aX, ai int32
	var aY, aZ, a0, a1, a2, aj, cv, v, a3, w, a4, a5, cw, a6, a7, a8 int32
	var cx, cy, cz, cA, cB, a9, ba, bb, bc, bd, d, be, cC, bf, cD, bg int32
	var cE, cF, g, bh, ak, cG, bi, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, U, cS, cT, u, h, al, bj, bk, bl, bm, cU, am, bn, bo int32
	var bp, bq, cV, cW, cX, cY, i, br, bs, bt, cZ, c0, x, bu, bv, c1 int32
	var c2, bw, c3, c4, bx, an, by, bz, y, ao, ap, aq, bA, bB, z, A int32
	var bC, B, C, D, E, V, bD, bE, F, G, H, W, X, bF, bG, bH int32
	var ar, I, J, K, L, bI, bJ, o, p, q, r, bK, bL, bM, bN, bO int32
	var bP, Y, bQ, bR, bS, N int32
	var c5 int64
	_, _, _ = bZ, b5, cB
	as = 0
	bT = m.G0
	b = bT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	bU = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	if l3 == as {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 40908
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 106588
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, Q+105968, b+16)
	a = m.M
a:
	bS = m.G1
	Fn11719(m, bS+40816, 1969, bS+1278)
	a = m.M
	N = 0
b:
	m.G0 = b + 96
	return N
r:
	ac = 0
	if e != 0 {
		goto Q
	}
	z = ac
	A = 1970
c:
	bC = 0
	B = z
	C = A
	D = bC
	E = bC
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e:
	F = E
	G = D
	H = B
	W = C
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	bH = m.G1
	Fn11719(m, bH+40816, W, bH+1278)
	a = m.M
	ar = 0
	if e == ar {
		o = ar
		p = F
		q = G
		r = H
		goto h
	}
	I = ar
	J = F
	K = G
	L = H
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		o = I
		p = J
		q = K
		r = L
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		o = I
		p = J
		q = K
		r = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = I
	p = J
	q = K
	r = L
h:
	if r == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		N = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		N = o
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		N = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = o
	goto b
R:
	b6 = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	e = b6
	goto r
S:
	if j == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[269])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == ab {
		goto R
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	e = b2
	goto r
p:
	if l2 != 1 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	k = P
	goto l
q:
	bV = m.G1
	bW = Fn11904(m, l3, l1+l2<<2, b+72, b+68, l2, Z, bV+40908)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW < 0 {
		goto S
	}
	if l2 != 0 {
		k = j
		goto l
	}
	if j != 0 {
		k = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 40908
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 106588
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, O+105968, b+48)
	a = m.M
	goto a
O:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto q
Q:
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != b7 {
		goto V
	}
	if c != 0 {
		goto W
	}
	b8 = m.G1
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+52740)
	a = m.M
	z = ac
	A = 1972
	goto c
V:
	if c != 0 {
		goto X
	}
	cj = m.G1
	ck = m.G6
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+52740)
	a = m.M
	z = ac
	A = 1974
	goto c
W:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = b + 76
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[270])))
	ad = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[271])))
	if ad != cb {
		goto Z
	}
	aC = 24
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(R+aC)))
	if aD == 0 {
		goto t
	}
	ce = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, aA, -2147483646, 0)
	a = m.M
	f = ce
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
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
	aG = 1972
	if f != 0 {
		goto ac
	}
	z = 0
	A = aG
	goto c
t:
	cf = m.Env.PyObject_VectorcallDict(m, R, aA, int32(-2147483646), int32(0))
	a = m.M
	f = cf
	goto ab
Z:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cc&8 == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aC = cd
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		aI = f
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = cg
ad:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[272])))
	aJ = m.Env.PyObject_VectorcallMethod(m, ci, b+72, int32(-2147483647), ae)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == ae {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	if aJ != 0 {
		I = aJ
		J = l
		K = l
		L = l
		goto s
	}
	B = l
	C = aG
	D = l
	E = l
	goto d
X:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = b + 76
	aQ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[270])))
	af = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[271])))
	if af != cm {
		goto af
	}
	aR = 24
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(T+aR)))
	if aS == 0 {
		goto w
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, aP, -2147483646, 0)
	a = m.M
	ag = cp
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		s = ag
		goto ai
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	s = cr
ai:
	if s != 0 {
		goto ak
	}
	z = 0
	A = 1974
	goto c
w:
	cq = m.Env.PyObject_VectorcallDict(m, T, aP, int32(-2147483646), int32(0))
	a = m.M
	ag = cq
	goto ah
af:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cn&8 == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aR = co
	goto ag
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		t = s
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = cs
al:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[273])))
	n = m.Env.PyObject_VectorcallMethod(m, cu, b+72, int32(-2147483647), ah)
	a = m.M
	if t == ah {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	if n == 0 {
		a1 = 0
		F = a0
		G = a1
		H = a1
		W = 1974
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if aj == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cv == 0 {
		goto y
	}
	v = m.Env.PyLong_FromSsize_t(m, int32(30))
	a = m.M
	if v == 0 {
		goto o
	}
	a3 = m.G5
	w = m.Env.PySlice_New(m, a3, v, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if w == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a6 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, n, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a6 != 0 {
		goto am
	}
	ba = 0
	bb = 1974
an:
	y = n
	ao = ba
	ap = 0
	aq = bb
B:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	B = ap
	C = aq
	D = ao
	E = 0
	goto d
am:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	cC = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[274])))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bg == be {
		goto ao
	}
	cE = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, e, bf)
	a = m.M
	g = cE
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aq
	}
	bh = 0
	F = bh
	G = bh
	H = d
	W = 1976
	goto f
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	ba = a9
	bb = 1974
	goto an
y:
	cx = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	cy = m.G1
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+71074, b)
	a = m.M
	goto o
ao:
	cF = m.Env.PyObject_GetAttr(m, e, bf)
	a = m.M
	g = cF
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G33
	if ak != cG {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
at:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[275])))
	u = m.Env.PyObject_Format(m, g, cT)
	a = m.M
	if u == 0 {
		goto E
	}
	h = Fn11906(m, b+92, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h != 0 {
		goto au
	}
	y = u
	ao = g
	ap = d
	aq = 1977
	goto B
ar:
	cH = m.G27
	if ak != cH {
		goto av
	}
	cI = m.G27
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = cK
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		goto at
	}
	F = 0
	G = g
	H = d
	W = 1977
	goto f
av:
	cL = m.G25
	if ak == cL {
		cM = m.G25
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		U = cO
		goto F
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[263])))
	cR = m.Env.PyObject_Format(m, d, cQ)
	a = m.M
	U = cR
	goto F
E:
	B = d
	C = 1977
	D = g
	E = 0
	goto d
au:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cU = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[276])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bp == 0 {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		goto I
	}
	cV = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	i = cV
J:
	if i == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bt = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[277])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[278])))
	x = m.Env.PyUnicode_Replace(m, i, cZ, c0, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	if x != 0 {
		goto aw
	}
	y = i
	ao = g
	ap = d
	aq = 1977
	goto B
I:
	if bo == 0 {
		goto ax
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if cW != 0 {
		cX = Fn12079(m, h, am)
		a = m.M
		i = cX
		goto J
	}
ax:
	cY = Fn12080(m, h, am)
	a = m.M
	i = cY
	goto J
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[279])))
	bw = m.Env.PyUnicode_Join(m, c2, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bw == 0 {
		goto M
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[280])))
	bx = Fn11906(m, b+88, c4)
	a = m.M
	if bx == 0 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	I = bx
	J = x
	K = g
	L = d
	goto s
M:
	B = d
	C = 1978
	D = g
	E = x
	goto d
}
