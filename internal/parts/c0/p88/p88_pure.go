//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p87"
	"unsafe"
)

func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn465(m, a+74, l0, l1, l2)
	return b
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 24766
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 24710
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, I+98279, b)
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
	Fn393(m, bX+24755, 470, bX+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 24766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24710
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, X+98279, b+32)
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
	Fn393(m, bO+24755, ax, bO+1936)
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
	b8 = Fn529(m, l3, az, b+56, af, b+72, l2, H, b7+24766, af)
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
	b3 = Fn529(m, l3, az, b+56, ac, b+72, l2, H, b2+24766, ac)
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
	o = Fn577(m, aj, i, al)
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
	aV = Fn578(m, h, o)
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
	Fn393(m, bJ+24755, T, bJ+1936)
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
	aQ = Fn415(m, ak)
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
	d = Fn577(m, aj, j, 0)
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
	a8 = Fn415(m, an)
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
	bl = Fn579(m, f, k)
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
	Fn393(m, bz+24755, ar, bz+1936)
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
	s = Fn580(m, r, aj)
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
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, ch, b, ax, Z, aa, ay, ab, az, ac, aA, ad, ci, cj, aB, ck int32
	var aC, cl, aD, E, cm, ae, cn, F, aE, af, ag, aF, ah, aG, co, aH int32
	var cp, aI, t, cq, aJ, aK, cr, cs, ct, u, l, aL, d, aM, cu, ai int32
	var cv, v, aN, aO, cw, cx, cy, aP, n, cz, cA, G, p, aQ, aR, aS int32
	var aT, cB, cC, aU, cD, aj, cE, aV, aW, q, w, x, aX, aY, c, aZ int32
	var a0, a1, a2, a3, a4, H, a5, a6, cF, a7, cG, a8, cH, cI, j, I int32
	var cJ, cK, cL, cM, a9, ba, bb, bc, cN, cO, cP, cQ, bd, be, bf, J int32
	var bg, bh, ak, bi, bj, cR, bk, cS, bl, cT, cU, k, cV, cW, cX, cY int32
	var bm, bn, bo, bp, bq, cZ, c0, br, h, bs, bt, c1, c2, c3, c4, bu int32
	var K, bv, bw, al, bx, by, bz, bA, o, bB, c5, am, c6, y, bC, bD int32
	var c7, c8, c9, bE, i, bF, da, db, z, bG, bH, dc, dd, an, ao, bI int32
	var bJ, bK, bL, bM, A, s, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ap, aq, ar, as, bY, e, f, g, bZ, at, au, L, de, N, av int32
	var O, aw, b0, B, C, P, Q, b1, b2, r, R, b3, b4, S, b5, b6 int32
	var T, b7, b8, b9, U, df, dg, dh, V, ca, cb, W, cc, cd, X, ce int32
	var cf, cg, D int32
	var di, dj int64
	_, _, _ = cq, ct, dh
	Y = 0
	ch = m.G0
	b = ch - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == Y {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 62569
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	cq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aJ = t + 5792
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto Z
	}
	aK = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, t+98279, b)
	a = m.M
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	cg = m.G1
	Fn393(m, cg+62501, 970, cg+1936)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 62569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 24710
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, U+98279, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aL + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[11])))
	cv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ai, cv)
	a = m.M
	if v == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		n = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
	n = v
u:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cA = m.G43
	if cz != cA {
		goto ad
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
af:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	cB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	cC = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[12])))
	if aU == 0 {
		goto ag
	}
	aW = b + 64
	q = aU
	w = G
	x = p
	aX = 2
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
ai:
	c = m.Env.PyObject_Vectorcall(m, w, aW, aX, q)
	a = m.M
	if x == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	H = 0
	if c == H {
		bY = H
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	cF = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[13])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a8 == 0 {
		goto aj
	}
	cH = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, a7)
	a = m.M
	j = cH
ak:
	I = 981
	if j == 0 {
		e = c
		f = H
		g = I
		goto a
	}
	cJ = m.G31
	if j == cJ {
		goto A
	}
	cK = m.G30
	if j == cK {
		goto A
	}
	cL = m.G5
	if j != cL {
		goto al
	}
A:
	cM = m.G31
	ba = base.B2i32(j == cM)
am:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if ba != 0 {
		goto C
	}
	cN = m.G31
	if c == cN {
		goto D
	}
	cO = m.G30
	if c == cO {
		goto D
	}
	cP = m.G5
	if c != cP {
		goto an
	}
D:
	cQ = m.G31
	bj = base.B2i32(c == cQ)
ao:
	if bj == 0 {
		goto E
	}
	cR = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[13])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bl == 0 {
		goto ap
	}
	cT = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	k = cT
aq:
	if k != 0 {
		goto ar
	}
	e = c
	f = 0
	g = I
a:
	bZ = m.G1
	Fn393(m, bZ+62501, g, bZ+1936)
	a = m.M
	at = 0
	au = e
	L = f
as:
	if L == 0 {
		B = at
		C = au
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at
	av = L
	O = au
	aw = de
at:
	if 1073741823 < aw {
		B = N
		C = O
		goto i
	}
	b0 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b0
	if b0 != 0 {
		B = N
		C = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	B = N
	C = O
i:
	if C == 0 {
		r = B
		goto j
	}
	P = B
	Q = C
au:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		r = P
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		r = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	r = P
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		D = r
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		D = r
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		D = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	D = r
	goto d
p:
	switch l2 + -2 {
	case 0:
		af = Y
		goto F
	case 1:
		goto av
	default:
		goto W
	}
q:
	ad = 0
	ci = m.G1
	cj = Fn529(m, l3, l1+l2<<2, b+64, ad, b+80, l2, Z, ci+62569, ad)
	a = m.M
	if cj < ad {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB != 0 {
		E = aB
		goto aw
	}
	ck = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aC {
		goto ax
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aC + 1
ax:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	E = aD
aw:
	if 1 < uint32(l2) {
		u = E
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cm == 0 {
		b9 = l2
		goto t
	}
	ae = l2 + 1
	if ae == 2 {
		u = E
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+80+ae<<2)))
	if cn == 0 {
		b9 = ae
		goto t
	}
	u = E
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto q
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto r
V:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto s
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	if af != 0 {
		u = af
		goto b
	}
	co = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aH {
		goto aD
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH + 1
aD:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	u = aI
	goto b
av:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	af = F
	goto F
X:
	aJ = t + 6863
	goto Y
Z:
	aK = 2
	goto aa
y:
	e = l
	f = bY
	g = 978
	goto a
m:
	bY = 0
	goto y
ac:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto aF
	}
	cw = m.G11
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aO, cx)
	a = m.M
	if cy == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aP = Fn415(m, ai)
	a = m.M
	if aP == 0 {
		goto m
	}
	n = aP
	goto u
n:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	f = ar
	g = as
	goto a
G:
	bB = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[14])))
	c6 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c5, am, c6)
	a = m.M
	if y == 0 {
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		i = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bC + 1
	i = y
H:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if z == 0 {
		goto aI
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dd = m.G43
	if dc == dd {
		goto aJ
	}
	bM = b + 68
	A = i
	s = 0
	bN = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bO = Fn404(m, A, bM, bN)
	a = m.M
	if s == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if bO != 0 {
		at = bO
		au = c
		L = o
		goto as
	}
	e = c
	f = o
	g = 986
	goto a
E:
	o = 0
	goto G
L:
	if by != 0 {
		goto aL
	}
	o = h
	goto G
M:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		e = c
		f = H
		g = I
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	al = 0
	bx = 981
	if bw == al {
		ap = K
		aq = c
		ar = al
		as = bx
		goto n
	}
	e = c
	f = al
	g = bx
	goto a
C:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = 0
	h = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if h != 0 {
		goto aN
	}
	e = c
	f = br
	g = 982
	goto a
O:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	ak = 0
	bi = 978
	if bh == ak {
		ap = J
		aq = l
		ar = ak
		as = bi
		goto n
	}
	e = l
	f = ak
	g = bi
	goto a
ag:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	J = G
	goto O
ad:
	cD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	cE = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[12])))
	if aV == aj {
		J = n
		goto O
	}
	aW = b + 68
	q = aV
	w = n
	x = aj
	aX = -2147483647
	goto ah
aj:
	cI = m.Env.PyObject_GetAttr(m, d, a7)
	a = m.M
	j = cI
	goto ak
al:
	a9 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a9 < 0 {
		K = j
		goto M
	}
	ba = a9
	goto am
an:
	bd = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bd {
		bj = bd
		goto ao
	}
	e = c
	f = 0
	g = I
	goto a
ap:
	cU = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	k = cU
	goto aq
ar:
	cV = m.G31
	if k == cV {
		goto Q
	}
	cW = m.G30
	if k == cW {
		goto Q
	}
	cX = m.G5
	if k != cX {
		goto aO
	}
Q:
	cY = m.G31
	bn = base.B2i32(k == cY)
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto R
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if bn == 0 {
		goto E
	}
	goto C
aO:
	bm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bm < 0 {
		K = k
		goto M
	}
	bn = bm
	goto aP
aN:
	c1 = m.G31
	if h == c1 {
		goto S
	}
	c2 = m.G30
	if h == c2 {
		goto S
	}
	c3 = m.G5
	if h != c3 {
		goto aQ
	}
S:
	c4 = m.G31
	by = base.B2i32(h == c4)
	goto L
aQ:
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bu {
		by = bu
		goto L
	}
	e = c
	f = h
	g = 983
	goto a
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bz <= 1073741823) {
		P = h
		Q = c
		goto au
	}
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	N = h
	av = h
	O = c
	aw = bA
	goto at
aG:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto T
	}
	c7 = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bD, c8)
	a = m.M
	if c9 != 0 {
		goto aR
	}
	e = c
	f = o
	g = 986
	goto a
T:
	bE = Fn415(m, am)
	a = m.M
	if bE != 0 {
		i = bE
		goto H
	}
	e = c
	f = o
	g = 986
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aI:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	if bV <= 1073741823 {
		goto aS
	}
	e = c
	f = o
	g = 986
	goto a
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bJ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bJ + 1
aU:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	bM = b + 64
	A = an
	s = ao
	bN = 2
	goto aK
aS:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	bX = 986
	if bW != 0 {
		e = c
		f = o
		g = bX
		goto a
	}
	ap = i
	aq = c
	ar = o
	as = bX
	goto n
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ah, bZ, P, Q, ai, R, aj, S, b0, b1, ak, b2, al, b3 int32
	var am, T, b4, E, b5, b6, b7, F, an, ao, G, ap, U, V, aq, b8 int32
	var ar, b9, as, f, e, at, au, ca, r, av, cb, cc, c, aw, ax, ay int32
	var az, aA, u, cd, aB, aC, aD, ce, cf, cg, H, aE, aF, aG, ch, ci int32
	var cj, ck, aH, aI, aJ, aK, cl, aL, cm, W, cn, w, aM, aN, co, cp int32
	var cq, cr, cs, aO, k, ct, cu, X, Y, aP, aQ, aR, aS, v, x, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, cv, cw, a1, cx, a2, cy, d, a3, a4 int32
	var cz, cA, g, a5, a6, cB, cC, cD, cE, a7, a8, a9, ba, bb, cF, Z int32
	var cG, y, bc, bd, cH, cI, cJ, be, cK, cL, cM, cN, bf, bg, bh, bi int32
	var bj, bk, cO, cP, z, aa, cQ, cR, cS, bl, bm, bn, bo, bp, cT, cU int32
	var l, bq, br, cV, cW, A, bs, bt, cX, cY, ab, ac, bu, bv, bw, bx int32
	var ad, B, by, bz, n, bA, bB, bC, bD, bE, bF, bG, cZ, c0, bH, bI int32
	var bJ, I, J, C, ae, bK, bL, bM, bN, h, i, j, bO, bP, bQ, s int32
	var p, t, c1, K, af, L, ag, bR, o, q, bS, bT, N, bU, bV, O int32
	var bW, bX, D int32
	var c2 int64
	_, _, _ = b7, cd, cg
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	c2 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 75460
	cd = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	aB = u + 5792
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto W
	}
	aC = 2
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto Y
	}
	aD = u + 24710
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, u+98279, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aG = m.G1
	Fn393(m, aG+75441, 3388, aG+1936)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
c:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		D = o
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		D = o
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		D = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = o
	goto e
p:
	if 1073741823 < ag {
		o = K
		q = L
		goto c
	}
	bR = ag + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bR
	if bR != 0 {
		o = K
		q = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	o = K
	q = L
	goto c
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	K = s
	af = p
	L = t
	ag = c1
	goto p
q:
	s = 0
	p = bP
	t = bQ
	goto b
a:
	bO = m.G1
	Fn393(m, bO+75441, h, bO+1936)
	a = m.M
	bP = i
	bQ = j
	goto q
aa:
	h = 3416
	i = n
	j = d
	goto a
j:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	bM = m.G1
	Fn393(m, bM+75441, ae, bM+1936)
	a = m.M
	bN = 0
	if I != 0 {
		s = bN
		p = I
		t = J
		goto b
	}
	o = bN
	q = J
	goto c
s:
	if aI == 0 {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ <= 1073741823 {
		goto ac
	}
	o = c
	q = f
	goto c
ad:
	I = 0
	J = f
	C = e
	ae = 3397
	goto j
ae:
	ch = m.G31
	if c == ch {
		goto t
	}
	ci = m.G30
	if c == ci {
		goto t
	}
	cj = m.G5
	if c != cj {
		goto af
	}
t:
	ck = m.G31
	aI = base.B2i32(c == ck)
	goto s
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ag:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ca = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[19])))
	if r == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
ai:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[16])))
	c = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483647), r)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if c != 0 {
		goto ae
	}
	aA = m.G1
	Fn393(m, aA+75441, 3397, aA+1936)
	a = m.M
	o = 0
	q = f
	goto c
l:
	switch l2 + -1 {
	case 0:
		U = 0
		goto w
	case 1:
		goto aj
	default:
		goto T
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
m:
	S = 0
	b0 = m.G1
	b1 = Fn529(m, l3, l1+l2<<2, b+64, S, b+56, l2, P, b0+75460, S)
	a = m.M
	if b1 < S {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak != 0 {
		T = ak
		goto ak
	}
	b2 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < al {
		goto al
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = al + 1
al:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	T = am
ak:
	if l2 != 0 {
		f = T
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b4 != 0 {
		f = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 75460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 98896
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, E+98279, b+32)
	a = m.M
	goto g
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	goto m
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto n
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	if U != 0 {
		f = U
		goto f
	}
	b8 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ar {
		goto ap
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ar + 1
ap:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	f = as
	goto f
aj:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	U = G
	goto w
U:
	aB = u + 6863
	goto V
W:
	aC = 1
	goto X
Y:
	aD = u + 98896
	goto Z
af:
	aH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto s
	}
	h = 3398
	i = c
	j = f
	goto a
ab:
	cl = m.G5
	if f != cl {
		d = f
		goto x
	}
	aL = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23])))
	cn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, W, cn)
	a = m.M
	if w == 0 {
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		k = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	k = w
y:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = m.G43
	if ct == cu {
		goto as
	}
	v = 0
	x = k
	aT = b + 68
	aU = -2147483648
at:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aW = Fn404(m, x, aT, aU)
	a = m.M
	if v == aV {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	cv = m.G5
	if aW != 0 {
		goto au
	}
	h = 3402
	i = c
	j = cv
	goto a
ac:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	K = c
	af = c
	L = f
	ag = aK
	goto p
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
av:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if g != 0 {
		goto aw
	}
	h = 3405
	i = c
	j = d
	goto a
ar:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto B
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.G5
	cr = m.Env.PyErr_GivenExceptionMatches(m, aN, cp)
	a = m.M
	if cr != 0 {
		goto ax
	}
	h = 3402
	i = c
	j = cq
	goto a
B:
	cs = m.G5
	aO = Fn415(m, W)
	a = m.M
	if aO != 0 {
		k = aO
		goto y
	}
	h = 3402
	i = c
	j = cs
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
as:
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + 1
az:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	v = Y
	x = X
	aT = b + 64
	aU = 1
	goto at
au:
	cw = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a1 {
		goto D
	}
	cx = m.G5
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = a2
	if a2 != 0 {
		goto D
	}
	cy = m.G5
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
D:
	d = aW
	goto x
aw:
	cB = m.G31
	if g == cB {
		goto E
	}
	cC = m.G30
	if g == cC {
		goto E
	}
	cD = m.G5
	if g != cD {
		goto aA
	}
E:
	cE = m.G31
	a8 = base.B2i32(g == cE)
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if a8 == 0 {
		goto aC
	}
	bb = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cF, Z, cG)
	a = m.M
	if y == 0 {
		goto aD
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		s = y
		p = c
		t = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bc + 1
	s = y
	p = c
	t = d
	goto b
G:
	if bj != 0 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
aF:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[25])))
	z = Fn387(m, cP)
	a = m.M
	if z != 0 {
		goto aG
	}
	I = c
	J = d
	C = d
	ae = 3410
	goto j
aH:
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
	bi = m.G1
	Fn393(m, bi+75441, 3405, bi+1936)
	a = m.M
	bP = c
	bQ = d
	goto q
aA:
	a7 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a7 < 0 {
		goto aH
	}
	a8 = a7
	goto aB
aC:
	cK = m.G31
	if e == cK {
		goto I
	}
	cL = m.G30
	if e == cL {
		goto I
	}
	cM = m.G5
	if e != cM {
		goto aI
	}
I:
	cN = m.G31
	bj = base.B2i32(e == cN)
	goto G
aD:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto J
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bd, cI)
	a = m.M
	if cJ != 0 {
		goto aJ
	}
	h = 3406
	i = c
	j = d
	goto a
J:
	be = Fn415(m, Z)
	a = m.M
	if be != 0 {
		s = be
		p = c
		t = d
		goto b
	}
	h = 3406
	i = c
	j = d
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aI:
	bf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bf {
		bj = bf
		goto G
	}
	h = 3409
	i = c
	j = d
	goto a
aE:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[14])))
	l = Fn387(m, cU)
	a = m.M
	if l != 0 {
		goto aK
	}
	h = 3415
	i = c
	j = d
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	aa = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bl = m.Env.PyObject_VectorcallMethod(m, cS, b+64, int32(-2147483644), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if bl != 0 {
		s = bl
		p = c
		t = d
		goto b
	}
	h = 3410
	i = c
	j = d
	goto a
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + 1
aL:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483647), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if A == 0 {
		I = c
		J = d
		C = l
		ae = 3415
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cY = m.G43
	if cX == cY {
		goto aM
	}
	ad = 0
	B = l
	by = b + 68
	bz = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	n = Fn404(m, B, by, bz)
	a = m.M
	Fn373(m, ad)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	if n != 0 {
		goto aO
	}
	h = 3415
	i = c
	j = d
	goto a
aM:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
aP:
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	ad = ac
	B = ab
	by = b + 64
	bz = 2
	goto aN
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bG + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bH = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if bH == 0 {
		goto aa
	}
	s = bH
	p = n
	t = d
	goto b
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aF, cC, U, aG, am, aH, an, aI, ao, cD, cE, ap, aJ, aq int32
	var aK, V, cF, cG, cH, ar, cI, cJ, aL, as, at, aM, cK, aN, aO, au int32
	var p, q, cL, cM, cN, cO, aP, av, e, aQ, cP, aR, cQ, aS, cR, cS int32
	var d, aT, cT, aU, cU, aV, cV, cW, g, aW, cX, aw, cY, F, aX, aY int32
	var cZ, c0, c1, aZ, r, c2, c3, c, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, c4, ax, c5, G, ba, bb, c6, c7, c8, bc, s, bd, be, bf int32
	var bg, bh, c9, ay, da, H, bi, bj, db, dc, dd, bk, h, de, bl, df int32
	var bm, dg, dh, f, bn, bo, bp, di, az, dj, I, bq, br, dk, dl, dm int32
	var bs, i, dn, do, aA, aB, bt, bu, bv, bw, J, bx, t, by, k, bz int32
	var bA, bB, bC, bD, dp, dq, W, K, bE, bF, bG, bH, dr, bI, aC, ds int32
	var bJ, L, n, N, bK, bL, bM, X, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, j, bX, bY, bZ, b0, aD, b1, b2, b3, b4, Y, b5, b6, b7 int32
	var Z, aa, ab, ac, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, u int32
	var v, w, x, y, z, A, B, cj, ck, O, P, Q, ad, ae, af, cl int32
	var cm, R, ag, cn, aE, C, D, E, co, cp, o, l, cq, cr, ah, cs int32
	var ct, ai, cu, cv, S, aj, dt, du, dv, ak, cw, cx, al, cy, cz, cA int32
	var T int32
	var dw int64
	_, _ = cH, dv
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aF = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	dw = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto t
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 24710
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, V+98279, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cA = m.G1
	Fn1375(m, cA+66032, 1217, cA+2201)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 24710
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, aj+98279, b+32)
	a = m.M
	goto c
Y:
	S = p + 2
	goto a
Z:
	S = p + 3
	goto a
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
aa:
	cP = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aS == 0 {
		goto ab
	}
	cR = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, av, aR)
	a = m.M
	d = cR
ac:
	if d == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ad:
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == 0 {
		goto ae
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, aU)
	a = m.M
	g = cV
af:
	if g == 0 {
		goto l
	}
	aW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	aw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[33])))
	cY = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aw, cY)
	a = m.M
	if F == 0 {
		goto ag
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		r = F
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
	r = F
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ah:
	a9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[32])))
	ax = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[33])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c4, ax, c5)
	a = m.M
	if G == 0 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		s = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	s = G
A:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if c != s {
		goto aj
	}
	j = e
m:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if bX <= 1073741823 {
		goto ak
	}
	C = j
	D = c
	E = j
n:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		o = C
		l = E
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		o = C
		l = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = C
	l = E
g:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto D
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		T = l
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		T = l
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		T = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = l
	goto e
E:
	aL = (2 - l2) & 3
	if aL == 0 {
		au = l2
		goto al
	}
	as = l2
	at = b + 56 + l2<<2
	aM = aL
am:
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if cK == 0 {
		S = as
		goto a
	}
	aN = as + 1
	aO = aM + -1
	if aO != 0 {
		as = aN
		at = at + 4
		aM = aO
		goto am
	}
	au = aN
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = au
	q = b + 56 + au<<2
an:
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if cL == 0 {
		S = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cM != 0 {
		goto ao
	}
	S = p + 1
	goto a
V:
	ar = 0
	cI = m.G1
	cJ = Fn1500(m, l3, aG, b+64, ar, b+56, l2, U, cI+66062, ar)
	a = m.M
	if cJ < ar {
		goto c
	}
	goto E
s:
	if l2 != 2 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	goto f
t:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = 0
	cD = m.G1
	cE = Fn1500(m, l3, aG, b+64, ao, b+56, l2, U, cD+66062, ao)
	a = m.M
	if cE < ao {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto E
W:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto t
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cN == 0 {
		goto Y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cO == 0 {
		goto Z
	}
	aP = p + 4
	if aP != 2 {
		p = aP
		q = q + 16
		goto an
	}
	goto f
ab:
	cS = m.Env.PyObject_GetAttr(m, av, aR)
	a = m.M
	d = cS
	goto ac
h:
	cn = m.G1
	Fn1375(m, cn+66032, ag, cn+2201)
	a = m.M
	aE = 0
	if R == aE {
		o = e
		l = aE
		goto g
	}
	C = e
	D = R
	E = aE
	goto n
F:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		R = ad
		ag = af
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		R = ad
		ag = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	R = ad
	ag = af
	goto h
i:
	if P == 0 {
		R = O
		ag = Q
		goto h
	}
	ad = O
	ae = P
	af = Q
	goto F
j:
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		O = y
		P = A
		Q = B
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		O = y
		P = A
		Q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	O = y
	P = A
	Q = B
	goto i
b:
	if v == 0 {
		O = u
		P = w
		Q = x
		goto i
	}
	y = u
	z = v
	A = w
	B = x
	goto j
G:
	u = cf
	v = cg
	w = ch
	x = ci
	goto b
H:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	cf = ca
	cg = cc
	ch = cd
	ci = ce
	goto G
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		cf = c
		cg = aa
		ch = ab
		ci = ac
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		u = c
		v = aa
		w = ab
		x = ac
		goto b
	}
	ca = c
	cb = Z
	cc = aa
	cd = ab
	ce = ac
	goto H
J:
	b7 = 0
	Z = c
	aa = b7
	ab = b7
	ac = 1218
	goto I
K:
	y = c
	z = f
	A = 0
	B = 1219
	goto j
u:
	b6 = m.G1
	Fn1375(m, b6+66032, 1218, b6+2201)
	a = m.M
	o = e
	l = 0
	goto g
ae:
	cW = m.Env.PyObject_GetAttr(m, e, aU)
	a = m.M
	g = cW
	goto af
p:
	b5 = m.G1
	Fn1375(m, b5+66032, 1219, b5+2201)
	a = m.M
	C = e
	D = c
	E = 0
	goto n
l:
	bY = 1218
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0 <= 1073741823 {
		goto at
	}
	u = bZ
	v = g
	w = 0
	x = bY
	goto b
ag:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto au
	}
	cZ = m.G11
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aY, c0)
	a = m.M
	if c1 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aZ = Fn1378(m, aw)
	a = m.M
	if aZ == 0 {
		goto l
	}
	r = aZ
	goto v
ai:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto av
	}
	c6 = m.G11
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bc = Fn1378(m, ax)
	a = m.M
	if bc == 0 {
		goto J
	}
	s = bc
	goto A
aw:
	Z = K
	aa = W
	ab = k
	ac = 1219
	goto I
aj:
	bh = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[32])))
	ay = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
	da = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ay, da)
	a = m.M
	if H == 0 {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		h = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bi + 1
	h = H
L:
	de = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[36])))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bm == 0 {
		goto ay
	}
	dg = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, h, bl)
	a = m.M
	f = dg
az:
	if f != 0 {
		goto aA
	}
	ad = c
	ae = h
	af = 1219
	goto F
ax:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aB
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bj, dc)
	a = m.M
	if dd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bk = Fn1378(m, ay)
	a = m.M
	if bk == 0 {
		goto p
	}
	h = bk
	goto L
ay:
	dh = m.Env.PyObject_GetAttr(m, h, bl)
	a = m.M
	f = dh
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bp = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[32])))
	az = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	dj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, di, az, dj)
	a = m.M
	if I == 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		i = I
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bq + 1
	i = I
N:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = m.G43
	if dn == do {
		goto aD
	}
	J = i
	bx = b + 68
	t = 0
	by = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	k = Fn1367(m, J, bx, by)
	a = m.M
	if t == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	bD = 1219
	if k != 0 {
		goto aF
	}
	y = c
	z = f
	A = 0
	B = bD
	goto j
aC:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aG
	}
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, br, dl)
	a = m.M
	if dm == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bs = Fn1378(m, az)
	a = m.M
	if bs == 0 {
		goto K
	}
	i = bs
	goto N
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt + 1
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bu + 1
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = aA
	bx = b + 64
	t = aB
	by = 2
	goto aE
aF:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = m.G43
	if dp != dq {
		goto aJ
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bE + 1
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dr = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[38])))
	if bI == 0 {
		goto aw
	}
	L = K
	n = bI
	N = W
	bK = b + 64
	bL = 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
aN:
	X = m.Env.PyObject_Vectorcall(m, N, bK, bL, n)
	a = m.M
	if L == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if X == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		j = X
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		j = X
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = X
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	ds = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[38])))
	if bJ == aC {
		y = c
		z = f
		A = k
		B = bD
		goto j
	}
	L = aC
	n = bJ
	N = f
	bK = b + 68
	bL = -2147483648
	goto aM
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = bX + 1
	C = j
	D = c
	E = j
	goto n
at:
	aD = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		b2 = aD
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1 <= 1073741823 {
		b2 = b1
		goto U
	}
	u = bZ
	v = g
	w = 0
	x = bY
	goto b
U:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	b4 = 1218
	Y = 0
	if b3 != 0 {
		u = Y
		v = g
		w = Y
		x = b4
		goto b
	}
	ca = Y
	cb = d
	cc = g
	cd = Y
	ce = b4
	goto H
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c5, d, b, c6, c7, aX, c8, c9, da, aY, db, as, dc, C, aZ int32
	var a0, dd, de, df, a1, a2, at, dg, dh, a3, S, a4, di, dj, dk, dl int32
	var o, dm, dn, au, av, a5, a6, a7, a8, A, D, a9, ba, do, bb, f int32
	var bc, bd, be, bf, bg, dp, dq, bh, bi, bj, bk, bl, T, dr, bm, ds int32
	var U, aw, V, W, bn, X, Y, Z, aa, ax, ay, az, c, B, aA, aB int32
	var aC, ab, g, ac, E, w, dt, du, bo, dv, aD, bp, aE, bq, br, aF int32
	var aG, bs, bt, dw, dx, dy, bu, bv, bw, bx, by, ad, e, bz, dz, dA int32
	var bA, bB, ae, bC, dB, bD, aH, bE, bF, F, dC, dD, dE, dF, bG, bH int32
	var bI, dG, dH, dI, af, bJ, aI, bK, aJ, bL, bM, G, H, bN, bO, l int32
	var bP, bQ, dJ, aK, p, I, dK, dL, bR, bS, bT, bU, bV, J, K, ag int32
	var bW, bX, ah, bY, bZ, b0, dM, aL, dN, L, b1, b2, dO, dP, dQ, b3 int32
	var x, dR, b4, b5, b6, r, b7, dS, b8, ai, b9, ca, aM, dT, dU, dV int32
	var cb, cc, aj, cd, dW, ce, cf, cg, ch, n, dX, dY, ci, dZ, aN, cj int32
	var aO, ck, cl, aP, aQ, cm, cn, d0, d1, d2, co, cp, cq, aR, ak, cr int32
	var cs, ct, d3, aS, d4, N, cu, cv, d5, d6, d7, cw, y, d8, cx, cy int32
	var cz, aT, cA, d9, cB, al, cC, cD, cE, cF, cG, cH, cI, cJ, ea, cK int32
	var cL, eb, ec, ed, aU, am, an, cM, cN, cO, cP, aV, O, P, Q, R int32
	var s, t, u, v, cQ, cR, cS, cT, cU, cV, cW, cX, h, i, j, k int32
	var cY, cZ, c0, c1, c2, c3, q, aW, ee, c4, ao, ap, aq, ar int32
	_, _, _ = dF, dI, ed
	z = 0
	c5 = m.G0
	d = c5 - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c6 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		aq = d
		ar = z
	}
j:
	m.G0 = aq + 48
	return ar
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1650(m, l0)
	a = m.M
	aq = ao
	ar = ap
	goto j
b:
	aW = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ee == aW {
		ao = d
		ap = aW
		goto d
	}
	c4 = m.G1
	Fn1800(m)
	a = m.M
	Fn1639(m, c4+24057, q, c4+787)
	a = m.M
	ao = d
	ap = aW
	goto d
a:
	if j == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if k == 0 {
		q = i
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		q = i
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		q = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = i
	goto b
w:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	h = cT
	i = cU
	j = cW
	k = cX
	goto a
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cQ <= 1073741823 {
		goto aa
	}
	h = s
	i = t
	j = v
	k = 0
	goto a
e:
	if Q != 0 {
		s = O
		t = P
		u = Q
		v = R
		goto c
	}
	h = O
	i = P
	j = R
	k = 0
	goto a
m:
	aC = ax
	ab = ay
	g = az
	ac = aA
	E = aB
n:
	switch ab {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	n = E
ad:
	if ac != 0 {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = m.G20
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dX != dY {
		goto af
	}
	if ci <= n {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dZ+n<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cj < 1073741824 {
		cl = cj
		aP = aN
		goto x
	}
	aQ = aN
y:
	cq = aQ
	aR = n + 1
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	if ak == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	ct = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[39])))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[40])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aS, d4)
	a = m.M
	if N == 0 {
		goto ah
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		y = N
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	y = N
z:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = m.Env.PyObject_IsInstance(m, d8, y)
	a = m.M
	if cx != -1 {
		goto ai
	}
	O = y
	P = 326
	Q = g
	R = c
	goto e
g:
	ax = X
	ay = 1
	az = Y
	c = Z
	B = aa
	aA = z
	aB = z
	goto m
p:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dn = m.G43
	if dm == dn {
		goto aj
	}
	A = 0
	D = o
	a9 = d + 44
	ba = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = do
	bb = 0
	f = Fn1637(m, D, a9, ba, bb)
	a = m.M
	if A == bb {
		goto q
	}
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
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if f != 0 {
		goto al
	}
	q = 321
	goto b
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if l2 == S {
		goto am
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = dl
	ay = 2
	az = a3
	c = a4
	B = dk
	aA = di
	aB = dj
	goto m
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	if l2 == at {
		goto an
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = dh
	Y = z
	Z = a2
	aa = dg
	goto g
X:
	c7 = m.G5
	if l2 == c7 {
		goto ao
	}
	aX = 316
	if l2 == 0 {
		q = aX
		goto b
	}
	c8 = m.G1
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetString(m, da, c8+30419)
	a = m.M
	q = aX
	goto b
ao:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[39])))
	as = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[41])))
	dc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, db, as, dc)
	a = m.M
	if C == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		o = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
	o = C
	goto p
ap:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto B
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, a0, de)
	a = m.M
	if df != 0 {
		goto aq
	}
	q = 321
	goto b
B:
	a1 = Fn1646(m, as)
	a = m.M
	if a1 != 0 {
		o = a1
		goto p
	}
	q = 321
	goto b
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
an:
	h = 0
	i = 323
	j = a2
	k = at
	goto a
am:
	O = S
	P = 327
	Q = a3
	R = a4
	goto e
aj:
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	A = av
	D = au
	a9 = d + 40
	ba = 2
	goto ak
al:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dp = m.G20
	if bg == dp {
		goto at
	}
	dq = m.G21
	if bg != dq {
		goto au
	}
at:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto av
	}
	X = 0
	Y = f
	Z = f
	aa = 0
	goto g
D:
	if 1073741823 < aw {
		X = U
		Y = f
		Z = V
		aa = W
		goto g
	}
	bn = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		X = U
		Y = f
		Z = V
		aa = W
		goto g
	}
	ax = U
	ay = 0
	az = f
	c = V
	B = W
	aA = z
	aB = z
	goto m
au:
	bk = 321
	bl = 0
	T = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if T != 0 {
		goto aw
	}
	s = bl
	t = bk
	u = f
	v = 0
	goto c
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	bj = 0
	U = bj
	aw = bi
	V = f
	W = bj
	goto D
aw:
	dr = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	if bm == 0 {
		s = bl
		t = bk
		u = f
		v = T
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	U = -1
	aw = ds
	V = T
	W = bm
	goto D
r:
	ab = 1
	E = aV
	goto n
E:
	h = 0
	i = 321
	j = c
	k = cP
	goto a
F:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if cM <= 1073741823 {
		goto ax
	}
	h = am
	i = 321
	j = c
	k = an
	goto a
G:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	ea = Fn1762(m)
	a = m.M
	if ea != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cH
	cK = m.G1
	if p != 0 {
		goto az
	}
	cL = 24710
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cK + cL
	eb = m.G25
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, cK+49421, d+32)
	a = m.M
ay:
	aU = 0
	if p == aU {
		cP = aU
		goto E
	}
	am = 0
	an = aU
	goto F
I:
	cG = 0
	h = cG
	i = 322
	j = c
	k = cG
	goto a
J:
	s = 0
	t = cE
	u = cF
	v = c
	goto c
ac:
	w = aC
aB:
	if B != 0 {
		goto aC
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt != du {
		goto aD
	}
	if bo <= w {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dv+w<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bp < 1073741824 {
		br = bp
		aF = aD
		goto K
	}
	aG = aD
L:
	ad = w + 1
	e = aG
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dz = m.G21
	if bz == dz {
		goto aF
	}
	dA = m.G20
	if bz != dA {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bA != 2 {
		F = bA
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		bD = bB
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = dB
aH:
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bE <= 1073741823 {
		aJ = aH
		bL = ae
		bM = bE
		goto N
	}
	G = aH
	H = ae
O:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		J = G
		K = H
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO == 0 {
		bT = G
		bU = H
		bV = e
		goto P
	}
	J = G
	K = H
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	if ag == 0 {
		goto s
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto s
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if ah == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	b0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[39])))
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[40])))
	dN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aL, dN)
	a = m.M
	if L == 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		x = L
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b1 + 1
	x = L
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = m.Env.PyObject_IsInstance(m, dR, x)
	a = m.M
	if b4 != -1 {
		goto aJ
	}
	cE = 322
	cF = x
	goto J
ab:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = E
	goto r
aK:
	dU = m.G20
	if aM == dU {
		goto aL
	}
	dV = m.G21
	if aM != dV {
		goto aM
	}
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cb {
		cc = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cb + 1
	cc = 0
aN:
	cf = r
	cg = cc
	ch = 0
aO:
	aC = ad
	ab = 2
	g = cf
	ac = cg
	E = ch
	goto n
h:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto R
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		ao = d
		ap = bw
		goto d
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	ao = d
	ap = by
	goto d
aC:
	bs = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bs != 0 {
		ad = w
		e = bs
		goto aE
	}
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto h
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn1661(m, bt, dx)
	a = m.M
	if dy != 0 {
		goto aP
	}
	cP = 0
	goto E
K:
	*(*int32)(unsafe.Add(a, uint32(aF))) = br + 1
	aG = aF
	goto L
aD:
	if bo <= w {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16+w<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bq {
		aG = aE
		goto L
	}
	br = bq
	aF = aE
	goto K
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
P:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	J = bT
	K = bU
	goto i
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	p = m.T0[aK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if p != 0 {
		goto aR
	}
	cH = 0
	goto G
T:
	s = 0
	t = 321
	u = e
	v = c
	goto c
aG:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto aQ
	}
	goto T
N:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bM + 1
	G = aJ
	H = bL
	goto O
aS:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ + 1
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= bK {
		G = aI
		H = af
		goto O
	}
	aJ = aI
	bL = af
	bM = bK
	goto N
M:
	if F < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	dC = m.G1
	dD = m.G25
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+98363, d)
	a = m.M
	goto T
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bF == 2 {
		goto aS
	}
	F = bF
	goto M
aU:
	bG = 0
	if F < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	bH = m.G1
	if F != 0 {
		goto aW
	}
	bI = 24710
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bH + bI
	dG = m.G25
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bH+49421, d+16)
	a = m.M
aV:
	s = bG
	t = 321
	u = e
	v = c
	goto c
aW:
	bI = 98896
	goto aX
aR:
	I = m.T0[aK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if I == 0 {
		cH = 1
		goto G
	}
	dK = m.T0[aK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	dL = Fn1761(m, dK)
	a = m.M
	if dL < 0 {
		am = I
		an = l
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		J = I
		K = p
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		J = I
		K = p
		goto i
	}
	bT = I
	bU = p
	bV = l
	goto P
aI:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aY
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b2, dP)
	a = m.M
	if dQ == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b3 = Fn1646(m, aL)
	a = m.M
	if b3 == 0 {
		goto I
	}
	x = b3
	goto Q
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b4 == 0 {
		goto aZ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b7 <= 1073741823 {
		goto a0
	}
	b8 = r
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aq = d
	ar = b8
	goto j
aZ:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if dT&2 == 0 {
		w = ad
		goto aB
	}
	goto aK
a0:
	*(*int32)(unsafe.Add(a, uint32(r))) = b7 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = dS
	goto a1
a2:
	cE = 325
	cF = aj
	goto J
aM:
	aj = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if aj == 0 {
		cd = 0
		h = cd
		i = 325
		j = c
		k = cd
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	if ce == 0 {
		goto a2
	}
	cf = aj
	cg = ce
	ch = -1
	goto aO
V:
	O = 0
	P = 326
	Q = g
	R = c
	goto e
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cA {
		cB = aT
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cA + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = d9
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto v
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aq = d
	ar = cB
	goto j
f:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		aV = n
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		aV = n
		goto r
	}
	ab = 0
	E = n
	goto n
ae:
	cm = m.T0[ac].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cm != 0 {
		cq = cm
		aR = n
		goto ag
	}
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto f
	}
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = Fn1661(m, cn, d1)
	a = m.M
	if d2 != 0 {
		goto a5
	}
	O = 0
	P = 325
	Q = g
	R = c
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(aP))) = cl + 1
	aQ = aP
	goto y
af:
	if ci <= n {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+16+n<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ck {
		aQ = aO
		goto y
	}
	cl = ck
	aP = aO
	goto x
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ah:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a6
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, cv, d6)
	a = m.M
	if d7 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cw = Fn1646(m, aS)
	a = m.M
	if cw == 0 {
		goto V
	}
	y = cw
	goto z
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if cx == 0 {
		n = aR
		goto ad
	}
	goto a3
az:
	cL = 98896
	goto aA
ax:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	cO = 321
	if cN != 0 {
		h = am
		i = cO
		j = c
		k = an
		goto a
	}
	cT = am
	cU = cO
	cV = p
	cW = c
	cX = an
	goto w
aa:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cR
	cS = 0
	if cR != 0 {
		h = s
		i = t
		j = v
		k = cS
		goto a
	}
	cT = s
	cU = t
	cV = u
	cW = v
	cX = cS
	goto w
}
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, ch, b, j, q, P, aB, Q, aC, R, aD, S, aE, T, aF, U int32
	var aG, V, aH, W, aI, X, aJ, ci, cj, Y, aK, Z, aa, ab, aL, aM int32
	var aN, ac, ad, ck, aO, aP, cl, cm, ae, aQ, af, aR, cn, aS, co, cp int32
	var aT, cq, aU, cr, aV, r, aW, aX, ag, aY, ah, cs, aZ, a0, ai, g int32
	var h, ct, cu, cv, cw, a1, aj, a2, ak, a3, al, a4, am, a5, an, a6 int32
	var ao, a7, ap, a8, aq, a9, ar, ba, bb, cx, bc, cy, bd, f, be, s int32
	var as, at, au, av, aw, ax, ay, az, bf, cz, bg, bh, d, cA, k, cB int32
	var bi, bj, cC, cD, cE, cF, bk, bl, bm, bn, c, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, cG, l, cH, cI, cJ, cK, cL, t, by, bz, n int32
	var bA, bB, bC, bD, bE, bF, e, u, bG, bH, v, bI, bJ, w, bK, bL int32
	var x, bM, bN, y, bO, bP, z, bQ, bR, A, bS, bT, B, bU, bV, C int32
	var bW, bX, o, D, cM, cN, cO, E, bY, bZ, F, b0, b1, G, b2, b3 int32
	var H, b4, b5, I, b6, b7, J, b8, b9, K, ca, cb, L, cc, cd, N int32
	var ce, cf, cg, p int32
	var O, cP, cQ, cR, cS, cT, i int64
	_, _, _, _ = cA, cB, cE, cO
	aA = 0
	ch = m.G0
	b = ch - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	j = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == aA {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 7406
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	cB = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto O
	}
	bi = k + 5792
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 8 {
		goto Q
	}
	bj = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, k+98279, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto h
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if N == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	cg = m.G1
	Fn1958(m, cg+7372, 534, cg+1003)
	a = m.M
	p = 0
f:
	m.G0 = b + 160
	return p
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 7406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, D+98279, b+32)
	a = m.M
	goto d
S:
	o = h + 2
	goto a
T:
	o = h + 3
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if C == 0 {
		p = e
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		p = e
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		p = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = e
	goto f
H:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	e = bF
	goto b
w:
	bA = m.G1
	Fn1958(m, bA+7372, 534, bA+1003)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		e = 0
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	bD = 0
	if bC != 0 {
		e = bD
		goto b
	}
	bE = n
	bF = bD
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < br {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = av
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
ac:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	cG = m.G2
	l = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	t = Fn2282(m, cH, cG+1062, cI, c, cJ, cK, cL)
	a = m.M
	if t == bx {
		n = c
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		e = t
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz == 0 {
		bE = c
		bF = t
		goto H
	}
	e = t
	goto b
J:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+152))
	bk = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if bk != 0 {
		c = bk
		goto I
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		n = bl
		goto w
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	n = bn
	goto w
c:
	be = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	au = *(*int32)(unsafe.Add(a, uint32(b)+132))
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[53])))
	if bf < 1 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if cz != 48 {
		goto J
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[53]))) = bh
	d = *(*int32)(unsafe.Add(a, uint32(bg+787972+bh<<2)+uint32(_consts[54])))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	cA = m.Env.PyObject_Init(m, d, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto I
x:
	switch l2 + -8 {
	case 0:
		goto K
	case 1:
		goto ad
	default:
		goto N
	}
y:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+87)))
	if cj&4 == 0 {
		goto ae
	}
	Y = l2 << 2
	aK = l1 + Y
	Z = b + 64 + Y
	aa = 0
af:
	ab = aa << 2
	aL = *(*int32)(unsafe.Add(a, uint32(l3+16+ab)))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aM == 0 {
		goto ag
	}
	aN = aM
	ac = b + 112 + Y
	ad = Z + 4
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ck == aL {
		goto ai
	}
	aO = 4
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aP != 0 {
		aN = aP
		ac = ac + aO
		ad = ad + aO
		goto ah
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cl = m.G1
	cm = Fn2257(m, aL, b+64, Z, b+156, cl+7406)
	a = m.M
	switch cm + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aj
	}
L:
	aS = aa + 1
	if aS != q {
		aa = aS
		goto af
	}
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aT != 0 {
		r = aT
		goto al
	}
	cq = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aU {
		goto am
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aU + 1
am:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	r = aV
al:
	if 7 < l2 {
		f = r
		goto c
	}
	aW = 0
	aX = (aW - l2) & 3
	if aX == aW {
		ai = l2
		goto an
	}
	ag = b + 112 + l2<<2
	aY = aX
	ah = l2
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cs == 0 {
		o = ah
		goto a
	}
	aZ = ah + 1
	a0 = aY + -1
	if a0 != 0 {
		ag = ag + 4
		aY = a0
		ah = aZ
		goto ao
	}
	ai = aZ
an:
	if uint32(l2+-5) < 3 {
		f = r
		goto c
	}
	g = b + 112 + ai<<2
	h = ai
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if ct == 0 {
		o = h
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cu != 0 {
		goto aq
	}
	o = h + 1
	goto a
z:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	goto y
A:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	goto z
B:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	goto A
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto B
D:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto C
E:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	goto D
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto E
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto F
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto G
ae:
	co = m.G1
	cp = Fn2259(m, l3, b+64, b+112, l2, q, co+7406, 1)
	a = m.M
	if cp < 0 {
		goto d
	}
	goto ak
aj:
	af = *(*int32)(unsafe.Add(a, uint32(aK+ab)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
aA:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cn<<2))) = af
	goto L
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(aK+ab)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	goto L
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cv == 0 {
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if cw == 0 {
		goto T
	}
	a1 = h + 4
	if a1 != 8 {
		g = g + 16
		h = a1
		goto ap
	}
	f = r
	goto c
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 0 {
		f = bb
		goto c
	}
	cx = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bc {
		goto aK
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = bc + 1
aK:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	f = bd
	goto c
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aj
	goto K
O:
	bi = k + 6863
	goto P
Q:
	bj = 8
	goto R
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, n, R, S, ay, T, az, U, aA, V, aB, W, aC, X int32
	var aD, Y, aE, Z, aF, aa, aG, ab, ch, ci, aH, cj, aI, ck, aJ, i int32
	var aK, cl, aL, cm, aM, j, aN, cn, aO, co, aP, k, aQ, cp, aR, cq int32
	var aS, l, cr, ac, cs, ad, ct, ae, cu, af, cv, ag, aT, ah, aU, ai int32
	var aV, aj, aW, ak, aX, al, aY, am, aZ, an, a0, ao, a1, a2, cw, a3 int32
	var cx, a4, ap, a5, cy, a6, cz, a7, aq, a8, cA, a9, cB, ba, ar, bb int32
	var cC, bc, cD, bd, o, cE, be, bf, cF, cG, cH, d, e, f, g, bg int32
	var t, as, at, au, av, aw, bh, cI, bi, bj, u, cJ, cK, bk, bl, bm int32
	var bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw, cL, p, cM, cN, cO int32
	var cP, cQ, v, bx, by, q, bz, bA, bB, bC, bD, bE, h, w, bF, bG int32
	var x, bH, bI, y, bJ, bK, z, bL, bM, A, bN, bO, B, bP, bQ, C int32
	var bR, bS, D, bT, bU, E, bV, bW, r, F, cR, cS, cT, G, bX, bY int32
	var H, bZ, b0, I, b1, b2, J, b3, b4, K, b5, b6, L, b7, b8, N int32
	var b9, ca, O, cb, cc, P, cd, ce, cf, s int32
	var Q, cU, cV, cW, cX, cY int64
	_, _, _, _ = cE, cH, cJ, cT
	ax = 0
	cg = m.G0
	b = cg - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	n = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == ax {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7656
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	cE = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto P
	}
	be = o + 5792
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if l2 < 5 {
		goto R
	}
	bf = 9
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, o+98279, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if P == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cf = m.G1
	Fn1958(m, cf+7622, 1215, cf+1003)
	a = m.M
	s = 0
d:
	m.G0 = b + 160
	return s
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 7656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24710
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, F+98279, b+32)
	a = m.M
	goto f
a:
	bg = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[60])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[61])))
	if bh < 1 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cI != 72 {
		goto H
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61]))) = bj
	u = *(*int32)(unsafe.Add(a, uint32(bi+787972+bj<<2)+uint32(_consts[65])))
	base.MemoryFill(m, u, int32(0), int32(72))
	cJ = m.Env.PyObject_Init(m, u, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	bo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bo {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bo + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < br {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = br + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bs {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
ac:
	cL = m.G2
	p = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	v = Fn2282(m, cM, cL+1076, cN, c, cO, cP, cQ)
	a = m.M
	if v == 0 {
		q = c
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		h = v
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by == 0 {
		bD = c
		bE = v
		goto I
	}
	h = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if z == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		s = h
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		s = h
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = h
	goto d
x:
	switch l2 + -5 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto ad
	default:
		goto O
	}
y:
	ab = 0
	ch = m.G1
	ci = Fn2256(m, l3, l1+l2<<2, b+64, ab, b+112, l2, R, ch+7656, ab)
	a = m.M
	if ci < ab {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH != 0 {
		i = aH
		goto ae
	}
	cj = m.G30
	aI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aI {
		goto af
	}
	ck = m.G30
	*(*int32)(unsafe.Add(a, uint32(ck))) = aI + 1
af:
	aJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	i = aJ
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK != 0 {
		j = aK
		goto ag
	}
	cl = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aL {
		goto ah
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL + 1
ah:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	j = aM
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN != 0 {
		k = aN
		goto ai
	}
	cn = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aO {
		goto aj
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	k = aP
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ != 0 {
		l = aQ
		goto ak
	}
	cp = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aR {
		goto al
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aR + 1
al:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	l = aS
ak:
	if 4 < uint32(l2) {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cr != 0 {
		goto am
	}
	r = l2
	goto b
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto A
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto C
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto F
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	goto G
am:
	ac = l2 + 1
	if ac == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if cs == 0 {
		r = ac
		goto b
	}
	ad = l2 + 2
	if ad == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+112+ad<<2)))
	if ct == 0 {
		r = ad
		goto b
	}
	ae = l2 + 3
	if ae == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+112+ae<<2)))
	if cu == 0 {
		r = ae
		goto b
	}
	af = l2 + 4
	if af == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+112+af<<2)))
	if cv == 0 {
		r = af
		goto b
	}
	d = j
	e = i
	f = k
	g = l
	goto a
J:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 != 0 {
		ap = a2
		goto aB
	}
	cw = m.G30
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a3 {
		goto aC
	}
	cx = m.G30
	*(*int32)(unsafe.Add(a, uint32(cx))) = a3 + 1
aC:
	a4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	ap = a4
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 != 0 {
		aq = a5
		goto aD
	}
	cy = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a6 {
		goto aE
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = a6 + 1
aE:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	aq = a7
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a8 != 0 {
		ar = a8
		goto aF
	}
	cA = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < a9 {
		goto aG
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = a9 + 1
aG:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ba
	ar = ba
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 0 {
		d = aq
		e = ap
		f = ar
		g = bb
		goto a
	}
	cC = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bc {
		goto aH
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = bc + 1
aH:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	d = aq
	e = ap
	f = ar
	g = bd
	goto a
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	goto J
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	goto K
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	goto L
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	goto M
P:
	be = o + 6863
	goto Q
R:
	bf = 5
	goto S
I:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	h = bE
	goto e
o:
	bz = m.G1
	Fn1958(m, bz+7622, 1215, bz+1003)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		h = 0
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	bC = 0
	if bB != 0 {
		h = bC
		goto e
	}
	bD = q
	bE = bC
	goto I
H:
	cK = *(*int32)(unsafe.Add(a, uint32(t)+152))
	bk = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if bk != 0 {
		c = bk
		goto T
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		q = bl
		goto o
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	q = bn
	goto o
}
func Fn4055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cf, b, ao, V, W, ap, X, aq, Y, ar, cg, ch, as, ci, E int32
	var at, F, cj, Z, ck, G, au, aa, ab, av, ac, aw, cl, H, ax, w int32
	var cm, ay, az, cn, co, cp, p, d, ad, cq, ae, I, af, aA, aB, ag int32
	var cr, aC, ah, aD, cs, ct, aE, cu, aF, cv, cw, h, ai, aG, aH, cx int32
	var cy, g, aI, aj, aJ, aK, aL, cz, cA, cB, cC, aM, aN, aO, aP, aQ int32
	var cD, ak, cE, x, aR, aS, cF, cG, cH, aT, cI, aU, cJ, aV, cK, cL int32
	var c, aW, aX, y, e, aY, cM, cN, cO, aZ, cP, cQ, cR, al, cS, cT int32
	var cU, cV, a0, cW, a1, cX, cY, l, cZ, c0, c1, a2, a3, c2, c3, J int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, i, c4, bf, c5, bg int32
	var c6, c7, j, bh, bi, bj, bk, bl, k, q, r, s, t, bm, bn, bo int32
	var bp, c8, c9, am, an, bq, br, bs, bt, bu, n, bv, u, da, bw, db int32
	var o, bx, K, by, bz, bA, bB, bC, bD, bE, bF, bG, z, A, B, C int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, dc, dd, L, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, f, b0, v, N, b1, b2, O, b3, b4, P int32
	var b5, b6, b7, Q, de, df, dg, R, b8, b9, S, ca, cb, T, cc, cd int32
	var ce, D int32
	var dh, di int64
	_, _, _ = cm, cp, dg
	U = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
	if l3 == U {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	cm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	ay = w + 5792
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto V
	}
	az = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, w+98279, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	ce = m.G1
	Fn3792(m, ce+30628, 884, ce+969)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24710
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, Q+98279, b+32)
	a = m.M
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cq = m.G63
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	I = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ae == I {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if af == 0 {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if aA < 1 {
		goto k
	}
	aB = aA
	ag = af + 16
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cr == I {
		goto g
	}
	aC = aB + -1
	if aC == 0 {
		goto k
	}
	aB = aC
	ag = ag + 4
	goto Y
t:
	switch l2 + -2 {
	case 0:
		aa = U
		goto y
	case 1:
		goto Z
	default:
		goto S
	}
u:
	cg = m.G1
	ch = Fn3958(m, l3, l1+l2<<2, b+80, b+64, l2, V, cg+30826)
	a = m.M
	if ch < 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as != 0 {
		F = as
		goto aa
	}
	ci = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
aa:
	if 1 < uint32(l2) {
		p = F
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cj == 0 {
		b7 = l2
		goto x
	}
	Z = l2 + 1
	if Z == 2 {
		p = F
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if ck == 0 {
		b7 = Z
		goto x
	}
	p = F
	goto d
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto v
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if aa != 0 {
		p = aa
		goto d
	}
	cl = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[68])))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	p = H
	goto d
Z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	aa = G
	goto y
T:
	ay = w + 6863
	goto U
V:
	az = 2
	goto W
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		D = v
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		D = v
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		D = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = v
	goto f
a:
	b0 = m.G1
	Fn3792(m, b0+30628, f, b0+969)
	a = m.M
	v = 0
	goto l
z:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	f = bZ
	goto a
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	L = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto A
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if L != 0 {
		goto ak
	}
	f = 896
	goto a
B:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto b
al:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto b
	}
	bP = K
	goto B
C:
	if A == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if z == 0 {
		f = B
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		f = B
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM == 0 {
		bY = z
		bZ = B
		goto z
	}
	f = B
	goto a
am:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c9 = m.G43
	if c8 == c9 {
		goto an
	}
	bu = b + 80 | 4
	n = 0
	bv = -2147483645
	u = j
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	da = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bw = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	o = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[71])))
	if o == 0 {
		bF = n
		bG = u
		goto ap
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bx + 1
aq:
	K = m.Env.PyObject_Vectorcall(m, u, bu, bv, o)
	a = m.M
	if n == 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if K != 0 {
		goto al
	}
	bE = 0
	bF = bE
	bG = bE
ap:
	z = 0
	A = bF
	B = 888
	C = bG
	goto C
c:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	z = q
	A = r
	B = s
	C = t
	goto C
H:
	k = bi
	q = 0
	r = bj
	s = bk
	t = bl
	goto c
r:
	c4 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[72])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bg == 0 {
		goto ar
	}
	c6 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, i, bf)
	a = m.M
	j = c6
as:
	if j != 0 {
		goto am
	}
	bh = 0
	bi = i
	bj = bh
	bk = 888
	bl = bh
	goto H
at:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		f = ai
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	be = 887
	if bd != 0 {
		f = be
		goto a
	}
	bY = g
	bZ = be
	goto z
k:
	cI = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[73])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aV == 0 {
		goto au
	}
	cK = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	c = cK
av:
	aW = 890
	if c == 0 {
		f = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
aw:
	y = 891
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ax
	}
	bi = c
	bj = 0
	bk = y
	bl = c
	goto H
g:
	ct = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[73])))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aF == 0 {
		goto ay
	}
	cv = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	h = cv
az:
	ai = 887
	if h == 0 {
		f = ai
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
aA:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	g = m.Env.PyObject_VectorcallMethod(m, cy, b+80, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto s
	}
	aj = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		aK = aj
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ
aB:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		f = ai
		goto a
	}
	cz = m.G31
	if g == cz {
		goto I
	}
	cA = m.G30
	if g == cA {
		goto I
	}
	cB = m.G5
	if g != cB {
		goto aC
	}
I:
	cC = m.G31
	aN = base.B2i32(g == cC)
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if aN == 0 {
		goto b
	}
	aQ = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[75])))
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[76])))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ak, cE)
	a = m.M
	if x == 0 {
		goto aE
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	i = x
	goto r
X:
	ah = ae
aF:
	if ah == 0 {
		goto aG
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if aD != I {
		ah = aD
		goto aF
	}
	goto g
aG:
	cs = m.G14
	if I != cs {
		goto k
	}
	goto g
ay:
	cw = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	h = cw
	goto az
aC:
	aM = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aM < 0 {
		goto at
	}
	aN = aM
	goto aD
aE:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto K
	}
	cF = m.G11
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aS, cG)
	a = m.M
	if cH != 0 {
		goto aH
	}
	f = 888
	goto a
K:
	aT = Fn3813(m, ak)
	a = m.M
	if aT != 0 {
		i = aT
		goto r
	}
	f = 888
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
au:
	cL = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	c = cL
	goto av
ax:
	aY = 0
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[77])))
	cO = m.Env.PyDict_SetItem(m, e, cN, p)
	a = m.M
	if !(aY <= cO) {
		k = c
		q = aY
		r = e
		s = y
		t = c
		goto c
	}
	aZ = 0
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[78])))
	cR = m.Env.PyDict_SetItem(m, e, cQ, ad)
	a = m.M
	if !(aZ <= cR) {
		k = c
		q = aZ
		r = e
		s = y
		t = c
		goto c
	}
	al = 0
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[79])))
	cU = m.Env.PyDict_SetItem(m, e, cT, d)
	a = m.M
	if !(al <= cU) {
		k = c
		q = al
		r = e
		s = y
		t = c
		goto c
	}
	cV = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[80])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if a1 == 0 {
		goto aI
	}
	cX = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, a0)
	a = m.M
	l = cX
aJ:
	if l != 0 {
		goto aK
	}
	k = c
	q = al
	r = e
	s = 894
	t = c
	goto c
aI:
	cY = m.Env.PyObject_GetAttr(m, d, a0)
	a = m.M
	l = cY
	goto aJ
aK:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[81])))
	c1 = m.Env.PyDict_SetItem(m, e, c0, l)
	a = m.M
	if !(0 <= c1) {
		k = c
		q = l
		r = e
		s = y
		t = c
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto L
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c3, b+80, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto N
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if J == 0 {
		f = aW
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto b
	}
	bP = J
	goto B
ar:
	c7 = m.Env.PyObject_GetAttr(m, i, bf)
	a = m.M
	j = c7
	goto as
an:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bq + 1
aL:
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bu = b + 80
	n = an
	bv = 4
	u = am
	goto ao
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		v = bV
		goto l
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	v = bX
	goto l
}
func Fn4648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b8, c, b9, d, ca, al, cb, cc, cd, ce, am, U, cf, an, cg, ch int32
	var e, ci, cj, ck, cl, ao, ap, aq, ar, G, cm, x, H, cn, co, cp int32
	var as, h, at, cq, cr, cs, au, y, I, av, aw, ct, cu, z, ax, ay int32
	var J, V, az, aA, cv, aB, cw, aC, cx, cy, p, aD, aE, cz, aF, cA int32
	var W, cB, A, aG, aH, cC, cD, cE, aI, aJ, i, cF, aK, cG, aL, cH int32
	var cI, j, aM, aN, cJ, cK, X, Y, aO, aP, aQ, aR, q, aS, B, aT int32
	var Z, n, aU, aV, aW, aX, cL, aY, aa, cM, aZ, cN, cO, a0, a1, a2 int32
	var a3, cP, ab, cQ, C, a4, a5, cR, cS, cT, a6, k, cU, a7, cV, a8 int32
	var cW, cX, g, a9, ba, cY, bb, ac, cZ, bc, c0, c1, r, c2, c3, ad int32
	var ae, bd, be, bf, bg, D, bh, s, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, c4, bq, af, c5, br, c6, c7, bs, bt, bu, c8, bv, ag, c9, bw int32
	var da, db, t, bx, by, dc, K, dd, bz, L, de, df, dg, bA, l, bB int32
	var dh, di, dj, bC, E, bD, bE, bF, dk, dl, F, bG, bH, N, ah, bI int32
	var bJ, dm, bK, dn, bL, do, dp, dq, dr, bM, ds, bN, ai, dt, bO, du int32
	var dv, f, dw, dx, dy, dz, bP, bQ, bR, bS, u, bT, bU, dA, dB, O int32
	var bV, bW, bX, bY, aj, bZ, dC, P, Q, b0, b1, R, S, b2, b3, v int32
	var w, b4, b5, b, ak, dD, b6, T, b7 int32
	b8 = m.G0
	c = b8 - 32
	m.G0 = c
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b9 != 0 {
		b7 = 0
		goto F
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ca = m.G5
	if l2 == ca {
		goto G
	}
	al = 56
	if l2 == 0 {
		b = al
		goto a
	}
	cb = m.G1
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+64609)
	a = m.M
	b = al
a:
	ak = 0
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dD == ak {
		T = ak
		goto e
	}
	b6 = m.G1
	Fn4651(m)
	a = m.M
	Fn4538(m, b6+86594, b, b6+1246)
	a = m.M
	T = ak
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4548(m, l0)
	a = m.M
	b7 = T
F:
	m.G0 = c + 32
	return b7
G:
	ce = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[83])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if an == 0 {
		goto H
	}
	cg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, U, am)
	a = m.M
	e = cg
I:
	if e != 0 {
		goto J
	}
	b = 57
	goto a
H:
	ch = m.Env.PyObject_GetAttr(m, U, am)
	a = m.M
	e = ch
	goto I
J:
	ci = m.G31
	if e == ci {
		goto i
	}
	cj = m.G30
	if e == cj {
		goto i
	}
	ck = m.G5
	if e != ck {
		goto K
	}
i:
	cl = m.G31
	ap = base.B2i32(e == cl)
L:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap == 0 {
		goto M
	}
	cm = m.G1
	x = 59
	H = m.Env.PyObject_Repr(m, G)
	a = m.M
	if H == 0 {
		b = x
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[91])))
	co = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cp = m.G17
	if co == cp {
		h = H
		goto N
	}
	as = Fn4650(m, H, cn)
	a = m.M
	if as == 0 {
		b = x
		goto a
	}
	h = as
N:
	at = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = Fn4646(m, c+20, 3, cs+35, au<<25>>31+int32(uint32(au)>>2)&7)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto O
	}
	if 1073741823 < I {
		goto k
	}
	av = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	ct = m.G6
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	z = Fn4564(m, cu, c+16, -2147483647, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	J = 58
	if z == 0 {
		b = J
		goto a
	}
	V = 0
	Fn4570(m, z, V, V, V)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		b = J
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	b = J
	goto a
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		b = w
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		b = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = w
	goto a
K:
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto L
	}
	v = e
	w = 57
	goto b
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		b = S
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		b = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b = S
	goto a
c:
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[85])))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[86])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ab, cQ)
	a = m.M
	if C == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		k = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
	k = C
n:
	cU = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[87])))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a8 == 0 {
		goto Q
	}
	cW = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	g = cW
R:
	if g != 0 {
		goto S
	}
	P = k
	Q = 62
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		b = Q
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = Q
	goto a
f:
	cF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[94])))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aL == 0 {
		goto U
	}
	cH = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = cH
V:
	if j != 0 {
		goto W
	}
	R = i
	S = 61
	goto m
O:
	if 1073741823 < I {
		b = x
		goto a
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		b = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = x
	goto a
M:
	cv = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[84])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aC == 0 {
		goto X
	}
	cx = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, G, aB)
	a = m.M
	p = cx
Y:
	if p != 0 {
		goto Z
	}
	b = 60
	goto a
X:
	cy = m.Env.PyObject_GetAttr(m, G, aB)
	a = m.M
	p = cy
	goto Y
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	cz = m.G5
	if p != cz {
		goto c
	}
	aF = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[85])))
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[95])))
	cB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, W, cB)
	a = m.M
	if A == 0 {
		goto aa
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		i = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	i = A
	goto f
aa:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto p
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aH, cD)
	a = m.M
	if cE != 0 {
		goto ab
	}
	b = 61
	goto a
p:
	aI = Fn4580(m, W)
	a = m.M
	if aI != 0 {
		i = aI
		goto f
	}
	b = 61
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
U:
	cI = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = cI
	goto V
W:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = m.G43
	if cJ == cK {
		goto ac
	}
	q = 0
	aS = c + 24
	B = j
	aT = -2147483648
ad:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	n = Fn4564(m, B, aS, aT, Z)
	a = m.M
	if q == Z {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if n != 0 {
		goto ae
	}
	b = 61
	goto a
ac:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	q = Y
	aS = c + 20
	B = X
	aT = 1
	goto ad
ae:
	cL = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[84])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aZ == 0 {
		goto ah
	}
	cN = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aa, aY, n)
	a = m.M
	a0 = cN
ai:
	if 0 <= a0 {
		goto aj
	}
	v = n
	w = 61
	goto b
ah:
	cO = m.Env.PyObject_SetAttr(m, aa, aY, n)
	a = m.M
	a0 = cO
	goto ai
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
P:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto t
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT != 0 {
		goto ak
	}
	b = 62
	goto a
t:
	a6 = Fn4580(m, ab)
	a = m.M
	if a6 != 0 {
		k = a6
		goto n
	}
	b = 62
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
Q:
	cX = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	g = cX
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cY = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[84])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bc == 0 {
		goto al
	}
	c0 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	r = c0
am:
	if r != 0 {
		goto an
	}
	R = g
	S = 62
	goto m
al:
	c1 = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	r = c1
	goto am
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G43
	if c2 == c3 {
		goto ao
	}
	D = g
	bh = c + 24
	s = 0
	bi = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	bj = 0
	o = Fn4564(m, D, bh, bi, bj)
	a = m.M
	if s == bj {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if o != 0 {
		goto aq
	}
	b = 62
	goto a
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd + 1
ar:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	D = ad
	bh = c + 20
	s = ae
	bi = 2
	goto ap
aq:
	c4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[88])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if br == 0 {
		goto at
	}
	c6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, af, bq, o)
	a = m.M
	bs = c6
au:
	if 0 <= bs {
		goto av
	}
	v = o
	w = 62
	goto b
at:
	c7 = m.Env.PyObject_SetAttr(m, af, bq, o)
	a = m.M
	bs = c7
	goto au
av:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	c8 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[88])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bw == 0 {
		goto aw
	}
	da = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, ag, bv)
	a = m.M
	t = da
ax:
	if t != 0 {
		goto ay
	}
	b = 63
	goto a
aw:
	db = m.Env.PyObject_GetAttr(m, ag, bv)
	a = m.M
	t = db
	goto ax
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	dc = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != dc {
		goto az
	}
	dd = m.G1
	bz = 65
	L = m.Env.PyObject_Repr(m, K)
	a = m.M
	if L == 0 {
		b = bz
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[91])))
	df = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dg = m.G17
	if df == dg {
		l = L
		goto aA
	}
	bA = Fn4650(m, L, de)
	a = m.M
	if bA == 0 {
		b = bz
		goto a
	}
	l = bA
aA:
	bB = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = Fn4646(m, c+20, 3, dj+43, bC<<25>>31+int32(uint32(bC)>>2)&7)
	a = m.M
	if E != 0 {
		goto aB
	}
	P = l
	Q = 65
	goto T
az:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[83])))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bL == 0 {
		goto aC
	}
	do = m.G31
	dp = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, K, bK, do)
	a = m.M
	bM = dp
aD:
	if 0 <= bM {
		goto aE
	}
	b = 66
	goto a
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto A
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	dk = m.G6
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	F = Fn4564(m, dl, c+16, -2147483647, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto B
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	N = 64
	if F == 0 {
		b = N
		goto a
	}
	ah = 0
	Fn4570(m, F, ah, ah, ah)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		b = N
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = N
	goto a
aC:
	dq = m.G31
	dr = m.Env.PyObject_SetAttr(m, K, bK, dq)
	a = m.M
	bM = dr
	goto aD
aE:
	ds = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[89])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bO == 0 {
		goto aF
	}
	du = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, ai, bN)
	a = m.M
	f = du
aG:
	if f != 0 {
		goto aH
	}
	b = 67
	goto a
aF:
	dv = m.Env.PyObject_GetAttr(m, ai, bN)
	a = m.M
	f = dv
	goto aG
aH:
	dw = m.G31
	if f == dw {
		goto C
	}
	dx = m.G30
	if f == dx {
		goto C
	}
	dy = m.G5
	if f != dy {
		goto aI
	}
C:
	dz = m.G31
	bQ = base.B2i32(f == dz)
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if bQ == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aK:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bU
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	O = m.Env.PyObject_VectorcallMethod(m, dB, c+20, int32(-2147483647), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if O != 0 {
		goto aL
	}
	b = 68
	goto a
aI:
	bP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bP {
		bQ = bP
		goto aJ
	}
	v = f
	w = 67
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		T = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bZ + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = dC
	goto e
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
}
func Fn5689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cg, b, ap, V, W, aq, X, ar, Y, as, Z, ch, ci, at, cj int32
	var E, au, F, ck, aa, cl, G, av, ab, ac, aw, ad, ax, cm, H, ay int32
	var w, cn, az, aA, co, cp, cq, p, d, ae, cr, af, I, ag, aB, aC int32
	var ah, cs, aD, ai, aE, ct, cu, aF, cv, aG, cw, cx, h, aj, aH, aI int32
	var cy, cz, g, aJ, ak, aK, aL, aM, cA, cB, cC, cD, aN, aO, aP, aQ int32
	var aR, cE, al, cF, x, aS, aT, cG, cH, cI, aU, cJ, aV, cK, aW, cL int32
	var cM, c, aX, aY, y, e, aZ, cN, cO, cP, a0, cQ, cR, cS, am, cT int32
	var cU, cV, cW, a1, cX, a2, cY, cZ, l, c0, c1, c2, a3, a4, c3, c4 int32
	var J, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, i, c5, bg, c6 int32
	var bh, c7, c8, j, bi, bj, bk, bl, bm, k, q, r, s, t, bn, bo int32
	var bp, bq, c9, da, an, ao, br, bs, bt, bu, bv, n, bw, u, db, bx int32
	var dc, o, by, K, bz, bA, bB, bC, bD, bE, bF, bG, bH, z, A, B int32
	var C, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, dd, de, L, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, f, b1, v, N, b2, b3, O, b4, b5 int32
	var P, b6, b7, b8, Q, df, dg, dh, R, b9, ca, S, cb, cc, T, cd int32
	var ce, cf, D int32
	var di, dj int64
	_, _, _ = cn, cq, dh
	U = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	if l3 == U {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	cn = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	az = w + 5792
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 2 {
		goto V
	}
	aA = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, w+98279, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto j
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	cf = m.G1
	Fn5456(m, cf+30684, 815, cf+939)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24710
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Q+98279, b+32)
	a = m.M
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = m.G63
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	if af == I {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if ag == 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aB < 1 {
		goto k
	}
	aC = aB
	ah = ag + 16
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cs == I {
		goto g
	}
	aD = aC + -1
	if aD == 0 {
		goto k
	}
	aC = aD
	ah = ah + 4
	goto Y
t:
	switch l2 + -2 {
	case 0:
		ab = U
		goto y
	case 1:
		goto Z
	default:
		goto S
	}
u:
	Z = 0
	ch = m.G1
	ci = Fn5575(m, l3, l1+l2<<2, b+80, Z, b+64, l2, V, ch+30826, Z)
	a = m.M
	if ci < Z {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		F = at
		goto aa
	}
	cj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[99])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
aa:
	if 1 < uint32(l2) {
		p = F
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if ck == 0 {
		b8 = l2
		goto x
	}
	aa = l2 + 1
	if aa == 2 {
		p = F
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if cl == 0 {
		b8 = aa
		goto x
	}
	p = F
	goto d
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto v
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	if ab != 0 {
		p = ab
		goto d
	}
	cm = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[99])))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	p = H
	goto d
Z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	ab = G
	goto y
T:
	az = w + 6863
	goto U
V:
	aA = 2
	goto W
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		D = v
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		D = v
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		D = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = v
	goto f
a:
	b1 = m.G1
	Fn5456(m, b1+30684, f, b1+939)
	a = m.M
	v = 0
	goto l
z:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	f = b0
	goto a
b:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	L = m.Env.PyObject_VectorcallMethod(m, de, b+80, int32(-2147483646), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if L != 0 {
		goto ak
	}
	f = 827
	goto a
B:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto b
al:
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto b
	}
	bQ = K
	goto B
C:
	if A == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if z == 0 {
		f = B
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		f = B
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN == 0 {
		bZ = z
		b0 = B
		goto z
	}
	f = B
	goto a
am:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	da = m.G43
	if c9 == da {
		goto an
	}
	bv = b + 80 | 4
	n = 0
	bw = -2147483645
	u = j
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	db = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bx = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	o = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[102])))
	if o == 0 {
		bG = n
		bH = u
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
aq:
	K = m.Env.PyObject_Vectorcall(m, u, bv, bw, o)
	a = m.M
	if n == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if K != 0 {
		goto al
	}
	bF = 0
	bG = bF
	bH = bF
ap:
	z = 0
	A = bG
	B = 819
	C = bH
	goto C
c:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	z = q
	A = r
	B = s
	C = t
	goto C
H:
	k = bj
	q = 0
	r = bk
	s = bl
	t = bm
	goto c
r:
	c5 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[103])))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bh == 0 {
		goto ar
	}
	c7 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	j = c7
as:
	if j != 0 {
		goto am
	}
	bi = 0
	bj = i
	bk = bi
	bl = 819
	bm = bi
	goto H
at:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		f = aj
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 818
	if be != 0 {
		f = bf
		goto a
	}
	bZ = g
	b0 = bf
	goto z
k:
	cJ = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[104])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aW == 0 {
		goto au
	}
	cL = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, d, aV)
	a = m.M
	c = cL
av:
	aX = 821
	if c == 0 {
		f = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
aw:
	y = 822
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ax
	}
	bj = c
	bk = 0
	bl = y
	bm = c
	goto H
g:
	cu = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[104])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aG == 0 {
		goto ay
	}
	cw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	h = cw
az:
	aj = 818
	if h == 0 {
		f = aj
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
aA:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	g = m.Env.PyObject_VectorcallMethod(m, cz, b+80, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto s
	}
	ak = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		aL = ak
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK
aB:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		f = aj
		goto a
	}
	cA = m.G31
	if g == cA {
		goto I
	}
	cB = m.G30
	if g == cB {
		goto I
	}
	cC = m.G5
	if g != cC {
		goto aC
	}
I:
	cD = m.G31
	aO = base.B2i32(g == cD)
aD:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if aO == 0 {
		goto b
	}
	aR = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[106])))
	al = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[107])))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cE, al, cF)
	a = m.M
	if x == 0 {
		goto aE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
	goto r
X:
	ai = af
aF:
	if ai == 0 {
		goto aG
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if aE != I {
		ai = aE
		goto aF
	}
	goto g
aG:
	ct = m.G14
	if I != ct {
		goto k
	}
	goto g
ay:
	cx = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	h = cx
	goto az
aC:
	aN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aN < 0 {
		goto at
	}
	aO = aN
	goto aD
aE:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto K
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aT, cH)
	a = m.M
	if cI != 0 {
		goto aH
	}
	f = 819
	goto a
K:
	aU = Fn5459(m, al)
	a = m.M
	if aU != 0 {
		i = aU
		goto r
	}
	f = 819
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
au:
	cM = m.Env.PyObject_GetAttr(m, d, aV)
	a = m.M
	c = cM
	goto av
ax:
	aZ = 0
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[108])))
	cP = m.Env.PyDict_SetItem(m, e, cO, p)
	a = m.M
	if !(aZ <= cP) {
		k = c
		q = aZ
		r = e
		s = y
		t = c
		goto c
	}
	a0 = 0
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[109])))
	cS = m.Env.PyDict_SetItem(m, e, cR, ae)
	a = m.M
	if !(a0 <= cS) {
		k = c
		q = a0
		r = e
		s = y
		t = c
		goto c
	}
	am = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[110])))
	cV = m.Env.PyDict_SetItem(m, e, cU, d)
	a = m.M
	if !(am <= cV) {
		k = c
		q = am
		r = e
		s = y
		t = c
		goto c
	}
	cW = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[111])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a2 == 0 {
		goto aI
	}
	cY = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	l = cY
aJ:
	if l != 0 {
		goto aK
	}
	k = c
	q = am
	r = e
	s = 825
	t = c
	goto c
aI:
	cZ = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	l = cZ
	goto aJ
aK:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[112])))
	c2 = m.Env.PyDict_SetItem(m, e, c1, l)
	a = m.M
	if !(0 <= c2) {
		k = c
		q = l
		r = e
		s = y
		t = c
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c4, b+80, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto M
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto N
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto O
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if J == 0 {
		f = aX
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto b
	}
	bQ = J
	goto B
ar:
	c8 = m.Env.PyObject_GetAttr(m, i, bg)
	a = m.M
	j = c8
	goto as
an:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < br {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = br + 1
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + 1
aM:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto P
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bv = b + 80
	n = ao
	bw = 4
	u = an
	goto ao
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		v = bW
		goto l
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	v = bY
	goto l
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cD, b, al, J, aO, am, aP, an, aQ, ao, aR, ap, aS, aq, aT int32
	var ar, cE, cF, as, aU, at, aV, au, aW, av, aX, aw, aY, K, cG, cH int32
	var cI, ax, cJ, cK, aZ, ay, a0, az, cL, a1, a2, aA, q, r, cM, cN int32
	var cO, cP, a3, cQ, cR, s, a4, t, aB, cS, cT, c, a5, a6, a7, cU int32
	var cV, a8, a9, L, ba, cW, bb, aC, bc, bd, w, cX, cY, cZ, c0, aD int32
	var be, bf, bg, c1, c2, c3, N, bh, aE, bi, aF, bj, bk, x, y, bl int32
	var bm, d, bn, bo, c4, aG, g, z, bp, c5, c6, bq, br, bs, bt, bu int32
	var e, f, h, bv, bw, bx, c7, c8, by, bz, l, n, bA, bB, bC, bD int32
	var c9, bE, aH, da, db, bF, aI, bG, dc, dd, de, df, bH, bI, O, bJ int32
	var bK, bL, bM, bN, bO, bP, aJ, P, Q, bQ, bR, bS, dg, bT, bU, dh int32
	var di, dj, R, A, B, C, D, E, F, bV, bW, aK, aL, bX, S, T int32
	var U, V, W, bY, bZ, b0, b1, b2, b3, b4, b5, b6, u, i, v, G int32
	var j, b7, b8, b9, ca, cb, aM, X, Y, Z, cc, cd, o, p, ce, cf int32
	var cg, k, aa, ch, ci, ab, cj, ck, ac, cl, cm, ad, cn, co, ae, cp int32
	var cq, H, af, dk, dl, dm, ag, cr, cs, ah, ct, cu, ai, cv, cw, aj int32
	var cx, cy, ak, cz, cA, cB, I int32
	var cC, dn, do, dp int64
	_, _, _, _, _ = cI, c0, c3, dj, dm
	aN = 0
	cD = m.G0
	b = cD - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	al = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	if l3 == aN {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto w
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 2665
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 24710
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, K+98279, b+48)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ah == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ak == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	cB = m.G1
	Fn5456(m, cB+2623, 990, cB+939)
	a = m.M
	I = 0
e:
	m.G0 = b + 176
	return I
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ag == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 2665
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 24710
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, af+98279, b+80)
	a = m.M
	goto c
Z:
	H = r + 2
	goto a
aa:
	H = r + 3
	goto a
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
ab:
	t = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	c = m.Env.PyObject_VectorcallMethod(m, cT, b+112, int32(-2147483645), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G21
	if a7 == cU {
		goto ac
	}
	cV = m.G20
	if a7 != cV {
		goto ad
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 != 2 {
		w = a8
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		bb = a9
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ba + 1
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cW
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bc <= 1073741823 {
		aF = aC
		bj = L
		bk = bc
		goto E
	}
	x = aC
	y = L
F:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		e = x
		f = y
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm == 0 {
		bs = c
		bt = x
		bu = y
		goto G
	}
	e = x
	f = y
g:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h != 0 {
		goto af
	}
	bv = m.G1
	Fn5456(m, bv+2623, 992, bv+939)
	a = m.M
	aJ = 0
H:
	X = aJ
	Y = f
	Z = e
ag:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		o = X
		p = Z
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		o = X
		p = Z
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = X
	p = Z
n:
	if p == 0 {
		k = o
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		k = o
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		k = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = o
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aa == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ab == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ac == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ad == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ae == 0 {
		I = k
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		I = k
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = k
	goto e
I:
	aZ = (1 - l2) & 3
	if aZ == 0 {
		aA = l2
		goto ah
	}
	ay = b + 144 + l2<<2
	a0 = aZ
	az = l2
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cL == 0 {
		H = az
		goto a
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ai
	}
	aA = a1
ah:
	if uint32(l2+-2) < 3 {
		goto f
	}
	q = b + 144 + aA<<2
	r = aA
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if cM == 0 {
		H = r
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cN != 0 {
		goto ak
	}
	H = r + 1
	goto a
W:
	ax = 0
	cJ = m.G1
	cK = Fn5575(m, l3, aO, b+112, ax, b+144, l2, J, cJ+2665, ax)
	a = m.M
	if cK < ax {
		goto c
	}
	goto I
w:
	if l2 != 5 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	goto f
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = 0
	cE = m.G1
	cF = Fn5575(m, l3, aO, b+112, ar, b+144, l2, J, cE+2665, ar)
	a = m.M
	if cF < ar {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto I
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	goto x
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	goto y
A:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	goto z
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	goto A
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cO == 0 {
		goto Z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cP == 0 {
		goto aa
	}
	a3 = r + 4
	if a3 != 5 {
		q = q + 16
		r = a3
		goto aj
	}
	goto f
C:
	cg = m.G1
	Fn5456(m, cg+2623, 991, cg+939)
	a = m.M
	k = 0
	goto h
b:
	if i == 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto s
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cb = m.G1
	Fn5456(m, cb+2623, G, cb+939)
	a = m.M
	aM = 0
	if u == aM {
		o = aM
		p = v
		goto n
	}
	X = aM
	Y = u
	Z = v
	goto ag
J:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	u = b2
	i = b3
	v = b4
	G = b5
	j = b6
	goto b
K:
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		u = T
		i = U
		v = V
		G = W
		j = 0
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	b0 = 0
	if bZ != 0 {
		u = T
		i = U
		v = V
		G = W
		j = b0
		goto b
	}
	b1 = S
	b2 = T
	b3 = U
	b4 = V
	b5 = W
	b6 = b0
	goto J
u:
	bX = 0
	S = c
	T = aK
	U = bX
	V = bX
	W = aL
	goto K
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		u = B
		i = C
		v = D
		G = E
		j = F
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		u = B
		i = C
		v = D
		G = E
		j = F
		goto b
	}
	b1 = A
	b2 = B
	b3 = C
	b4 = D
	b5 = E
	b6 = F
	goto J
L:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	dg = Fn5614(m)
	a = m.M
	if dg != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	bT = m.G1
	if g != 0 {
		goto aw
	}
	bU = 24710
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT + bU
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bT+49421, b+32)
	a = m.M
av:
	if g == 0 {
		goto C
	}
	R = 0
	A = g
	B = R
	C = R
	D = R
	E = 991
	F = R
	goto v
G:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	e = bt
	f = bu
	goto g
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	g = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if g != 0 {
		goto az
	}
	bQ = 0
	goto L
O:
	aK = 0
	aL = 991
	goto u
ad:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto ay
	}
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
	x = aF
	y = bj
	goto F
aA:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bi {
		x = aE
		y = N
		goto F
	}
	aF = aE
	bj = N
	bk = bi
	goto E
D:
	if w < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cX = m.G1
	cY = m.G25
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, cX+98363, b)
	a = m.M
	goto O
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 2 {
		goto aA
	}
	w = bd
	goto D
aC:
	aD = 0
	be = 991
	if w < aD {
		aK = aD
		aL = be
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	bf = m.G1
	if w == 1 {
		goto aD
	}
	bg = 24710
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + bg
	c1 = m.G25
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bf+49421, b+16)
	a = m.M
	aK = aD
	aL = be
	goto u
aD:
	bg = 98896
	goto aE
az:
	z = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if z == 0 {
		bQ = 1
		goto L
	}
	bp = 0
	c5 = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c6 = Fn5617(m, c5)
	a = m.M
	if !(bp <= c6) {
		A = g
		B = 0
		C = z
		D = bp
		E = 991
		F = d
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		e = z
		f = g
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		e = z
		f = g
		goto g
	}
	bs = d
	bt = z
	bu = g
	goto G
i:
	A = n
	B = f
	C = P
	D = e
	E = Q
	F = 0
	goto v
af:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c8 = m.G21
	if c7 != c8 {
		goto aH
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		l = t
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = by + 1
	l = t
P:
	n = m.Env.PyNumber_Add(m, h, l)
	a = m.M
	if n == 0 {
		bF = l
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c9)+64))
	if bE == 0 {
		goto aI
	}
	aH = 992
	da = m.G1
	db = m.Env.Py_EnterRecursiveCall(m, da+15237)
	a = m.M
	if db == 0 {
		goto aJ
	}
	P = 0
	Q = aH
	goto i
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		aJ = bN
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	aJ = bP
	goto H
aI:
	bH = 0
	bI = m.Env.PyObject_Call(m, aB, n, bH)
	a = m.M
	if bI != 0 {
		O = bI
		goto T
	}
	P = bH
	Q = 992
	goto i
aJ:
	aI = 0
	bG = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, aB, n, aI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		O = bG
		goto T
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc != 0 {
		P = aI
		Q = aH
		goto i
	}
	dd = m.G1
	de = m.G12
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+46857)
	a = m.M
	P = aI
	Q = aH
	goto i
Q:
	S = h
	T = f
	U = bF
	V = e
	W = 992
	goto K
aH:
	bz = m.Env.PySequence_Tuple(m, t)
	a = m.M
	if bz != 0 {
		l = bz
		goto P
	}
	bF = 0
	goto Q
aw:
	bU = 98896
	goto ax
}
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b1, b, b2, V, W, an, b3, ao, b4, l, I, b5, b6, b7, J int32
	var ap, h, X, b8, aq, b9, ar, ca, K, cb, cc, cd, as, at, ce, d int32
	var cf, au, av, n, cg, aw, ax, ay, c, ch, az, aA, o, aB, aC, aD int32
	var L, ci, p, aE, cj, N, Y, aF, aG, aH, aI, A, u, aJ, aK, aL int32
	var B, aM, aN, aO, aP, aQ, aR, aS, aT, aU, C, ck, Z, q, cl, aV int32
	var aa, aW, ab, aX, cm, O, r, s, cn, aY, co, aZ, cp, cq, e, a0 int32
	var a1, cr, ac, cs, D, a2, a3, ct, cu, cv, ad, a4, v, a5, a6, a7 int32
	var cw, a8, cx, ae, cy, E, a9, ba, cz, cA, cB, af, cC, cD, ag, bb int32
	var bc, cE, cF, w, bd, be, bf, cG, bg, cH, ah, cI, F, bh, bi, cJ int32
	var cK, cL, ai, bj, x, bk, bl, bm, cM, cN, bn, i, bo, cO, bp, aj int32
	var ak, y, G, f, bq, br, bs, bt, cP, cQ, cR, cS, cT, al, bu, bv int32
	var cU, P, Q, bw, bx, by, t, bz, bA, bB, bC, R, bD, bE, bF, bG int32
	var bH, bI, bJ, cV, bK, cW, bL, cX, cY, cZ, bM, c0, c1, c2, c3, z int32
	var bN, bO, bP, bQ, j, S, bR, bS, k, T, bT, bU, bV, bW, bX, g int32
	var U, bY, bZ, b0, H int32
	var c4 int64
	_, _ = b7, cd
	am = 0
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	b2 = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == am {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 64170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 98896
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, K+98279, b)
	a = m.M
b:
	b0 = m.G1
	Fn6214(m, b0+64138, 388, b0+2050)
	a = m.M
	H = 0
d:
	m.G0 = b + 80
	return H
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto P
	}
	k = 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bX = m.G1
	Fn6214(m, bX+64138, 390, bX+2050)
	a = m.M
	g = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		H = g
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		H = g
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bZ
	if bZ != 0 {
		H = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = g
	goto d
Q:
	ce = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	d = ce
	goto u
R:
	if l == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	b8 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[119])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if ar == X {
		goto Q
	}
	ca = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	d = ca
	goto u
s:
	if l2 != 1 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	h = J
	goto i
t:
	b3 = m.G1
	ao = 0
	b4 = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, V, b3+64170, ao)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b4 < ao {
		goto R
	}
	if l2 != 0 {
		h = l
		goto i
	}
	if l != 0 {
		h = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 64170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 98896
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, I+98279, b+32)
	a = m.M
	goto b
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto t
P:
	cf = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[120])))
	n = m.Env.X_PyType_Lookup(m, au, av)
	a = m.M
	if n == 0 {
		goto U
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cg)+136))
	if aw != 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		c = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
	c = n
v:
	ch = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[121])))
	o = m.Env.X_PyType_Lookup(m, az, aA)
	a = m.M
	if o == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+136))
	if aC != 0 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = o
	aE = aB
Z:
	cj = m.G43
	if aE == cj {
		goto aa
	}
	A = p
	u = 0
	aJ = b + 60
	aK = -2147483648
ab:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	B = Fn6204(m, A, aJ, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if u == aL {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	if B == aQ {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Z = ck
ac:
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	if q == 0 {
		goto ad
	}
	cl = m.G5
	if q != cl {
		goto ae
	}
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aV != 0 {
		Z = aV
		goto ac
	}
	aa = 0
	O = aa
	r = aa
	s = aa
af:
	cn = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[122])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aZ == 0 {
		goto ag
	}
	cp = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, h, aY)
	a = m.M
	e = cp
ah:
	a0 = 0
	if e == a0 {
		i = a0
		goto a
	}
	a1 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[124])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if D == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	v = D
ak:
	a5 = Fn6361(m, e, v)
	a = m.M
	if 0 <= a5 {
		goto al
	}
	i = v
a:
	Fn6185(m, e)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	Fn6185(m, i)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6185(m, cO)
	a = m.M
	bp = m.G1
	Fn6214(m, bp+64138, 391, bp+2050)
	a = m.M
	Fn6345(m, C, b+76, b+72, b+68)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	G = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if G == bo {
		Q = y
		goto l
	}
	f = Fn6211(m, c, G)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if f == 0 {
		Q = y
		goto l
	}
	cP = m.G31
	if f == cP {
		goto B
	}
	cQ = m.G30
	if f == cQ {
		goto B
	}
	cR = m.G5
	if f != cR {
		goto am
	}
B:
	cS = m.G31
	al = base.B2i32(f == cS)
an:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if al < 0 {
		Q = y
		goto l
	}
	if al != 0 {
		goto ao
	}
	cU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, cU, aj, ak, y)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = P
l:
	Fn6346(m, C, r, O, s)
	a = m.M
	j = Q
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		k = j
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		k = j
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = j
	goto e
m:
	j = 0
	goto f
n:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bB + 1
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = O
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	if R == bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	cV = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[125])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	if bL != 0 {
		goto aq
	}
	cX = m.Env.PyObject_Call(m, c, bK, int32(0))
	a = m.M
	z = cX
E:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto F
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if z == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		g = t
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		g = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = t
	goto c
G:
	bk = Fn6361(m, e, x)
	a = m.M
	if bk < 0 {
		i = x
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cM = m.G30
	cN = m.G31
	if bk != 0 {
		goto ar
	}
	bn = cM
as:
	t = bn
	goto n
r:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	i = bj
	goto a
I:
	bd = Fn6361(m, e, w)
	a = m.M
	if bd < 0 {
		i = w
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cG = m.G31
	if bd != 0 {
		t = cG
		goto n
	}
	bg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[126])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if F == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	x = F
	goto G
U:
	cE = m.G4
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetObject(m, cF, av)
	a = m.M
	goto m
V:
	ay = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, n, d, au)
	a = m.M
	if ay == 0 {
		goto m
	}
	c = ay
	goto v
k:
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		j = ag
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		j = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = ag
	goto f
W:
	cC = m.G4
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetObject(m, cD, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto k
X:
	L = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, o, d, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	if L == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)+4))
	p = L
	aE = ci
	goto Z
aa:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
av:
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto K
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	A = N
	u = Y
	aJ = b + 56
	aK = 1
	goto ab
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
ay:
	cm = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	O = q
	r = ab
	s = cm
	goto af
ag:
	cq = m.Env.PyObject_GetAttr(m, h, aY)
	a = m.M
	e = cq
	goto ah
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto az
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a3, cu)
	a = m.M
	if cv == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	ad = Fn6217(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	a4 = 0
	if ad == a4 {
		i = a4
		goto a
	}
	v = ad
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cw = m.G31
	if a5 != 0 {
		t = cw
		goto n
	}
	a8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[123])))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[127])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ae, cy)
	a = m.M
	if E == 0 {
		goto aA
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	w = E
	goto I
aA:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aC
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, ba, cA)
	a = m.M
	if cB == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	af = Fn6217(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	if af != 0 {
		w = af
		goto I
	}
	i = 0
	goto a
at:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aD
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bi, cK)
	a = m.M
	if cL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	ai = Fn6217(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		x = ai
		goto G
	}
	i = 0
	goto a
ar:
	bn = cN
	goto as
ao:
	Fn6185(m, aj)
	a = m.M
	Fn6185(m, ak)
	a = m.M
	Fn6185(m, y)
	a = m.M
	Fn6346(m, C, r, O, s)
	a = m.M
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		g = bw
		goto c
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	g = by
	goto c
am:
	cT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	al = cT
	goto an
aq:
	cY = m.G1
	cZ = m.Env.Py_EnterRecursiveCall(m, cY+15237)
	a = m.M
	if cZ != 0 {
		goto M
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		z = bM
		goto E
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 != 0 {
		goto M
	}
	c1 = m.G1
	c2 = m.G12
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+46857)
	a = m.M
M:
	z = 0
	goto E
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cD, b, cE, ad, ae, aC, cF, cG, o, Q, cH, cI, cJ, R, aD int32
	var k, j, cK, af, p, cL, aE, ag, S, cM, cN, cO, aF, aG, aH, ah int32
	var aI, cP, q, e, f, aJ, cQ, ai, cR, B, aK, aL, cS, cT, cU, aM int32
	var h, cV, aN, cW, aO, cX, cY, g, T, aP, cZ, aQ, c0, aR, c1, c2 int32
	var w, c3, c4, aj, ak, aS, aT, aU, aV, C, x, aW, aX, U, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var l, bg, D, bh, E, bi, i, c, bj, c5, al, c6, F, bk, bl, c7 int32
	var c8, c9, bm, d, da, db, dc, dd, bn, de, bo, am, bp, bq, an, br int32
	var df, bs, ao, bt, dg, G, bu, ap, aq, bv, dh, bw, ar, y, di, dj int32
	var dk, V, as, bx, at, by, dl, bz, au, bA, dm, bB, H, av, dn, W int32
	var bC, bD, do, dp, X, bE, bF, bG, bH, bI, bJ, aw, Y, bK, bL, bM int32
	var bN, Z, bO, bP, bQ, bR, bS, bT, z, dq, ax, r, dr, bU, ay, bV int32
	var az, bW, ds, s, t, u, bX, dt, aA, du, I, bY, bZ, dv, dw, dx int32
	var b0, n, dy, b1, dz, b2, dA, dB, v, dC, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, dD, dE, dF, aa, cg, ch, ci, cj, ck int32
	var cl, J, K, L, N, cm, ab, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, O, cz, A, ac, cA, cB, cC, P int32
	var dG int64
	_, _, _ = cJ, cO, dp
	aB = 0
	cD = m.G0
	b = cD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	cE = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	if l3 == aB {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 98896
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, S+98279, b)
	a = m.M
b:
	cC = m.G1
	Fn6668(m, cC+89132, 115, cC+1487)
	a = m.M
	P = 0
h:
	m.G0 = b + 64
	return P
G:
	aJ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[129])))
	ai = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[130])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if B == 0 {
		goto af
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		h = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aK + 1
	h = B
H:
	cV = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[131])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aO == 0 {
		goto ag
	}
	cX = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	g = cX
ah:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if g == 0 {
		goto ai
	}
	if 1073741823 < T {
		goto I
	}
	aP = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	cZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[132])))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aR == 0 {
		goto aj
	}
	c1 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, k, aQ)
	a = m.M
	w = c1
ak:
	if w == 0 {
		goto al
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = m.G43
	if c3 == c4 {
		goto am
	}
	C = g
	x = 0
	aW = b + 60
	aX = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	U = Fn6663(m, C, aW, aX)
	a = m.M
	if x == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if U == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	if e == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if f == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb == 0 {
		goto M
	}
c:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ax = dq
ao:
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	if r == 0 {
		goto ap
	}
	dr = m.G5
	if r != dr {
		goto aq
	}
ap:
	bU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bU != 0 {
		ax = bU
		goto ao
	}
	ay = 0
	s = ay
	t = ay
	u = ay
ar:
	bX = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[129])))
	aA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[133])))
	du = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aA, du)
	a = m.M
	if I == 0 {
		goto as
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		n = I
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bY + 1
	n = I
N:
	dy = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[132])))
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if b2 == 0 {
		goto at
	}
	dA = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	v = dA
au:
	if v == 0 {
		cd = n
		goto O
	}
	dC = m.Env.PyObject_DelItem(m, n, v)
	a = m.M
	if dC < 0 {
		ce = v
		cf = n
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if t == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if u == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		A = cj
		goto S
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	A = cl
S:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		P = A
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		P = A
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		P = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = A
	goto h
av:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ax:
	cP = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	e = ah
	f = cP
	goto G
ay:
	if o == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	af = cK
az:
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p == 0 {
		goto aA
	}
	cL = m.G5
	if p != cL {
		goto av
	}
aA:
	aE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aE != 0 {
		af = aE
		goto az
	}
	ag = 0
	q = ag
	e = ag
	f = ag
	goto G
E:
	if l2 != 1 {
		goto ae
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	k = R
	goto p
F:
	cF = m.G1
	cG = Fn6714(m, l3, l1+l2<<2, b+56, b+52, l2, ad, cF+89170)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cG < 0 {
		goto ay
	}
	if l2 != 0 {
		k = o
		goto p
	}
	if o != 0 {
		k = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 98896
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, Q+98279, b+32)
	a = m.M
	goto b
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto F
d:
	cz = m.G1
	Fn6668(m, cz+89132, O, cz+1487)
	a = m.M
	A = 0
	goto S
T:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = q
	if ab == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if L == 0 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if K == 0 {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if J == 0 {
		O = N
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cx {
		O = N
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cy
	if cy != 0 {
		O = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	O = N
	goto d
M:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
a:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	if l != 0 {
		goto aD
	}
	bg = 0
	i = bg
	c = bg
v:
	bj = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[129])))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[134])))
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c5, al, c6)
	a = m.M
	if F == 0 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		d = F
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk + 1
	d = F
U:
	if c == d {
		W = 1
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if -1 < db {
		goto w
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dc&64 == 0 {
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < bn {
		goto V
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if de&64 == 0 {
		goto V
	}
	bo = 1
	if c == d {
		G = bo
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if am == 0 {
		goto aF
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if bq < 1 {
		G = bp
		goto e
	}
	an = am + 16
	br = bq
aG:
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if df == d {
		goto aH
	}
	bs = br + -1
	if bs == 0 {
		G = bp
		goto e
	}
	an = an + 4
	br = bs
	goto aG
af:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aI
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aL, cT)
	a = m.M
	if cU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aM = Fn6670(m, ai)
	a = m.M
	if aM == 0 {
		goto a
	}
	h = aM
	goto H
ag:
	cY = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	g = cY
	goto ah
W:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto a
al:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto a
	}
	bf = g
	goto W
ai:
	if 1073741823 < T {
		goto a
	}
	bc = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc == 0 {
		bf = h
		goto W
	}
	goto a
aj:
	c2 = m.Env.PyObject_GetAttr(m, k, aQ)
	a = m.M
	w = c2
	goto ak
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aK:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto X
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	C = aj
	x = ak
	aW = b + 56
	aX = 2
	goto an
aD:
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bh + 1
aL:
	E = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if E == 0 {
		i = 0
		c = D
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		i = E
		c = D
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi + 1
	i = E
	c = D
	goto v
aE:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aM
	}
	c7 = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bl, c8)
	a = m.M
	if c9 == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bm = Fn6670(m, al)
	a = m.M
	if bm != 0 {
		d = bm
		goto U
	}
aN:
	J = l
	K = i
	L = c
	N = 118
	goto T
j:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto Y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	if l == 0 {
		goto Z
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if do == i {
		goto Z
	}
	dp = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
Z:
	X = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l
	if X == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if W != 0 {
		goto aO
	}
	aw = 0
	J = aw
	K = aw
	L = aw
	N = 117
	goto T
w:
	dn = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	W = dn
	goto j
V:
	if bn&67108864 == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ap {
		goto aP
	}
	av = 0
aa:
	W = av
	goto j
ab:
	W = bu
	goto j
e:
	bu = G
	goto ab
aF:
	ao = c
aQ:
	if ao == 0 {
		goto aR
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+128))
	if bt != d {
		ao = bt
		goto aQ
	}
	G = bo
	goto e
aH:
	bu = 1
	goto ab
aR:
	dg = m.G14
	G = base.B2i32(d == dg)
	goto e
aP:
	aq = d + 16
	bv = ap
aS:
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c == dh {
		goto aT
	}
	bw = bv + -1
	if bw != 0 {
		aq = aq + 4
		bv = bw
		goto aS
	}
	ar = 0
aU:
	y = *(*int32)(unsafe.Add(a, uint32(d+16+ar<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+84))
	if -1 < dj {
		goto f
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if dk&64 == 0 {
		goto f
	}
	V = 1
	if c == y {
		H = V
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if as == 0 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if bx < 1 {
		goto f
	}
	at = as + 16
	by = bx
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if dl == y {
		H = V
		goto g
	}
	bz = by + -1
	if bz == 0 {
		goto f
	}
	at = at + 4
	by = bz
	goto aW
aT:
	av = 1
	goto aa
g:
	av = H
	goto aa
aX:
	H = 0
	goto g
f:
	bB = ar + 1
	if bB != ap {
		ar = bB
		goto aU
	}
	goto aX
aV:
	au = c
aY:
	if au == 0 {
		goto aZ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bA != y {
		au = bA
		goto aY
	}
	H = V
	goto g
aZ:
	dm = m.G14
	if y == dm {
		H = V
		goto g
	}
	goto f
aO:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = bK
	if Y == bK {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = q
	if Z == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto c
	}
	goto M
aq:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bV + 1
a0:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bW {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bW + 1
a1:
	ds = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	t = az
	u = ds
	goto ar
a2:
	Fn6745(m, z, t, s, u)
	a = m.M
	O = 121
	goto d
P:
	Fn6645(m, cf)
	a = m.M
	Fn6645(m, ce)
	a = m.M
	dD = m.G54
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = Fn6743(m, z, dE)
	a = m.M
	if dF == 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)+88))
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = cg
	if aa == cg {
		goto D
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto D
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	Fn6745(m, z, t, s, u)
	a = m.M
	goto i
O:
	ce = 0
	cf = cd
	goto P
ac:
	cd = 0
	goto O
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a3
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bZ, dw)
	a = m.M
	if dx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	b0 = Fn6670(m, aA)
	a = m.M
	if b0 == 0 {
		goto ac
	}
	n = b0
	goto N
at:
	dB = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	v = dB
	goto au
}
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cq, b, aS, aT, at, au, aU, av, aV, aw, aW, ax, cr, cs, aX int32
	var P, aY, Q, ct, ay, cu, R, aZ, az, S, a0, T, a1, U, a2, F int32
	var cv, a3, a4, cw, cx, cy, V, cz, cA, d, c, W, x, p, a5, cB int32
	var a6, cC, cD, cE, a7, cF, cG, a8, cH, a9, ba, bb, bc, q, bd, be int32
	var cI, cJ, aA, aB, bf, bg, cK, X, Y, G, aC, aD, bh, bi, g, bj int32
	var bk, bl, Z, e, f, cL, aE, bm, bn, aF, bo, bp, bq, cM, cN, y int32
	var H, br, bs, aG, aH, bt, bu, h, aa, r, ab, bv, z, bw, bx, by int32
	var bz, bA, cO, cP, A, I, bB, bC, aI, aJ, bD, bE, ac, i, s, ad int32
	var bF, B, bG, bH, bI, bJ, cQ, bK, bL, bM, bN, bO, bP, t, aK, cR int32
	var cS, C, bQ, bR, bS, cT, cU, cV, cW, aL, cX, cY, cZ, ae, aM, bT int32
	var bU, c0, c1, c2, bV, c3, aN, c4, c5, c6, aO, aP, aQ, bW, af, ag int32
	var ah, ai, bX, bY, j, k, l, n, aj, bZ, b0, D, E, J, o, ak int32
	var b1, b2, b3, b4, b5, aR, K, L, N, b6, b7, u, v, w, b8, b9 int32
	var ca, cb, al, cc, cd, am, ce, cf, an, cg, ch, ci, ao, c7, c8, c9 int32
	var ap, cj, ck, aq, cl, cm, ar, cn, co, cp, O int32
	var da, db int64
	_, _, _, _ = cv, cy, cE, c9
	as = 0
	cq = m.G0
	b = cq - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aS = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto g
	}
	if at == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 14819
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24710
	cv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	a3 = F + 5792
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto X
	}
	a4 = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, F+98279, b)
	a = m.M
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	cp = m.G1
	Fn7225(m, cp+14814, 205, cp+772)
	a = m.M
	O = 0
b:
	m.G0 = b + 144
	return O
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 14819
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 24710
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ao+98279, b+48)
	a = m.M
	goto g
C:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto Z
	}
	aO = 0
	aP = x
	aQ = 206
D:
	j = aO
	k = aP
	l = aQ
	n = 0
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aj == 0 {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	D = j
	E = k
	J = l
	o = n
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	b5 = m.G1
	Fn7225(m, b5+14814, J, b5+772)
	a = m.M
	aR = 0
	if p == aR {
		u = D
		v = E
		w = aR
		goto l
	}
	K = D
	L = E
	N = aR
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		u = K
		v = L
		w = N
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		u = K
		v = L
		w = N
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	u = K
	v = L
	w = N
l:
	if v == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if u == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		O = w
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		O = w
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ch
	if ch != 0 {
		O = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	O = w
	goto b
e:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = cA
	c = V
	W = cz
	goto C
x:
	switch l2 + -2 {
	case 0:
		az = as
		goto F
	case 1:
		goto aa
	default:
		goto U
	}
y:
	ax = 0
	cr = m.G1
	cs = Fn7273(m, l3, l1+l2<<2, b+80, ax, b+104, l2, at, cr+14819, ax)
	a = m.M
	if cs < ax {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX != 0 {
		Q = aX
		goto ab
	}
	P = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	Q = P
ab:
	if 1 < uint32(l2) {
		V = Q
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if ct == 0 {
		ci = l2
		goto B
	}
	ay = l2 + 1
	if ay == 2 {
		V = Q
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+104+ay<<2)))
	if cu == 0 {
		ci = ay
		goto B
	}
	V = Q
	goto e
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	goto y
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	goto z
T:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	goto A
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if az != 0 {
		d = T
		c = az
		W = S
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = U
	goto e
aa:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	az = R
	goto F
V:
	a3 = F + 6863
	goto W
X:
	a4 = 2
	goto Y
G:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		j = af
		k = ag
		l = ah
		n = ai
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		j = af
		k = ag
		l = ah
		n = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = af
	k = ag
	l = ah
	n = ai
	goto c
H:
	af = aF
	ag = aE
	ah = 208
	ai = bW
	goto G
I:
	bW = 0
	goto H
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	K = e
	L = f
	N = aN
	goto E
Z:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	cB = m.G5
	if d == cB {
		a6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 20833
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, a6+98539, b+32)
		a = m.M
		aO = 0
		aP = a5
		aQ = 207
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G9
	cG = m.G1
	if a7 == cF {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[137])))
	cH = m.G28
	if a7 != cH {
		goto am
	}
al:
	a9 = m.Env.PyDict_Size(m, d)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba <= 1073741823 {
		goto an
	}
	G = d
	aC = a9
	aD = 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if G != 0 {
		g = G
		bj = aC
		bk = aD
		goto K
	}
	bh = 0
ao:
	bi = 0
	D = bi
	E = bi
	J = 207
	o = bh
	goto d
K:
	bl = b + 84
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	e = Z
	f = Z
ap:
	cL = Fn7300(m, g, bj, b+140, b+136, b+132, bk)
	a = m.M
	switch cL + 1 {
	case 0:
		af = e
		ag = f
		ah = 207
		ai = Z
		goto G
	case 1:
		goto aq
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G43
	if cM == cN {
		goto as
	}
	h = 0
	aa = -2147483646
	r = c
	ab = bl
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bv = 0
	z = Fn7227(m, r, ab, aa, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	if h == bv {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if z == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
at:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G43
	if cO == cP {
		goto au
	}
	ac = -2147483646
	i = 0
	s = c
	ad = bl
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bF = 0
	B = Fn7227(m, s, ad, ac, bF)
	a = m.M
	if i == bF {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if B == 0 {
		goto I
	}
	cQ = m.Env.PyDict_SetItem(m, p, B, z)
	a = m.M
	if 0 <= cQ {
		goto av
	}
	bW = B
	goto H
N:
	g = q
	bj = 0
	bk = bc
	goto K
am:
	if a8 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bc = 0
	q = m.Env.PyObject_VectorcallMethod(m, a8, b+80, int32(-2147483647), bc)
	a = m.M
	if q != 0 {
		goto ax
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	bh = bd
	goto ao
an:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + bb
	G = d
	aC = a9
	aD = bb
	goto J
f:
	G = X
	aC = Y
	aD = 0
	goto J
aw:
	cK = m.Env.PyObject_GetIter(m, d)
	a = m.M
	X = cK
	Y = 0
	goto f
ax:
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = m.G21
	if be == cI {
		goto N
	}
	cJ = m.G20
	if be == cJ {
		goto N
	}
	aA = m.Env.PyObject_GetIter(m, q)
	a = m.M
	aB = 0
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		X = aA
		Y = aB
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		X = aA
		Y = aB
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	X = aA
	Y = aB
	goto f
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7296(m, t, b+128, b+124, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[138])))
	C = Fn7227(m, cS, b+84, -2147483647, aK)
	a = m.M
	if C == aK {
		goto P
	}
	bQ = Fn7284(m, W, C)
	a = m.M
	if bQ == 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7298(m, t, cT, cU, cV)
	a = m.M
	K = e
	L = f
	N = bQ
	goto E
as:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bs + 1
az:
	aG = 3
	aH = b + 80
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		h = y
		aa = aG
		r = H
		ab = aH
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		h = y
		aa = aG
		r = H
		ab = aH
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = y
	aa = aG
	r = H
	ab = aH
	goto s
au:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bB + 1
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bC + 1
aB:
	aI = 3
	aJ = b + 80
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		ac = aI
		i = A
		s = I
		ad = aJ
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		ac = aI
		i = A
		s = I
		ad = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = aI
	i = A
	s = I
	ad = aJ
	goto u
av:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e = aF
	f = aE
	goto ap
P:
	Fn7203(m, C)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn7203(m, cW)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	cX = m.G54
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = Fn7297(m, t, cY)
	a = m.M
	if cZ == aL {
		goto aC
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)+88))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aM
	if ae == aM {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7298(m, t, c0, c1, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	c3 = m.G28
	aN = Fn7227(m, c3, b+84, -2147483647, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	if aN != 0 {
		goto ak
	}
	j = e
	k = f
	l = 217
	n = aM
	goto c
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7298(m, t, c4, c5, c6)
	a = m.M
	aO = e
	aP = f
	aQ = 214
	goto D
}
func Fn8143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, ca, b, c, cb, cc, aw, cd, ce, cf, cg, k, ax, ch, ay, ac int32
	var ci, az, cj, ck, l, aA, aB, cl, aC, cm, aD, cn, co, r, aE, aF int32
	var cp, aG, ad, cq, aH, cr, cs, v, B, C, D, aI, aJ, ct, cu, cv int32
	var E, aK, aL, aM, aN, aO, aP, aQ, cw, cx, N, aR, aS, F, aT, cy int32
	var cz, aU, aV, O, cA, aW, aX, aY, aZ, a0, a1, a2, cB, a3, cC, cD int32
	var ae, w, d, s, cE, cF, a4, cG, af, a5, ag, a6, a7, ah, ai, a8 int32
	var a9, cH, cI, cJ, ba, bb, cK, bc, aj, cL, bd, cM, cN, i, cO, cP int32
	var cQ, cR, be, bf, bg, bh, bi, cS, G, bj, cT, bk, ak, cU, bl, cV int32
	var cW, x, cX, cY, y, bm, bn, bo, cZ, c0, c1, al, bp, c2, c3, H int32
	var c4, P, bq, c5, br, c6, c7, c8, I, bs, c9, da, Q, bt, R, bu int32
	var bv, db, am, dc, dd, de, df, z, bw, dg, dh, di, bx, n, by, bz int32
	var bA, dj, dk, dl, bB, bC, bD, S, bE, bF, t, bG, dm, an, dn, do int32
	var J, dp, dq, u, bH, bI, bJ, bK, dr, bL, T, ds, bM, o, dt, du int32
	var bN, dv, dw, U, bO, bP, dx, bQ, bR, A, bS, bT, ao, bU, bV, V int32
	var bW, bX, bY, bZ, b0, b1, ap, aq, ar, as, b2, dy, dz, dA, dB, f int32
	var g, h, W, X, Y, at, b3, b4, p, q, j, b5, b6, Z, aa, b7 int32
	var b8, e, dC, b9, ab, au, dD, K, L int32
	_ = dB
	av = 0
	ca = m.G0
	b = ca - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cb {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	default:
		K = b
		L = av
	}
d:
	m.G0 = K + 48
	return L
p:
	dD = *(*int32)(unsafe.Add(a, uint32(au)+44))
	K = au
	L = dD
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7977(m, l0)
	a = m.M
	au = ab
	goto p
a:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == 0 {
		ab = b
		goto e
	}
	b9 = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, b9+37098, e, b9+1698)
	a = m.M
	ab = b
	goto e
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		e = aa
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		e = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto a
c:
	if j == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if p == 0 {
		e = q
		goto a
	}
	Z = p
	aa = q
	goto q
r:
	at = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		p = at
		q = W
		j = Y
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		p = at
		q = W
		j = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	p = at
	q = W
	j = Y
	goto c
b:
	if g != 0 {
		W = f
		X = g
		Y = h
		goto r
	}
	p = 0
	q = f
	j = h
	goto c
j:
	b2 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b2+24481, b)
	a = m.M
	f = ap
	g = aq
	h = ar
	goto b
s:
	ap = bZ
	aq = bY
	ar = b0
	as = b1
	goto j
k:
	s = ae
U:
	if w != 0 {
		goto V
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cE != cF {
		goto W
	}
	if a4 <= s {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(cG+s<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a5 < 1073741824 {
		a7 = a5
		ah = af
		goto t
	}
	ai = af
u:
	Q = s + 1
	bt = ai
X:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	if R == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	db = m.G1
	am = 0
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[139])))
	de = m.Env.PyObject_HasAttrWithError(m, dc, dd)
	a = m.M
	switch de + 1 {
	case 0:
		f = 192
		g = d
		h = am
		goto b
	case 1:
		goto Y
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bG + 1
Z:
	dm = m.G1
	an = 196
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[140])))
	J = m.Env.PyNumber_Add(m, dn, do)
	a = m.M
	if J != 0 {
		goto aa
	}
	f = an
	g = d
	h = t
	goto b
v:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = cD
	w = cC
	d = a3
	goto k
T:
	if l2 != 0 {
		goto ab
	}
	e = 201
	goto a
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	if l2 != 0 {
		a3 = aZ
		goto v
	}
	f = 196
	g = aZ
	h = a0
	goto b
R:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	if l2 != 0 {
		a3 = aX
		goto v
	}
	f = 193
	g = aX
	h = aY
	goto b
Q:
	if l2 != 0 {
		goto ac
	}
	e = 187
	goto a
P:
	cc = m.G5
	if l2 == cc {
		goto ad
	}
	aw = 186
	if l2 == 0 {
		e = aw
		goto a
	}
	cd = m.G1
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.Env.PyErr_SetString(m, cf, cd+30419)
	a = m.M
	e = aw
	goto a
ad:
	cg = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[141])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
ae:
	ch = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[142])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if az == 0 {
		goto af
	}
	cj = m.T0[az].(func(*base.Module, int32, int32) int32)(m, ac, ay)
	a = m.M
	l = cj
ag:
	aA = 0
	aB = 189
	if l != 0 {
		goto ah
	}
	B = 0
	C = aB
	D = aA
w:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		p = B
		q = C
		j = D
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		p = B
		q = C
		j = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = B
	q = C
	j = D
	goto c
af:
	ck = m.Env.PyObject_GetAttr(m, ac, ay)
	a = m.M
	l = ck
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	E = m.Env.PyObject_VectorcallMethod(m, cv, b+16, int32(-2147483644), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if E != 0 {
		goto aj
	}
	e = 187
	goto a
ah:
	cl = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[144])))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aD == 0 {
		goto ak
	}
	cn = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, l, aC)
	a = m.M
	r = cn
al:
	if r != 0 {
		goto am
	}
	B = 0
	C = aB
	D = l
	goto w
ak:
	co = m.Env.PyObject_GetAttr(m, l, aC)
	a = m.M
	r = co
	goto al
am:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[145])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto an
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, ad, aG)
	a = m.M
	v = cr
ao:
	if v != 0 {
		goto ai
	}
	B = r
	C = 190
	D = aA
	goto w
an:
	cs = m.Env.PyObject_GetAttr(m, ad, aG)
	a = m.M
	v = cs
	goto ao
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = m.G17
	if aQ == cw {
		goto ap
	}
	cx = m.G5
	if E != cx {
		bY = E
		bZ = 187
		b0 = 0
		b1 = aQ
		goto s
	}
ap:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = b
	L = E
	goto d
ac:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cy = m.G20
	if aT == cy {
		goto aq
	}
	cz = m.G21
	if aT != cz {
		goto ar
	}
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		aV = 0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aU + 1
	aV = 0
as:
	ae = 0
	w = aV
	d = F
	goto k
ar:
	O = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if O == 0 {
		e = 191
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cA)+112))
	if aW != 0 {
		ae = -1
		w = aW
		d = O
		goto k
	}
	W = 191
	X = O
	Y = 0
	goto r
ab:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		ab = b
		goto e
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = a2 + 1
	ab = b
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	au = b
	goto p
f:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cK = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[146])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bd == 0 {
		goto at
	}
	cM = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, aj, bc)
	a = m.M
	i = cM
au:
	if i != 0 {
		goto av
	}
	e = 197
	goto a
V:
	a8 = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a8 != 0 {
		Q = s
		bt = a8
		goto X
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto f
	}
	cH = m.G22
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn7990(m, a9, cI)
	a = m.M
	if cJ != 0 {
		goto aw
	}
	f = 191
	g = d
	h = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
	ai = ah
	goto u
W:
	if a4 <= s {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16+s<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		ai = ag
		goto u
	}
	a7 = a6
	ah = ag
	goto t
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
at:
	cN = m.Env.PyObject_GetAttr(m, aj, bc)
	a = m.M
	i = cN
	goto au
av:
	cO = m.G31
	if i == cO {
		goto D
	}
	cP = m.G30
	if i == cP {
		goto D
	}
	cQ = m.G5
	if i != cQ {
		goto ax
	}
D:
	cR = m.G31
	bg = base.B2i32(i == cR)
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bg == 0 {
		goto az
	}
	cS = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[147])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bj + 1
aA:
	cT = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[146])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bl == 0 {
		goto aB
	}
	cV = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ak, bk)
	a = m.M
	x = cV
aC:
	if x != 0 {
		goto aD
	}
	Z = G
	aa = 198
	goto q
ax:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if be <= bf {
		bg = bf
		goto ay
	}
	f = 197
	g = i
	h = be
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	c4 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[148])))
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		br = H
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = c5
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[143])))
	I = m.Env.PyObject_VectorcallMethod(m, c8, b+16, int32(-2147483645), int32(0))
	a = m.M
	Fn7932(m, P)
	a = m.M
	if I != 0 {
		goto aF
	}
	e = 201
	goto a
az:
	c1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[149])))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		H = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[149])))
	H = c3
	goto g
aB:
	cW = m.Env.PyObject_GetAttr(m, ak, bk)
	a = m.M
	x = cW
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = m.Env.PyObject_VectorcallMethod(m, cY, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn7932(m, G)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if y == 0 {
		e = 198
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cZ = m.G17
	if bo == cZ {
		H = y
		goto g
	}
	c0 = m.G5
	if y == c0 {
		H = y
		goto g
	}
	ap = 198
	aq = y
	ar = 0
	as = bo
	goto j
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c9 = m.G17
	if bs == c9 {
		goto aG
	}
	da = m.G5
	if I != da {
		bY = I
		bZ = 201
		b0 = 0
		b1 = bs
		goto s
	}
aG:
	Fn7988(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	K = b
	L = I
	goto d
Y:
	df = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[150])))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bw + 1
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	bx = 0
	n = m.Env.PyObject_VectorcallMethod(m, di, b+16, int32(-2147483646), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if n == 0 {
		f = 194
		g = d
		h = bx
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dj = m.G17
	if bA == dj {
		goto aI
	}
	dk = m.G5
	if n != dk {
		ap = 194
		aq = d
		ar = n
		as = bA
		goto j
	}
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = m.Env.PyNumber_Add(m, dl, n)
	a = m.M
	if bB == 0 {
		f = 193
		g = d
		h = n
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	K = b
	L = bB
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = m.Env.PyObject_VectorcallMethod(m, dq, b+16, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	if u == 0 {
		f = an
		g = d
		h = am
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dr)+108))
	if bL == 0 {
		goto aJ
	}
	T = m.T0[bL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if T == 0 {
		goto K
	}
	ds = m.Env.PyIter_Check(m, T)
	a = m.M
	if ds != 0 {
		o = T
		goto L
	}
	Fn8144(m, T)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	A = -1
h:
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if A == 1 {
		goto B
	}
	if A != 0 {
		f = an
		g = d
		h = am
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	s = Q
	goto U
L:
	dt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+112))
	bN = m.T0[du].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	if bN != 0 {
		goto aK
	}
	dv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dw = Fn7989(m, dv, b+44)
	a = m.M
	if dw != 0 {
		goto aL
	}
	U = 0
aM:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= bO {
		A = U
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		A = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = U
	goto h
aJ:
	bM = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bM == 0 {
		goto K
	}
	o = bM
	goto L
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+40))
	if bQ == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if bR == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bR
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	A = 1
	goto h
aL:
	U = -1
	goto aM
	goto B
}
func Fn8267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cg, b, ch, ab, ac, au, ad, ci, cj, n, N, ck, cl, cm, O int32
	var av, e, aw, ax, cn, ae, co, v, ay, P, cp, cq, cr, az, aA, aB int32
	var cs, ct, cu, aC, g, cv, cw, af, ag, aD, aE, aF, aG, aH, w, q int32
	var aI, cx, cy, c, aJ, aK, aL, aM, aN, cz, cA, aO, aP, Q, aQ, cB int32
	var ah, R, aR, cC, aS, ai, aT, aU, x, cD, cE, cF, cG, aV, aW, cH int32
	var cI, cJ, S, aX, T, aY, aj, aZ, a0, a1, a2, ak, y, z, A, a3 int32
	var a4, d, a5, a6, cK, a7, cL, U, k, cM, r, cN, B, cO, cP, a8 int32
	var a9, ba, bb, bc, bd, h, l, o, be, bf, bg, cQ, al, cR, C, bh int32
	var bi, cS, cT, cU, bj, i, cV, cW, am, an, bk, bl, bm, bn, s, bo int32
	var D, bp, cX, cY, f, bq, br, bs, bt, bu, bv, bw, cZ, ao, c0, E int32
	var bx, by, c1, c2, c3, bz, bA, j, c4, c5, ap, aq, bB, bC, bD, bE int32
	var t, F, bF, bG, V, bH, bI, bJ, bK, bL, bM, W, bN, bO, G, H int32
	var bP, bQ, X, bR, bS, bT, bU, ar, Y, as, bV, bW, c6, c7, c8, c9 int32
	var da, I, bX, bY, Z, bZ, b0, J, K, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, p, u, cb, cc, aa, cd, ce, cf, L int32
	var db int64
	_, _, _, _, _ = cm, cr, cG, cJ, da
	at = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	ch = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	if l3 == at {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 4957
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 98896
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+98279, b+48)
	a = m.M
a:
	cf = m.G1
	Fn7966(m, cf+4930, 1196, cf+1698)
	a = m.M
	L = 0
c:
	m.G0 = b + 128
	return L
d:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		L = p
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		L = p
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		L = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = p
	goto c
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ca = m.G1
	Fn7966(m, ca+4930, 1208, ca+1698)
	a = m.M
	p = 0
	u = e
	goto d
w:
	if k == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if J == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	if K == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	b7 = m.G1
	Fn7966(m, b7+4930, 1208, b7+1698)
	a = m.M
	p = 0
	u = e
	goto d
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	J = bY
	K = bX
	goto w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c6 = Fn8220(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+49421, b+32)
	a = m.M
V:
	I = 0
	if Y == I {
		J = I
		K = I
		goto w
	}
	bX = I
	bY = I
	Z = Y
	goto x
A:
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	p = bQ
	u = l
	goto d
b:
	bP = m.G1
	Fn7966(m, bP+4930, H, bP+1698)
	a = m.M
	bQ = 0
	X = G
	goto A
k:
	G = h
	H = 1209
	goto b
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G43
	if c4 == c5 {
		goto W
	}
	t = 0
	F = j
	bF = b + 116
	bG = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	V = Fn7958(m, F, bF, bG)
	a = m.M
	if t == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if V != 0 {
		goto Y
	}
	G = f
	H = 1210
	goto b
n:
	bA = m.G1
	Fn7966(m, bA+4930, 1208, bA+1698)
	a = m.M
	p = 0
	u = e
	goto d
o:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G43
	if cv == cw {
		goto Z
	}
	aH = b + 116
	w = g
	q = 0
	aI = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn7958(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G21
	if aN == cz {
		goto ab
	}
	cA = m.G20
	if aN != cA {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 3 {
		x = aO
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		ah = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = cB
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cC
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aT <= 1073741823 {
		a0 = aT
		a1 = Q
		a2 = R
		ak = ai
		goto G
	}
	y = Q
	z = R
	A = ai
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		h = y
		l = z
		o = A
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 == 0 {
		ba = c
		bb = y
		bc = z
		bd = A
		goto I
	}
	h = y
	l = z
	o = A
f:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bg = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[152])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[155])))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, al, cR)
	a = m.M
	if C == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		i = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	i = C
K:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G43
	if cV == cW {
		goto ag
	}
	s = 0
	bo = b + 116
	D = i
	bp = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn7958(m, D, bo, bp)
	a = m.M
	if s == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bw = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[152])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ao, c0)
	a = m.M
	if E == 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		j = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	j = E
	goto l
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ak
	}
	cs = m.G11
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn7969(m, ae)
	a = m.M
	if aC == 0 {
		goto n
	}
	g = aC
	goto o
al:
	if n == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
am:
	ax = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[153])))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ae, co)
	a = m.M
	if v == 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	g = v
	goto o
s:
	if l2 != 1 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
	goto r
t:
	ad = 0
	ci = m.G1
	cj = Fn8112(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+4957, ad)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ad {
		goto al
	}
	if l2 != 0 {
		e = n
		goto r
	}
	if n != 0 {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 4957
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 98896
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+98279, b+80)
	a = m.M
	goto a
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto t
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto N
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aH = b + 112
	w = af
	q = ag
	aI = 3
	goto aa
I:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	h = bb
	l = bc
	o = bd
	goto f
ac:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cK = m.G1
	a7 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto ar
	}
	ar = cK + 24710
	Y = a7
	as = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	y = a1
	z = a2
	A = ak
	goto H
as:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
at:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aZ {
		y = S
		z = T
		A = aj
		goto H
	}
	a0 = aZ
	a1 = S
	a2 = T
	ak = aj
	goto G
F:
	if x < 4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cD = m.G1
	cE = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+98363, b)
	a = m.M
	goto e
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 3 {
		goto as
	}
	x = aU
	goto F
av:
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aV = m.G1
	if x == 1 {
		goto aw
	}
	aW = 24710
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G25
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+49421, b+16)
	a = m.M
	goto e
aw:
	aW = 98896
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 98896
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 24710
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn8223(m, cO, 3)
	a = m.M
	if !(0 <= cP) {
		bX = d
		bY = B
		Z = r
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		h = k
		l = r
		o = B
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		h = k
		l = r
		o = B
		goto f
	}
	ba = d
	bb = k
	bc = r
	bd = B
	goto I
af:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn7969(m, al)
	a = m.M
	if bj == 0 {
		goto k
	}
	i = bj
	goto K
ag:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	s = an
	bo = b + 112
	D = am
	bp = 3
	goto ah
ai:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, by, c2)
	a = m.M
	if c3 != 0 {
		goto aB
	}
	G = f
	H = 1210
	goto b
Q:
	bz = Fn7969(m, ao)
	a = m.M
	if bz != 0 {
		j = bz
		goto l
	}
	G = f
	H = 1210
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
W:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = aq
	F = ap
	bF = b + 112
	bG = 2
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W == 0 {
		G = f
		H = 1211
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l
	bQ = W
	X = f
	goto A
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cg, b, ch, ab, ac, au, ad, ci, cj, n, N, ck, cl, cm, O int32
	var av, e, aw, ax, cn, ae, co, v, ay, P, cp, cq, cr, az, aA, aB int32
	var cs, ct, cu, aC, g, cv, cw, af, ag, aD, aE, aF, aG, aH, w, q int32
	var aI, cx, cy, c, aJ, aK, aL, aM, aN, cz, cA, aO, aP, Q, aQ, cB int32
	var ah, R, aR, cC, aS, ai, aT, aU, x, cD, cE, cF, cG, aV, aW, cH int32
	var cI, cJ, S, aX, T, aY, aj, aZ, a0, a1, a2, ak, y, z, A, a3 int32
	var a4, d, a5, a6, cK, a7, cL, U, k, cM, r, cN, B, cO, cP, a8 int32
	var a9, ba, bb, bc, bd, h, l, o, be, bf, bg, cQ, al, cR, C, bh int32
	var bi, cS, cT, cU, bj, i, cV, cW, am, an, bk, bl, bm, bn, s, bo int32
	var D, bp, cX, cY, f, bq, br, bs, bt, bu, bv, bw, cZ, ao, c0, E int32
	var bx, by, c1, c2, c3, bz, bA, j, c4, c5, ap, aq, bB, bC, bD, bE int32
	var t, F, bF, bG, V, bH, bI, bJ, bK, bL, bM, W, bN, bO, G, H int32
	var bP, bQ, X, bR, bS, bT, bU, ar, Y, as, bV, bW, c6, c7, c8, c9 int32
	var da, I, bX, bY, Z, bZ, b0, J, K, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, p, u, cb, cc, aa, cd, ce, cf, L int32
	var db int64
	_, _, _, _, _ = cm, cr, cG, cJ, da
	at = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	ch = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	if l3 == at {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 10225
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 98896
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+98279, b+48)
	a = m.M
a:
	cf = m.G1
	Fn7966(m, cf+10198, 1213, cf+1698)
	a = m.M
	L = 0
c:
	m.G0 = b + 128
	return L
d:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		L = p
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		L = p
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		L = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = p
	goto c
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ca = m.G1
	Fn7966(m, ca+10198, 1223, ca+1698)
	a = m.M
	p = 0
	u = e
	goto d
w:
	if k == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if J == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	if K == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	b7 = m.G1
	Fn7966(m, b7+10198, 1223, b7+1698)
	a = m.M
	p = 0
	u = e
	goto d
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	J = bY
	K = bX
	goto w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c6 = Fn8220(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+49421, b+32)
	a = m.M
V:
	I = 0
	if Y == I {
		J = I
		K = I
		goto w
	}
	bX = I
	bY = I
	Z = Y
	goto x
A:
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	p = bQ
	u = l
	goto d
b:
	bP = m.G1
	Fn7966(m, bP+10198, H, bP+1698)
	a = m.M
	bQ = 0
	X = G
	goto A
k:
	G = h
	H = 1224
	goto b
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G43
	if c4 == c5 {
		goto W
	}
	t = 0
	F = j
	bF = b + 116
	bG = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	V = Fn7958(m, F, bF, bG)
	a = m.M
	if t == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if V != 0 {
		goto Y
	}
	G = f
	H = 1225
	goto b
n:
	bA = m.G1
	Fn7966(m, bA+10198, 1223, bA+1698)
	a = m.M
	p = 0
	u = e
	goto d
o:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G43
	if cv == cw {
		goto Z
	}
	aH = b + 116
	w = g
	q = 0
	aI = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn7958(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G21
	if aN == cz {
		goto ab
	}
	cA = m.G20
	if aN != cA {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 3 {
		x = aO
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		ah = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = cB
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cC
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aT <= 1073741823 {
		a0 = aT
		a1 = Q
		a2 = R
		ak = ai
		goto G
	}
	y = Q
	z = R
	A = ai
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		h = y
		l = z
		o = A
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 == 0 {
		ba = c
		bb = y
		bc = z
		bd = A
		goto I
	}
	h = y
	l = z
	o = A
f:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bg = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[152])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[159])))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, al, cR)
	a = m.M
	if C == 0 {
		goto af
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		i = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bh + 1
	i = C
K:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G43
	if cV == cW {
		goto ag
	}
	s = 0
	bo = b + 116
	D = i
	bp = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn7958(m, D, bo, bp)
	a = m.M
	if s == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bw = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[152])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ao, c0)
	a = m.M
	if E == 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		j = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	j = E
	goto l
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ak
	}
	cs = m.G11
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn7969(m, ae)
	a = m.M
	if aC == 0 {
		goto n
	}
	g = aC
	goto o
al:
	if n == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
am:
	ax = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[153])))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ae, co)
	a = m.M
	if v == 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	g = v
	goto o
s:
	if l2 != 1 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
	goto r
t:
	ad = 0
	ci = m.G1
	cj = Fn8112(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+10225, ad)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ad {
		goto al
	}
	if l2 != 0 {
		e = n
		goto r
	}
	if n != 0 {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 10225
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 98896
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+98279, b+80)
	a = m.M
	goto a
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto t
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto N
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aH = b + 112
	w = af
	q = ag
	aI = 3
	goto aa
I:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	h = bb
	l = bc
	o = bd
	goto f
ac:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cK = m.G1
	a7 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto ar
	}
	ar = cK + 24710
	Y = a7
	as = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
	y = a1
	z = a2
	A = ak
	goto H
as:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
at:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741824 <= aZ {
		y = S
		z = T
		A = aj
		goto H
	}
	a0 = aZ
	a1 = S
	a2 = T
	ak = aj
	goto G
F:
	if x < 4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cD = m.G1
	cE = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+98363, b)
	a = m.M
	goto e
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 3 {
		goto as
	}
	x = aU
	goto F
av:
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aV = m.G1
	if x == 1 {
		goto aw
	}
	aW = 24710
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G25
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+49421, b+16)
	a = m.M
	goto e
aw:
	aW = 98896
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 98896
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 24710
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn8223(m, cO, 3)
	a = m.M
	if !(0 <= cP) {
		bX = d
		bY = B
		Z = r
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		h = k
		l = r
		o = B
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		h = k
		l = r
		o = B
		goto f
	}
	ba = d
	bb = k
	bc = r
	bd = B
	goto I
af:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn7969(m, al)
	a = m.M
	if bj == 0 {
		goto k
	}
	i = bj
	goto K
ag:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	s = an
	bo = b + 112
	D = am
	bp = 3
	goto ah
ai:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, by, c2)
	a = m.M
	if c3 != 0 {
		goto aB
	}
	G = f
	H = 1225
	goto b
Q:
	bz = Fn7969(m, ao)
	a = m.M
	if bz != 0 {
		j = bz
		goto l
	}
	G = f
	H = 1225
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
W:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = aq
	F = ap
	bF = b + 112
	bG = 2
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W == 0 {
		G = f
		H = 1226
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bO + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l
	bQ = W
	X = f
	goto A
}
func Fn8626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aF, cz, U, aG, ak, aH, al, aI, am, cA, cB, an, aJ, ao int32
	var aK, V, cC, cD, cE, ap, cF, cG, aL, aq, ar, aM, cH, aN, aO, as int32
	var v, w, cI, cJ, cK, cL, aP, aQ, at, l, aR, cM, aS, cN, aT, cO int32
	var cP, g, W, aU, aV, cQ, aW, cR, aX, au, cS, cT, aY, av, aZ, cU int32
	var cV, cW, cX, a0, a1, c, a2, a3, a4, cY, cZ, a5, a6, X, a7, c0 int32
	var a8, aw, a9, ba, A, c1, c2, c3, c4, ax, bb, bc, c5, c6, c7, Y int32
	var bd, ay, be, bf, bg, az, B, C, bh, bi, h, bj, bk, c8, aA, n int32
	var D, c9, da, bl, bm, bn, bo, bp, e, d, j, bq, db, br, bs, bt int32
	var dc, dd, de, df, dg, bu, dh, di, x, bv, bw, bx, dj, by, bz, y int32
	var bA, bB, dk, dl, i, bC, bD, bE, bF, bG, dm, dn, f, bH, aB, bI int32
	var bJ, bK, bL, do, dp, bM, bN, bO, bP, dq, dr, aC, bQ, bR, Z, bS int32
	var bT, ds, dt, du, dv, bU, bV, bW, bX, bY, bZ, dw, b0, b1, dx, dy int32
	var dz, b2, b3, b4, b5, E, F, G, H, b6, z, o, p, q, r, s int32
	var b7, b8, b9, ca, cb, cc, cd, I, J, K, L, N, O, ce, cf, cg int32
	var ch, ci, cj, aa, ab, ac, ad, ae, aD, ck, aE, P, Q, R, cl, cm int32
	var t, u, cn, co, k, af, cp, cq, ag, cr, cs, S, ah, dA, dB, dC int32
	var ai, ct, cu, aj, cv, cw, cx, T int32
	var dD int64
	_, _, _, _, _, _, _ = cE, c4, c7, dg, dv, dz, dC
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 60136
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 24710
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+98279, b+80)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	cx = m.G1
	Fn8517(m, cx+60109, 310, cx+2022)
	a = m.M
	T = 0
f:
	m.G0 = b + 160
	return T
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 60136
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 24710
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+98279, b+112)
	a = m.M
	goto d
S:
	S = v + 2
	goto a
T:
	S = v + 3
	goto a
g:
	aQ = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = Fn8612(m, at, aQ)
	a = m.M
	if l != 0 {
		goto U
	}
	aR = m.G1
	Fn8517(m, aR+60109, 318, aR+2022)
	a = m.M
	k = aQ
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		T = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		T = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		T = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = k
	goto f
u:
	aL = (2 - l2) & 3
	if aL == 0 {
		as = l2
		goto V
	}
	aq = l2
	ar = b + 152 + l2<<2
	aM = aL
W:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cH == 0 {
		S = aq
		goto a
	}
	aN = aq + 1
	aO = aM + -1
	if aO != 0 {
		aq = aN
		ar = ar + 4
		aM = aO
		goto W
	}
	as = aN
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = as
	w = b + 152 + as<<2
X:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI == 0 {
		S = v
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cJ != 0 {
		goto Y
	}
	S = v + 1
	goto a
P:
	ap = 0
	cF = m.G1
	cG = Fn8592(m, l3, aG, b+136, ap, b+152, l2, U, cF+60136, ap)
	a = m.M
	if cG < ap {
		goto d
	}
	goto u
s:
	if l2 != 2 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	goto g
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	am = 0
	cA = m.G1
	cB = Fn8592(m, l3, aG, b+136, am, b+152, l2, U, cA+60136, am)
	a = m.M
	if cB < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	goto t
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cK == 0 {
		goto S
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cL == 0 {
		goto T
	}
	aP = v + 4
	if aP != 2 {
		v = aP
		w = w + 16
		goto X
	}
	goto g
U:
	cM = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[162])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aT == 0 {
		goto ad
	}
	cO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	g = cO
ae:
	W = 0
	if g == W {
		I = W
		J = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[163])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if aX == 0 {
		goto af
	}
	au = 318
	cS = m.G1
	cT = m.Env.Py_EnterRecursiveCall(m, cS+15237)
	a = m.M
	if cT == 0 {
		goto ag
	}
	aY = 0
	E = g
	F = aY
	G = aY
	H = au
h:
	b6 = 0
	z = E
	o = b6
	p = F
	q = b6
	r = G
	s = H
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if r == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if p == 0 {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		ad = q
		ae = o
		aD = s
		goto x
	}
	cg = o
	ch = p
	ci = q
	cj = s
ah:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aa = cg
	ab = ci
	ac = cj
n:
	ad = ab
	ae = aa
	aD = ac
x:
	ck = m.G1
	Fn8517(m, ck+60109, aD, ck+2022)
	a = m.M
	aE = 0
	if ae == aE {
		t = ad
		u = aE
		goto o
	}
	P = ad
	Q = ae
	R = aE
y:
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		t = P
		u = R
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		t = P
		u = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	t = P
	u = R
o:
	if t == 0 {
		k = u
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		k = u
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		k = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto b
ad:
	cP = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	g = cP
	goto ae
p:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		aa = K
		ab = N
		ac = O
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		ad = N
		ae = K
		aD = O
		goto x
	}
	cg = K
	ch = L
	ci = N
	cj = O
	goto ah
c:
	K = I
	L = J
	N = 0
	O = 318
	goto p
ai:
	cd = m.G1
	Fn8517(m, cd+60109, 318, cd+2022)
	a = m.M
	k = 0
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G21
	if a4 == cY {
		goto aj
	}
	cZ = m.G20
	if a4 != cZ {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		A = a5
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		a8 = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = c0
al:
	aw = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a9 <= 1073741823 {
		bf = a9
		bg = X
		az = aw
		goto C
	}
	B = X
	C = aw
D:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		e = B
		d = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bn = B
		bo = c
		bp = C
		goto E
	}
	e = B
	d = C
i:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
am:
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(db))) = d
	br = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == 0 {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		goto ao
	}
an:
	dc = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+67404, b)
	a = m.M
	bv = 319
ap:
	bw = 0
	z = j
	o = e
	p = bw
	q = d
	r = bw
	s = bv
	goto l
af:
	a0 = 0
	a1 = m.Env.PyObject_Call(m, g, aW, a0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto z
	}
	E = g
	F = 0
	G = a0
	H = 318
	goto h
ag:
	av = 0
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, av)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		E = g
		F = 0
		G = av
		H = au
		goto h
	}
	cV = m.G1
	cW = m.G12
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+46857)
	a = m.M
	E = g
	F = 0
	G = av
	H = au
	goto h
F:
	E = n
	F = b3
	G = b4
	H = b5
	goto h
G:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dw = Fn8601(m)
	a = m.M
	if dw != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	b0 = m.G1
	if n != 0 {
		goto ar
	}
	b1 = 24710
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G25
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+49421, b+64)
	a = m.M
aq:
	if n == 0 {
		goto ai
	}
	b2 = 0
	b3 = b2
	b4 = b2
	b5 = 318
	goto F
E:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	e = bn
	d = bp
	goto i
ak:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		I = W
		J = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	n = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto at
	}
	bX = 0
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
	B = bg
	C = az
	goto D
au:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= be {
		B = Y
		C = ay
		goto D
	}
	bf = be
	bg = Y
	az = ay
	goto C
B:
	if A < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c1 = m.G1
	c2 = m.G25
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+98363, b+32)
	a = m.M
	I = W
	J = c
	goto c
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto au
	}
	A = ba
	goto B
aw:
	ax = 0
	if A < ax {
		I = ax
		J = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bb = m.G1
	if A == 1 {
		goto ax
	}
	bc = 24710
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+49421, b+48)
	a = m.M
	I = ax
	J = c
	goto c
ax:
	bc = 98896
	goto ay
at:
	D = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		bX = 1
		goto G
	}
	c9 = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	da = Fn8604(m, c9)
	a = m.M
	if !(0 <= da) {
		b3 = h
		b4 = D
		b5 = 318
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		e = n
		d = D
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		e = n
		d = D
		goto i
	}
	bn = n
	bo = h
	bp = D
	goto E
J:
	bW = m.G1
	Fn8517(m, bW+60109, bV, bW+2022)
	a = m.M
	P = bU
	Q = e
	R = 0
	goto y
q:
	bU = d
	bV = 319
	goto J
az:
	bx = 0
	dj = m.Env.PyList_Extend(m, j, x)
	a = m.M
	if dj < bx {
		z = j
		o = e
		p = x
		q = d
		r = bx
		s = bu
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	y = m.Env.PyList_AsTuple(m, j)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if y == 0 {
		goto q
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[164])))
	i = m.Env.PyUnicode_Join(m, dl, y)
	a = m.M
	if i != 0 {
		goto aA
	}
	bC = 0
	z = y
	o = e
	p = bC
	q = d
	r = bC
	s = 319
	goto l
ao:
	bu = 319
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[165])))
	x = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, at, di)
	a = m.M
	if x != 0 {
		goto az
	}
	bv = bu
	goto ap
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aB:
	bG = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	f = m.Env.PyObject_VectorcallMethod(m, dn, b+136, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto r
	}
	aB = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		bJ = aB
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI
aC:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G17
	if bL == do {
		goto aD
	}
	dp = m.G5
	if f != dp {
		goto aE
	}
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aF:
	bP = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aC = m.Env.PyObject_VectorcallMethod(m, dr, b+136, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aC != 0 {
		goto aG
	}
	bU = f
	bV = 320
	goto J
aE:
	bT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+24481, b+16)
	a = m.M
	K = e
	L = f
	N = d
	O = 319
	goto p
aG:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		K = e
		L = aC
		N = f
		O = 320
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	P = f
	Q = e
	R = Z
	goto y
ar:
	b1 = 98896
	goto as
}
