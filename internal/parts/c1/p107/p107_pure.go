//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p106"
	"unsafe"
)

func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bH, c, bI, Q, R, aj, S, bJ, bK, o, I, bL, bM, bN, J int32
	var ak, p, al, bO, bP, am, an, K, bQ, bR, bS, ao, ap, L, bT, aq int32
	var ar, as, d, T, q, r, bU, bV, at, bW, U, au, V, av, W, aw int32
	var X, ax, ay, bX, bY, bZ, az, aA, b0, Y, aB, b1, b2, aC, aD, b int32
	var aE, aF, b3, aG, b4, aH, b5, b6, e, Z, x, b7, A, b8, b9, aa int32
	var ca, cb, cc, j, cd, ce, cf, cg, ch, ab, aI, aJ, ci, B, aK, aL int32
	var cj, aM, ck, aN, cl, cm, f, aO, cn, co, cp, cq, aP, aQ, aR, aS int32
	var cr, aT, cs, aU, ct, cu, C, aV, aW, aX, cv, ac, cw, D, aY, aZ int32
	var cx, cy, cz, a0, g, cA, a1, cB, a2, cC, cD, y, N, cE, cF, ad int32
	var ae, a3, a4, a5, a6, E, a7, z, a8, s, a9, ba, bb, bc, bd, be int32
	var af, cG, bf, cH, bg, cI, cJ, t, O, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, F, G, bq, br, bs, bt, h, k, u, v, i, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, ag, ah, l, n, bD, bE, w, P, bF, bG int32
	var H int32
	var cK int64
	_, _ = bN, bS
	ai = 0
	bH = m.G0
	c = bH - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	bI = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cK
	if l3 == ai {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 79457
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 106664
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+106044, c)
	a = m.M
b:
	ar = m.G1
	Fn780(m, ar+79374, 457, ar+2244)
	a = m.M
	H = 0
d:
	m.G0 = c + 64
	return H
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P == 0 {
		H = w
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		H = w
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		H = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = w
	goto d
c:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		w = l
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		w = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = l
	goto e
q:
	if ah == 0 {
		w = ag
		goto e
	}
	l = ag
	n = ah
	goto c
r:
	bC = m.G1
	Fn780(m, bC+79374, bB, bC+2244)
	a = m.M
	ag = 0
	ah = bA
	goto q
a:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if h == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	bA = u
	bB = v
	goto r
t:
	bt = 0
	h = bt
	k = bq
	u = br
	v = bs
	i = bt
	goto a
u:
	q = as
	r = 0
O:
	if T != 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU != bV {
		goto Q
	}
	if at <= q {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bW+q<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if au < 1073741824 {
		W = U
		aw = au
		goto v
	}
	X = U
w:
	aD = q + 1
	b = X
R:
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	b3 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aH == 0 {
		goto S
	}
	b5 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	e = b5
T:
	Z = 460
	x = 0
	if e == x {
		F = Z
		G = x
		goto g
	}
	b7 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[2])))
	b8 = m.G5
	if A != b8 {
		goto U
	}
	b9 = m.G5
	if e != b9 {
		goto h
	}
	B = 1
i:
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
	if B == 0 {
		q = aD
		r = b
		goto O
	}
	cj = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[3])))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aN == 0 {
		goto V
	}
	cl = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	f = cl
W:
	aO = 461
	if f == 0 {
		F = aO
		G = x
		goto g
	}
	cn = m.G26
	if f == cn {
		goto y
	}
	co = m.G14
	if f == co {
		goto y
	}
	cp = m.G5
	if f != cp {
		goto X
	}
y:
	cq = m.G26
	aQ = base.B2i32(f == cq)
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aQ == 0 {
		goto Z
	}
	cr = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aU == 0 {
		goto aa
	}
	ct = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, b, aT)
	a = m.M
	C = ct
ab:
	if C != 0 {
		goto ac
	}
	F = 462
	G = x
g:
	h = 0
	k = d
	u = b
	v = F
	i = G
	goto a
ad:
	L = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if L != 0 {
		goto ae
	}
	bA = 0
	bB = 459
	goto r
af:
	if o == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
m:
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bO = m.G11
	if al == bO {
		goto ag
	}
	bP = m.G13
	if al != bP {
		goto ad
	}
ag:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		an = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	an = 0
ah:
	as = 0
	d = p
	T = an
	goto u
o:
	if l2 != 1 {
		goto N
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	p = J
	goto m
p:
	S = 0
	bJ = m.G1
	bK = Fn927(m, l3, l1+l2<<2, c+56, S, c+52, l2, Q, bJ+79457, S)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bK < S {
		goto af
	}
	if l2 != 0 {
		p = o
		goto m
	}
	if o != 0 {
		p = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I + 79457
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+106044, c+32)
	a = m.M
	goto b
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	goto p
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aq != 0 {
		as = -1
		d = L
		T = aq
		goto u
	}
	bq = L
	br = 0
	bs = 459
	goto t
A:
	h = bo
	k = d
	u = b
	v = bp
	i = 0
	goto a
f:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	b0 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[5])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		aC = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[5])))
	aC = b2
ak:
	ag = aC
	ah = r
	goto q
P:
	ax = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ax != 0 {
		aD = q
		b = ax
		goto R
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto f
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = Fn804(m, ay, bY)
	a = m.M
	if bZ != 0 {
		goto al
	}
	bq = d
	br = r
	bs = 459
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	X = W
	goto w
Q:
	if at <= q {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		X = V
		goto w
	}
	W = V
	aw = av
	goto v
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
S:
	b6 = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	e = b6
	goto T
am:
	ci = m.Env.PyUnicode_Equal(m, e, A)
	a = m.M
	B = base.B2i32(ci != 0)
	goto i
h:
	j = m.Env.PyObject_RichCompare(m, e, A, int32(2))
	a = m.M
	if j != 0 {
		goto an
	}
	h = e
	k = d
	u = b
	v = Z
	i = x
	goto a
U:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G25
	if aa == ca {
		goto h
	}
	cb = m.G27
	if aa != cb {
		goto ao
	}
	if e != A {
		goto h
	}
	B = 1
	goto i
ao:
	cc = m.G33
	if aa != cc {
		goto h
	}
	if e != A {
		goto am
	}
	B = 1
	goto i
an:
	cd = m.G26
	if j == cd {
		goto C
	}
	ce = m.G14
	if j == ce {
		goto C
	}
	cf = m.G5
	if j != cf {
		goto ap
	}
C:
	cg = m.G26
	ab = base.B2i32(j == cg)
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if 0 <= ab {
		B = ab
		goto i
	}
	bo = e
	bp = Z
	goto A
ap:
	ch = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = ch
	goto aq
V:
	cm = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	f = cm
	goto W
X:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aP < 0 {
		bo = f
		bp = aO
		goto A
	}
	aQ = aP
	goto Y
E:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bn
	n = b
	goto c
Z:
	aX = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[7])))
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ac, cw)
	a = m.M
	if D == 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		g = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	g = D
F:
	cA = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a2 == 0 {
		goto as
	}
	cC = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, b, a1)
	a = m.M
	y = cC
at:
	N = 464
	if y != 0 {
		goto au
	}
	h = 0
	k = d
	u = b
	v = N
	i = g
	goto a
aa:
	cu = m.Env.PyObject_GetAttr(m, b, aT)
	a = m.M
	C = cu
	goto ab
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		l = C
		n = b
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		l = C
		n = b
		goto c
	}
	bn = C
	goto E
G:
	F = 464
	G = x
	goto g
ar:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto av
	}
	cx = m.G20
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aZ, cy)
	a = m.M
	if cz == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a0 = Fn783(m, ac)
	a = m.M
	if a0 == 0 {
		goto G
	}
	g = a0
	goto F
as:
	cD = m.Env.PyObject_GetAttr(m, b, a1)
	a = m.M
	y = cD
	goto at
au:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G32
	if cE == cF {
		goto aw
	}
	E = g
	a7 = -2147483647
	z = 0
	a8 = c + 60
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	s = Fn772(m, E, a8, a7)
	a = m.M
	if z == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	af = 0
	if s == af {
		F = N
		G = af
		goto g
	}
	cG = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[4])))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bg == 0 {
		goto ay
	}
	cI = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, b, bf)
	a = m.M
	t = cI
az:
	if t != 0 {
		goto aA
	}
	h = s
	k = d
	u = b
	v = N
	i = af
	goto a
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	E = ad
	a7 = 2
	z = ae
	a8 = c + 56
	goto ax
ay:
	cJ = m.Env.PyObject_GetAttr(m, b, bf)
	a = m.M
	t = cJ
	goto az
aA:
	O = Fn1000(m, s, t, 0)
	a = m.M
	if O == 0 {
		h = s
		k = d
		u = b
		v = N
		i = t
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		l = O
		n = b
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		bn = O
		goto E
	}
	l = O
	n = b
	goto c
}
func Fn1319(m *base.Module) int32 {
	a := m.M
	var al, b, F, c, A, am, an, ao, ap, G, B, aq, ar, as, at, au int32
	var H, g, av, aw, ax, ay, az, aA, aB, aC, I, h, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, J, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT, K int32
	var i, aU, aV, aW, aX, aY, aZ, a0, a1, L, w, a2, a3, a4, a5, a6 int32
	var a7, N, x, a8, a9, ba, bb, bc, bd, O, e, be, bf, bg, bh, bi int32
	var P, bj, bk, bl, bm, Q, l, bn, bo, bp, bq, br, bs, bt, R, n int32
	var bu, bv, bw, bx, by, bz, bA, S, y, bB, bC, bD, bE, bF, bG, T int32
	var z, bH, bI, bJ, bK, bL, bM, U, o, bN, bO, bP, bQ, bR, bS, bT int32
	var V, p, bU, bV, bW, bX, bY, bZ, b0, W, q, b1, b2, b3, b4, b5 int32
	var b6, b7, X, r, b8, b9, ca, cb, cc, cd, ce, Y, s, cf, cg, ch int32
	var ci, cj, ck, cl, Z, j, cm, cn, co, cp, cq, cr, cs, ct, aa, t int32
	var cu, cv, cw, cx, cy, cz, cA, ab, u, cB, cC, cD, cE, cF, cG, cH int32
	var ac, v, cI, cJ, cK, cL, cM, cN, cO, ad, k, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, ae, d, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var af, ag, ah, D, ai, E, aj, ak, C int32
	var c8 int64
	al = m.G0
	b = al - 128
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		C = F
		goto b
	}
	A = m.G1
	c8 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	G = Fn1333(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))) = G
	if G == 0 {
		goto a
	}
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	H = Fn1333(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	I = Fn1333(m, b+84, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	J = Fn1333(m, b+80, b+96, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	K = Fn1333(m, b+76, b+96, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	L = Fn1333(m, b+72, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))) = L
	if L == 0 {
		goto a
	}
	w = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	N = Fn1333(m, b+68, b+96, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46]))) = N
	if N == 0 {
		goto a
	}
	x = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	O = Fn1333(m, b+64, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	Q = Fn1333(m, b+60, b+96, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = Q
	if Q == 0 {
		goto a
	}
	l = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	R = Fn1333(m, b+56, b+96, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	S = Fn1333(m, b+52, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	T = Fn1333(m, b+48, b+96, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72]))) = T
	if T == 0 {
		goto a
	}
	z = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	bL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[75])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	U = Fn1333(m, b+44, b+96, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	V = Fn1333(m, b+40, b+96, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	W = Fn1333(m, b+36, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	X = Fn1333(m, b+32, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	Y = Fn1333(m, b+28, b+96, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92]))) = Y
	if Y == 0 {
		goto a
	}
	s = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	Z = Fn1333(m, b+24, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96]))) = Z
	if Z == 0 {
		goto a
	}
	j = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	aa = Fn1333(m, b+20, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))) = aa
	if aa == 0 {
		goto a
	}
	t = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	ab = Fn1333(m, b+16, b+96, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102]))) = ab
	if ab == 0 {
		goto a
	}
	u = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	ac = Fn1333(m, b+12, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))) = ac
	if ac == 0 {
		goto a
	}
	v = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	ad = Fn1333(m, b+8, b+96, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	ae = Fn1333(m, b+4, b+96, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112]))) = ae
	if ae == 0 {
		goto a
	}
	d = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	af = Fn1333(m, b, b+96, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120]))) = af
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		C = 0
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	D = 0
	if ah == D {
		ak = D
		goto c
	}
	C = D
b:
	m.G0 = b + 128
	return C
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = ak
	goto b
a:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		C = F
		goto b
	}
	E = -1
	aj = ai + E
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		C = E
		goto b
	}
	ak = E
	goto c
}
func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bD, b, bE, ad, ae, as, af, bF, bG, k, K, bH, bI, bJ, L int32
	var at, i, ag, c, au, N, bK, bL, bM, av, aw, ax, bN, ay, bO, az int32
	var bP, bQ, d, O, bR, aA, bS, bT, bU, aB, bV, bW, aC, bX, aD, aE int32
	var aF, aG, l, aH, aI, bY, bZ, ah, ai, aJ, aK, b0, P, Q, z, aj int32
	var ak, f, aL, aM, aN, aO, R, n, o, b1, al, aP, aQ, am, aR, aS int32
	var b2, p, aT, b3, b4, e, aU, aV, aW, aX, b5, b6, aY, b7, b8, b9 int32
	var ca, cb, an, aZ, cc, cd, a0, a1, a2, a3, ce, g, a4, cf, a5, cg int32
	var a6, ch, ci, h, ao, cj, a7, ck, a8, cl, cm, q, a9, ba, cn, co int32
	var r, cp, cq, A, bb, bc, bd, be, bf, bg, bh, cr, bi, bj, cs, ct int32
	var cu, cv, B, C, D, bk, bl, S, bm, bn, s, t, u, v, T, U int32
	var V, W, X, bo, bp, E, F, G, w, x, y, bq, br, Y, Z, aa int32
	var bs, bt, ap, bu, ab, bv, bw, bx, aq, H, I, by, bz, j, ac, bA int32
	var bB, bC, J int32
	var cw int64
	_, _, _, _, _ = bJ, bM, bU, ca, cv
	ar = 0
	bD = m.G0
	b = bD - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	bE = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	if l3 == ar {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 89999
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 106664
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, N+106044, b+48)
	a = m.M
a:
	bC = m.G1
	Fn1332(m, bC+89777, 64, bC+2799)
	a = m.M
	J = 0
c:
	m.G0 = b + 128
	return J
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		J = j
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		J = j
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		J = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	J = j
	goto c
G:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[122])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if az == ax {
		goto H
	}
	bP = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	d = bP
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	O = 0
	if d == O {
		T = O
		goto f
	}
	bR = m.G5
	if d != bR {
		goto J
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 21148
	bS = m.G4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aA+106304, b)
	a = m.M
	T = O
f:
	U = 0
	V = c
	W = 66
	X = T
K:
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		E = U
		F = W
		G = X
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	if bp != 0 {
		E = U
		F = W
		G = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = U
	F = W
	G = X
g:
	if E == 0 {
		Y = F
		Z = G
		goto h
	}
	w = E
	x = F
	y = G
i:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		Y = x
		Z = y
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		Y = x
		Z = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Y = x
	Z = y
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ap = Z
	bu = Y
L:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bx = m.G1
	Fn1332(m, bx+89777, bu, bx+2799)
	a = m.M
	aq = 0
	if ap == aq {
		j = aq
		goto b
	}
	H = ap
	I = aq
r:
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		j = I
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		j = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = I
	goto b
M:
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	c = m.Env.PyList_New(m, ag)
	a = m.M
	if c != 0 {
		goto G
	}
	au = m.G1
	Fn1332(m, au+89777, 65, au+2799)
	a = m.M
	j = ag
	goto b
p:
	if l2 != 1 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	i = L
	goto l
q:
	af = 0
	bF = m.G1
	bG = Fn1408(m, l3, l1+l2<<2, b+104, af, b+100, l2, ad, bF+89999, af)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bG < af {
		goto M
	}
	if l2 != 0 {
		i = k
		goto l
	}
	if k != 0 {
		i = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 89999
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 106664
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, K+106044, b+80)
	a = m.M
	goto a
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	goto q
H:
	bQ = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	d = bQ
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G9
	bW = m.G1
	if aB == bV {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[123])))
	bX = m.G10
	if aB != bX {
		goto Q
	}
P:
	aD = m.Env.PyDict_Size(m, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE <= 1073741823 {
		goto R
	}
	z = d
	aj = 1
	ak = aD
s:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	if z == 0 {
		T = O
		goto f
	}
	f = z
	aL = aj
	aM = ak
S:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	n = R
	o = R
T:
	b1 = Fn1416(m, f, aM, b+124, b+116, b+120, aL)
	a = m.M
	switch b1 + 1 {
	case 0:
		B = n
		C = 66
		D = o
		goto U
	case 1:
		goto V
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	b2 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	e = m.Env.PyObject_VectorcallMethod(m, b4, b+104, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	if e == aW {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G33
	if aX == b5 {
		goto w
	}
	b6 = m.G5
	if e == b6 {
		goto w
	}
	aY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aY+28805, b+16)
	a = m.M
v:
	B = am
	C = 65
	D = al
U:
	if D == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	S = 0
	if B != 0 {
		goto X
	}
	s = f
	t = c
	u = C
	v = S
d:
	if t == 0 {
		E = s
		F = u
		G = v
		goto g
	}
	U = s
	V = t
	W = u
	X = v
	goto K
x:
	f = l
	aL = aG
	aM = 0
	goto S
Q:
	if aC == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aG = 0
	l = m.Env.PyObject_VectorcallMethod(m, aC, b+104, int32(-2147483647), aG)
	a = m.M
	if l != 0 {
		goto Z
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	T = aH
	goto f
R:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + aF
	z = d
	aj = aF
	ak = aD
	goto s
e:
	z = P
	aj = 0
	ak = Q
	goto s
Y:
	b0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	P = b0
	Q = 0
	goto e
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = m.G13
	if aI == bY {
		goto x
	}
	bZ = m.G11
	if aI == bZ {
		goto x
	}
	ah = m.Env.PyObject_GetIter(m, l)
	a = m.M
	ai = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		P = ah
		Q = ai
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		P = ah
		Q = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	P = ah
	Q = ai
	goto e
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	Fn1314(m, o)
	a = m.M
	Fn1314(m, n)
	a = m.M
	ce = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[126])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aa:
	cf = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[127])))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if a6 == 0 {
		goto ab
	}
	ch = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	h = ch
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ao = 67
	if h != 0 {
		goto ad
	}
	w = g
	x = ao
	y = c
	goto i
w:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb <= an {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+an<<2))) = e
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	n = am
	o = al
	goto T
ae:
	cd = m.Env.PyList_Append(m, c, e)
	a = m.M
	if cd != 0 {
		goto v
	}
	goto ag
ab:
	ci = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	h = ci
	goto ac
ad:
	cj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[128])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if a8 == 0 {
		goto ah
	}
	cl = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h, a7)
	a = m.M
	q = cl
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q != 0 {
		goto aj
	}
	w = g
	x = ao
	y = c
	goto i
ah:
	cm = m.Env.PyObject_GetAttr(m, h, a7)
	a = m.M
	q = cm
	goto ai
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[129])))
	r = m.Env.PyUnicode_Join(m, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	if r == 0 {
		w = g
		x = ao
		y = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cq, b+104, int32(-2147483645), int32(0))
	a = m.M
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
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if A == 0 {
		ap = c
		bu = 67
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cr = m.G33
	if bh == cr {
		H = c
		I = A
		goto r
	}
	bi = m.G5
	if A == bi {
		H = c
		I = bi
		goto r
	}
	bj = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, bj+28805, b+32)
	a = m.M
	s = 0
	t = A
	u = 67
	v = c
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(bm <= 1073741823) {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = f
	t = c
	u = C
	v = S
	goto d
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, aj, bJ, T, U, ak, V, al, bK, bL, am, bM, E, an, W int32
	var bN, F, bO, bP, bQ, G, ao, ap, H, aq, X, Y, ar, bR, I, as int32
	var r, c, at, bS, bT, bU, bV, n, bW, au, av, aw, bX, bY, bZ, J int32
	var ax, ay, az, aA, aB, aC, b0, Z, aD, b1, b2, b3, b4, aE, b5, b6 int32
	var aF, K, aG, aH, aI, aJ, j, aK, b7, aa, b8, s, aL, aM, b9, ca int32
	var cb, aN, g, cc, cd, ab, ac, aO, aP, aQ, aR, aS, t, o, aT, e int32
	var aU, aV, aW, aX, aY, aZ, ce, cf, L, a0, ad, a1, a2, a3, cg, N int32
	var ch, ci, cj, a4, f, ck, ae, O, cl, cm, cn, a5, k, P, co, cp int32
	var cq, a6, cr, cs, af, a7, a8, a9, ba, bb, bc, bd, ag, ct, h, Q int32
	var be, bf, cu, bg, bh, bi, p, ah, u, v, ai, bj, cv, bk, bl, bm int32
	var cw, bn, bo, bp, bq, br, bs, cx, cy, cz, bt, bu, q, bv, bw, bx int32
	var by, w, x, y, bz, z, A, B, bA, bB, l, d, i, bC, bD, R int32
	var bE, bF, S, bG, bH, C, D int32
	var cA int64
	_, _, _ = bQ, bW, bZ
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
	}
	if T == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72533
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	au = n + 7696
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if l2 < 1 {
		goto M
	}
	av = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if l2 < 1 {
		goto O
	}
	aw = n + 29040
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, n+106044, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	az = m.G1
	Fn1463(m, az+72516, 59, az+2859)
	a = m.M
	C = b
	D = 0
e:
	m.G0 = C + 96
	return D
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if R == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if S == 0 {
		C = d
		D = i
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		C = d
		D = i
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		C = d
		D = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	C = d
	D = i
	goto e
t:
	if B == 0 {
		l = z
		d = b
		i = A
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		l = z
		d = b
		i = A
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		l = z
		d = b
		i = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = z
	d = b
	i = A
	goto a
c:
	bz = m.G1
	Fn1463(m, bz+72516, y, bz+2859)
	a = m.M
	z = w
	A = 0
	B = x
	goto t
u:
	if aC != 0 {
		goto Q
	}
	b0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[132])))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		l = c
		d = b
		i = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[132])))
	l = c
	d = b
	i = b2
	goto a
R:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aC = aB
		goto u
	}
	w = c
	x = aA
	y = 65
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
S:
	bS = m.G26
	if c == bS {
		goto v
	}
	bT = m.G14
	if c == bT {
		goto v
	}
	bU = m.G5
	if c != bU {
		goto R
	}
v:
	bV = m.G26
	aC = base.B2i32(c == bV)
	goto u
p:
	switch l2 + -1 {
	case 0:
		X = 0
		goto w
	case 1:
		goto T
	default:
		goto J
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
q:
	bK = m.G1
	bL = Fn1510(m, l3, l1+l2<<2, b+64, b+56, l2, T, bK+72533)
	a = m.M
	if bL < 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am != 0 {
		W = am
		goto U
	}
	bM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133])))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	W = E
U:
	if l2 != 0 {
		r = W
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		r = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 72533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 106664
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+106044, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	goto q
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto r
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	if X != 0 {
		r = X
		goto f
	}
	bR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[133])))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	r = I
	goto f
T:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	X = H
	goto w
K:
	au = n + 8377
	goto L
M:
	av = 1
	goto N
O:
	aw = n + 106664
	goto P
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if b4&16 != 0 {
		goto ab
	}
	j = c
k:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[134])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[135])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if s == 0 {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		g = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
	g = s
x:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto ad
	}
	aS = b + 68
	t = g
	o = 0
	aT = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	e = Fn1490(m, t, aS, aT)
	a = m.M
	if o == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
af:
	aZ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	L = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto m
	}
	ad = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		a2 = ad
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1
ag:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if L == 0 {
		goto z
	}
	cg = m.G1
	N = m.Env.PyObject_Str(m, r)
	a = m.M
	if N == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[138])))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cj = m.G33
	if ci == cj {
		f = N
		goto ah
	}
	a4 = Fn1517(m, N, ch)
	a = m.M
	if a4 == 0 {
		goto b
	}
	f = a4
ah:
	ck = m.G1
	ae = 0
	O = m.Env.PyObject_Str(m, L)
	a = m.M
	if O == ae {
		q = ae
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[138])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = m.G33
	if cm == cn {
		k = O
		goto ai
	}
	a5 = Fn1517(m, O, cl)
	a = m.M
	if a5 == 0 {
		q = ae
		goto n
	}
	k = a5
ai:
	P = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = 7
	a7 = cr + cs + af
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a9 = 25
	ba = 31
	bb = 2
	bc = a8<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a8)>>(uint(bb)%32))&af | (a6<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a6)>>(uint(bb)%32))&af)
	bd = 4
	if bc < bd {
		goto aj
	}
	ag = bd
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(P+184848+ag<<2)))
	h = m.Env.PyUnicode_New(m, a7, ct)
	a = m.M
	if h == 0 {
		goto g
	}
	Q = ag >> 1
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if be&32 == 0 {
		goto al
	}
	if be&64 != 0 {
		goto am
	}
	bf = 28
an:
	bg = h + bf
ao:
	bh = int32(base.Ui32(int32(2147483647)) >> (uint(Q) % 32))
	if bh < a7 {
		goto A
	}
	bi = 0
	p = bi
	ah = bi
ap:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+ah)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == 0 {
		bn = p
		goto aq
	}
	if bh-v < p {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ai&32 == 0 {
		goto ar
	}
	if ai&64 != 0 {
		goto as
	}
	bj = 28
at:
	bk = u + bj
au:
	if int32(uint32(ai)>>2)&7 != int32(1)<<(uint(Q)%32) {
		goto av
	}
	bl = v << (uint(Q) % 32)
	if bl == 0 {
		goto o
	}
	base.MemoryCopy(m, int32(int64(bg)+int64(p<<(uint(Q)%32))), bk, bl)
o:
	bn = v + p
aq:
	bo = ah + 4
	if bo != 20 {
		p = bn
		ah = bo
		goto ap
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	z = j
	A = h
	B = L
	goto t
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	K = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if K == 0 {
		w = c
		x = aF
		y = 68
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		j = K
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		j = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = K
	goto k
E:
	w = j
	x = 0
	y = 69
	goto c
ac:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ax
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aN = Fn1469(m, aa)
	a = m.M
	if aN == 0 {
		goto E
	}
	g = aN
	goto x
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aS = b + 64
	t = ab
	o = ac
	aT = 2
	goto ae
z:
	w = j
	x = 0
	y = 69
	goto c
b:
	w = j
	x = L
	y = 70
	goto c
n:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if q == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	q = k
	goto n
aj:
	ag = bc
	goto ak
al:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bg = cu
	goto ao
am:
	bf = 20
	goto an
H:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
A:
	cx = m.G1
	cy = m.G40
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+58366)
	a = m.M
	goto H
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bk = cv
	goto au
as:
	bj = 20
	goto at
av:
	bm = 0
	cw = m.Env.PyUnicode_CopyCharacters(m, h, p, u, bm, v)
	a = m.M
	if cw < bm {
		goto H
	}
	goto o
	goto o
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bz, b, G, t, aa, H, ab, I, ac, J, ad, K, ae, L, af int32
	var bA, bB, N, ag, O, ah, P, ai, Q, aj, R, ak, u, bC, bD, bE int32
	var bF, bG, al, S, am, T, bH, an, ao, U, i, j, bI, bJ, bK, bL int32
	var ap, bM, aq, ar, V, as, bN, c, bO, at, bP, bQ, au, av, bR, aw int32
	var bS, ax, bT, bU, ay, az, aA, f, bV, aB, bW, aC, bX, bY, aD, aE int32
	var aF, bZ, aG, b0, aH, b1, b2, aI, g, b3, aJ, b4, aK, b5, b6, aL int32
	var aM, aN, aO, b7, W, b8, n, aP, aQ, b9, ca, cb, aR, e, cc, cd int32
	var X, Y, aS, aT, aU, aV, o, aW, k, aX, h, aY, aZ, a0, a1, ce int32
	var a2, cf, a3, cg, ch, a4, a5, a6, a7, a8, a9, p, q, ba, bb, d int32
	var bc, l, v, bd, be, w, bf, bg, x, bh, bi, y, bj, bk, z, bl int32
	var bm, r, A, ci, cj, ck, B, bn, bo, C, bp, bq, D, br, bs, E int32
	var bt, bu, F, bv, bw, bx, s int32
	var by, cl, cm, cn int64
	_, _ = bE, ck
	Z = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	G = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == Z {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, u+106044, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bx = m.G1
	Fn2071(m, bx+83724, 418, bx+2406)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29040
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, A+106044, b+32)
	a = m.M
	goto c
H:
	r = j + 2
	goto b
I:
	r = j + 3
	goto b
f:
	bM = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if at == 0 {
		goto J
	}
	bP = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, as)
	a = m.M
	au = bP
K:
	av = 0
	if av <= au {
		goto L
	}
	d = 419
a:
	bc = m.G1
	Fn2071(m, bc+83724, d, bc+2406)
	a = m.M
	l = av
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		s = l
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		s = l
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto e
v:
	al = (1 - l2) & 3
	if al == 0 {
		U = l2
		goto M
	}
	S = b + 96 + l2<<2
	am = al
	T = l2
N:
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH == 0 {
		r = T
		goto b
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		S = S + 4
		am = ao
		T = an
		goto N
	}
	U = an
M:
	if uint32(l2+-2) < 3 {
		goto f
	}
	i = b + 96 + U<<2
	j = U
O:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI == 0 {
		r = j
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bJ != 0 {
		goto P
	}
	r = j + 1
	goto b
E:
	bF = m.G1
	bG = Fn2161(m, l3, aa, b+64, b+96, l2, t, bF+86521)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto v
p:
	if l2 != 5 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto f
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	bA = m.G1
	bB = Fn2161(m, l3, aa, b+64, b+96, l2, t, bA+86521)
	a = m.M
	if bB < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto v
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto s
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	goto t
P:
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bK == 0 {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bL == 0 {
		goto I
	}
	ap = j + 4
	if ap != 5 {
		i = i + 16
		j = ap
		goto O
	}
	goto f
J:
	bQ = m.Env.PyObject_SetAttr(m, c, aq, as)
	a = m.M
	au = bQ
	goto K
L:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[147])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ax == 0 {
		goto aa
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, V)
	a = m.M
	ay = bT
ab:
	if 0 <= ay {
		goto ac
	}
	d = 420
	goto a
aa:
	bU = m.Env.PyObject_SetAttr(m, c, aw, V)
	a = m.M
	ay = bU
	goto ab
ac:
	az = 421
	aA = m.Env.PyObject_Size(m, V)
	a = m.M
	if aA == -1 {
		d = az
		goto a
	}
	f = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if f == 0 {
		d = az
		goto a
	}
	bV = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[148])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aC == 0 {
		goto ad
	}
	bX = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, f)
	a = m.M
	aD = bX
ae:
	if 0 <= aD {
		goto af
	}
	p = 421
	q = f
w:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		d = p
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = p
	goto a
ad:
	bY = m.Env.PyObject_SetAttr(m, c, aB, f)
	a = m.M
	aD = bY
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bZ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[149])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aH == 0 {
		goto ag
	}
	b1 = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, ar)
	a = m.M
	aI = b1
ah:
	if 0 <= aI {
		goto ai
	}
	d = 422
	goto a
ag:
	b2 = m.Env.PyObject_SetAttr(m, c, aG, ar)
	a = m.M
	aI = b2
	goto ah
ai:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 423
		goto a
	}
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[150])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aK == 0 {
		goto aj
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, g)
	a = m.M
	aL = b5
ak:
	if 0 <= aL {
		goto al
	}
	p = 423
	q = g
	goto w
aj:
	b6 = m.Env.PyObject_SetAttr(m, c, aJ, g)
	a = m.M
	aL = b6
	goto ak
al:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[151])))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[152])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, b7, W, b8)
	a = m.M
	if n == 0 {
		goto am
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		e = n
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
z:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G32
	if cc == cd {
		goto an
	}
	o = e
	aW = b + 68
	k = 0
	aX = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn2063(m, o, aW, aX)
	a = m.M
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
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if h != 0 {
		goto ap
	}
	d = 424
	goto a
am:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto aq
	}
	d = 424
	goto a
B:
	aR = Fn2074(m, W)
	a = m.M
	if aR != 0 {
		e = aR
		goto z
	}
	d = 424
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
an:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = X
	aW = b + 64
	k = Y
	aX = 2
	goto ao
ap:
	ce = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[153])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if a3 == 0 {
		goto at
	}
	cg = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, h)
	a = m.M
	a4 = cg
au:
	if 0 <= a4 {
		goto av
	}
	p = 424
	q = h
	goto w
at:
	ch = m.Env.PyObject_SetAttr(m, c, a2, h)
	a = m.M
	a4 = ch
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		l = a7
		goto u
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	l = a9
	goto u
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bH, b, g, Z, aa, l, ab, ac, bI, Q, R, ad, ae, af, bJ int32
	var bK, n, ag, ah, ai, aj, ak, al, am, an, ao, ap, D, aq, E, bL int32
	var bM, bN, h, t, bO, bP, bQ, ar, as, at, F, S, bR, bS, bT, au int32
	var av, bU, bV, o, aw, ax, bW, ay, bX, az, bY, bZ, e, aA, aB, aC int32
	var i, b0, aD, T, U, b1, b2, aE, b3, b4, b5, b6, aF, G, aG, aH int32
	var aI, aJ, aK, aL, b7, aM, b8, aN, b9, ca, j, H, cb, aO, cc, aP int32
	var cd, ce, f, I, aQ, cf, aR, aS, aT, aU, cg, V, ch, A, aV, aW int32
	var ci, cj, ck, aX, aY, k, cl, aZ, cm, a0, cn, co, p, J, a1, cp int32
	var cq, W, X, a2, a3, a4, a5, a6, a7, y, B, a8, a9, ba, bb, bc int32
	var bd, Y, be, q, cr, bf, cs, bg, ct, cu, bh, bi, bj, bk, bl, bm int32
	var bn, r, u, v, w, bo, bp, K, L, N, bq, br, c, d, bs, z int32
	var C, bt, bu, O, bv, bw, bx, by, bz, bA, bB, P, cv, cw, cx, bC int32
	var bD, bE, bF, bG, x int32
	var cy int64
	_, _ = bN, cx
	s = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == s {
		x = s
		goto c
	}
	Z = 1
	if Z < l2 {
		goto F
	}
	aa = Z
G:
	l = m.Env.PyTuple_FromArray(m, l1+4, aa+-1)
	a = m.M
	if l != 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		x = s
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac == 0 {
		bB = s
		goto j
	}
	x = s
c:
	m.G0 = b + 80
	return x
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bG = m.G1
	Fn2266(m, bG+11511, 492, bG+777)
	a = m.M
	x = s
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 106664
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, P+106044, b+32)
	a = m.M
	goto b
j:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = bB
	goto c
H:
	bI = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto n
	}
	if l2 == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
I:
	ae = 1
	if l2 < ae {
		goto K
	}
	af = ae
L:
	bJ = m.G1
	bK = Fn2356(m, l3, l1+l2<<2, b+64, g, b+60, af, Q, bJ+11825, 1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK < 0 {
		goto M
	}
	if 0 < l2 {
		h = n
		goto e
	}
	ag = (1 - l2) & 7
	if ag == 0 {
		al = l2
		goto N
	}
	ah = l2
	ai = ag
O:
	if n == 0 {
		goto m
	}
	aj = ah + 1
	ak = ai + -1
	if ak != 0 {
		ah = aj
		ai = ak
		goto O
	}
	al = aj
N:
	if uint32(l2+6) < 7 {
		h = n
		goto e
	}
	am = al + -1
P:
	if n == 0 {
		goto m
	}
	an = am + 8
	if an != 0 {
		am = an
		goto P
	}
	h = n
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto Q
	}
	bO = m.G1
	bP = m.G6
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+52746)
	a = m.M
R:
	c = 0
	d = 493
a:
	bs = m.G1
	Fn2266(m, bs+11511, d, bs+777)
	a = m.M
	z = c
	C = 0
o:
	if z == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		x = C
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		x = C
		goto c
	}
	bB = C
	goto j
F:
	aa = l2
	goto G
n:
	if l2 < 1 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	h = D
	goto e
K:
	af = l2
	goto L
M:
	if n == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+106044, b)
	a = m.M
	goto b
U:
	bW = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[155])))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if az == 0 {
		goto V
	}
	bY = m.T0[az].(func(*base.Module, int32, int32) int32)(m, o, ay)
	a = m.M
	e = bY
W:
	if e != 0 {
		goto X
	}
	aA = 0
	r = o
	u = aA
	v = 493
	w = aA
d:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if w == 0 {
		c = u
		d = v
		goto a
	}
	K = u
	L = v
	N = w
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		c = K
		d = L
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		c = K
		d = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = K
	d = L
	goto a
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	as = b + 68
	at = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[156])))
	S = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[157])))
	if S != bR {
		goto aa
	}
	au = 24
ab:
	av = *(*int32)(unsafe.Add(a, uint32(F+au)))
	if av == 0 {
		goto r
	}
	bU = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, as, -2147483646, 0)
	a = m.M
	o = bU
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if o != 0 {
		goto U
	}
	goto R
r:
	bV = m.Env.PyObject_VectorcallDict(m, F, as, int32(-2147483646), int32(0))
	a = m.M
	o = bV
	goto ac
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bS&8 == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)+28))
	au = bT
	goto ab
V:
	bZ = m.Env.PyObject_GetAttr(m, o, ay)
	a = m.M
	e = bZ
	goto W
X:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	i = m.Env.PyDict_Copy(m, g)
	a = m.M
	if i == 0 {
		K = 0
		L = 493
		N = e
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+64))
	if aD == 0 {
		goto ad
	}
	T = 0
	U = 493
	b1 = m.G1
	b2 = m.Env.Py_EnterRecursiveCall(m, b1+14034)
	a = m.M
	if b2 != 0 {
		r = i
		u = T
		v = U
		w = e
		goto d
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, e, l, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		G = aE
		goto u
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		r = i
		u = T
		v = U
		w = e
		goto d
	}
	b4 = m.G1
	b5 = m.G24
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+52899)
	a = m.M
	r = i
	u = T
	v = U
	w = e
	goto d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	b7 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[158])))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aN == 0 {
		goto ae
	}
	b9 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	j = b9
af:
	H = 494
	if j != 0 {
		goto ag
	}
	c = 0
	d = H
	goto a
ad:
	aF = m.Env.PyObject_Call(m, e, l, i)
	a = m.M
	if aF != 0 {
		G = aF
		goto u
	}
	r = i
	u = 0
	v = 493
	w = e
	goto d
ae:
	ca = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	j = ca
	goto af
ag:
	cb = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[159])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aP == 0 {
		goto ah
	}
	cd = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	f = cd
ai:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < I {
		goto y
	}
	aQ = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cf = m.G5
	if f != cf {
		goto ak
	}
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		q = aR
		goto z
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	q = aT
z:
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[160])))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if bg == 0 {
		goto al
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, h, bf, q)
	a = m.M
	bh = ct
am:
	bi = 0
	if bi <= bh {
		goto an
	}
	r = q
	u = f
	v = 495
	w = bi
	goto d
ah:
	ce = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	f = ce
	goto ai
h:
	cl = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[161])))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a0 == 0 {
		goto ao
	}
	cn = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, k, aZ)
	a = m.M
	p = cn
ap:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if p == 0 {
		goto aq
	}
	if 1073741823 < J {
		goto A
	}
	a1 = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cq = m.G32
	if cp == cq {
		goto ar
	}
	a6 = -2147483647
	a7 = b + 68
	y = 0
	B = p
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	a8 = 0
	a9 = Fn2257(m, B, a7, a6, a8)
	a = m.M
	if y == a8 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if a9 != 0 {
		q = a9
		goto z
	}
	c = f
	d = 495
	goto a
aj:
	if I <= 1073741823 {
		goto at
	}
	c = 0
	d = H
	goto a
ak:
	aU = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[162])))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[163])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if A == 0 {
		goto au
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		k = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aV + 1
	k = A
	goto h
au:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto C
	}
	ci = m.G20
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aW, cj)
	a = m.M
	if ck != 0 {
		goto av
	}
	c = f
	d = 495
	goto a
C:
	aX = Fn2273(m, V)
	a = m.M
	if aX != 0 {
		k = aX
		goto h
	}
	c = f
	d = 495
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
at:
	aY = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		c = 0
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = 0
	d = H
	goto a
ao:
	co = m.Env.PyObject_GetAttr(m, k, aZ)
	a = m.M
	p = co
	goto ap
aq:
	Y = 495
	if 1073741823 < J {
		c = f
		d = Y
		goto a
	}
	be = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		c = f
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = f
	d = Y
	goto a
ar:
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	a6 = 2
	a7 = b + 64
	y = X
	B = W
	goto as
al:
	cu = m.Env.PyObject_SetAttr(m, h, bf, q)
	a = m.M
	bh = cu
	goto am
an:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		z = f
		C = bl
		goto o
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	z = f
	C = bn
	goto o
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cg, b, ch, af, ag, aI, ah, ci, cj, u, O, ck, cl, cm, P int32
	var aJ, k, aK, j, Q, cn, co, cp, aL, aM, cq, aN, cr, aO, cs, ct int32
	var e, aP, aQ, cu, cv, aR, aS, aT, R, cw, aU, ai, aj, aV, cx, S int32
	var ak, T, U, aW, V, d, y, aX, v, g, h, cy, cz, aY, cA, al int32
	var aZ, am, a0, an, a1, ao, a2, a3, cB, cC, cD, ap, a4, a5, a6, a7 int32
	var a8, a9, ba, c, bb, cE, cF, bc, bd, W, be, cG, bf, aq, bg, bh int32
	var z, cH, cI, cJ, cK, ar, bi, bj, cL, cM, cN, X, bk, as, bl, bm int32
	var at, bn, A, B, bo, bp, f, bq, br, cO, au, w, C, bs, cP, cQ int32
	var bt, bu, bv, bw, bx, l, n, by, bz, bA, bB, cR, bC, cS, bD, cT int32
	var cU, i, bE, av, bF, cV, cW, x, bG, aw, bH, bI, bJ, cX, ax, cY int32
	var ay, bK, bL, Y, az, aA, bM, bN, bO, cZ, bP, bQ, c0, c1, c2, Z int32
	var bR, bS, bT, bU, aa, ab, ac, ad, bV, aB, D, aC, aD, aE, aF, aG int32
	var bW, bX, E, F, G, H, I, J, bY, bZ, o, p, q, r, s, t int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, K, cc, L, ae int32
	var cd, ce, cf, N int32
	var c3 int64
	_, _, _, _, _ = cm, cp, cK, cN, c2
	aH = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ch = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	if l3 == aH {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 23978
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 106664
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+106044, b+48)
	a = m.M
a:
	cf = m.G1
	Fn2591(m, cf+23956, 484, cf+2886)
	a = m.M
	N = 0
c:
	m.G0 = b + 128
	return N
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = L
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		N = L
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		N = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = L
	goto c
b:
	cc = m.G1
	Fn2591(m, cc+23956, K, cc+2886)
	a = m.M
	L = aK
	goto w
Q:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[165])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto R
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, k, aN)
	a = m.M
	e = cs
S:
	if e != 0 {
		goto T
	}
	aP = 0
	ai = aP
	aj = aP
x:
	aV = 0
	o = ai
	p = 493
	q = 0
	r = aj
	s = aV
	t = aV
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if o == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		K = p
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		K = p
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		K = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	K = p
	goto b
U:
	if u == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
m:
	aK = 0
	j = m.Env.PyList_New(m, aK)
	a = m.M
	if j != 0 {
		goto Q
	}
	K = 492
	goto b
u:
	if l2 != 1 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	k = P
	goto m
v:
	ah = 0
	ci = m.G1
	cj = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, ci+23978, ah)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ah {
		goto U
	}
	if l2 != 0 {
		k = u
		goto m
	}
	if u != 0 {
		k = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 23978
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 106664
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, O+106044, b+80)
	a = m.M
	goto a
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto v
R:
	ct = m.Env.PyObject_GetAttr(m, k, aN)
	a = m.M
	e = ct
	goto S
e:
	aX = 0
	v = V
	g = aX
	h = aX
X:
	if y != 0 {
		goto Y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cy != cz {
		goto Z
	}
	if aY <= v {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cA+v<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		an = al
		a1 = aZ
		goto z
	}
	ao = al
A:
	ba = v + 1
	c = ao
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G13
	if bb == cE {
		goto ab
	}
	cF = m.G11
	if bb != cF {
		goto ac
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc != 2 {
		z = bc
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < be {
		bf = bd
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = be + 1
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = cG
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bg <= 1073741823 {
		bm = W
		at = aq
		bn = bg
		goto C
	}
	A = W
	B = aq
D:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		l = A
		n = B
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp == 0 {
		bv = c
		bw = A
		bx = B
		goto E
	}
	l = A
	n = B
g:
	if g == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	cR = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[166])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bD == 0 {
		goto ae
	}
	cT = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, k, bC)
	a = m.M
	i = cT
af:
	bE = 492
	av = 0
	if i == av {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	x = m.Env.PyObject_VectorcallMethod(m, cW, b+112, int32(-2147483645), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto p
	}
	aw = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		bI = aw
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH
ah:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if x == 0 {
		goto F
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cX <= ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax + 1
	cY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cY+ax<<2))) = x
	Y = 0
q:
	az = 0
	if Y == az {
		v = ba
		g = l
		h = n
		goto X
	}
	aB = x
	D = l
	aC = n
	aD = bE
	aE = av
	aF = az
	aG = az
G:
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	E = aC
	F = aB
	G = aD
	H = aE
	I = aF
	J = aG
aj:
	if E == 0 {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = F
	p = G
	q = H
	r = d
	s = I
	t = J
	goto d
I:
	if 1073741823 < ak {
		V = S
		d = T
		y = U
		goto e
	}
	aW = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		V = S
		d = T
		y = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = S
	d = T
	y = U
	goto e
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	S = -1
	ak = cx
	T = R
	U = aU
	goto I
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G11
	if aQ == cu {
		goto al
	}
	cv = m.G13
	if aQ != cv {
		goto am
	}
al:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto an
	}
	V = 0
	d = e
	y = 0
	goto e
am:
	R = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if R != 0 {
		goto ao
	}
	ai = e
	aj = 0
	goto x
an:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	S = aT
	ak = aS
	T = e
	U = aT
	goto I
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cw)+112))
	if aU != 0 {
		goto ak
	}
	ai = e
	aj = R
	goto x
r:
	bV = 493
	if g == 0 {
		E = h
		F = aa
		G = bV
		H = ab
		I = ac
		J = ad
		goto aj
	}
	aB = aa
	D = g
	aC = h
	aD = bV
	aE = ab
	aF = ac
	aG = ad
	goto G
J:
	aa = 0
	ab = bS
	ac = bT
	ad = bU
	goto r
h:
	bR = 0
	aa = c
	ab = bR
	ac = bR
	ad = Z
	goto r
K:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	cZ = Fn2729(m)
	a = m.M
	if cZ != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = m.G1
	if w != 0 {
		goto aq
	}
	bQ = 29040
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	c0 = m.G34
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bP+55209, b+32)
	a = m.M
ap:
	bS = w
	bT = 0
	bU = 0
	goto J
as:
	aA = 0
	aB = aA
	D = l
	aC = n
	aD = bE
	aE = av
	aF = aA
	aG = aA
	goto G
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if g == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	L = j
	goto w
Y:
	a2 = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		ba = v
		c = a2
		goto aa
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = Fn2615(m, a3, cC)
	a = m.M
	if cD != 0 {
		goto at
	}
	ap = 0
	bS = ap
	bT = ap
	bU = ap
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto A
Z:
	if aY <= v {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto A
	}
	an = am
	a1 = a0
	goto z
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	l = bw
	n = bx
	goto g
ac:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto au
	}
	Z = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bn + 1
	A = bm
	B = at
	goto D
av:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bk + 1
aw:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bl {
		A = X
		B = as
		goto D
	}
	bm = X
	at = as
	bn = bl
	goto C
B:
	if z < 3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+106128, b)
	a = m.M
	Z = 0
	goto h
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh == 2 {
		goto av
	}
	z = bh
	goto B
ax:
	ar = 0
	if z < ar {
		Z = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	bi = m.G1
	if z == 1 {
		goto ay
	}
	bj = 29040
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bi+55209, b+16)
	a = m.M
	Z = ar
	goto h
ay:
	bj = 106664
	goto az
au:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	w = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w == 0 {
		bM = 0
		goto K
	}
	C = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		bM = 1
		goto K
	}
	bs = 0
	cP = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn2728(m, cP, 2)
	a = m.M
	if !(bs <= cQ) {
		aa = bs
		ab = w
		ac = f
		ad = C
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		l = w
		n = C
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		l = w
		n = C
		goto g
	}
	bv = f
	bw = w
	bx = C
	goto E
ae:
	cU = m.Env.PyObject_GetAttr(m, k, bC)
	a = m.M
	i = cU
	goto af
F:
	goto as
ai:
	ay = m.Env.PyList_Append(m, j, x)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		Y = ay
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		Y = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	Y = ay
	goto q
aq:
	bQ = 106664
	goto ar
}
func Fn4010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bA, b, O, P, Q, ah, R, ai, S, bB, bC, aj, bD, x, ak int32
	var al, am, bE, y, an, c, bF, T, bG, U, bH, bI, bJ, bK, z, bL int32
	var bM, bN, ao, A, bO, bP, bQ, B, ap, bR, bS, bT, bU, bV, C, aq int32
	var ar, D, as, at, E, au, av, F, aw, ax, G, ay, az, aA, aB, bW int32
	var V, aC, bX, W, bY, s, aD, aE, bZ, b0, b1, aF, f, b2, aG, b3 int32
	var aH, b4, b5, e, X, aI, b6, b7, q, i, aJ, aK, aL, aM, b8, aN int32
	var Y, b9, aO, t, j, aP, u, aQ, aR, k, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, ca, a0, cb, a1, cc, cd, d, a2, Z, a3, a4, ce, l, a5 int32
	var cf, cg, H, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, aa, bh int32
	var bi, ab, ac, ad, ae, af, bj, n, o, p, bk, bl, g, h, bm, r int32
	var v, bn, bo, I, bp, bq, J, br, bs, K, bt, bu, L, bv, bw, N int32
	var bx, by, w int32
	var bz, ch, ci, cj int64
	_, _, _, _ = bK, bN, bQ, bV
	ag = 0
	bA = m.G0
	b = bA - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	O = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	if l3 == ag {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 74578
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 29040
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+106044, b+16)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aA = m.G1
	Fn3811(m, aA+74549, 1348, aA+1634)
	a = m.M
	w = 0
d:
	m.G0 = b + 160
	return w
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
K:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aC = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[173])))
	bY = *(*int32)(unsafe.Add(a, uint32(W)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bX, W, bY)
	a = m.M
	if s == 0 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		f = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	f = s
s:
	b2 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[174])))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aH == 0 {
		goto M
	}
	b4 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	e = b4
N:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if e != 0 {
		goto O
	}
	ab = X
	ac = 0
	ad = c
	ae = f
	af = 1417
P:
	if 1073741823 < ab {
		goto t
	}
	bj = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	if ac == 0 {
		g = ad
		h = af
		goto a
	}
	n = ac
	o = ad
	p = af
e:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		g = o
		h = p
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		g = o
		h = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	h = p
a:
	bm = m.G1
	Fn3811(m, bm+74549, h, bm+1634)
	a = m.M
	r = 0
	v = g
u:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if N == 0 {
		w = r
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		w = r
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		w = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = r
	goto d
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B != 0 {
		goto J
	}
	ap = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 74578
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, ap+96156, b+48)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A + 74578
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A + 29040
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, A+106044, b+64)
	a = m.M
	goto b
p:
	if l2 != 2 {
		goto I
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 74578
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, U+96156, b)
	a = m.M
	goto b
q:
	S = 0
	bB = m.G1
	bC = Fn3972(m, l3, l1+l2<<2, b+96, S, b+128, l2, P, bB+74578, S)
	a = m.M
	if bC < S {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aj != 0 {
		al = aj
		goto Q
	}
	bD = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[175])))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	al = x
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if am != 0 {
		c = am
		goto S
	}
	bE = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[175])))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	c = y
S:
	if 2 <= uint32(l2) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bF == 0 {
		ao = l2
		goto w
	}
	T = l2 + 1
	if T == 2 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+128+T<<2)))
	if bG != 0 {
		goto n
	}
	ao = T
	goto w
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	goto q
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	goto r
L:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto x
	}
	bZ = m.G20
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aE, b0)
	a = m.M
	if b1 != 0 {
		goto W
	}
	g = c
	h = 1417
	goto a
x:
	aF = Fn3814(m, W)
	a = m.M
	if aF != 0 {
		f = aF
		goto s
	}
	g = c
	h = 1417
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
M:
	b5 = m.Env.PyObject_GetAttr(m, f, aG)
	a = m.M
	e = b5
	goto N
X:
	n = e
	o = c
	p = 1417
	goto e
O:
	if 1073741823 < X {
		goto y
	}
	aI = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G32
	if b6 != b7 {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	b8 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[176])))
	if aN == 0 {
		goto ab
	}
	t = q
	j = aN
	aP = b + 96
	u = i
	aQ = 1
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
ad:
	k = m.Env.PyObject_Vectorcall(m, t, aP, aQ, j)
	a = m.M
	if u == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if k != 0 {
		goto ae
	}
	g = c
	h = 1417
	goto a
af:
	ab = a4
	ac = d
	ad = k
	ae = d
	af = 1420
	goto P
ab:
	aa = 1417
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if bh <= 1073741823 {
		goto ag
	}
	n = q
	o = c
	p = aa
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	b9 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[176])))
	if aO == Y {
		goto X
	}
	t = e
	j = aO
	aP = b + 100
	u = Y
	aQ = -2147483648
	goto ac
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	ca = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[177])))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a1 == 0 {
		goto ah
	}
	cc = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, V, a0)
	a = m.M
	d = cc
ai:
	a2 = 1420
	if d != 0 {
		goto aj
	}
	g = k
	h = a2
	goto a
ah:
	cd = m.Env.PyObject_GetAttr(m, V, a0)
	a = m.M
	d = cd
	goto ai
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		a4 = Z
		goto ak
	}
	a3 = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	a4 = a3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	ce = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[178])))
	if l == 0 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
al:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[179])))
	H = m.Env.PyObject_VectorcallMethod(m, cg, b+96, int32(-2147483646), l)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if H == 0 {
		g = k
		h = a2
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if !(bf <= 1073741823) {
		r = be
		v = k
		goto u
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	r = bg
	v = k
	goto u
ag:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		n = q
		o = c
		p = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = q
	o = c
	p = aa
	goto e
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, ai, bA, H, aj, Q, ak, R, al, S, bB, bC, T, am, U int32
	var an, I, bD, bE, bF, V, bG, bH, ao, W, X, ap, bI, aq, ar, Y int32
	var l, n, bJ, bK, bL, bM, as, bN, J, o, bO, bP, bQ, at, au, av int32
	var aw, bR, bS, ax, bT, bU, bV, c, bW, x, bX, bY, Z, bZ, b0, b1 int32
	var g, b2, b3, b4, b5, b6, aa, ay, az, aA, b7, y, aB, aC, aD, b8 int32
	var ab, b9, z, aE, aF, ca, cb, cc, aG, h, cd, ce, ac, ad, aH, aI int32
	var aJ, aK, aL, A, p, aM, aN, d, aO, aP, aQ, aR, aS, cf, ae, cg int32
	var B, aT, aU, ch, ci, cj, aV, i, ck, cl, af, ag, aW, aX, aY, aZ int32
	var C, a0, q, a1, a2, j, a3, a4, a5, a6, a7, cm, ah, cn, D, a8 int32
	var a9, co, cp, cq, ba, k, cr, bb, bc, bd, be, r, bf, bg, bh, bi int32
	var s, E, t, u, bj, bk, bl, bm, e, f, bn, v, w, bo, bp, K int32
	var bq, br, L, bs, bt, F, N, cs, ct, cu, O, bu, bv, P, bw, bx int32
	var by, G int32
	var cv int64
	_, _ = bF, cu
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	cv = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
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
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto r
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 17615
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29040
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, I+106044, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	by = m.G1
	Fn6255(m, by+17599, 990, by+2714)
	a = m.M
	G = 0
e:
	m.G0 = b + 80
	return G
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 17615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29040
	cs = m.G16
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+106044, b+32)
	a = m.M
	goto c
N:
	F = l + 2
	goto b
O:
	F = l + 3
	goto b
f:
	bN = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN == o {
		goto s
	}
	bO = m.G14
	if o == bO {
		goto s
	}
	bP = m.G5
	if o != bP {
		goto P
	}
s:
	bQ = m.G26
	av = base.B2i32(o == bQ)
Q:
	if av != 0 {
		goto R
	}
	r = 0
g:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		v = r
		w = bf
		goto t
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	v = r
	w = bh
t:
	if v == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		G = w
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bs {
		G = w
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bt
	if bt != 0 {
		G = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	G = w
	goto e
u:
	ao = (2 - l2) & 3
	if ao == 0 {
		Y = l2
		goto S
	}
	W = l2
	X = b + 56 + l2<<2
	ap = ao
T:
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if bI == 0 {
		F = W
		goto b
	}
	aq = W + 1
	ar = ap + -1
	if ar != 0 {
		W = aq
		X = X + 4
		ap = ar
		goto T
	}
	Y = aq
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = Y
	n = b + 56 + Y<<2
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bJ == 0 {
		F = l
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bK != 0 {
		goto V
	}
	F = l + 1
	goto b
K:
	V = 0
	bG = m.G1
	bH = Fn6687(m, l3, aj, b+64, V, b+56, l2, H, bG+17615, V)
	a = m.M
	if bH < V {
		goto c
	}
	goto u
q:
	if l2 != 2 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = 0
	bB = m.G1
	bC = Fn6687(m, l3, aj, b+64, S, b+56, l2, H, bB+17615, S)
	a = m.M
	if bC < S {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
V:
	bL = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bL == 0 {
		goto N
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bM == 0 {
		goto O
	}
	as = l + 4
	if as != 2 {
		l = as
		n = n + 16
		goto U
	}
	goto f
a:
	bn = m.G1
	Fn6255(m, bn+17599, f, bn+2714)
	a = m.M
	v = e
	w = 0
	goto t
P:
	at = 0
	au = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if at <= au {
		av = au
		goto Q
	}
	e = at
	f = 991
	goto a
m:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if t == 0 {
		e = s
		f = u
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		e = s
		f = u
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		e = s
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = s
	f = u
	goto a
w:
	s = 0
	E = c
	t = bi
	u = 991
	goto m
n:
	e = 0
	f = 992
	goto a
x:
	s = d
	E = j
	t = 0
	u = 993
	goto m
R:
	aw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bR = m.G9
	bS = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[182])))
	if aw == bR {
		goto aa
	}
	bT = m.G10
	if aw != bT {
		goto ab
	}
aa:
	bU = Fn6799(m, J, ax)
	a = m.M
	c = bU
ac:
	if c != 0 {
		goto ad
	}
	e = 0
	f = 991
	goto a
ab:
	bV = m.Env.PyObject_GetItem(m, J, ax)
	a = m.M
	c = bV
	goto ac
ad:
	bW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[183])))
	bX = m.G5
	if x != bX {
		goto ae
	}
	bY = m.G5
	if c != bY {
		goto h
	}
	y = 1
i:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if y != 0 {
		goto af
	}
	r = 0
	goto g
ag:
	b7 = m.Env.PyUnicode_Equal(m, c, x)
	a = m.M
	y = base.B2i32(b7 != 0)
	goto i
h:
	g = m.Env.PyObject_RichCompare(m, c, x, int32(2))
	a = m.M
	if g != 0 {
		goto ah
	}
	bi = 0
	goto w
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G25
	if Z == bZ {
		goto h
	}
	b0 = m.G27
	if Z != b0 {
		goto ai
	}
	if c != x {
		goto h
	}
	y = 1
	goto i
ai:
	b1 = m.G33
	if Z != b1 {
		goto h
	}
	if c != x {
		goto ag
	}
	y = 1
	goto i
ah:
	b2 = m.G26
	if g == b2 {
		goto z
	}
	b3 = m.G14
	if g == b3 {
		goto z
	}
	b4 = m.G5
	if g != b4 {
		goto aj
	}
z:
	b5 = m.G26
	aa = base.B2i32(g == b5)
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aA = 0
	if aa < aA {
		bi = aA
		goto w
	}
	y = aa
	goto i
aj:
	b6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	aa = b6
	goto ak
af:
	aD = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[184])))
	ab = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[185])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ab, b9)
	a = m.M
	if z == 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		h = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	h = z
B:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ce = m.G32
	if cd == ce {
		goto am
	}
	aL = b + 68
	A = h
	p = 0
	aM = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = 0
	d = Fn6235(m, A, aL, aM, aN)
	a = m.M
	if p == aN {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if d == 0 {
		goto n
	}
	aS = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[184])))
	ae = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[186])))
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cf, ae, cg)
	a = m.M
	if B == 0 {
		goto ao
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		i = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + 1
	i = B
D:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cl = m.G32
	if ck == cl {
		goto ap
	}
	C = i
	a0 = b + 68
	q = 0
	a1 = -2147483646
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a2 = 0
	j = Fn6235(m, C, a0, a1, a2)
	a = m.M
	if q == a2 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if j != 0 {
		goto ar
	}
	e = d
	f = 993
	goto a
al:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto as
	}
	ca = m.G20
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aF, cb)
	a = m.M
	if cc == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aG = Fn6258(m, ab)
	a = m.M
	if aG == 0 {
		goto n
	}
	h = aG
	goto B
am:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
at:
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aL = b + 64
	A = ac
	p = ad
	aM = 2
	goto an
ao:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto G
	}
	ch = m.G20
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aU, ci)
	a = m.M
	if cj != 0 {
		goto av
	}
	e = d
	f = 993
	goto a
G:
	aV = Fn6258(m, ae)
	a = m.M
	if aV != 0 {
		i = aV
		goto D
	}
	e = d
	f = 993
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ap:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	C = af
	a0 = b + 64
	q = ag
	a1 = 3
	goto aq
ar:
	a7 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[184])))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[187])))
	cn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ah, cn)
	a = m.M
	if D == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		k = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
	k = D
I:
	cr = m.Env.PyObject_SetItem(m, d, k, j)
	a = m.M
	if 0 <= cr {
		goto az
	}
	s = d
	E = j
	t = k
	u = 993
	goto m
ay:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aA
	}
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, a9, cp)
	a = m.M
	if cq == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	ba = Fn6258(m, ah)
	a = m.M
	if ba == 0 {
		goto x
	}
	k = ba
	goto I
az:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		r = d
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = d
	goto g
}
func Fn7260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 106664
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106044, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn7155(m, aq+85544, 72, aq+2472)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[192])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G32
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[194])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 80
a:
	bh = m.G1
	Fn7155(m, bh+85544, e, bh+2472)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 106664
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+106044, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 86521
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+96156, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn7261(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+86521)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G26
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+96156, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 80
	goto a
w:
	au = Fn7158(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 80
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[195])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 81
	goto y
ae:
	s = g
	t = 80
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 80
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[194])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[196])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 80
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G26
	if f == b5 {
		goto C
	}
	b6 = m.G14
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G26
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 81
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[197])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 81
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[198])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 81
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[199])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 82
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn7269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, b, bV, e, bW, ak, bX, bY, bZ, b0, al, U, b1, am, b2, b3 int32
	var g, an, ao, ap, b4, b5, aq, ar, V, as, at, au, av, b6, W, b7 int32
	var u, aw, ax, b8, b9, ca, ay, i, cb, cc, X, Y, az, aA, aB, aC int32
	var v, aD, s, aE, cd, d, aF, aG, aH, aI, aJ, ce, cf, aK, aL, H int32
	var aM, cg, aN, Z, aO, aP, w, ch, ci, cj, ck, aQ, aR, aS, cl, cm int32
	var cn, I, aT, aa, aU, aV, aW, ab, x, y, aX, aY, f, aZ, a0, co int32
	var ac, j, z, cp, cq, a1, a2, a3, a4, a5, A, B, C, cr, cs, ct int32
	var cu, a6, a7, D, cv, cw, cx, cy, a8, a9, E, cz, cA, cB, cC, ba int32
	var bb, cD, cE, k, cF, bc, ad, cG, bd, cH, cI, h, cJ, cK, cL, cM int32
	var be, cN, cO, ae, af, bf, bg, bh, bi, t, bj, bk, J, cP, cQ, cR int32
	var l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, K, bx, ag int32
	var cS, cT, F, L, ah, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, cU int32
	var bI, bJ, cV, cW, cX, N, O, P, ai, Q, R, S, T, bK, bL, n int32
	var o, p, bM, bN, bO, bP, q, r, bQ, bR, c, aj, cY, bS, G, bT int32
	_, _, _ = ck, cn, cX
	bU = m.G0
	b = bU - 64
	m.G0 = b
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bV != 0 {
		bT = 0
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = m.G5
	if l2 == bW {
		goto G
	}
	ak = 94
	if l2 == 0 {
		c = ak
		goto a
	}
	bX = m.G1
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+67737)
	a = m.M
	c = ak
a:
	aj = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == aj {
		G = aj
		goto c
	}
	bS = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, bS+94152, c, bS+2472)
	a = m.M
	G = aj
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	bT = G
F:
	m.G0 = b + 64
	return bT
G:
	b0 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[200])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if am == 0 {
		goto H
	}
	b2 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, U, al)
	a = m.M
	g = b2
I:
	an = 97
	if g == 0 {
		c = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
J:
	ap = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	aq = m.Env.PyObject_VectorcallMethod(m, b5, b+52, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto f
	}
	V = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		at = V
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto f
	}
	at = as
K:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if aq == 0 {
		c = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	av = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[192])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[203])))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b6, W, b7)
	a = m.M
	if u == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		i = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	i = u
k:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G32
	if cb == cc {
		goto M
	}
	v = i
	aD = b + 56
	s = 0
	aE = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	d = Fn7159(m, v, aD, aE)
	a = m.M
	if s == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if d != 0 {
		goto O
	}
	c = 98
	goto a
H:
	b3 = m.Env.PyObject_GetAttr(m, U, al)
	a = m.M
	g = b3
	goto I
L:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto m
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, ax, b9)
	a = m.M
	if ca != 0 {
		goto P
	}
	c = 98
	goto a
m:
	ay = Fn7158(m, W)
	a = m.M
	if ay != 0 {
		i = ay
		goto k
	}
	c = 98
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
M:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	v = X
	aD = b + 52
	s = Y
	aE = 2
	goto N
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G13
	if aJ == ce {
		goto S
	}
	cf = m.G11
	if aJ != cf {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != 2 {
		w = aK
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		aN = aL
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = cg
U:
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aO <= 1073741823 {
		aV = H
		aW = aO
		ab = Z
		goto p
	}
	x = H
	y = Z
q:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		A = x
		B = y
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		a3 = x
		a4 = d
		a5 = y
		goto r
	}
	A = x
	B = y
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = m.G26
	if C == cr {
		goto s
	}
	cs = m.G14
	if C == cs {
		goto s
	}
	ct = m.G5
	if C != ct {
		goto V
	}
s:
	cu = m.G26
	a7 = base.B2i32(C == cu)
W:
	if a7 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cv = m.G26
	if D == cv {
		goto t
	}
	cw = m.G14
	if D == cw {
		goto t
	}
	cx = m.G5
	if D != cx {
		goto X
	}
t:
	cy = m.G26
	a9 = base.B2i32(D == cy)
Y:
	if a9 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cz = m.G26
	if E == cz {
		goto u
	}
	cA = m.G14
	if E == cA {
		goto u
	}
	cB = m.G5
	if E != cB {
		goto Z
	}
u:
	cC = m.G26
	bb = base.B2i32(E == cC)
aa:
	if bb == 0 {
		goto h
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[204])))
	k = Fn7149(m, cE)
	a = m.M
	if k != 0 {
		goto ab
	}
	c = 104
	goto a
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		c = r
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = r
	goto a
e:
	if o == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if p == 0 {
		c = n
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		c = n
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = n
	goto a
v:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		n = R
		o = S
		p = T
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		n = R
		o = S
		p = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = R
	o = S
	p = T
	goto e
j:
	ai = 0
	if N == ai {
		n = O
		o = P
		p = ai
		goto e
	}
	Q = N
	R = O
	S = P
	T = ai
	goto v
w:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bG = 98
	bH = 0
	cU = Fn7272(m)
	a = m.M
	if cU != 0 {
		N = j
		O = bG
		P = bH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bI = m.G1
	if j != 0 {
		goto ac
	}
	bJ = 29040
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bI+55209, b+32)
	a = m.M
	N = j
	O = bG
	P = bH
	goto j
r:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a3
	B = a5
	goto d
T:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ae
	}
	q = d
	r = 98
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
	x = aV
	y = ab
	goto q
af:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= aU {
		x = I
		y = aa
		goto q
	}
	aV = I
	aW = aU
	ab = aa
	goto p
o:
	if w < 3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ch = m.G1
	ci = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+106128, b)
	a = m.M
	q = d
	r = 98
	goto b
S:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 2 {
		goto af
	}
	w = aP
	goto o
ah:
	aQ = 98
	if w < 0 {
		q = d
		r = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aR = m.G1
	if w == 1 {
		goto ai
	}
	aS = 29040
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aS
	cl = m.G34
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aR+55209, b+16)
	a = m.M
	q = d
	r = aQ
	goto b
ai:
	aS = 106664
	goto aj
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(co)+112))
	j = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		bD = 0
		goto w
	}
	z = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == 0 {
		bD = 1
		goto w
	}
	cp = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cq = Fn7271(m, cp, 2)
	a = m.M
	if !(0 <= cq) {
		Q = j
		R = 98
		S = z
		T = f
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		A = j
		B = z
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		A = j
		B = z
		goto d
	}
	a3 = j
	a4 = f
	a5 = z
	goto r
V:
	a6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto W
	}
	c = 99
	goto a
z:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bu == 0 {
		goto ak
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
al:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[205])))
	F = m.Env.PyObject_VectorcallMethod(m, cT, b+52, int32(-2147483647), ag)
	a = m.M
	Fn7137(m, K)
	a = m.M
	L = 101
	if F == ag {
		c = L
		goto a
	}
	ah = 0
	Fn7187(m, F, ah, ah, ah)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		c = L
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		c = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = L
	goto a
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cO = m.G32
	if cN == cO {
		goto am
	}
	t = k
	bj = b + 56
	bk = -2147483648
	J = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	cR = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[206])))
	if l == 0 {
		bs = t
		bt = J
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
ap:
	bm = m.Env.PyObject_Vectorcall(m, t, bj, bk, l)
	a = m.M
	Fn7137(m, J)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if bm != 0 {
		G = bm
		goto c
	}
	br = 0
	bs = br
	bt = br
ao:
	N = bs
	O = 104
	P = bt
	goto j
h:
	cF = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[199])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bd == 0 {
		goto aq
	}
	cH = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ad, bc)
	a = m.M
	h = cH
ar:
	if h != 0 {
		goto as
	}
	c = 100
	goto a
X:
	a8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto Y
	}
	c = 99
	goto a
Z:
	ba = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto aa
	}
	c = 99
	goto a
aq:
	cI = m.Env.PyObject_GetAttr(m, ad, bc)
	a = m.M
	h = cI
	goto ar
as:
	cJ = m.G26
	if h == cJ {
		goto D
	}
	cK = m.G14
	if h == cK {
		goto D
	}
	cL = m.G5
	if h != cL {
		goto at
	}
D:
	cM = m.G26
	bu = base.B2i32(h == cM)
	goto z
at:
	be = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= be {
		bu = be
		goto z
	}
	q = h
	r = 100
	goto b
am:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bf + 1
au:
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
av:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	t = ae
	bj = b + 52
	bk = 1
	J = af
	goto an
ak:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		G = bA
		goto c
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	G = bC
	goto c
ac:
	bJ = 106664
	goto ad
}
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 106664
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106044, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn7457(m, aq+82951, 22, aq+2538)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[211])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[212])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G32
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[213])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 74
a:
	bh = m.G1
	Fn7457(m, bh+82951, e, bh+2538)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 106664
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+106044, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 86521
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+96156, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn7545(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+86521)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G26
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+96156, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 74
	goto a
w:
	au = Fn7459(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 74
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[214])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 77
	goto y
ae:
	s = g
	t = 74
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 74
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[213])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[215])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 74
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G26
	if f == b5 {
		goto C
	}
	b6 = m.G14
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G26
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 77
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[216])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 77
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[217])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 77
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[218])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 78
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bY, b, bZ, E, T, at, b0, b1, U, au, V, W, X, Y, av int32
	var Z, aw, aa, b2, ax, ay, az, ab, aA, ac, aB, aC, b3, p, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, F, aL, d, b4, b5, b6, b7, G, b8, b9 int32
	var ca, aM, aN, cb, ad, aO, cc, cd, aP, aQ, ce, cf, c, aR, aS, aT int32
	var cg, ch, aU, aV, H, aW, ci, ae, I, aX, cj, aY, af, aZ, a0, q int32
	var ck, cl, cm, cn, ag, a1, a2, a3, co, cp, cq, J, a4, K, a5, ah int32
	var a6, a7, ai, a8, a9, r, s, t, ba, bb, e, bc, bd, cr, cs, L int32
	var i, be, ct, o, cu, u, cv, cw, bf, bg, bh, bi, bj, bk, f, h int32
	var j, bl, bm, cx, cy, aj, bn, bo, bp, N, bq, ak, O, al, br, bs int32
	var cz, cA, cB, cC, cD, v, bt, bu, bv, bw, bx, w, x, y, by, bz int32
	var bA, bB, bC, bD, bE, am, an, bF, P, ao, ap, aq, bG, bH, bI, bJ int32
	var ar, z, A, B, C, bK, bL, k, l, n, bM, bN, bO, bP, bQ, bR int32
	var g, Q, bS, bT, R, cE, cF, cG, bU, cH, cI, cJ, S, bV, bW, bX int32
	var D int32
	var cK int64
	_, _, _, _, _, _ = ca, cn, cq, cD, cG, cJ
	as = 0
	bY = m.G0
	b = bY - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	bZ = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	if l3 == as {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 51826
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 106664
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, G+106044, b+48)
	a = m.M
c:
	bX = m.G1
	Fn7561(m, bX+51803, 1, bX+1790)
	a = m.M
	D = 0
d:
	m.G0 = b + 144
	return D
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto c
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU + 51826
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bU+106620, b+112)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 51826
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 106664
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+106044, b+80)
	a = m.M
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Q == 0 {
		D = g
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		D = g
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		D = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	D = g
	goto d
q:
	bR = m.G1
	Fn7561(m, bR+51803, bQ, bR+1790)
	a = m.M
	g = 0
	goto a
r:
	if aN != 0 {
		goto L
	}
	cb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[220])))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		g = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[220])))
	g = cd
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aN = aM
		goto r
	}
	bQ = 4
	goto q
N:
	if az != -1 {
		goto K
	}
	goto b
e:
	b4 = m.G26
	if d == b4 {
		goto s
	}
	b5 = m.G14
	if d == b5 {
		goto s
	}
	b6 = m.G5
	if d != b6 {
		goto M
	}
s:
	b7 = m.G26
	aN = base.B2i32(d == b7)
	goto r
n:
	if l2 != 1 {
		goto J
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	d = F
	goto e
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if b1&4 == 0 {
		goto P
	}
	U = l2 << 2
	au = l1 + U
	V = b + 136 + U
	W = 0
Q:
	X = W << 2
	Y = *(*int32)(unsafe.Add(a, uint32(l3+16+X)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if av == 0 {
		goto R
	}
	Z = V + 4
	aw = av
	aa = b + 128 + U
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b2 == Y {
		goto T
	}
	ax = 4
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay != 0 {
		Z = Z + ax
		aw = ay
		aa = aa + ax
		goto S
	}
R:
	az = Fn7599(m, Y, b+136, V, b+132)
	a = m.M
	if az != 1 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(au+X)))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
V:
	aC = W + 1
	if aC != E {
		W = aC
		goto Q
	}
W:
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 0 < l2 {
		d = p
		goto e
	}
	aD = (1 - l2) & 7
	if aD == 0 {
		aI = l2
		goto X
	}
	aE = l2
	aF = aD
Y:
	if p == 0 {
		goto p
	}
	aG = aE + 1
	aH = aF + -1
	if aH != 0 {
		aE = aG
		aF = aH
		goto Y
	}
	aI = aG
X:
	if uint32(l2+6) < 7 {
		d = p
		goto e
	}
	aJ = aI + -1
Z:
	if p == 0 {
		goto p
	}
	aK = aJ + 8
	if aK != 0 {
		aJ = aK
		goto Z
	}
	d = p
	goto e
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto o
P:
	b3 = Fn7600(m, l3, b+136, b+128, l2, E)
	a = m.M
	if b3 < 0 {
		goto b
	}
	goto W
T:
	ac = *(*int32)(unsafe.Add(a, uint32(au+X)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac
	goto V
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ac:
	aQ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cf, b+136, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if c == 0 {
		bQ = 6
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G13
	if aT == cg {
		goto ad
	}
	ch = m.G11
	if aT != ch {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU != 3 {
		q = aU
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		ae = aV
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = ci
af:
	I = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		aY = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cj
ag:
	af = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ <= 1073741823 {
		a7 = aZ
		ai = af
		a8 = H
		a9 = I
		goto v
	}
	r = af
	s = H
	t = I
w:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		f = r
		h = s
		j = t
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb == 0 {
		bh = c
		bi = r
		bj = s
		bk = t
		goto x
	}
	f = r
	h = s
	j = t
f:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
ah:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aj = m.Env.PyObject_VectorcallMethod(m, cy, b+136, int32(-2147483647), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aj != 0 {
		goto ai
	}
	bp = m.G1
	Fn7561(m, bp+51803, 7, bp+1790)
	a = m.M
	z = 0
	A = f
	B = h
	C = j
z:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		k = z
		l = A
		n = C
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		k = z
		l = A
		n = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = z
	l = A
	n = C
g:
	if n == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		g = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		g = k
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = k
	goto a
A:
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	bJ = m.G1
	Fn7561(m, bJ+51803, bG, bJ+1790)
	a = m.M
	ar = 0
	if ap == ar {
		k = ar
		l = ao
		n = aq
		goto g
	}
	z = ar
	A = ao
	B = ap
	C = aq
	goto z
i:
	bF = 0
	P = c
	ao = bF
	ap = am
	aq = bF
	bG = an
	goto A
C:
	if y == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bE = m.G1
	Fn7561(m, bE+51803, 6, bE+1790)
	a = m.M
	g = 0
	goto a
D:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = bt
	x = bu
	y = bv
	goto C
m:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cz = Fn7602(m)
	a = m.M
	if cz != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	cA = m.G1
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+55209, b+32)
	a = m.M
aj:
	v = 0
	if i == v {
		w = v
		x = v
		y = O
		goto C
	}
	bt = v
	bu = v
	bv = O
	goto D
x:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	f = bi
	h = bj
	j = bk
	goto f
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	i = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i != 0 {
		goto al
	}
	be = 0
	ak = cr + 29040
	O = be
	al = be
	goto m
H:
	am = 0
	an = 6
	goto i
ae:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto ak
	}
	goto H
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
	r = ai
	s = a8
	t = a9
	goto w
am:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
an:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a5 + 1
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741824 <= a6 {
		r = ah
		s = J
		t = K
		goto w
	}
	a7 = a6
	ai = ah
	a8 = J
	a9 = K
	goto v
u:
	if q < 4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ck = m.G1
	cl = m.G34
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, ck+106128, b)
	a = m.M
	goto H
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 3 {
		goto am
	}
	q = a0
	goto u
ap:
	ag = 0
	a1 = 6
	if q < ag {
		am = ag
		an = a1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	a2 = m.G1
	if q == 1 {
		goto aq
	}
	a3 = 29040
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	co = m.G34
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a2+55209, b+16)
	a = m.M
	am = ag
	an = a1
	goto i
aq:
	a3 = 106664
	goto ar
al:
	ct = m.G1
	o = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		ak = ct + 106664
		O = 0
		al = 1
		goto m
	}
	cu = m.G1
	u = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		ak = cu + 29040
		O = o
		al = 2
		goto m
	}
	cv = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cw = Fn7601(m, cv)
	a = m.M
	if cw < 0 {
		bt = e
		bu = u
		bv = o
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		f = u
		h = i
		j = o
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		f = u
		h = i
		j = o
		goto f
	}
	bh = e
	bi = u
	bj = i
	bk = o
	goto x
ai:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		P = aj
		ao = f
		ap = h
		aq = j
		bG = 7
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
as:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = h
	z = N
	A = f
	B = h
	C = j
	goto z
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bn, b, bo, F, G, U, bp, bq, j, y, br, bs, bt, z, V int32
	var H, W, bu, I, bv, q, X, A, bw, bx, by, Y, Z, aa, bz, bA int32
	var bB, ab, e, bC, bD, J, K, ac, ad, ae, af, o, r, ag, ah, ai int32
	var bE, bF, c, aj, ak, al, am, an, bG, bH, ao, ap, B, aq, bI, ar int32
	var L, as, at, s, bJ, bK, bL, bM, au, av, bN, bO, bP, C, aw, N int32
	var ax, ay, az, O, t, u, aA, aB, d, aC, aD, bQ, P, f, k, bR int32
	var bS, aE, aF, aG, aH, aI, h, i, aJ, bT, Q, bU, v, aK, aL, bV int32
	var bW, bX, aM, g, bY, bZ, R, S, aN, aO, aP, aQ, aR, w, p, aS int32
	var aT, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, b0, a9, ba, b1, b2, b3, bb, l, bc, bd, be, bf, bg, bh, bi int32
	var bj, n, E, bk, bl, bm, x int32
	var b4 int64
	_, _, _, _, _ = bt, by, bM, bP, b3
	T = 0
	bn = m.G0
	b = bn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bo = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	if l3 == T {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 63036
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 106664
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+106044, b+48)
	a = m.M
a:
	bm = m.G1
	Fn8409(m, bm+63013, 95, bm+2696)
	a = m.M
	x = 0
b:
	m.G0 = b + 128
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		x = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		x = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		x = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = n
	goto b
d:
	n = 0
	goto c
e:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bj = m.G1
	Fn8409(m, bj+63013, 101, bj+2696)
	a = m.M
	goto d
f:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if l == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bg = m.G1
	Fn8409(m, bg+63013, 101, bg+2696)
	a = m.M
	goto d
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	b0 = Fn8496(m)
	a = m.M
	if b0 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a9 = m.G1
	if f != 0 {
		goto I
	}
	ba = 29040
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + ba
	b1 = m.G34
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, a9+55209, b+32)
	a = m.M
H:
	if f != 0 {
		l = 0
		goto f
	}
	bb = m.G1
	Fn8409(m, bb+63013, 101, bb+2696)
	a = m.M
	goto d
i:
	a5 = m.G1
	Fn8409(m, a5+63013, 101, a5+2696)
	a = m.M
	goto d
j:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G32
	if bC == bD {
		goto K
	}
	o = 0
	r = e
	ag = b + 112 | 4
	ah = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ai = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	c = Fn8408(m, r, ag, ah)
	a = m.M
	if o == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G13
	if an == bG {
		goto M
	}
	bH = m.G11
	if an != bH {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != 2 {
		s = ao
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		ar = ap
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = bI
O:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if as <= 1073741823 {
		ay = B
		az = as
		O = L
		goto v
	}
	t = B
	u = L
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		h = t
		i = u
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = t
		aI = u
		goto x
	}
	h = t
	i = u
g:
	aJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[225])))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[229])))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Q, bU)
	a = m.M
	if v == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	g = v
y:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G32
	if bY == bZ {
		goto Q
	}
	aR = b + 116
	w = g
	p = 0
	aS = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aT = Fn8408(m, w, aR, aS)
	a = m.M
	if p == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if aT != 0 {
		D = aT
		goto S
	}
A:
	aY = m.G1
	Fn8409(m, aY+63013, 102, aY+2696)
	a = m.M
	D = 0
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		n = D
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = D
	goto c
T:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto U
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aa, bA)
	a = m.M
	if bB == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ab = Fn8415(m, I)
	a = m.M
	if ab == 0 {
		goto i
	}
	e = ab
	goto j
V:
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
m:
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[225])))
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[226])))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bu, I, bv)
	a = m.M
	if q == 0 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		e = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	e = q
	goto j
n:
	if l2 != 1 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	H = z
	goto m
o:
	bp = m.G1
	bq = Fn8485(m, l3, l1+l2<<2, b+112, b+108, l2, F, bp+63036)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq < 0 {
		goto V
	}
	if l2 != 0 {
		H = j
		goto m
	}
	if j != 0 {
		H = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y + 63036
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y + 106664
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+106044, b+80)
	a = m.M
	goto a
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto o
K:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto C
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = K
	r = J
	ag = b + 112
	ah = 4
	goto L
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		l = d
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = d
	goto f
x:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = aH
	i = aI
	goto g
N:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	f = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if f != 0 {
		goto ab
	}
	a6 = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	t = ay
	u = O
	goto w
ac:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
ad:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ax {
		t = C
		u = N
		goto w
	}
	ay = C
	az = ax
	O = N
	goto v
u:
	if s < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bJ = m.G1
	bK = m.G34
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+106128, b)
	a = m.M
	goto e
M:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 2 {
		goto ac
	}
	s = at
	goto u
ae:
	if s < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	au = m.G1
	if s != 0 {
		goto af
	}
	av = 29040
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + av
	bN = m.G34
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, au+55209, b+16)
	a = m.M
	goto e
af:
	av = 106664
	goto ag
ab:
	k = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k == 0 {
		a6 = 1
		goto r
	}
	bR = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bS = Fn8495(m, bR)
	a = m.M
	if bS < 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		h = f
		i = k
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		h = f
		i = k
		goto g
	}
	aG = d
	aH = f
	aI = k
	goto x
P:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ah
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aL, bW)
	a = m.M
	if bX == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aM = Fn8415(m, Q)
	a = m.M
	if aM == 0 {
		goto A
	}
	g = aM
	goto y
Q:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aR = b + 112
	w = R
	p = S
	aS = 3
	goto R
I:
	ba = 106664
	goto J
}
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, ab, bD, F, ac, Q, ad, R, ae, bE, bF, S, af, T, ag int32
	var G, bG, bH, bI, bJ, bK, ah, U, V, ai, bL, aj, ak, W, u, v int32
	var bM, bN, bO, bP, al, d, c, bQ, bR, am, an, bS, bT, ao, ap, aq int32
	var ar, bU, X, bV, y, as, at, bW, bX, bY, au, i, bZ, av, b0, aw int32
	var b1, b2, s, ax, ay, az, aA, aB, aC, aD, b3, aE, b4, aF, b5, b6 int32
	var t, aG, b7, aH, b8, aI, b9, ca, w, cb, cc, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, cd, ce, cf, cg, ch, ci, cj, ck, cl, aR, cm, aS, cn int32
	var co, e, aT, H, cp, cq, h, aU, aV, x, cr, cs, aW, aX, aY, ct int32
	var Y, I, aZ, g, cu, a0, cv, cw, Z, a1, cx, cy, cz, cA, aa, a2 int32
	var J, a3, a4, a5, a6, a7, cB, cC, a8, cD, cE, z, a9, ba, bb, bc int32
	var j, k, l, n, bd, be, A, B, C, bf, bg, bh, bi, bj, bk, bl int32
	var p, q, r, bm, bn, bo, bp, bq, br, f, bs, o, K, bt, bu, L int32
	var bv, bw, D, N, cF, cG, cH, O, bx, by, P, bz, bA, bB, E int32
	var cI int64
	_, _ = bI, cH
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cI = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto o
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 44286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29040
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+106044, b)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bB = m.G1
	Fn8548(m, bB+44267, 313, bB+1614)
	a = m.M
	E = 0
g:
	m.G0 = b + 80
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 44286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29040
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, N+106044, b+32)
	a = m.M
	goto e
I:
	D = u + 2
	goto c
J:
	D = u + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G27
	if bQ != bR {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	an = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ao != 0 {
		o = ao
		goto d
	}
	f = 321
a:
	bs = m.G1
	Fn8548(m, bs+44267, f, bs+1614)
	a = m.M
	o = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		E = o
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		E = o
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		E = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = o
	goto g
q:
	ah = (2 - l2) & 3
	if ah == 0 {
		W = l2
		goto M
	}
	U = l2
	V = b + 56 + l2<<2
	ai = ah
N:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if bL == 0 {
		D = U
		goto c
	}
	aj = U + 1
	ak = ai + -1
	if ak != 0 {
		U = aj
		V = V + 4
		ai = ak
		goto N
	}
	W = aj
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = W
	v = b + 56 + W<<2
O:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if bM == 0 {
		D = u
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bN != 0 {
		goto P
	}
	D = u + 1
	goto c
F:
	bJ = m.G1
	bK = Fn8649(m, l3, ac, b+64, b+56, l2, F, bJ+44286)
	a = m.M
	if bK < 0 {
		goto e
	}
	goto q
n:
	if l2 != 2 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto h
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bE = m.G1
	bF = Fn8649(m, l3, ac, b+64, b+56, l2, F, bE+44286)
	a = m.M
	if bF < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto q
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto o
P:
	bO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bP == 0 {
		goto J
	}
	al = u + 4
	if al != 2 {
		u = al
		v = v + 16
		goto O
	}
	goto h
K:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[234])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[235])))
	bV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bU, X, bV)
	a = m.M
	if y == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		i = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	i = y
r:
	bZ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[236])))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aw == 0 {
		goto V
	}
	b1 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = b1
W:
	if s != 0 {
		goto X
	}
	A = i
	B = 0
	C = 323
s:
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		p = B
		q = C
		r = 0
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	bh = 0
	if bg != 0 {
		p = B
		q = C
		r = bh
		goto i
	}
	bi = A
	bj = B
	bk = C
	bl = bh
Y:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	p = bj
	q = bk
	r = bl
i:
	if p == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if r == 0 {
		f = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		f = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		f = q
		goto a
	}
	bq = q
	br = r
Z:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	f = bq
	goto a
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, at, bX)
	a = m.M
	if bY != 0 {
		goto aa
	}
	f = 323
	goto a
t:
	au = Fn8544(m, X)
	a = m.M
	if au != 0 {
		i = au
		goto r
	}
	f = 323
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
V:
	b2 = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = b2
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	az = m.Env.PyObject_IsInstance(m, c, s)
	a = m.M
	if az != -1 {
		goto ab
	}
	aA = 0
	j = s
	k = aA
	l = 323
	n = aA
b:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		p = k
		q = l
		r = n
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		p = k
		q = l
		r = n
		goto i
	}
	bi = j
	bj = k
	bk = l
	bl = n
	goto Y
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if az == 0 {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
ad:
	b3 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[237])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aF == 0 {
		goto ae
	}
	b5 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	t = b5
af:
	aG = 324
	if t != 0 {
		goto ag
	}
	A = d
	B = 0
	C = aG
	goto s
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = m.G25
	if aQ == cd {
		goto w
	}
	ce = m.G25
	cf = m.Env.PyType_IsSubtype(m, aQ, ce)
	a = m.M
	if cf != 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if ch < 0 {
		goto x
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[238])))
	ck = m.Env.PyObject_HasAttrWithError(m, c, cj)
	a = m.M
	switch ck + 1 {
	case 0:
		f = 328
		goto a
	case 1:
		goto x
	default:
	}
w:
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[233])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto ah
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	e = cn
ai:
	if e != 0 {
		goto aj
	}
	f = 329
	goto a
ae:
	b6 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	t = b6
	goto af
ag:
	b7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[239])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aI == 0 {
		goto ak
	}
	b9 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	w = b9
al:
	if w != 0 {
		goto am
	}
	A = d
	B = t
	C = aG
	goto s
ak:
	ca = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	w = ca
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aJ = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aJ != 0 {
		o = aJ
		goto d
	}
	f = 324
	goto a
x:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	a8 = 332
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	z = Fn8534(m, cE, b+68, -2147483647)
	a = m.M
	if z == a7 {
		f = a8
		goto a
	}
	a9 = 0
	Fn8580(m, z, a9, a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		f = a8
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	bc = 332
	if bb != 0 {
		f = bc
		goto a
	}
	bq = bc
	br = z
	goto Z
ah:
	co = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	e = co
	goto ai
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
an:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), H)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	x = 329
	if h == 0 {
		j = e
		k = 0
		l = x
		n = H
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cs = m.G13
	if cr != cs {
		goto ao
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW <= 1073741823 {
		goto ap
	}
	g = h
m:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a0 == 0 {
		goto aq
	}
	cv = m.G1
	cw = m.Env.Py_EnterRecursiveCall(m, cv+14034)
	a = m.M
	if cw != 0 {
		j = e
		k = g
		l = x
		n = H
		goto b
	}
	Z = 0
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, g, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		J = a1
		goto C
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx != 0 {
		j = e
		k = g
		l = x
		n = Z
		goto b
	}
	cy = m.G1
	cz = m.G24
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+52899)
	a = m.M
	j = e
	k = g
	l = x
	n = Z
	goto b
D:
	if 1073741823 < Y {
		g = I
		goto m
	}
	aZ = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		g = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = I
	goto m
ao:
	aY = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if aY != 0 {
		goto ar
	}
	j = e
	k = 0
	l = x
	n = h
	goto b
ap:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	Y = aX
	I = h
	goto D
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = ct
	I = aY
	goto D
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		o = J
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		o = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = J
	goto d
aq:
	aa = 0
	a2 = m.Env.PyObject_Call(m, e, g, aa)
	a = m.M
	if a2 == aa {
		j = e
		k = g
		l = x
		n = aa
		goto b
	}
	J = a2
	goto C
}
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, c, ai, bh, D, aj, K, ak, L, al, N, bi, bj, O, am, P int32
	var an, E, bk, bl, bm, Q, bn, bo, ao, R, S, ap, bp, aq, ar, T int32
	var p, q, bq, br, bs, bt, as, b, at, r, bu, u, bv, bw, U, bx int32
	var by, bz, bA, au, g, bB, bC, bD, bE, bF, V, av, aw, ax, ay, bG int32
	var v, bH, bI, W, bJ, bK, bL, bM, az, h, bN, bO, bP, bQ, bR, X int32
	var aA, aB, aC, aD, bS, w, bT, bU, Y, bV, bW, bX, bY, aE, i, bZ int32
	var b0, b1, b2, b3, Z, aF, aG, aH, aI, b4, x, b5, b6, aa, b7, b8 int32
	var b9, ca, aJ, j, cb, cc, cd, ce, cf, ab, aK, aL, aM, aN, cg, y int32
	var ch, ci, ac, cj, ck, cl, aO, k, cm, cn, co, cp, cq, ad, aP, aQ int32
	var aR, cr, z, aS, aT, F, cs, ct, aU, aV, cu, aW, cv, aX, cw, cx int32
	var l, ae, cy, aY, cz, aZ, cA, cB, n, a0, a1, cC, cD, cE, a2, cF int32
	var cG, A, a3, a4, af, ag, d, e, f, a5, ah, a6, s, t, a7, a8 int32
	var o, G, a9, ba, B, H, cH, cI, cJ, I, bb, bc, J, bd, be, bf int32
	var C int32
	var cK int64
	_, _ = bm, cJ
	bg = m.G0
	c = bg - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ai = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bh
	cK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cK
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto r
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto s
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 88386
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 29040
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, E+106044, c)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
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
	bf = m.G1
	Fn8824(m, bf+88311, 1114, bf+1770)
	a = m.M
	C = 0
f:
	m.G0 = c + 80
	return C
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if I == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 88386
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 29040
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, H+106044, c+32)
	a = m.M
	goto d
P:
	B = p + 2
	goto c
Q:
	B = p + 3
	goto c
g:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
R:
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bu = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[243])))
	bv = m.G5
	if u != bv {
		goto S
	}
	bw = m.G5
	if b != bw {
		goto h
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[244])))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto T
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, r, aW)
	a = m.M
	l = cw
U:
	ae = 1120
	if l != 0 {
		goto V
	}
	af = 0
	ag = ae
t:
	d = af
	e = 0
	f = ag
b:
	Fn8783(m, e)
	a = m.M
	Fn8783(m, d)
	a = m.M
	a5 = m.G1
	Fn8824(m, a5+88311, f, a5+1770)
	a = m.M
	ah = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if a6 == ah {
		o = ah
		goto m
	}
	s = a6
	t = ah
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		o = t
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		o = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		C = o
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		C = o
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		C = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	C = o
	goto f
u:
	ao = (2 - l2) & 3
	if ao == 0 {
		T = l2
		goto W
	}
	R = l2
	S = c + 72 + l2<<2
	ap = ao
X:
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if bp == 0 {
		B = R
		goto c
	}
	aq = R + 1
	ar = ap + -1
	if ar != 0 {
		R = aq
		S = S + 4
		ap = ar
		goto X
	}
	T = aq
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = T
	q = c + 72 + T<<2
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if bq == 0 {
		B = p
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if br != 0 {
		goto Z
	}
	B = p + 1
	goto c
M:
	Q = 0
	bn = m.G1
	bo = Fn8985(m, l3, aj, c+56, Q, c+72, l2, D, bn+88386, Q)
	a = m.M
	if bo < Q {
		goto d
	}
	goto u
r:
	if l2 != 2 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	N = 0
	bi = m.G1
	bj = Fn8985(m, l3, aj, c+56, N, c+72, l2, D, bi+88386, N)
	a = m.M
	if bj < N {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	goto s
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bs == 0 {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bt == 0 {
		goto Q
	}
	as = p + 4
	if as != 2 {
		p = as
		q = q + 16
		goto Y
	}
	goto g
v:
	if ay == 0 {
		goto a
	}
	bG = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[245])))
	bH = m.G5
	if v != bH {
		goto ae
	}
	bI = m.G5
	if b == bI {
		goto a
	}
o:
	az = 1117
	h = m.Env.PyObject_RichCompare(m, b, v, int32(3))
	a = m.M
	if h != 0 {
		goto af
	}
	d = 0
	e = b
	f = az
	goto b
h:
	au = 1117
	g = m.Env.PyObject_RichCompare(m, b, u, int32(3))
	a = m.M
	if g != 0 {
		goto ag
	}
	d = 0
	e = b
	f = au
	goto b
S:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = m.G25
	if U == bx {
		goto h
	}
	by = m.G27
	if U != by {
		goto ah
	}
	if b == u {
		goto a
	}
	goto h
ah:
	bz = m.G33
	if U != bz {
		goto h
	}
	if b == u {
		goto a
	}
	bA = m.Env.PyUnicode_Equal(m, b, u)
	a = m.M
	ay = base.B2i32(bA == 0)
	goto v
ag:
	bB = m.G26
	if g == bB {
		goto w
	}
	bC = m.G14
	if g == bC {
		goto w
	}
	bD = m.G5
	if g != bD {
		goto ai
	}
w:
	bE = m.G26
	V = base.B2i32(g == bE)
aj:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ax = 0
	if V < ax {
		d = ax
		e = b
		f = au
		goto b
	}
	ay = V
	goto v
ai:
	bF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	V = bF
	goto aj
y:
	if aD == 0 {
		goto a
	}
	bS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[246])))
	bT = m.G5
	if w != bT {
		goto ak
	}
	bU = m.G5
	if b == bU {
		goto a
	}
p:
	aE = 1117
	i = m.Env.PyObject_RichCompare(m, b, w, int32(3))
	a = m.M
	if i != 0 {
		goto al
	}
	d = 0
	e = b
	f = aE
	goto b
ae:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = m.G25
	if W == bJ {
		goto o
	}
	bK = m.G27
	if W != bK {
		goto am
	}
	if b == v {
		goto a
	}
	goto o
am:
	bL = m.G33
	if W != bL {
		goto o
	}
	if b == v {
		goto a
	}
	bM = m.Env.PyUnicode_Equal(m, b, v)
	a = m.M
	aD = base.B2i32(bM == 0)
	goto y
af:
	bN = m.G26
	if h == bN {
		goto z
	}
	bO = m.G14
	if h == bO {
		goto z
	}
	bP = m.G5
	if h != bP {
		goto an
	}
z:
	bQ = m.G26
	X = base.B2i32(h == bQ)
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aC = 0
	if X < aC {
		d = aC
		e = b
		f = az
		goto b
	}
	aD = X
	goto y
an:
	bR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	X = bR
	goto ao
B:
	if aI == 0 {
		goto a
	}
	b4 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[247])))
	b5 = m.G5
	if x != b5 {
		goto ap
	}
	b6 = m.G5
	if b == b6 {
		goto a
	}
q:
	aJ = 1117
	j = m.Env.PyObject_RichCompare(m, b, x, int32(3))
	a = m.M
	if j != 0 {
		goto aq
	}
	d = 0
	e = b
	f = aJ
	goto b
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = m.G25
	if Y == bV {
		goto p
	}
	bW = m.G27
	if Y != bW {
		goto ar
	}
	if b == w {
		goto a
	}
	goto p
ar:
	bX = m.G33
	if Y != bX {
		goto p
	}
	if b == w {
		goto a
	}
	bY = m.Env.PyUnicode_Equal(m, b, w)
	a = m.M
	aI = base.B2i32(bY == 0)
	goto B
al:
	bZ = m.G26
	if i == bZ {
		goto C
	}
	b0 = m.G14
	if i == b0 {
		goto C
	}
	b1 = m.G5
	if i != b1 {
		goto as
	}
C:
	b2 = m.G26
	Z = base.B2i32(i == b2)
at:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto D
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aH = 0
	if Z < aH {
		d = aH
		e = b
		f = aE
		goto b
	}
	aI = Z
	goto B
as:
	b3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Z = b3
	goto at
E:
	if aN == 0 {
		goto a
	}
	cg = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[248])))
	ch = m.G5
	if y != ch {
		goto au
	}
	ci = m.G5
	if b != ci {
		goto i
	}
	z = 0
j:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	if z == 0 {
		goto l
	}
	F = 0
	cs = m.G4
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	Fn8857(m, ct, F, F, F)
	a = m.M
	af = F
	ag = 1119
	goto t
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = m.G25
	if aa == b7 {
		goto q
	}
	b8 = m.G27
	if aa != b8 {
		goto av
	}
	if b == x {
		goto a
	}
	goto q
av:
	b9 = m.G33
	if aa != b9 {
		goto q
	}
	if b == x {
		goto a
	}
	ca = m.Env.PyUnicode_Equal(m, b, x)
	a = m.M
	aN = base.B2i32(ca == 0)
	goto E
aq:
	cb = m.G26
	if j == cb {
		goto G
	}
	cc = m.G14
	if j == cc {
		goto G
	}
	cd = m.G5
	if j != cd {
		goto aw
	}
G:
	ce = m.G26
	ab = base.B2i32(j == ce)
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto H
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	aM = 0
	if ab < aM {
		d = aM
		e = b
		f = aJ
		goto b
	}
	aN = ab
	goto E
aw:
	cf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = cf
	goto ax
ay:
	cr = m.Env.PyUnicode_Equal(m, b, y)
	a = m.M
	z = base.B2i32(cr == 0)
	goto j
i:
	aO = 1117
	k = m.Env.PyObject_RichCompare(m, b, y, int32(3))
	a = m.M
	if k != 0 {
		goto az
	}
	d = 0
	e = b
	f = aO
	goto b
au:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = m.G25
	if ac == cj {
		goto i
	}
	ck = m.G27
	if ac != ck {
		goto aA
	}
	if b != y {
		goto i
	}
	z = 0
	goto j
aA:
	cl = m.G33
	if ac != cl {
		goto i
	}
	if b != y {
		goto ay
	}
	z = 0
	goto j
az:
	cm = m.G26
	if k == cm {
		goto I
	}
	cn = m.G14
	if k == cn {
		goto I
	}
	co = m.G5
	if k != co {
		goto aB
	}
I:
	cp = m.G26
	ad = base.B2i32(k == cp)
aC:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aR = 0
	if aR <= ad {
		z = ad
		goto j
	}
	d = aR
	e = b
	f = aO
	goto b
aB:
	cq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ad = cq
	goto aC
T:
	cx = m.Env.PyObject_GetAttr(m, r, aW)
	a = m.M
	l = cx
	goto U
V:
	cy = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[249])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aZ == 0 {
		goto aD
	}
	cA = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l, aY)
	a = m.M
	n = cA
aE:
	if n != 0 {
		goto aF
	}
	d = 0
	e = l
	f = ae
	goto b
aD:
	cB = m.Env.PyObject_GetAttr(m, l, aY)
	a = m.M
	n = cB
	goto aE
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+87)))
	if cD&16 == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if a2 == 0 {
		goto L
	}
	cF = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, n, b)
	a = m.M
	A = cF
aG:
	if A == 0 {
		af = n
		ag = ae
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		s = r
		t = A
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		s = r
		t = A
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = r
	t = A
	goto n
L:
	cG = m.Env.PyObject_GetAttr(m, n, b)
	a = m.M
	A = cG
	goto aG
}
func Fn10140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bB, b, bC, K, L, aa, N, bD, bE, k, t, bF, bG, bH, u int32
	var ab, c, O, l, bI, bJ, bK, v, bL, bM, bN, ac, ad, ae, af, ag int32
	var w, P, bO, bP, bQ, ah, ai, bR, bS, d, aj, ak, al, am, bT, bU int32
	var x, an, Q, ao, ap, aq, ar, as, bV, at, bW, au, bX, bY, e, bZ int32
	var b0, b1, b2, av, aw, ax, ay, az, aA, b3, b4, y, aB, aC, aD, aE int32
	var b5, aF, b6, b7, aG, n, aH, g, R, b8, aI, aJ, S, aK, p, aL int32
	var T, aM, h, i, U, b9, aN, ca, aO, cb, cc, f, aP, cd, ce, cf int32
	var cg, aQ, aR, aS, aT, aU, V, ch, ci, z, aV, aW, aX, aY, aZ, A int32
	var a0, a1, a2, a3, a4, a5, o, B, C, cj, ck, D, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, W, X, be, E, bf, bg, bh, bi, bj, bk, F, bl int32
	var bm, bn, G, bo, bp, bq, H, br, bs, q, r, bt, bu, bv, bw, j int32
	var bx, Y, by, I, J, bz, bA, s int32
	var cl int64
	_, _, _ = bH, bN, ck
	Z = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bC = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == Z {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 64752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+106044, b)
	a = m.M
b:
	aG = m.G1
	Fn9992(m, aG+64648, 454, aG+1036)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
w:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		s = J
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		s = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = J
	goto c
a:
	bx = m.G1
	Fn9992(m, bx+64648, j, bx+1036)
	a = m.M
	Y = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if by == Y {
		s = Y
		goto c
	}
	I = by
	J = Y
	goto w
x:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	j = bw
	goto a
y:
	if q == 0 {
		j = r
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		j = r
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		j = r
		goto a
	}
	bv = q
	bw = r
	goto x
f:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)+92))
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	if g == R {
		goto N
	}
	b8 = m.G5
	if g != b8 {
		goto O
	}
N:
	if g == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aM = 0
	h = aM
	i = aM
	U = R
P:
	Fn10094(m, n, b+76, b+72, b+68)
	a = m.M
	b9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[253])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aO == 0 {
		goto Q
	}
	cb = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	f = cb
R:
	aP = 458
	if f != 0 {
		goto S
	}
	W = 0
	X = aP
z:
	be = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = U
	if E == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == bn {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == bq {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	q = W
	r = X
	goto y
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	af = b + 60
	ag = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[251])))
	P = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[252])))
	if P != bO {
		goto V
	}
	ah = 24
W:
	ai = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	if ai == 0 {
		goto A
	}
	bR = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, af, -2147483646, 0)
	a = m.M
	d = bR
X:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if d == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
Y:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bU, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto n
	}
	Q = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		ap = Q
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao
Z:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto C
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	bV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[253])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if au == 0 {
		goto aa
	}
	bX = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = bX
ab:
	if e != 0 {
		goto ac
	}
	j = 458
	goto a
ad:
	if k == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
o:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto T
	}
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+52746)
	a = m.M
	goto f
u:
	if l2 != 1 {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto o
v:
	N = 0
	bD = m.G1
	bE = Fn10093(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, bD+64752, N)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < N {
		goto ad
	}
	if l2 != 0 {
		c = k
		goto o
	}
	if k != 0 {
		c = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 64752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106664
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, t+106044, b+32)
	a = m.M
	goto b
L:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto v
A:
	bS = m.Env.PyObject_VectorcallDict(m, w, af, int32(-2147483646), int32(0))
	a = m.M
	d = bS
	goto X
V:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+85)))
	if bP&8 == 0 {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ah = bQ
	goto W
aa:
	bY = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = bY
	goto ab
ac:
	bZ = m.G26
	if e == bZ {
		goto D
	}
	b0 = m.G14
	if e == b0 {
		goto D
	}
	b1 = m.G5
	if e != b1 {
		goto ag
	}
D:
	b2 = m.G26
	aw = base.B2i32(e == b2)
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto E
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if aw == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ai:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto F
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if y != 0 {
		goto aj
	}
	j = 459
	goto a
ag:
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= av {
		aw = av
		goto ah
	}
	q = e
	r = 458
	goto y
d:
	b5 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aF {
		goto ak
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aF + 1
ak:
	b7 = m.G5
	I = c
	J = b7
	goto w
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
O:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
al:
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p != 0 {
		goto am
	}
	T = 0
G:
	h = T
	i = S
	U = g
	goto P
am:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		T = p
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	T = p
	goto G
Q:
	cc = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	f = cc
	goto R
S:
	cd = m.G26
	if f == cd {
		goto H
	}
	ce = m.G14
	if f == ce {
		goto H
	}
	cf = m.G5
	if f != cf {
		goto an
	}
H:
	cg = m.G26
	aR = base.B2i32(f == cg)
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto I
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if aR == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ap:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483647), V)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if z != 0 {
		goto aq
	}
	W = V
	X = 459
	goto z
an:
	aQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aQ < 0 {
		W = f
		X = aP
		goto z
	}
	aR = aQ
	goto ao
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = U
	if A == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cj == o {
		goto K
	}
	ck = m.Env.PyException_SetTraceback(m, C, o)
	a = m.M
K:
	D = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = C
	if D == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	ba = 456
	if o == 0 {
		j = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		j = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	bd = 456
	if bc != 0 {
		j = bd
		goto a
	}
	bv = o
	bw = bd
	goto x
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn10515(m *base.Module, l0 int32) int32 {
	a := m.M
	var bA, d, bB, ac, bC, bD, bE, ad, ae, z, K, af, ag, ah, ai, aj int32
	var ak, L, bF, bG, bH, bI, N, al, O, am, bJ, an, P, bK, ao, bL int32
	var ap, aq, ar, as, Q, at, au, R, A, S, T, av, bM, aw, ax, B int32
	var bN, C, bO, ay, az, aA, aB, U, aC, V, bP, bQ, bR, aD, bS, aE int32
	var x, aF, aG, aH, aI, bT, bU, aJ, bV, bW, bX, bY, W, bZ, b0, b1 int32
	var b2, X, b3, b4, aK, b5, b6, l, Y, b7, b8, Z, b9, n, ca, cb int32
	var s, aL, cc, aM, u, aN, aO, cd, ce, cf, aP, aQ, aR, aS, p, cg int32
	var ch, v, aT, ci, cj, ck, aU, aV, e, y, cl, cm, q, aW, aX, aY int32
	var cn, aZ, co, a0, cp, cq, f, a1, a2, D, cr, a3, cs, ct, g, E int32
	var cu, cv, cw, cx, r, cy, cz, cA, cB, a4, cC, cD, a5, a6, a7, a8 int32
	var cE, cF, t, cG, a9, cH, cI, cJ, ba, bb, bc, bd, be, bf, bg, bh int32
	var w, bi, bj, cK, cL, cM, bk, bl, F, G, H, I, o, h, i, j int32
	var k, bm, bn, bo, bp, bq, br, bs, bt, bu, b, c, cN, bv, cO, cP int32
	var aa, bw, J, cQ, bx, by, cR, cS, cT, cU, cV, cW, bz, ab int32
	_, _, _ = bJ, cy, cG
	bA = m.G0
	d = bA - 256
	m.G0 = d
	bB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[256])))
	if ac == 0 {
		goto u
	}
	if ac != l0 {
		goto v
	}
	ab = 0
h:
	m.G0 = d + 256
	return ab
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
w:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[256]))) = l0
	z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[257]))) = z
	K = 0
	if z != 0 {
		goto x
	}
	b = K
	c = 1
a:
	cN = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[256])))
	if bv == 0 {
		goto y
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[257])))
	if b^1|base.B2i32(cP == 0) != 0 {
		J = bv
		goto z
	}
	aa = m.G1
	Fn10525(m, aa+79491, c, aa+2990)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[256])))
	if bw == 0 {
		goto b
	}
	J = bw
z:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[256]))) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[256])))
	if cW != 0 {
		goto A
	}
	bz = -1
B:
	ab = bz
	goto h
v:
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+105174)
	a = m.M
	ab = -1
	goto h
x:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
C:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[258]))) = ah
	if ah == 0 {
		b = K
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[259]))) = aj
	if aj == 0 {
		b = K
		c = 1
		goto a
	}
	ak = 0
	L = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[258])))
	bH = m.Env.PyObject_SetAttrString(m, bF, L+87812, bG)
	a = m.M
	if !(ak <= bH) {
		b = ak
		c = 1
		goto a
	}
	bI = m.G7
	N = *(*int32)(unsafe.Add(a, uint32(bI)))
	if N&-65536 == 51314688 {
		goto D
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(N) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(N)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O + 79496
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O + 57452
	am = d + 48
	bJ = m.Env.PyOS_snprintf(m, am, int32(200), O+78831, d+al)
	a = m.M
	an = 1
	P = 0
	bK = m.Env.PyErr_WarnEx(m, P, am, an)
	a = m.M
	if bK < P {
		b = P
		c = an
		goto a
	}
D:
	ao = 0
	bL = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[260]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+106664, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[261]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	Q = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+106664, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[262]))) = au
	if au == Q {
		b = Q
		c = 1
		goto a
	}
	R = 0
	A = R
	S = R
	T = R
E:
	av = m.G1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(av+593376+A))))
	aw = bM & 63
	ax = 0
	B = m.Env.PyUnicode_DecodeUTF8(m, av+593520+S, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	if B == ax {
		C = B
		goto i
	}
	if uint32(T) < 5 {
		C = B
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = bN
i:
	if C != 0 {
		goto F
	}
	b = 0
	c = 1
	goto a
G:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+593520+ay, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[263]))) = aB
	U = 0
	aC = 1
	if aB == U {
		b = U
		c = aC
		goto a
	}
	V = 88
H:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+1013380+V)))
	bR = m.Env.PyObject_Hash(m, bQ)
	a = m.M
	if bR == -1 {
		b = U
		c = aC
		goto a
	}
	aD = V + 4
	if aD != 224 {
		V = aD
		goto H
	}
	bS = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	aE = 1
	x = m.Env.PyTuple_Pack(m, aE, d)
	a = m.M
	if x == 0 {
		goto I
	}
	aF = m.G1
	aG = Fn10516(m, 0, aF+871776, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[264]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		aJ = aG
		goto J
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[264])))
	aJ = bU
J:
	if aJ != 0 {
		goto j
	}
I:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto j
	}
	b = 1
	c = aE
	goto a
F:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO+1013380+A+88))) = C
	ay = S + aw
	az = T + 1
	if az != 33 {
		A = A + 4
		S = ay
		T = az
		goto E
	}
	goto G
j:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		goto c
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[265])))
	if bY == 0 {
		goto L
	}
	W = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[256])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[266])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[267])))
	b2 = m.Env.PyObject_SetAttr(m, bZ, b0, b1)
	a = m.M
	if b2 < 0 {
		goto c
	}
L:
	X = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if X == 0 {
		goto c
	}
	b3 = m.G1
	b4 = m.Env.PyDict_GetItemString(m, X, b3+79496)
	a = m.M
	if b4 != 0 {
		goto M
	}
	aK = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	b6 = m.Env.PyDict_SetItemString(m, X, aK+79496, b5)
	a = m.M
	if b6 < 0 {
		goto c
	}
M:
	l = m.G1
	Y = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[270]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271]))) = l + 1013596
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272]))) = l + 1013580
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273]))) = l + 1013576
	b7 = Fn10517(m)
	a = m.M
	if b7 < 0 {
		goto c
	}
	b8 = Fn10518(m)
	a = m.M
	if b8 < 0 {
		goto c
	}
	Z = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b9
	n = 1
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276])))
	s = Fn10519(m, ca, d+48, n, cb, n)
	a = m.M
	if s != 0 {
		goto N
	}
	b = n
	c = 2
	goto a
c:
	bu = 1
	b = bu
	c = bu
	goto a
N:
	aL = 2
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[274])))
	u = Fn10520(m, s, aM)
	a = m.M
	if u != 0 {
		goto O
	}
	aN = 0
	F = s
	G = aL
	H = aN
	I = aN
e:
	o = F
	h = G
	i = H
	j = I
	k = 0
d:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if i == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if k == 0 {
		b = n
		c = h
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		b = n
		c = h
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		b = n
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = n
	c = h
	goto a
O:
	aO = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[257])))
	cf = m.Env.PyDict_SetItem(m, ce, aM, u)
	a = m.M
	if cf < aO {
		F = s
		G = aL
		H = u
		I = aO
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	p = 0
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[277])))
	v = Fn10519(m, ch, p, p, p, p)
	a = m.M
	if v == 0 {
		b = n
		c = 3
		goto a
	}
	aT = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[257])))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[277])))
	ck = m.Env.PyDict_SetItem(m, ci, cj, v)
	a = m.M
	if 0 <= ck {
		goto P
	}
	aW = v
	aX = 3
Q:
	aY = 0
	o = aW
	h = aX
	i = aY
	j = aY
	k = p
	goto d
R:
	cn = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[278])))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a0 == 0 {
		goto S
	}
	cp = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, q, aZ)
	a = m.M
	f = cp
T:
	if f != 0 {
		goto U
	}
	o = e
	h = y
	i = q
	j = 0
	k = p
	goto d
P:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		b = n
		c = 6
		goto a
	}
	y = 6
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[277])))
	q = Fn10521(m, cm)
	a = m.M
	if q != 0 {
		goto R
	}
	aW = e
	aX = y
	goto Q
S:
	cq = m.Env.PyObject_GetAttr(m, q, aZ)
	a = m.M
	f = cq
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	D = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[279])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[280])))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[281])))
	g = Fn10522(m, f, cr, a3, a3, e, cs, ct)
	a = m.M
	if g == 0 {
		o = e
		h = y
		i = 0
		j = f
		k = p
		goto d
	}
	E = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[282])))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[280])))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[257])))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[283])))
	r = Fn10523(m, cu, cv, cw, cx)
	a = m.M
	if r == 0 {
		o = e
		h = 10
		i = g
		j = f
		k = p
		goto d
	}
	cy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = m.G9
	cB = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[284])))
	if cz != cA {
		goto V
	}
	cC = m.Env.PyDict_SetItem(m, g, a4, r)
	a = m.M
	a5 = cC
W:
	if 0 <= a5 {
		goto X
	}
	o = e
	h = 10
	i = g
	j = f
	k = r
	goto d
V:
	cD = m.Env.PyObject_SetItem(m, g, a4, r)
	a = m.M
	a5 = cD
	goto W
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[279])))
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[260])))
	t = Fn10524(m, f, cE, cF, g, e)
	a = m.M
	if t == 0 {
		F = e
		G = y
		H = g
		I = f
		goto e
	}
	cG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	a9 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[257])))
	cI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[279])))
	cJ = m.Env.PyDict_SetItem(m, cH, cI, t)
	a = m.M
	if cJ < 0 {
		o = e
		h = y
		i = g
		j = f
		k = t
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto c
	}
	bi = 0
	bj = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[257])))
	cL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[285])))
	cM = m.Env.PyDict_SetItem(m, cK, cL, w)
	a = m.M
	if !(bi <= cM) {
		F = w
		G = 1
		H = bi
		I = 0
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
y:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto b
	}
	cS = m.G1
	cT = m.G3
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+79491)
	a = m.M
	goto b
A:
	bz = 0
	goto B
}
func Fn11529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, I, bz, J, K, aa, L, ab, N, ac, O, ad, bA, bB, ae int32
	var bC, af, bD, ag, o, bE, P, bF, Q, bG, y, ah, R, S, ai, T int32
	var aj, U, ak, bH, al, bI, am, p, bJ, an, ao, bK, bL, bM, c, ap int32
	var d, bN, i, bO, aq, bP, ar, bQ, bR, as, at, au, bS, av, bT, aw int32
	var bU, bV, ax, ay, bW, V, bX, q, az, aA, bY, bZ, b0, aB, e, aC int32
	var b1, W, b2, r, aD, aE, b3, b4, b5, aF, k, b6, b7, X, Y, aG int32
	var aH, aI, aJ, s, l, aK, aL, j, aM, aN, aO, aP, aQ, aR, b8, aS int32
	var b9, aT, ca, cb, aU, aV, aW, cc, cd, ce, cf, aX, aY, aZ, a0, a1 int32
	var a2, t, cg, ch, ci, cj, h, u, g, ck, a3, cl, a4, cm, cn, a5 int32
	var a6, a7, a8, a9, ba, v, w, bb, bc, bd, be, f, bf, n, z, bg int32
	var bh, A, bi, bj, B, bk, bl, C, bm, bn, Z, D, co, cp, cq, E int32
	var bo, bp, F, bq, br, G, bs, bt, H, bu, bv, bw, x int32
	var bx, cr, cs int64
	_, _, _ = bJ, bM, cq
	by = m.G0
	b = by - 112
	m.G0 = b
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	I = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	cr = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	bJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto K
	}
	an = p + 7696
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 3 {
		goto M
	}
	ao = 4
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, p+106044, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bw = m.G1
	Fn11419(m, bw+82795, 114, bw+1690)
	a = m.M
	x = 0
e:
	m.G0 = b + 112
	return x
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29040
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, D+106044, b+32)
	a = m.M
	goto f
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = m.Env.PyObject_GetIter(m, bN)
	a = m.M
	if i != 0 {
		goto O
	}
	f = 115
a:
	bf = m.G1
	Fn11419(m, bf+82795, f, bf+1690)
	a = m.M
	n = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		x = n
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		x = n
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		x = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = n
	goto e
o:
	switch l2 + -3 {
	case 0:
		R = 0
		goto u
	case 1:
		goto P
	default:
		goto J
	}
p:
	bA = m.G1
	bB = Fn11515(m, l3, l1+l2<<2, b+64, b+96, l2, J, bA+86521)
	a = m.M
	if bB < 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae != 0 {
		o = ae
		goto Q
	}
	bC = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < af {
		goto R
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	o = ag
Q:
	if 2 < uint32(l2) {
		c = o
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto S
	}
	Z = l2
	goto j
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
S:
	P = l2 + 1
	if P == 3 {
		c = o
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bF == 0 {
		Z = P
		goto j
	}
	Q = l2 + 2
	if Q == 3 {
		c = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bG == 0 {
		Z = Q
		goto j
	}
	c = o
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if R != 0 {
		c = R
		goto b
	}
	bH = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < al {
		goto aa
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	c = am
	goto b
P:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	R = y
	goto u
K:
	an = p + 8377
	goto L
M:
	ao = 3
	goto N
O:
	bO = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[289])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if ar == 0 {
		goto ac
	}
	bQ = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, d, aq, i)
	a = m.M
	as = bQ
ad:
	if 0 <= as {
		goto ae
	}
	v = i
	w = 115
v:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		f = w
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		f = w
		goto a
	}
	bd = v
	be = w
af:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	f = be
	goto a
ac:
	bR = m.Env.PyObject_SetAttr(m, d, aq, i)
	a = m.M
	as = bR
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bS = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[290])))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aw == 0 {
		goto ag
	}
	bU = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, d, av, ap)
	a = m.M
	ax = bU
ah:
	if 0 <= ax {
		goto ai
	}
	f = 116
	goto a
ag:
	bV = m.Env.PyObject_SetAttr(m, d, av, ap)
	a = m.M
	ax = bV
	goto ah
ai:
	ay = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[291])))
	V = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[292])))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bW, V, bX)
	a = m.M
	if q == 0 {
		goto aj
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		e = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	e = q
x:
	aC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[291])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[293])))
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b1, W, b2)
	a = m.M
	if r == 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		k = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	k = r
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G32
	if b6 == b7 {
		goto al
	}
	s = e
	l = 0
	aK = b + 68
	aL = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	j = Fn11441(m, s, aK, aL)
	a = m.M
	if l == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if j != 0 {
		goto an
	}
	f = 117
	goto a
aj:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto B
	}
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aA, bZ)
	a = m.M
	if b0 != 0 {
		goto ao
	}
	f = 117
	goto a
B:
	aB = Fn11442(m, V)
	a = m.M
	if aB != 0 {
		e = aB
		goto x
	}
	f = 117
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
C:
	if a1 == 0 {
		goto ap
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	g = c
c:
	ck = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[298])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if a4 == 0 {
		goto aq
	}
	cm = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, d, a3, g)
	a = m.M
	a5 = cm
ar:
	if 0 <= a5 {
		goto as
	}
	v = g
	w = 118
	goto v
D:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY <= 1073741823 {
		goto at
	}
	f = 117
	goto a
ak:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto au
	}
	b3 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aE, b4)
	a = m.M
	if b5 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aF = Fn11442(m, W)
	a = m.M
	if aF == 0 {
		goto D
	}
	k = aF
	goto y
al:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
av:
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto E
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	s = X
	l = Y
	aK = b + 64
	aL = 2
	goto am
an:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[294])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aT == 0 {
		goto ax
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, d, aS, j)
	a = m.M
	aU = ca
ay:
	if 0 <= aU {
		goto az
	}
	v = j
	w = 117
	goto v
ax:
	cb = m.Env.PyObject_SetAttr(m, d, aS, j)
	a = m.M
	aU = cb
	goto ay
az:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cc = m.G26
	if c == cc {
		goto G
	}
	cd = m.G14
	if c == cd {
		goto G
	}
	ce = m.G5
	if c != ce {
		goto aA
	}
G:
	cf = m.G26
	a1 = base.B2i32(c == cf)
	goto C
aA:
	aX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aX {
		a1 = aX
		goto C
	}
	f = 118
	goto a
at:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	a0 = 117
	if aZ != 0 {
		f = a0
		goto a
	}
	bd = e
	be = a0
	goto af
ap:
	t = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[295])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[291])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	h = Fn11415(m, t+889092, cg, ch, ci, cj)
	a = m.M
	if h == 0 {
		f = 118
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	if u == 1073741823 {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = h
	goto c
aq:
	cn = m.Env.PyObject_SetAttr(m, d, a3, g)
	a = m.M
	a5 = cn
	goto ar
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto t
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto t
}
func Fn12030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, aG, ca, R, aH, ac, aI, ad, aJ, cb, cc, ae, aK, af, aL int32
	var S, cd, ce, cf, cg, ch, aM, ag, ah, aN, ci, aO, aP, ai, p, q int32
	var cj, ck, cl, cm, aQ, cn, c, B, k, co, aR, cp, aj, aS, cq, cr int32
	var g, r, cs, ct, e, cu, aT, cv, aU, cw, cx, T, l, aV, C, aW int32
	var aX, aY, cy, cz, ak, al, aZ, a0, a1, a2, a3, am, D, a4, E, a5 int32
	var a6, a7, a8, F, a9, ba, bb, G, cA, bc, cB, bd, cC, cD, n, be int32
	var bf, o, bg, bh, H, bi, bj, cE, an, bk, cF, cG, f, s, I, cH int32
	var cI, d, bl, bm, bn, cJ, bo, cK, bp, cL, cM, J, bq, br, bs, bt int32
	var cN, bu, cO, bv, cP, cQ, U, h, bw, K, ao, bx, by, cR, cS, ap int32
	var aq, bz, bA, bB, bC, bD, ar, bE, L, N, bF, bG, bH, bI, O, bJ int32
	var bK, bL, t, bM, bN, bO, bP, bQ, bR, V, W, as, at, au, bS, bT int32
	var bU, bV, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, bW, u, v int32
	var i, w, x, y, z, A, bX, bY, bZ, j, X, b0, b1, Y, b2, b3 int32
	var P, Z, cT, cU, cV, aa, b4, b5, ab, b6, b7, b8, Q int32
	var cW int64
	_, _ = cf, cV
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	cW = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto n
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 18297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 29040
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, S+106044, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	b8 = m.G1
	Fn11761(m, b8+18272, 407, b8+1278)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 18297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29040
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Z+106044, b+32)
	a = m.M
	goto d
G:
	P = p + 2
	goto a
H:
	P = p + 3
	goto a
g:
	cn = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[301])))
	aR = Fn12031(m, k, co)
	a = m.M
	if B <= aR {
		goto I
	}
	bf = 408
J:
	o = 0
	u = o
	v = o
	i = o
	w = o
	x = bf
	y = o
	z = o
	A = o
b:
	Fn11720(m, u)
	a = m.M
	Fn11720(m, z)
	a = m.M
	Fn11720(m, w)
	a = m.M
	Fn11720(m, y)
	a = m.M
	Fn11720(m, v)
	a = m.M
	Fn11720(m, A)
	a = m.M
	bX = m.G1
	Fn11761(m, bX+18272, x, bX+1278)
	a = m.M
	if i == 0 {
		j = B
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		j = B
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		j = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = B
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		Q = j
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		Q = j
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		Q = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = j
	goto f
p:
	aM = (2 - l2) & 3
	if aM == 0 {
		ai = l2
		goto K
	}
	ag = l2
	ah = b + 72 + l2<<2
	aN = aM
L:
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ci == 0 {
		P = ag
		goto a
	}
	aO = ag + 1
	aP = aN + -1
	if aP != 0 {
		ag = aO
		ah = ah + 4
		aN = aP
		goto L
	}
	ai = aO
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ai
	q = b + 72 + ai<<2
M:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cj == 0 {
		P = p
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if ck != 0 {
		goto N
	}
	P = p + 1
	goto a
D:
	cg = m.G1
	ch = Fn11947(m, l3, aH, b+56, b+72, l2, R, cg+18297)
	a = m.M
	if ch < 0 {
		goto d
	}
	goto p
n:
	if l2 != 2 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto g
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cb = m.G1
	cc = Fn11947(m, l3, aH, b+56, b+72, l2, R, cb+18297)
	a = m.M
	if cc < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
E:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto o
N:
	cl = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cl == 0 {
		goto G
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cm == 0 {
		goto H
	}
	aQ = p + 4
	if aQ != 2 {
		p = aQ
		q = q + 16
		goto M
	}
	goto g
k:
	bW = 0
	u = bW
	v = aA
	i = aB
	w = aC
	x = aD
	y = aE
	z = aF
	A = bW
	goto b
l:
	aA = 0
	aB = av
	aC = aw
	aD = ax
	aE = ay
	aF = az
	goto k
q:
	av = bS
	aw = bT
	ax = bU
	ay = 0
	az = bV
	goto l
m:
	bS = as
	bT = 0
	bU = at
	bV = au
	goto q
h:
	as = V
	at = W
	au = 0
	goto m
r:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	V = bQ
	W = bR
	goto h
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		j = bM
		goto c
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	j = bO
	goto c
T:
	cN = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[302])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bv == 0 {
		goto U
	}
	cP = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	U = cP
V:
	if U != 0 {
		goto W
	}
	av = f
	aw = I
	ax = 414
	ay = d
	az = J
	goto l
s:
	av = bq
	aw = br
	ax = bs
	ay = bt
	az = 0
	goto l
X:
	cJ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[303])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bp == 0 {
		goto Y
	}
	cL = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	J = cL
Z:
	if J != 0 {
		goto T
	}
	bq = f
	br = I
	bs = s
	bt = d
	goto s
t:
	bS = bl
	bT = bm
	bU = bn
	bV = 0
	goto q
aa:
	bg = 0
	bh = Fn11992(m, k, n)
	a = m.M
	if bg <= bh {
		goto ab
	}
	H = 0
	u = n
	v = H
	i = H
	w = bg
	x = be
	y = H
	z = H
	A = H
	goto b
I:
	if aR == 0 {
		goto ac
	}
	cp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[304])))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		g = aj
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[304])))
	g = cr
ad:
	r = 410
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[305])))
	e = Fn11756(m, ct)
	a = m.M
	if e == 0 {
		V = g
		W = r
		goto h
	}
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[302])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aU == 0 {
		goto ae
	}
	cw = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	T = cw
af:
	if T == 0 {
		bl = g
		bm = e
		bn = r
		goto t
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bq = g
		br = e
		bs = r
		bt = T
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	C = m.Env.PyUnicode_Format(m, g, l)
	a = m.M
	if C != 0 {
		goto ah
	}
	aW = 0
	aA = l
	aB = g
	aC = e
	aD = r
	aE = aW
	aF = aW
	goto k
ac:
	cA = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[306])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bd == 0 {
		goto ai
	}
	cC = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	n = cC
aj:
	be = 411
	if n != 0 {
		goto aa
	}
	bf = be
	goto J
ae:
	cx = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	T = cx
	goto af
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G32
	if cy == cz {
		goto ak
	}
	a3 = b + 60
	am = 0
	D = e
	a4 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	E = Fn11754(m, D, a3, a4)
	a = m.M
	Fn11720(m, am)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if E == 0 {
		V = g
		W = r
		goto h
	}
	F = 0
	Fn11795(m, E, F, F, F)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		as = g
		at = r
		au = F
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	bb = 410
	G = 0
	if ba != 0 {
		u = G
		v = G
		i = g
		w = G
		x = bb
		y = G
		z = F
		A = G
		goto b
	}
	bP = E
	bQ = g
	bR = bb
	goto r
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	a3 = b + 56
	am = al
	D = ak
	a4 = 2
	goto al
ai:
	cD = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	n = cD
	goto aj
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bh == 0 {
		goto S
	}
	cE = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[307])))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		f = an
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[307])))
	f = cG
ao:
	s = 413
	I = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[305])))
	d = Fn11756(m, cI)
	a = m.M
	if d != 0 {
		goto X
	}
	bl = f
	bm = I
	bn = s
	goto t
Y:
	cM = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	J = cM
	goto Z
U:
	cQ = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	U = cQ
	goto V
W:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if h == 0 {
		aA = U
		aB = f
		aC = I
		aD = s
		aE = d
		aF = J
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	K = m.Env.PyUnicode_Format(m, f, h)
	a = m.M
	if K == 0 {
		ao = 0
		u = ao
		v = ao
		i = f
		w = I
		x = s
		y = d
		z = ao
		A = h
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G32
	if cR == cS {
		goto aq
	}
	bD = b + 60
	ar = 0
	bE = -2147483647
	L = d
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	N = Fn11754(m, L, bD, bE)
	a = m.M
	Fn11720(m, ar)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if N == 0 {
		V = f
		W = s
		goto h
	}
	O = 0
	Fn11795(m, N, O, O, O)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		as = f
		at = s
		au = O
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	bL = 413
	t = 0
	if bK == t {
		bP = N
		bQ = f
		bR = bL
		goto r
	}
	u = t
	v = t
	i = f
	w = t
	x = bL
	y = t
	z = O
	A = t
	goto b
aq:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz + 1
as:
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
at:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bD = b + 56
	ar = aq
	bE = 2
	L = ap
	goto ar
}
func Fn12114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, by, c, bz, S, T, ae, bA, bB, u, G, bC, bD, bE, H, af int32
	var w, ag, I, ah, bF, ai, aj, z, bG, J, bH, bI, bJ, ak, al, U int32
	var bK, am, an, ao, ap, aq, ar, b, as, bL, K, bM, at, bN, au, bO int32
	var bP, o, av, aw, bQ, ax, bR, ay, bS, bT, i, az, aA, aB, L, aC int32
	var bU, aD, aE, x, bV, bW, aF, aG, aH, aI, r, aJ, aK, bX, A, bY int32
	var bZ, b0, b1, b2, l, aL, aM, aN, aO, b3, b4, V, b5, b6, b7, B int32
	var N, aP, aQ, aR, b8, b9, W, aS, d, aT, aU, ca, cb, cc, cd, aV int32
	var aW, aX, v, aY, ce, aZ, X, cf, a0, cg, ch, p, a1, O, ci, a2 int32
	var cj, a3, ck, cl, j, a4, a5, a6, P, a7, cm, a8, a9, y, cn, co int32
	var ba, bb, bc, bd, s, be, bf, cp, C, cq, cr, cs, ct, cu, q, bg int32
	var bh, bi, bj, cv, cw, Y, cx, cy, cz, D, Q, bk, bl, bm, cA, cB int32
	var bn, t, bo, bp, bq, E, Z, aa, ab, ac, e, f, g, h, br, k int32
	var n, bs, bt, R, bu, bv, F int32
	var cC, bw, bx int64
	_, _, _, _, _, _, _ = bE, bG, bJ, bV, b9, cn, cB
	ad = 0
	by = m.G0
	c = by - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	bz = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cC
	if l3 == ad {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 62890
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 106664
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, J+106044, c)
	a = m.M
c:
	ar = m.G1
	Fn11761(m, ar+62867, 1070, ar+1278)
	a = m.M
	F = 0
d:
	m.G0 = c + 80
	return F
b:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if R == 0 {
		F = k
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		F = k
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = k
	goto d
a:
	Fn11720(m, f)
	a = m.M
	Fn11720(m, g)
	a = m.M
	br = m.G1
	Fn11761(m, br+62867, h, br+1278)
	a = m.M
	k = 0
	n = e
	goto b
e:
	e = aa
	f = ab
	g = 0
	h = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		K = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = bL
C:
	bM = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[311])))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if au == 0 {
		goto D
	}
	bO = m.T0[au].(func(*base.Module, int32, int32) int32)(m, K, at)
	a = m.M
	o = bO
E:
	av = 1081
	if o != 0 {
		goto F
	}
	aw = 0
	e = b
	f = aw
	g = aw
	h = av
	goto a
m:
	U = 0
	bK = *(*int32)(unsafe.Add(a, uint32(I)+152))
	am = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, I, U)
	a = m.M
	if am != 0 {
		b = am
		goto l
	}
	an = 1070
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		aa = ao
		ab = U
		ac = an
		goto e
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	aa = aq
	ab = U
	ac = an
	goto e
G:
	if u == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
f:
	ag = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[309])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[310])))
	if ah < 1 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bF != 12 {
		goto m
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[310]))) = aj
	z = *(*int32)(unsafe.Add(a, uint32(ai+1022724+aj<<2)+4072))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	bG = m.Env.PyObject_Init(m, z, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	b = z
	goto l
i:
	if l2 != 1 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	w = H
	goto f
j:
	bA = m.G1
	bB = Fn11947(m, l3, l1+l2<<2, c+64, c+76, l2, S, bA+62890)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bB < 0 {
		goto G
	}
	if l2 != 0 {
		w = u
		goto f
	}
	if u != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 62890
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 106664
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, G+106044, c+32)
	a = m.M
	goto c
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	goto j
D:
	bP = m.Env.PyObject_GetAttr(m, K, at)
	a = m.M
	o = bP
	goto E
F:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[312])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto J
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, ax)
	a = m.M
	i = bS
K:
	if i == 0 {
		aa = b
		ab = o
		ac = av
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[313])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[314])))
	if aC < 1 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bU != 20 {
		goto o
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[314]))) = aE
	x = *(*int32)(unsafe.Add(a, uint32(aD+1022724+aE<<2)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(x))) = bw
	bV = m.Env.PyObject_Init(m, x, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	r = x
L:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 1
M:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
N:
	bX = m.G2
	A = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[315])))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[316])))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[317])))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[318])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[319])))
	l = Fn11966(m, bY, bX+6723, bZ, r, b0, b1, b2)
	a = m.M
	if l == 0 {
		B = r
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(b4)
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = V
	if b3 == V {
		goto O
	}
	b5 = m.G1
	b6 = m.G34
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+57650)
	a = m.M
	e = b
	f = l
	g = V
	h = 1079
	goto a
J:
	bT = m.Env.PyObject_GetAttr(m, o, ax)
	a = m.M
	i = bT
	goto K
O:
	b8 = m.G5
	b9 = Fn11777(m, l, b8, c+64)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(W)
	aS = 1079
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == W {
		e = b
		f = l
		g = W
		h = aS
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ca = m.G26
	if d == ca {
		goto s
	}
	cb = m.G14
	if d == cb {
		goto s
	}
	cc = m.G5
	if d != cc {
		goto P
	}
s:
	cd = m.G26
	aX = base.B2i32(d == cd)
Q:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto R
	}
	if 1073741823 < v {
		goto t
	}
	aY = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ce = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[311])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a0 == 0 {
		goto S
	}
	cg = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, X, aZ)
	a = m.M
	p = cg
T:
	a1 = 1084
	O = 0
	if p != 0 {
		goto U
	}
	e = b
	f = 0
	g = O
	h = a1
	goto a
g:
	N = 1079
	aP = m.G1
	Fn11761(m, aP+35996, N, aP+1278)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ <= 1073741823 {
		goto V
	}
	e = b
	f = 0
	g = i
	h = N
	goto a
o:
	bW = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		r = aF
		goto L
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		B = aG
		goto g
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	B = aI
	goto g
V:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		e = b
		f = 0
		g = i
		h = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = b
	f = 0
	g = i
	h = N
	goto a
P:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aV <= aW {
		aX = aW
		goto Q
	}
	e = b
	f = aV
	g = d
	h = aS
	goto a
u:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	k = Z
	n = b
	goto b
U:
	ci = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[321])))
	cj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a3 == 0 {
		goto W
	}
	ck = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, p, a2)
	a = m.M
	j = ck
X:
	if j != 0 {
		goto Y
	}
	e = b
	f = 0
	g = p
	h = a1
	goto a
R:
	if 1073741823 < v {
		k = d
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		k = d
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		Z = d
		goto u
	}
	k = d
	n = b
	goto b
S:
	ch = m.Env.PyObject_GetAttr(m, X, aZ)
	a = m.M
	p = ch
	goto T
W:
	cl = m.Env.PyObject_GetAttr(m, p, a2)
	a = m.M
	j = cl
	goto X
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	a6 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[322])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[323])))
	if a7 < 1 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cm != 20 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[323]))) = a9
	y = *(*int32)(unsafe.Add(a, uint32(a8+1022724+a9<<2)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(y))) = bx
	cn = m.Env.PyObject_Init(m, y, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	s = y
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < be {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + 1
ab:
	cp = m.G2
	C = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[315])))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[325])))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[317])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[318])))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[319])))
	q = Fn11966(m, cq, cp+6724, cr, s, cs, ct, cu)
	a = m.M
	if q == 0 {
		D = s
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+60)))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(cw)
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	if cv == Y {
		goto ac
	}
	cx = m.G1
	cy = m.G34
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+57650)
	a = m.M
	bo = Y
ad:
	e = b
	f = bo
	g = q
	h = 1082
	goto a
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		k = t
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	if E == 1073741823 {
		k = t
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	if E != 0 {
		k = t
		n = b
		goto b
	}
	Z = t
	goto u
ac:
	cA = m.G5
	cB = Fn11777(m, q, cA, c+64)
	a = m.M
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(bn)
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if t != 0 {
		goto ae
	}
	bo = bn
	goto ad
h:
	Q = 1082
	bk = m.G1
	Fn11761(m, bk+35996, Q, bk+1278)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		e = b
		f = j
		g = O
		h = Q
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		e = b
		f = j
		g = O
		h = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = b
	f = j
	g = O
	h = Q
	goto a
w:
	co = *(*int32)(unsafe.Add(a, uint32(P)+152))
	ba = m.T0[co].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if ba != 0 {
		s = ba
		goto Z
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		D = bb
		goto h
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	D = bd
	goto h
}
func Fn12134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bw, c, bx, U, V, ag, by, bz, u, H, bA, bB, bC, I, ah int32
	var w, ai, J, aj, bD, ak, al, z, bE, K, bF, bG, bH, am, an, W int32
	var bI, ao, ap, aq, ar, as, at, b, au, bJ, L, bK, av, bL, aw, bM int32
	var bN, p, A, ax, bO, ay, bP, az, bQ, bR, i, aA, aB, aC, N, aD int32
	var bS, aE, aF, x, bT, bU, aG, aH, aI, aJ, r, aK, aL, bV, B, bW int32
	var bX, bY, bZ, b0, l, aM, aN, aO, aP, b1, b2, X, b3, b4, b5, C int32
	var O, aQ, aR, aS, b6, b7, Y, d, aT, aU, b8, b9, ca, cb, aV, aW int32
	var aX, v, aY, cc, aZ, Z, cd, a0, ce, cf, q, P, Q, cg, a1, ch int32
	var a2, ci, cj, j, a3, a4, a5, R, a6, ck, a7, a8, y, cl, cm, a9 int32
	var ba, bb, bc, s, bd, be, cn, D, co, cp, cq, cr, cs, n, bf, bg int32
	var bh, bi, ct, cu, aa, cv, cw, cx, E, S, bj, bk, bl, cy, cz, bm int32
	var t, bn, bo, F, ab, ac, ad, ae, e, f, g, h, bp, k, o, bq int32
	var br, T, bs, bt, G int32
	var cA, bu, bv int64
	_, _, _, _, _, _, _ = bC, bE, bH, bT, b7, cl, cz
	af = 0
	bw = m.G0
	c = bw - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af
	bx = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cA
	if l3 == af {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 62890
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 106664
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, K+106044, c)
	a = m.M
c:
	at = m.G1
	Fn11761(m, at+62834, 1320, at+1278)
	a = m.M
	G = 0
d:
	m.G0 = c + 80
	return G
b:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if T == 0 {
		G = k
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		G = k
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		G = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = k
	goto d
a:
	Fn11720(m, f)
	a = m.M
	Fn11720(m, g)
	a = m.M
	bp = m.G1
	Fn11761(m, bp+62834, h, bp+1278)
	a = m.M
	k = 0
	o = e
	goto b
e:
	e = ac
	f = ad
	g = 0
	h = ae
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		L = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = bJ
C:
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[311])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aw == 0 {
		goto D
	}
	bM = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, L, av)
	a = m.M
	p = bM
E:
	A = 1338
	if p != 0 {
		goto F
	}
	ax = 0
	e = b
	f = ax
	g = ax
	h = A
	goto a
m:
	W = 0
	bI = *(*int32)(unsafe.Add(a, uint32(J)+152))
	ao = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, J, W)
	a = m.M
	if ao != 0 {
		b = ao
		goto l
	}
	ap = 1320
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		ac = aq
		ad = W
		ae = ap
		goto e
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	ac = as
	ad = W
	ae = ap
	goto e
G:
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
f:
	ai = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[326])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[327])))
	if aj < 1 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bD != 12 {
		goto m
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[327]))) = al
	z = *(*int32)(unsafe.Add(a, uint32(ak+1022724+al<<2)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	bE = m.Env.PyObject_Init(m, z, J)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	b = z
	goto l
i:
	if l2 != 1 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	w = I
	goto f
j:
	by = m.G1
	bz = Fn11947(m, l3, l1+l2<<2, c+64, c+76, l2, U, by+62890)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bz < 0 {
		goto G
	}
	if l2 != 0 {
		w = u
		goto f
	}
	if u != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 62890
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 106664
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, H+106044, c+32)
	a = m.M
	goto c
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ag + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
	goto j
D:
	bN = m.Env.PyObject_GetAttr(m, L, av)
	a = m.M
	p = bN
	goto E
F:
	bO = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[312])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if az == 0 {
		goto J
	}
	bQ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, p, ay)
	a = m.M
	i = bQ
K:
	if i == 0 {
		ac = b
		ad = p
		ae = A
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	aC = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[328])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[329])))
	if aD < 1 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bS != 20 {
		goto o
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[329]))) = aF
	x = *(*int32)(unsafe.Add(a, uint32(aE+1022724+aF<<2)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(x))) = bu
	bT = m.Env.PyObject_Init(m, x, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	r = x
L:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 1
M:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
N:
	bV = m.G2
	B = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[315])))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[330])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[317])))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[331])))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[319])))
	l = Fn11966(m, bW, bV+6725, bX, r, bY, bZ, b0)
	a = m.M
	if l == 0 {
		C = r
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(b2)
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = X
	if b1 == X {
		goto O
	}
	b3 = m.G1
	b4 = m.G34
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.Env.PyErr_SetString(m, b5, b3+57650)
	a = m.M
	e = b
	f = l
	g = X
	h = A
	goto a
J:
	bR = m.Env.PyObject_GetAttr(m, p, ay)
	a = m.M
	i = bR
	goto K
O:
	b6 = m.G5
	b7 = Fn11777(m, l, b6, c+64)
	a = m.M
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(Y)
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == Y {
		e = b
		f = l
		g = Y
		h = A
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	b8 = m.G26
	if d == b8 {
		goto s
	}
	b9 = m.G14
	if d == b9 {
		goto s
	}
	ca = m.G5
	if d != ca {
		goto P
	}
s:
	cb = m.G26
	aX = base.B2i32(d == cb)
Q:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto R
	}
	if 1073741823 < v {
		goto t
	}
	aY = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	cc = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[311])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if a0 == 0 {
		goto S
	}
	ce = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, Z, aZ)
	a = m.M
	q = ce
T:
	P = 1339
	Q = 0
	if q != 0 {
		goto U
	}
	e = b
	f = 0
	g = Q
	h = P
	goto a
g:
	O = 1338
	aQ = m.G1
	Fn11761(m, aQ+35955, O, aQ+1278)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR <= 1073741823 {
		goto V
	}
	e = b
	f = 0
	g = i
	h = O
	goto a
o:
	bU = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aG != 0 {
		r = aG
		goto L
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		C = aH
		goto g
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	C = aJ
	goto g
V:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		e = b
		f = 0
		g = i
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e = b
	f = 0
	g = i
	h = O
	goto a
P:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aV <= aW {
		aX = aW
		goto Q
	}
	e = b
	f = aV
	g = d
	h = A
	goto a
u:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	k = ab
	o = b
	goto b
U:
	cg = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[321])))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a2 == 0 {
		goto W
	}
	ci = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, q, a1)
	a = m.M
	j = ci
X:
	if j != 0 {
		goto Y
	}
	e = b
	f = 0
	g = q
	h = P
	goto a
R:
	if 1073741823 < v {
		k = d
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		k = d
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		ab = d
		goto u
	}
	k = d
	o = b
	goto b
S:
	cf = m.Env.PyObject_GetAttr(m, Z, aZ)
	a = m.M
	q = cf
	goto T
W:
	cj = m.Env.PyObject_GetAttr(m, q, a1)
	a = m.M
	j = cj
	goto X
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	a5 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[334])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[335])))
	if a6 < 1 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ck != 20 {
		goto w
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[335]))) = a8
	y = *(*int32)(unsafe.Add(a, uint32(a7+1022724+a8<<2)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(y))) = bv
	cl = m.Env.PyObject_Init(m, y, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	s = y
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = be + 1
ab:
	cn = m.G2
	D = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[315])))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[337])))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[317])))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[331])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[319])))
	n = Fn11966(m, co, cn+6726, cp, s, cq, cr, cs)
	a = m.M
	if n == 0 {
		E = s
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(cu)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	if ct != aa {
		cv = m.G1
		cw = m.G34
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		m.Env.PyErr_SetString(m, cx, cv+57650)
		a = m.M
		e = b
		f = aa
		g = n
		h = P
		goto a
	}
	cy = m.G5
	cz = Fn11777(m, n, cy, c+64)
	a = m.M
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(bm)
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if t != 0 {
		goto ac
	}
	e = b
	f = bm
	g = n
	h = P
	goto a
h:
	S = 1339
	bj = m.G1
	Fn11761(m, bj+35955, S, bj+1278)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		e = b
		f = j
		g = Q
		h = S
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		e = b
		f = j
		g = Q
		h = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = b
	f = j
	g = Q
	h = S
	goto a
w:
	cm = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a9 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a9 != 0 {
		s = a9
		goto Z
	}
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		E = ba
		goto h
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	E = bc
	goto h
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		k = t
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
	if F == 1073741823 {
		k = t
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	if F != 0 {
		k = t
		o = b
		goto b
	}
	ab = t
	goto u
}
