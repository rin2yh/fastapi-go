//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p87"
	"unsafe"
)

func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, b, ay, b1, H, az, aa, aA, ab, aB, ac, b2, b3, ad, aC, ae int32
	var aD, I, b4, b5, b6, af, b7, b8, aE, ag, ah, aF, b9, aG, aH, ai int32
	var l, n, ca, cb, cc, cd, aI, c, aJ, aj, aK, ce, cf, h, aL, aM int32
	var aN, cg, ak, ch, u, aO, aP, ci, cj, ck, aQ, i, aR, al, o, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, cl, am, a0, cm, cn, a1, a2, co, cp int32
	var f, a3, a4, a5, cq, an, cr, v, a6, a7, cs, ct, cu, a8, j, a9 int32
	var d, ba, bb, bc, cv, cw, p, ao, bd, be, bf, cx, cy, cz, cA, cB int32
	var cC, cD, cE, bg, bh, cF, q, k, bi, bj, bk, bl, bm, bn, bo, bp int32
	var cG, ap, bq, cH, cI, cJ, cK, br, bs, g, bt, bu, bv, r, s, bw int32
	var bx, by, J, aq, ar, bz, bA, bB, bC, w, x, y, z, K, as, at int32
	var au, av, bD, bE, L, N, O, P, bF, bG, A, B, C, Q, R, S int32
	var bH, bI, D, T, bJ, U, aw, E, t, bK, bL, bM, bN, ax, bO, e int32
	var V, bP, bQ, W, bR, bS, F, X, cL, cM, cN, Y, bT, bU, Z, bV int32
	var bW, bX, G int32
	var cO, cP, cQ, bY, bZ int64
	var cR float64
	_, _ = b6, cN
	b0 = m.G0
	b = b0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	cO = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	if l3 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto n
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto o
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 30475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 30434
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, I+123345, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bX = m.G1
	Fn388(m, bX+30464, 470, bX+2422)
	a = m.M
	G = 0
f:
	m.G0 = b + 80
	return G
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 30475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 30434
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, X+123345, b+32)
	a = m.M
	goto d
O:
	F = l + 2
	goto b
P:
	F = l + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483647), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h != 0 {
		goto R
	}
	ax = 478
q:
	bO = m.G1
	Fn388(m, bO+30464, ax, bO+2422)
	a = m.M
	e = 0
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		G = e
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		G = e
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		G = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = e
	goto f
r:
	aE = (2 - l2) & 3
	if aE == 0 {
		ai = l2
		goto S
	}
	ag = l2
	ah = b + 72 + l2<<2
	aF = aE
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if b9 == 0 {
		F = ag
		goto b
	}
	aG = ag + 1
	aH = aF + -1
	if aH != 0 {
		ag = aG
		ah = ah + 4
		aF = aH
		goto T
	}
	ai = aG
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = ai
	n = b + 72 + ai<<2
U:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if ca == 0 {
		F = l
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cb != 0 {
		goto V
	}
	F = l + 1
	goto b
L:
	af = 0
	b7 = m.G1
	b8 = Fn524(m, l3, az, b+56, af, b+72, l2, H, b7+30475, af)
	a = m.M
	if b8 < af {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto g
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = 0
	b2 = m.G1
	b3 = Fn524(m, l3, az, b+56, ac, b+72, l2, H, b2+30475, ac)
	a = m.M
	if b3 < ac {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto o
V:
	cc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cc == 0 {
		goto O
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cd == 0 {
		goto P
	}
	aI = l + 4
	if aI != 2 {
		l = aI
		n = n + 16
		goto U
	}
	goto g
R:
	aN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	ch = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ak, ch)
	a = m.M
	if u == 0 {
		goto aa
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		i = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	i = u
s:
	aR = 478
	al = 0
	o = Fn572(m, aj, i, al)
	a = m.M
	if o == al {
		w = h
		x = i
		y = al
		z = aR
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aU = 0
	aV = Fn573(m, h, o)
	a = m.M
	if aU <= aV {
		goto ab
	}
	w = h
	x = aU
	y = o
	z = aR
h:
	K = w
	as = 0
	at = x
	au = y
	av = z
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if at == 0 {
		A = as
		B = au
		C = av
		goto k
	}
	L = as
	N = at
	O = au
	P = av
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		A = L
		B = O
		C = P
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		A = L
		B = O
		C = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = L
	B = O
	C = P
k:
	if B == 0 {
		D = A
		T = C
		goto l
	}
	Q = A
	R = B
	S = C
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		D = Q
		T = S
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		D = Q
		T = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = Q
	T = S
l:
	bJ = m.G1
	Fn388(m, bJ+30464, T, bJ+2422)
	a = m.M
	U = 0
	if D == U {
		e = U
		goto a
	}
	aw = U
	E = D
	t = U
v:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if t == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	e = aw
	goto a
x:
	bC = 0
	w = h
	x = bC
	y = bC
	z = 478
	goto h
aa:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto af
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aP, cj)
	a = m.M
	if ck == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aQ = Fn410(m, ak)
	a = m.M
	if aQ == 0 {
		goto x
	}
	i = aQ
	goto s
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aV == 0 {
		goto ag
	}
	cl = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5])))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		e = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a0 + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[5])))
	e = cn
	goto a
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
ah:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, cp, b+56, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f == 0 {
		ax = 486
		goto q
	}
	a5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[6])))
	cr = *(*int32)(unsafe.Add(a, uint32(an)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cq, an, cr)
	a = m.M
	if v == 0 {
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		j = v
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
	j = v
B:
	a9 = 486
	d = Fn572(m, aj, j, 0)
	a = m.M
	if d != 0 {
		goto aj
	}
	w = j
	x = 0
	y = f
	z = a9
	goto h
C:
	Q = 0
	R = f
	S = 486
	goto ae
ai:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ak
	}
	cs = m.G11
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, a7, ct)
	a = m.M
	if cu == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a8 = Fn410(m, an)
	a = m.M
	if a8 == 0 {
		goto C
	}
	j = a8
	goto B
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = m.G36
	cw = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[7])))
	if bc != cv {
		goto al
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao&1 == 0 {
		goto am
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		k = p
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bd + 1
	k = p
E:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bk = 0
	bl = Fn574(m, f, k)
	a = m.M
	if bl < bk {
		w = k
		x = bk
		y = f
		z = a9
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if bl == 0 {
		goto an
	}
	cG = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[8])))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		e = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq + 1
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[8])))
	e = cI
	goto a
c:
	if q != 0 {
		k = q
		goto E
	}
	L = 0
	N = d
	O = f
	P = 486
	goto ad
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if be != 0 {
		goto ap
	}
	bh = bg
aq:
	cF = m.Env.PyLong_FromLong(m, bh+1)
	a = m.M
	q = cF
	goto c
al:
	cC = m.G35
	if bc != cC {
		goto ar
	}
	cR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cD = m.Env.PyFloat_FromDouble(m, base.F64_add(cR, float64(1)))
	a = m.M
	q = cD
	goto c
am:
	be = ao & 2
	bf = int32(uint32(ao) >> 3)
	if bf == 1 {
		goto ao
	}
	if bf != 2 {
		goto as
	}
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bY = cP<<30 | cQ
	if be != 0 {
		goto at
	}
	bZ = bY
au:
	cx = m.Env.PyLong_FromLongLong(m, bZ+1)
	a = m.M
	q = cx
	goto c
as:
	cy = m.G36
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, p, d)
	a = m.M
	q = cB
	goto c
at:
	bZ = 0 - bY
	goto au
ar:
	cE = m.Env.PyNumber_Add(m, p, d)
	a = m.M
	q = cE
	goto c
ap:
	bh = 0 - bg
	goto aq
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = m.G17
	if cJ != cK {
		goto av
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		g = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	g = c
I:
	bt = 500
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bu != -1 {
		goto aw
	}
	aq = 0
	ar = bt
J:
	bz = m.G1
	Fn388(m, bz+30464, ar, bz+2422)
	a = m.M
	aw = 0
	E = g
	t = aq
	goto v
av:
	bs = m.Env.PyObject_Str(m, c)
	a = m.M
	if bs != 0 {
		g = bs
		goto I
	}
	ax = 499
	goto q
ax:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = s
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = g
	aw = J
	E = g
	t = s
	goto v
aw:
	bv = 0
	r = m.Env.PyLong_FromSsize_t(m, bu)
	a = m.M
	if r == bv {
		aq = bv
		ar = bt
		goto J
	}
	s = Fn575(m, r, aj)
	a = m.M
	if s == 0 {
		bw = 0
		K = r
		as = g
		at = bw
		au = bw
		av = 500
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	J = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if J != 0 {
		goto ax
	}
	aq = s
	ar = 501
	goto J
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, bH, b, E, bI, bJ, ac, bK, bL, bM, ad, bN, F, bO, q, ae int32
	var af, bP, bQ, bR, ag, j, bS, bT, G, H, ah, ai, aj, ak, o, r int32
	var al, am, an, ao, ap, aq, ar, as, at, bU, I, bV, s, au, av, bW int32
	var bX, bY, aw, f, c, ax, bZ, e, z, b0, b1, b2, ay, b3, az, aA int32
	var b4, b5, b6, b7, aB, aC, b8, aD, aE, b9, aF, ca, aG, cb, aH, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, J, cm, aI, aJ, cn, aK, aL int32
	var co, cp, cq, aM, cr, aN, aO, cs, ct, aP, cu, cv, cw, aQ, aR, cx int32
	var aS, cy, aT, cz, aU, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, i int32
	var K, d, g, cK, L, aV, cL, t, N, aW, O, aX, aY, aZ, a0, u int32
	var a1, P, Q, R, cM, cN, S, a2, cO, cP, cQ, cR, T, cS, cT, v int32
	var a3, A, w, a4, a5, U, a6, cU, a7, a8, B, V, a9, k, cV, cW int32
	var W, X, ba, bb, bc, bd, be, p, bf, x, y, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, Y, bq, br, bs, bt, cX, C, bu, bv, bw, l int32
	var n, bx, by, bz, bA, D, bB, bC, h, cY, bD, cZ, bE int32
	var c0, c1, bF, Z, c2, bG, aa, c3 float64
	_, _ = ck, cI
	ab = 0
	bH = m.G0
	b = bH - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bI {
	case 0:
		goto N
	case 1:
		goto O
	default:
		bE = ab
	}
P:
	m.G0 = b + 48
	return bE
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = cZ
	goto P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2035(m, l0)
	a = m.M
	goto w
a:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == 0 {
		goto d
	}
	bD = m.G1
	Fn2140(m)
	a = m.M
	Fn2018(m, bD+55771, h, bD+2191)
	a = m.M
	goto d
e:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if l == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	D = 125
	if n == 0 {
		h = D
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		h = D
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = D
	goto a
c:
	bw = 0
	l = bw
	n = bw
	goto e
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto w
f:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		goto d
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = bt + 1
	goto d
y:
	g = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	if g != 0 {
		goto R
	}
	l = d
	n = 0
	goto e
g:
	d = c
	goto y
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	goto g
n:
	h = 125
	goto a
o:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bT = m.G43
	if bS == bT {
		goto S
	}
	o = 0
	r = j
	al = b + 40
	am = -2147483648
T:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	ao = Fn2021(m, r, al, am)
	a = m.M
	if o == an {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if ao != 0 {
		goto U
	}
	h = 124
	goto a
O:
	if l2 != 0 {
		goto f
	}
	goto n
N:
	bJ = m.G5
	if l2 == bJ {
		goto V
	}
	ac = 114
	if l2 == 0 {
		h = ac
		goto a
	}
	bK = m.G1
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+78268)
	a = m.M
	h = ac
	goto a
V:
	ad = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bN, F, bO)
	a = m.M
	if q == 0 {
		goto W
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		j = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	j = q
	goto o
W:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto A
	}
	bP = m.G11
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, af, bQ)
	a = m.M
	if bR != 0 {
		goto X
	}
	h = 124
	goto a
A:
	ag = Fn2025(m, F)
	a = m.M
	if ag != 0 {
		j = ag
		goto o
	}
	h = 124
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
S:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	o = H
	r = G
	al = b + 36
	am = 1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ao
	at = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bU, I, bV)
	a = m.M
	if s == 0 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
C:
	c = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G35
	e = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ax != bZ {
		goto ab
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G35
	if z != b0 {
		goto ac
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_sub(c0, c1))
	a = m.M
	i = b1
b:
	if i == 0 {
		goto c
	}
	d = i
	goto y
aa:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ad
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, av, bX)
	a = m.M
	if bY == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aw = Fn2025(m, I)
	a = m.M
	if aw == 0 {
		goto n
	}
	f = aw
	goto C
ab:
	cl = m.G36
	if ax != cl {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = m.G36
	if J != cm {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aI) {
		goto ag
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aJ) {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = cn * (1 - aJ&3)
	if aK != 0 {
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aL {
		goto g
	}
	K = aL
	goto m
ac:
	b2 = m.G36
	if z != b2 {
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ay) {
		goto aj
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = b3 * (1 - ay&3)
	if az != 0 {
		goto ak
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA < 1073741824 {
		K = aA
		goto m
	}
	goto g
ai:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if b6&1 == 0 {
		goto q
	}
	b7 = m.G35
	aB = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	if aB == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if aC == 0 {
		goto q
	}
	b8 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	i = b8
	goto b
r:
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(c2, Z))
	a = m.M
	i = b5
	goto b
ak:
	Z = base.F64_convert_i32_s(az)
	goto r
aj:
	bF = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(bF, float64(-1)) != 0 {
		Z = bF
		goto r
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		Z = float64(-1)
		goto r
	}
	goto c
q:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if aD == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE == 0 {
		goto h
	}
	b9 = m.G41
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if b9 != aF {
		i = aF
		goto b
	}
	ca = m.G41
	aG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aG {
		goto h
	}
	cb = m.G41
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aH
	if aH != 0 {
		goto h
	}
	cc = m.G41
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 45
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+123706, b)
	a = m.M
	goto c
ae:
	cJ = m.Env.PyNumber_Subtract(m, c, e)
	a = m.M
	i = cJ
	goto b
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if aQ == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto i
	}
	cx = m.G41
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if cx != aS {
		i = aS
		goto b
	}
	cy = m.G41
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aT {
		goto i
	}
	cz = m.G41
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = aU
	if aU != 0 {
		goto i
	}
	cA = m.G41
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 45
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, cF+123706, b+16)
	a = m.M
	goto c
af:
	ct = m.G35
	if J != ct {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aP) {
		goto al
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = base.F64_convert_i32_s(cu * (1 - aP&3))
E:
	c3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cw = m.Env.PyFloat_FromDouble(m, base.F64_sub(aa, c3))
	a = m.M
	i = cw
	goto b
D:
	cr = m.G36
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+48))
	if aN == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO == 0 {
		goto s
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	i = cs
	goto b
ag:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cq&1 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM < 1073741824 {
		K = aM
		goto m
	}
	goto g
ah:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = m.Env.PyLong_FromSsize_t(m, co*(1-aI&3)-aK)
	a = m.M
	i = cp
	goto b
al:
	bG = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bG, float64(-1)) != 0 {
		aa = bG
		goto E
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto c
	}
	aa = float64(-1)
	goto E
R:
	cK = m.G5
	if g == cK {
		goto F
	}
	L = 0
	if g == d {
		w = L
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G36
	if aV != cL {
		goto am
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != N {
		goto an
	}
	u = int32(uint32(t) >> 3)
ao:
	if u == 0 {
		w = L
		goto j
	}
	if u == 1 {
		goto ap
	}
	a1 = u<<2 + 8
	P = g + a1
	Q = d + a1
	R = u
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = cM - cN
	if uint32(R) < 2 {
		v = S
		goto G
	}
	a2 = -4
	if S == 0 {
		P = P + a2
		Q = Q + a2
		R = R + -1
		goto aq
	}
	v = S
G:
	if v == 0 {
		w = L
		goto j
	}
	if t&2 != 0 {
		goto ar
	}
	a3 = v
as:
	A = a3
t:
	w = base.B2i32(0 < A)
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if w == 0 {
		goto at
	}
	U = 0
	a6 = m.Env.PyLong_FromLong(m, U)
	a = m.M
	if a6 == U {
		l = d
		n = U
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	B = a6
	V = cU
au:
	if 1073741823 < V {
		k = B
		goto u
	}
	a9 = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		k = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = B
u:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G43
	if cV == cW {
		goto av
	}
	be = b + 40
	p = 0
	bf = -2147483647
	x = f
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	y = Fn2021(m, x, be, bf)
	a = m.M
	if p == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bm = 125
	if y == 0 {
		h = bm
		goto a
	}
	bn = Fn2139(m, l0, y, b+44)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if bn == 1 {
		goto Q
	}
	if bn != 0 {
		h = bm
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = cS - cT
	goto G
L:
	if T < 0 {
		l = d
		n = g
		goto e
	}
	w = T
	goto j
F:
	cQ = m.Env.PyObject_RichCompare(m, g, d, int32(4))
	a = m.M
	cR = Fn2015(m, cQ)
	a = m.M
	T = cR
	goto L
am:
	cO = m.G35
	if aV != cO {
		goto F
	}
	cP = Fn2146(m, g, d)
	a = m.M
	T = cP
	goto L
an:
	aW = 3
	O = t & aW
	aX = N & aW
	if !(uint32(O) <= uint32(aX)) {
		A = -1
		goto t
	}
	if !(uint32(aX) <= uint32(O)) {
		A = 1
		goto t
	}
	aY = 3
	aZ = int32(uint32(t) >> (uint(aY) % 32))
	a0 = (aZ - int32(uint32(N)>>(uint(aY)%32))) * (1 - O)
	if a0 != 0 {
		A = a0
		goto t
	}
	u = aZ
	goto ao
ar:
	a3 = 0 - v
	goto as
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(a7 <= 1073741823) {
		k = d
		goto u
	}
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	B = d
	V = a8
	goto au
av:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	be = b + 36
	p = X
	bf = 2
	x = W
	goto aw
}
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, br, b, bs, N, O, U, bt, bu, v, G, bv, bw, bx, H, V int32
	var c, by, W, bz, X, bA, I, bB, bC, bD, Y, Z, bE, g, aa, ab int32
	var ac, bF, bG, i, ad, P, ae, af, ag, bH, bI, bJ, bK, ah, ai, aj int32
	var ak, al, bL, Q, bM, z, am, an, bN, bO, bP, ao, bQ, ap, bR, aq int32
	var bS, bT, h, bU, bV, bW, bX, ar, as, at, au, av, bY, R, bZ, A int32
	var aw, ax, b0, b1, b2, ay, b3, az, b4, aA, b5, b6, w, aB, aC, b7 int32
	var aD, b8, J, b9, j, aE, aF, ca, cb, cc, aG, aH, aI, cd, ce, cf int32
	var aJ, k, cg, aK, ch, aL, ci, cj, l, aM, aN, ck, aO, cl, aP, cm int32
	var cn, B, aQ, aR, n, co, aS, cp, aT, cq, cr, o, aU, aV, cs, aW int32
	var ct, aX, cu, cv, C, aY, aZ, p, cw, a0, cx, a1, cy, cz, q, a2 int32
	var a3, cA, a4, cB, a5, cC, cD, D, a6, a7, r, cE, a8, cF, a9, cG int32
	var cH, s, ba, bb, cI, bc, cJ, bd, cK, cL, E, x, y, be, bf, bg int32
	var bh, K, L, t, u, bi, bj, bk, bl, d, bm, S, bn, e, f, bo int32
	var bp, bq, F int32
	var cM int64
	_, _ = bx, bD
	T = 0
	br = m.G0
	b = br - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	bs = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	if l3 == T {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 20298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 123923
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+123345, b)
	a = m.M
c:
	bq = m.G1
	Fn3107(m, bq+20270, 161, bq+1930)
	a = m.M
	F = 0
e:
	m.G0 = b + 64
	return F
l:
	aa = 174
	if g == 0 {
		d = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
F:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	i = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	P = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		af = P
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae
G:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if i == 0 {
		d = aa
		goto a
	}
	bH = m.G31
	if i == bH {
		goto m
	}
	bI = m.G30
	if i == bI {
		goto m
	}
	bJ = m.G5
	if i != bJ {
		goto H
	}
m:
	bK = m.G31
	ai = base.B2i32(i == bK)
I:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ai != 0 {
		goto J
	}
	al = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[15])))
	Q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bL, Q, bM)
	a = m.M
	if z == 0 {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		r = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
	r = z
o:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[17])))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto L
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, r, a8)
	a = m.M
	s = cG
M:
	if s != 0 {
		goto N
	}
	t = r
	u = 175
d:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		d = u
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		d = u
		goto a
	}
	bk = t
	bl = u
O:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	d = bl
a:
	bm = m.G1
	Fn3107(m, bm+20270, d, bm+1930)
	a = m.M
	S = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn == S {
		F = S
		goto e
	}
	e = bn
	f = S
b:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		F = f
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		F = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = f
	goto e
P:
	bE = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	g = bE
	goto l
Q:
	if v == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
i:
	by = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[13])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if X == 0 {
		goto P
	}
	bA = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	g = bA
	goto l
j:
	if l2 != 1 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	c = H
	goto i
k:
	bt = m.G1
	bu = Fn3208(m, l3, l1+l2<<2, b+56, b+52, l2, N, bt+20298)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto Q
	}
	if l2 != 0 {
		c = v
		goto i
	}
	if v != 0 {
		c = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 20298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 123923
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, G+123345, b+32)
	a = m.M
	goto c
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto k
H:
	ah = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto I
	}
	t = i
	u = 174
	goto d
f:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = c
	f = L
	goto b
T:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		e = c
		f = E
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		e = c
		f = E
		goto b
	}
	K = s
	L = E
	goto f
g:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		d = y
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		d = y
		goto a
	}
	bk = x
	bl = y
	goto O
J:
	bQ = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[18])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aq == 0 {
		goto U
	}
	bS = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	h = bS
V:
	if h != 0 {
		goto W
	}
	d = 176
	goto a
K:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, an, bO)
	a = m.M
	if bP != 0 {
		goto X
	}
	d = 175
	goto a
p:
	ao = Fn3110(m, Q)
	a = m.M
	if ao != 0 {
		r = ao
		goto o
	}
	d = 175
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
U:
	bT = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	h = bT
	goto V
W:
	bU = m.G31
	if h == bU {
		goto q
	}
	bV = m.G30
	if h == bV {
		goto q
	}
	bW = m.G5
	if h != bW {
		goto Y
	}
q:
	bX = m.G31
	as = base.B2i32(h == bX)
Z:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if as == 0 {
		goto aa
	}
	av = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[15])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[16])))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bY, R, bZ)
	a = m.M
	if A == 0 {
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		p = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aw + 1
	p = A
s:
	cw = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[17])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a1 == 0 {
		goto ac
	}
	cy = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, p, a0)
	a = m.M
	q = cy
ad:
	if q != 0 {
		goto ae
	}
	t = p
	u = 177
	goto d
Y:
	ar = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ar {
		as = ar
		goto Z
	}
	t = h
	u = 176
	goto d
aa:
	b3 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[19])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aA == 0 {
		goto af
	}
	b5 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	w = b5
ag:
	if w != 0 {
		goto ah
	}
	d = 178
	goto a
ab:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto t
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, ax, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	d = 177
	goto a
t:
	ay = Fn3110(m, R)
	a = m.M
	if ay != 0 {
		p = ay
		goto s
	}
	d = 177
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
af:
	b6 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	w = b6
	goto ag
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	b7 = m.G5
	aD = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b8, J, b9)
	a = m.M
	if w == b7 {
		goto aj
	}
	if j == 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		n = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
	n = j
v:
	co = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[17])))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aT == 0 {
		goto al
	}
	cq = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, aS)
	a = m.M
	o = cq
am:
	if o != 0 {
		goto an
	}
	t = n
	u = 179
	goto d
aj:
	if j == 0 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		k = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aH + 1
	k = j
w:
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[17])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto ap
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	l = ci
aq:
	if l != 0 {
		goto ar
	}
	t = k
	u = 181
	goto d
ak:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto x
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aF, cb)
	a = m.M
	if cc != 0 {
		goto as
	}
	d = 179
	goto a
x:
	aG = Fn3110(m, J)
	a = m.M
	if aG != 0 {
		n = aG
		goto v
	}
	d = 179
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ao:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto y
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aI, ce)
	a = m.M
	if cf != 0 {
		goto at
	}
	d = 181
	goto a
y:
	aJ = Fn3110(m, J)
	a = m.M
	if aJ != 0 {
		k = aJ
		goto w
	}
	d = 181
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ap:
	cj = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	l = cj
	goto aq
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	ck = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[20])))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aP == 0 {
		goto au
	}
	cm = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, aO)
	a = m.M
	B = cm
av:
	if B != 0 {
		goto aw
	}
	x = l
	y = 181
	goto g
au:
	cn = m.Env.PyObject_GetAttr(m, l, aO)
	a = m.M
	B = cn
	goto av
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		e = c
		f = B
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		e = c
		f = B
		goto b
	}
	K = l
	L = B
	goto f
al:
	cr = m.Env.PyObject_GetAttr(m, n, aS)
	a = m.M
	o = cr
	goto am
an:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[21])))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aX == 0 {
		goto ax
	}
	cu = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, aW)
	a = m.M
	C = cu
ay:
	if C != 0 {
		goto az
	}
	x = o
	y = 179
	goto g
ax:
	cv = m.Env.PyObject_GetAttr(m, o, aW)
	a = m.M
	C = cv
	goto ay
az:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		e = c
		f = C
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ == 0 {
		K = o
		L = C
		goto f
	}
	e = c
	f = C
	goto b
ac:
	cz = m.Env.PyObject_GetAttr(m, p, a0)
	a = m.M
	q = cz
	goto ad
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[22])))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a5 == 0 {
		goto aA
	}
	cC = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, q, a4)
	a = m.M
	D = cC
aB:
	if D != 0 {
		goto aC
	}
	x = q
	y = 177
	goto g
aA:
	cD = m.Env.PyObject_GetAttr(m, q, a4)
	a = m.M
	D = cD
	goto aB
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		e = c
		f = D
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 == 0 {
		K = q
		L = D
		goto f
	}
	e = c
	f = D
	goto b
L:
	cH = m.Env.PyObject_GetAttr(m, r, a8)
	a = m.M
	s = cH
	goto M
N:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	cI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[23])))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bd == 0 {
		goto aD
	}
	cK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, s, bc)
	a = m.M
	E = cK
aE:
	if E != 0 {
		goto T
	}
	x = s
	y = 175
	goto g
aD:
	cL = m.Env.PyObject_GetAttr(m, s, bc)
	a = m.M
	E = cL
	goto aE
}
func Fn3343(m *base.Module, l0 int32) int32 {
	a := m.M
	var bw, d, bx, ac, by, bz, bA, ad, ae, z, F, af, ag, ah, ai, aj int32
	var ak, G, bB, bC, bD, bE, H, al, I, am, bF, an, J, bG, ao, bH int32
	var ap, aq, ar, as, K, at, au, L, A, N, O, av, bI, aw, ax, B int32
	var bJ, C, bK, ay, az, aA, aB, P, aC, Q, bL, bM, bN, aD, bO, aE int32
	var v, aF, aG, aH, aI, bP, bQ, aJ, bR, bS, bT, bU, R, bV, bW, bX int32
	var bY, S, bZ, b0, aK, b1, b2, p, aL, b3, i, b4, aM, b5, T, b6 int32
	var k, aN, b7, aO, q, b8, b9, ca, aP, aQ, aR, aS, aT, cb, U, cc int32
	var l, aU, cd, aV, r, ce, cf, cg, aW, aX, aY, aZ, a0, ch, V, ci int32
	var n, a1, cj, a2, s, ck, cl, cm, a3, a4, a5, a6, W, cn, co, cp int32
	var o, a7, cq, a8, t, cr, cs, ct, a9, ba, bb, bc, e, bd, X, be int32
	var cu, cv, cw, bf, cx, cy, cz, D, cA, cB, cC, cD, j, cE, w, bg int32
	var cF, cG, cH, bh, bi, u, bj, cI, cJ, cK, bk, bl, Y, Z, f, g int32
	var h, bm, bn, x, y, bo, bp, bq, b, c, cL, br, cM, cN, aa, bs int32
	var E, cO, bt, bu, cP, cQ, cR, cS, cT, cU, bv, ab int32
	_, _ = bF, cE
	bw = m.G0
	d = bw - 256
	m.G0 = d
	bx = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
	if ac == 0 {
		goto u
	}
	if ac != l0 {
		goto v
	}
	ab = 0
g:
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
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24]))) = l0
	z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[25]))) = z
	F = 0
	if z != 0 {
		goto x
	}
	b = F
	c = 1
a:
	cL = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[24])))
	if br == 0 {
		goto y
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[25])))
	if b^1|base.B2i32(cN == 0) != 0 {
		E = br
		goto z
	}
	aa = m.G1
	Fn3350(m, aa+25984, c, aa+1627)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	if bs == 0 {
		goto b
	}
	E = bs
z:
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[24]))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[24])))
	if cU != 0 {
		goto A
	}
	bv = -1
B:
	ab = bv
	goto g
v:
	by = m.G1
	bz = m.G6
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+119691)
	a = m.M
	ab = -1
	goto g
x:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
C:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26]))) = ah
	if ah == 0 {
		b = F
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[27]))) = aj
	if aj == 0 {
		b = F
		c = 1
		goto a
	}
	ak = 0
	G = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[26])))
	bD = m.Env.PyObject_SetAttrString(m, bB, G+104650, bC)
	a = m.M
	if !(ak <= bD) {
		b = ak
		c = 1
		goto a
	}
	bE = m.G7
	H = *(*int32)(unsafe.Add(a, uint32(bE)))
	if H&-65536 == 51314688 {
		goto D
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(H) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(H)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I + 25989
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I + 61061
	am = d + 48
	bF = m.Env.PyOS_snprintf(m, am, int32(200), I+91543, d+al)
	a = m.M
	an = 1
	J = 0
	bG = m.Env.PyErr_WarnEx(m, J, am, an)
	a = m.M
	if bG < J {
		b = J
		c = an
		goto a
	}
D:
	ao = 0
	bH = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[28]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+123923, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	K = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+123923, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30]))) = au
	if au == K {
		b = K
		c = 1
		goto a
	}
	L = 0
	A = L
	N = L
	O = L
E:
	av = m.G1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(av+303984+A))))
	aw = bI & 63
	ax = 0
	B = m.Env.PyUnicode_DecodeUTF8(m, av+304112+N, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	if B == ax {
		C = B
		goto h
	}
	if uint32(O) < 5 {
		C = B
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = bJ
h:
	if C != 0 {
		goto F
	}
	b = 0
	c = 1
	goto a
G:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+304112+ay, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[31]))) = aB
	P = 0
	aC = 1
	if aB == P {
		b = P
		c = aC
		goto a
	}
	Q = 68
H:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL+925780+Q)))
	bN = m.Env.PyObject_Hash(m, bM)
	a = m.M
	if bN == -1 {
		b = P
		c = aC
		goto a
	}
	aD = Q + 4
	if aD != 196 {
		Q = aD
		goto H
	}
	bO = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	aE = 1
	v = m.Env.PyTuple_Pack(m, aE, d)
	a = m.M
	if v == 0 {
		goto I
	}
	aF = m.G1
	aG = Fn3344(m, 0, aF+701696, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[32]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		aJ = aG
		goto J
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	aJ = bQ
J:
	if aJ != 0 {
		goto i
	}
I:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto i
	}
	b = 1
	c = aE
	goto a
F:
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK+925780+A+68))) = C
	ay = N + aw
	az = O + 1
	if az != 31 {
		A = A + 4
		N = ay
		O = az
		goto E
	}
	goto G
i:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto d
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[33])))
	if bU == 0 {
		goto L
	}
	R = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[35])))
	bY = m.Env.PyObject_SetAttr(m, bV, bW, bX)
	a = m.M
	if bY < 0 {
		goto d
	}
L:
	S = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if S == 0 {
		goto d
	}
	bZ = m.G1
	b0 = m.Env.PyDict_GetItemString(m, S, bZ+25989)
	a = m.M
	if b0 != 0 {
		goto M
	}
	aK = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	b2 = m.Env.PyDict_SetItemString(m, S, aK+25989, b1)
	a = m.M
	if b2 < 0 {
		goto d
	}
M:
	p = m.G1
	aL = m.G9
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36]))) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37]))) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38]))) = p + 925968
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39]))) = p + 925944
	b3 = Fn3345(m)
	a = m.M
	if b3 < 0 {
		goto d
	}
	i = 1
	b4 = Fn3346(m)
	a = m.M
	if 0 <= b4 {
		goto N
	}
	b = i
	c = 1
	goto a
d:
	bq = 1
	b = bq
	c = bq
	goto a
N:
	aM = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b5
	T = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[41])))
	k = Fn3347(m, b6, d+48, T, T)
	a = m.M
	if k == 0 {
		b = i
		c = 3
		goto a
	}
	aN = 3
	b7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[40])))
	q = Fn3348(m, k, aO)
	a = m.M
	if q == 0 {
		f = k
		g = aN
		h = T
		goto c
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[25])))
	ca = m.Env.PyDict_SetItem(m, b9, aO, q)
	a = m.M
	if 0 <= ca {
		goto O
	}
	f = k
	g = aN
	h = q
c:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if h == 0 {
		b = i
		c = g
		goto a
	}
	x = g
	y = h
k:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		b = i
		c = x
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		b = i
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b = i
	c = x
	goto a
O:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aT = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cb
	U = 0
	cc = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[43])))
	l = Fn3347(m, cc, d+48, U, U)
	a = m.M
	if l == 0 {
		b = i
		c = 4
		goto a
	}
	aU = 4
	cd = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[42])))
	r = Fn3348(m, l, aV)
	a = m.M
	if r == 0 {
		f = l
		g = aU
		h = U
		goto c
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[25])))
	cg = m.Env.PyDict_SetItem(m, cf, aV, r)
	a = m.M
	if !(0 <= cg) {
		f = l
		g = aU
		h = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a0 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ch
	V = 0
	ci = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[45])))
	n = Fn3347(m, ci, d+48, V, V)
	a = m.M
	if n == 0 {
		b = i
		c = 5
		goto a
	}
	a1 = 5
	cj = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[44])))
	s = Fn3348(m, n, a2)
	a = m.M
	if s == 0 {
		f = n
		g = a1
		h = V
		goto c
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[25])))
	cm = m.Env.PyDict_SetItem(m, cl, a2, s)
	a = m.M
	if !(0 <= cm) {
		f = n
		g = a1
		h = s
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	W = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[48])))
	o = Fn3347(m, co, d+48, cp, 1)
	a = m.M
	if o == 0 {
		b = 1
		c = 7
		goto a
	}
	a7 = 7
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[46])))
	t = Fn3348(m, o, a8)
	a = m.M
	if t == 0 {
		Y = o
		Z = a7
		goto e
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	ct = m.Env.PyDict_SetItem(m, cs, a8, t)
	a = m.M
	if ct < 0 {
		f = o
		g = a7
		h = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto P
	}
	b = 1
	c = 10
	goto a
e:
	f = Y
	g = Z
	h = 0
	goto c
P:
	bd = 0
	X = 10
	be = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[49])))
	cv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	cw = m.Env.PyDict_SetItem(m, e, cu, cv)
	a = m.M
	if cw < bd {
		f = e
		g = X
		h = bd
		goto c
	}
	bf = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[50])))
	cy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[51])))
	cz = m.Env.PyDict_SetItem(m, e, cx, cy)
	a = m.M
	if cz < 0 {
		Y = e
		Z = X
		goto e
	}
	D = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	j = Fn3349(m, cA, cB, cC, cD)
	a = m.M
	if j == 0 {
		Y = e
		Z = X
		goto e
	}
	cE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = e
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	bg = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	cG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	cH = m.Env.PyDict_SetItem(m, cF, cG, j)
	a = m.M
	if !(0 <= cH) {
		x = 10
		y = j
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		goto d
	}
	bj = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[55])))
	cK = m.Env.PyDict_SetItem(m, cI, cJ, u)
	a = m.M
	if !(0 <= cK) {
		x = 1
		y = u
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
y:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto b
	}
	cQ = m.G1
	cR = m.G3
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+25984)
	a = m.M
	goto b
A:
	bv = 0
	goto B
}
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, O, by, P, Q, ad, R, ae, bz, bA, af, bB, ag, bC, ah int32
	var w, ai, bD, aj, bE, ak, x, bF, S, bG, T, al, U, am, bH, an int32
	var bI, bJ, bK, ao, bL, ap, bM, y, bN, bO, bP, d, n, c, bQ, bR int32
	var aq, bS, bT, ar, bU, bV, o, as, at, au, av, V, bW, bX, aw, ax int32
	var bY, bZ, ay, b0, b1, p, az, aA, aB, aC, b2, j, b3, aD, b4, b5 int32
	var aE, b6, b7, q, aF, aG, aH, aI, b8, aJ, b9, ca, cb, cc, aK, cd int32
	var r, W, aL, X, aM, aN, aO, aP, s, aQ, Y, Z, aa, ce, cf, ab int32
	var aR, cg, ac, ch, aS, f, ci, cj, ck, cl, cm, z, aT, aU, cn, co int32
	var cp, aV, cq, cr, aW, cs, ct, cu, cv, cw, aX, cx, cy, cz, cA, g int32
	var cB, cC, cD, cE, cF, A, aY, aZ, h, cG, cH, t, a0, B, i, a1 int32
	var cI, cJ, a2, cK, cL, u, a3, a4, a5, a6, cM, a7, cN, a8, cO, cP int32
	var a9, ba, bb, bc, C, D, e, bd, k, E, be, bf, F, bg, bh, G int32
	var bi, bj, H, bk, bl, bm, I, cQ, cR, cS, J, bn, bo, K, bp, bq int32
	var L, br, bs, N, bt, bu, bv, v int32
	var bw, cT, cU int64
	var cV, cW, l float64
	_, _ = bP, cS
	bx = m.G0
	b = bx - 112
	m.G0 = b
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	O = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	cT = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	if l3 == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto l
	}
	if P == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, y+123345, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	bv = m.G1
	Fn3995(m, bv+102503, 405, bv+2329)
	a = m.M
	v = 0
h:
	m.G0 = b + 112
	return v
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30434
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, I+123345, b+32)
	a = m.M
	goto l
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&1 != 0 {
		goto D
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	ar = 413
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	o = Fn3987(m, bV, b+68, -2147483647)
	a = m.M
	if o == aq {
		e = ar
		goto a
	}
	as = 0
	Fn4028(m, o, as, as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		e = ar
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	av = 413
	if au == 0 {
		C = av
		D = o
		goto j
	}
	e = av
a:
	bd = m.G1
	Fn3995(m, bd+102503, e, bd+2329)
	a = m.M
	k = 0
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto r
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		v = k
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		v = k
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		v = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = k
	goto h
t:
	if l2 != 2 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bH = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < an {
		goto G
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = an + 1
G:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = m.G30
	ao = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ao {
		goto H
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao + 1
H:
	ap = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	bM = m.G5
	d = bM
	n = ap
	goto i
u:
	bz = m.G1
	bA = Fn4207(m, l3, l1+l2<<2, b+64, b+96, l2, P, bz+103078)
	a = m.M
	if bA < 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af != 0 {
		w = af
		goto I
	}
	bB = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ag {
		goto J
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag + 1
J:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	w = ah
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		x = ai
		goto K
	}
	bD = m.G30
	aj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aj {
		goto L
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj + 1
L:
	ak = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	x = ak
K:
	if 1 < uint32(l2) {
		d = w
		n = x
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bF == 0 {
		bm = l2
		goto w
	}
	S = l2 + 1
	if S == 2 {
		d = w
		n = x
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bG == 0 {
		bm = S
		goto w
	}
	d = w
	n = x
	goto i
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto u
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto v
j:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = C
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[60])))
	aw = Fn4284(m, c, bX)
	a = m.M
	if !(0 <= aw) {
		e = 414
		goto a
	}
	if aw == 0 {
		goto O
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	ay = 415
	b0 = m.G25
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	p = Fn3987(m, b1, b+68, -2147483647)
	a = m.M
	if p == ax {
		e = ay
		goto a
	}
	az = 0
	Fn4028(m, p, az, az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = ay
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	aC = 415
	if aB != 0 {
		e = aC
		goto a
	}
	C = aC
	D = p
	goto j
O:
	b2 = m.G5
	if d == b2 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if b3&1 != 0 {
		goto P
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	aE = 418
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	q = Fn3987(m, b7, b+68, -2147483647)
	a = m.M
	if q == aD {
		e = aE
		goto a
	}
	aF = 0
	Fn4028(m, q, aF, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		e = aE
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	aI = 418
	if aH == 0 {
		C = aI
		D = q
		goto j
	}
	e = aI
	goto a
b:
	cM = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[63])))
	cN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a8 == 0 {
		goto Q
	}
	cO = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, V, a7, n)
	a = m.M
	a9 = cO
R:
	if 0 <= a9 {
		goto S
	}
	e = 424
	goto a
P:
	b8 = m.G35
	if j != b8 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G35
	if aJ != b9 {
		goto U
	}
	cV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(cV, cW) == 0 {
		goto b
	}
f:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ
	a2 = 420
	cK = m.G25
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	u = Fn3987(m, cL, b+68, -2147483647)
	a = m.M
	if u == a1 {
		e = a2
		goto a
	}
	a3 = 0
	Fn4028(m, u, a3, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		e = a2
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	a6 = 420
	if a5 == 0 {
		C = a6
		D = u
		goto j
	}
	e = a6
	goto a
c:
	if i == 0 {
		goto b
	}
	goto f
k:
	i = int32(uint32(B) >> 31)
	goto c
s:
	if t == 0 {
		goto b
	}
	if r&2 != 0 {
		goto V
	}
	a0 = t
W:
	B = a0
	goto k
X:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = cG - cH
	goto s
y:
	i = int32(uint32(aV) >> 31)
	goto c
d:
	if 0 <= h {
		i = h
		goto c
	}
	e = 419
	goto a
e:
	g = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if g != 0 {
		goto Y
	}
	e = 419
	goto a
T:
	cc = m.G36
	if j != cc {
		goto Z
	}
	if d == c {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = m.G36
	if aK != cd {
		goto aa
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != W {
		goto ab
	}
	s = int32(uint32(r) >> 3)
ac:
	if s == 0 {
		goto b
	}
	if s == 1 {
		goto X
	}
	aQ = s<<2 + 8
	Y = s
	Z = c + aQ
	aa = d + aQ
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = ce - cf
	if uint32(Y) < 2 {
		t = ab
		goto s
	}
	aR = -4
	if ab == 0 {
		Y = Y + -1
		Z = Z + aR
		aa = aa + aR
		goto ad
	}
	t = ab
	goto s
U:
	ca = m.G36
	if aJ != ca {
		goto e
	}
	cb = Fn4285(m, d, c)
	a = m.M
	h = cb
	goto d
Z:
	cn = m.G17
	if j != cn {
		goto ae
	}
	if d == c {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G17
	if co != cp {
		goto e
	}
	aV = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aV != -1 {
		goto y
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto y
	}
	e = 419
	goto a
aa:
	cg = m.G35
	if aK != cg {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto af
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(l, base.F64_convert_i32_s(ch*(1-ac&3))) != 0 {
		goto f
	}
	goto b
ab:
	aL = 3
	X = r & aL
	aM = W & aL
	if !(uint32(X) <= uint32(aM)) {
		B = -1
		goto k
	}
	if !(uint32(aM) <= uint32(X)) {
		B = 1
		goto k
	}
	aN = 3
	aO = int32(uint32(r) >> (uint(aN) % 32))
	aP = (aO - int32(uint32(W)>>(uint(aN)%32))) * (1 - X)
	if aP != 0 {
		B = aP
		goto k
	}
	s = aO
	goto ac
af:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto ag
	}
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	goto f
ag:
	aS = ac & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aS) {
		goto f
	}
	if base.F64_lt(l, float64(1.073741824e+09)) != 0 {
		goto b
	}
ai:
	f = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if f != 0 {
		goto aj
	}
	e = 419
	goto a
ah:
	if aS == 0 {
		goto b
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto f
	}
	goto ai
aj:
	ci = m.G31
	if f == ci {
		goto z
	}
	cj = m.G30
	if f == cj {
		goto z
	}
	ck = m.G5
	if f != ck {
		goto ak
	}
z:
	cl = m.G31
	z = base.B2i32(f == cl)
al:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		h = z
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		h = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = z
	goto d
ak:
	cm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	z = cm
	goto al
ae:
	cr = m.G37
	if j != cr {
		goto am
	}
	if d == c {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G37
	if aW != cs {
		goto an
	}
	ct = Fn4286(m, d, c)
	a = m.M
	i = ct
	goto c
am:
	cw = m.G38
	if j != cw {
		goto e
	}
	if d == c {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G38
	if aX != cx {
		goto ao
	}
	cy = Fn4288(m, d, c)
	a = m.M
	i = cy
	goto c
an:
	cu = m.G38
	if aW != cu {
		goto e
	}
	cv = Fn4287(m, d, c)
	a = m.M
	i = cv
	goto c
ao:
	cz = m.G37
	if aX != cz {
		goto e
	}
	cA = Fn4289(m, d, c)
	a = m.M
	i = cA
	goto c
Y:
	cB = m.G31
	if g == cB {
		goto A
	}
	cC = m.G30
	if g == cC {
		goto A
	}
	cD = m.G5
	if g != cD {
		goto ap
	}
A:
	cE = m.G31
	A = base.B2i32(g == cE)
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		h = A
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		h = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = A
	goto d
ap:
	cF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	A = cF
	goto aq
V:
	a0 = 0 - t
	goto W
Q:
	cP = m.Env.PyObject_SetAttr(m, V, a7, n)
	a = m.M
	a9 = cP
	goto R
S:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		k = ba
		goto x
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	k = bc
	goto x
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bd, b, c, A, B, U, C, V, D, W, E, X, F, Y, G int32
	var Z, H, aa, I, ab, be, bf, bg, bh, ac, bi, bj, bk, bl, ad, bm int32
	var bn, bo, bp, ae, bq, br, bs, bt, af, bu, bv, bw, bx, ag, by, bz int32
	var bA, bB, ah, bC, bD, bE, bF, ai, bG, bH, bI, J, bJ, K, aj, L int32
	var ak, N, al, O, am, P, an, Q, ao, R, ap, S, aq, bK, bL, ar int32
	var bM, bN, bO, bP, as, bQ, bR, bS, bT, at, bU, bV, bW, bX, au, bY int32
	var bZ, b0, b1, av, b2, b3, b4, b5, aw, b6, b7, b8, b9, ax, ca, cb int32
	var d, cc, ay, az, cd, ce, cf, cg, aA, ch, f, aB, aC, g, aD, aE int32
	var h, aF, aG, i, aH, aI, j, aJ, aK, k, aL, aM, l, aN, aO, n int32
	var aP, aQ, ci, o, aR, cj, aS, ck, cl, aT, p, cm, cn, co, q, aU int32
	var aV, r, aW, aX, s, aY, aZ, t, a0, a1, u, a2, a3, v, a4, a5 int32
	var w, a6, a7, x, a8, a9, y, ba, bb, bc, e int32
	var z, cp, cq, cr, cs, ct int64
	_, _, _ = cc, cf, co
	T = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	c = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	if l3 == T {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 30434
	cc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	ay = d + 6331
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto O
	}
	az = 8
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, d+123345, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if s == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if t == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if v == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if y == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	bc = m.G1
	Fn4407(m, bc+102677, 61, bc+2647)
	a = m.M
	e = 0
c:
	m.G0 = b + 160
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, p+123345, b+32)
	a = m.M
	goto d
a:
	cg = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aA {
		goto Q
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
Q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if g == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if i == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ci = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if o == 0 {
		e = ci
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	cj = m.G5
	if 1073741823 < aR {
		e = cj
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	ck = m.G5
	if aS != 0 {
		e = ck
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cl = m.G5
	e = cl
	goto c
u:
	switch l2 + -2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto R
	default:
		goto L
	}
v:
	be = m.G1
	bf = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, A, be+103078)
	a = m.M
	if bf < 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg != 0 {
		goto S
	}
	bh = m.G61
	ac = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ac {
		goto T
	}
	bi = m.G61
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac + 1
T:
	bj = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
S:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bk != 0 {
		goto U
	}
	bl = m.G61
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ad {
		goto V
	}
	bm = m.G61
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad + 1
V:
	bn = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
U:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bo != 0 {
		goto W
	}
	bp = m.G61
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ae {
		goto X
	}
	bq = m.G61
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae + 1
X:
	br = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
W:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bs != 0 {
		goto Y
	}
	bt = m.G61
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto Z
	}
	bu = m.G61
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
Z:
	bv = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bw != 0 {
		goto aa
	}
	bx = m.G61
	ag = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ag {
		goto ab
	}
	by = m.G61
	*(*int32)(unsafe.Add(a, uint32(by))) = ag + 1
ab:
	bz = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA != 0 {
		goto ac
	}
	bB = m.G61
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ah {
		goto ad
	}
	bC = m.G61
	*(*int32)(unsafe.Add(a, uint32(bC))) = ah + 1
ad:
	bD = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bE != 0 {
		goto ae
	}
	bF = m.G61
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ai {
		goto af
	}
	bG = m.G61
	*(*int32)(unsafe.Add(a, uint32(bG))) = ai + 1
af:
	bH = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
ae:
	if 1 < uint32(l2) {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bI == 0 {
		aT = l2
		goto D
	}
	J = l2 + 1
	if J == 2 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+112+J<<2)))
	if bJ == 0 {
		aT = J
		goto D
	}
	goto a
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto v
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto x
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto y
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto z
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	goto A
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	goto B
K:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	goto C
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK != 0 {
		goto aq
	}
	bL = m.G61
	ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ar {
		goto ar
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = ar + 1
ar:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO != 0 {
		goto as
	}
	bP = m.G61
	as = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < as {
		goto at
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as + 1
at:
	bR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
as:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS != 0 {
		goto au
	}
	bT = m.G61
	at = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < at {
		goto av
	}
	bU = m.G61
	*(*int32)(unsafe.Add(a, uint32(bU))) = at + 1
av:
	bV = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
au:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW != 0 {
		goto aw
	}
	bX = m.G61
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto ax
	}
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
ax:
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b0 != 0 {
		goto ay
	}
	b1 = m.G61
	av = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < av {
		goto az
	}
	b2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b2))) = av + 1
az:
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
ay:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b4 != 0 {
		goto aA
	}
	b5 = m.G61
	aw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aw {
		goto aB
	}
	b6 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw + 1
aB:
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
aA:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 != 0 {
		goto a
	}
	b9 = m.G61
	ax = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ax {
		goto aC
	}
	ca = m.G61
	*(*int32)(unsafe.Add(a, uint32(ca))) = ax + 1
aC:
	cb = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	goto a
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	goto E
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	goto F
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto G
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto H
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	goto I
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	goto J
M:
	ay = d + 7301
	goto N
O:
	az = 2
	goto P
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bQ, b, ar, as, S, T, at, U, au, V, av, bR, bS, aw, y int32
	var ax, z, bT, W, bU, A, ay, X, Y, az, Z, aA, B, aB, r, bV int32
	var aC, aD, bW, bX, bY, e, aa, ab, aE, s, bZ, ac, i, b0, aF, ad int32
	var aG, ae, aH, b1, j, k, l, b2, aI, b3, aJ, b4, b5, d, aK, aL int32
	var aM, aN, b6, b7, b8, b9, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, ca, cb, p, q, aZ, a0, af, ag, a1, a2, f, n, C, D int32
	var a3, ah, a4, a5, a6, a7, ai, cc, cd, ce, aj, cf, t, a8, a9, u int32
	var cg, ch, g, ci, cj, ak, al, ba, bb, bc, bd, v, be, bf, am, ck int32
	var cl, w, bg, bh, cm, bi, bj, o, an, bk, E, bl, bm, F, bn, bo int32
	var G, bp, bq, br, bs, bt, ao, bu, bv, ap, bw, bx, aq, by, bz, H int32
	var I, bA, bB, h, J, bC, bD, K, bE, bF, L, bG, bH, bI, N, cn int32
	var co, cp, O, bJ, bK, P, bL, bM, Q, bN, bO, bP, x int32
	var cq, cr int64
	_, _, _ = bV, bY, cp
	R = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ar = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == R {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 93451
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	bV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aC = r + 6331
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto O
	}
	aD = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, r+123345, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	bP = m.G1
	Fn4905(m, bP+93405, 67, bP+2080)
	a = m.M
	x = 0
d:
	m.G0 = b + 112
	return x
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 93451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30434
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, N+123345, b+32)
	a = m.M
	goto f
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aE = b + 68
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ac = bZ
Q:
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	if i == 0 {
		goto R
	}
	b0 = m.G5
	if i != b0 {
		goto S
	}
R:
	aF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aF != 0 {
		ac = aF
		goto Q
	}
	ad = 0
	j = ad
	k = ad
	l = ad
T:
	b2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[72])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aJ == 0 {
		goto U
	}
	b4 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, ab, aI)
	a = m.M
	d = b4
V:
	if d == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto y
	}
	b6 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = b6
z:
	if c == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	if j == aQ {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G43
	if ca != cb {
		f = aX
		n = c
		C = -2147483648
		D = aE
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ + 1
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	af = 1
	ag = b + 64
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		f = p
		n = q
		C = af
		D = ag
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		f = p
		n = q
		C = af
		D = ag
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	n = q
	C = af
	D = ag
l:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ah = Fn4898(m, n, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if f == a3 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ah != 0 {
		goto Z
	}
	an = c
	bk = 90
aa:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	br = m.G1
	Fn4905(m, br+93405, bk, br+2080)
	a = m.M
	bs = 0
	if an != 0 {
		H = an
		I = bs
		goto C
	}
	h = bs
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		x = h
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		x = h
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = h
	goto d
s:
	switch l2 + -2 {
	case 0:
		X = R
		goto D
	case 1:
		goto ab
	default:
		goto L
	}
t:
	bR = m.G1
	bS = Fn4952(m, l3, l1+l2<<2, b+64, b+88, l2, S, bR+93451)
	a = m.M
	if bS < 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw != 0 {
		z = aw
		goto ac
	}
	y = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = y
ac:
	if 1 < uint32(l2) {
		e = z
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if bT == 0 {
		bI = l2
		goto w
	}
	W = l2 + 1
	if W == 2 {
		e = z
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+88+W<<2)))
	if bU == 0 {
		bI = W
		goto w
	}
	e = z
	goto b
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	goto u
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto v
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if X != 0 {
		e = X
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	e = B
	goto b
ab:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	X = A
	goto D
M:
	aC = r + 7301
	goto N
O:
	aD = 2
	goto P
S:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
al:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
am:
	b1 = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = ae
	k = i
	l = b1
	goto T
U:
	b5 = m.Env.PyObject_GetAttr(m, ab, aI)
	a = m.M
	d = b5
	goto V
C:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		h = I
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		h = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	h = I
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	H = c
	I = ah
	goto C
an:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	Fn4974(m, s, j, k, l)
	a = m.M
	h = e
	goto e
x:
	Fn4886(m, d)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	cc = m.G54
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = Fn4972(m, s, cd)
	a = m.M
	if ce != 0 {
		goto ap
	}
	o = 83
a:
	Fn4974(m, s, j, k, l)
	a = m.M
	an = ai
	bk = o
	goto aa
y:
	if aL == 0 {
		goto aq
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if b7 != 0 {
		b8 = Fn4970(m, d, aa)
		a = m.M
		c = b8
		goto z
	}
aq:
	b9 = Fn4971(m, d, aa)
	a = m.M
	c = b9
	goto z
ap:
	aj = m.G1
	Fn4905(m, aj+93405, 83, aj+2080)
	a = m.M
	Fn4973(m, s, b+104, b+108, b+100)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[73])))
	t = Fn4896(m, cf)
	a = m.M
	if t == 0 {
		o = 85
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if e != t {
		goto an
	}
	u = 86
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[74])))
	g = Fn4896(m, ch)
	a = m.M
	if g == 0 {
		o = u
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = m.G43
	if ci == cj {
		goto ar
	}
	v = g
	be = -2147483647
	bf = aE
	am = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	w = Fn4898(m, v, bf, be)
	a = m.M
	Fn4886(m, am)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if w == 0 {
		o = u
		goto a
	}
	cm = m.G5
	Fn4957(m, w, cm)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		o = u
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		o = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = u
	goto a
ar:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
at:
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bb {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + 1
au:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	v = ak
	be = 2
	bf = b + 64
	am = al
	goto as
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bB, b, d, l, K, af, L, ag, bC, bD, N, ah, O, P, Q int32
	var ai, aj, R, S, ak, bE, al, am, bF, bG, T, an, U, ao, bH, ap int32
	var bI, bJ, aq, bK, ar, bL, as, n, at, bM, au, bN, av, o, aw, bO int32
	var ax, bP, ay, p, az, bQ, q, aA, r, aB, bR, aC, bS, aD, s, aE int32
	var bT, t, aF, u, aG, bU, aH, bV, aI, v, aJ, bW, aK, bX, aL, w int32
	var aM, bY, aN, bZ, aO, x, aP, b0, y, aQ, z, aR, aS, V, W, b1 int32
	var aT, aU, X, f, g, b2, b3, b4, b5, aV, A, h, B, b6, b7, b8 int32
	var C, D, aW, E, Y, Z, aX, b9, aY, aZ, F, ca, aa, cb, cc, cd int32
	var ce, G, cf, cg, ch, ci, a0, a1, a2, a3, c, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, cj, i, ck, cl, cm int32
	var cn, co, H, bk, bl, j, bm, bn, bo, bp, bq, br, k, ab, I, bs int32
	var bt, bu, ac, bv, cp, cq, cr, cs, ct, ad, J, bw, bx, by, bz, bA int32
	var e, cu, cv, cw, cx, cy, cz, cA, cB int64
	_, _, _, _, _ = b8, ca, ce, ch, ct
	ae = 0
	bB = m.G0
	b = bB - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ae
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	d = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	if l3 == ae {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 23470
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 30434
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+123345, b+16)
	a = m.M
a:
	ad = 0
r:
	J = *(*int32)(unsafe.Add(a, uint32(b+160+ad)))
	if J == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
d:
	by = ad + 4
	if by != 60 {
		ad = by
		goto r
	}
	bz = m.G1
	Fn5024(m, bz+23436, 248, bz+2224)
	a = m.M
	bA = 0
s:
	m.G0 = b + 224
	return bA
e:
	bv = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv + 23470
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, bv+114032, b+48)
	a = m.M
	goto a
b:
	ab = 0
t:
	I = *(*int32)(unsafe.Add(a, uint32(b+160+ab)))
	if I == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	bu = ab + 4
	if bu != 60 {
		ab = bu
		goto t
	}
	bA = k
	goto s
k:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	k = br
	goto b
g:
	bm = m.G1
	Fn5024(m, bm+23436, 248, bm+2224)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		k = 0
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	bp = 0
	if bo != 0 {
		k = bp
		goto b
	}
	bq = j
	br = bp
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4 + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a6 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a9 + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bb + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bc + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = be + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi + 1
I:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	cj = m.G2
	i = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	H = Fn5250(m, ck, cj+3168, cl, c, cm, cn, co)
	a = m.M
	if H == bj {
		j = c
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		k = H
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl == 0 {
		bq = c
		br = H
		goto k
	}
	k = H
	goto b
m:
	ci = *(*int32)(unsafe.Add(a, uint32(E)+152))
	a0 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if a0 != 0 {
		c = a0
		goto l
	}
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		j = a1
		goto g
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	j = a3
	goto g
h:
	if l2 != 2 {
		goto q
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 23470
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aa+114032, b)
	a = m.M
	goto a
i:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+87)))
	if bD&4 == 0 {
		goto J
	}
	N = l2 << 2
	ah = l1 + N
	O = b + 96 + N
	P = 0
K:
	Q = P << 2
	ai = *(*int32)(unsafe.Add(a, uint32(l3+16+Q)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if aj == 0 {
		goto L
	}
	R = b + 160 + N
	S = O + 4
	ak = aj
M:
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bE == ai {
		goto N
	}
	al = 4
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if am != 0 {
		R = R + al
		S = S + al
		ak = am
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	bF = m.G1
	bG = Fn5241(m, ai, b+96, O, b+220, bF+23470)
	a = m.M
	switch bG + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto O
	}
n:
	ap = P + 1
	if ap != l {
		P = ap
		goto K
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aq != 0 {
		n = aq
		goto Q
	}
	bK = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ar {
		goto R
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ar + 1
R:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	n = as
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if at != 0 {
		o = at
		goto S
	}
	bM = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < au {
		goto T
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = au + 1
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	o = av
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aw != 0 {
		p = aw
		goto U
	}
	bO = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ax {
		goto V
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ay
	p = ay
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if az != 0 {
		r = az
		goto W
	}
	bQ = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[90])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	r = q
W:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aB != 0 {
		s = aB
		goto Y
	}
	bR = m.G30
	aC = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aC {
		goto Z
	}
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC + 1
Z:
	aD = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aD
	s = aD
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aE != 0 {
		u = aE
		goto aa
	}
	bT = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[91])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	u = t
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aG != 0 {
		v = aG
		goto ac
	}
	bU = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aH {
		goto ad
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aH + 1
ad:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aI
	v = aI
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aJ != 0 {
		w = aJ
		goto ae
	}
	bW = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aK {
		goto af
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK + 1
af:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aL
	w = aL
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aM != 0 {
		x = aM
		goto ag
	}
	bY = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aN {
		goto ah
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aN + 1
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aO
	x = aO
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aP != 0 {
		z = aP
		goto ai
	}
	b0 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[92])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = y
	z = y
ai:
	if 1 < l2 {
		goto o
	}
	aR = (2 - l2) & 3
	if aR == 0 {
		X = l2
		goto ak
	}
	aS = aR
	V = l2
	W = b + 160 + l2<<2
al:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b1 == 0 {
		h = V
		goto c
	}
	aT = V + 1
	aU = aS + -1
	if aU != 0 {
		aS = aU
		V = aT
		W = W + 4
		goto al
	}
	X = aT
ak:
	if uint32(l2+1) < 3 {
		goto o
	}
	f = X
	g = b + 160 + X<<2
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b2 == 0 {
		h = f
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b3 == 0 {
		goto an
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b4 == 0 {
		goto ao
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b5 == 0 {
		goto ap
	}
	aV = f + 4
	if aV != 2 {
		f = aV
		g = g + 16
		goto am
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if A != 0 {
		goto aq
	}
	ac = b + 96 | 8
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	goto i
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	goto j
J:
	bI = m.G1
	bJ = Fn5242(m, l3, b+96, b+160, l2, l, bI+23470, 1)
	a = m.M
	if bJ < 0 {
		goto a
	}
	goto P
O:
	U = *(*int32)(unsafe.Add(a, uint32(ah+Q)))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
at:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b+160+bH<<2))) = U
	goto n
N:
	T = *(*int32)(unsafe.Add(a, uint32(ah+Q)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
au:
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	goto n
aq:
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if C != 0 {
		goto av
	}
	ac = b + 96 | 12
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B + 23470
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + 30434
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, B+123345, b+64)
	a = m.M
	goto a
ap:
	h = f + 3
	goto c
ao:
	h = f + 2
	goto c
an:
	h = f + 1
	goto c
av:
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if D == 0 {
		ac = b + 112
		goto e
	}
	aW = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[93])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	if aX < 1 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b9 != 72 {
		goto m
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[94]))) = aZ
	F = *(*int32)(unsafe.Add(a, uint32(aY+936884+aZ<<2)+2008))
	base.MemoryFill(m, F, int32(0), int32(72))
	ca = m.Env.PyObject_Init(m, F, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	c = F
	goto l
}
func Fn6502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bD, b, bE, I, J, Y, bF, bG, i, E, bH, bI, bJ, F, Z int32
	var d, aa, bK, K, bL, v, ab, G, bM, bN, bO, ac, ad, ae, bP, bQ int32
	var bR, af, ag, e, bS, bT, L, N, ah, ai, aj, ak, al, w, o, am int32
	var an, j, ao, ap, aq, ar, bU, as, bV, at, bW, bX, au, av, aw, ax int32
	var bY, O, bZ, x, ay, az, b0, b1, b2, aA, f, b3, b4, P, Q, aB int32
	var aC, aD, aE, aF, y, p, aG, aH, k, aI, aJ, aK, aL, b5, aM, b6 int32
	var aN, b7, b8, aO, aP, aQ, aR, b9, R, ca, z, aS, aT, cb, cc, cd int32
	var aU, g, ce, cf, S, T, aV, aW, aX, aY, aZ, A, q, a0, a1, l int32
	var a2, a3, a4, a5, cg, a6, ch, a7, ci, cj, a8, a9, ba, bb, ck, U int32
	var cl, B, bc, bd, cm, cn, co, be, h, cp, cq, V, W, bf, bg, bh int32
	var bi, bj, C, r, bk, bl, n, bm, bn, bo, bp, cr, bq, cs, br, ct int32
	var cu, bs, bt, bu, bv, bw, bx, s, t, by, bz, c, bA, u, H, bB int32
	var bC, D int32
	var cv int64
	_, _ = bJ, bO
	X = 0
	bD = m.G0
	b = bD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bE = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	if l3 == X {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 123923
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, G+123345, b)
	a = m.M
b:
	ag = m.G1
	Fn6319(m, ag+101912, 195, ag+2770)
	a = m.M
	D = 0
c:
	m.G0 = b + 64
	return D
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		D = u
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		D = u
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		D = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	D = u
	goto c
a:
	bA = m.G1
	Fn6319(m, bA+101912, c, bA+2770)
	a = m.M
	u = 0
	goto d
e:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G43
	if bS == bT {
		goto I
	}
	al = b + 60
	w = e
	o = 0
	am = -2147483648
J:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	j = Fn6312(m, w, al, am)
	a = m.M
	if o == an {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if j != 0 {
		goto K
	}
	c = 196
	goto a
L:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bP = m.G11
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, ae, bQ)
	a = m.M
	if bR != 0 {
		goto M
	}
	c = 196
	goto a
N:
	if i == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	aa = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, K, bL)
	a = m.M
	if v == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		e = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ab + 1
	e = v
	goto e
l:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto g
m:
	bF = m.G1
	bG = Fn6475(m, l3, l1+l2<<2, b+56, b+52, l2, I, bF+103078)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bG < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto g
	}
	if i != 0 {
		d = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 123923
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, E+123345, b+32)
	a = m.M
	goto b
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto m
o:
	af = Fn6322(m, K)
	a = m.M
	if af != 0 {
		e = af
		goto e
	}
	c = 196
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
I:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
R:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	al = b + 56
	w = L
	o = N
	am = 1
	goto J
K:
	bU = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if at == 0 {
		goto S
	}
	bW = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, d, as, j)
	a = m.M
	au = bW
T:
	if 0 <= au {
		goto U
	}
	s = j
	t = 196
h:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		c = t
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = t
	goto a
S:
	bX = m.Env.PyObject_SetAttr(m, d, as, j)
	a = m.M
	au = bX
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ax = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[99])))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bY, O, bZ)
	a = m.M
	if x == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		f = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
	f = x
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G43
	if b3 == b4 {
		goto W
	}
	aF = b + 60
	y = f
	p = 0
	aG = -2147483648
X:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	k = Fn6312(m, y, aF, aG)
	a = m.M
	if p == aH {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if k != 0 {
		goto Y
	}
	c = 197
	goto a
V:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto t
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, az, b1)
	a = m.M
	if b2 != 0 {
		goto Z
	}
	c = 197
	goto a
t:
	aA = Fn6322(m, O)
	a = m.M
	if aA != 0 {
		f = aA
		goto r
	}
	c = 197
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
W:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aF = b + 56
	y = P
	p = Q
	aG = 1
	goto X
Y:
	b5 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[100])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aN == 0 {
		goto ac
	}
	b7 = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, k)
	a = m.M
	aO = b7
ad:
	if 0 <= aO {
		goto ae
	}
	s = k
	t = 197
	goto h
ac:
	b8 = m.Env.PyObject_SetAttr(m, d, aM, k)
	a = m.M
	aO = b8
	goto ad
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[96])))
	R = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[101])))
	ca = *(*int32)(unsafe.Add(a, uint32(R)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b9, R, ca)
	a = m.M
	if z == 0 {
		goto af
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		g = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aS + 1
	g = z
w:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G43
	if ce == cf {
		goto ag
	}
	aZ = b + 60
	A = g
	q = 0
	a0 = -2147483648
ah:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	l = Fn6312(m, A, aZ, a0)
	a = m.M
	if q == a1 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if l != 0 {
		goto ai
	}
	c = 198
	goto a
af:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto y
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aT, cc)
	a = m.M
	if cd != 0 {
		goto aj
	}
	c = 198
	goto a
y:
	aU = Fn6322(m, R)
	a = m.M
	if aU != 0 {
		g = aU
		goto w
	}
	c = 198
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ag:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aZ = b + 56
	A = S
	q = T
	a0 = 1
	goto ah
ai:
	cg = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[102])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a7 == 0 {
		goto am
	}
	ci = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, d, a6, l)
	a = m.M
	a8 = ci
an:
	if 0 <= a8 {
		goto ao
	}
	s = l
	t = 198
	goto h
am:
	cj = m.Env.PyObject_SetAttr(m, d, a6, l)
	a = m.M
	a8 = cj
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bb = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[96])))
	U = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[103])))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ck, U, cl)
	a = m.M
	if B == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		h = B
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bc + 1
	h = B
B:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cq = m.G43
	if cp == cq {
		goto aq
	}
	bj = b + 60
	C = h
	r = 0
	bk = -2147483648
ar:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	n = Fn6312(m, C, bj, bk)
	a = m.M
	if r == bl {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if n != 0 {
		goto as
	}
	c = 199
	goto a
ap:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto D
	}
	cm = m.G11
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bd, cn)
	a = m.M
	if co != 0 {
		goto at
	}
	c = 199
	goto a
D:
	be = Fn6322(m, U)
	a = m.M
	if be != 0 {
		h = be
		goto B
	}
	c = 199
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aq:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + 1
au:
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
av:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bj = b + 56
	C = V
	r = W
	bk = 1
	goto ar
as:
	cr = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[104])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if br == 0 {
		goto aw
	}
	ct = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, d, bq, n)
	a = m.M
	bs = ct
ax:
	if 0 <= bs {
		goto ay
	}
	s = n
	t = 199
	goto h
aw:
	cu = m.Env.PyObject_SetAttr(m, d, bq, n)
	a = m.M
	bs = cu
	goto ax
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		u = bv
		goto d
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	u = bx
	goto d
}
func Fn6534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b2, b, b3, C, ao, T, ap, b4, b5, b6, b7, b8, D, b9, ca int32
	var cb, U, aq, V, i, cc, W, l, cd, ar, X, E, ce, cf, cg, as int32
	var Y, at, ch, n, f, g, F, au, ci, cj, ck, cl, av, cm, aw, cn int32
	var co, d, ax, ay, cp, G, cq, az, cr, aA, cs, ct, j, cu, H, cv int32
	var aB, cw, aC, cx, cy, p, aD, cz, cA, I, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, cB, cC, cD, cE int32
	var q, aW, Z, aX, aY, aZ, J, a0, a1, o, k, a2, t, a3, u, a4 int32
	var c, h, a5, cF, aa, cG, v, a6, a7, cH, cI, cJ, a8, e, cK, cL int32
	var cM, cN, a9, cO, ba, ab, bb, ac, ad, bc, bd, ae, be, cP, w, bf int32
	var af, ag, bg, cQ, bh, ah, r, cR, cS, cT, K, ai, bi, aj, bj, cU int32
	var bk, ak, bl, cV, bm, x, al, cW, L, bn, bo, cX, cY, N, bp, bq int32
	var br, bs, bt, bu, am, O, bv, bw, bx, by, P, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, y, z, A, bI, bJ, Q, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, s, R, bX, bY, S, bZ, b0, b1, B int32
	var cZ int64
	_, _, _, _, _ = cb, cg, ck, cE, cY
	an = 0
	b2 = m.G0
	b = b2 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	b3 = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	if l3 == an {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto B
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 83669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 123923
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, E+123345, b+32)
	a = m.M
b:
	b1 = m.G1
	Fn6319(m, b1+83625, 409, b1+2770)
	a = m.M
	B = 0
g:
	m.G0 = b + 112
	return B
C:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
D:
	F = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if F != 0 {
		goto T
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 51920
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, au+76954, b)
	a = m.M
	o = 411
c:
	k = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 0
	if k != 0 {
		goto U
	}
	a2 = 0
	c = a2
	h = a2
h:
	a5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[96])))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[106])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cF, aa, cG)
	a = m.M
	if v == 0 {
		goto V
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		e = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
	e = v
E:
	if c == e {
		L = 1
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+84))
	if -1 < cL {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cM&64 == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if -1 < a9 {
		goto F
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if cO&64 == 0 {
		goto F
	}
	ba = 1
	if c == e {
		w = ba
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= bb {
		goto X
	}
	bf = 0
Y:
	L = bf
i:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if k == 0 {
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cX == h {
		goto H
	}
	cY = m.Env.PyException_SetTraceback(m, k, h)
	a = m.M
H:
	N = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = k
	if N == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if L != 0 {
		goto Z
	}
	am = 0
	y = am
	z = am
	A = am
	bI = o
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = n
	if Q == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bW = m.G1
	Fn6319(m, bW+83625, bI, bW+2770)
	a = m.M
	s = 0
I:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		B = s
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		B = s
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		B = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = s
	goto g
ab:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ad:
	ch = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	f = Y
	g = ch
	goto D
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(i)+92))
	W = cc
ae:
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto af
	}
	cd = m.G5
	if l != cd {
		goto ab
	}
af:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ar != 0 {
		W = ar
		goto ae
	}
	X = 0
	n = X
	f = X
	g = X
	goto D
B:
	if l2 != 1 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	goto t
Q:
	b6 = m.G1
	b7 = Fn6475(m, l3, ao, b+96, b+92, l2, C, b6+83669)
	a = m.M
	if b7 < 0 {
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b8 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 83669
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 123923
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, D+123345, b+64)
	a = m.M
	goto b
R:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	b4 = m.G1
	b5 = Fn6475(m, l3, ao, b+96, b+92, l2, C, b4+83669)
	a = m.M
	if 0 <= b5 {
		goto t
	}
	goto C
a:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		s = bF
		goto I
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	s = bH
	goto I
u:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
T:
	cl = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[107])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aw == 0 {
		goto ai
	}
	cn = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, F, av)
	a = m.M
	d = cn
aj:
	ax = 411
	if d == 0 {
		o = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
ak:
	cp = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if G != 0 {
		goto al
	}
	aU = cp + 10974
	aV = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	cB = m.G1
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+76954, b+16)
	a = m.M
	q = aV
J:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto v
	}
	Z = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aY = Z
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX
an:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	J = 412
	if q == 0 {
		o = J
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		o = J
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		o = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	o = J
	goto c
ai:
	co = m.Env.PyObject_GetAttr(m, F, av)
	a = m.M
	d = co
	goto aj
al:
	cq = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[108])))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aA == 0 {
		goto ao
	}
	cs = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, G, az)
	a = m.M
	j = cs
ap:
	if j != 0 {
		goto aq
	}
	q = 0
	goto J
ao:
	ct = m.Env.PyObject_GetAttr(m, G, az)
	a = m.M
	j = ct
	goto ap
aq:
	cu = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if H == 0 {
		aU = cu + 51920
		aV = j
		goto am
	}
	cv = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[109])))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aC == 0 {
		goto ar
	}
	cx = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, H, aB)
	a = m.M
	p = cx
as:
	if p == 0 {
		q = j
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	aD = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	I = m.Env.PyObject_VectorcallMethod(m, cA, b+96, int32(-2147483644), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto K
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto L
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto M
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto N
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if I == 0 {
		o = ax
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aM {
		goto O
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	if aN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if f == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if g == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT == 0 {
		goto u
	}
	goto a
ar:
	cy = m.Env.PyObject_GetAttr(m, H, aB)
	a = m.M
	p = cy
	goto as
U:
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
at:
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == 0 {
		c = t
		h = 0
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		c = t
		h = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
	c = t
	h = u
	goto h
V:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a7, cI)
	a = m.M
	if cJ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn6322(m, aa)
	a = m.M
	if a8 != 0 {
		e = a8
		goto E
	}
av:
	y = c
	z = h
	A = k
	bI = 414
	goto aa
j:
	cW = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	L = cW
	goto i
F:
	if a9&67108864 == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= af {
		goto aw
	}
	al = 0
P:
	L = al
	goto i
d:
	bf = w
	goto Y
W:
	ae = c
ax:
	if ae == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if be != e {
		ae = be
		goto ax
	}
	w = ba
	goto d
X:
	ac = ab + 16
	ad = bb + -1
az:
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	bd = base.B2i32(bc == e)
	if bc == e {
		w = bd
		goto d
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto az
	}
	w = bd
	goto d
ay:
	cP = m.G14
	w = base.B2i32(e == cP)
	goto d
aw:
	ag = e + 16
	bg = af
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c == cQ {
		goto aB
	}
	bh = bg + -1
	if bh != 0 {
		ag = ag + 4
		bg = bh
		goto aA
	}
	ah = 0
aC:
	r = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if -1 < cS {
		goto e
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if cT&64 == 0 {
		goto e
	}
	K = 1
	if c == r {
		x = K
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ai == 0 {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bi < 1 {
		goto e
	}
	aj = ai + 16
	bj = bi
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cU == r {
		x = K
		goto f
	}
	bk = bj + -1
	if bk == 0 {
		goto e
	}
	aj = aj + 4
	bj = bk
	goto aE
aB:
	al = 1
	goto P
f:
	al = x
	goto P
aF:
	x = 0
	goto f
e:
	bm = ah + 1
	if bm != af {
		ah = bm
		goto aC
	}
	goto aF
aD:
	ak = c
aG:
	if ak == 0 {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+128))
	if bl != r {
		ak = bl
		goto aG
	}
	x = K
	goto f
aH:
	cV = m.G14
	if r == cV {
		x = K
		goto f
	}
	goto e
Z:
	O = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bv
	if O == bv {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	by = *(*int32)(unsafe.Add(a, uint32(i)+92))
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = n
	if P == 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn7132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, bC, b, f, bD, bE, U, bF, bG, bH, E, V, bI, W, X, bJ int32
	var F, bK, q, Y, Z, bL, bM, bN, aa, h, bO, bP, G, H, ab, ac int32
	var ad, ae, r, k, af, ag, ah, s, ai, aj, ak, al, am, an, ao, ap int32
	var I, aq, ar, J, as, bQ, at, y, au, av, c, aw, bR, d, z, bS int32
	var bT, A, ax, ay, bU, az, bV, aA, aB, bW, bX, bY, bZ, aC, aD, b0 int32
	var aE, aF, b1, aG, b2, aH, b3, aI, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, K, ce, aJ, cf, aK, aL, aM, cg, aN, aO, ch, ci, aP, cj int32
	var aQ, aR, ck, cl, aS, cm, aT, aU, t, l, cn, co, aV, aW, cp, aX int32
	var cq, aY, cr, aZ, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, g, j int32
	var L, a0, a1, a2, cC, N, cD, u, a3, a4, cE, cF, cG, a5, i, cH int32
	var cI, O, P, a6, a7, a8, a9, v, n, ba, bb, bc, w, bd, be, bf int32
	var bg, bh, bi, bj, bk, Q, bl, bm, R, bn, cJ, x, B, bo, bp, cK int32
	var bq, br, bs, bt, C, bu, bv, cL, cM, bw, bx, by, e, cN, bz, cO int32
	var D, o int32
	var cP, cQ, bA, S, cR, bB, T, cS float64
	_, _ = cc, cA
	p = 0
	bC = m.G0
	b = bC - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bD {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	default:
		o = p
	}
d:
	m.G0 = b + 48
	return o
t:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = x
	m.Env.PyObject_GC_Track(m, D)
	a = m.M
	o = D
	goto d
i:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = cO
	goto d
a:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cN == 0 {
		goto N
	}
	Fn7095(m, 1)
	a = m.M
	bz = m.G1
	Fn6832(m, bz+10208, e, bz+1506)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto i
O:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[114])))
	bw = m.Env.X_PyObject_GC_New(m, cM)
	a = m.M
	if bw != 0 {
		D = bw
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		o = p
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		o = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = p
	goto d
P:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto i
f:
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		x = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = cJ
Q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	cK = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[115])))
	if bq == 0 {
		goto O
	}
	br = m.G1
	bs = bq + -1
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[115]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(br+948980+bs<<2+2488)))
	m.Env.X_Py_NewReference(m, bt)
	a = m.M
	D = bt
	goto t
c:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	a2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[112])))
	N = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[116])))
	cD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cC, N, cD)
	a = m.M
	if u == 0 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		i = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
	i = u
v:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = m.G43
	if cH == cI {
		goto S
	}
	v = i
	n = 0
	ba = b + 40
	bb = -2147483648
T:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	w = Fn6824(m, v, ba, bb)
	a = m.M
	if n == bc {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bh = 280
	if w == 0 {
		e = bh
		goto a
	}
	bi = Fn7091(m, l0, w, b+44)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if bi == 1 {
		goto P
	}
	if bi != 0 {
		e = bh
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto f
b:
	if g != 0 {
		j = g
		goto c
	}
	e = 279
	goto a
U:
	cB = m.Env.PyNumber_InPlaceAdd(m, c, d)
	a = m.M
	g = cB
	goto b
m:
	aV = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if aV == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		goto g
	}
	cp = m.G41
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cp != aX {
		g = aX
		goto b
	}
	cq = m.G41
	aY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aY {
		goto g
	}
	cr = m.G41
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = aZ
	if aZ != 0 {
		goto g
	}
	cs = m.G41
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15659
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cu
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, cx+123706, b+16)
	a = m.M
	e = 279
	goto a
n:
	cS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(T, cS))
	a = m.M
	g = co
	goto b
V:
	T = base.F64_convert_i32_s(aT)
	goto n
W:
	bB = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bB, float64(-1)) != 0 {
		T = bB
		goto n
	}
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		T = float64(-1)
		goto n
	}
	e = 279
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	j = l
	goto c
X:
	cd = m.G36
	if aw != cd {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G36
	if K != ce {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aJ) {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = cf * (1 - aJ&3)
	if aK != 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aL {
		j = d
		goto c
	}
	t = aL
	l = d
	goto e
ab:
	bU = m.G36
	if z != bU {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(az) {
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = bV * (1 - az&3)
	if aA != 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aB {
		j = c
		goto c
	}
	t = aB
	l = c
	goto e
af:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
y:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		at = J
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = bQ
ag:
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	if y == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aw != bR {
		goto X
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G35
	if z != bS {
		goto ab
	}
	cP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bT = m.Env.PyFloat_FromDouble(m, base.F64_add(cP, cQ))
	a = m.M
	g = bT
	goto b
z:
	X = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[112])))
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113])))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, F, bK)
	a = m.M
	if q == 0 {
		goto ah
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		h = q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
	h = q
A:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = m.G43
	if bO == bP {
		goto ai
	}
	r = h
	k = 0
	af = b + 40
	ag = -2147483648
aj:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	s = Fn6824(m, r, af, ag)
	a = m.M
	if k == ah {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto B
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	am = 277
	if s == 0 {
		e = am
		goto a
	}
	an = Fn7091(m, l0, s, b+44)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto C
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if an == 1 {
		goto af
	}
	if an != 0 {
		e = am
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto D
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	if ar != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto y
M:
	if l2 != 0 {
		goto z
	}
	e = 281
	goto a
L:
	if l2 != 0 {
		goto f
	}
	e = 280
	goto a
K:
	if l2 != 0 {
		goto y
	}
	e = 277
	goto a
J:
	bE = m.G5
	if l2 == bE {
		goto ak
	}
	U = 274
	if l2 == 0 {
		e = U
		goto a
	}
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+34428)
	a = m.M
	e = U
	goto a
ak:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		W = E
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = bI
al:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	goto z
ah:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto E
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, Z, bM)
	a = m.M
	if bN != 0 {
		goto am
	}
	e = 277
	goto a
E:
	aa = Fn6835(m, F)
	a = m.M
	if aa != 0 {
		h = aa
		goto A
	}
	e = 277
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ai:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto F
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	r = G
	k = H
	af = b + 36
	ag = 1
	goto aj
ac:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bY&1 == 0 {
		goto r
	}
	bZ = m.G35
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+48))
	if aC == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto r
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = b0
	goto b
s:
	cR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bX = m.Env.PyFloat_FromDouble(m, base.F64_add(S, cR))
	a = m.M
	g = bX
	goto b
ae:
	S = base.F64_convert_i32_s(aA)
	goto s
ad:
	bA = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bA, float64(-1)) != 0 {
		S = bA
		goto s
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		S = float64(-1)
		goto s
	}
	e = 279
	goto a
r:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if aE == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		goto h
	}
	b1 = m.G41
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b1 != aG {
		g = aG
		goto b
	}
	b2 = m.G41
	aH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aH {
		goto h
	}
	b3 = m.G41
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aI
	if aI != 0 {
		goto h
	}
	b4 = m.G41
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15659
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, b9+123706, b)
	a = m.M
	e = 279
	goto a
Y:
	cl = m.G35
	if K != cl {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aS) {
		goto W
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = cm * (1 - aS&3)
	if aT != 0 {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aU {
		j = d
		goto c
	}
	t = aU
	l = d
	goto e
G:
	cj = m.G36
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+48))
	if aQ == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto m
	}
	ck = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = ck
	goto b
Z:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ci&1 == 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aP {
		j = c
		goto c
	}
	t = aP
	l = c
	goto e
aa:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aM) {
		goto G
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = cg * (1 - aM&3)
	if aN != 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO < 1073741824 {
		t = aO
		l = c
		goto e
	}
	j = c
	goto c
ap:
	ch = m.Env.PyLong_FromSsize_t(m, aN+aK)
	a = m.M
	g = ch
	goto b
R:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto H
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a4, cF)
	a = m.M
	if cG != 0 {
		goto aq
	}
	e = 280
	goto a
H:
	a5 = Fn6835(m, N)
	a = m.M
	if a5 != 0 {
		i = a5
		goto v
	}
	e = 280
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
S:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	v = O
	n = P
	ba = b + 36
	bb = 1
	goto T
}
func Fn8155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, c, bR, e, bS, al, bT, bU, bV, n, am, an, bW, X, bX, A int32
	var ao, ap, bY, bZ, b0, aq, h, b1, ar, b2, as, b3, b4, s, at, au int32
	var b5, b6, av, aw, ax, ay, az, aA, b7, Y, b8, B, aB, aC, b9, ca int32
	var cb, aD, i, cc, aE, cd, aF, ce, cf, j, aG, aH, cg, ch, Z, aa int32
	var aI, aJ, aK, aL, aM, t, C, aN, ci, cj, ck, p, aO, aP, aQ, aR int32
	var cl, cm, cn, co, aS, aT, u, aU, aV, cp, cq, g, aW, aX, cr, cs int32
	var aY, aZ, a0, ct, ab, L, a1, o, v, a2, a3, cu, cv, a4, d, a5 int32
	var a6, ac, cw, cx, cy, cz, a7, a8, q, a9, ad, ba, f, cA, cB, bb int32
	var bc, bd, cC, ae, N, be, O, k, af, bf, cD, bg, ag, bh, cE, bi int32
	var bj, cF, cG, bk, l, cH, cI, cJ, cK, cL, ah, bl, bm, bn, bo, r int32
	var ai, cM, bp, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, D int32
	var w, cZ, c0, E, bq, br, c1, c2, F, bs, bt, P, aj, bu, bv, bw int32
	var c3, c4, Q, c5, c6, G, ak, bx, by, bz, bA, R, S, T, bB, bC int32
	var bD, bE, U, V, W, bF, bG, bH, bI, bJ, x, y, bK, H, z, I int32
	var bL, bM, J, K, bN, bO, b, c7, bP int32
	bQ = m.G0
	c = bQ - 16
	m.G0 = c
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bR != 0 {
		goto L
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = m.G5
	if l2 == bS {
		goto M
	}
	al = 277
	if l2 == 0 {
		b = al
		goto a
	}
	bT = m.G1
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+78268)
	a = m.M
	b = al
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c7 == 0 {
		goto N
	}
	bP = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, bP+65991, b, bP+1478)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
L:
	m.G0 = c + 16
	return 0
M:
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
O:
	an = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	X = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if A == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		h = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
	h = A
i:
	b1 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[119])))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if as == 0 {
		goto Q
	}
	b3 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	s = b3
R:
	if s != 0 {
		goto S
	}
	U = n
	V = 278
	W = h
T:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bF {
		x = V
		y = W
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	if bG != 0 {
		x = V
		y = W
		goto b
	}
	bH = U
	bI = V
	bJ = W
U:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	x = bI
	y = bJ
b:
	bK = 0
	if y == bK {
		b = x
		goto a
	}
	H = x
	z = y
	I = bK
d:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if I == 0 {
		b = H
		goto a
	}
	J = H
	K = I
k:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		b = J
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	b = J
	goto a
l:
	U = bD
	V = bE
	W = 0
	goto T
m:
	bD = n
	bE = 278
	goto l
P:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto V
	}
	bY = m.G11
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, ap, bZ)
	a = m.M
	if b0 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aq = Fn7960(m, X)
	a = m.M
	if aq == 0 {
		goto m
	}
	h = aq
	goto i
Q:
	b4 = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	s = b4
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	av = m.Env.PyObject_VectorcallMethod(m, b6, c+4, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if av == 0 {
		b = 278
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = av
	aA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	Y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[121])))
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b7, Y, b8)
	a = m.M
	if B == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		i = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
	i = B
q:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[122])))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto X
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	j = ce
Y:
	if j != 0 {
		goto Z
	}
	bD = i
	bE = 279
	goto l
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto r
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aC, ca)
	a = m.M
	if cb != 0 {
		goto aa
	}
	b = 279
	goto a
r:
	aD = Fn7960(m, Y)
	a = m.M
	if aD != 0 {
		i = aD
		goto q
	}
	b = 279
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
X:
	cf = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	j = cf
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ch = m.G43
	if cg == ch {
		goto ab
	}
	aM = c + 8
	t = 0
	C = j
	aN = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	p = Fn7949(m, C, aM, aN)
	a = m.M
	if t == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if p != 0 {
		goto ad
	}
	b = 279
	goto a
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aM = c + 4
	t = aa
	C = Z
	aN = 3
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	cl = m.G31
	if p == cl {
		goto v
	}
	cm = m.G30
	if p == cm {
		goto v
	}
	cn = m.G5
	if p != cn {
		goto ag
	}
v:
	co = m.G31
	aT = base.B2i32(p == co)
ah:
	if aT == 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
ai:
	aV = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	g = m.Env.PyObject_VectorcallMethod(m, cq, c+4, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if g != 0 {
		goto aj
	}
	b = 281
	goto a
ag:
	aS = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ah
	}
	b = 280
	goto a
y:
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		x = S
		y = T
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		x = S
		y = T
		goto b
	}
	bH = R
	bI = S
	bJ = T
	goto U
z:
	R = bz
	S = bA
	T = 0
	goto y
w:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c4
	Q = 288
	c5 = m.G57
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	G = Fn7949(m, c6, c+8, -2147483647)
	a = m.M
	if G == bw {
		b = Q
		goto a
	}
	ak = 0
	Fn7992(m, G, ak, ak, ak)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		b = Q
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	b = Q
	goto a
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G36
	if cr != cs {
		goto ak
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY <= 1073741823 {
		goto al
	}
	o = g
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a2 + 1
am:
	a3 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	a4 = 0
	d = m.Env.PyObject_VectorcallMethod(m, cv, c+4, int32(-2147483646), a4)
	a = m.M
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
	ac = 281
	if d == 0 {
		H = ac
		z = o
		I = a4
		goto d
	}
	cw = m.G31
	if d == cw {
		goto B
	}
	cx = m.G30
	if d == cx {
		goto B
	}
	cy = m.G5
	if d != cy {
		goto an
	}
B:
	cz = m.G31
	a8 = base.B2i32(d == cz)
ao:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8 != 0 {
		goto ap
	}
	if 1073741823 < q {
		goto C
	}
	a9 = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ad = 0
	ba = m.Env.PyLong_FromLong(m, ad)
	a = m.M
	if ba == ad {
		H = ac
		z = o
		I = ad
		goto d
	}
	f = ba
c:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = m.G36
	if cA != cB {
		goto aq
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb <= 1073741823 {
		goto ar
	}
	O = f
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k != 0 {
		goto as
	}
	b = 282
	goto a
D:
	if 1073741823 < ab {
		o = L
		goto f
	}
	a1 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		o = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = L
	goto f
ak:
	a0 = m.Env.PyNumber_Long(m, g)
	a = m.M
	if a0 != 0 {
		goto at
	}
	bz = g
	bA = 281
	goto z
al:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	ab = aZ
	L = g
	goto D
at:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = ct
	L = a0
	goto D
an:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto ao
	}
	H = ac
	z = o
	I = d
	goto d
ap:
	if 1073741823 < q {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto c
E:
	if 1073741823 < ae {
		O = N
		goto g
	}
	be = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		O = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	O = N
	goto g
aq:
	bd = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bd != 0 {
		goto au
	}
	R = f
	S = 281
	T = o
	goto y
ar:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	ae = bc
	N = f
	goto E
au:
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cC
	N = bd
	goto E
as:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bf {
		bg = af
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bf + 1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = cD
av:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bg
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		bi = ag
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = cE
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bi
	bj = 282
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[128])))
	bk = 0
	l = m.Env.PyObject_RichCompare(m, k, cG, bk)
	a = m.M
	if l == bk {
		J = bj
		K = k
		goto k
	}
	cH = m.G31
	if l == cH {
		goto F
	}
	cI = m.G30
	if l == cI {
		goto F
	}
	cJ = m.G5
	if l != cJ {
		goto ax
	}
F:
	cK = m.G31
	ah = base.B2i32(l == cK)
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ah < 0 {
		J = bj
		K = k
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if ah == 0 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cM = m.G17
	if ai != cM {
		goto az
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		w = r
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bp + 1
	cN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	D = cN
h:
	if D != 0 {
		w = D
		goto I
	}
	b = 285
	goto a
ax:
	cL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	ah = cL
	goto ay
I:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[129])))
	E = m.Env.PyUnicode_Concat(m, c0, w)
	a = m.M
	if E != 0 {
		goto aA
	}
	bz = w
	bA = 284
	goto z
az:
	cO = m.G36
	if ai == cO {
		cP = m.G36
		cQ = *(*int32)(unsafe.Add(a, uint32(cP)+44))
		cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		D = cR
		goto h
	}
	cS = m.G35
	if ai == cS {
		cT = m.G35
		cU = *(*int32)(unsafe.Add(a, uint32(cT)+44))
		cV = m.T0[cU].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		D = cV
		goto h
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[130])))
	cY = m.Env.PyObject_Format(m, r, cX)
	a = m.M
	D = cY
	goto h
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	c1 = m.G57
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	F = Fn7949(m, c2, c+8, -2147483647)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	P = 283
	if F == 0 {
		b = P
		goto a
	}
	aj = 0
	Fn7992(m, F, aj, aj, aj)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		b = P
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		b = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = P
	goto a
}
func Fn9259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bK, b, bL, P, Q, am, R, bM, bN, n, B, bO, bP, bQ, C int32
	var an, c, S, ao, bR, T, bS, t, ap, D, bT, bU, bV, aq, ar, as int32
	var bW, bX, bY, U, at, u, bZ, b0, au, av, aw, V, b1, b2, ax, b3 int32
	var b4, v, W, ay, az, aA, E, b5, X, o, b6, aB, Y, aC, Z, aD int32
	var b7, r, e, f, aE, aF, b8, aa, b9, w, aG, aH, ca, cb, cc, aI int32
	var g, cd, aJ, ce, aK, cf, cg, h, aL, aM, aN, ch, ab, ci, x, aO int32
	var aP, cj, ck, cl, aQ, i, cm, aR, cn, aS, co, cp, s, aT, aU, aV int32
	var cq, cr, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, cs, ba, ct, cu, ac, F, bb, bc, bd, p, be, bf, bg, bh, bi int32
	var bj, cv, G, q, k, cw, bk, cx, cy, cz, cA, cB, ad, bl, bm, ae int32
	var cC, bn, af, bo, cD, cE, ag, ah, ai, cF, H, cG, cH, z, aj, bp int32
	var bq, d, br, I, bs, bt, bu, bv, bw, bx, l, J, by, bz, bA, bB int32
	var j, K, bC, bD, L, bE, bF, bG, ak, bH, N, O, bI, bJ, A int32
	var cI int64
	_, _ = bQ, bV
	al = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bL = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == al {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 8845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 123923
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+123345, b)
	a = m.M
c:
	at = m.G1
	Fn8947(m, at+8825, 91, at+967)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
t:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		A = O
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		A = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = O
	goto e
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bG = m.G1
	Fn8947(m, bG+8825, j, bG+967)
	a = m.M
	ak = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == ak {
		A = ak
		goto e
	}
	N = bH
	O = ak
	goto t
u:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132])))
	au = m.Env.PyObject_HasAttrWithError(m, u, b0)
	a = m.M
	if au != -1 {
		goto N
	}
	l = 92
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		j = l
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		j = l
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		j = l
		goto a
	}
	bA = J
	bB = l
O:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	j = bB
	goto a
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto v
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, as, bX)
	a = m.M
	if bY != 0 {
		goto Q
	}
	j = 92
	goto a
R:
	if n == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[133])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[134])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if t == S {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	u = t
	goto u
r:
	if l2 != 1 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto k
s:
	R = 0
	bM = m.G1
	bN = Fn9245(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bM+8845, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN < R {
		goto R
	}
	if l2 != 0 {
		c = n
		goto k
	}
	if n != 0 {
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 8845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 123923
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+123345, b+32)
	a = m.M
	goto c
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto s
v:
	U = Fn8967(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		u = U
		goto u
	}
	j = 92
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
N:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if au != 0 {
		goto V
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	ax = 93
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	v = Fn8957(m, b4, b+68, -2147483647, V)
	a = m.M
	if v == V {
		j = ax
		goto a
	}
	W = 0
	Fn8996(m, v, W, W, W)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		j = ax
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	aA = 93
	if az == 0 {
		bA = v
		bB = aA
		goto O
	}
	j = aA
	goto a
V:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	X = b5
W:
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	if o == 0 {
		goto X
	}
	b6 = m.G5
	if o != b6 {
		goto Y
	}
X:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aB != 0 {
		X = aB
		goto W
	}
	Y = 0
	r = Y
	e = Y
	f = Y
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aa:
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[133])))
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[134])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b8, aa, b9)
	a = m.M
	if w == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
x:
	cd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[136])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aK == 0 {
		goto ac
	}
	cf = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = cf
ad:
	if h == 0 {
		bd = g
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[133])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[134])))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ab, ci)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	i = x
A:
	cm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[132])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aS == 0 {
		goto af
	}
	co = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	s = co
ag:
	if s == 0 {
		F = i
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aV = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if y == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if e == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cs = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ba {
		goto ai
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = ba + 1
ai:
	cu = m.G5
	N = c
	O = cu
	goto t
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ak:
	b7 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	r = o
	e = Z
	f = b7
	goto Z
d:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cv = m.G67
	G = 96
	if bj == 0 {
		d = G
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	if q == k {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if bk&67108864 == 0 {
		goto al
	}
	cx = Fn8965(m, q, k)
	a = m.M
	ag = cx
H:
	if ag == 0 {
		d = G
		goto b
	}
o:
	ah = m.G1
	Fn8947(m, ah+8825, 96, ah+967)
	a = m.M
	Fn8948(m, E, b+92, b+84, b+88)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	H = 98
	cG = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	z = Fn8957(m, cH, b+68, -2147483647, ai)
	a = m.M
	if z == ai {
		d = H
		goto b
	}
	aj = 0
	Fn8996(m, z, aj, aj, aj)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		d = H
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		d = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = H
b:
	br = *(*int32)(unsafe.Add(a, uint32(E)+92))
	I = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = r
	if I == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		l = d
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		l = d
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto f
g:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if p == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	p = bd
	goto g
J:
	bd = 0
	goto y
ab:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto am
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aH, cb)
	a = m.M
	if cc == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aI = Fn8967(m, aa)
	a = m.M
	if aI == 0 {
		goto J
	}
	g = aI
	goto x
ac:
	cg = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = cg
	goto ad
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		p = F
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		p = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = F
	goto g
K:
	F = 0
	goto B
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto an
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aP, ck)
	a = m.M
	if cl == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aQ = Fn8967(m, ab)
	a = m.M
	if aQ == 0 {
		goto K
	}
	i = aQ
	goto A
af:
	cp = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	s = cp
	goto ag
ah:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto d
al:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if -1 < cz {
		goto h
	}
	if -1 < bk {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cA&1073741824 == 0 {
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cB&64 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ad == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bl < 1 {
		d = G
		goto b
	}
	bm = bl
	ae = ad + 16
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cC == k {
		goto o
	}
	bn = bm + -1
	if bn == 0 {
		d = G
		goto b
	}
	bm = bn
	ae = ae + 4
	goto ap
h:
	cE = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ag = cE
	goto H
ao:
	af = q
aq:
	if af == 0 {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if bo != k {
		af = bo
		goto aq
	}
	goto o
ar:
	cD = m.G14
	ag = base.B2i32(k == cD)
	goto H
}
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, K, bv, u, ad, L, ae, N, af, O, ag, P, ah, Q, bw int32
	var bx, R, ai, S, aj, T, ak, U, al, v, by, bz, bA, V, bB, bC int32
	var am, an, W, ao, X, bD, ap, aq, Y, j, k, bE, bF, bG, bH, ar int32
	var as, at, bI, bJ, bK, w, bL, Z, bM, q, au, av, bN, bO, bP, aw int32
	var f, bQ, ax, bR, ay, bS, bT, g, x, az, bU, bV, aa, ab, aA, aB int32
	var aC, aD, l, r, aE, aF, aG, c, aH, aI, aJ, aK, bW, aL, bX, aM int32
	var bY, bZ, e, b0, b1, b2, b3, aN, aO, aP, aQ, aR, aS, aT, b4, aU int32
	var b5, aV, b6, b7, i, b8, aW, aX, b9, aY, ca, aZ, cb, cc, d, cd int32
	var ce, a0, y, a1, cf, cg, ch, ci, z, a2, a3, a4, a5, a6, a7, n int32
	var o, a8, a9, p, ba, cj, A, ac, bb, h, B, bc, bd, C, be, bf int32
	var D, bg, bh, E, bi, bj, s, F, ck, cl, cm, G, bk, bl, H, bm int32
	var bn, I, bo, bp, J, bq, br, bs, t int32
	var bt, cn, co int64
	_, _ = bA, cm
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	K = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	cn = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	if l3 == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto s
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 49160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30434
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, v+123345, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bs = m.G1
	Fn8947(m, bs+49126, 851, bs+967)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 49160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30434
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+123345, b+32)
	a = m.M
	goto c
L:
	s = k + 2
	goto a
M:
	s = k + 3
	goto a
f:
	at = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[133])))
	Z = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[143])))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, Z, bM)
	a = m.M
	if q == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		f = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	f = q
w:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[144])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto O
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	g = bS
P:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < x {
		goto x
	}
	az = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = m.G43
	if bU == bV {
		goto R
	}
	l = 0
	r = g
	aE = b + 80 | 4
	aF = -2147483644
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aG = 0
	c = Fn8957(m, r, aE, aF, aG)
	a = m.M
	if l == aG {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if c == 0 {
		goto o
	}
	bW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[145])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aM == 0 {
		goto T
	}
	bY = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	e = bY
U:
	if e != 0 {
		goto V
	}
	p = 853
b:
	ba = m.G1
	Fn8947(m, ba+49126, p, ba+967)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 0
	ac = cj
W:
	if 1073741823 < ac {
		h = A
		goto g
	}
	bb = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		h = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = h
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		t = h
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = h
	goto e
z:
	am = 0
	an = (am - l2) & 3
	if an == am {
		Y = l2
		goto X
	}
	W = b + 64 + l2<<2
	ao = an
	X = l2
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if bD == 0 {
		s = X
		goto a
	}
	ap = X + 1
	aq = ao + -1
	if aq != 0 {
		W = W + 4
		ao = aq
		X = ap
		goto Y
	}
	Y = ap
X:
	if uint32(l2+-1) < 3 {
		goto f
	}
	j = b + 64 + Y<<2
	k = Y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if bE == 0 {
		s = k
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bF != 0 {
		goto aa
	}
	s = k + 1
	goto a
I:
	V = 0
	bB = m.G1
	bC = Fn9245(m, l3, ad, b+80, V, b+64, l2, u, bB+49160, V)
	a = m.M
	if bC < V {
		goto c
	}
	goto z
s:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto f
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = 0
	bw = m.G1
	bx = Fn9245(m, l3, ad, b+80, Q, b+64, l2, u, bw+49160, Q)
	a = m.M
	if bx < Q {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto z
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto v
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bG == 0 {
		goto L
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bH == 0 {
		goto M
	}
	ar = 4
	as = k + ar
	if as != ar {
		j = j + 16
		k = as
		goto Z
	}
	goto f
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		p = o
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto b
A:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if aR == 0 {
		goto i
	}
	b4 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[145])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aV == 0 {
		goto aj
	}
	b6 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = b6
ak:
	if i != 0 {
		goto al
	}
	p = 854
	goto b
C:
	h = 0
	goto g
o:
	aQ = m.G1
	Fn8947(m, aQ+49126, 852, aQ+967)
	a = m.M
	goto C
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto am
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aw = Fn8967(m, Z)
	a = m.M
	if aw == 0 {
		goto o
	}
	f = aw
	goto w
O:
	bT = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	g = bT
	goto P
Q:
	if 1073741823 < x {
		goto D
	}
	aO = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aP = m.G1
	Fn8947(m, aP+49126, 852, aP+967)
	a = m.M
	goto C
R:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
an:
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	l = ab
	r = aa
	aE = b + 80
	aF = 5
	goto S
T:
	bZ = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	e = bZ
	goto U
V:
	b0 = m.G31
	if e == b0 {
		goto F
	}
	b1 = m.G30
	if e == b1 {
		goto F
	}
	b2 = m.G5
	if e != b2 {
		goto ap
	}
F:
	b3 = m.G31
	aR = base.B2i32(e == b3)
	goto A
ap:
	aN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aN {
		aR = aN
		goto A
	}
	n = e
	o = 853
	goto h
i:
	b9 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[146])))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aZ == 0 {
		goto aq
	}
	cb = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, w, aY)
	a = m.M
	d = cb
ar:
	if d != 0 {
		goto as
	}
	p = 855
	goto b
aj:
	b7 = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = b7
	goto ak
al:
	b8 = Fn9325(m, i)
	a = m.M
	if !(0 <= b8) {
		n = i
		o = 854
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
aq:
	cc = m.Env.PyObject_GetAttr(m, w, aY)
	a = m.M
	d = cc
	goto ar
as:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G20
	if cd != ce {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a0 <= y {
		goto G
	}
	if y <= a0>>1 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cf+y<<2))) = c
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 1073741823 {
		goto av
	}
	h = c
	goto g
at:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+80, int32(-2147483646), int32(0))
	a = m.M
	if z != 0 {
		goto aw
	}
	n = d
	o = 855
	goto h
G:
	cg = m.Env.PyList_Append(m, d, c)
	a = m.M
	if 0 <= cg {
		goto j
	}
	n = d
	o = 855
	goto h
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto j
av:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	A = c
	ac = a7
	goto W
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bD, b, d, e, bE, q, F, Z, aa, ao, ab, ap, ac, aq, bF int32
	var bG, ar, G, as, t, at, H, au, u, av, I, aw, v, ax, bH, ay int32
	var bI, az, w, aA, bJ, aB, bK, aC, x, aD, bL, J, aE, y, aF, bM int32
	var aG, bN, aH, z, aI, bO, aJ, bP, aK, A, aL, bQ, aM, bR, aN, B int32
	var bS, ad, bT, ae, bU, af, aO, ag, aP, ah, aQ, K, aR, L, aS, N int32
	var aT, bV, aU, bW, bX, bY, aV, bZ, b0, b1, O, aW, b2, r, b3, aX int32
	var b4, aY, b5, P, b6, b7, Q, b8, b9, ca, f, g, h, i, j, k int32
	var l, n, o, aZ, R, ai, aj, ak, a0, cb, a1, a2, S, cc, cd, a3 int32
	var a4, a5, a6, c, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, ce, C, cf, cg, ch, ci, cj, T, bk, bl, D, bm, bn, bo, bp int32
	var bq, br, p, al, U, bs, bt, bu, bv, bw, am, V, ck, cl, cm, W int32
	var an, X, bx, by, bz, bA, bB, bC, E int32
	var s, cn, co, cp, cq, cr, cs int64
	_, _, _ = ca, cc, cm
	Y = 0
	bD = m.G0
	b = bD - 176
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == Y {
		E = Y
		goto b
	}
	e = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	cn = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	F = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < F {
		W = F
		goto d
	}
	if Z == 0 {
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
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 54834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30434
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, Q+123345, b)
	a = m.M
	W = 0
d:
	an = W
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+128+an)))
	if X == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
e:
	bz = an + 4
	if bz != 48 {
		an = bz
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bC = m.G1
	Fn8947(m, bC+54800, 1759, bC+967)
	a = m.M
	E = Y
b:
	m.G0 = b + 176
	return E
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 54834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30434
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, V+123345, b+32)
	a = m.M
	W = F
	goto d
a:
	aZ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[156])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[157])))
	if a0 < 1 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cb != 72 {
		goto n
	}
	a1 = m.G1
	a2 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[157]))) = a2
	S = *(*int32)(unsafe.Add(a, uint32(a1+963908+a2<<2)+uint32(_consts[158])))
	base.MemoryFill(m, S, int32(0), int32(72))
	cc = m.Env.PyObject_Init(m, S, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, S)
	a = m.M
	c = S
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a7 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7 + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a9 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a9 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ba + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bh + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bi + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
G:
	ce = m.G2
	C = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[159])))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[160])))
	ch = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[162])))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[163])))
	T = Fn9271(m, cf, ce+5638, cg, c, ch, ci, cj)
	a = m.M
	if T == 0 {
		D = c
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		p = T
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl == 0 {
		bq = T
		br = c
		goto o
	}
	p = T
c:
	al = 0
H:
	U = *(*int32)(unsafe.Add(a, uint32(b+128+al)))
	if U == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	bu = al + 4
	if bu != 48 {
		al = bu
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		E = p
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		E = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = p
	goto b
i:
	if l2 != 3 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aO {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aP {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aR {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aR + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	bV = m.G30
	aU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aU {
		goto O
	}
	bW = m.G30
	*(*int32)(unsafe.Add(a, uint32(bW))) = aU + 1
O:
	bX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bX
	bY = m.G31
	aV = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aV {
		goto P
	}
	bZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aV + 1
P:
	b0 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b0
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[155])))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	b2 = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b2)))
	if r < 1073741824 {
		goto R
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
S:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
p:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	b6 = m.G30
	b7 = m.G31
	f = L
	g = P
	h = K
	i = O
	j = N
	k = b6
	l = b7
	n = P
	o = P
	goto a
j:
	bF = m.G1
	bG = Fn9245(m, l3, l1+l2<<2, b+64, d, b+128, l2, Z, bF+54834, 1)
	a = m.M
	if bG < 0 {
		W = F
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ar != 0 {
		t = ar
		goto T
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	t = G
T:
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if at != 0 {
		u = at
		goto V
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	u = H
V:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av != 0 {
		v = av
		goto X
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	v = I
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ax != 0 {
		w = ax
		goto Z
	}
	bH = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ay {
		goto aa
	}
	bI = m.G30
	*(*int32)(unsafe.Add(a, uint32(bI))) = ay + 1
aa:
	az = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	w = az
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA != 0 {
		x = aA
		goto ab
	}
	bJ = m.G31
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aB {
		goto ac
	}
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(bK))) = aB + 1
ac:
	aC = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	x = aC
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aD != 0 {
		y = aD
		goto ad
	}
	bL = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[155])))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aE + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	y = J
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aF != 0 {
		z = aF
		goto af
	}
	bM = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aG {
		goto ag
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG + 1
ag:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	z = aH
af:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aI != 0 {
		A = aI
		goto ah
	}
	bO = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aJ {
		goto ai
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aJ + 1
ai:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	A = aK
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aL != 0 {
		B = aL
		goto aj
	}
	bQ = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aM {
		goto ak
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM + 1
ak:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	B = aN
aj:
	if 2 < uint32(l2) {
		f = u
		g = B
		h = t
		i = y
		j = v
		k = w
		l = x
		n = z
		o = A
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bS != 0 {
		goto al
	}
	am = l2
	goto f
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	goto k
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	goto l
al:
	ad = l2 + 1
	if ad == 3 {
		f = u
		g = B
		h = t
		i = y
		j = v
		k = w
		l = x
		n = z
		o = A
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+128+ad<<2)))
	if bT == 0 {
		am = ad
		goto f
	}
	ae = l2 + 2
	if ae == 3 {
		f = u
		g = B
		h = t
		i = y
		j = v
		k = w
		l = x
		n = z
		o = A
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+128+ae<<2)))
	if bU == 0 {
		am = ae
		goto f
	}
	f = u
	g = B
	h = t
	i = y
	j = v
	k = w
	l = x
	n = z
	o = A
	goto a
ap:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	if 1073741821 < r {
		goto p
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = r + 3
	goto p
R:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	if r != 1073741823 {
		goto ap
	}
	goto S
o:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	p = bq
	goto c
g:
	bm = m.G1
	Fn8947(m, bm+54800, 1759, bm+967)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		p = 0
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	bp = 0
	if bo != 0 {
		p = bp
		goto c
	}
	bq = bp
	br = D
	goto o
n:
	cd = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a3 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a3 != 0 {
		c = a3
		goto t
	}
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		D = a4
		goto g
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	D = a6
	goto g
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bF, b, w, R, S, ai, T, aj, U, ak, V, al, bG, bH, am int32
	var bI, an, bJ, ao, j, ap, bK, aq, bL, ar, k, as, bM, at, bN, au int32
	var l, av, bO, aw, bP, ax, n, bQ, W, bR, X, bS, x, ay, Y, Z int32
	var az, aa, aA, ab, aB, bT, aC, bU, aD, aE, bV, i, bW, aF, bX, aG int32
	var bY, y, o, bZ, aH, aI, b0, b1, b2, p, q, r, s, aJ, f, aK int32
	var b3, b4, b5, z, aL, aM, aN, aO, aP, b6, ac, b7, t, aQ, aR, b8 int32
	var b9, ca, aS, d, cb, cc, ad, ae, aT, aU, aV, aW, e, c, aX, aY int32
	var cd, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, af, a9, ba, h int32
	var bb, u, A, bc, bd, B, be, bf, C, bg, bh, D, bi, bj, E, bk int32
	var bl, F, bm, bn, G, bo, bp, ag, H, ce, cf, cg, I, bq, br, J int32
	var bs, bt, K, bu, bv, L, bw, bx, N, by, bz, O, bA, bB, P, bC int32
	var bD, bE, v int32
	var ah, ch, ci, cj, ck int64
	_, _, _ = bZ, b2, cg
	Q = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	w = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	if l3 == Q {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7582
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	bZ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto K
	}
	aH = o + 6331
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if l2 < 3 {
		goto M
	}
	aI = 4
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+123345, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bE = m.G1
	Fn10781(m, bE+7479, 69, bE+933)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 7582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+123345, b+32)
	a = m.M
	goto e
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK + 1
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	z = m.Env.PyObject_VectorcallMethod(m, b5, b+96, int32(-2147483646), int32(0))
	a = m.M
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
	if z != 0 {
		goto P
	}
	h = 71
a:
	bb = m.G1
	Fn10781(m, bb+7479, h, bb+933)
	a = m.M
	u = 0
Q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		v = u
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		v = u
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		v = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = u
	goto d
u:
	switch l2 + -3 {
	case 0:
		Y = Q
		goto A
	case 1:
		goto R
	default:
		goto J
	}
v:
	bG = m.G1
	bH = Fn10947(m, l3, l1+l2<<2, b+96, b+64, l2, R, bG+7582)
	a = m.M
	if bH < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am != 0 {
		j = am
		goto S
	}
	bI = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < an {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an + 1
T:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	j = ao
S:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap != 0 {
		k = ap
		goto U
	}
	bK = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aq {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aq + 1
V:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	k = ar
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as != 0 {
		l = as
		goto W
	}
	bM = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < at {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = at + 1
X:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	l = au
W:
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av != 0 {
		n = av
		goto Y
	}
	bO = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aw {
		goto Z
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aw + 1
Z:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	n = ax
Y:
	if 2 < uint32(l2) {
		p = n
		q = j
		r = k
		s = l
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bQ != 0 {
		goto aa
	}
	ag = l2
	goto l
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	goto x
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto y
aa:
	W = l2 + 1
	if W == 3 {
		p = n
		q = j
		r = k
		s = l
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+64+W<<2)))
	if bR == 0 {
		ag = W
		goto l
	}
	X = l2 + 2
	if X == 3 {
		p = n
		q = j
		r = k
		s = l
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if bS == 0 {
		ag = X
		goto l
	}
	p = n
	q = j
	r = k
	s = l
	goto b
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if Y != 0 {
		aE = Y
		goto ai
	}
	bT = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aC {
		goto aj
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aC + 1
aj:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = aD
ai:
	bV = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bV)))
	if i < 1073741824 {
		goto ak
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
al:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
B:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	p = y
	q = aE
	r = y
	s = y
	goto b
R:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Y = x
	goto A
an:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	if 1073741821 < i {
		goto B
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = i + 3
	goto B
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	if i != 1073741823 {
		goto an
	}
	goto al
K:
	aH = o + 7301
	goto L
M:
	aI = 3
	goto N
P:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[169])))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[170])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b6, ac, b7)
	a = m.M
	if t == 0 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		d = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	d = t
D:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G43
	if cb == cc {
		goto ap
	}
	e = d
	c = 0
	aX = b + 96 | 4
	aY = -2147483642
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	cd = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[171])))
	if g == 0 {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
as:
	a0 = m.Env.PyObject_Vectorcall(m, e, aX, aY, g)
	a = m.M
	if c == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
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
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if a0 != 0 {
		u = a0
		goto Q
	}
	h = 72
	goto a
ao:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto G
	}
	b8 = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aR, b9)
	a = m.M
	if ca != 0 {
		goto at
	}
	h = 72
	goto a
G:
	aS = Fn10802(m, ac)
	a = m.M
	if aS != 0 {
		d = aS
		goto D
	}
	h = 72
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT + 1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	e = ad
	c = ae
	aX = b + 96
	aY = 7
	goto aq
ar:
	if c == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	af = 72
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		h = af
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		h = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = af
	goto a
}
func Fn10968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, by, b, e, j, I, J, al, K, am, L, an, N, ao, O, ap int32
	var P, aq, Q, ar, R, as, S, at, bz, bA, bB, bC, au, bD, bE, bF int32
	var bG, av, bH, bI, bJ, bK, T, aw, bL, U, ax, ay, k, az, f, aA int32
	var bM, aB, bN, aC, g, bO, V, bP, W, bQ, X, aD, Y, aE, Z, aF int32
	var aa, aG, ab, aH, ac, aI, ad, aJ, ae, aK, af, aL, bR, bS, aM, bT int32
	var bU, bV, bW, aN, bX, bY, bZ, b0, ag, aO, b1, ah, aP, aQ, l, aR int32
	var ai, aS, b2, aT, b3, aU, h, b4, aV, aW, b5, b6, b7, c, d, b8 int32
	var b9, ca, cb, cc, cd, ce, n, o, aX, aY, p, aZ, a0, q, a1, a2 int32
	var r, a3, a4, s, a5, a6, t, a7, a8, u, a9, ba, v, bb, bc, w int32
	var bd, be, aj, x, cf, cg, ch, y, bf, bg, z, bh, bi, A, bj, bk int32
	var B, bl, bm, C, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, G int32
	var bv, bw, bx, i int32
	var H, ci, cj, ck, cl, cm int64
	_, _, _ = b4, b7, ch
	ak = 0
	by = m.G0
	b = by - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	e = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ak {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 50469
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	b4 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto N
	}
	aV = h + 6331
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 3 {
		goto P
	}
	aW = 9
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, h+123345, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	bx = m.G1
	Fn10781(m, bx+50423, 168, bx+933)
	a = m.M
	i = 0
c:
	m.G0 = b + 160
	return i
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 50469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, x+123345, b+32)
	a = m.M
	goto d
a:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = Fn10969(m, b8, b9, ca, cb, cc, cd, ce, c, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if w == 0 {
		i = n
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		i = n
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		i = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = n
	goto c
v:
	switch l2 + -3 {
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
		goto R
	default:
		goto M
	}
w:
	bz = m.G1
	bA = Fn10947(m, l3, l1+l2<<2, b+64, b+112, l2, I, bz+50469)
	a = m.M
	if bA < 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		goto S
	}
	bC = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < au {
		goto T
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = au + 1
T:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
S:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		goto U
	}
	bG = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < av {
		goto V
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = av + 1
V:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bJ != 0 {
		goto W
	}
	bK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[177])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
W:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay != 0 {
		f = ay
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	f = k
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA != 0 {
		g = aA
		goto ac
	}
	bM = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aB {
		goto ad
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aB + 1
ad:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	g = aC
ac:
	if 2 < uint32(l2) {
		c = f
		d = g
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bO != 0 {
		goto ae
	}
	aj = l2
	goto m
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto w
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto x
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	goto y
A:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	goto z
B:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto A
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto B
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	goto C
E:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	goto D
L:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	goto E
ae:
	V = l2 + 1
	if V == 3 {
		c = f
		d = g
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+112+V<<2)))
	if bP == 0 {
		aj = V
		goto m
	}
	W = l2 + 2
	if W == 3 {
		c = f
		d = g
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+112+W<<2)))
	if bQ == 0 {
		aj = W
		goto m
	}
	c = f
	d = g
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bR != 0 {
		goto ar
	}
	bS = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aM {
		goto as
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aM + 1
as:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV != 0 {
		goto at
	}
	bW = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aN {
		goto au
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aN + 1
au:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bZ != 0 {
		goto av
	}
	b0 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[177])))
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
av:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b1 != 0 {
		goto ax
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ != 0 {
		ai = aQ
		goto az
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	ai = l
az:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS != 0 {
		c = ai
		d = aS
		goto a
	}
	b2 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aT {
		goto aB
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aT + 1
aB:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	c = ai
	d = aU
	goto a
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto F
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	goto G
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	goto H
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	goto I
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	goto J
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	goto K
N:
	aV = h + 7301
	goto O
P:
	aW = 3
	goto Q
}
func Fn11895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, S, bz, F, G, T, H, U, I, bA, bB, V, bC, W, bD int32
	var X, J, bE, u, bF, bG, bH, v, Y, Z, w, aa, K, L, ab, bI int32
	var ac, bJ, ad, o, bK, ae, c, bL, af, bM, bN, p, bO, ag, ah, ai int32
	var bP, bQ, bR, x, aj, ak, al, bS, bT, am, an, ao, ap, bU, bV, g int32
	var aq, ar, bW, bX, bY, bZ, as, at, au, av, aw, ax, ay, az, b0, aA int32
	var b1, aB, b2, b3, d, aC, b4, b5, q, N, aD, aE, aF, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, aG, aH, ce, r, j, aI, aJ, cf, aK, cg, aL int32
	var ch, ci, aM, aN, aO, cj, aP, ck, aQ, cl, cm, s, aR, aS, cn, co int32
	var aT, cp, aU, cq, cr, f, aV, cs, k, aW, ct, cu, h, aX, aY, aZ int32
	var a0, a1, a2, O, P, Q, R, y, z, A, a3, a4, l, n, a5, a6 int32
	var cv, cw, cx, cy, a7, a8, a9, ba, bb, bc, bd, cz, be, cA, bf, cB int32
	var cC, cD, cE, bg, cF, bh, cG, bi, cH, cI, bj, bk, bl, bm, B, C int32
	var bn, bo, bp, bq, e, br, i, D, bs, bt, E, bu, bv, t int32
	var cJ, cK, cL, bw, bx int64
	var cM float64
	_, _, _ = bH, bO, bR
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	cJ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56272
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	ag = p + 6331
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto K
	}
	ah = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto M
	}
	ai = p + 30434
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, p+123345, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	al = m.G1
	Fn11698(m, al+56141, 192, al+1714)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
n:
	an = 0
	if an <= am {
		goto O
	}
	e = 214
a:
	br = m.G1
	Fn11698(m, br+56141, e, br+1714)
	a = m.M
	i = an
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		t = i
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto e
P:
	bS = m.G30
	bT = m.Env.PyObject_SetAttr(m, c, ae, bS)
	a = m.M
	am = bT
	goto n
f:
	bK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[180])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if af == 0 {
		goto P
	}
	bM = m.G30
	bN = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, bM)
	a = m.M
	am = bN
	goto n
k:
	switch l2 + -1 {
	case 0:
		K = 0
		goto o
	case 1:
		goto Q
	default:
		goto H
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
l:
	I = 0
	bA = m.G1
	bB = Fn11866(m, l3, l1+l2<<2, b+56, I, b+72, l2, F, bA+56272, I)
	a = m.M
	if bB < I {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V != 0 {
		J = V
		goto R
	}
	bC = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < W {
		goto S
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	J = X
R:
	if l2 != 0 {
		o = J
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE != 0 {
		o = J
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 56272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, u+123345, b+32)
	a = m.M
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto l
G:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if K != 0 {
		o = K
		goto f
	}
	bI = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ac {
		goto W
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ac + 1
W:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	o = ad
	goto f
Q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	K = w
	goto o
I:
	ag = p + 7301
	goto J
K:
	ah = 1
	goto L
M:
	ai = p + 123923
	goto N
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
Y:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if g == 0 {
		e = 215
		goto a
	}
	bW = m.G31
	if g == bW {
		goto q
	}
	bX = m.G30
	if g == bX {
		goto q
	}
	bY = m.G5
	if g != bY {
		goto Z
	}
q:
	bZ = m.G31
	au = base.B2i32(g == bZ)
aa:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if au == 0 {
		goto ab
	}
	ax = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		i = ax
		goto b
	}
	az = m.G30
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	i = az
	goto b
s:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	e = bp
	goto a
t:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		e = B
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		e = B
		goto a
	}
	bp = B
	bq = C
	goto s
u:
	cz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[185])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bf == 0 {
		goto ac
	}
	cB = m.G31
	cC = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, cB)
	a = m.M
	bg = cC
ad:
	if 0 <= bg {
		goto ae
	}
	e = 230
	goto a
af:
	cv = m.G31
	if h == cv {
		goto v
	}
	cw = m.G30
	if h == cw {
		goto v
	}
	cx = m.G5
	if h != cx {
		goto ag
	}
v:
	cy = m.G31
	a8 = base.B2i32(h == cy)
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if a8 == 0 {
		goto u
	}
	bb = m.G31
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		i = bb
		goto b
	}
	bd = m.G31
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	i = bd
	goto b
g:
	if n == 0 {
		e = l
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		e = l
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 == 0 {
		bp = l
		bq = n
		goto s
	}
	e = l
	goto a
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		l = y
		n = A
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		l = y
		n = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = y
	n = A
	goto g
y:
	if Q == 0 {
		l = P
		n = R
		goto g
	}
	y = P
	z = Q
	A = R
	goto x
Z:
	as = 0
	at = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if as <= at {
		au = at
		goto aa
	}
	P = 215
	Q = g
	R = as
	goto y
ab:
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[182])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aB == 0 {
		goto ai
	}
	b2 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	d = b2
aj:
	if d != 0 {
		goto ak
	}
	e = 217
	goto a
ai:
	b3 = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	d = b3
	goto aj
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = m.G36
	b5 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[183])))
	if aC != b4 {
		goto al
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N&1 == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		j = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	j = q
z:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[182])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aL == 0 {
		goto an
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, j)
	a = m.M
	aM = ch
ao:
	if 0 <= aM {
		goto ap
	}
	B = 217
	C = j
	goto t
c:
	if r != 0 {
		j = r
		goto z
	}
	y = 217
	z = d
	A = 0
	goto x
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE != 0 {
		goto ar
	}
	aH = aG
as:
	ce = m.Env.PyLong_FromLong(m, aH+1)
	a = m.M
	r = ce
	goto c
al:
	cb = m.G35
	if aC != cb {
		goto at
	}
	cM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cc = m.Env.PyFloat_FromDouble(m, base.F64_add(cM, float64(1)))
	a = m.M
	r = cc
	goto c
am:
	aE = N & 2
	aF = int32(uint32(N) >> 3)
	if aF == 1 {
		goto aq
	}
	if aF != 2 {
		goto au
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bw = cK<<30 | cL
	if aE != 0 {
		goto av
	}
	bx = bw
aw:
	b6 = m.Env.PyLong_FromLongLong(m, bx+1)
	a = m.M
	r = b6
	goto c
au:
	b7 = m.G36
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	r = ca
	goto c
av:
	bx = 0 - bw
	goto aw
at:
	cd = m.Env.PyNumber_InPlaceAdd(m, d, q)
	a = m.M
	r = cd
	goto c
ar:
	aH = 0 - aG
	goto as
an:
	ci = m.Env.PyObject_SetAttr(m, c, aK, j)
	a = m.M
	aM = ci
	goto ao
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cj = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[184])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aQ == 0 {
		goto ax
	}
	cl = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	s = cl
ay:
	if s != 0 {
		goto az
	}
	e = 223
	goto a
ax:
	cm = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	s = cm
	goto ay
az:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cn = m.G5
	if s == cn {
		goto u
	}
	co = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[184])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aU == 0 {
		goto aA
	}
	cq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	f = cq
aB:
	if f != 0 {
		goto aC
	}
	e = 224
	goto a
aA:
	cr = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	f = cr
	goto aB
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cs = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[187])))
	if k != 0 {
		goto aE
	}
	O = f
aF:
	P = 224
	Q = O
	R = O
	goto y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
aG:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[188])))
	h = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), k)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if h != 0 {
		goto af
	}
	O = 0
	goto aF
ag:
	a7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto ah
	}
	B = 224
	C = h
	goto t
ac:
	cD = m.G31
	cE = m.Env.PyObject_SetAttr(m, c, be, cD)
	a = m.M
	bg = cE
	goto ad
ae:
	cF = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[186])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bi == 0 {
		goto aH
	}
	cH = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, o)
	a = m.M
	bj = cH
aI:
	if 0 <= bj {
		goto aJ
	}
	e = 231
	goto a
aH:
	cI = m.Env.PyObject_SetAttr(m, c, bh, o)
	a = m.M
	bj = cI
	goto aI
aJ:
	bk = m.G31
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		i = bk
		goto b
	}
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	i = bm
	goto b
}
func Fn11939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, bR, b, c, bS, bT, ar, X, bU, bV, bW, bX, Y, o, bY, as int32
	var Z, at, aa, au, bZ, v, w, x, b0, av, ab, b1, aw, b2, b3, e int32
	var ax, ay, b4, b5, y, az, ac, aA, aB, aC, aD, aE, aF, aG, b6, K int32
	var aH, aI, ad, ae, af, aJ, aK, ag, z, A, B, aL, aM, aN, aO, aP int32
	var aQ, aR, b7, b8, b9, ca, j, ah, ai, cb, aS, cc, aT, cd, L, p int32
	var q, aj, aU, ak, ce, aV, cf, cg, d, al, aW, aX, ch, ci, C, am int32
	var aY, aZ, a0, cj, ck, cl, cm, cn, co, cp, cq, cr, r, a1, a2, G int32
	var a3, a4, a5, H, cs, ct, cu, cv, a6, a7, a8, a9, cw, ba, f, bb int32
	var an, cx, cy, ao, bc, bd, be, cz, ap, N, bf, bg, D, k, bh, bi int32
	var cA, bj, aq, cB, bk, cC, cD, bl, bm, bn, bo, bp, E, O, P, cE int32
	var cF, Q, bq, br, bs, bt, bu, bv, I, s, t, u, bw, R, bx, by int32
	var bz, bA, bB, bC, S, T, g, h, i, U, bD, bE, l, n, J, V int32
	var bF, bG, W, bH, bI, bJ, bK, bL, bM, cG, bN, cH, bO int32
	var cI, cJ, bP, bQ int64
	var cK float64
	_ = cF
	F = 0
	bR = m.G0
	b = bR - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bS {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bO = F
	}
L:
	m.G0 = b + 32
	return bO
y:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bO = cH
	goto L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	goto y
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == 0 {
		goto b
	}
	bN = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, bN+77882, J, bN+1714)
	a = m.M
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		l = g
		n = h
		J = i
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		l = g
		n = h
		J = i
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		l = g
		n = h
		J = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = g
	n = h
	J = i
	goto c
e:
	g = 0
	h = S
	i = T
	goto a
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = L
	if R == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if p == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if q == 0 {
		g = s
		h = t
		i = u
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		g = s
		h = t
		i = u
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		g = s
		h = t
		i = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = s
	h = t
	i = u
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[189])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if bk == 0 {
		goto M
	}
	cC = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, aq, bj, k)
	a = m.M
	bl = cC
N:
	bm = 0
	if bm <= bl {
		goto O
	}
	s = k
	t = bm
	u = al
	goto f
d:
	if D == 0 {
		s = aW
		t = d
		u = al
		goto f
	}
	k = D
	goto n
A:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
Q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	ao = m.Env.PyObject_VectorcallMethod(m, cy, b+8, int32(-2147483647), an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if ao != 0 {
		ap = ao
		goto o
	}
	l = an
	n = 0
	J = 639
	goto c
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aZ != 0 {
		goto S
	}
	a9 = a8
T:
	cw = m.Env.PyLong_FromLong(m, a9+1)
	a = m.M
	D = cw
	goto d
U:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = m.G31
	if H == cs {
		goto C
	}
	ct = m.G30
	if H == ct {
		goto C
	}
	cu = m.G5
	if H != cu {
		goto V
	}
C:
	cv = m.G31
	ba = base.B2i32(H == cv)
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if r == 0 {
		S = ai
		T = ah
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	Fn11732(m, r, G, G, G)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	g = a5
	h = G
	i = ah
	goto a
W:
	cr = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	r = cr
	goto D
g:
	aj = m.G1
	Fn11698(m, aj+77847, 632, aj+1714)
	a = m.M
	Fn11877(m, l1, b+24, b+16, b+20)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[189])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aV == 0 {
		goto X
	}
	cf = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ak, aU)
	a = m.M
	d = cf
Y:
	al = 634
	aW = 0
	if d != 0 {
		goto Z
	}
	s = aW
	t = 0
	u = al
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	if A == aL {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if z == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if B == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = m.G5
	if b7 != b8 {
		goto U
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[191])))
	j = Fn11685(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ah = 638
	ai = 0
	if j == ai {
		S = ai
		T = ah
		goto e
	}
	cb = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[192])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aT == 0 {
		goto W
	}
	cd = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	r = cd
	goto D
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ
	if l2 == aJ {
		L = ad
		p = ae
		q = af
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		ag = l2
		z = ad
		A = ae
		B = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	ag = l2
	z = ad
	A = ae
	B = af
	goto p
J:
	bT = m.G5
	if l2 == bT {
		goto aa
	}
	ar = 627
	X = 0
	if l2 == X {
		S = X
		T = ar
		goto e
	}
	bU = m.G1
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+78268)
	a = m.M
	S = X
	T = ar
	goto e
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = bX
ab:
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o == 0 {
		goto ac
	}
	bY = m.G5
	if o != bY {
		goto ad
	}
ac:
	as = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if as != 0 {
		Y = as
		goto ab
	}
	Z = 0
	v = Z
	w = Z
	x = Z
ae:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[193])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == 0 {
		goto af
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, ab, av)
	a = m.M
	e = b2
ag:
	if e == 0 {
		L = v
		p = w
		q = x
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ah:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	y = m.Env.PyObject_VectorcallMethod(m, b5, b+8, int32(-2147483647), ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az < 1073741824 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
t:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if y == aD {
		L = v
		p = w
		q = x
		goto g
	}
	aE = Fn11913(m, l0, y, b+28)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto G
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if aE == 1 {
		goto aj
	}
	if aE != 0 {
		L = v
		p = w
		q = x
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ag = b6
	z = v
	A = w
	B = x
	goto p
ad:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at + 1
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
al:
	bZ = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	v = o
	w = aa
	x = bZ
	goto ae
af:
	b3 = m.Env.PyObject_GetAttr(m, ab, av)
	a = m.M
	e = b3
	goto ag
ai:
	ac = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aB = ac
an:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto t
am:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA
	goto an
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto y
X:
	cg = m.Env.PyObject_GetAttr(m, ak, aU)
	a = m.M
	d = cg
	goto Y
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G36
	ci = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[183])))
	if aX != ch {
		goto ao
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am&1 == 0 {
		goto ap
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		k = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	k = C
	goto n
ao:
	co = m.G35
	if aX != co {
		goto aq
	}
	cK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cp = m.Env.PyFloat_FromDouble(m, base.F64_add(cK, float64(1)))
	a = m.M
	D = cp
	goto d
ap:
	aZ = am & 2
	a0 = int32(uint32(am) >> 3)
	if a0 == 1 {
		goto R
	}
	if a0 != 2 {
		goto ar
	}
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bP = cI<<30 | cJ
	if aZ != 0 {
		goto as
	}
	bQ = bP
at:
	cj = m.Env.PyLong_FromLongLong(m, bQ+1)
	a = m.M
	D = cj
	goto d
ar:
	ck = m.G36
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	D = cn
	goto d
as:
	bQ = 0 - bP
	goto at
aq:
	cq = m.Env.PyNumber_InPlaceAdd(m, d, C)
	a = m.M
	D = cq
	goto d
V:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if a6 <= a7 {
		ba = a7
		goto A
	}
	g = 0
	h = a6
	i = 639
	goto a
S:
	a9 = 0 - a8
	goto T
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	if N == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
P:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(be <= 1073741823) {
		ap = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = cz
	goto o
M:
	cD = m.Env.PyObject_SetAttr(m, aq, bj, k)
	a = m.M
	bl = cD
	goto N
O:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bp = m.Env.PyThreadState_Get(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P == 0 {
		goto I
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cE == E {
		goto I
	}
	cF = m.Env.PyException_SetTraceback(m, P, E)
	a = m.M
I:
	Q = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = P
	if Q == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto x
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	s = I
	t = I
	u = 635
	goto f
}
func Fn11979(m *base.Module) int32 {
	a := m.M
	var f, c, i, x, U, o, p, q, r, s, t, b, y, z, A, B int32
	var C, D, E, F, u, V, v, g, G, e, H, I, J, w, K, j int32
	var L, k, l, n, N, O, d, P, Q, h, W, R, S, T int32
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		return -1
	}
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	b = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[206]))) = h
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	T = -1
g:
	return T
e:
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	E = m.Env.PyDict_SetDefault(m, f, b, b)
	a = m.M
	if E != 0 {
		goto n
	}
	d = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		h = d
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = d
	goto b
n:
	F = 0
	if i == F {
		e = F
		goto c
	}
	u = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	v = V<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, u, v)
	a = m.M
	if g == u {
		d = u
		goto a
	}
	G = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if G != 0 {
		goto o
	}
	l = g
	n = 0
p:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		d = n
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
c:
	H = 1
	I = 0
	J = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204])))
	if e != 0 {
		goto q
	}
	K = w
r:
	j = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[205])))
	if i != 0 {
		goto s
	}
	L = w
t:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, H, H, I, int32(6), I, int32(143), K, j, j, E, j, j, U, x, x, int32(12), L, w)
	a = m.M
	if k == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
u:
	if e == 0 {
		d = k
		goto a
	}
	l = e
	n = k
	goto p
o:
	if v == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, G, int32(0), v)
	e = g
	goto c
q:
	K = e
	goto r
s:
	L = i
	goto t
f:
	T = 0
	goto g
}
func Fn12608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, p, bO, W, X, aj, Y, ak, Z, al, aa, bP, bQ, am, bR int32
	var an, bS, ao, u, ap, bT, aq, bU, ar, v, as, bV, at, bW, au, w int32
	var av, bX, aw, bY, ax, x, ay, bZ, az, b0, aA, y, aB, b1, aC, b2 int32
	var aD, z, b3, ab, b4, A, aE, ac, ad, aF, ae, aG, b5, aH, b6, aI int32
	var aJ, b7, g, b8, aK, aL, b9, aM, ca, cb, aN, af, cc, cd, aO, q int32
	var ce, aP, aQ, cf, cg, ch, ci, cj, ag, ck, cl, h, i, j, k, l int32
	var n, o, aR, B, ah, ai, aS, cm, aT, aU, d, cn, co, aV, aW, aX int32
	var aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, cp, r, cq, cr, cs, ct int32
	var cu, C, a7, a8, s, a9, ba, bb, bc, bd, be, e, D, bf, bg, E int32
	var bh, bi, F, bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br int32
	var bs, K, bt, bu, bv, L, cv, cw, cx, N, bw, bx, O, by, bz, P int32
	var bA, bB, Q, bC, bD, R, bE, bF, S, bG, bH, T, bI, bJ, U, bK int32
	var bL, bM, t int32
	var V, cy, cz, cA, cB, f int64
	_, _, _, _ = ce, ch, cn, cx
	bN = m.G0
	b = bN - 144
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	p = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	cy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50400
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	ce = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aP = q + 6331
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto I
	}
	aQ = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, q+123345, b)
	a = m.M
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if T == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if U == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bM = m.G1
	Fn12445(m, bM+50357, 223, bM+903)
	a = m.M
	t = 0
b:
	m.G0 = b + 144
	return t
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 50400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30434
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, L+123345, b+32)
	a = m.M
	goto e
c:
	aR = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[212])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[213])))
	if aS < 1 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cm != 60 {
		goto z
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[213]))) = aU
	d = *(*int32)(unsafe.Add(a, uint32(aT+991460+aU<<2)+2560))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	cn = m.Env.PyObject_Init(m, d, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a2 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
S:
	cp = m.G2
	r = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	C = Fn12597(m, cq, cp+7694, cr, c, cs, ct, cu)
	a = m.M
	if C == 0 {
		s = c
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		e = C
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 == 0 {
		bd = C
		be = c
		goto A
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K == 0 {
		t = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		t = e
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = e
	goto b
B:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	if 1073741823 < ag {
		goto T
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ag + 1
T:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	i = h
	j = aJ
	k = h
	l = h
	n = h
	o = h
	goto c
C:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ag = cj
	goto B
u:
	switch l2 + -2 {
	case 0:
		ac = 0
		goto D
	case 1:
		goto U
	default:
		goto F
	}
v:
	aa = 0
	bP = m.G1
	bQ = Fn12564(m, l3, l1+l2<<2, b+64, aa, b+112, l2, W, bP+50400, aa)
	a = m.M
	if bQ < aa {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		u = am
		goto V
	}
	bR = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an {
		goto W
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = an + 1
W:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	u = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap != 0 {
		v = ap
		goto X
	}
	bT = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aq {
		goto Y
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	v = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 0 {
		w = as
		goto Z
	}
	bV = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < at {
		goto aa
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	w = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		x = av
		goto ab
	}
	bX = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aw {
		goto ac
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	x = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		y = ay
		goto ad
	}
	bZ = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < az {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	y = aA
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB != 0 {
		z = aB
		goto af
	}
	b1 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aC {
		goto ag
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aC + 1
ag:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	z = aD
af:
	if 1 < uint32(l2) {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b3 == 0 {
		bv = l2
		goto y
	}
	ab = l2 + 1
	if ab == 2 {
		i = z
		j = u
		k = v
		l = w
		n = x
		o = y
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if b4 == 0 {
		bv = ab
		goto y
	}
	i = z
	j = u
	k = v
	l = w
	n = x
	o = y
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto w
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto x
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		aJ = ac
		goto am
	}
	b5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aH {
		goto an
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aH + 1
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = aI
am:
	b7 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	if g < 1073741824 {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
ap:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	af = b9
aq:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	if 1073741823 < af {
		goto C
	}
	cd = m.G5
	aO = af + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aO
	ag = aO
	goto B
U:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ac = A
	goto D
as:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	if g < 1073741822 {
		goto at
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	goto C
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	if g != 1073741823 {
		goto as
	}
	goto ap
at:
	cb = m.G5
	aN = g + 3
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	af = aN
	goto aq
G:
	aP = q + 7301
	goto H
I:
	aQ = 2
	goto J
A:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bd
	goto d
m:
	a9 = m.G1
	Fn12445(m, a9+50357, 223, a9+903)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		e = 0
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	bc = 0
	if bb != 0 {
		e = bc
		goto d
	}
	bd = bc
	be = s
	goto A
z:
	co = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aV = m.T0[co].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto K
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		s = aW
		goto m
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	s = aY
	goto m
}
func Fn14088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, bD, b, c, bE, bF, af, bG, bH, bI, bJ, r, ag, bK, bL, bM int32
	var ah, ai, bN, bO, k, aj, ak, al, x, bP, am, an, t, bQ, ao, ap int32
	var bR, bS, aq, d, bT, ar, as, u, at, au, av, H, bU, aw, v, bV int32
	var I, P, ax, ay, az, aA, y, D, aB, aC, aD, E, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, bW, Q, w, bX, aN, R, aO, S, aP, bY, g int32
	var h, i, bZ, b0, aQ, b1, b2, b3, b4, j, aR, b5, T, b6, aS, b7 int32
	var b8, U, b9, ca, cb, cc, aT, F, aU, aV, aW, aX, aY, aZ, cd, J int32
	var a0, a1, V, W, X, Y, a2, Z, z, aa, l, A, a3, K, a4, a5 int32
	var a6, a7, a8, a9, ba, ce, bb, cf, bc, cg, bd, ch, ci, cj, be, ck int32
	var cl, cm, cn, B, bf, bg, bh, bi, co, cp, bj, bk, n, s, o, e int32
	var p, ab, bl, cq, cr, cs, G, q, bm, bn, bo, bp, ct, cu, cv, cw int32
	var cx, ac, bq, br, cy, cz, cA, cB, ad, cC, ae, cD, cE, bs, bt, cF int32
	var f, L, bu, bv, N, bw, bx, O, by, bz, cG, bA, cH, bB int32
	var bC int64
	_, _ = bM, b3
	C = 0
	bD = m.G0
	b = bD - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bE {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bB = C
	}
H:
	m.G0 = b + 48
	return bB
p:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = cH
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13817(m, l0)
	a = m.M
	goto p
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == 0 {
		goto c
	}
	Fn14073(m, 0)
	a = m.M
	bA = m.G1
	Fn13806(m, bA+39165, f, bA+2798)
	a = m.M
	goto c
b:
	Fn13761(m, s)
	a = m.M
	ab = 0
	Fn13761(m, ab)
	a = m.M
	Fn13761(m, ab)
	a = m.M
	bl = m.G1
	Fn13806(m, bl+39128, 102, bl+2798)
	a = m.M
	Fn14074(m, l1, b+36, b+40, b+32)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs
	G = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if G == ab {
		goto h
	}
	q = Fn13843(m, e, G, 0)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if q == 0 {
		goto h
	}
	ct = m.G31
	if q == ct {
		goto s
	}
	cu = m.G30
	if q == cu {
		goto s
	}
	cv = m.G5
	if q != cv {
		goto I
	}
s:
	cw = m.G31
	ac = base.B2i32(q == cw)
J:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if ac < 0 {
		goto h
	}
	if ac != 0 {
		goto K
	}
	cy = m.Env.PyThreadState_Get(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn13834(m, cy, cz, cA, cB)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
h:
	Fn14086(m, l1, n, o, p)
	a = m.M
	f = 101
	goto a
i:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		f = x
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = x
	goto a
L:
	co = m.G4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetObject(m, cp, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto i
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aa
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	if K == a4 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	if l == bb {
		goto d
	}
	cf = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[219])))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if bd != 0 {
		goto M
	}
	ch = m.Env.PyObject_Call(m, l, bc, int32(0))
	a = m.M
	B = ch
u:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if B != 0 {
		goto N
	}
	f = 101
	goto a
G:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bC
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bC
	if l2 != 0 {
		goto O
	}
	n = V
	s = 0
	o = Y
	e = W
	p = X
	goto b
F:
	bF = m.G5
	if l2 == bF {
		goto P
	}
	af = 100
	if l2 == 0 {
		f = af
		goto a
	}
	bG = m.G1
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+78268)
	a = m.M
	f = af
	goto a
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if r == 0 {
		ag = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ag + 66589
		bK = m.G15
		bL = *(*int32)(unsafe.Add(a, uint32(bK)))
		bM = m.Env.PyErr_Format(m, bL, ag+76954, b)
		a = m.M
		f = 101
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
Q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	k = m.Env.PyObject_VectorcallMethod(m, bO, b+20, int32(-2147483647), ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	x = 101
	if k == al {
		f = x
		goto a
	}
	bP = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[221])))
	t = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if t == 0 {
		goto R
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+136))
	if ao != 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		d = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	d = t
x:
	bT = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[222])))
	u = m.Env.X_PyType_Lookup(m, ar, as)
	a = m.M
	if u == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+136))
	if au != 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aw = at
	v = u
V:
	bV = m.G43
	if aw == bV {
		goto W
	}
	y = 0
	D = v
	aB = b + 24
	aC = -2147483648
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	E = Fn13804(m, D, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	if y == aD {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if E == aI {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Q = bW
Y:
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	if w == 0 {
		goto Z
	}
	bX = m.G5
	if w != bX {
		goto aa
	}
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aN != 0 {
		Q = aN
		goto Y
	}
	R = 0
	g = R
	h = R
	i = R
ab:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if b0 != 0 {
		goto ac
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 92251
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, aQ+76954, b+16)
	a = m.M
	n = g
	s = 0
	o = h
	e = d
	p = i
	goto b
S:
	aq = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, t, k, am)
	a = m.M
	if aq == 0 {
		f = x
		goto a
	}
	d = aq
	goto x
R:
	bR = m.G4
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetObject(m, bS, an)
	a = m.M
	f = x
	goto a
T:
	H = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, u, k, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	if H == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aw = bU
	v = H
	goto V
W:
	I = *(*int32)(unsafe.Add(a, uint32(v)+8))
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	y = P
	D = I
	aB = b + 20
	aC = 1
	goto X
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
af:
	S = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aP + 1
ag:
	bY = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	g = S
	h = w
	i = bY
	goto ab
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = m.Env.PyDict_Copy(m, b4)
	a = m.M
	if j == 0 {
		n = g
		s = 0
		o = h
		e = d
		p = i
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b6)+64))
	if aS == 0 {
		goto ah
	}
	b7 = m.G1
	b8 = m.Env.Py_EnterRecursiveCall(m, b7+19374)
	a = m.M
	if b8 != 0 {
		n = g
		s = j
		o = h
		e = d
		p = i
		goto b
	}
	U = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, T, aR, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	F = U
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = Fn14083(m, l0, F, b+44)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if aX == 1 {
		goto ak
	}
	if aX != 0 {
		n = g
		s = aW
		o = h
		e = d
		p = i
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = cd
	z = g
	aa = h
	l = d
	A = i
	goto j
ah:
	aT = m.Env.PyObject_Call(m, T, aR, j)
	a = m.M
	if aT == 0 {
		n = g
		s = j
		o = h
		e = d
		p = i
		goto b
	}
	F = aT
	goto aj
ai:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 != 0 {
		n = g
		s = j
		o = h
		e = d
		p = i
		goto b
	}
	ca = m.G1
	cb = m.G12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+55649)
	a = m.M
	n = g
	s = j
	o = h
	e = d
	p = i
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto p
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a2 {
		Z = l2
		z = V
		aa = Y
		l = W
		A = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2 + 1
	Z = l2
	z = V
	aa = Y
	l = W
	A = X
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	goto c
M:
	ci = m.G1
	cj = m.Env.Py_EnterRecursiveCall(m, ci+19374)
	a = m.M
	if cj != 0 {
		goto E
	}
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, l, bc, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be != 0 {
		B = be
		goto u
	}
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck != 0 {
		goto E
	}
	cl = m.G1
	cm = m.G12
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+55649)
	a = m.M
E:
	B = 0
	goto u
N:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
K:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn13761(m, cC)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn13761(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	cE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn13761(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn14086(m, l1, n, o, p)
	a = m.M
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		goto c
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = bt + 1
	goto c
I:
	cx = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	ac = cx
	goto J
}
