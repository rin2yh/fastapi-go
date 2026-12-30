//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p94"
	"unsafe"
)

func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bI, b, bJ, S, T, ai, bK, bL, n, H, bM, bN, bO, I, aj int32
	var c, bP, ak, J, bQ, bR, bS, al, am, an, bT, bU, bV, bW, ao, U int32
	var ap, aq, bX, bY, d, ar, as, at, au, bZ, b0, b1, av, V, aw, ax int32
	var ay, az, b2, b3, b4, b5, b6, aA, W, b7, b8, z, aB, b9, K, X int32
	var aC, e, aD, ca, cb, r, Y, aE, aF, aG, cc, cd, ce, cf, cg, ch int32
	var ci, cj, aH, aI, ck, s, cl, k, aJ, aK, Z, aL, aM, cm, aN, cn int32
	var o, aO, co, cp, f, aP, aQ, aR, aS, aT, cq, cr, aU, cs, ct, aV int32
	var aW, aX, j, cu, aY, aZ, cv, cw, cx, cy, cz, a0, aa, L, ab, N int32
	var a1, a2, A, a3, a4, h, cA, cB, a5, a6, a7, a8, a9, cC, cD, cE int32
	var cF, ac, cG, O, ad, ba, g, cH, bb, bc, cI, cJ, cK, cL, bd, P int32
	var be, bf, bg, bh, bi, cM, cN, cO, cP, cQ, cR, cS, Q, bj, bk, i int32
	var bl, bm, bn, bo, t, bp, B, C, D, E, bq, br, bs, bt, bu, bv int32
	var u, v, F, bw, ae, w, x, y, bx, by, p, q, bz, bA, bB, cT int32
	var af, bC, cU, cV, l, R, bD, bE, G int32
	var cW, cX, cY, bF, ag, cZ, c0, bG, bH int64
	var c1, c2, c3, c4 float64
	_, _, _ = bO, bS, cQ
	ah = 0
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	bJ = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	if l3 == ah {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 43103
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 104795
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+104387, b+16)
	a = m.M
c:
	bB = m.G1
	Fn886(m, bB+43096, 372, bB+2447)
	a = m.M
	G = 0
h:
	m.G0 = b + 96
	return G
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		G = l
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		G = l
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		G = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	G = l
	goto h
t:
	cT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[2])))
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bC {
		l = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bC + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[2])))
	l = cV
	goto a
L:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G24
	if an != bT {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = bU & 1
u:
	if U != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
N:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bY, b+80, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d != 0 {
		goto O
	}
	at = 395
P:
	au = m.G1
	Fn886(m, au+43096, at, au+2447)
	a = m.M
	l = 0
	goto a
Q:
	if n == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
j:
	bP = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	if c != ak {
		goto L
	}
	goto t
r:
	if l2 != 1 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	c = I
	goto j
s:
	bK = m.G1
	bL = Fn978(m, l3, l1+l2<<2, b+80, b+76, l2, S, bK+43103)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL < 0 {
		goto Q
	}
	if l2 != 0 {
		c = n
		goto j
	}
	if n != 0 {
		c = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 43103
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 104795
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, H+104387, b+48)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto s
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G24
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	if bZ != b0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V&1 == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto U
	}
	e = d
l:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G24
	cb = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[5])))
	if aD != ca {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y&1 == 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		k = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	k = r
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		aM = Z
		goto X
	}
	aL = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cm = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	aN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	o = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	if o == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
Z:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[8])))
	f = m.Env.PyObject_VectorcallMethod(m, cp, b+80, int32(-2147483646), o)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if f != 0 {
		goto aa
	}
	t = 396
d:
	bp = m.G1
	Fn886(m, bp+43096, t, bp+2447)
	a = m.M
ab:
	w = f
	x = 0
	y = k
m:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		p = w
		q = x
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		p = w
		q = x
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = w
	q = x
n:
	if p == 0 {
		l = q
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		l = q
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		l = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = q
	goto a
M:
	bV = m.G23
	if an == bV {
		c1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		U = base.F64_eq(c1, float64(0))
		goto u
	}
	bW = m.Env.PyObject_RichCompare(m, c, ak, int32(2))
	a = m.M
	ao = Fn988(m, bW)
	a = m.M
	if 0 <= ao {
		U = ao
		goto u
	}
	at = 393
	goto P
e:
	bw = m.G1
	Fn886(m, bw+43096, F, bw+2447)
	a = m.M
	ae = 0
	if v == ae {
		p = u
		q = ae
		goto n
	}
	w = u
	x = ae
	y = v
	goto m
A:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	u = bs
	v = bu
	F = bv
	goto e
o:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		u = B
		v = D
		F = E
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		u = B
		v = D
		F = E
		goto e
	}
	bs = B
	bt = C
	bu = D
	bv = E
	goto A
B:
	if 1073741823 < X {
		e = K
		goto l
	}
	aC = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		e = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = K
	goto l
i:
	if z != 0 {
		goto ac
	}
	aB = 0
	B = aB
	C = d
	D = aB
	E = 395
	goto o
ad:
	b8 = m.Env.PyLong_FromLong(m, int32(uint32(W)>>3))
	a = m.M
	z = b8
	goto i
k:
	b7 = m.Env.PyNumber_Rshift(m, d, av)
	a = m.M
	z = b7
	goto i
T:
	ay = V & 2
	az = int32(uint32(V) >> 3)
	if az == 1 {
		goto ae
	}
	if az != 2 {
		goto af
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bF = cX<<30 | cY
	if ay != 0 {
		goto ag
	}
	ag = bF
ah:
	if ag < 0 {
		goto k
	}
	b2 = m.Env.PyLong_FromLongLong(m, int64(uint64(ag)>>3))
	a = m.M
	z = b2
	goto i
U:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	K = d
	X = ax
	goto B
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay != 0 {
		goto ai
	}
	W = aA
aj:
	if 0 <= W {
		goto ad
	}
	goto k
af:
	b3 = m.G24
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	z = b6
	goto i
ag:
	ag = 0 - bF
	goto ah
ai:
	W = 0 - aA
	goto aj
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	K = z
	X = b9
	goto B
C:
	t = 399
	goto d
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bo = m.G1
	Fn886(m, bo+43096, 398, bo+2447)
	a = m.M
	goto ab
b:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if bl <= 1073741823 {
		goto al
	}
	w = i
	x = i
	y = k
	goto m
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if A != 0 {
		goto am
	}
	i = f
	goto b
F:
	if 1073741823 < ab {
		u = 0
		v = L
		F = N
		goto e
	}
	a1 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	a2 = 0
	if a1 != 0 {
		u = a2
		v = L
		F = N
		goto e
	}
	bs = a2
	bt = aa
	bu = L
	bv = N
	goto A
g:
	if s != 0 {
		k = s
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = e
	L = 0
	ab = cl
	N = 395
	goto F
an:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF != 0 {
		goto ao
	}
	aI = aH
ap:
	ck = m.Env.PyLong_FromLong(m, aI+1)
	a = m.M
	s = ck
	goto g
V:
	ch = m.G23
	if aD != ch {
		goto aq
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_add(c2, float64(1)))
	a = m.M
	s = ci
	goto g
W:
	aF = Y & 2
	aG = int32(uint32(Y) >> 3)
	if aG == 1 {
		goto an
	}
	if aG != 2 {
		goto ar
	}
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bG = cZ<<30 | c0
	if aF != 0 {
		goto as
	}
	bH = bG
at:
	cc = m.Env.PyLong_FromLongLong(m, bH+1)
	a = m.M
	s = cc
	goto g
ar:
	cd = m.G24
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, e, r)
	a = m.M
	s = cg
	goto g
as:
	bH = 0 - bG
	goto at
aq:
	cj = m.Env.PyNumber_Add(m, e, r)
	a = m.M
	s = cj
	goto g
ao:
	aI = 0 - aH
	goto ap
Y:
	aa = c
	L = k
	ab = aM
	N = 396
	goto F
aa:
	aT = 397
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	aU = Fn1003(m, c, cr)
	a = m.M
	if aU < 0 {
		t = aT
		goto d
	}
	if aU == 0 {
		i = f
		goto b
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[5])))
	aV = Fn986(m, k, ct)
	a = m.M
	if aV < 0 {
		t = aT
		goto d
	}
	if aV == 0 {
		i = f
		goto b
	}
	aW = 398
	aX = 1
	j = Fn896(m, f, -1, aX)
	a = m.M
	if j == 0 {
		t = aW
		goto d
	}
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[9])))
	if j == aY {
		A = aX
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = m.G24
	if aZ != cv {
		goto au
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cw&-6 != 8 {
		A = 0
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = base.B2i32(cx == 255)
	goto f
au:
	cy = m.G23
	if aZ == cy {
		c3 = *(*float64)(unsafe.Add(a, uint32(j)+8))
		A = base.F64_eq(c3, float64(255))
		goto f
	}
	cz = m.Env.PyObject_RichCompare(m, j, aY, int32(2))
	a = m.M
	a0 = Fn988(m, cz)
	a = m.M
	if 0 <= a0 {
		A = a0
		goto f
	}
	B = f
	C = j
	D = k
	E = 398
	goto o
am:
	h = Fn896(m, f, -2, 1)
	a = m.M
	if h == 0 {
		t = aW
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G24
	if cA != cB {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a5&1 == 0 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a6 <= 1073741823 {
		goto ax
	}
	g = h
p:
	cH = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	if g != bb {
		goto ay
	}
	P = 0
q:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if P != 0 {
		goto az
	}
	i = f
	goto b
H:
	if 1073741823 < ad {
		g = O
		goto p
	}
	ba = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		g = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = O
	goto p
I:
	if ac != 0 {
		goto aA
	}
	B = f
	C = h
	D = k
	E = 398
	goto o
av:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[10])))
	cF = m.Env.PyNumber_And(m, h, cE)
	a = m.M
	ac = cF
	goto I
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a5&2 == 0 {
		a9 = a8
		goto aB
	}
	a9 = 1073741824 - a8
aB:
	cC = m.Env.PyLong_FromLong(m, a9&128)
	a = m.M
	ac = cC
	goto I
ax:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	O = h
	ad = a7
	goto H
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	O = ac
	ad = cG
	goto H
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G24
	if bc == cI {
		cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
		P = (cJ ^ -1) & 1
		goto q
	}
	cK = m.G23
	if bc == cK {
		c4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
		P = base.F64_ne(c4, float64(0))
		goto q
	}
	cL = m.Env.PyObject_RichCompare(m, g, bb, int32(3))
	a = m.M
	bd = Fn988(m, cL)
	a = m.M
	if bd < 0 {
		goto ak
	}
	P = bd
	goto q
az:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bh == 0 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi != 0 {
		goto aD
	}
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	cN = m.G1
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+52717, b)
	a = m.M
	goto C
aD:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[11])))
	Q = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, cS)
	a = m.M
	if Q == 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		i = Q
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		i = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Q
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
	w = i
	x = i
	y = k
	goto m
}
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bJ, b, bK, R, S, ai, bL, bM, n, C, bN, bO, bP, D, aj int32
	var c, ak, E, bQ, T, o, bR, al, U, F, bS, bT, bU, am, an, ao int32
	var V, ap, bV, t, g, h, aq, ar, bW, bX, i, as, at, au, av, aw int32
	var bY, bZ, b0, b1, b2, b3, b4, e, ax, ay, az, aA, b5, b6, p, aB int32
	var W, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, b7, b8, f, aN int32
	var aO, aP, X, b9, ca, aQ, G, aR, cb, aS, cc, cd, ce, aT, H, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cf, I, q, k, cg int32
	var a6, ch, ci, cj, ck, cl, Y, a7, a8, Z, cm, a9, aa, ba, cn, co int32
	var ab, J, cp, ac, cq, v, bb, bc, cr, cs, ct, bd, j, cu, cv, ad int32
	var ae, be, bf, bg, bh, u, w, bi, bj, cw, cx, x, bk, bl, bm, bn int32
	var K, af, bo, bp, d, bq, L, br, bs, bt, bu, y, bv, bw, l, r int32
	var N, bx, by, O, bz, bA, P, bB, bC, bD, ag, z, A, bE, bF, s int32
	var Q, bG, bH, bI, B int32
	var cy int64
	_, _, _ = bP, bU, b2
	ah = 0
	bJ = m.G0
	b = bJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	bK = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	if l3 == ah {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 56401
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 104795
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, F+104387, b+16)
	a = m.M
b:
	bI = m.G1
	Fn886(m, bI+56383, 1376, bI+2447)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
L:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bX, b+88, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if av == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		goto N
	}
M:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = m.G1
	b0 = m.G13
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+52717, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cf = m.G55
	I = 1378
	if a5 == a4 {
		d = I
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cf)))
	if q == k {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if a6&67108864 == 0 {
		goto P
	}
	ch = Fn900(m, q, k)
	a = m.M
	ab = ch
z:
	if ab == 0 {
		d = I
		goto a
	}
h:
	J = m.G1
	Fn886(m, J+56383, 1378, J+2447)
	a = m.M
	Fn887(m, E, b+84, b+76, b+80)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if v == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		j = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bb + 1
	j = v
A:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = m.G22
	if cu == cv {
		goto R
	}
	u = 0
	w = j
	bi = -2147483647
	bj = b + 92
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	x = Fn895(m, w, bj, bi)
	a = m.M
	if u == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	K = 1380
	if x == 0 {
		d = K
		goto a
	}
	af = 0
	Fn934(m, x, af, af, af)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		d = K
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = K
a:
	bq = *(*int32)(unsafe.Add(a, uint32(E)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	if L == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	y = 0
	if h == y {
		l = y
		r = d
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		l = y
		r = d
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		l = y
		r = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = y
	r = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	bD = m.G1
	Fn886(m, bD+56383, r, bD+2447)
	a = m.M
	ag = 0
	if l == ag {
		s = ag
		goto o
	}
	z = ag
	A = l
C:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		s = z
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		s = z
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = z
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = s
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		B = s
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		B = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = s
	goto e
T:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
U:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
V:
	bV = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	t = o
	g = V
	h = bV
	goto w
W:
	if n == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
p:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = bQ
X:
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == 0 {
		goto Y
	}
	bR = m.G5
	if o != bR {
		goto T
	}
Y:
	al = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if al != 0 {
		T = al
		goto X
	}
	U = 0
	t = U
	g = U
	h = U
	goto w
u:
	if l2 != 1 {
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	c = D
	goto p
v:
	bL = m.G1
	bM = Fn978(m, l3, l1+l2<<2, b+88, b+72, l2, R, bL+56401)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bM < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto p
	}
	if n != 0 {
		c = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 56401
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 104795
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+104387, b+48)
	a = m.M
	goto b
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	goto v
d:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		z = aY
		A = p
		goto C
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	z = a0
	A = p
	goto C
ab:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, ce, b+88, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		l = p
		r = X
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
E:
	cc = m.Env.PyList_Append(m, c, f)
	a = m.M
	if cc < 0 {
		l = p
		r = X
		goto c
	}
	goto d
y:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	goto g
N:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[11])))
	e = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
ac:
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	p = m.Env.PyObject_VectorcallMethod(m, b6, b+88, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
q:
	if p == 0 {
		goto y
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	if g == aF {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	f = m.Env.PyObject_VectorcallMethod(m, b8, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	X = 1382
	if f == aP {
		l = p
		r = X
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G37
	if b9 != ca {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= G {
		goto E
	}
	if G <= aQ>>1 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cb+G<<2))) = f
	goto d
ad:
	W = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = W
ah:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto q
ag:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC
	goto ah
P:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto f
	}
	if -1 < a6 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ck&1073741824 == 0 {
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cl&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if Y == 0 {
		goto ai
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a7 < 1 {
		d = I
		goto a
	}
	a8 = a7
	Z = Y + 16
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cm == k {
		goto h
	}
	a9 = a8 + -1
	if a9 == 0 {
		d = I
		goto a
	}
	a8 = a9
	Z = Z + 4
	goto aj
f:
	co = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ab = co
	goto z
ai:
	aa = q
ak:
	if aa == 0 {
		goto al
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if ba != k {
		aa = ba
		goto ak
	}
	goto h
al:
	cn = m.G19
	ab = base.B2i32(k == cn)
	goto z
Q:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto H
	}
	cr = m.G17
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, bc, cs)
	a = m.M
	if ct != 0 {
		goto am
	}
	d = 1380
	goto a
H:
	bd = Fn899(m, ac)
	a = m.M
	if bd != 0 {
		j = bd
		goto A
	}
	d = 1380
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
R:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	u = ae
	w = ad
	bi = 2
	bj = b + 88
	goto S
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ak, b, al, q, r, u, am, an, f, k, ao, ap, aq, l, v int32
	var c, w, x, ar, as, e, y, z, A, B, C, at, au, av, aw, ax int32
	var n, ay, az, aA, D, E, aB, aC, i, F, G, H, aD, I, aE, aF int32
	var s, aG, aH, J, aI, K, aJ, aK, aL, aM, d, L, N, aN, aO, O int32
	var o, P, aP, aQ, aR, Q, p, R, S, aS, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, g, h, ai, aj, j int32
	var aT int64
	_, _, _ = aq, ax, aA
	t = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	al = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	if l3 == t {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 53508
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 104795
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+104387, b+16)
	a = m.M
a:
	aa = m.G1
	Fn886(m, aa+53490, 1491, aa+2447)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		j = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto c
b:
	ah = m.G1
	Fn886(m, ah+53490, 1492, ah+2447)
	a = m.M
	g = 0
	h = c
	goto d
i:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn886(m, ae+53490, 1492, ae+2447)
	a = m.M
	ag = 0
	if af != 0 {
		g = ag
		h = af
		goto d
	}
	j = ag
	goto c
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto b
	}
	ad = e
	goto i
t:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	i = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	if i == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	I = b + 84
	aE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	aF = m.G25
	s = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aE != s {
		goto u
	}
	J = 24
v:
	aI = m.G25
	K = *(*int32)(unsafe.Add(a, uint32(aI+J)))
	if K == 0 {
		goto l
	}
	aJ = m.G25
	aK = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, I, -2147483646, 0)
	a = m.M
	d = aK
w:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G37
	if aN != aO {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= o {
		goto n
	}
	if o <= O>>1 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aP+o<<2))) = d
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		h = c
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
	h = c
	goto d
z:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
A:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e = m.Env.PyObject_VectorcallMethod(m, as, b+80, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto p
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if B == 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		goto t
	}
B:
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = m.G1
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, au+52717, b)
	a = m.M
	goto j
g:
	if l2 != 1 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto f
h:
	am = m.G1
	an = Fn978(m, l3, l1+l2<<2, b+80, b+76, l2, q, am+53508)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < 0 {
		goto z
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 53508
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 104795
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+104387, b+48)
	a = m.M
	goto a
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
l:
	aL = m.G25
	aM = m.Env.PyObject_VectorcallDict(m, aL, I, int32(-2147483646), int32(0))
	a = m.M
	d = aM
	goto w
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if aG&8 == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+28))
	J = aH
	goto v
q:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		ad = d
		goto i
	}
	goto b
n:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto e
	}
	goto q
x:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Q = 0
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+80, int32(-2147483646), Q)
	a = m.M
	if p == Q {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b0, b, S, b1, T, U, aq, ar, b2, b3, as, b4, at, b5, au int32
	var V, av, b6, w, aw, W, ax, b7, x, ay, X, az, b8, aA, b9, aB int32
	var Y, aC, ca, aD, cb, cc, cd, y, aE, ce, z, aF, cf, aG, cg, aH int32
	var ch, A, ci, cj, ck, B, aI, aJ, C, aK, aL, D, aM, aN, E, aO int32
	var aP, F, aQ, aR, aS, Z, aa, ab, ac, aT, cl, cm, aU, cn, co, G int32
	var cp, cq, o, ad, aV, aW, aX, cr, ae, cs, p, aY, aZ, ct, cu, cv int32
	var a0, d, cw, a1, cx, a2, cy, cz, e, a3, a4, a5, cA, cB, af, ag int32
	var a6, a7, a8, a9, ba, q, l, bb, n, bc, bd, be, bf, bg, cC, ah int32
	var cD, r, bh, bi, cE, cF, cG, bj, f, cH, cI, ai, aj, bk, bl, bm int32
	var bn, i, bo, g, bp, cJ, j, bq, c, br, bs, bt, bu, bv, bw, bx int32
	var by, cK, cL, bz, bA, ak, bB, bC, bD, bE, al, am, an, H, bF, bG int32
	var I, J, K, bH, bI, s, L, bJ, ao, bK, bL, t, u, bM, bN, k int32
	var bO, h, N, bP, bQ, O, bR, bS, P, bT, bU, Q, bV, bW, R, bX int32
	var bY, v int32
	var bZ, cM, cN int64
	_ = ck
	ap = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	S = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	cM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == ap {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T <= -1 {
		goto a
	}
	if T == 0 {
		goto r
	}
	if l2 != 1 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	ar = 0
	b2 = m.G1
	b3 = Fn978(m, l3, l1+l2<<2, b+64, b+32|4, ar, T, b2+20836)
	a = m.M
	if b3 < ar {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if as != 0 {
		V = as
		goto I
	}
	b4 = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < at {
		goto J
	}
	b5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b5))) = at + 1
J:
	au = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	V = au
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 0 {
		W = av
		goto K
	}
	b6 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[26])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	W = w
K:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax != 0 {
		X = ax
		goto M
	}
	b7 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	X = x
M:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az != 0 {
		Z = W
		aa = V
		ab = X
		ac = az
		goto t
	}
	b8 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aA {
		goto O
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA + 1
O:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	Z = W
	aa = V
	ab = X
	ac = aB
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if cm&16 == 0 {
		goto P
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	G = 1912
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	o = Fn895(m, cq, b+68, -2147483647)
	a = m.M
	if o == aU {
		k = G
		goto b
	}
	ad = 0
	Fn934(m, o, ad, ad, ad)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		k = G
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		k = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = G
b:
	bO = m.G1
	Fn886(m, bO+20829, k, bO+2447)
	a = m.M
	h = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if R == 0 {
		v = h
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		v = h
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		v = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	v = h
d:
	m.G0 = b + 96
	return v
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aS = m.G1
	Fn886(m, aS+20829, 1909, aS+2447)
	a = m.M
	v = 0
	goto d
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 20836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104795
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, A+104387, b)
	a = m.M
	goto a
r:
	if l2 != 1 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	ca = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aD {
		goto R
	}
	cb = m.G12
	*(*int32)(unsafe.Add(a, uint32(cb))) = aD + 1
R:
	cc = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[26])))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	ce = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[27])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aF + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	cf = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aG {
		goto U
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aG + 1
U:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	ch = m.G12
	Z = y
	aa = ch
	ab = z
	ac = aH
	goto t
P:
	aX = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[14])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
	cs = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ae, cs)
	a = m.M
	if p == 0 {
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		d = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
	d = p
u:
	cw = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[29])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a2 == 0 {
		goto W
	}
	cy = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	e = cy
X:
	if e != 0 {
		goto Y
	}
	a3 = 0
	al = a3
	am = a3
	an = 1913
	H = d
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if am == 0 {
		s = al
		L = an
		goto m
	}
	I = al
	J = am
	K = an
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		s = I
		L = K
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		s = I
		L = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = I
	L = K
m:
	bJ = m.G1
	Fn886(m, bJ+20829, L, bJ+2447)
	a = m.M
	ao = 0
	if s == ao {
		h = ao
		goto c
	}
	t = s
	u = ao
w:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		h = u
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
V:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto x
	}
	ct = m.G17
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aZ, cu)
	a = m.M
	if cv != 0 {
		goto ab
	}
	k = 1913
	goto b
x:
	a0 = Fn899(m, ae)
	a = m.M
	if a0 != 0 {
		d = a0
		goto u
	}
	k = 1913
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	cz = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	e = cz
	goto X
y:
	bL = m.G1
	Fn886(m, bL+20829, bK, bL+2447)
	a = m.M
	t = n
	u = 0
	goto w
n:
	bK = 1914
	goto y
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G22
	if cA == cB {
		goto ac
	}
	ba = b + 68
	q = e
	l = 0
	bb = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = Fn895(m, q, ba, bb)
	a = m.M
	if l == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if n != 0 {
		goto ae
	}
	k = 1913
	goto b
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ba = b + 64
	q = af
	l = ag
	bb = 2
	goto ad
ae:
	bg = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[30])))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ah, cD)
	a = m.M
	if r == 0 {
		goto ah
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		f = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bh + 1
	f = r
C:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = m.G22
	if cH == cI {
		goto ai
	}
	i = f
	bo = b + 64 | 4
	g = 0
	bp = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cJ = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[31])))
	if j == 0 {
		goto ak
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
al:
	c = m.Env.PyObject_Vectorcall(m, i, bo, bp, j)
	a = m.M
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
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
am:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483647), by)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto q
	}
	ak = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		bC = ak
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB
an:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if bz != 0 {
		t = n
		u = bz
		goto w
	}
	bK = 1915
	goto y
ah:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ao
	}
	cE = m.G17
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bi, cF)
	a = m.M
	if cG == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	bj = Fn899(m, ah)
	a = m.M
	if bj == 0 {
		goto n
	}
	f = bj
	goto C
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	i = ai
	bo = b + 64
	g = aj
	bp = 2
	goto aj
ak:
	bE = 1914
	if g == 0 {
		I = n
		J = i
		K = bE
		goto aa
	}
	al = n
	am = i
	an = bE
	H = g
	goto Z
}
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bD, b, ac, L, N, ad, O, ae, P, af, bE, bF, ag, bG, ah int32
	var bH, ai, B, bI, Q, bJ, C, aj, R, S, ak, T, al, bK, am, bL int32
	var an, t, bM, ao, ap, bN, bO, bP, d, c, aq, ar, U, bQ, bR, bS int32
	var n, bT, bU, j, u, as, at, bV, bW, au, bX, av, bY, bZ, q, b0 int32
	var b1, aw, ax, b2, ay, b3, az, b4, b5, V, aA, aB, h, aC, b6, W int32
	var b7, v, aD, X, aE, Y, b8, o, aF, b9, ca, aG, aH, aI, aJ, aK int32
	var aL, cb, cc, cd, aM, aN, aO, aP, aQ, g, ce, cf, cg, ch, aR, aS int32
	var aT, k, w, l, ci, cj, Z, aa, aU, aV, aW, aX, x, aY, r, aZ int32
	var i, a0, a1, a2, a3, a4, a5, a6, a7, ck, cl, a8, a9, ab, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, e, f, bj, y, z, bk, bl, bm, s int32
	var p, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, bv, G, cm, cn int32
	var co, H, bw, bx, I, by, bz, J, bA, bB, bC, A int32
	var cp, cq int64
	_, _, _ = bM, bP, co
	K = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == K {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 29771
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	bM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto N
	}
	ao = t + 4536
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 2 {
		goto P
	}
	ap = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, t+104387, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bC = m.G1
	Fn1960(m, bC+29731, 33, bC+2131)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 29771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, G+104387, b+32)
	a = m.M
	goto g
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
	bS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[38])))
	n = Fn1951(m, bR, b+64, 1, bS, 2)
	a = m.M
	if n == 0 {
		goto f
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[36])))
	j = Fn1952(m, n, bU)
	a = m.M
	if j == 0 {
		goto S
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	if u == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bV = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	switch bV + 1 {
	case 0:
		e = c
		f = 63
		goto a
	case 1:
		h = c
		goto w
	default:
	}
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[39])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if av == 0 {
		goto T
	}
	bY = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	q = bY
U:
	if q != 0 {
		goto V
	}
	e = c
	f = 64
a:
	bj = m.G1
	Fn1960(m, bj+29731, f, bj+2131)
	a = m.M
	y = e
	z = 0
x:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		s = y
		p = z
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		s = y
		p = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = y
	p = z
k:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		A = p
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		A = p
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	A = p
	goto e
q:
	switch l2 + -2 {
	case 0:
		R = K
		goto z
	case 1:
		goto W
	default:
		goto M
	}
r:
	bE = m.G1
	bF = Fn2001(m, l3, l1+l2<<2, b+64, b+80, l2, L, bE+29771)
	a = m.M
	if bF < 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		B = ag
		goto X
	}
	bG = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ah {
		goto Y
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ah + 1
Y:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	B = ai
X:
	if 1 < uint32(l2) {
		d = B
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bI == 0 {
		bv = l2
		goto u
	}
	Q = l2 + 1
	if Q == 2 {
		d = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+80+Q<<2)))
	if bJ == 0 {
		bv = Q
		goto u
	}
	d = B
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	goto s
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	goto t
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	if R != 0 {
		d = R
		goto b
	}
	bK = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < am {
		goto ae
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	d = an
	goto b
W:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	R = C
	goto z
N:
	ao = t + 5039
	goto O
P:
	ap = 2
	goto Q
f:
	bm = m.G1
	Fn1960(m, bm+29731, 61, bm+2131)
	a = m.M
	s = c
	p = 0
	goto k
A:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	e = bg
	f = bi
	goto a
n:
	ce = m.G12
	if d == ce {
		goto B
	}
	cf = m.G11
	if d == cf {
		goto B
	}
	cg = m.G5
	if d != cg {
		goto ag
	}
B:
	ch = m.G12
	aS = base.B2i32(d == ch)
ah:
	if aS == 0 {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	l = d
c:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = m.G22
	if ci == cj {
		goto aj
	}
	x = g
	aY = b + 68
	r = 0
	aZ = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	i = Fn1963(m, x, aY, aZ)
	a = m.M
	if r == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	a6 = 69
	if i == 0 {
		e = h
		f = a6
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a7 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a8 = m.Env.PyObject_VectorcallMethod(m, cl, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto p
	}
	ab = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		bb = ab
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba
am:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if a8 == 0 {
		e = h
		f = a6
		goto a
	}
	y = h
	z = a8
	goto x
an:
	if Y <= 1073741823 {
		goto ao
	}
	e = c
	f = 67
	goto a
S:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
ap:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto E
	}
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aL, cc)
	a = m.M
	if cd != 0 {
		goto aq
	}
	e = h
	f = 69
	goto a
ar:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		Y = X
		goto as
	}
	aE = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	Y = aE
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[41])))
	if o == 0 {
		goto an
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
at:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	aG = m.Env.PyObject_VectorcallMethod(m, ca, b+64, int32(-2147483646), o)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto F
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if aG != 0 {
		y = c
		z = aG
		goto x
	}
	e = c
	f = 67
	goto a
w:
	aC = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[43])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[44])))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b6, W, b7)
	a = m.M
	if v == 0 {
		goto ap
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		g = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	g = v
	goto n
T:
	bZ = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	q = bZ
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto H
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if b1&268435456 == 0 {
		goto ar
	}
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[39])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if az == 0 {
		goto au
	}
	b4 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	V = b4
av:
	if V != 0 {
		goto aw
	}
	e = c
	f = 65
	goto a
au:
	b5 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	V = b5
	goto av
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto I
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	h = V
	goto w
E:
	aM = Fn1962(m, W)
	a = m.M
	if aM != 0 {
		g = aM
		goto n
	}
	e = h
	f = 69
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ao:
	aP = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	aQ = 67
	if aP != 0 {
		e = c
		f = aQ
		goto a
	}
	bg = c
	bh = c
	bi = aQ
	goto A
J:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd <= 1073741823 {
		goto ax
	}
	e = h
	f = 69
	goto a
ag:
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aR < 0 {
		goto J
	}
	aS = aR
	goto ah
ai:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	if w == 1073741823 {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	goto c
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
az:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	x = Z
	aY = b + 64
	r = aa
	aZ = 3
	goto ak
ax:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 69
	if be != 0 {
		e = h
		f = bf
		goto a
	}
	bg = h
	bh = g
	bi = bf
	goto A
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bF, b, aj, C, ak, R, al, S, am, T, an, bG, bH, U, ao int32
	var V, ap, W, aq, D, bI, bJ, bK, bL, bM, ar, as, X, Y, bN, Z int32
	var aa, l, n, bO, bP, bQ, bR, at, bS, au, av, f, s, bT, aw, bU int32
	var bV, c, ax, bW, bX, bY, bZ, ay, az, aA, k, aB, b0, aC, b1, aD int32
	var b2, b3, g, aE, t, ab, d, b4, aF, b5, ac, b6, u, aG, aH, b7 int32
	var b8, b9, aI, h, ca, cb, ad, ae, aJ, aK, aL, aM, v, o, aN, aO int32
	var E, aP, aQ, aR, aS, aT, aU, cc, aV, cd, aW, ce, cf, p, aX, aY int32
	var cg, aZ, ch, af, ci, w, a0, a1, cj, ck, cl, a2, e, cm, a3, cn int32
	var a4, co, cp, q, cq, cr, ag, ah, a5, a6, a7, a8, r, x, a9, ba int32
	var F, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, G, H, I int32
	var bn, bo, i, j, bp, y, z, bq, br, J, bs, bt, K, bu, bv, L int32
	var bw, bx, A, N, cs, ct, cu, O, by, bz, P, bA, bB, Q, bC, bD int32
	var bE, B int32
	var cv, cw int64
	_, _ = bK, cu
	ai = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	if l3 == ai {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 44443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 21106
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+104387, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bE = m.G1
	Fn2171(m, bE+44416, 222, bE+1602)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 44443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 21106
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+104387, b+32)
	a = m.M
	goto d
L:
	A = n + 2
	goto c
M:
	A = n + 3
	goto c
N:
	A = l2 + Y
	goto c
g:
	bS = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[47])))
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aw == 0 {
		goto O
	}
	bU = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, s, au)
	a = m.M
	c = bU
P:
	ax = 232
	if c != 0 {
		goto Q
	}
	i = 0
	j = ax
a:
	bp = m.G1
	Fn2171(m, bp+44416, j, bp+1602)
	a = m.M
	y = i
	z = 0
R:
	if y == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		B = z
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		B = z
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		B = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = z
	goto f
v:
	ar = 3
	as = l2 & ar
	if as == ar {
		aa = l2
		goto S
	}
	X = b + 64 + l2<<2
	Y = 0
T:
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if bN == 0 {
		goto N
	}
	Z = Y + 1
	if as^Z != 3 {
		X = X + 4
		Y = Z
		goto T
	}
	aa = l2 + Z
S:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + aa<<2
	n = aa
U:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO == 0 {
		A = n
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bP != 0 {
		goto V
	}
	A = n + 1
	goto c
I:
	bL = m.G1
	bM = Fn2280(m, l3, ak, b+80, b+64, l2, C, bL+44443)
	a = m.M
	if bM < 0 {
		goto d
	}
	goto v
s:
	if l2 != 3 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto g
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bG = m.G1
	bH = Fn2280(m, l3, ak, b+80, b+64, l2, C, bG+44443)
	a = m.M
	if bH < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto t
J:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto u
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bQ == 0 {
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bR == 0 {
		goto M
	}
	at = n + 4
	if at != 3 {
		l = l + 16
		n = at
		goto U
	}
	goto g
O:
	bV = m.Env.PyObject_GetAttr(m, s, au)
	a = m.M
	c = bV
	goto P
Q:
	bW = m.G12
	if c == bW {
		goto w
	}
	bX = m.G11
	if c == bX {
		goto w
	}
	bY = m.G5
	if c != bY {
		goto ac
	}
w:
	bZ = m.G12
	aA = base.B2i32(c == bZ)
ad:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		goto ae
	}
	if 1073741823 < k {
		goto x
	}
	aB = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	b0 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[47])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aD == 0 {
		goto af
	}
	b2 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	g = b2
ag:
	aE = 0
	if g == aE {
		i = aE
		j = ax
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	if t == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t == 0 {
		ab = g
		goto y
	}
	d = g
b:
	b4 = m.G5
	if d == b4 {
		goto n
	}
	aF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[49])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b5, ac, b6)
	a = m.M
	if u == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		h = u
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	h = u
z:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cb = m.G22
	if ca == cb {
		goto ai
	}
	v = h
	o = 0
	aN = b + 80 | 4
	aO = -2147483645
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	E = Fn2168(m, v, aN, aO)
	a = m.M
	if o == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if E == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	cc = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[50])))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto ak
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, f, aV)
	a = m.M
	p = ce
al:
	if p != 0 {
		goto am
	}
	i = d
	j = 235
	goto a
B:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		i = H
		j = I
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		i = H
		j = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	j = I
	goto a
ac:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ay <= az {
		aA = az
		goto ad
	}
	G = c
	H = ay
	I = 232
	goto B
y:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ab
	goto b
ae:
	if 1073741823 < k {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = c
		goto b
	}
	ab = c
	goto y
af:
	b3 = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	g = b3
	goto ag
p:
	i = d
	j = 234
	goto a
ah:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto an
	}
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aH, b8)
	a = m.M
	if b9 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aI = Fn2174(m, ac)
	a = m.M
	if aI == 0 {
		goto p
	}
	h = aI
	goto z
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	v = ad
	o = ae
	aN = b + 80
	aO = 4
	goto aj
ak:
	cf = m.Env.PyObject_GetAttr(m, f, aV)
	a = m.M
	p = cf
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cg = m.G5
	if p == cg {
		goto h
	}
	aZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[51])))
	ci = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ch, af, ci)
	a = m.M
	if w == 0 {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		e = w
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
	e = w
E:
	cm = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[50])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a4 == 0 {
		goto ar
	}
	co = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	q = co
as:
	if q != 0 {
		goto at
	}
	G = e
	H = d
	I = 236
	goto B
q:
	i = d
	j = 236
	goto a
h:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		bm = bj
		goto au
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	bm = bl
au:
	y = d
	z = bm
	goto R
aq:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto av
	}
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a1, ck)
	a = m.M
	if cl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a2 = Fn2174(m, af)
	a = m.M
	if a2 == 0 {
		goto q
	}
	e = a2
	goto E
ar:
	cp = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	q = cp
	goto as
at:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G22
	if cq == cr {
		goto aw
	}
	r = 0
	x = e
	a9 = b + 80 | 4
	ba = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	F = Fn2168(m, x, a9, ba)
	a = m.M
	if r == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if F == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto h
aw:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	r = ah
	x = ag
	a9 = b + 80
	ba = 4
	goto ax
}
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bQ, b, N, O, P, al, Q, am, R, an, S, ao, T, ap, bR int32
	var bS, aq, bT, ar, bU, as, j, bV, U, bW, V, bX, W, bY, v, at int32
	var X, Y, au, Z, av, aa, aw, ab, ax, bZ, ay, b0, az, o, b1, aA int32
	var aB, b2, b3, b4, e, aC, w, ac, ad, ae, af, aD, b5, aE, aF, h int32
	var b6, b7, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, f, aQ, b8 int32
	var b9, ca, cb, aR, cc, cd, aS, aT, aU, aV, d, aW, ce, cf, cg, aX int32
	var ch, ci, cj, p, aY, ck, cl, cm, cn, k, q, aZ, co, ag, cp, r int32
	var a0, a1, cq, cr, cs, a2, g, ct, cu, ah, ai, a3, a4, a5, a6, s int32
	var l, a7, a8, cv, a9, ba, bb, bc, bd, be, x, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, t, bp, aj, ak, bq, br, n, i, bs, bt, y int32
	var bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC, bD, D, E int32
	var cw, cx, cy, F, bE, bF, G, bG, bH, H, bI, bJ, I, bK, bL, J int32
	var bM, bN, bO, u int32
	var bP, cz, cA, cB, K int64
	_, _, _, _ = b1, b4, b6, cy
	L = 0
	bQ = m.G0
	b = bQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	N = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == L {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto w
	case 4:
		goto x
	case 5:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63687
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	b1 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto K
	}
	aA = o + 4536
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto M
	}
	aB = 5
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+104387, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bO = m.G1
	Fn2460(m, bO+63636, 2522, bO+2690)
	a = m.M
	u = 0
d:
	m.G0 = b + 128
	return u
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 63687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21106
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, E+104387, b+32)
	a = m.M
	goto f
a:
	aC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[56])))
	if aD < 1 {
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b5 != 32 {
		goto y
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[56]))) = aF
	h = *(*int32)(unsafe.Add(a, uint32(aE+805924+aF<<2)+uint32(_consts[60])))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = K
	b6 = m.Env.PyObject_Init(m, h, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	c = h
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
T:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
U:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57])))
	ca = m.Env.PyObject_GetOptionalAttr(m, f, b9, b+64)
	a = m.M
	if ca != 0 {
		goto V
	}
	cb = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aR {
		goto W
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aR + 1
W:
	cd = m.G5
	aT = cd
X:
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto Y
	}
	aj = c
	ak = 2531
A:
	bq = m.G1
	Fn2460(m, bq+63636, ak, bq+2690)
	a = m.M
	br = aj
Z:
	n = br
	i = 0
k:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		u = i
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		u = i
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
s:
	switch l2 + -4 {
	case 0:
		X = L
		goto C
	case 1:
		goto aa
	default:
		goto J
	}
t:
	bR = m.G1
	bS = Fn2662(m, l3, l1+l2<<2, b+64, b+96, l2, O, bR+63687)
	a = m.M
	if bS < 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		j = aq
		goto ab
	}
	bT = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ar {
		goto ac
	}
	bU = m.G11
	*(*int32)(unsafe.Add(a, uint32(bU))) = ar + 1
ac:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	j = as
ab:
	if 3 < uint32(l2) {
		e = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bV != 0 {
		goto ad
	}
	D = l2
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto w
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto x
ad:
	U = l2 + 1
	if U == 4 {
		e = j
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bW == 0 {
		D = U
		goto e
	}
	V = l2 + 2
	if V == 4 {
		e = j
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bX == 0 {
		D = V
		goto e
	}
	W = l2 + 3
	if W == 4 {
		e = j
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bY == 0 {
		D = W
		goto e
	}
	e = j
	goto a
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if X != 0 {
		e = X
		goto a
	}
	bZ = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ay {
		goto an
	}
	b0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b0))) = ay + 1
an:
	az = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	e = az
	goto a
aa:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	X = v
	goto C
K:
	aA = o + 5039
	goto L
M:
	aB = 4
	goto N
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aG = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto O
	}
	aH = 2522
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		aj = aI
		ak = aH
		goto A
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	aj = aK
	ak = aH
	goto A
b:
	bp = m.G1
	Fn2460(m, bp+63636, t, bp+2690)
	a = m.M
	br = c
	goto Z
D:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	t = bn
	goto b
p:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk <= 1073741823 {
		goto ap
	}
	t = 2531
	goto b
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto ar
	}
	t = 2529
	goto b
V:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		goto aq
	}
	aT = aS
	goto X
Y:
	aW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[58])))
	cf = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[59])))
	cg = m.Env.PyDict_SetItem(m, d, ce, cf)
	a = m.M
	if cg < 0 {
		goto p
	}
	aX = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[61])))
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[62])))
	cj = m.Env.PyDict_SetItem(m, d, ch, ci)
	a = m.M
	if cj < 0 {
		goto p
	}
	p = m.G1
	aY = 0
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	k = Fn2448(m, p+683208, aY, ck, c, cl, cm, cn)
	a = m.M
	if k == aY {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aZ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67])))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, co, ag, cp)
	a = m.M
	if r == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		g = r
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	g = r
E:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = m.G22
	if ct == cu {
		goto at
	}
	s = g
	l = 0
	a7 = b + 68
	a8 = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a9 = Fn2447(m, s, a7, a8)
	a = m.M
	if l == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if a9 != 0 {
		x = a9
		goto av
	}
G:
	be = m.G1
	Fn2460(m, be+63636, 2548, be+2690)
	a = m.M
	x = 0
av:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		n = c
		i = x
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		n = c
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = c
	i = x
	goto k
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aw
	}
	cq = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a1, cr)
	a = m.M
	if cs == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a2 = Fn2463(m, ag)
	a = m.M
	if a2 == 0 {
		goto G
	}
	g = a2
	goto E
at:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	s = ah
	l = ai
	a7 = b + 64
	a8 = 3
	goto au
ar:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	bj = 2529
	if bi == 0 {
		bn = bj
		bo = f
		goto D
	}
	t = bj
	goto b
ap:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	bm = 2531
	if bl != 0 {
		t = bm
		goto b
	}
	bn = bm
	bo = d
	goto D
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b1, b, at, I, au, Y, av, Z, aw, aa, ax, b2, b3, ab, ay int32
	var ac, az, ad, aA, J, b4, b5, b6, b7, b8, aB, aC, ae, af, b9, ag int32
	var ah, r, s, ca, cb, cc, cd, aD, t, aE, ce, cf, ai, cg, ch, u int32
	var aF, aG, v, aH, c, aI, aJ, aK, aL, aM, aN, aO, ci, cj, ck, cl int32
	var aP, aQ, cm, aR, K, cn, co, cp, aS, g, w, h, aT, cq, cr, aU int32
	var aV, aW, L, N, aj, cs, aX, ak, d, O, j, P, ct, cu, aY, cv int32
	var al, aZ, am, a0, an, a1, ao, a2, a3, cw, cx, cy, a4, a5, a6, cz int32
	var cA, i, ap, a7, a8, a9, cB, cC, ba, cD, cE, bb, bc, bd, be, bf int32
	var D, aq, bg, bh, bi, bj, bk, cF, cG, E, bl, bm, bn, bo, bp, bq int32
	var br, bs, F, cH, bt, Q, cI, cJ, cK, bu, ar, cL, bv, bw, bx, x int32
	var y, z, k, A, l, n, o, p, q, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, e, f, bL, B, C, bM, bN, R, bO, bP int32
	var S, bQ, bR, T, bS, bT, G, U, cM, cN, cO, V, bU, bV, W, bW int32
	var bX, X, bY, bZ, b0, H int32
	var cP, cQ int64
	_, _ = b6, cO
	as = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	if l3 == as {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto r
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 59254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21106
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, J+104387, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	b0 = m.G1
	Fn3004(m, b0+59209, 396, b0+2604)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 59254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 21106
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, U+104387, b+32)
	a = m.M
	goto d
N:
	G = s + 2
	goto b
O:
	G = s + 3
	goto b
P:
	G = l2 + af
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = m.Env.PyObject_VectorcallMethod(m, ch, b+80, int32(-2147483647), ai)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if u != 0 {
		goto R
	}
	e = ai
	f = 408
a:
	bL = m.G1
	Fn3004(m, bL+59209, f, bL+2604)
	a = m.M
	B = e
	C = 0
v:
	if B == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		H = C
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		H = C
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		H = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = C
	goto f
w:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ah = l2
		goto S
	}
	ae = b + 56 + l2<<2
	af = 0
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b9 == 0 {
		goto P
	}
	ag = af + 1
	if aC^ag != 3 {
		ae = ae + 4
		af = ag
		goto T
	}
	ah = l2 + ag
S:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 56 + ah<<2
	s = ah
U:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if ca == 0 {
		G = s
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cb != 0 {
		goto V
	}
	G = s + 1
	goto b
K:
	b7 = m.G1
	b8 = Fn3099(m, l3, au, b+80, b+56, l2, I, b7+59254)
	a = m.M
	if b8 < 0 {
		goto d
	}
	goto w
r:
	if l2 != 3 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto g
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	b2 = m.G1
	b3 = Fn3099(m, l3, au, b+80, b+56, l2, I, b2+59254)
	a = m.M
	if b3 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto s
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto t
V:
	cc = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cc == 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cd == 0 {
		goto O
	}
	aD = s + 4
	if aD != 3 {
		r = r + 16
		s = aD
		goto U
	}
	goto g
R:
	v = m.Env.PySet_New(m, cf)
	a = m.M
	if v != 0 {
		goto ac
	}
	aH = 0
	aI = aH
	aJ = aH
ad:
	aK = 0
	k = aI
	A = u
	l = aJ
	n = 408
	o = 0
	p = aK
	q = aK
n:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if l == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto p
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if o == 0 {
		e = k
		f = n
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		e = k
		f = n
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		e = k
		f = n
		goto a
	}
	bI = k
	bJ = n
	bK = o
ae:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	e = bI
	f = bJ
	goto a
af:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	ci = m.G12
	if c == ci {
		goto A
	}
	cj = m.G11
	if c == cj {
		goto A
	}
	ck = m.G5
	if c != ck {
		goto ag
	}
A:
	cl = m.G12
	aQ = base.B2i32(c == cl)
ah:
	if aQ == 0 {
		goto ai
	}
	cm = m.G1
	aR = 411
	K = m.Env.PyObject_Repr(m, ce)
	a = m.M
	if K == 0 {
		e = c
		f = aR
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[71])))
	co = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cp = m.G25
	if co == cp {
		g = K
		goto aj
	}
	aS = Fn3118(m, K, cn)
	a = m.M
	if aS == 0 {
		e = c
		f = aR
		goto a
	}
	g = aS
aj:
	w = 0
	h = m.Env.PyList_New(m, w)
	a = m.M
	if h == w {
		x = w
		y = w
		z = w
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G37
	if aT == cq {
		goto ak
	}
	cr = m.G32
	if aT != cr {
		goto al
	}
ak:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		ak = aU
		d = c
		O = aU
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	aW = 0
	ak = aW
	d = c
	O = aW
B:
	j = ak
	P = 0
am:
	if O != 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = m.G37
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct != cu {
		goto ao
	}
	if aY <= j {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cv+j<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		an = al
		a1 = aZ
		goto C
	}
	ao = al
D:
	bs = j + 1
	F = ao
ap:
	Fn2984(m, P)
	a = m.M
	cH = m.G1
	bt = 0
	Q = m.Env.PyObject_Repr(m, F)
	a = m.M
	if Q == bt {
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[71])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cK = m.G25
	if cJ == cK {
		ar = Q
		goto aq
	}
	bu = Fn3118(m, Q, cI)
	a = m.M
	if bu == 0 {
		goto E
	}
	ar = bu
aq:
	cL = Fn3131(m, h, ar)
	a = m.M
	if cL == 0 {
		j = bs
		P = F
		goto am
	}
	x = ar
	y = d
	z = F
c:
	Fn2984(m, z)
	a = m.M
	k = c
	A = g
	l = w
	n = 411
	o = x
	p = y
	q = h
	goto n
ac:
	c = m.Env.PyNumber_Subtract(m, u, v)
	a = m.M
	if c != 0 {
		goto af
	}
	aI = 0
	aJ = v
	goto ad
ag:
	aP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto ah
	}
	e = c
	f = 409
	goto a
E:
	x = bt
	y = d
	z = F
	goto c
ai:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		B = c
		C = bv
		goto v
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	B = c
	C = bx
	goto v
al:
	L = 0
	N = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if N == L {
		x = L
		y = L
		z = L
		goto c
	}
	aj = 0
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	if aX == aj {
		x = aj
		y = N
		z = aj
		goto c
	}
	ak = -1
	d = N
	O = aX
	goto B
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	Fn2984(m, P)
	a = m.M
	a6 = 411
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[72])))
	i = m.Env.PyUnicode_Join(m, cA, h)
	a = m.M
	if i != 0 {
		goto ar
	}
	ap = 0
	k = c
	A = g
	l = ap
	n = a6
	o = ap
	p = ap
	q = h
	goto n
an:
	a2 = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		bs = j
		F = a2
		goto ap
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto h
	}
	cw = m.G27
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = Fn2999(m, a3, cx)
	a = m.M
	if cy != 0 {
		goto as
	}
	x = 0
	y = d
	z = P
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto D
ao:
	if aY <= j {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto D
	}
	an = am
	a1 = a0
	goto C
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	a9 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bc = 25
	bd = 31
	be = 2
	bf = 7
	D = Fn3122(m, b+80, 4, cD+cE+49, bb<<(uint(bc)%32)>>(uint(bd)%32)+int32(uint32(bb)>>(uint(be)%32))&bf|(ba<<(uint(bc)%32)>>(uint(bd)%32)+int32(uint32(ba)>>(uint(be)%32))&bf))
	a = m.M
	if D == 0 {
		aq = 0
		k = c
		A = g
		l = aq
		n = a6
		o = aq
		p = i
		q = aq
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	E = Fn2997(m, cG, b+76, -2147483647, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bn = 410
	if E == 0 {
		e = c
		f = bn
		goto a
	}
	bo = 0
	Fn3041(m, E, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		e = c
		f = bn
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	br = 410
	if bq != 0 {
		e = c
		f = br
		goto a
	}
	bI = c
	bJ = br
	bK = E
	goto ae
}
func Fn3447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b4, b, b5, af, ag, au, ah, b6, b7, s, U, b8, b9, ca, V int32
	var av, t, aw, cb, ai, cc, H, ax, W, cd, ce, cf, ay, az, aA, cg int32
	var ch, ci, aB, k, cj, ck, aj, ak, aC, aD, aE, aF, aG, C, I, aH int32
	var al, h, aI, aJ, aK, aL, aM, f, am, X, i, aN, l, aO, cl, cm int32
	var aP, aQ, Y, cn, aR, aS, aT, d, an, e, g, co, cp, aU, cq, ao int32
	var aV, ap, aW, aq, aX, ar, aY, aZ, cr, cs, ct, a0, a1, J, a2, a3 int32
	var a4, D, c, a5, a6, K, cu, Z, q, cv, cw, cx, a7, a8, j, a9 int32
	var ba, bb, bc, cy, cz, E, bd, as, be, bf, bg, cA, aa, bh, bi, bj int32
	var bk, bl, cB, bm, cC, bn, cD, cE, u, bo, cF, ab, bp, bq, br, bs int32
	var cG, bt, cH, bu, cI, cJ, v, bv, cK, ac, bw, bx, by, bz, bA, ad int32
	var bB, bC, bD, bE, bF, bG, bH, F, r, n, o, G, p, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, L, w, x, y, z, A, B, bQ, N, O, P int32
	var Q, R, S, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ae, b1, b2 int32
	var b3, T int32
	var cL int64
	_, _ = ca, cf
	at = 0
	b4 = m.G0
	b = b4 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	b5 = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	if l3 == at {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 59691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 104795
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, W+104387, b)
	a = m.M
b:
	b3 = m.G1
	Fn3304(m, b3+59637, 308, b3+2006)
	a = m.M
	T = 0
e:
	m.G0 = b + 64
	return T
x:
	if P == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	if Q == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if S == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if R == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	if N == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		T = O
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		T = O
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2
	if b2 != 0 {
		T = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	T = O
	goto e
a:
	bQ = m.G1
	Fn3304(m, bQ+59637, x, bQ+2006)
	a = m.M
	N = w
	O = 0
	P = y
	Q = z
	R = A
	S = B
	goto x
m:
	L = 0
	w = L
	x = 310
	y = L
	z = L
	A = L
	B = L
	goto a
n:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ck = m.G22
	if cj == ck {
		goto O
	}
	aG = b + 60
	C = 0
	I = k
	aH = -2147483648
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	h = Fn3295(m, I, aG, aH, al)
	a = m.M
	if C == al {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if h == 0 {
		goto m
	}
	aM = 0
	f = m.Env.PySet_New(m, aM)
	a = m.M
	if f != 0 {
		goto Q
	}
	am = 0
	w = aM
	x = 312
	y = h
	z = am
	A = am
	B = am
	goto a
R:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto S
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aA, ch)
	a = m.M
	if ci == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aB = Fn3307(m, ai)
	a = m.M
	if aB == 0 {
		goto m
	}
	k = aB
	goto n
T:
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
	goto b
p:
	aw = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	ai = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[77])))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ai, cc)
	a = m.M
	if H == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		k = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
	k = H
	goto n
v:
	if l2 != 1 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	t = V
	goto p
w:
	ah = 0
	b6 = m.G1
	b7 = Fn3405(m, l3, l1+l2<<2, b+56, ah, b+52, l2, af, b6+59691, ah)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 < ah {
		goto T
	}
	if l2 != 0 {
		t = s
		goto p
	}
	if s != 0 {
		t = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 59691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 104795
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, U+104387, b+32)
	a = m.M
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	goto w
O:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD + 1
X:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aG = b + 56
	C = ak
	I = aj
	aH = 1
	goto P
Q:
	X = 0
	i = m.Env.PySet_New(m, X)
	a = m.M
	if i == 0 {
		aN = 0
		w = X
		x = 313
		y = h
		z = f
		A = aN
		B = aN
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		w = X
		x = 314
		y = h
		z = f
		A = 0
		B = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cl = m.G37
	if aO == cl {
		goto Y
	}
	cm = m.G32
	if aO != cm {
		goto Z
	}
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		aQ = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	aQ = 0
aa:
	aT = aQ
	d = t
	an = 0
ab:
	e = 0
	g = aT
c:
	if an != 0 {
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G37
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co != cp {
		goto ad
	}
	if aU <= g {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cq+g<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aV < 1073741824 {
		aq = ao
		aX = aV
		goto A
	}
	ar = ao
B:
	D = g + 1
	c = ar
ae:
	if e == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	K = 0
	cu = m.Env.PyObject_IsSubclass(m, c, h)
	a = m.M
	switch cu + 1 {
	case 0:
		F = c
		r = d
		n = K
		o = K
		G = 316
		p = K
		goto d
	case 1:
		e = c
		g = D
		goto c
	default:
	}
	if c == h {
		e = c
		g = D
		goto c
	}
	Z = 318
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ad = Z
		goto g
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[78])))
	cx = m.Env.PyObject_GetOptionalAttr(m, c, cw, b+56)
	a = m.M
	if cx != 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ag:
	j = q
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ai:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	E = m.Env.PyObject_VectorcallMethod(m, cz, b+56, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto r
	}
	as = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		bf = as
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto r
	}
	bf = be
aj:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if E == 0 {
		ad = Z
		goto g
	}
	cA = m.G1
	aa = Fn3448(m, cA+817144, f, E)
	a = m.M
	if aa != 0 {
		goto ak
	}
	bh = 0
	F = c
	r = d
	n = bh
	o = bh
	G = Z
	p = E
d:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if p == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if o == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	w = F
	x = G
	y = h
	z = f
	A = l
	B = i
	goto a
E:
	bH = 0
	F = bD
	r = bE
	n = bF
	o = bH
	G = bG
	p = bH
	goto d
Z:
	Y = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if Y == 0 {
		w = X
		x = 315
		y = h
		z = f
		A = l
		B = i
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	if aR != 0 {
		aT = -1
		d = Y
		an = aR
		goto ab
	}
	aS = 0
	bD = aS
	bE = Y
	bF = aS
	bG = 315
	goto E
F:
	F = c
	r = d
	n = bB
	o = 0
	G = bC
	p = K
	goto d
al:
	bB = 0
	bC = ad
	goto F
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	J = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if J != 0 {
		goto am
	}
	w = e
	x = 321
	y = h
	z = f
	A = l
	B = i
	goto a
ac:
	aY = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aY != 0 {
		D = g
		c = aY
		goto ae
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cr = m.G27
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = Fn3326(m, aZ, cs)
	a = m.M
	if ct != 0 {
		goto an
	}
	bD = e
	bE = d
	bF = 0
	bG = 315
	goto E
A:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + 1
	ar = aq
	goto B
ad:
	if aU <= g {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		ar = ap
		goto B
	}
	aq = ap
	aX = aW
	goto A
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = l
	N = e
	O = J
	P = h
	Q = f
	R = l
	S = i
	goto x
g:
	goto al
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 != 0 {
		j = a8
		goto ah
	}
	F = c
	r = d
	n = 0
	o = q
	G = Z
	p = K
	goto d
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	cB = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[80])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bn == 0 {
		goto ar
	}
	cD = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	u = cD
as:
	bo = 319
	if u == 0 {
		ad = bo
		goto g
	}
	cF = m.G1
	ab = Fn3448(m, cF+817144, i, u)
	a = m.M
	if ab == 0 {
		bB = u
		bC = bo
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	cG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[81])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bu == 0 {
		goto at
	}
	cI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	v = cI
au:
	bv = 320
	if v == 0 {
		ad = bv
		goto g
	}
	cK = m.G1
	ac = Fn3448(m, cK+817104, l, v)
	a = m.M
	if ac != 0 {
		goto av
	}
	bw = 0
	F = c
	r = d
	n = bw
	o = bw
	G = bv
	p = v
	goto d
ar:
	cE = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	u = cE
	goto as
at:
	cJ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	v = cJ
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		e = c
		g = D
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA != 0 {
		e = c
		g = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	e = c
	g = D
	goto c
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, as, bY, J, T, at, U, au, bZ, b0, V, av, W, X, Y int32
	var Z, aw, aa, ax, ab, b1, ay, az, aA, ac, aB, b2, ad, aC, aD, b3 int32
	var aE, ae, af, aF, b4, aG, aH, ag, q, r, b5, b6, b7, b8, aI, ah int32
	var aJ, ai, aK, K, b9, ca, cb, aL, cc, cd, ce, aj, cf, y, aM, aN int32
	var cg, ch, ci, aO, f, cj, aP, ck, aQ, cl, cm, g, aR, aS, cn, co int32
	var ak, al, aT, aU, aV, aW, s, aX, z, aY, c, aZ, a0, a1, a2, a3 int32
	var cp, cq, a4, a5, L, a6, cr, a7, am, a8, a9, A, cs, ct, cu, cv int32
	var an, ba, bb, bc, cw, cx, cy, N, bd, ao, be, bf, bg, ap, B, C int32
	var bh, bi, d, bj, bk, bl, cz, aq, e, l, cA, cB, bm, bn, bo, bp int32
	var bq, h, i, t, br, bs, cC, cD, cE, cF, cG, cH, D, n, u, v int32
	var bt, bu, bv, ar, E, F, G, bw, bx, o, p, by, bz, bA, bB, w int32
	var x, bC, bD, bE, bF, bG, bH, cI, bI, bJ, cJ, cK, cL, j, bK, bL int32
	var bM, k, O, bN, bO, P, bP, bQ, H, Q, cM, cN, cO, bR, cP, cQ int32
	var cR, R, bS, bT, S, bU, bV, bW, I int32
	var cS int64
	_, _, _, _, _, _ = cb, cv, cy, cL, cO, cR
	bX = m.G0
	b = bX - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	as = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bY
	cS = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 43839
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 21106
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+104387, b+48)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bW = m.G1
	Fn3791(m, bW+43805, 32, bW+1901)
	a = m.M
	I = 0
e:
	m.G0 = b + 160
	return I
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR + 43839
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bR+104751, b+112)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 43839
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 21106
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Q+104387, b+80)
	a = m.M
	goto a
K:
	H = q + 2
	goto b
L:
	H = q + 3
	goto b
f:
	aL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[84])))
	aj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[85])))
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aj, cf)
	a = m.M
	if y == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		f = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
	f = y
t:
	cj = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[86])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aQ == 0 {
		goto N
	}
	cl = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, f, aP)
	a = m.M
	g = cl
O:
	if g != 0 {
		goto P
	}
	w = f
	x = 0
k:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		j = x
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		j = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = x
g:
	if j == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bM = m.G1
	Fn3791(m, bM+43805, 43, bM+1901)
	a = m.M
Q:
	k = 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		I = k
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		I = k
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = k
	goto e
R:
	if aA != -1 {
		goto J
	}
	goto a
q:
	if l2 != 2 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	goto f
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+87)))
	if b0&4 == 0 {
		goto U
	}
	V = l2 << 2
	av = l1 + V
	W = b + 144 + V
	X = 0
V:
	Y = X << 2
	Z = *(*int32)(unsafe.Add(a, uint32(l3+16+Y)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if aw == 0 {
		goto W
	}
	aa = W + 4
	ax = aw
	ab = b + 128 + V
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b1 == Z {
		goto Y
	}
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if az != 0 {
		aa = aa + ay
		ax = az
		ab = ab + ay
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aA = Fn3831(m, Z, b+144, W, b+140)
	a = m.M
	if aA != 1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(av+Y)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+128+b2<<2))) = ac
aa:
	aD = X + 1
	if aD != J {
		X = aD
		goto V
	}
ab:
	if 1 < l2 {
		goto f
	}
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto ac
	}
	ae = l2
	af = b + 128 + l2<<2
	aF = aE
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b4 == 0 {
		H = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto ad
	}
	ag = aG
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = ag
	r = b + 128 + ag<<2
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		H = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto af
	}
	H = q + 1
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	goto r
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	goto s
U:
	b3 = Fn3832(m, l3, b+144, b+128, l2, J)
	a = m.M
	if b3 < 0 {
		goto a
	}
	goto ab
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(av+Y)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto aa
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	aI = q + 4
	if aI != 2 {
		q = aI
		r = r + 16
		goto ae
	}
	goto f
u:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	cI = Fn3834(m)
	a = m.M
	if cI != 0 {
		j = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	bI = m.G1
	if e != 0 {
		goto aj
	}
	bJ = 21106
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cJ = m.G26
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bI+41674, b+32)
	a = m.M
	j = e
	goto g
n:
	bE = m.G1
	Fn3791(m, bE+43805, 43, bE+1901)
	a = m.M
	goto Q
M:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto al
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aN, ch)
	a = m.M
	if ci == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aO = Fn3792(m, aj)
	a = m.M
	if aO == 0 {
		goto n
	}
	f = aO
	goto t
N:
	cm = m.Env.PyObject_GetAttr(m, f, aP)
	a = m.M
	g = cm
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G22
	if cn == co {
		goto am
	}
	s = 0
	aX = b + 148
	z = g
	aY = -2147483646
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	c = Fn3793(m, z, aX, aY)
	a = m.M
	if s == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if c == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G32
	if a3 == cp {
		goto ao
	}
	cq = m.G37
	if a3 != cq {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 != 2 {
		A = a4
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		a7 = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6 + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = cr
aq:
	am = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a8 <= 1073741823 {
		bf = a8
		bg = L
		ap = am
		goto z
	}
	B = L
	C = am
A:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		h = B
		i = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = c
		bp = B
		bq = C
		goto B
	}
	h = B
	i = C
i:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto ar
	}
	br = m.G1
	Fn3791(m, br+43805, 47, br+1901)
	a = m.M
	E = 0
	F = h
	G = i
C:
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		o = E
		p = G
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		o = E
		p = G
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = E
	p = G
p:
	if p == 0 {
		k = o
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		k = o
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		k = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = o
	goto h
am:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
at:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	s = al
	aX = b + 144
	z = ak
	aY = 3
	goto an
au:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		w = d
		x = e
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		w = d
		x = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	w = d
	x = e
	goto k
c:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bv = m.G1
	Fn3791(m, bv+43805, D, bv+1901)
	a = m.M
	ar = 0
	if u == ar {
		o = ar
		p = v
		goto p
	}
	E = ar
	F = u
	G = v
	goto C
B:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	h = bp
	i = bq
	goto i
av:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	e = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e != 0 {
		goto aw
	}
	bF = 0
	goto u
G:
	bj = 0
	D = 43
	n = c
	u = bj
	v = bj
	goto c
ap:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto av
	}
	goto G
z:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	B = bg
	C = ap
	goto A
ax:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bd + 1
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		B = N
		C = ao
		goto A
	}
	bf = be
	bg = N
	ap = ao
	goto z
y:
	if A < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cs = m.G1
	ct = m.G26
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, cs+104471, b)
	a = m.M
	goto G
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 == 2 {
		goto ax
	}
	A = a9
	goto y
az:
	an = 0
	ba = 43
	if !(an <= A) {
		D = ba
		n = c
		u = an
		v = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bb = m.G1
	if A != 0 {
		goto aA
	}
	bc = 21106
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cw = m.G26
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, bb+41674, b+16)
	a = m.M
	D = ba
	n = c
	u = an
	v = 0
	goto c
aA:
	bc = 104795
	goto aB
aw:
	l = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l == 0 {
		bF = 1
		goto u
	}
	cA = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cB = Fn3833(m, cA)
	a = m.M
	if cB < 0 {
		goto au
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		h = e
		i = l
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		h = e
		i = l
		goto i
	}
	bo = d
	bp = e
	bq = l
	goto B
ar:
	bs = 47
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[87])))
	cE = m.Env.PyDict_SetItem(m, t, cD, h)
	a = m.M
	if cE < 0 {
		D = bs
		n = t
		u = h
		v = i
		goto c
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[88])))
	cH = m.Env.PyDict_SetItem(m, t, cG, i)
	a = m.M
	if -1 < cH {
		E = t
		F = h
		G = i
		goto C
	}
	D = bs
	n = t
	u = h
	v = i
	goto c
aj:
	bJ = 104795
	goto ak
}
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, aL, cb, X, aM, ao, aN, ap, aO, cc, cd, aq, aP, ar, aQ int32
	var Y, ce, cf, cg, ch, ci, aR, as, at, aS, cj, aT, aU, au, s, t int32
	var ck, cl, cm, cn, aV, av, u, aW, aX, co, aY, cp, aZ, cq, cr, f int32
	var a0, cs, ct, a1, a2, a3, a4, a5, Z, cu, a6, cv, aw, aa, ab, ac int32
	var a7, ad, d, E, a8, g, c, h, cw, cx, a9, cy, ax, ba, ay, bb int32
	var az, bc, ae, aA, bd, cz, cA, cB, be, bf, bg, bh, e, F, bi, bj int32
	var cC, cD, bk, cE, aB, cF, G, bl, bm, cG, cH, cI, aC, j, cJ, aD int32
	var p, cK, bn, aE, bo, aF, bp, cL, k, l, n, bq, br, bs, bt, cM int32
	var cN, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX, cY, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, aG, cZ, bD, H, bE, bF, bG, bH, aH, bI int32
	var bJ, aI, bK, bL, bM, I, J, K, L, N, bN, bO, v, w, x, y int32
	var z, A, B, C, bP, bQ, O, P, Q, af, bR, bS, ag, bT, bU, bV int32
	var R, bW, bX, S, D, T, c0, ah, aJ, aK, ai, bY, q, i, r, bZ int32
	var b0, aj, b1, b2, ak, b3, b4, U, al, c1, c2, c3, am, b5, b6, an int32
	var b7, b8, b9, V, W int32
	var c4 int64
	_, _ = cg, c3
	ca = m.G0
	b = ca - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	c4 = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	if l3 == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto c
	}
	if X == 0 {
		goto y
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto z
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 42073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 21106
	ce = m.G13
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, Y+104387, b)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	b9 = m.G1
	Fn4504(m, b9+42046, 38, b9+1488)
	a = m.M
	V = b
	W = 0
e:
	m.G0 = V + 96
	return W
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b6
	if b6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 42073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 21106
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, al+104387, b+32)
	a = m.M
	goto c
Q:
	U = s + 2
	goto a
R:
	U = s + 3
	goto a
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
S:
	co = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[91])))
	cp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aZ == 0 {
		goto T
	}
	cq = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, av, aY)
	a = m.M
	f = cq
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f != 0 {
		goto V
	}
	O = 0
	P = u
	Q = 45
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	bV = m.G1
	Fn4504(m, bV+42046, Q, bV+1488)
	a = m.M
	S = O
	D = P
	T = 0
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = S
	aJ = c0
	aK = D
	ai = T
W:
	if 1073741823 < aJ {
		q = ah
		i = b
		r = ai
		goto o
	}
	bY = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY
	if bY != 0 {
		q = ah
		i = b
		r = ai
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	q = ah
	i = b
	r = ai
o:
	if q == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if aj == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if ak == 0 {
		V = i
		W = r
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b3 {
		V = i
		W = r
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b4
	if b4 != 0 {
		V = i
		W = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	V = i
	W = r
	goto e
A:
	aR = (2 - l2) & 3
	if aR == 0 {
		au = l2
		goto X
	}
	as = l2
	at = b + 80 + l2<<2
	aS = aR
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if cj == 0 {
		U = as
		goto a
	}
	aT = as + 1
	aU = aS + -1
	if aU != 0 {
		as = aT
		at = at + 4
		aS = aU
		goto Y
	}
	au = aT
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	s = au
	t = b + 80 + au<<2
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if ck == 0 {
		U = s
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cl != 0 {
		goto aa
	}
	U = s + 1
	goto a
N:
	ch = m.G1
	ci = Fn4544(m, l3, aM, b+64, b+80, l2, X, ch+42073)
	a = m.M
	if ci < 0 {
		goto c
	}
	goto A
y:
	if l2 != 2 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	goto f
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cc = m.G1
	cd = Fn4544(m, l3, aM, b+64, b+80, l2, X, cc+42073)
	a = m.M
	if cd < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
O:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aN + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	goto z
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cm == 0 {
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cn == 0 {
		goto R
	}
	aV = s + 4
	if aV != 2 {
		s = aV
		t = t + 16
		goto Z
	}
	goto f
T:
	cr = m.Env.PyObject_GetAttr(m, av, aY)
	a = m.M
	f = cr
	goto U
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		S = e
		D = c
		T = R
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		S = e
		D = c
		T = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = e
	D = c
	T = R
	goto h
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G37
	if a0 == cs {
		goto af
	}
	ct = m.G32
	if a0 != ct {
		goto ag
	}
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1 <= 1073741823 {
		goto ah
	}
	ad = 0
	d = f
	E = 0
s:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	g = a8
	c = u
	h = ad
i:
	if E != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G37
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw != cx {
		goto aj
	}
	if a9 <= h {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(cy+h<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ba < 1073741824 {
		az = ax
		bc = ba
		goto B
	}
	ae = ax
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	e = ae
	F = h + 1
ak:
	if g == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+87)))
	if cD&16 == 0 {
		goto al
	}
	bk = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[92])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[93])))
	cF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cE, aB, cF)
	a = m.M
	if G == 0 {
		goto am
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		R = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bl + 1
	R = G
	goto r
k:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		O = z
		P = A
		Q = B
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		O = z
		P = A
		Q = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = z
	P = A
	Q = B
	goto g
b:
	if y == 0 {
		O = v
		P = w
		Q = x
		goto g
	}
	z = v
	A = w
	B = x
	C = y
	goto k
u:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		v = I
		w = K
		x = L
		y = N
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		v = I
		w = K
		x = L
		y = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = I
	w = K
	x = L
	y = N
	goto b
D:
	if 1073741823 < aw {
		ad = aa
		d = ab
		E = ac
		goto s
	}
	a7 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		ad = aa
		d = ab
		E = ac
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ad = aa
	d = ab
	E = ac
	goto s
ag:
	a4 = 45
	a5 = 0
	Z = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if Z != 0 {
		goto an
	}
	I = a5
	J = f
	K = u
	L = a4
	N = 0
	goto u
ah:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	a3 = 0
	aw = a2
	aa = a3
	ab = f
	ac = a3
	goto D
an:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if a6 == 0 {
		I = a5
		J = f
		K = u
		L = a4
		N = Z
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cv
	aa = -1
	ab = Z
	ac = a6
	goto D
ao:
	aG = m.G1
	Fn4504(m, aG+42046, 50, aG+1488)
	a = m.M
	Fn4556(m, j, b+64, b+92, b+88)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[93])))
	bD = Fn4502(m, cZ)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == 0 {
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn4555(m, j, l, k, n)
	a = m.M
	S = e
	D = c
	T = bD
	goto h
j:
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
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg <= 1073741823 {
		goto aq
	}
	q = g
	i = b
	r = c
	goto o
ai:
	aA = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	if aA != 0 {
		e = aA
		F = h
		goto ak
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto j
	}
	cz = m.G27
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn4551(m, bd, cA)
	a = m.M
	if cB != 0 {
		goto ar
	}
	z = g
	A = c
	B = 45
	C = d
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(az))) = bc + 1
	ae = az
	goto C
aj:
	if a9 <= h {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bb {
		ae = ay
		goto C
	}
	az = ay
	bc = bb
	goto B
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aq:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	ah = g
	aJ = bh
	aK = c
	ai = c
	goto W
al:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	aD = cJ
as:
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	if p == 0 {
		goto at
	}
	cK = m.G5
	if p != cK {
		goto au
	}
at:
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bn != 0 {
		aD = bn
		goto as
	}
	aE = 0
	k = aE
	l = aE
	n = aE
av:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto J
	}
	cM = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	o = cM
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	if o != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cQ = m.G51
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = Fn4554(m, j, cR)
	a = m.M
	if cS != 0 {
		goto v
	}
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = Fn4554(m, j, cU)
	a = m.M
	if cV != 0 {
		goto v
	}
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn4554(m, j, cX)
	a = m.M
	if cY != 0 {
		goto v
	}
	Fn4555(m, j, l, k, n)
	a = m.M
	v = e
	w = c
	x = 50
	y = d
	goto b
am:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto L
	}
	cG = m.G17
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, bm, cH)
	a = m.M
	if cI != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z = e
	A = c
	B = 48
	C = d
	goto k
L:
	aC = Fn4510(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	if aC != 0 {
		R = aC
		goto r
	}
	z = e
	A = c
	B = 48
	C = d
	goto k
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
au:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
az:
	cL = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	k = p
	l = aF
	n = cL
	goto av
J:
	if br == 0 {
		goto aA
	}
	cN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cN != 0 {
		cO = Fn4552(m, c, e)
		a = m.M
		o = cO
		goto K
	}
aA:
	cP = Fn4553(m, c, e)
	a = m.M
	o = cP
	goto K
v:
	goto ao
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	if l == bw {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if n == 0 {
		g = e
		c = o
		h = F
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		g = e
		c = o
		h = F
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		g = e
		c = o
		h = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	c = o
	h = F
	goto i
ap:
	Fn4555(m, j, l, k, n)
	a = m.M
	bM = 52
	if H == 0 {
		v = e
		w = c
		x = bM
		y = d
		goto b
	}
	I = e
	J = H
	K = c
	L = bM
	N = d
	goto u
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, ak, bz, F, al, Q, am, R, an, S, bA, bB, T, ao, U int32
	var ap, G, bC, bD, bE, V, bF, bG, aq, W, X, ar, bH, as, at, Y int32
	var r, s, bI, bJ, bK, bL, au, c, av, o, bM, t, bN, bO, Z, bP int32
	var bQ, bR, bS, aw, h, bT, bU, bV, bW, bX, aa, ax, ay, az, bY, u int32
	var bZ, b0, ab, b1, b2, b3, b4, aA, i, b5, b6, b7, b8, b9, ac, aB int32
	var aC, aD, ca, v, cb, cc, ad, cd, ce, cf, aE, j, cg, ch, ci, cj int32
	var ck, ae, aF, aG, cl, w, aH, aI, aJ, aK, cm, aL, cn, aM, co, cp int32
	var p, aN, aO, aP, cq, aQ, cr, aR, cs, ct, k, cu, cv, cw, aS, cx int32
	var cy, x, aT, aU, cz, aV, af, cA, aW, cB, cC, l, y, cD, ag, H int32
	var cE, cF, cG, aX, e, aY, aZ, cH, I, cI, cJ, cK, a0, n, cL, cM int32
	var a1, cN, cO, ah, a2, a3, a4, a5, z, J, A, a6, a7, B, a8, a9 int32
	var ba, bb, bc, bd, be, bf, cP, cQ, C, bg, bh, bi, bj, bk, bl, f int32
	var g, bm, bn, ai, aj, d, bo, q, K, bp, bq, L, br, bs, D, N int32
	var cR, cS, cT, O, bt, bu, P, bv, bw, bx, E int32
	var cU int64
	_, _ = bE, cT
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	cU = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto s
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto t
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, G+104387, b)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bx = m.G1
	Fn5078(m, bx+80310, 1591, bx+1639)
	a = m.M
	E = 0
g:
	m.G0 = b + 96
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 21106
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, N+104387, b+32)
	a = m.M
	goto e
R:
	D = r + 2
	goto d
S:
	D = r + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[96])))
	bN = m.G5
	if t != bN {
		goto U
	}
	bO = m.G5
	if c != bO {
		goto i
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	cm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[97])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aM == 0 {
		goto V
	}
	co = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	p = co
W:
	if p != 0 {
		goto X
	}
	d = 1596
a:
	bo = m.G1
	Fn5078(m, bo+80310, d, bo+1639)
	a = m.M
	q = 0
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		E = q
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		E = q
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		E = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = q
	goto g
u:
	aq = (2 - l2) & 3
	if aq == 0 {
		Y = l2
		goto Y
	}
	W = l2
	X = b + 64 + l2<<2
	ar = aq
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if bH == 0 {
		D = W
		goto d
	}
	as = W + 1
	at = ar + -1
	if at != 0 {
		W = as
		X = X + 4
		ar = at
		goto Z
	}
	Y = as
Y:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = Y
	s = b + 64 + Y<<2
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if bI == 0 {
		D = r
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bJ != 0 {
		goto ab
	}
	D = r + 1
	goto d
O:
	V = 0
	bF = m.G1
	bG = Fn5203(m, l3, al, b+80, V, b+64, l2, F, bF+80589, V)
	a = m.M
	if bG < V {
		goto e
	}
	goto u
s:
	if l2 != 2 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto h
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = 0
	bA = m.G1
	bB = Fn5203(m, l3, al, b+80, S, b+64, l2, F, bA+80589, S)
	a = m.M
	if bB < S {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto t
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bK == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bL == 0 {
		goto S
	}
	au = r + 4
	if au != 2 {
		r = au
		s = s + 16
		goto aa
	}
	goto h
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = aj
	goto a
b:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		d = g
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		d = g
		goto a
	}
	ai = f
	aj = g
	goto p
v:
	cz = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[98])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aW == 0 {
		goto ag
	}
	cB = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, af, aV)
	a = m.M
	l = cB
ah:
	y = 1598
	if l == 0 {
		d = y
		goto a
	}
	cD = m.G1
	ag = 0
	H = m.Env.PyObject_Repr(m, l)
	a = m.M
	if H == ag {
		J = ag
		A = l
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[99])))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = m.G25
	if cF == cG {
		e = H
		goto ai
	}
	aX = Fn5272(m, H, cE)
	a = m.M
	if aX == 0 {
		J = ag
		A = l
		goto q
	}
	e = aX
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cH = m.G1
	I = m.Env.PyObject_Repr(m, c)
	a = m.M
	if I != 0 {
		goto aj
	}
	B = e
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		d = y
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	ba = 1598
	if a9 == 0 {
		ai = B
		aj = ba
		goto p
	}
	d = ba
	goto a
y:
	if az != 0 {
		goto c
	}
	bY = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[100])))
	bZ = m.G5
	if u != bZ {
		goto ak
	}
	b0 = m.G5
	if c == b0 {
		goto c
	}
r:
	aA = 1595
	i = m.Env.PyObject_RichCompare(m, c, u, int32(2))
	a = m.M
	if i != 0 {
		goto al
	}
	f = c
	g = aA
	goto b
i:
	aw = 1595
	h = m.Env.PyObject_RichCompare(m, c, t, int32(2))
	a = m.M
	if h != 0 {
		goto am
	}
	f = c
	g = aw
	goto b
U:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G23
	if Z == bP {
		goto i
	}
	bQ = m.G24
	if Z != bQ {
		goto an
	}
	if c == t {
		goto c
	}
	goto i
an:
	bR = m.G25
	if Z != bR {
		goto i
	}
	if c == t {
		goto c
	}
	bS = m.Env.PyUnicode_Equal(m, c, t)
	a = m.M
	az = base.B2i32(bS != 0)
	goto y
am:
	bT = m.G12
	if h == bT {
		goto z
	}
	bU = m.G11
	if h == bU {
		goto z
	}
	bV = m.G5
	if h != bV {
		goto ao
	}
z:
	bW = m.G12
	aa = base.B2i32(h == bW)
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if 0 <= aa {
		az = aa
		goto y
	}
	f = c
	g = aw
	goto b
ao:
	bX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aa = bX
	goto ap
B:
	if aD != 0 {
		goto c
	}
	ca = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[101])))
	cb = m.G5
	if v != cb {
		goto aq
	}
	cc = m.G5
	if c != cc {
		goto j
	}
	w = 1
k:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if w == 0 {
		goto v
	}
	goto m
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G23
	if ab == b1 {
		goto r
	}
	b2 = m.G24
	if ab != b2 {
		goto ar
	}
	if c == u {
		goto c
	}
	goto r
ar:
	b3 = m.G25
	if ab != b3 {
		goto r
	}
	if c == u {
		goto c
	}
	b4 = m.Env.PyUnicode_Equal(m, c, u)
	a = m.M
	aD = base.B2i32(b4 != 0)
	goto B
al:
	b5 = m.G12
	if i == b5 {
		goto D
	}
	b6 = m.G11
	if i == b6 {
		goto D
	}
	b7 = m.G5
	if i != b7 {
		goto as
	}
D:
	b8 = m.G12
	ac = base.B2i32(i == b8)
at:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto E
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if 0 <= ac {
		aD = ac
		goto B
	}
	f = c
	g = aA
	goto b
as:
	b9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ac = b9
	goto at
au:
	cl = m.Env.PyUnicode_Equal(m, c, v)
	a = m.M
	w = base.B2i32(cl != 0)
	goto k
j:
	aE = 1595
	j = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if j != 0 {
		goto av
	}
	f = c
	g = aE
	goto b
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = m.G23
	if ad == cd {
		goto j
	}
	ce = m.G24
	if ad != ce {
		goto aw
	}
	if c != v {
		goto j
	}
	w = 1
	goto k
aw:
	cf = m.G25
	if ad != cf {
		goto j
	}
	if c != v {
		goto au
	}
	w = 1
	goto k
av:
	cg = m.G12
	if j == cg {
		goto F
	}
	ch = m.G11
	if j == ch {
		goto F
	}
	ci = m.G5
	if j != ci {
		goto ax
	}
F:
	cj = m.G12
	ae = base.B2i32(j == cj)
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto G
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if 0 <= ae {
		w = ae
		goto k
	}
	f = c
	g = aE
	goto b
ax:
	ck = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ae = ck
	goto ay
V:
	cp = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	p = cp
	goto W
X:
	aN = m.Env.PyObject_HasAttrWithError(m, p, c)
	a = m.M
	if aN == -1 {
		f = p
		g = 1596
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto H
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if aN == 0 {
		goto v
	}
	cq = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[97])))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aR == 0 {
		goto az
	}
	cs = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, o, aQ)
	a = m.M
	k = cs
aA:
	if k != 0 {
		goto aB
	}
	d = 1597
	goto a
az:
	ct = m.Env.PyObject_GetAttr(m, o, aQ)
	a = m.M
	k = ct
	goto aA
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	if cv&16 == 0 {
		goto I
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aS == 0 {
		goto I
	}
	cx = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k, c)
	a = m.M
	x = cx
aC:
	if x != 0 {
		goto aD
	}
	f = k
	g = 1597
	goto b
I:
	cy = m.Env.PyObject_GetAttr(m, k, c)
	a = m.M
	x = cy
	goto aC
aD:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		q = x
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		q = x
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = x
	goto n
ag:
	cC = m.Env.PyObject_GetAttr(m, af, aV)
	a = m.M
	l = cC
	goto ah
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	cP = m.G4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	C = Fn5063(m, cQ, b+76, -2147483647, bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if C == 0 {
		d = y
		goto a
	}
	bi = 0
	Fn5112(m, C, bi, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		d = y
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	bl = 1598
	if bk != 0 {
		d = bl
		goto a
	}
	ai = C
	aj = bl
	goto p
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	if J == 0 {
		d = y
		goto a
	}
	B = J
	goto x
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[99])))
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cK = m.G25
	if cJ == cK {
		n = I
		goto N
	}
	a0 = Fn5272(m, I, cI)
	a = m.M
	if a0 != 0 {
		n = a0
		goto N
	}
	B = e
	goto x
N:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = 25
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = 31
	a4 = 2
	a5 = 7
	z = Fn5269(m, b+80, cN+cO+ah, a2<<(uint(ah)%32)>>(uint(a3)%32)+int32(uint32(a2)>>(uint(a4)%32))&a5|(a1<<(uint(ah)%32)>>(uint(a3)%32)+int32(uint32(a1)>>(uint(a4)%32))&a5))
	a = m.M
	if z != 0 {
		goto aE
	}
	J = e
	A = n
	goto q
}
func Fn6046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 40051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+104387, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn5905(m, bw+39974, 562, bw+1278)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 40051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21106
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+104387, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 564
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 568
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[106])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G25
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn5962(m, l3, av, b+80, b+56, l2, F, bD+40051)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn5962(m, l3, av, b+80, b+56, l2, F, by+40051)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn5883(m, t)
	a = m.M
	Fn5883(m, q)
	a = m.M
	Fn5883(m, u)
	a = m.M
	Fn5883(m, p)
	a = m.M
	Fn5883(m, s)
	a = m.M
	bj = m.G1
	Fn5905(m, bj+39974, r, bj+1278)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G25
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G25
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn5973(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 566
	s = k
	t = h
	u = g
	goto a
O:
	aF = 565
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[111])))
	f = Fn5894(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G25
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G24
	if ag != bO {
		goto ak
	}
	bP = m.G24
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 566
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G23
	if ag == bS {
		bT = m.G23
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[112])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G23
	if ai == b6 {
		goto h
	}
	b7 = m.G24
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G25
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G12
	if i == b9 {
		goto y
	}
	ca = m.G11
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G12
	aj = base.B2i32(i == cc)
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 569
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 566
	goto A
ae:
	cj = m.G24
	if al != cj {
		goto as
	}
	ck = m.G24
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G23
	if al == cn {
		co = m.G23
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[112])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G24
	if I != cw {
		goto at
	}
	cx = m.G24
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 566
	goto A
at:
	cA = m.G23
	if I == cA {
		cB = m.G23
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[112])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G22
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn5898(m, B, ba, bb)
	a = m.M
	Fn5883(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = 0
	if C == bg {
		goto q
	}
	Fn5974(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, br, c, bs, N, O, ad, bt, bu, s, C, bv, bw, bx, D, ae int32
	var b, af, by, P, bz, v, ag, E, bA, bB, bC, ah, ai, aj, bD, bE int32
	var bF, ak, t, al, am, an, bG, ao, bH, ap, bI, bJ, Q, r, aq, bK int32
	var bL, bM, ar, bN, bO, bP, bQ, as, bR, at, bS, bT, e, w, R, bU int32
	var au, av, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, F, aw, b6 int32
	var S, G, ax, g, b7, ay, b8, az, b9, ca, f, T, cb, aA, aB, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, H, cn, I, U, aC, o int32
	var co, cp, aD, cq, cr, aE, aF, aG, aH, aI, J, aJ, aK, aL, aM, aN int32
	var cs, ct, cu, cv, aO, cw, aP, cx, cy, h, aQ, cz, x, cA, cB, V int32
	var cC, cD, cE, p, cF, cG, cH, cI, cJ, W, aR, aS, aT, aU, cK, y int32
	var aV, aW, cL, X, aX, cM, cN, cO, aY, cP, aZ, cQ, cR, i, a0, cS int32
	var z, cT, cU, Y, cV, cW, cX, q, cY, cZ, c0, c1, c2, Z, a1, a2 int32
	var a3, a4, c3, A, a5, a6, c4, aa, a7, c5, c6, c7, a8, c8, a9, c9 int32
	var da, u, ba, bb, db, dc, bc, bd, be, dd, ab, bf, de, df, bg, K int32
	var bh, bi, bj, bk, bl, bm, j, k, l, n, bn, d, L, bo, bp, bq int32
	var B int32
	var dg int64
	_, _ = bx, bC
	ac = 0
	br = m.G0
	c = br - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	bs = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dg
	if l3 == ac {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 46195
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 104795
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+104387, c)
	a = m.M
c:
	bq = m.G1
	Fn6406(m, bq+46167, 1029, bq+1553)
	a = m.M
	B = 0
d:
	m.G0 = c + 80
	return B
a:
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if L == 0 {
		B = d
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		B = d
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		B = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = d
	goto d
b:
	Fn6378(m, k)
	a = m.M
	Fn6378(m, l)
	a = m.M
	Fn6378(m, j)
	a = m.M
	bn = m.G1
	Fn6406(m, bn+46167, n, bn+1553)
	a = m.M
	d = 0
	goto a
p:
	bm = 0
	j = bk
	k = bm
	l = bm
	n = bl
	goto b
q:
	bk = 0
	bl = 1031
	goto p
j:
	al = m.Env.PyObject_IsInstance(m, b, t)
	a = m.M
	if al != -1 {
		goto I
	}
	bh = 0
	bi = t
	bj = 1031
J:
	j = bh
	k = bi
	l = 0
	n = bj
	goto b
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto L
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aj, bE)
	a = m.M
	if bF == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ak = Fn6409(m, P)
	a = m.M
	if ak == 0 {
		goto q
	}
	t = ak
	goto j
M:
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
k:
	af = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[114])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[115])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if v == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		t = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	t = v
	goto j
n:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	b = D
	goto k
o:
	bt = m.G1
	bu = Fn6510(m, l3, l1+l2<<2, c+64, c+60, l2, N, bt+46195)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bu < 0 {
		goto M
	}
	if l2 != 0 {
		b = s
		goto k
	}
	if s != 0 {
		b = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 46195
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 104795
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, C+104387, c+32)
	a = m.M
	goto c
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	goto o
I:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if al == 0 {
		goto P
	}
	bG = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[117])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ap == 0 {
		goto Q
	}
	bI = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, b, ao)
	a = m.M
	Q = bI
R:
	if Q != 0 {
		d = Q
		goto a
	}
	bk = 0
	bl = 1032
	goto p
P:
	r = 0
	aq = 1033
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[116])))
	bM = m.Env.PyObject_HasAttrWithError(m, b, bL)
	a = m.M
	switch bM + 1 {
	case 0:
		j = r
		k = r
		l = r
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	ar = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[117])))
	bP = m.Env.PyObject_HasAttrWithError(m, b, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		j = ar
		k = r
		l = ar
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	bQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[116])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if at == 0 {
		goto S
	}
	bS = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	e = bS
T:
	w = 1034
	if e == 0 {
		K = w
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = m.G25
	if R != bU {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= 1073741823 {
		goto V
	}
	g = e
l:
	b7 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[117])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if az == 0 {
		goto W
	}
	b9 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, b, ay)
	a = m.M
	f = b9
X:
	if f != 0 {
		goto Y
	}
	j = 0
	k = r
	l = g
	n = w
	goto b
Q:
	bJ = m.Env.PyObject_GetAttr(m, b, ao)
	a = m.M
	Q = bJ
	goto R
e:
	bh = 0
	bi = r
	bj = K
	goto J
s:
	aN = 0
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[118])))
	cu = m.Env.PyObject_HasAttrWithError(m, b, ct)
	a = m.M
	switch cu + 1 {
	case 0:
		j = aN
		k = r
		l = aN
		n = 1037
		goto b
	case 1:
		goto t
	default:
	}
	cv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[118])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aP == 0 {
		goto Z
	}
	cx = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	h = cx
aa:
	aQ = 1038
	if h == 0 {
		K = aQ
		goto e
	}
	cz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[119])))
	cA = m.G5
	if x != cA {
		goto ab
	}
	cB = m.G5
	if h != cB {
		goto f
	}
	y = 1
g:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if y == 0 {
		goto ac
	}
	cL = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[120])))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		d = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[120])))
	d = cN
	goto a
S:
	bT = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	e = bT
	goto T
v:
	if 1073741823 < S {
		g = G
		goto l
	}
	ax = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		g = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto l
U:
	bV = m.G24
	if R != bV {
		goto ad
	}
	bW = m.G24
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bY
w:
	if F != 0 {
		goto ae
	}
	aw = 0
	j = aw
	k = e
	l = aw
	n = w
	goto b
V:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	S = av
	G = e
	goto v
ad:
	bZ = m.G23
	if R == bZ {
		b0 = m.G23
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
		b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = b2
		goto w
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[121])))
	b5 = m.Env.PyObject_Format(m, e, b4)
	a = m.M
	F = b5
	goto w
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	S = b6
	G = F
	goto v
W:
	ca = m.Env.PyObject_GetAttr(m, b, ay)
	a = m.M
	f = ca
	goto X
Y:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G25
	if T != cb {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA <= 1073741823 {
		goto ag
	}
	o = f
m:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aF = 25
	aG = 31
	aH = 2
	aI = 7
	J = Fn6531(m, c+64, 3, cq+cr+1, aE<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aE)>>(uint(aH)%32))&aI|(aD<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aD)>>(uint(aH)%32))&aI))
	a = m.M
	if J == 0 {
		j = o
		k = r
		l = g
		n = w
		goto b
	}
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
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		d = J
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		d = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = J
	goto a
y:
	if 1073741823 < U {
		o = I
		goto m
	}
	aC = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		o = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = I
	goto m
af:
	cc = m.G24
	if T != cc {
		goto ah
	}
	cd = m.G24
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = cf
z:
	if H != 0 {
		goto ai
	}
	j = 0
	k = f
	l = g
	n = w
	goto b
ag:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	I = f
	U = aB
	goto y
ah:
	cg = m.G23
	if T == cg {
		ch = m.G23
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		H = cj
		goto z
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[121])))
	cm = m.Env.PyObject_Format(m, f, cl)
	a = m.M
	H = cm
	goto z
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H
	U = cn
	goto y
t:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 1
	d = b
	goto a
Z:
	cy = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	h = cy
	goto aa
aj:
	cK = m.Env.PyUnicode_Equal(m, h, x)
	a = m.M
	y = base.B2i32(cK != 0)
	goto g
f:
	p = m.Env.PyObject_RichCompare(m, h, x, int32(2))
	a = m.M
	if p != 0 {
		goto ak
	}
	aU = 0
al:
	j = aU
	k = h
	l = 0
	n = aQ
	goto b
ab:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G23
	if V == cC {
		goto f
	}
	cD = m.G24
	if V != cD {
		goto am
	}
	if h != x {
		goto f
	}
	y = 1
	goto g
am:
	cE = m.G25
	if V != cE {
		goto f
	}
	if h != x {
		goto aj
	}
	y = 1
	goto g
ak:
	cF = m.G12
	if p == cF {
		goto A
	}
	cG = m.G11
	if p == cG {
		goto A
	}
	cH = m.G5
	if p != cH {
		goto an
	}
A:
	cI = m.G12
	W = base.B2i32(p == cI)
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	aT = 0
	if aT <= W {
		y = W
		goto g
	}
	aU = aT
	goto al
an:
	cJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	W = cJ
	goto ao
ac:
	cO = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[118])))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aZ == 0 {
		goto ap
	}
	cQ = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, b, aY)
	a = m.M
	i = cQ
aq:
	a0 = 1040
	if i == 0 {
		K = a0
		goto e
	}
	cS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[123])))
	cT = m.G5
	if z != cT {
		goto ar
	}
	cU = m.G5
	if i != cU {
		goto h
	}
	A = 1
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if A == 0 {
		goto as
	}
	c4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[124])))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		d = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[124])))
	d = c6
	goto a
ap:
	cR = m.Env.PyObject_GetAttr(m, b, aY)
	a = m.M
	i = cR
	goto aq
at:
	c3 = m.Env.PyUnicode_Equal(m, i, z)
	a = m.M
	A = base.B2i32(c3 != 0)
	goto i
h:
	q = m.Env.PyObject_RichCompare(m, i, z, int32(2))
	a = m.M
	if q != 0 {
		goto au
	}
	a4 = 0
av:
	j = a4
	k = i
	l = 0
	n = a0
	goto b
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G23
	if Y == cV {
		goto h
	}
	cW = m.G24
	if Y != cW {
		goto aw
	}
	if i != z {
		goto h
	}
	A = 1
	goto i
aw:
	cX = m.G25
	if Y != cX {
		goto h
	}
	if i != z {
		goto at
	}
	A = 1
	goto i
au:
	cY = m.G12
	if q == cY {
		goto D
	}
	cZ = m.G11
	if q == cZ {
		goto D
	}
	c0 = m.G5
	if q != c0 {
		goto ax
	}
D:
	c1 = m.G12
	Z = base.B2i32(q == c1)
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	a3 = 0
	if a3 <= Z {
		A = Z
		goto i
	}
	a4 = a3
	goto av
ax:
	c2 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	Z = c2
	goto ay
as:
	c7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[118])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a9 == 0 {
		goto az
	}
	c9 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	u = c9
aA:
	ba = 1042
	if u == 0 {
		K = ba
		goto e
	}
	bb = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[125])))
	bc = Fn6532(m, u, dc)
	a = m.M
	if bb <= bc {
		goto aB
	}
	j = bb
	k = u
	l = 0
	n = ba
	goto b
az:
	da = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	u = da
	goto aA
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if bc == 0 {
		goto t
	}
	dd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		d = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[126])))
	d = df
	goto a
}
func Fn6663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bL, b, ai, A, aj, O, ak, P, al, Q, am, bM, bN, R, an int32
	var S, ao, T, ap, B, bO, bP, bQ, bR, bS, aq, ar, U, V, bT, W int32
	var X, k, l, bU, bV, bW, bX, as, d, at, bY, bZ, b0, Y, Z, au int32
	var av, aw, ax, r, n, ay, az, s, aA, aB, aC, aD, aE, b1, aa, b2 int32
	var t, aF, aG, b3, b4, b5, aH, e, b6, aI, b7, aJ, b8, b9, c, aK int32
	var aL, aM, aN, ca, ab, cb, u, aO, aP, cc, cd, ce, aQ, f, cf, aR int32
	var cg, aS, ch, ci, g, aT, aU, cj, ck, ac, ad, aV, aW, aX, aY, aZ int32
	var v, o, a0, a1, p, a2, a3, a4, a5, cl, cm, ae, af, a6, a7, a8 int32
	var a9, ba, q, h, bb, cn, i, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, C, ag, w, bn, bo, bp, bq, D, x, E, br, bs, bt, bu int32
	var bv, F, bw, bx, j, G, by, bz, H, bA, bB, I, bC, bD, y, J int32
	var co, cp, cq, K, bE, bF, L, bG, bH, N, bI, bJ, bK, z int32
	var cr, cs int64
	_, _ = bQ, cq
	ah = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ai = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ah {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+104387, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	bK = m.G1
	Fn6406(m, bK+90574, 3234, bK+1553)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21106
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, J+104387, b+32)
	a = m.M
	goto c
L:
	y = l + 2
	goto b
M:
	y = l + 3
	goto b
N:
	y = l2 + V
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
O:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G22
	if bZ == b0 {
		goto P
	}
	r = d
	n = 0
	ay = b + 68
	az = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	s = Fn6392(m, r, ay, az)
	a = m.M
	if n == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if s == 0 {
		goto R
	}
	aE = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[114])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[129])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b1, aa, b2)
	a = m.M
	if t == 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		e = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
	e = t
u:
	b6 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[130])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aJ == 0 {
		goto T
	}
	b8 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	c = b8
U:
	if c != 0 {
		goto V
	}
	aK = 0
	C = e
	ag = aK
	w = aK
W:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if w == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if ag == 0 {
		goto a
	}
	D = ag
k:
	x = 0
	E = D
X:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if x == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a:
	bv = m.G1
	Fn6406(m, bv+90574, 3237, bv+1553)
	a = m.M
	F = 0
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		j = F
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		j = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = F
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		z = j
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		z = j
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = j
	goto e
x:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		X = l2
		goto Z
	}
	U = b + 80 + l2<<2
	V = 0
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if bT == 0 {
		goto N
	}
	W = V + 1
	if ar^W != 3 {
		U = U + 4
		V = W
		goto aa
	}
	X = l2 + W
Z:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + X<<2
	l = X
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU == 0 {
		y = l
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bV != 0 {
		goto ac
	}
	y = l + 1
	goto b
I:
	bR = m.G1
	bS = Fn6510(m, l3, aj, b+64, b+80, l2, A, bR+91764)
	a = m.M
	if bS < 0 {
		goto c
	}
	goto x
q:
	if l2 != 3 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	goto f
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bM = m.G1
	bN = Fn6510(m, l3, aj, b+64, b+80, l2, A, bM+91764)
	a = m.M
	if bN < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto s
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bW == 0 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bX == 0 {
		goto M
	}
	as = l + 4
	if as != 3 {
		k = k + 16
		l = as
		goto ab
	}
	goto f
P:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
aj:
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	r = Y
	n = Z
	ay = b + 64
	az = 2
	goto Q
R:
	bm = m.G1
	Fn6406(m, bm+90574, 3236, bm+1553)
	a = m.M
	j = 0
	goto l
S:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto al
	}
	b3 = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aG, b4)
	a = m.M
	if b5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aH = Fn6409(m, aa)
	a = m.M
	if aH == 0 {
		goto a
	}
	e = aH
	goto u
T:
	b9 = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	c = b9
	goto U
V:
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
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[114])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[129])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ab, cb)
	a = m.M
	if u == 0 {
		goto am
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		f = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	f = u
A:
	cf = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[131])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aS == 0 {
		goto an
	}
	ch = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	g = ch
ao:
	if g == 0 {
		x = f
		E = c
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G22
	if cj == ck {
		goto ap
	}
	aZ = b + 68
	v = g
	o = 0
	a0 = -2147483648
aq:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	p = Fn6392(m, v, aZ, a0)
	a = m.M
	if o == a1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if p == 0 {
		D = c
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G22
	if cl == cm {
		goto ar
	}
	ba = b + 68
	q = c
	h = 0
	bb = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cn = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[132])))
	if i == 0 {
		C = p
		ag = q
		w = h
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
at:
	bd = m.Env.PyObject_Vectorcall(m, q, ba, bb, i)
	a = m.M
	if h == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if bd != 0 {
		F = bd
		goto Y
	}
	goto a
am:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aP, cd)
	a = m.M
	if ce == 0 {
		D = c
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn6409(m, ab)
	a = m.M
	if aQ == 0 {
		D = c
		goto k
	}
	f = aQ
	goto A
an:
	ci = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	g = ci
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	aZ = b + 64
	v = ac
	o = ad
	a0 = 1
	goto aq
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	ba = b + 64
	q = ae
	h = af
	bb = 1
	goto as
}
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bR, b, n, I, J, af, K, ag, L, ah, N, ai, O, aj, P int32
	var ak, Q, al, bS, bT, am, bU, an, bV, ao, o, ap, bW, aq, bX, ar int32
	var p, as, bY, at, bZ, au, q, av, b0, aw, b1, ax, r, ay, b2, az int32
	var b3, aA, s, b4, R, b5, S, aB, T, aC, U, aD, V, aE, W, aF int32
	var X, aG, Y, aH, aI, b6, aJ, b7, aK, Z, aL, b8, aM, b9, aN, aa int32
	var aO, ca, aP, cb, aQ, ab, aR, cc, aS, cd, aT, ac, aU, ce, aV, cf int32
	var aW, k, cg, aX, aY, ch, ci, cj, d, e, f, g, h, ck, aZ, a0 int32
	var c, cl, a1, cm, cn, a2, a3, co, a4, cp, a5, cq, cr, a6, cs, a7 int32
	var ct, a8, cu, cv, a9, cw, ba, cx, bb, cy, cz, bc, cA, bd, cB, be int32
	var cC, cD, bf, cE, bg, cF, bh, cG, cH, bi, bj, bk, bl, i, bm, j int32
	var t, bn, bo, u, bp, bq, v, br, bs, w, bt, bu, x, bv, bw, y int32
	var bx, by, z, bz, bA, bB, A, cI, cJ, cK, B, bC, bD, C, bE, bF int32
	var D, bG, bH, E, bI, bJ, F, bK, bL, G, bM, bN, H, bO, bP, bQ int32
	var l int32
	var ad, cL, cM, cN, cO int64
	_, _, _ = cg, cj, cK
	ae = 0
	bR = m.G0
	b = bR - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	n = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	if l3 == ae {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	cg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aX = k + 4536
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto K
	}
	aY = 7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, k+104387, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bQ = m.G1
	Fn6807(m, bQ+73403, 19, bQ+839)
	a = m.M
	l = 0
d:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, A+104387, b+32)
	a = m.M
	goto e
a:
	ck = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[137])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if a1 == 0 {
		goto M
	}
	cm = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, a0)
	a = m.M
	a2 = cm
N:
	a3 = 0
	if a3 <= a2 {
		goto O
	}
	i = 28
b:
	bm = m.G1
	Fn6807(m, bm+73403, i, bm+839)
	a = m.M
	j = a3
A:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		l = j
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		l = j
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = j
	goto d
r:
	switch l2 + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto P
	default:
		goto H
	}
s:
	bS = m.G1
	bT = Fn6927(m, l3, l1+l2<<2, b+64, b+96, l2, I, bS+77019)
	a = m.M
	if bT < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		o = am
		goto Q
	}
	bU = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < an {
		goto R
	}
	bV = m.G11
	*(*int32)(unsafe.Add(a, uint32(bV))) = an + 1
R:
	ao = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	o = ao
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		p = ap
		goto S
	}
	bW = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aq {
		goto T
	}
	bX = m.G11
	*(*int32)(unsafe.Add(a, uint32(bX))) = aq + 1
T:
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	p = ar
S:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as != 0 {
		q = as
		goto U
	}
	bY = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < at {
		goto V
	}
	bZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(bZ))) = at + 1
V:
	au = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	q = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av != 0 {
		r = av
		goto W
	}
	b0 = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aw {
		goto X
	}
	b1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b1))) = aw + 1
X:
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	r = ax
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay != 0 {
		s = ay
		goto Y
	}
	b2 = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < az {
		goto Z
	}
	b3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b3))) = az + 1
Z:
	aA = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	s = aA
Y:
	if 1 < uint32(l2) {
		d = o
		e = p
		f = q
		g = r
		h = s
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b4 == 0 {
		bB = l2
		goto z
	}
	R = l2 + 1
	if R == 2 {
		d = o
		e = p
		f = q
		g = r
		h = s
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if b5 == 0 {
		bB = R
		goto z
	}
	d = o
	e = p
	f = q
	g = r
	h = s
	goto a
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto x
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto y
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		Z = aI
		goto aj
	}
	b6 = m.G11
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aJ {
		goto ak
	}
	b7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b7))) = aJ + 1
ak:
	aK = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	Z = aK
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		aa = aL
		goto al
	}
	b8 = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aM {
		goto am
	}
	b9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b9))) = aM + 1
am:
	aN = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	aa = aN
al:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO != 0 {
		ab = aO
		goto an
	}
	ca = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aP {
		goto ao
	}
	cb = m.G11
	*(*int32)(unsafe.Add(a, uint32(cb))) = aP + 1
ao:
	aQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	ab = aQ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		ac = aR
		goto ap
	}
	cc = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aS {
		goto aq
	}
	cd = m.G11
	*(*int32)(unsafe.Add(a, uint32(cd))) = aS + 1
aq:
	aT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	ac = aT
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aU != 0 {
		d = Z
		e = aa
		f = ab
		g = ac
		h = aU
		goto a
	}
	ce = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aV {
		goto ar
	}
	cf = m.G11
	*(*int32)(unsafe.Add(a, uint32(cf))) = aV + 1
ar:
	aW = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	d = Z
	e = aa
	f = ab
	g = ac
	h = aW
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto B
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto C
E:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto D
F:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	goto E
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	goto F
I:
	aX = k + 5039
	goto J
K:
	aY = 2
	goto L
M:
	cn = m.Env.PyObject_SetAttr(m, c, aZ, a0)
	a = m.M
	a2 = cn
	goto N
O:
	co = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[138])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if a5 == 0 {
		goto ax
	}
	cq = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, d)
	a = m.M
	a6 = cq
ay:
	if 0 <= a6 {
		goto az
	}
	i = 29
	goto b
ax:
	cr = m.Env.PyObject_SetAttr(m, c, a4, d)
	a = m.M
	a6 = cr
	goto ay
az:
	cs = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[139])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if a8 == 0 {
		goto aA
	}
	cu = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, e)
	a = m.M
	a9 = cu
aB:
	if 0 <= a9 {
		goto aC
	}
	i = 30
	goto b
aA:
	cv = m.Env.PyObject_SetAttr(m, c, a7, e)
	a = m.M
	a9 = cv
	goto aB
aC:
	cw = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[140])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if bb == 0 {
		goto aD
	}
	cy = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, f)
	a = m.M
	bc = cy
aE:
	if 0 <= bc {
		goto aF
	}
	i = 31
	goto b
aD:
	cz = m.Env.PyObject_SetAttr(m, c, ba, f)
	a = m.M
	bc = cz
	goto aE
aF:
	cA = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[141])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if be == 0 {
		goto aG
	}
	cC = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, g)
	a = m.M
	bf = cC
aH:
	if 0 <= bf {
		goto aI
	}
	i = 32
	goto b
aG:
	cD = m.Env.PyObject_SetAttr(m, c, bd, g)
	a = m.M
	bf = cD
	goto aH
aI:
	cE = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[142])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bh == 0 {
		goto aJ
	}
	cG = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, h)
	a = m.M
	bi = cG
aK:
	if 0 <= bi {
		goto aL
	}
	i = 33
	goto b
aJ:
	cH = m.Env.PyObject_SetAttr(m, c, bg, h)
	a = m.M
	bi = cH
	goto aK
aL:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		j = bj
		goto A
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	j = bl
	goto A
}
func Fn7950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ca, b, aC, K, aD, ae, aE, af, aF, ag, aG, ah, cb, cc, ai int32
	var aH, aj, aI, ak, aJ, L, cd, ce, cf, al, cg, ch, aK, aL, am, an int32
	var ci, ao, ap, u, v, cj, ck, cl, cm, aM, w, aN, N, j, aq, cn int32
	var co, e, aO, aP, aQ, cp, cq, aR, aS, aT, aU, aV, O, aW, cr, aX int32
	var cs, P, ar, Q, R, aY, S, c, G, ct, cu, cv, aZ, h, i, cw int32
	var cx, a0, cy, as, a1, at, a2, au, a3, av, a4, a5, cz, cA, cB, a6 int32
	var a7, a8, a9, ba, bb, aw, d, bc, bd, cC, be, cD, bf, cE, cF, k int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cG, bq, cH, br, cI, cJ int32
	var f, ax, bs, bt, bu, cK, cL, l, bv, ay, bw, bx, by, bz, bA, cM int32
	var cN, x, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, n, o, p int32
	var q, r, bM, bN, y, z, A, B, C, D, E, F, bO, bP, T, s int32
	var U, bQ, bR, bS, bT, bU, az, aA, V, W, bV, bW, t, g, X, bX int32
	var bY, Y, bZ, b0, Z, b1, b2, H, aa, cO, cP, cQ, ab, b3, b4, ac int32
	var b5, b6, ad, b7, b8, b9, I, J int32
	var cR, cS int64
	_, _ = cf, cQ
	aB = 0
	ca = m.G0
	b = ca - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == aB {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto u
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 42221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21106
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+104387, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	b9 = m.G1
	Fn7795(m, b9+42196, 341, b9+1337)
	a = m.M
	I = 0
	J = b
g:
	m.G0 = J + 96
	return I
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 42221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 21106
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, aa+104387, b+32)
	a = m.M
	goto e
O:
	H = v + 2
	goto a
P:
	H = v + 3
	goto a
Q:
	H = l2 + an
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
R:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	e = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), aq)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e != 0 {
		goto S
	}
	bS = aq
	bT = 345
T:
	bU = m.G1
	Fn7795(m, bU+42196, bT, bU+1337)
	a = m.M
	az = 0
	aA = bS
U:
	if aA == 0 {
		t = az
		g = b
		goto l
	}
	V = az
	W = aA
V:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		t = V
		g = b
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		t = V
		g = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	t = V
	g = b
l:
	X = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if X == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if Y == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if Z == 0 {
		I = t
		J = g
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		I = t
		J = g
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b2
	if b2 != 0 {
		I = t
		J = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = t
	J = g
	goto g
y:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		ap = l2
		goto W
	}
	am = b + 80 + l2<<2
	an = 0
X:
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if ci == 0 {
		goto Q
	}
	ao = an + 1
	if aL^ao != 3 {
		am = am + 4
		an = ao
		goto X
	}
	ap = l2 + ao
W:
	if uint32(l2) < 3 {
		goto h
	}
	u = b + 80 + ap<<2
	v = ap
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if cj == 0 {
		H = v
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ck != 0 {
		goto Z
	}
	H = v + 1
	goto a
L:
	al = 0
	cg = m.G1
	ch = Fn7900(m, l3, aD, b+64, al, b+80, l2, K, cg+42221, al)
	a = m.M
	if ch < al {
		goto e
	}
	goto y
u:
	if l2 != 3 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto h
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = 0
	cb = m.G1
	cc = Fn7900(m, l3, aD, b+64, ah, b+80, l2, K, cb+42221, ah)
	a = m.M
	if cc < ah {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto y
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto v
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto w
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cl == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cm == 0 {
		goto P
	}
	aM = v + 4
	if aM != 3 {
		u = u + 16
		v = aM
		goto Y
	}
	goto h
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G37
	if aQ == cp {
		goto ag
	}
	cq = m.G32
	if aQ != cq {
		goto ah
	}
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ai
	}
	S = 0
	c = e
	G = 0
o:
	ct = m.G5
	cu = m.G11
	cv = m.G12
	aZ = base.B2i32(N == cv)
	h = 0
	i = S
z:
	if G != 0 {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G37
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cw != cx {
		goto ak
	}
	if a0 <= i {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cy+i<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a1 < 1073741824 {
		au = as
		a3 = a1
		goto A
	}
	av = as
B:
	aw = i + 1
	d = av
al:
	if h == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	cC = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[146])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bf == 0 {
		goto am
	}
	cE = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	k = cE
an:
	if k != 0 {
		goto ao
	}
	C = d
	D = 0
	E = c
	F = 346
q:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		T = C
		s = D
		U = F
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		T = C
		s = D
		U = F
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	T = C
	s = D
	U = F
r:
	if s == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bS = T
	bT = U
	goto T
b:
	if A == 0 {
		T = y
		s = z
		U = B
		goto r
	}
	C = y
	D = z
	E = A
	F = B
	goto q
c:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		y = o
		z = p
		A = q
		B = r
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		y = o
		z = p
		A = q
		B = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = o
	z = p
	A = q
	B = r
	goto b
C:
	if 1073741823 < ar {
		S = P
		c = Q
		G = R
		goto o
	}
	aY = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		S = P
		c = Q
		G = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	S = P
	c = Q
	G = R
	goto o
ah:
	aU = 345
	aV = 0
	O = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if O != 0 {
		goto ap
	}
	aW = 0
	n = e
	o = aW
	p = aV
	q = aW
	r = aU
	goto c
ai:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	P = aT
	ar = aS
	Q = e
	R = aT
	goto C
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+112))
	if aX == 0 {
		n = e
		o = 0
		p = aV
		q = O
		r = aU
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	P = -1
	ar = cs
	Q = O
	R = aX
	goto C
d:
	V = d
	W = d
	goto V
D:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto d
	}
	goto D
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		bb = a8
		goto ar
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	bb = ba
ar:
	az = bb
	aA = h
	goto U
aj:
	a4 = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a4 != 0 {
		aw = i
		d = a4
		goto al
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto i
	}
	cz = m.G27
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn7819(m, a5, cA)
	a = m.M
	if cB != 0 {
		goto as
	}
	C = h
	D = 0
	E = c
	F = 345
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
	av = au
	goto B
ak:
	if a0 <= i {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		av = at
		goto B
	}
	au = at
	a3 = a2
	goto A
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
am:
	cF = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	k = cF
	goto an
ao:
	bg = 0
	bh = Fn7951(m, k, j)
	a = m.M
	if !(bg <= bh) {
		n = k
		o = d
		p = bg
		q = c
		r = 346
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if bh == 0 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
au:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto d
	}
	goto D
at:
	if aZ|(base.B2i32(N == cu)|base.B2i32(N == ct)) != 0 {
		bp = aZ
		goto H
	}
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if bn <= bo {
		bp = bo
		goto H
	}
	C = d
	D = bn
	E = c
	F = 348
	goto q
H:
	if bp != 0 {
		h = d
		i = aw
		goto z
	}
	cG = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[146])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if br == 0 {
		goto av
	}
	cI = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	f = cI
aw:
	ax = 0
	bs = 348
	if f == ax {
		y = d
		z = ax
		A = c
		B = bs
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
ax:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	l = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483647), bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto t
	}
	ay = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		bx = ay
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw
ay:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if l == 0 {
		y = d
		z = ax
		A = c
		B = bs
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
az:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	x = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483647), bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bD = 348
	if x != 0 {
		goto aA
	}
	n = l
	o = d
	p = 0
	q = c
	r = bD
	goto c
av:
	cJ = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	f = cJ
	goto aw
aA:
	bE = Fn7951(m, l, x)
	a = m.M
	if bE < 0 {
		n = l
		o = d
		p = x
		q = c
		r = bD
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if bE == 0 {
		h = d
		i = aw
		goto z
	}
	goto E
	goto E
}
func Fn8087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bT, b, bU, V, W, ap, bV, bW, k, I, bX, bY, bZ, J, aq int32
	var c, X, b0, ar, b1, as, b2, K, b3, b4, b5, at, au, b6, l, Y int32
	var av, aw, ax, b7, A, b8, Z, n, b9, ay, aa, az, ab, aA, ca, o int32
	var p, q, cb, aB, cc, aC, cd, ce, f, cf, aD, cg, aE, ch, ci, v int32
	var aF, aG, ac, aH, aI, aJ, aK, aL, aM, ad, cj, ck, cl, ae, aN, cm int32
	var aO, cn, co, g, af, aP, cp, aQ, cq, aR, cr, cs, h, aS, aT, ct int32
	var aU, cu, aV, cv, cw, ag, aW, aX, cx, cy, cz, d, aY, aZ, cA, ah int32
	var cB, B, a0, a1, cC, cD, cE, a2, ai, i, cF, a3, cG, a4, cH, cI int32
	var w, L, cJ, cK, x, y, a5, a6, aj, ak, a7, a8, j, r, N, O int32
	var a9, e, ba, bb, bc, bd, be, bf, P, cL, cM, cN, al, bg, bh, am int32
	var cO, an, z, bi, bj, cP, bk, cQ, bl, cR, cS, bm, bn, bo, bp, C int32
	var cT, bq, cU, br, cV, cW, Q, s, t, u, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, R, bB, bC, D, bD, bE, E, S, bF, bG, T, bH, bI int32
	var bJ, bK, bL, bM, bN, F, G, bO, bP, U, bQ, bR, bS, H int32
	var cX int64
	_, _ = bZ, b5
	ao = 0
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	bU = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	if l3 == ao {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 13197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 104795
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, K+104387, b)
	a = m.M
a:
	bS = m.G1
	Fn7978(m, bS+13109, 58, bS+1015)
	a = m.M
	H = 0
c:
	m.G0 = b + 80
	return H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if l != 0 {
		goto H
	}
	Y = 0
	D = Y
	bD = Y
	bE = 59
	E = Y
I:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if E == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bN = m.G1
	Fn7978(m, bN+13109, bE, bN+1015)
	a = m.M
	F = 0
	G = bD
J:
	if G == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		H = F
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		H = F
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		H = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = F
	goto c
K:
	b6 = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	l = b6
	goto s
L:
	if k == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
k:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[149])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == X {
		goto K
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	l = b2
	goto s
q:
	if l2 != 1 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	c = J
	goto k
r:
	bV = m.G1
	bW = Fn8079(m, l3, l1+l2<<2, b+56, b+52, l2, V, bV+13197)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bW < 0 {
		goto L
	}
	if l2 != 0 {
		c = k
		goto k
	}
	if k != 0 {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 13197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104795
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, I+104387, b+32)
	a = m.M
	goto a
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto r
H:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	b7 = m.G5
	if l != b7 {
		C = ax
		goto d
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	Z = b8
O:
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	if n == 0 {
		goto P
	}
	b9 = m.G5
	if n != b9 {
		goto Q
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ay != 0 {
		Z = ay
		goto O
	}
	aa = 0
	o = aa
	p = aa
	q = aa
R:
	cb = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[150])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aC == 0 {
		goto S
	}
	cd = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	f = cd
T:
	if f == 0 {
		goto u
	}
	cf = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[151])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aE == 0 {
		goto U
	}
	ch = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, f, aD)
	a = m.M
	v = ch
V:
	if v == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	if p == ac {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if q == 0 {
		d = v
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		d = v
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = v
e:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	aZ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[152])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[153])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ah, cB)
	a = m.M
	if B == aY {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	i = B
Y:
	cF = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[154])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a4 == 0 {
		goto Z
	}
	cH = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	w = cH
aa:
	L = 64
	if w != 0 {
		goto ab
	}
	s = d
	t = L
	u = 0
b:
	bx = 0
	by = t
	bz = u
	bA = s
ac:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	D = bx
	bD = bA
	bE = by
	E = bz
	goto I
w:
	Fn8090(m, A, p, o, q)
	a = m.M
	bx = bu
	by = bv
	bz = bw
	bA = ad
	goto ac
x:
	bu = 0
	bv = bs
	bw = bt
	goto w
d:
	cT = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[149])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if br == 0 {
		goto ad
	}
	cV = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	Q = cV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if Q != 0 {
		goto af
	}
	s = C
	t = 65
	u = 0
	goto b
Q:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	ca = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	p = ab
	q = ca
	goto R
S:
	ce = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	f = ce
	goto T
u:
	Fn7958(m, f)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = Fn8088(m, A, ck)
	a = m.M
	if cl != 0 {
		goto ai
	}
	aP = 61
aj:
	bs = aP
	bt = 0
	goto x
U:
	ci = m.Env.PyObject_GetAttr(m, f, aD)
	a = m.M
	v = ci
	goto V
ak:
	cp = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[155])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aR == 0 {
		goto al
	}
	cr = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	h = cr
am:
	if h != 0 {
		goto an
	}
	bu = g
	bv = af
	bw = 0
	goto w
ai:
	ae = m.G1
	Fn7978(m, ae+13109, 61, ae+1015)
	a = m.M
	Fn8089(m, A, b+72, b+76, b+68)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[150])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aO == 0 {
		goto ao
	}
	cn = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	g = cn
ap:
	af = 63
	if g != 0 {
		goto ak
	}
	aP = af
	goto aj
ao:
	co = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	g = co
	goto ap
al:
	cs = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	h = cs
	goto am
an:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	ct = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[151])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aV == 0 {
		goto aq
	}
	cv = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	ag = cv
ar:
	if ag == 0 {
		bs = af
		bt = h
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7958(m, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7958(m, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7958(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn8090(m, A, p, o, q)
	a = m.M
	d = ag
	goto e
aq:
	cw = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	ag = cw
	goto ar
W:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cC = m.G17
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a1, cD)
	a = m.M
	if cE != 0 {
		goto as
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	s = d
	t = 64
	u = a2
	goto b
A:
	ai = Fn7981(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		i = ai
		goto Y
	}
	s = d
	t = 64
	u = 0
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Z:
	cI = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	w = cI
	goto aa
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cK = m.G22
	if cJ == cK {
		goto at
	}
	j = 0
	r = i
	N = -2147483646
	O = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	a9 = 0
	e = Fn7984(m, r, O, N, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if j == a9 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if e == P {
		s = d
		t = L
		u = P
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G37
	if cL != cM {
		goto D
	}
	cN = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if cN == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		bh = al
		goto au
	}
	bg = al + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	an = bh
	z = e
av:
	if 1073741823 < an {
		goto E
	}
	bi = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	cP = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[149])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if bl == bj {
		goto aw
	}
	cR = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, z)
	a = m.M
	bm = cR
ax:
	bn = 0
	if bm < bn {
		s = d
		t = L
		u = bn
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		C = d
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		C = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = d
	goto d
at:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aj = 3
	ak = b + 56
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		j = x
		r = y
		N = aj
		O = ak
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		j = x
		r = y
		N = aj
		O = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = x
	r = y
	N = aj
	O = ak
	goto o
D:
	am = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if am == 0 {
		s = d
		t = L
		u = P
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	an = cO
	z = am
	goto av
aw:
	cS = m.Env.PyObject_SetAttr(m, c, bk, z)
	a = m.M
	bm = cS
	goto ax
ad:
	cW = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	Q = cW
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	F = Q
	G = C
	goto J
}
func Fn8093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bR, b, bS, X, Y, au, bT, bU, q, B, bV, bW, bX, C, av int32
	var g, aw, ax, bY, bZ, v, ay, az, D, E, b0, b1, b2, aA, aB, F int32
	var y, b3, aC, aD, aE, aF, G, b4, aG, aH, b5, Z, aI, aa, b6, H int32
	var i, aJ, I, r, J, aK, aL, b7, K, aM, L, N, O, b8, aN, b9 int32
	var aO, ca, aP, cb, ab, ac, ad, ae, aQ, cc, aR, aS, cd, aT, h, aU int32
	var af, aV, aW, ag, aX, aY, aZ, a0, ce, s, cf, cg, ch, f, a1, a2 int32
	var a3, ci, a4, cj, a5, ck, cl, k, P, a6, cm, a7, cn, a8, co, cp int32
	var c, a9, ba, ah, cq, bb, bc, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, Q, cC, R, ai, bd, d, be, cD, aj, cE, z, bf, bg, cF int32
	var cG, cH, bh, t, bi, bj, e, bk, bl, ak, cI, bm, bn, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, S, cU, T, al, bo, j, am, cV int32
	var cW, cX, bp, bq, br, cY, U, cZ, c0, c1, an, ao, ap, V, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, aq, ar, as, l, n, o, p, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, w, bL, x, bM, bN, u, W, bO int32
	var bP, bQ, A int32
	var c2 int64
	_, _, _ = bX, b2, b5
	at = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bS = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == at {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto a
	}
	if X == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104795
	b0 = m.G13
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, E+104387, b)
	a = m.M
a:
	bQ = m.G1
	Fn7978(m, bQ+80743, 70, bQ+1015)
	a = m.M
	A = 0
d:
	m.G0 = b + 96
	return A
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		A = u
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		A = u
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		A = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = u
	goto d
f:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		u = x
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		u = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = x
	goto e
b:
	bL = m.G1
	Fn7978(m, bL+80743, w, bL+1015)
	a = m.M
	x = 0
	goto f
p:
	w = 74
	goto b
c:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if l == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if n == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if o == 0 {
		w = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		w = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		w = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = p
	goto b
i:
	l = aq
	n = 0
	o = ar
	p = as
	goto c
s:
	aq = d
	ar = P
	as = 75
	goto i
J:
	bA = m.G1
	Fn7978(m, bA+80743, 71, bA+1015)
	a = m.M
	u = 0
	goto e
K:
	F = D
	y = b + 79
L:
	b3 = m.G1
	aC = 100
	aD = base.I32_div_s(F, aC)
	aE = F - aD*aC
	aF = aE >> 31
	G = aE ^ aF - aF
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3+573376+G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(y+-3))) = uint16(b4)
	aG = y + -2
	if 198 < uint32(F+99) {
		F = aD
		y = aG
		goto L
	}
	aH = y + -3
	b5 = base.B2i32(uint32(G) < 10)
	if uint32(G) < 10 {
		goto M
	}
	Z = aH
N:
	aI = b + 78 - Z
	if -1 < D {
		H = Z
		i = aI
		goto O
	}
	if uint32(G) < 10 {
		goto P
	}
	aa = y + -4
Q:
	b6 = 45
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b6)
	H = aa
	i = aI + 1
O:
	if i == 1 {
		goto R
	}
	aJ = 0
	if aJ < i {
		goto S
	}
	I = aJ
T:
	r = m.Env.PyUnicode_New(m, I, int32(127))
	a = m.M
	if r == 0 {
		goto p
	}
	J = I - i
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aK&32 == 0 {
		goto U
	}
	if aK&64 != 0 {
		goto V
	}
	aL = 28
W:
	K = r + aL
X:
	if J < 1 {
		goto t
	}
	if J == 0 {
		goto t
	}
	base.MemoryFill(m, K, int32(32), J)
t:
	if i < 1 {
		h = r
		goto j
	}
	aM = i & 3
	if uint32(i) < 4 {
		ac = 0
		goto Y
	}
	L = 0
Z:
	N = K + J + L
	O = H + L
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(b8)
	aN = 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+aN))))
	*(*uint8)(unsafe.Add(a, uint32(N+aN))) = uint8(b9)
	aO = 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aO))))
	*(*uint8)(unsafe.Add(a, uint32(N+aO))) = uint8(ca)
	aP = 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O+aP))))
	*(*uint8)(unsafe.Add(a, uint32(N+aP))) = uint8(cb)
	ab = L + 4
	if i&2147483644 != ab {
		L = ab
		goto Z
	}
	if aM == 0 {
		h = r
		goto j
	}
	ac = ab
Y:
	ad = K + (ac + I - i)
	ae = H + ac
	aQ = aM
aa:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cc)
	aR = 1
	aS = aQ + -1
	if aS != 0 {
		ad = ad + aR
		ae = ae + aR
		aQ = aS
		goto aa
	}
	h = r
j:
	if D != 1 {
		goto ab
	}
	aU = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[158])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aV {
		s = af
		goto u
	}
	aY = aU + 866716
	aZ = aV
	a0 = af
ac:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = ce
u:
	cf = m.G5
	if s != cf {
		f = s
		goto ad
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[159])))
	f = ch
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	ci = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[150])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a5 == 0 {
		goto af
	}
	ck = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	k = ck
ag:
	P = 0
	if k != 0 {
		goto ah
	}
	a6 = 0
	l = a6
	n = a6
	o = P
	p = 74
	goto c
ai:
	if q == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
k:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
aj:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if v == 0 {
		goto J
	}
	D = m.Env.PyObject_Size(m, v)
	a = m.M
	if D != -1 {
		goto K
	}
	w = 72
	goto b
n:
	if l2 != 1 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	g = C
	goto k
o:
	bT = m.G1
	bU = Fn8079(m, l3, l1+l2<<2, b+64, b+60, l2, X, bT+81238)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU < 0 {
		goto ai
	}
	if l2 != 0 {
		g = q
		goto k
	}
	if q != 0 {
		g = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104795
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+104387, b+32)
	a = m.M
	goto a
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto o
M:
	Z = aG
	goto N
P:
	aa = aH
	goto Q
R:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aT = m.Env.PyUnicode_FromOrdinal(m, cd)
	a = m.M
	if aT == 0 {
		goto p
	}
	h = aT
	goto j
S:
	I = i
	goto T
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	K = b7
	goto X
V:
	aL = 20
	goto W
ab:
	aW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[157])))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aX {
		s = ag
		goto u
	}
	aY = aW + 867312
	aZ = aX
	a0 = ag
	goto ac
af:
	cl = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	k = cl
	goto ag
ah:
	cm = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[160])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a8 == 0 {
		goto am
	}
	co = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	c = co
an:
	if c != 0 {
		goto ao
	}
	aq = k
	ar = P
	as = 74
	goto i
am:
	cp = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	c = cp
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G25
	if ah != cq {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb <= 1073741823 {
		goto aq
	}
	d = c
l:
	be = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[161])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if z == 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		t = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	t = z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = 75
	e = Fn7984(m, t, b+68, -2147483647, bi)
	a = m.M
	if e != 0 {
		goto as
	}
	l = d
	n = t
	o = 0
	p = bj
	goto c
z:
	if 1073741823 < ai {
		d = R
		goto l
	}
	bd = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		d = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = R
	goto l
ap:
	cr = m.G24
	if ah != cr {
		goto at
	}
	cs = m.G24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = cu
A:
	if Q != 0 {
		goto au
	}
	l = 0
	n = c
	o = P
	p = 74
	goto c
aq:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	R = c
	ai = bc
	goto z
at:
	cv = m.G23
	if ah == cv {
		cw = m.G23
		cx = *(*int32)(unsafe.Add(a, uint32(cw)+44))
		cy = m.T0[cx].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cy
		goto A
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[162])))
	cB = m.Env.PyObject_Format(m, c, cA)
	a = m.M
	Q = cB
	goto A
au:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	R = Q
	ai = cC
	goto z
ar:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto av
	}
	cF = m.G17
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bg, cG)
	a = m.M
	if cH == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bh = Fn7981(m, aj)
	a = m.M
	if bh == 0 {
		goto s
	}
	t = bh
	goto y
as:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = m.G25
	if ak != cI {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto ax
	}
	j = e
m:
	am = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	U = 7
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = 25
	ao = 31
	ap = 2
	V = Fn8094(m, b+64, U, cY+cZ+c0+c1+23, bq<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bq)>>(uint(ap)%32))&U|(bp<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bp)>>(uint(ap)%32))&U)|(br<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(br)>>(uint(ap)%32))&U))
	a = m.M
	if V != 0 {
		goto ay
	}
	l = d
	n = j
	o = 0
	p = 74
	goto c
C:
	if 1073741823 < al {
		j = T
		goto m
	}
	bo = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		j = T
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = T
	goto m
aw:
	cJ = m.G24
	if ak != cJ {
		goto az
	}
	cK = m.G24
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = cM
D:
	if S == 0 {
		aq = d
		ar = e
		as = bj
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	T = S
	al = cU
	goto C
ax:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	T = e
	al = bn
	goto C
az:
	cN = m.G23
	if ak == cN {
		cO = m.G23
		cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
		cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = cQ
		goto D
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[162])))
	cT = m.Env.PyObject_Format(m, e, cS)
	a = m.M
	S = cT
	goto D
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		x = V
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		x = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = V
	goto f
}
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bD, c, bE, I, J, S, K, bF, bG, i, C, bH, bI, bJ, D int32
	var T, b, U, V, bK, bL, E, W, X, F, bM, bN, bO, Y, Z, aa int32
	var ab, bP, ac, bQ, ad, bR, bS, e, bT, ae, bU, af, bV, bW, j, ag int32
	var ah, ai, bX, L, bY, v, aj, ak, bZ, b0, b1, al, l, am, an, ao int32
	var ap, b2, aq, b3, ar, b4, b5, f, b6, as, b7, at, b8, b9, k, au int32
	var av, aw, ca, N, cb, w, ax, ay, cc, cd, ce, az, n, aA, aB, aC int32
	var aD, aE, aF, aG, aH, cf, cg, G, aI, aJ, aK, aL, ch, aM, ci, aN int32
	var cj, ck, g, aO, cl, O, cm, x, aP, aQ, cn, co, cp, aR, o, aS int32
	var aT, aU, aV, cq, aW, cr, aX, cs, ct, cu, cv, aY, cw, aZ, cx, a0 int32
	var cy, cz, h, a1, a2, cA, P, cB, y, a3, a4, cC, cD, cE, a5, p int32
	var a6, a7, a8, a9, cF, ba, cG, bb, cH, cI, q, bc, bd, cJ, cK, be int32
	var cL, bf, cM, cN, cO, cP, bg, bh, bi, cQ, cR, H, bj, bk, bl, bm int32
	var bn, bo, bp, bq, r, s, br, bs, bt, z, A, bu, bv, bw, bx, d int32
	var by, Q, bz, t, u, bA, bB, bC, B int32
	var cS int64
	_, _ = bJ, bO
	R = 0
	bD = m.G0
	c = bD - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	bE = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cS
	if l3 == R {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 48936
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 104795
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, F+104387, c)
	a = m.M
b:
	bC = m.G1
	Fn8287(m, bC+48906, 537, bC+1665)
	a = m.M
	B = 0
c:
	m.G0 = c + 64
	return B
d:
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		B = t
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	B = t
	goto c
a:
	by = m.G1
	Fn8287(m, by+48906, d, by+1665)
	a = m.M
	Q = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bz == Q {
		B = Q
		goto c
	}
	t = Q
	u = bz
	goto d
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	bP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[168])))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ad == 0 {
		goto R
	}
	bR = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	e = bR
S:
	if e != 0 {
		goto T
	}
	d = 545
	goto a
U:
	if i == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
V:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	E = m.Env.PyObject_VectorcallMethod(m, bL, c+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if E != 0 {
		goto Q
	}
	d = 544
	goto a
i:
	if l2 != 1 {
		goto P
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	b = D
	goto f
j:
	K = 0
	bF = m.G1
	bG = Fn8405(m, l3, l1+l2<<2, c+56, K, c+52, l2, I, bF+48936, K)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bG < K {
		goto U
	}
	if l2 != 0 {
		b = i
		goto f
	}
	if i != 0 {
		b = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 48936
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 104795
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, C+104387, c+32)
	a = m.M
	goto b
O:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < S {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = S + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	goto j
R:
	bS = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	e = bS
	goto S
T:
	bT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[169])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if af == 0 {
		goto Y
	}
	bV = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	j = bV
Z:
	if j == 0 {
		bt = e
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ai = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[170])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[171])))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, L, bY)
	a = m.M
	if v == 0 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		l = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	l = v
o:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if j == l {
		goto r
	}
	b2 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[168])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if ar == 0 {
		goto ab
	}
	b4 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	f = b4
ac:
	if f != 0 {
		goto ad
	}
	d = 545
	goto a
Y:
	bW = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	j = bW
	goto Z
s:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bx
	goto a
g:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		d = A
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		d = A
		goto a
	}
	bw = z
	bx = A
	goto s
m:
	z = bt
	A = 545
	goto g
e:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		d = s
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		d = s
		goto a
	}
	bw = r
	bx = s
	goto s
t:
	r = j
	s = 545
	goto e
aa:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ae
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, ak, b0)
	a = m.M
	if b1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	al = Fn8290(m, L)
	a = m.M
	if al == 0 {
		goto t
	}
	l = al
	goto o
u:
	r = k
	s = 545
	goto e
v:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	t = bq
	u = b
	goto d
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 1
ag:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	G = m.Env.PyObject_VectorcallMethod(m, cg, c+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if G != 0 {
		goto ah
	}
	d = 550
	goto a
r:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF < 1073741824 {
		bp = aF
		goto v
	}
	t = aE
	u = b
	goto d
ab:
	b5 = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	f = b5
	goto ac
ad:
	b6 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[169])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if at == 0 {
		goto ai
	}
	b8 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	k = b8
aj:
	if k == 0 {
		bt = f
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aw = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[170])))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[173])))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, N, cb)
	a = m.M
	if w == 0 {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		n = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	n = w
y:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if k != n {
		goto af
	}
	goto r
ai:
	b9 = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	k = b9
	goto aj
ak:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto al
	}
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, ay, cd)
	a = m.M
	if ce == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	az = Fn8290(m, N)
	a = m.M
	if az == 0 {
		goto u
	}
	n = az
	goto y
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	ch = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[174])))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aN == 0 {
		goto am
	}
	cj = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	g = cj
an:
	if g != 0 {
		goto ao
	}
	d = 551
	goto a
am:
	ck = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	g = ck
	goto an
ao:
	aO = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[170])))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, O, cm)
	a = m.M
	if x == 0 {
		goto ap
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		o = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	o = x
C:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if g != o {
		goto F
	}
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[174])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aX == 0 {
		goto aq
	}
	cs = m.G12
	ct = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, b, aW, cs)
	a = m.M
	aY = ct
ar:
	if 0 <= aY {
		goto F
	}
	d = 552
	goto a
ap:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto G
	}
	cn = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aQ, co)
	a = m.M
	if cp != 0 {
		goto as
	}
	z = g
	A = 551
	goto g
G:
	aR = Fn8290(m, O)
	a = m.M
	if aR != 0 {
		o = aR
		goto C
	}
	z = g
	A = 551
	goto g
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
F:
	cw = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[176])))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a0 == 0 {
		goto at
	}
	cy = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	h = cy
au:
	a1 = 553
	if h == 0 {
		d = a1
		goto a
	}
	a2 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[170])))
	P = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[175])))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cA, P, cB)
	a = m.M
	if y == 0 {
		goto av
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		p = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
	p = y
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if h != p {
		goto h
	}
	cF = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[177])))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bb == 0 {
		goto aw
	}
	cH = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	q = cH
ax:
	if q == 0 {
		d = a1
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	cJ = m.G5
	if q != cJ {
		goto h
	}
	cK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[176])))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if bf == 0 {
		goto ay
	}
	cM = m.G5
	cN = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, b, be, cM)
	a = m.M
	bg = cN
az:
	if 0 <= bg {
		goto h
	}
	d = 554
	goto a
aq:
	cu = m.G12
	cv = m.Env.PyObject_SetAttr(m, b, aW, cu)
	a = m.M
	aY = cv
	goto ar
at:
	cz = m.Env.PyObject_GetAttr(m, b, aZ)
	a = m.M
	h = cz
	goto au
av:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto L
	}
	cC = m.G17
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a4, cD)
	a = m.M
	if cE != 0 {
		goto aA
	}
	r = h
	s = 553
	goto e
L:
	a5 = Fn8290(m, P)
	a = m.M
	if a5 != 0 {
		p = a5
		goto H
	}
	r = h
	s = 553
	goto e
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
h:
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 1
aB:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	H = m.Env.PyObject_VectorcallMethod(m, cR, c+56, int32(-2147483647), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if H != 0 {
		goto aC
	}
	d = 555
	goto a
aw:
	cI = m.Env.PyObject_GetAttr(m, b, ba)
	a = m.M
	q = cI
	goto ax
ay:
	cO = m.G5
	cP = m.Env.PyObject_SetAttr(m, b, be, cO)
	a = m.M
	bg = cP
	goto az
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= bo {
		t = bn
		u = b
		goto d
	}
	bp = bo
	goto v
}
func Fn8871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bH, b, bI, V, W, ai, X, bJ, bK, t, E, bL, bM, bN, F int32
	var aj, g, Y, i, G, bO, bP, bQ, ak, al, am, bR, an, bS, ao, bT int32
	var bU, c, H, I, bV, ap, bW, bX, bY, aq, bZ, b0, ar, b1, as, at int32
	var au, av, u, aw, ax, b2, b3, Z, aa, ay, az, b4, J, K, z, ab int32
	var ac, y, aA, aB, aC, aD, L, e, f, b5, d, aE, aF, aG, p, aH int32
	var aI, aJ, b6, N, b7, A, aK, aL, b8, b9, ca, cb, cc, cd, aM, ce int32
	var cf, cg, ch, ci, aN, aO, aP, aQ, aR, aS, v, q, aT, aU, aV, cj int32
	var aW, ck, aX, cl, cm, w, aY, aZ, a0, a1, cn, a2, co, a3, cp, cq int32
	var j, a4, a5, a6, a7, cr, cs, ct, cu, k, a8, a9, cv, ba, cw, bb int32
	var cx, cy, n, bc, bd, cz, be, cA, bf, cB, cC, h, bg, bh, cD, cE int32
	var cF, cG, bi, bj, bk, bl, bm, o, bn, bo, cH, ad, cI, cJ, bp, bq int32
	var l, ae, af, ag, O, P, Q, br, bs, x, R, bt, bu, r, s, bv int32
	var bw, bx, by, S, bz, bA, T, bB, bC, B, bD, C, U, bE, bF, bG int32
	var D int32
	var cK int64
	_, _, _, _, _ = bN, bQ, bY, cd, ci
	ah = 0
	bH = m.G0
	b = bH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	bI = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	if l3 == ah {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 79860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 104795
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+104387, b+32)
	a = m.M
b:
	bG = m.G1
	Fn8637(m, bG+79789, 934, bG+2181)
	a = m.M
	D = 0
d:
	m.G0 = b + 112
	return D
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		D = C
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		D = C
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		D = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = C
	goto d
c:
	bD = m.G1
	Fn8637(m, bD+79789, B, bD+2181)
	a = m.M
	C = Y
	goto s
M:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	bR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[180])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ao == am {
		goto N
	}
	bT = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	c = bT
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	H = 0
	I = 937
	if c == H {
		r = H
		s = I
		goto e
	}
	bV = m.G5
	if c != bV {
		goto P
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 14935
	bW = m.G4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, ap+104551, b)
	a = m.M
	r = H
	s = I
e:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if r == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		B = s
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		B = s
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	if bC != 0 {
		B = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	B = s
	goto c
Q:
	if t == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	i = m.Env.PyList_New(m, Y)
	a = m.M
	if i != 0 {
		goto M
	}
	B = 935
	goto c
q:
	if l2 != 1 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	g = F
	goto i
r:
	X = 0
	bJ = m.G1
	bK = Fn8768(m, l3, l1+l2<<2, b+88, X, b+96, l2, V, bJ+79860, X)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK < X {
		goto Q
	}
	if l2 != 0 {
		g = t
		goto i
	}
	if t != 0 {
		g = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E + 79860
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E + 104795
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+104387, b+64)
	a = m.M
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	goto r
N:
	bU = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	c = bU
	goto O
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G10
	b0 = m.G1
	if aq == bZ {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[181])))
	b1 = m.G38
	if aq != b1 {
		goto U
	}
T:
	as = m.Env.PyDict_Size(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at <= 1073741823 {
		goto V
	}
	z = c
	ab = 1
	ac = as
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	if z == 0 {
		r = H
		s = I
		goto e
	}
	y = z
	aA = ab
	aB = ac
W:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	e = L
	f = L
j:
	b5 = Fn8780(m, y, aB, b+108, b+100, b+104, aA)
	a = m.M
	switch b5 + 1 {
	case 0:
		ae = e
		af = f
		ag = 937
		goto X
	case 1:
		goto Y
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == aG {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aJ = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[182])))
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[183])))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b6, N, b7)
	a = m.M
	if A == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	v = A
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	q = 938
	aT = m.Env.PySequence_Contains(m, v, d)
	a = m.M
	if aT < 0 {
		l = q
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aT != 0 {
		e = d
		f = p
		goto j
	}
	cj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[184])))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aX == 0 {
		goto aa
	}
	cl = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	w = cl
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	if w == 0 {
		l = q
		goto a
	}
	aY = m.Env.PySequence_Contains(m, w, d)
	a = m.M
	if aY < 0 {
		l = q
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	if aY == a1 {
		goto ac
	}
	cn = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[184])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a3 == 0 {
		goto ad
	}
	cp = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	j = cp
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		l = q
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if a7 == 0 {
		goto z
	}
	cr = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, d)
	a = m.M
	k = cr
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	if k == 0 {
		l = q
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[185])))
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bb == 0 {
		goto af
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, k, ba)
	a = m.M
	n = cx
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == 0 {
		l = q
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[186])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bf == 0 {
		goto ah
	}
	cB = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	h = cB
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	if h == 0 {
		l = q
		goto a
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cD = m.G12
	if h == cD {
		goto E
	}
	cE = m.G11
	if h == cE {
		goto E
	}
	cF = m.G5
	if h != cF {
		goto aj
	}
E:
	cG = m.G12
	bj = base.B2i32(h == cG)
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	if bj == bm {
		e = d
		f = p
		goto j
	}
ac:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	if o != 0 {
		goto al
	}
	l = 936
a:
	ae = d
	af = p
	ag = l
X:
	if ae == 0 {
		x = af
		R = ag
		goto m
	}
	O = ae
	P = af
	Q = ag
am:
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		x = P
		R = Q
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		x = P
		R = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = P
	R = Q
m:
	if x == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	r = y
	s = R
	goto e
G:
	y = u
	aA = av
	aB = 0
	goto W
U:
	if ar == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	av = 0
	u = m.Env.PyObject_VectorcallMethod(m, ar, b+88, int32(-2147483647), av)
	a = m.M
	if u != 0 {
		goto ao
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	r = aw
	s = I
	goto e
V:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at + au
	z = c
	ab = au
	ac = as
	goto u
f:
	z = J
	ab = 0
	ac = K
	goto u
an:
	b4 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	J = b4
	K = 0
	goto f
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b2 = m.G32
	if ax == b2 {
		goto G
	}
	b3 = m.G37
	if ax == b3 {
		goto G
	}
	Z = m.Env.PyObject_GetIter(m, u)
	a = m.M
	aa = 0
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		J = Z
		K = aa
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		J = Z
		K = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	J = Z
	K = aa
	goto f
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto H
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if e == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	C = i
	goto s
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ap
	}
	b8 = m.G17
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aL, b9)
	a = m.M
	if ca == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[187])))
	cd = m.Env.PyObject_GetOptionalAttr(m, cc, N, b+88)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		v = aM
		goto w
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	cf = m.G1
	cg = m.G14
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, cf+56908, b+16)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = 938
	goto a
aa:
	cm = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	w = cm
	goto ab
ad:
	cq = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	j = cq
	goto ae
z:
	if a5 == 0 {
		goto aq
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if cs != 0 {
		ct = Fn8826(m, j, d)
		a = m.M
		k = ct
		goto A
	}
aq:
	cu = Fn8827(m, j, d)
	a = m.M
	k = cu
	goto A
af:
	cy = m.Env.PyObject_GetAttr(m, k, ba)
	a = m.M
	n = cy
	goto ag
ah:
	cC = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	h = cC
	goto ai
aj:
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bi < 0 {
		l = q
		goto a
	}
	bj = bi
	goto ak
al:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
as:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = p
	cH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cH <= ad {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad + 1
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(cI+ad<<2))) = o
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = d
	f = p
	goto j
at:
	cJ = m.Env.PyList_Append(m, i, o)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if cJ == 0 {
		goto au
	}
	O = d
	P = p
	Q = 935
	goto am
}
