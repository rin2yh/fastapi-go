//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p105"
	"unsafe"
)

func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bg, b, bh, C, D, N, bi, bj, k, w, bk, bl, bm, x, O int32
	var l, q, y, bn, bo, bp, P, Q, R, S, bq, T, br, E, bs, r int32
	var U, V, bt, bu, bv, W, bw, bx, f, X, by, bz, c, Y, Z, d int32
	var aa, bA, z, bB, bC, bD, ab, bE, ac, ad, bF, bG, bH, bI, ae, af int32
	var bJ, ag, ah, bK, ai, bL, aj, bM, ak, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, F, bX, al, am, bY, an, ao, bZ, b0, b1, ap, b2, aq int32
	var ar, b3, b4, as, b5, b6, b7, at, au, b8, av, b9, aw, ca, ax, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, g, ay, az, aA, G, n, aB int32
	var aC, aD, aE, j, aF, aG, aH, aI, h, cl, aJ, cm, aK, cn, co, e int32
	var aL, aM, aN, aO, aP, cp, cq, cr, cs, ct, cu, cv, o, cw, cx, s int32
	var aQ, aR, cy, cz, H, I, aS, aT, aU, aV, t, p, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, A, a5, a6, a7, a8, a9, ba, u, bb, i, B int32
	var bc, bd, v int32
	var cA int64
	var cB, cC, be, J, cD, bf, K, cE float64
	_, _, _, _, _ = bm, bp, bV, cj, ct
	L = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	bh = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	if l3 == L {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 78
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 107136
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+106516, b+48)
	a = m.M
b:
	ba = m.G1
	Fn1193(m, ba+61, 192, ba+2429)
	a = m.M
	v = 0
f:
	m.G0 = b + 112
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		v = i
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		v = i
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = i
	goto f
t:
	i = 0
	goto c
d:
	bb = m.G1
	Fn1193(m, bb+61, u, bb+2429)
	a = m.M
	goto t
M:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto u
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bq = m.G5
	if q != bq {
		goto N
	}
	T = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if r == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		h = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	h = r
v:
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aK == 0 {
		goto P
	}
	cn = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, h, aJ)
	a = m.M
	e = cn
Q:
	if e == 0 {
		A = h
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aO == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP != 0 {
		goto S
	}
R:
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = m.G1
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+71579, b)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a9 = m.G1
	Fn1193(m, a9+61, 196, a9+2429)
	a = m.M
	goto t
T:
	if k == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	q = Fn1235(m, l, 9, 0)
	a = m.M
	if q != 0 {
		goto M
	}
	u = 194
	goto d
r:
	if l2 != 1 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	l = x
	goto l
s:
	bi = m.G1
	bj = Fn1234(m, l3, l1+l2<<2, b+104, b+100, l2, C, bi+78)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj < 0 {
		goto T
	}
	if l2 != 0 {
		l = k
		goto l
	}
	if k != 0 {
		l = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w + 78
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w + 107136
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+106516, b+80)
	a = m.M
	goto b
K:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto s
N:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	f = Fn1186(m, bx)
	a = m.M
	if f != 0 {
		goto W
	}
	u = 199
	goto d
O:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto z
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, V, bu)
	a = m.M
	if bv != 0 {
		goto X
	}
	u = 196
	goto d
z:
	W = Fn1199(m, E)
	a = m.M
	if W != 0 {
		h = W
		goto v
	}
	u = 196
	goto d
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
W:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+104, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if c != 0 {
		goto Z
	}
	aD = 201
aa:
	aE = m.G1
	Fn1193(m, aE+61, aD, aE+2429)
	a = m.M
	j = 0
g:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if c == 0 {
		i = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		i = j
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = j
	goto c
Z:
	d = Fn1235(m, l, 9, 0)
	a = m.M
	if d == 0 {
		aD = 202
		goto aa
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G25
	if aa != bA {
		goto ab
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = m.G25
	if z != bB {
		goto ac
	}
	cB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.Env.PyFloat_FromDouble(m, base.F64_sub(cB, cC))
	a = m.M
	g = bC
a:
	if g != 0 {
		n = g
		goto e
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aA = m.G1
	Fn1193(m, aA+61, 202, aA+2429)
	a = m.M
	j = 0
	goto g
e:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		j = n
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		j = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = n
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	n = c
	goto e
ab:
	bW = m.G27
	if aa != bW {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G27
	if F != bX {
		goto ae
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(al) {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(am) {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bY * (1 - am&3)
	if an != 0 {
		goto ag
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ao {
		n = c
		goto e
	}
	G = ao
	goto m
ac:
	bD = m.G27
	if z != bD {
		goto ah
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = bE * (1 - ab&3)
	if ac != 0 {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad < 1073741824 {
		G = ad
		goto m
	}
	n = c
	goto e
ah:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bH&1 == 0 {
		goto n
	}
	bI = m.G25
	ae = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto n
	}
	bJ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = bJ
	goto a
o:
	cD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_sub(cD, J))
	a = m.M
	g = bG
	goto a
ai:
	be = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(be, float64(-1)) != 0 {
		J = be
		goto o
	}
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		goto h
	}
	J = float64(-1)
	goto o
aj:
	J = base.F64_convert_i32_s(ac)
	goto o
n:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if ag == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto i
	}
	bK = m.G39
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if bK != ai {
		g = ai
		goto a
	}
	bL = m.G39
	aj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aj {
		goto i
	}
	bM = m.G39
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak
	if ak != 0 {
		goto i
	}
	bN = m.G39
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 104
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+106916, b+16)
	a = m.M
	goto h
ad:
	ck = m.Env.PyNumber_Subtract(m, c, d)
	a = m.M
	g = ck
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if at == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto j
	}
	b8 = m.G39
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b8 != av {
		g = av
		goto a
	}
	b9 = m.G39
	aw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aw {
		goto j
	}
	ca = m.G39
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ax
	if ax != 0 {
		goto j
	}
	cb = m.G39
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 104
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, cg+106916, b+32)
	a = m.M
	goto h
ae:
	b4 = m.G25
	if F != b4 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(as) {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.F64_convert_i32_s(b5 * (1 - as&3))
E:
	cE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_sub(K, cE))
	a = m.M
	g = b7
	goto a
D:
	b2 = m.G27
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aq == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto p
	}
	b3 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = b3
	goto a
af:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b1&1 == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap < 1073741824 {
		G = ap
		goto m
	}
	n = c
	goto e
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.Env.PyLong_FromSsize_t(m, bZ*(1-al&3)-an)
	a = m.M
	g = b0
	goto a
ak:
	bf = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bf, float64(-1)) != 0 {
		K = bf
		goto E
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		goto h
	}
	K = float64(-1)
	goto E
P:
	co = m.Env.PyObject_GetAttr(m, h, aJ)
	a = m.M
	e = co
	goto Q
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if e == 0 {
		goto k
	}
	goto y
S:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[6])))
	o = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	if o == 0 {
		goto y
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[7])))
	s = m.Env.PyNumber_Add(m, o, cx)
	a = m.M
	if s == 0 {
		A = o
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto G
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G32
	if cy == cz {
		goto al
	}
	t = e
	p = 0
	aW = b + 108
	aX = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	aY = Fn1200(m, t, aW, aX)
	a = m.M
	if p == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	if aY != 0 {
		i = aY
		goto c
	}
	u = 196
	goto d
al:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	t = H
	p = I
	aW = b + 104
	aX = 2
	goto am
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bL, b, af, A, ag, K, ah, L, ai, N, aj, O, bM, bN, P int32
	var ak, Q, al, R, am, B, bO, bP, bQ, S, bR, bS, an, ao, T, U int32
	var bT, V, W, r, s, bU, bV, bW, bX, ap, f, bY, bZ, aq, b0, ar int32
	var b1, X, b2, u, as, at, b3, b4, b5, au, j, b6, b7, Y, Z, av int32
	var aw, ax, ay, v, az, t, aA, aB, e, aC, aD, aE, aF, aG, b8, b9 int32
	var ca, cb, aH, aI, aJ, aK, aL, cc, aa, cd, w, aM, aN, ce, cf, cg int32
	var aO, aP, aQ, aR, aS, k, ch, aT, ci, aU, cj, ck, c, aV, aW, aX int32
	var cl, ab, cm, x, aY, aZ, cn, co, cp, a0, l, cq, a1, cr, a2, cs int32
	var ct, g, a3, a4, cu, cv, ac, ad, a5, a6, a7, a8, n, h, a9, ba int32
	var cw, q, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, C, bl, bm, bn int32
	var bo, i, o, bp, bq, br, bs, bt, bu, bv, bw, d, bx, p, D, by int32
	var bz, E, bA, bB, F, bC, bD, y, G, cx, cy, cz, H, bE, bF, I int32
	var bG, bH, J, bI, bJ, bK, z int32
	var cA, cB int64
	_, _ = bQ, cz
	ae = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == ae {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 43919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29060
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+106516, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bK = m.G1
	Fn1332(m, bK+43892, 298, bK+2799)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 43919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+106516, b+32)
	a = m.M
	goto e
P:
	y = s + 2
	goto c
Q:
	y = s + 3
	goto c
R:
	y = l2 + U
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&16 != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
	p = f
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		z = p
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		z = p
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		z = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = p
	goto g
r:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto T
	}
	T = b + 64 + l2<<2
	U = 0
U:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT == 0 {
		goto R
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto U
	}
	W = l2 + V
T:
	if uint32(l2) < 3 {
		goto h
	}
	r = b + 64 + W<<2
	s = W
V:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if bU == 0 {
		y = s
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bV != 0 {
		goto W
	}
	y = s + 1
	goto c
M:
	S = 0
	bR = m.G1
	bS = Fn1408(m, l3, ag, b+80, S, b+64, l2, A, bR+43919, S)
	a = m.M
	if bS < S {
		goto e
	}
	goto r
o:
	if l2 != 3 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = 0
	bM = m.G1
	bN = Fn1408(m, l3, ag, b+80, O, b+64, l2, A, bM+43919, O)
	a = m.M
	if bN < O {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto r
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	goto p
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto q
W:
	bW = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bW == 0 {
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bX == 0 {
		goto Q
	}
	ap = s + 4
	if ap != 3 {
		r = r + 16
		s = ap
		goto V
	}
	goto h
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b1, X, b2)
	a = m.M
	if u == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		j = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
	j = u
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	v = j
	az = b + 84
	t = 0
	aA = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aB = 0
	e = Fn1326(m, v, az, aA, aB)
	a = m.M
	if t == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aG = 304
	if e == 0 {
		d = aG
		goto a
	}
	b8 = m.G26
	if e == b8 {
		goto u
	}
	b9 = m.G14
	if e == b9 {
		goto u
	}
	ca = m.G5
	if e != ca {
		goto ag
	}
u:
	cb = m.G26
	aI = base.B2i32(e == cb)
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aI == 0 {
		goto ai
	}
	aL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[10])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cc, aa, cd)
	a = m.M
	if w == 0 {
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		k = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	k = w
w:
	ch = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[13])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aU == 0 {
		goto ak
	}
	cj = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	c = cj
al:
	if c == 0 {
		C = k
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aX = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[10])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[14])))
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ab, cm)
	a = m.M
	if x == 0 {
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		l = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	l = x
z:
	cq = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[15])))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a2 == 0 {
		goto an
	}
	cs = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	g = cs
ao:
	if g == 0 {
		C = l
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G32
	if cu == cv {
		goto ap
	}
	n = c
	h = 0
	a9 = b + 80 | 4
	ba = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cw = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[16])))
	if q == 0 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
as:
	bc = m.Env.PyObject_Vectorcall(m, n, a9, ba, q)
	a = m.M
	if h == 0 {
		goto n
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
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if bc != 0 {
		p = bc
		goto d
	}
	d = 305
a:
	bx = m.G1
	Fn1332(m, bx+43892, d, bx+2799)
	a = m.M
	p = 0
	goto d
ad:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto E
	}
	b3 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto at
	}
	d = 304
	goto a
E:
	au = Fn1334(m, X)
	a = m.M
	if au != 0 {
		j = au
		goto s
	}
	d = 304
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
au:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	v = Y
	az = b + 80
	t = Z
	aA = 2
	goto af
aw:
	d = 305
	goto a
G:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bv
	goto a
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		d = aG
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	aS = 304
	if aR == 0 {
		bv = aS
		bw = e
		goto G
	}
	d = aS
	goto a
ag:
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aH < 0 {
		goto ax
	}
	aI = aH
	goto ah
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + 1
	p = f
	goto d
aj:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aN, cf)
	a = m.M
	if cg != 0 {
		goto ay
	}
	d = 305
	goto a
H:
	aO = Fn1334(m, aa)
	a = m.M
	if aO != 0 {
		k = aO
		goto w
	}
	d = 305
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ak:
	ck = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	c = ck
	goto al
b:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	br = 305
	if i == 0 {
		d = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		d = br
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bu = 305
	if bt != 0 {
		d = bu
		goto a
	}
	bv = bu
	bw = i
	goto G
ar:
	if h == 0 {
		i = g
		o = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		i = g
		o = n
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		i = g
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	o = n
	goto b
x:
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if c == 0 {
		goto aw
	}
	i = 0
	o = c
	goto b
am:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto K
	}
	cn = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aZ, co)
	a = m.M
	if cp != 0 {
		goto az
	}
	i = 0
	o = c
	goto b
K:
	a0 = Fn1334(m, ab)
	a = m.M
	if a0 != 0 {
		l = a0
		goto z
	}
	i = 0
	o = c
	goto b
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
an:
	ct = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	g = ct
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	n = ac
	h = ad
	a9 = b + 80
	ba = 2
	goto aq
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bJ, b, f, aj, ak, k, al, am, an, V, W, ao, X, ap, Y int32
	var aq, ar, as, bK, bL, at, au, Z, aa, bM, ab, ac, t, u, bN, bO int32
	var bP, bQ, av, ad, aw, ae, ax, af, ay, E, bR, bS, bT, c, az, F int32
	var v, aA, bU, bV, e, aB, aC, bW, z, bX, bY, ag, bZ, b0, b1, aD int32
	var i, aE, b2, b3, b4, b5, b6, ah, aF, aG, aH, b7, A, aI, aJ, aK int32
	var b8, b9, G, ca, cb, B, aL, aM, aN, cc, cd, d, aO, aP, aQ, aR int32
	var ce, cf, H, aS, aT, aU, aV, l, aW, aX, g, aY, aZ, h, cg, a0 int32
	var ai, ch, ci, a1, cj, ck, cl, cm, a2, I, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, j, n, o, p, bc, bd, J, K, L, be, bf, C, N int32
	var bg, bh, bi, bj, w, x, bk, bl, y, bm, r, O, bn, bo, P, bp int32
	var bq, Q, br, bs, bt, bu, bv, bw, bx, D, R, cn, co, cp, S, by int32
	var bz, T, bA, bB, U, bC, bD, bE, bF, bG, bH, bI, s int32
	var cq, cr int64
	_, _ = bT, cp
	q = 0
	bJ = m.G0
	b = bJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == q {
		s = q
		goto b
	}
	aj = 3
	if aj < l2 {
		goto L
	}
	ak = aj
M:
	k = m.Env.PyTuple_FromArray(m, l1+12, ak+-3)
	a = m.M
	if k != 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		s = q
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am == 0 {
		bx = q
		goto r
	}
	s = q
b:
	m.G0 = b + 96
	return s
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bI = m.G1
	Fn1659(m, bI+9793, 31, bI+2352)
	a = m.M
	s = q
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 9868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29060
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, R+106516, b+32)
	a = m.M
	goto n
O:
	D = t + 2
	goto d
P:
	D = t + 3
	goto d
Q:
	D = l2 + aa
	goto d
r:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = bx
	goto b
N:
	an = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto n
	}
	if V == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
T:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
S:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
R:
	ar = 3
	if l2 < ar {
		goto X
	}
	as = ar
Y:
	bK = m.G1
	bL = Fn1705(m, l3, l1+l2<<2, b+64, f, b+80, as, V, bK+9868, 1)
	a = m.M
	if bL < 0 {
		goto n
	}
	if 2 < l2 {
		goto f
	}
	at = 3
	au = l2 & at
	if au == at {
		ac = l2
		goto Z
	}
	Z = b + 80 + l2<<2
	aa = 0
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bM == 0 {
		goto Q
	}
	ab = aa + 1
	if au^ab != 3 {
		Z = Z + 4
		aa = ab
		goto aa
	}
	ac = l2 + ab
Z:
	if uint32(l2) < 3 {
		goto f
	}
	t = ac
	u = b + 80 + ac<<2
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if bN == 0 {
		D = t
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bO != 0 {
		goto ac
	}
	D = t + 1
	goto d
L:
	ak = l2
	goto M
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ad:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e != 0 {
		goto ae
	}
	y = 32
e:
	bm = m.G1
	Fn1659(m, bm+9793, y, bm+2352)
	a = m.M
	r = 0
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		s = r
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		s = r
		goto b
	}
	bx = r
	goto r
u:
	if l2 < 3 {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto f
X:
	as = l2
	goto Y
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bP == 0 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bQ == 0 {
		goto P
	}
	av = t + 4
	if av != 3 {
		t = av
		u = u + 16
		goto ab
	}
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 9868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29060
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, E+106516, b)
	a = m.M
	goto c
ae:
	bW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[20])))
	bX = m.G5
	if z != bX {
		goto aj
	}
	bY = m.G5
	if e != bY {
		goto h
	}
	A = 1
i:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if A == 0 {
		goto ak
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	G = 35
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	B = Fn1658(m, cb, b+68, -2147483647)
	a = m.M
	if B == aK {
		y = G
		goto e
	}
	Fn1715(m, B, 0)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		y = G
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		y = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	y = G
	goto e
j:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		r = w
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		r = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = w
	goto g
y:
	bj = m.G1
	Fn1659(m, bj+9793, bi, bj+2352)
	a = m.M
	w = 0
	x = d
	goto j
k:
	bg = m.G1
	Fn1659(m, bg+9793, N, bg+2352)
	a = m.M
	bh = 0
	if C != 0 {
		w = bh
		x = C
		goto j
	}
	r = bh
	goto g
z:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		C = K
		N = L
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		C = K
		N = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = K
	N = L
	goto k
a:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if n == 0 {
		C = o
		N = p
		goto k
	}
	J = n
	K = o
	L = p
	goto z
al:
	b7 = m.Env.PyUnicode_Equal(m, e, z)
	a = m.M
	A = base.B2i32(b7 != 0)
	goto i
h:
	aD = 32
	i = m.Env.PyObject_RichCompare(m, e, z, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aE = 0
	j = e
	n = aE
	o = aE
	p = aD
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = m.G25
	if ag == bZ {
		goto h
	}
	b0 = m.G27
	if ag != b0 {
		goto an
	}
	if e != z {
		goto h
	}
	A = 1
	goto i
an:
	b1 = m.G33
	if ag != b1 {
		goto h
	}
	if e != z {
		goto al
	}
	A = 1
	goto i
am:
	b2 = m.G26
	if i == b2 {
		goto B
	}
	b3 = m.G14
	if i == b3 {
		goto B
	}
	b4 = m.G5
	if i != b4 {
		goto ao
	}
B:
	b5 = m.G26
	ah = base.B2i32(i == b5)
ap:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aH = 0
	if aH <= ah {
		A = ah
		goto i
	}
	j = e
	n = 0
	o = aH
	p = aD
	goto a
ao:
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ah = b6
	goto ap
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	d = m.Env.PyObject_VectorcallMethod(m, cd, b+64, int32(-2147483645), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	if d == 0 {
		y = 36
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
ar:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483647), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if H == 0 {
		bi = 37
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bi = 38
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
at:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = F
	g = m.Env.PyNumber_Add(m, l, k)
	a = m.M
	if g == 0 {
		j = l
		n = 0
		o = d
		p = 38
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	h = m.Env.PyDict_Copy(m, f)
	a = m.M
	if h == 0 {
		J = g
		K = d
		L = 38
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if a0 == 0 {
		goto au
	}
	ai = 38
	ch = m.G1
	ci = m.Env.Py_EnterRecursiveCall(m, ch+14034)
	a = m.M
	if ci != 0 {
		j = h
		n = g
		o = d
		p = ai
		goto a
	}
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, g, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		I = a1
		goto H
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		j = h
		n = g
		o = d
		p = ai
		goto a
	}
	ck = m.G1
	cl = m.G24
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+53068)
	a = m.M
	j = h
	n = g
	o = d
	p = ai
	goto a
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		w = a9
		x = d
		goto j
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	w = bb
	x = d
	goto j
au:
	a2 = m.Env.PyObject_Call(m, d, g, h)
	a = m.M
	if a2 != 0 {
		I = a2
		goto H
	}
	j = h
	n = g
	o = d
	p = 38
	goto a
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bP, b, bQ, S, T, ao, bR, bS, s, J, bT, bU, bV, K, ap int32
	var e, aq, bW, bX, t, L, bY, bZ, b0, ar, as, at, b1, b2, c, au int32
	var av, aw, ax, ay, b3, az, b4, aA, b5, b6, b7, aB, b8, aC, aD, U int32
	var aE, n, b9, V, u, ca, aF, W, aG, X, aH, cb, v, d, f, aI int32
	var aJ, cc, cd, x, aK, aL, ce, aM, aN, aO, Y, cf, cg, ch, aP, aQ int32
	var aR, aS, aT, aU, aV, ci, aW, cj, Z, aa, ab, w, o, ck, aX, cl int32
	var cm, cn, co, cp, ac, cq, aY, ad, aZ, cr, a0, ae, a1, cs, ct, af int32
	var cu, h, a2, a3, cv, a4, g, a5, i, a6, a7, a8, a9, E, ba, bb int32
	var bc, bd, j, k, l, be, bf, ag, cw, cx, cy, bg, bh, bi, bj, bk int32
	var bl, bm, N, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ah, ai, aj int32
	var bx, y, z, A, B, C, by, O, bz, bA, bB, bC, bD, bE, bF, bG int32
	var p, D, q, F, G, bH, bI, bJ, bK, cz, ak, P, H, cA, al, Q int32
	var am, bL, r, R, bM, bN, bO, I int32
	var cB int64
	_, _ = bV, b0
	an = 0
	bP = m.G0
	b = bP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bQ = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == an {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 12228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107136
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, L+106516, b)
	a = m.M
b:
	bO = m.G1
	Fn1773(m, bO+12213, 47, bO+1457)
	a = m.M
	I = 0
f:
	m.G0 = b + 64
	return I
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		I = r
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		I = r
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		I = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	I = r
	goto f
A:
	if 1073741823 < al {
		r = Q
		goto c
	}
	bL = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bL
	if bL != 0 {
		r = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	r = Q
	goto c
g:
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	al = cA
	Q = P
	am = H
	goto A
d:
	if q == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cz = m.G1
	Fn1773(m, cz+12213, G, F)
	a = m.M
	ak = 0
	if D == ak {
		r = ak
		goto c
	}
	P = ak
	H = D
	goto g
O:
	b4 = m.G5
	if c != b4 {
		goto P
	}
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	b7 = m.Env.PyObject_SetItem(m, e, b5, b6)
	a = m.M
	if -1 < b7 {
		goto Q
	}
	aB = m.G1
	Fn1773(m, aB+12213, 52, aB+1457)
	a = m.M
	b8 = m.G5
	P = 0
	H = b8
	goto g
B:
	b3 = m.G1
	az = 0
	p = az
	D = az
	q = ay
	F = b3 + 1457
	G = 49
	goto d
R:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
S:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[27])))
	c = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), t)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto D
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c != 0 {
		goto O
	}
	ay = 0
	goto B
T:
	if s == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
k:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	bW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bX = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[28])))
	if t != 0 {
		goto R
	}
	ay = e
	goto B
y:
	if l2 != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	e = K
	goto k
z:
	bR = m.G1
	bS = Fn1813(m, l3, l1+l2<<2, b+56, b+52, l2, S, bR+12228)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS < 0 {
		goto T
	}
	if l2 != 0 {
		e = s
		goto k
	}
	if s != 0 {
		e = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 12228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107136
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+106516, b+32)
	a = m.M
	goto b
M:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
P:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	V = b9
X:
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	if u == 0 {
		goto Y
	}
	ca = m.G5
	if u != ca {
		goto Z
	}
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aF != 0 {
		V = aF
		goto X
	}
	W = 0
	v = W
	d = W
	f = W
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ab:
	aJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, cd, b+56, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	ce = m.G1
	if x == 0 {
		goto ac
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	aO = 0
	Y = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26])))
	ch = m.Env.PyObject_SetItem(m, e, cf, cg)
	a = m.M
	if aO <= ch {
		goto ad
	}
	ah = Y + 1457
	ai = 61
	aj = aO
G:
	bx = 0
	y = bx
	z = bx
	A = ah
	B = ai
	C = aj
H:
	by = *(*int32)(unsafe.Add(a, uint32(n)+92))
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = v
	if O == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if C == 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = y
	D = c
	q = z
	F = A
	G = B
	goto d
Q:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		r = aC
		goto c
	}
	U = m.G5
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	al = aE
	Q = U
	am = U
	goto A
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
ae:
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
af:
	cb = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	d = X
	f = cb
	goto aa
I:
	bw = 0
	y = bw
	z = bw
	A = ab
	B = aa
	C = Z
	goto H
a:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		P = bt
		H = c
		goto g
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	P = bv
	H = c
	goto g
o:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
ac:
	aV = 57
	ci = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+88))
	cj = m.G56
	Z = 0
	if aW != 0 {
		goto ag
	}
	ah = ci + 1457
	ai = aV
	aj = Z
	goto G
ad:
	if d == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		goto o
	}
	goto a
ag:
	if x != 0 {
		goto ah
	}
	aa = 57
ai:
	if x != 0 {
		goto aj
	}
	ab = ce + 1457
ak:
	w = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	if w == o {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	if aX&67108864 == 0 {
		goto al
	}
	cl = Fn1822(m, w, o)
	a = m.M
	af = cl
J:
	if af == 0 {
		goto I
	}
r:
	cu = m.G1
	Fn1773(m, cu+12213, aa, ab)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(n)+88))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a2
	if h != 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	j = a4
	k = a2
	l = cv
e:
	if l == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ag = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	cy = m.Env.PyObject_SetItem(m, e, cw, cx)
	a = m.M
	if 0 <= cy {
		goto an
	}
	y = h
	z = j
	A = ag + 1457
	B = 59
	C = k
	goto H
ah:
	aa = 0
	goto ai
aj:
	ab = 0
	goto ak
al:
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+84))
	if -1 < cn {
		goto h
	}
	if -1 < aX {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if co&1073741824 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cp&64 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if ac == 0 {
		goto ao
	}
	cq = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 1 <= aY {
		goto ap
	}
	ah = cq + 1457
	ai = aV
	aj = Z
	goto G
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	af = ct
	goto J
ao:
	ae = w
aq:
	if ae == 0 {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a1 != o {
		ae = a1
		goto aq
	}
	goto r
ap:
	ad = ac + 16
	aZ = aY
as:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cr == o {
		goto r
	}
	a0 = aZ + -1
	if a0 != 0 {
		ad = ad + 4
		aZ = a0
		goto as
	}
	goto I
ar:
	cs = m.G23
	af = base.B2i32(o == cs)
	goto J
am:
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
at:
	i = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if i == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = h
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		j = 0
		k = g
		l = E
		goto e
	}
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		j = i
		k = g
		l = E
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		j = i
		k = g
		l = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = g
	l = E
	goto e
L:
	if i != 0 {
		goto aw
	}
	j = 0
	k = g
	l = E
	goto e
an:
	if k == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	if N == 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto w
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bN, b, bO, af, ag, av, ah, bP, bQ, l, J, bR, bS, bT, K int32
	var aw, k, bU, bV, ax, ay, L, bW, bX, bY, az, aA, ai, bZ, N, aj int32
	var h, aB, b0, b1, aC, f, aD, ak, aE, aF, aG, aH, aI, aJ, b2, b3 int32
	var aK, b4, b5, b6, b7, b8, E, b9, ca, cb, cc, al, aL, aM, aN, cd int32
	var ce, cf, c, aO, e, aP, d, aQ, aR, aS, aT, cg, ch, aU, ci, cj int32
	var aV, ck, cl, cm, cn, co, r, cp, am, cq, aW, cr, an, cs, ct, cu int32
	var cv, cw, cx, cy, cz, F, cA, aX, aY, cB, cC, cD, aZ, cE, a0, i int32
	var a1, cF, a2, cG, cH, cI, cJ, O, cK, a3, cL, cM, cN, s, cO, ao int32
	var cP, a4, cQ, ap, cR, cS, cT, cU, cV, cW, cX, cY, G, cZ, a5, a6 int32
	var c0, c1, c2, a7, c3, a8, g, a9, c4, ba, c5, c6, c7, c8, c9, t int32
	var da, aq, db, bb, dc, ar, dd, de, df, dg, dh, di, dj, dk, H, dl int32
	var bc, bd, dm, dn, do, be, dp, bf, j, bg, dq, bh, dr, ds, dt, du int32
	var P, bi, bj, bk, as, bl, dv, dw, dx, dy, bm, bn, bo, bp, bq, br int32
	var u, dz, dA, dB, dC, bs, Q, R, S, at, T, U, V, W, X, Y int32
	var bt, bu, bv, bw, bx, by, bz, bA, v, w, x, y, z, Z, aa, ab int32
	var ac, ad, bB, bC, n, o, p, q, bD, A, B, C, D, bE, bF, bG int32
	var bH, bI, bJ, ae, bK, bL, bM, I int32
	var dD int64
	_, _, _, _, _, _, _, _, _ = bT, bY, b7, cc, cf, cJ, c8, du, dy
	au = 0
	bN = m.G0
	b = bN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	bO = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	if l3 == au {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L + 51770
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L + 107136
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, L+106516, b+112)
	a = m.M
b:
	bM = m.G1
	Fn2591(m, bM+51756, 29, bM+2886)
	a = m.M
	I = 0
f:
	m.G0 = b + 176
	return I
h:
	if B == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ae == 0 {
		I = C
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bK {
		I = C
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL
	if bL != 0 {
		I = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = C
	goto f
a:
	bD = m.G1
	Fn2591(m, bD+51756, p, bD+2886)
	a = m.M
	A = n
	B = o
	C = 0
	D = q
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = m.G13
	if aJ == b2 {
		goto G
	}
	b3 = m.G5
	if f == b3 {
		goto s
	}
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 70338
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aK+28825, b+96)
	a = m.M
H:
	Q = 0
	R = f
	S = 34
l:
	at = 0
	T = at
	U = Q
	V = R
	W = S
	X = at
	Y = at
I:
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		v = T
		w = U
		x = W
		y = X
		z = Y
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		v = T
		w = U
		x = W
		y = X
		z = Y
		goto g
	}
	bv = T
	bw = U
	bx = V
	by = W
	bz = X
	bA = Y
J:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	v = bv
	w = bw
	x = by
	y = bz
	z = bA
g:
	if z == 0 {
		n = v
		o = w
		p = x
		q = y
		goto a
	}
	Z = v
	aa = w
	ab = x
	ac = y
	ad = z
K:
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		n = Z
		o = aa
		p = ab
		q = ac
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	if bC != 0 {
		n = Z
		o = aa
		p = ab
		q = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	n = Z
	o = aa
	p = ab
	q = ac
	goto a
t:
	aI = 0
	n = aI
	o = aI
	p = 34
	q = aH
	goto a
m:
	aB = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	aC = 0
	f = m.Env.PyObject_VectorcallMethod(m, b1, b+168, int32(-2147483646), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto n
	}
	ak = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		aF = ak
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE
L:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if f != 0 {
		goto F
	}
	aH = aC
	goto t
u:
	if 1073741823 < aj {
		h = N
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
	h = N
	goto m
M:
	ai = m.Env.PyObject_Str(m, k)
	a = m.M
	if ai != 0 {
		goto N
	}
	aH = 0
	goto t
O:
	if l == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G33
	if bU != bV {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		h = k
		goto m
	}
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	N = k
	aj = ay
	goto u
q:
	if l2 != 1 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	k = K
	goto o
r:
	ah = 0
	bP = m.G1
	bQ = Fn2694(m, l3, l1+l2<<2, b+168, ah, b+164, l2, af, bP+51770, ah)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bQ < ah {
		goto O
	}
	if l2 != 0 {
		k = l
		goto o
	}
	if l != 0 {
		k = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J + 51770
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J + 107136
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+106516, b+144)
	a = m.M
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ag
	goto r
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	N = ai
	aj = bZ
	goto u
v:
	bs = 0
	v = bo
	w = bs
	x = 34
	y = bs
	z = d
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = g
	A = e
	B = c
	C = P
	D = d
	goto h
s:
	dz = m.G1
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+71354)
	a = m.M
	dC = m.G5
	Q = 0
	R = dC
	S = 34
	goto l
S:
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
T:
	e = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
U:
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
V:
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
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G33
	if aT == cg {
		goto W
	}
	ch = m.G5
	if c != ch {
		as = aT
		goto p
	}
W:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G33
	if aU == ci {
		goto X
	}
	cj = m.G5
	if e != cj {
		as = aU
		goto p
	}
X:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G33
	if aV == ck {
		goto Y
	}
	cl = m.G5
	if d != cl {
		as = aV
		goto p
	}
Y:
	cm = m.G5
	if e == cm {
		goto Z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn != 0 {
		goto aa
	}
Z:
	co = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[35])))
	if r == 0 {
		goto x
	}
	cp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[36])))
	if am == 4 {
		goto ab
	}
	switch am + -128 {
	case 0:
		goto ac
	case 1:
		goto x
	case 2:
		goto ad
	default:
	}
	switch am + -1 {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	}
x:
	cz = m.G0
	F = cz - 16
	m.G0 = F
	cA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[37])))
	if aX != 0 {
		aZ = aX
		goto ag
	}
	aY = 0
	cB = Fn2701(m)
	a = m.M
	if cB < aY {
		a0 = aY
		goto ah
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[37])))
	aZ = cD
ag:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	cE = Fn2583(m, aZ, F+12, -2147483647)
	a = m.M
	a0 = cE
ah:
	m.G0 = F + 16
	i = a0
c:
	if i != 0 {
		goto ai
	}
	n = e
	o = c
	p = 36
	q = d
	goto a
aj:
	al = 0
	aL = 34
	if E < al {
		Q = al
		R = f
		S = aL
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	aM = m.G1
	if E == 1 {
		goto ak
	}
	aN = 29060
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + aN
	cd = m.G34
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aM+55638, b+80)
	a = m.M
	Q = al
	R = f
	S = aL
	goto l
G:
	b8 = m.G5
	if f == b8 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == 3 {
		goto S
	}
	if E < 4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	b9 = m.G1
	ca = m.G34
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, b9+106600, b+64)
	a = m.M
	goto H
ak:
	aN = 107136
	goto al
p:
	bl = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, bl+28825, b+48)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bo = 0
	if c == bo {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	br = 34
	u = 0
	if bq != 0 {
		v = u
		w = u
		x = br
		y = u
		z = d
		goto g
	}
	bv = u
	bw = u
	bx = c
	by = br
	bz = u
	bA = d
	goto J
z:
	T = e
	U = c
	V = bi
	W = bj
	X = d
	Y = bk
	goto I
aa:
	cN = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[35])))
	if s == 0 {
		goto A
	}
	cO = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[36])))
	if ao == 4 {
		goto am
	}
	switch ao + -128 {
	case 0:
		goto an
	case 1:
		goto A
	case 2:
		goto ao
	default:
	}
	switch ao + -1 {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
A:
	cY = m.G0
	G = cY - 16
	m.G0 = G
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[37])))
	if a5 != 0 {
		a7 = a5
		goto ar
	}
	a6 = 0
	c0 = Fn2701(m)
	a = m.M
	if c0 < a6 {
		a8 = a6
		goto as
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[37])))
	a7 = c2
ar:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	c3 = Fn2583(m, a7, G+12, -2147483647)
	a = m.M
	a8 = c3
as:
	m.G0 = G + 16
	g = a8
d:
	if g != 0 {
		goto at
	}
	n = e
	o = c
	p = 37
	q = d
	goto a
ae:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[38])))
	cy = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	i = cy
	goto c
af:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[38])))
	cv = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, 0)
	a = m.M
	i = cv
	goto c
ad:
	an = 0
	cs = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, an, an, an)
	a = m.M
	i = cs
	goto c
ac:
	aW = 0
	cr = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aW)
	a = m.M
	i = cr
	goto c
ab:
	cq = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	i = cq
	goto c
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cF = m.G33
	if a1 == cF {
		goto au
	}
	a2 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, a2+28825, b)
	a = m.M
av:
	bi = i
	bj = 36
	bk = 0
	goto z
aw:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = i
	cK = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < a3 {
		goto ax
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = a3 + 1
ax:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = cM
	A = e
	B = c
	C = O
	D = d
	goto h
au:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto aw
	}
	goto av
ap:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[38])))
	cX = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	g = cX
	goto d
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[38])))
	cU = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, 0)
	a = m.M
	g = cU
	goto d
ao:
	ap = 0
	cR = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, ap, ap, ap)
	a = m.M
	g = cR
	goto d
an:
	a4 = 0
	cQ = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, a4)
	a = m.M
	g = cQ
	goto d
am:
	cP = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	g = cP
	goto d
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = m.G33
	if a9 == c4 {
		goto ay
	}
	ba = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c5
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ba+28825, b+32)
	a = m.M
az:
	Z = e
	aa = c
	ab = 37
	ac = d
	ad = g
	goto K
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dq = m.G33
	if bg == dq {
		goto aB
	}
	bh = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bh+28825, b+16)
	a = m.M
B:
	bi = j
	bj = 37
	bk = g
	goto z
ay:
	c9 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[35])))
	if t == 0 {
		goto C
	}
	da = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[36])))
	if aq == 4 {
		goto aC
	}
	switch aq + -128 {
	case 0:
		goto aD
	case 1:
		goto C
	case 2:
		goto aE
	default:
	}
	switch aq + -1 {
	case 0:
		goto aF
	default:
	case 2:
		goto aG
	}
C:
	dk = m.G0
	H = dk - 16
	m.G0 = H
	dl = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[37])))
	if bc != 0 {
		be = bc
		goto aH
	}
	bd = 0
	dm = Fn2701(m)
	a = m.M
	if dm < bd {
		bf = bd
		goto aI
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[37])))
	be = do
aH:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	dp = Fn2583(m, be, H+12, -2147483647)
	a = m.M
	bf = dp
aI:
	m.G0 = H + 16
	j = bf
e:
	if j != 0 {
		goto aA
	}
	goto az
aF:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[38])))
	dj = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	j = dj
	goto e
aG:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[38])))
	dg = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, df, 0)
	a = m.M
	j = dg
	goto e
aE:
	ar = 0
	dd = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ar, ar, ar)
	a = m.M
	j = dd
	goto e
aD:
	bb = 0
	dc = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, bb, bb)
	a = m.M
	j = dc
	goto e
aC:
	db = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	j = db
	goto e
aB:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto R
	}
	goto B
	goto B
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ab, bK, O, P, ac, Q, ad, bL, bM, ae, bN, af, bO, ag int32
	var R, bP, E, bQ, bR, bS, F, ah, ai, G, aj, S, T, ak, bT, al int32
	var bU, am, j, c, an, ao, bV, bW, v, ap, aq, bX, bY, bZ, b0, o int32
	var b1, ar, as, at, b2, b3, b4, H, au, av, aw, ax, ay, az, aA, b5 int32
	var I, b6, J, b7, b8, p, q, K, aB, aC, b9, ca, aD, cb, aE, cc int32
	var cd, f, aF, ce, U, cf, w, aG, aH, cg, ch, ci, aI, g, cj, aJ int32
	var ck, aK, cl, cm, h, aL, aM, cn, aN, co, aO, cp, cq, l, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, V, cr, cs, aX, ct, cu, x, y, aY, aZ int32
	var a0, cv, W, a1, cw, cx, cy, cz, r, a2, a3, cA, cB, X, a4, cC int32
	var cD, a5, a6, cE, cF, a7, a8, a9, ba, n, bb, cG, Y, cH, z, bc int32
	var bd, cI, cJ, cK, be, i, cL, cM, Z, aa, bf, bg, bh, bi, bj, A int32
	var s, bk, bl, bm, bn, bo, bp, bq, t, u, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, d, e, bA, B, C, bB, bC, bD, bE, k, L, bF, bG int32
	var N, bH, bI, D int32
	var cN int64
	_, _, _ = bS, b1, b4
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68798
	b1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	ar = o + 7696
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 1 {
		goto P
	}
	as = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	if l2 < 1 {
		goto R
	}
	at = o + 29060
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+106516, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aw = m.G1
	Fn3061(m, aw+68786, 268, aw+1860)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		D = k
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		D = k
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		D = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = k
	goto e
p:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if C == 0 {
		k = B
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		k = B
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		k = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = B
	goto b
a:
	bA = m.G1
	Fn3061(m, bA+68786, e, bA+1860)
	a = m.M
	B = 0
	C = d
	goto p
r:
	b5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[42])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aA == 0 {
		goto T
	}
	if J == 0 {
		goto U
	}
	b7 = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	p = b7
V:
	q = 0
	K = 277
	if p == q {
		d = q
		e = K
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	b9 = m.G5
	if p == b9 {
		goto t
	}
	ca = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[42])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aE == 0 {
		goto W
	}
	cc = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = cc
X:
	if f == 0 {
		d = q
		e = K
		goto a
	}
	aF = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[45])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[47])))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ce, U, cf)
	a = m.M
	if w == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
u:
	cj = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[48])))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aK == 0 {
		goto Z
	}
	cl = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = cl
aa:
	if h == 0 {
		bq = g
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	cn = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[49])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aO == 0 {
		goto ab
	}
	cp = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	l = cp
ac:
	if l != 0 {
		goto ad
	}
	t = 0
	u = h
x:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if t == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if u == 0 {
		d = q
		e = K
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		d = q
		e = K
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	bx = 277
	if bw != 0 {
		d = q
		e = bx
		goto a
	}
	by = u
	bz = bx
ae:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	d = 0
	e = bz
	goto a
af:
	az = m.G1
	Fn3061(m, az+68786, 275, az+1860)
	a = m.M
	k = 0
	goto b
ag:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ax <= ay {
		aA = ay
		goto r
	}
	d = ax
	e = 276
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
ah:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto z
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if v == 0 {
		goto af
	}
	bX = m.G26
	if j == bX {
		goto A
	}
	bY = m.G14
	if j == bY {
		goto A
	}
	bZ = m.G5
	if j != bZ {
		goto ag
	}
A:
	b0 = m.G26
	aA = base.B2i32(j == b0)
	goto r
m:
	switch l2 + -1 {
	case 0:
		S = 0
		goto B
	case 1:
		goto ai
	default:
		goto M
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
n:
	bL = m.G1
	bM = Fn3150(m, l3, l1+l2<<2, b+64, b+56, l2, O, bL+68798)
	a = m.M
	if bM < 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae != 0 {
		R = ae
		goto aj
	}
	bN = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < af {
		goto ak
	}
	bO = m.G14
	*(*int32)(unsafe.Add(a, uint32(bO))) = af + 1
ak:
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	R = ag
aj:
	if l2 != 0 {
		j = R
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP != 0 {
		j = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 68798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107136
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+106516, b+32)
	a = m.M
	goto g
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	goto n
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto o
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if S != 0 {
		j = S
		goto f
	}
	bT = m.G14
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto ao
	}
	bU = m.G14
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
ao:
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	j = am
	goto f
ai:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	S = G
	goto B
N:
	ar = o + 8377
	goto O
P:
	as = 1
	goto Q
R:
	at = o + 107136
	goto S
v:
	t = bq
	u = 0
	goto x
C:
	bq = 0
	goto v
c:
	bb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[45])))
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[46])))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cG, Y, cH)
	a = m.M
	if z == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		i = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bc + 1
	i = z
D:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ar
	}
	bj = b + 68
	A = i
	s = 0
	bk = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bl = Fn3059(m, A, bj, bk)
	a = m.M
	if s == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if bl == 0 {
		goto l
	}
	B = bl
	C = n
	goto p
T:
	if J == 0 {
		goto at
	}
	cy = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	r = cy
au:
	if r != 0 {
		goto av
	}
	d = 0
	e = 280
	goto a
U:
	b8 = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	p = b8
	goto V
aw:
	cv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[50])))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		n = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a1 + 1
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[50])))
	n = cx
	goto c
t:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	aX = 278
	ct = m.G34
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	x = Fn3059(m, cu, b+68, -2147483647)
	a = m.M
	if x == V {
		d = V
		e = aX
		goto a
	}
	y = 0
	Fn3094(m, x, y, y, y)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		d = y
		e = aX
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	a0 = 278
	if aZ == 0 {
		by = x
		bz = a0
		goto ae
	}
	d = y
	e = a0
	goto a
W:
	cd = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = cd
	goto X
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ax
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aH, ch)
	a = m.M
	if ci == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aI = Fn3064(m, U)
	a = m.M
	if aI == 0 {
		goto C
	}
	g = aI
	goto u
Z:
	cm = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = cm
	goto aa
ab:
	cq = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	l = cq
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto F
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aR = 0
	aS = Fn3170(m, f, l)
	a = m.M
	if aS < aR {
		t = l
		u = aR
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto G
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if aS == 0 {
		goto aw
	}
	goto t
at:
	cz = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	r = cz
	goto au
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	cA = m.G5
	if r != cA {
		goto ay
	}
	cB = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[52])))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		n = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[52])))
	n = cD
	goto c
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
az:
	a6 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a7 = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, cF, b+64, int32(-2147483646), a7)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if a8 != 0 {
		n = a8
		goto c
	}
	d = a7
	e = 283
	goto a
l:
	d = n
	e = 284
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aA
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bd, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	be = Fn3064(m, Y)
	a = m.M
	if be == 0 {
		goto l
	}
	i = be
	goto D
ar:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
aB:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg + 1
aC:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bj = b + 64
	A = Z
	s = aa
	bk = 3
	goto as
}
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bF, b, bG, S, T, ai, bH, bI, p, J, bJ, bK, bL, K, aj int32
	var x, ak, bM, U, bN, y, al, L, bO, bP, bQ, am, an, ao, bR, bS int32
	var bT, ap, aq, g, ar, bU, V, bV, z, as, at, bW, bX, bY, au, q int32
	var av, bZ, W, b0, A, aw, ax, b1, b2, b3, ay, t, az, b4, X, b5 int32
	var B, aA, aB, b6, b7, b8, aC, N, j, b9, ca, Y, Z, aD, aE, aF int32
	var aG, C, aH, u, aI, c, aJ, aK, aL, aM, aN, aO, cb, cc, cd, ce int32
	var aP, aQ, r, aR, aS, cf, aa, cg, D, aT, aU, ch, ci, cj, aV, h int32
	var ck, cl, ab, ac, aW, aX, aY, aZ, v, E, a0, a1, d, a2, a3, a4 int32
	var a5, cm, cn, co, cp, a6, a7, s, a8, a9, cq, ad, cr, F, ba, bb int32
	var cs, ct, cu, bc, i, cv, cw, ae, af, bd, be, bf, bg, w, G, bh int32
	var bi, k, bj, bk, bl, bm, H, O, P, Q, bn, bo, bp, ag, l, n int32
	var o, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, e, bC, f int32
	var R, bD, bE, I int32
	var cx int64
	_, _ = bL, bQ
	ah = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bG = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == ah {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 5101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107136
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, L+106516, b)
	a = m.M
c:
	aq = m.G1
	Fn3396(m, aq+5078, 84, aq+2957)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		I = f
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		I = f
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		I = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	I = f
	goto e
a:
	bC = m.G1
	Fn3396(m, bC+5078, e, bC+2957)
	a = m.M
	f = 0
	goto b
f:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	V = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	bV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bU, V, bV)
	a = m.M
	if z == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		q = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
	q = z
p:
	av = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, W, b0)
	a = m.M
	if A == 0 {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		t = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aw + 1
	t = A
q:
	az = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[54])))
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b4, X, b5)
	a = m.M
	if B == 0 {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		N = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
	N = B
r:
	j = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if j == 0 {
		l = N
		n = q
		o = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = m.G32
	if b9 == ca {
		goto T
	}
	C = g
	aH = b + 68
	u = 0
	aI = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = Fn3393(m, C, aH, aI)
	a = m.M
	if u == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if c != 0 {
		goto V
	}
	e = 86
	goto a
W:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bR = m.G20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ao, bS)
	a = m.M
	if bT != 0 {
		goto X
	}
	e = 86
	goto a
Y:
	if p == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
h:
	ak = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[54])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[55])))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, U, bN)
	a = m.M
	if y == 0 {
		goto W
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		g = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
	g = y
	goto f
n:
	if l2 != 1 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	x = K
	goto h
o:
	bH = m.G1
	bI = Fn3498(m, l3, l1+l2<<2, b+64, b+60, l2, S, bH+5101)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI < 0 {
		goto Y
	}
	if l2 != 0 {
		x = p
		goto h
	}
	if p != 0 {
		x = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 5101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107136
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, J+106516, b+32)
	a = m.M
	goto c
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto o
u:
	ap = Fn3399(m, U)
	a = m.M
	if ap != 0 {
		g = ap
		goto f
	}
	e = 86
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	e = bA
	goto a
d:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bw = 86
	if l == 0 {
		e = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		e = bw
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	bz = 86
	if by != 0 {
		e = bz
		goto a
	}
	bA = bz
	bB = l
	goto v
x:
	ag = 0
	l = ag
	n = ag
	o = ag
	goto d
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto ab
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, at, bX)
	a = m.M
	if bY == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	au = Fn3399(m, V)
	a = m.M
	if au == 0 {
		goto x
	}
	q = au
	goto p
y:
	bp = 0
	l = bp
	n = q
	o = bp
	goto d
R:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto ac
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, ax, b2)
	a = m.M
	if b3 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ay = Fn3399(m, W)
	a = m.M
	if ay == 0 {
		goto y
	}
	t = ay
	goto q
S:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto z
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aB, b7)
	a = m.M
	if b8 != 0 {
		goto ad
	}
	l = 0
	n = q
	o = t
	goto d
z:
	aC = Fn3399(m, X)
	a = m.M
	if aC != 0 {
		N = aC
		goto r
	}
	l = 0
	n = q
	o = t
	goto d
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
T:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
af:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	C = Y
	aH = b + 64
	u = Z
	aI = 3
	goto U
V:
	cb = m.G26
	if c == cb {
		goto B
	}
	cc = m.G14
	if c == cc {
		goto B
	}
	cd = m.G5
	if c != cd {
		goto ag
	}
B:
	ce = m.G26
	aQ = base.B2i32(c == ce)
ah:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ != 0 {
		goto ai
	}
	if 1073741823 < r {
		goto C
	}
	aR = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aS = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[54])))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[59])))
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cf, aa, cg)
	a = m.M
	if D == 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		h = D
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aT + 1
	h = D
D:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G32
	if ck == cl {
		goto ak
	}
	v = 0
	E = h
	a0 = b + 68
	a1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	d = Fn3393(m, E, a0, a1)
	a = m.M
	if v == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	if d != 0 {
		goto am
	}
	e = 87
	goto a
F:
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		e = P
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		e = P
		goto a
	}
	bA = P
	bB = Q
	goto v
ag:
	aP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto ah
	}
	P = 86
	Q = c
	goto F
l:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = O
	goto b
ai:
	if 1073741823 < r {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r == 0 {
		O = c
		goto l
	}
	f = c
	goto b
aj:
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
		goto an
	}
	e = 87
	goto a
G:
	aV = Fn3399(m, aa)
	a = m.M
	if aV != 0 {
		h = aV
		goto D
	}
	e = 87
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + 1
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	v = ac
	E = ab
	a0 = b + 64
	a1 = 2
	goto al
am:
	cm = m.G26
	if d == cm {
		goto I
	}
	cn = m.G14
	if d == cn {
		goto I
	}
	co = m.G5
	if d != co {
		goto aq
	}
I:
	cp = m.G26
	a7 = base.B2i32(d == cp)
ar:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 != 0 {
		goto as
	}
	if 1073741823 < s {
		goto J
	}
	a8 = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	a9 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[54])))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[60])))
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ad, cr)
	a = m.M
	if F == 0 {
		goto at
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		i = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
	i = F
K:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cw = m.G32
	if cv == cw {
		goto au
	}
	w = 0
	G = i
	bh = b + 68
	bi = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	k = Fn3393(m, G, bh, bi)
	a = m.M
	if w == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if k != 0 {
		goto aw
	}
	e = 88
	goto a
aq:
	a6 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto ar
	}
	P = 87
	Q = d
	goto F
as:
	if 1073741823 < s {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	if s == 1073741823 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		O = d
		goto l
	}
	f = d
	goto b
at:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto M
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, bb, ct)
	a = m.M
	if cu != 0 {
		goto ax
	}
	e = 88
	goto a
M:
	bc = Fn3399(m, ad)
	a = m.M
	if bc != 0 {
		i = bc
		goto K
	}
	e = 88
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
au:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
ay:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
az:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	w = af
	G = ae
	bh = b + 64
	bi = 2
	goto av
aw:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		f = k
		goto b
	}
	O = k
	goto l
}
func Fn3659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, ai, bz, C, aj, W, ak, X, al, bA, bB, Y, am, Z, an int32
	var D, bC, bD, bE, bF, bG, ao, aa, ab, ap, bH, aq, ar, ac, s, t int32
	var bI, bJ, bK, bL, as, bM, c, e, at, bN, bO, bP, au, bQ, bR, bS int32
	var bT, av, bU, aw, bV, bW, f, bX, v, bY, bZ, ad, b0, b1, b2, ax int32
	var i, b3, b4, b5, b6, b7, ae, ay, az, aA, b8, w, aB, aC, b9, E int32
	var ca, F, cb, cc, j, cd, aD, ce, aE, cf, cg, x, aF, aG, ch, ci int32
	var k, cj, aH, ck, aI, cl, cm, y, aJ, aK, aL, aM, d, cn, p, co int32
	var aN, af, cp, cq, cr, cs, aO, aP, aQ, aR, aS, l, ct, cu, cv, cw int32
	var cx, ag, aT, aU, aV, cy, cz, G, cA, cB, cC, aW, cD, aX, cE, aY int32
	var cF, cG, n, aZ, cH, a0, cI, a1, cJ, cK, u, a2, a3, cL, cM, H int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, z, I, J int32
	var K, bh, bi, L, N, O, bj, bk, g, h, bl, cN, ah, P, Q, bm int32
	var q, r, bn, bo, o, R, bp, bq, S, br, bs, A, T, cO, cP, cQ int32
	var U, bt, bu, V, bv, bw, bx, B int32
	var cR int64
	_, _ = bE, cQ
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cR = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 80912
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+106516, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bx = m.G1
	Fn3552(m, bx+80874, 60, bx+3459)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 80912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29060
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, T+106516, b+32)
	a = m.M
	goto d
P:
	A = s + 2
	goto b
Q:
	A = s + 3
	goto b
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto R
	}
	at = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	bO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[64])))
	bP = m.Env.PyDict_SetItem(m, e, bN, bO)
	a = m.M
	if bP < 0 {
		goto s
	}
	au = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[65])))
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	bS = m.Env.PyDict_SetItem(m, e, bQ, bR)
	a = m.M
	if bS < 0 {
		goto s
	}
	bT = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[67])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aw == 0 {
		goto S
	}
	bV = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	f = bV
T:
	if f != 0 {
		goto U
	}
	g = 0
	h = 64
a:
	bl = m.G1
	Fn3552(m, bl+80874, h, bl+3459)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = cN
	P = 0
	Q = g
V:
	if 1073741823 < ah {
		q = P
		r = Q
		goto n
	}
	bm = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		q = P
		r = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = P
	r = Q
n:
	if r == 0 {
		o = q
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		o = q
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		o = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = q
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		B = o
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		B = o
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		B = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = o
	goto f
t:
	ao = (2 - l2) & 3
	if ao == 0 {
		ac = l2
		goto W
	}
	aa = l2
	ab = b + 56 + l2<<2
	ap = ao
X:
	bH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bH == 0 {
		A = aa
		goto b
	}
	aq = aa + 1
	ar = ap + -1
	if ar != 0 {
		aa = aq
		ab = ab + 4
		ap = ar
		goto X
	}
	ac = aq
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ac
	t = b + 56 + ac<<2
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI == 0 {
		A = s
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bJ != 0 {
		goto Z
	}
	A = s + 1
	goto b
M:
	bF = m.G1
	bG = Fn3650(m, l3, aj, b+64, b+56, l2, C, bF+80912)
	a = m.M
	if bG < 0 {
		goto d
	}
	goto t
q:
	if l2 != 2 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bA = m.G1
	bB = Fn3650(m, l3, aj, b+64, b+56, l2, C, bA+80912)
	a = m.M
	if bB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto r
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bK == 0 {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bL == 0 {
		goto Q
	}
	as = s + 4
	if as != 2 {
		s = as
		t = t + 16
		goto Y
	}
	goto g
u:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		g = L
		h = O
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	if bk != 0 {
		g = L
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = L
	h = O
	goto a
p:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto v
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if J == 0 {
		g = I
		h = K
		goto a
	}
	L = I
	N = J
	O = K
	goto u
w:
	z = be
	I = 0
	J = bf
	K = bg
	goto p
x:
	be = bc
	bf = 0
	bg = bd
	goto w
y:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ae:
	cD = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[68])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aY == 0 {
		goto af
	}
	cF = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	n = cF
ag:
	aZ = 69
	if n != 0 {
		goto ah
	}
	z = c
	I = d
	J = 0
	K = aZ
	goto p
i:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[69])))
	cC = m.Env.PyDict_SetItem(m, e, cB, G)
	a = m.M
	if 0 <= cC {
		goto y
	}
	g = d
	h = 68
	goto a
z:
	if aV == 0 {
		goto y
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[70])))
	G = cz
	goto i
j:
	aS = 67
	l = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if l == 0 {
		g = d
		h = aS
		goto a
	}
	ct = m.G26
	if l == ct {
		goto A
	}
	cu = m.G14
	if l == cu {
		goto A
	}
	cv = m.G5
	if l != cv {
		goto ai
	}
A:
	cw = m.G26
	ag = base.B2i32(l == cw)
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if ag < 0 {
		g = d
		h = aS
		goto a
	}
	aV = ag
	goto z
C:
	o = 0
	goto h
R:
	aR = m.G1
	Fn3552(m, aR+80874, 61, aR+3459)
	a = m.M
	goto C
s:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aQ = m.G1
	Fn3552(m, aQ+80874, 61, aQ+3459)
	a = m.M
	goto C
S:
	bW = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = bW
	goto T
U:
	bX = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[71])))
	bY = m.G5
	if v != bY {
		goto ak
	}
	bZ = m.G5
	if f != bZ {
		goto k
	}
	w = 1
l:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto E
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	b9 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[72])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if w == 0 {
		goto al
	}
	if F == 0 {
		goto am
	}
	cb = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	j = cb
an:
	if j != 0 {
		goto ao
	}
	g = 0
	h = 63
	goto a
ap:
	b8 = m.Env.PyUnicode_Equal(m, f, v)
	a = m.M
	w = base.B2i32(b8 != 0)
	goto l
k:
	ax = 64
	i = m.Env.PyObject_RichCompare(m, f, v, int32(2))
	a = m.M
	if i == 0 {
		bc = f
		bd = ax
		goto x
	}
	b3 = m.G26
	if i == b3 {
		goto F
	}
	b4 = m.G14
	if i == b4 {
		goto F
	}
	b5 = m.G5
	if i != b5 {
		goto aq
	}
F:
	b6 = m.G26
	ae = base.B2i32(i == b6)
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto G
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aA = 0
	if ae < aA {
		be = f
		bf = aA
		bg = ax
		goto w
	}
	w = ae
	goto l
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G25
	if ad == b0 {
		goto k
	}
	b1 = m.G27
	if ad != b1 {
		goto as
	}
	if f != v {
		goto k
	}
	w = 1
	goto l
as:
	b2 = m.G33
	if ad != b2 {
		goto k
	}
	if f != v {
		goto ap
	}
	w = 1
	goto l
aq:
	b7 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ae = b7
	goto ar
c:
	cn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[70])))
	co = m.G5
	if p != co {
		goto at
	}
	aN = m.G5
	if d == aN {
		G = aN
		goto i
	}
	goto j
H:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aM
	goto c
al:
	if F == 0 {
		goto au
	}
	ch = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	k = ch
av:
	if k != 0 {
		goto aw
	}
	g = 0
	h = 65
	goto a
am:
	cc = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	j = cc
	goto an
ao:
	cd = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[73])))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aE == 0 {
		goto ax
	}
	cf = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, j, aD)
	a = m.M
	x = cf
ay:
	if x != 0 {
		goto az
	}
	bc = j
	bd = 63
	goto x
ax:
	cg = m.Env.PyObject_GetAttr(m, j, aD)
	a = m.M
	x = cg
	goto ay
az:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		d = x
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG == 0 {
		aL = j
		aM = x
		goto H
	}
	d = x
	goto c
au:
	ci = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	k = ci
	goto av
aw:
	cj = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[74])))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aI == 0 {
		goto aA
	}
	cl = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, k, aH)
	a = m.M
	y = cl
aB:
	if y != 0 {
		goto aC
	}
	L = 0
	N = k
	O = 65
	goto u
aA:
	cm = m.Env.PyObject_GetAttr(m, k, aH)
	a = m.M
	y = cm
	goto aB
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		d = y
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		d = y
		goto c
	}
	aL = k
	aM = y
	goto H
at:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G25
	if af == cp {
		goto j
	}
	cq = m.G27
	if af != cq {
		goto aD
	}
	if d != p {
		goto j
	}
	G = p
	goto i
aD:
	cr = m.G33
	if af != cr {
		goto j
	}
	if d == p {
		G = p
		goto i
	}
	cs = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	aV = base.B2i32(cs != 0)
	goto z
ai:
	cx = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	ag = cx
	goto aj
af:
	cG = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	n = cG
	goto ag
ah:
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[75])))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto aE
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, n, a0)
	a = m.M
	u = cJ
aF:
	if u != 0 {
		goto aG
	}
	z = c
	I = d
	J = n
	K = aZ
	goto p
aE:
	cK = m.Env.PyObject_GetAttr(m, n, a0)
	a = m.M
	u = cK
	goto aF
aG:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483644), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if H == 0 {
		g = d
		h = 69
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(ba <= 1073741823) {
		q = e
		r = d
		goto n
	}
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	ah = bb
	P = e
	Q = d
	goto V
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, bN, b, e, bO, bP, ao, Q, bQ, bR, bS, bT, ap, R, bU, aq int32
	var bV, bW, j, ar, z, bX, as, bY, at, bZ, b0, h, E, au, b1, av int32
	var b2, aw, S, b3, b4, T, ax, b5, b6, b7, b8, ay, az, k, aA, aB int32
	var aC, aD, b9, ca, F, aE, aF, U, aG, aH, aI, cb, G, aJ, cc, cd int32
	var ce, cf, aK, cg, aL, ch, ci, t, cj, aM, V, aN, aO, ck, H, aP int32
	var cl, cm, cn, co, aQ, cp, aR, cq, cr, q, I, cs, ct, cu, cv, aS int32
	var aT, W, aU, cw, cx, aV, X, aW, aX, aY, cy, Y, cz, A, aZ, a0 int32
	var cA, cB, cC, a1, f, cD, J, cE, a2, cF, a3, cG, cH, g, a4, Z int32
	var cI, a5, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, K, a6, a7 int32
	var cU, cV, i, aa, a8, a9, cW, L, cX, ba, cY, bb, cZ, c0, ab, c1 int32
	var N, c2, bc, c3, bd, c4, c5, r, c6, c7, ac, ad, be, bf, bg, bh int32
	var bi, s, u, bj, c8, c9, da, db, v, bk, bl, bm, bn, bo, bp, ae int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, af, ag, ah, O, ai, bz, bA int32
	var bB, aj, ak, bC, dc, dd, de, l, n, o, p, bD, bE, B, C, D int32
	var w, x, y, bF, bG, d, c, P, bH, bI, bJ, bK, al, df, bL, am int32
	var bM int32
	_, _, _ = ce, cn, de
	an = 0
	bN = m.G0
	b = bN - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bO != 0 {
		bM = an
		goto G
	}
	bP = m.G5
	if l2 == bP {
		goto H
	}
	ao = 1170
	Q = 0
	if l2 == Q {
		d = ao
		c = Q
		goto a
	}
	bQ = m.G1
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+68209)
	a = m.M
	d = ao
	c = Q
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	al = 0
	df = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if df == al {
		am = al
		goto l
	}
	bL = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, bL+52749, d, bL+1634)
	a = m.M
	am = al
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	bM = am
G:
	m.G0 = b + 80
	return bM
H:
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[77])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto I
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, R, ap)
	a = m.M
	j = bV
J:
	ar = 1171
	z = 0
	if j == z {
		W = z
		goto h
	}
	bX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if at == 0 {
		goto K
	}
	bZ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, j, as)
	a = m.M
	h = bZ
L:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto M
	}
	if 1073741823 < E {
		goto m
	}
	au = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[79])))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+64))
	if aw == 0 {
		goto N
	}
	S = 1171
	b3 = m.G1
	b4 = m.Env.Py_EnterRecursiveCall(m, b3+14034)
	a = m.M
	if b4 == 0 {
		goto O
	}
	w = h
	x = S
	y = 0
c:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		d = x
		c = y
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		d = x
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	c = y
	goto a
I:
	bW = m.Env.PyObject_GetAttr(m, R, ap)
	a = m.M
	j = bW
	goto J
d:
	if B == 0 {
		d = C
		c = D
		goto a
	}
	w = B
	x = C
	y = D
	goto c
b:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		B = l
		C = n
		D = o
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		B = l
		C = n
		D = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = l
	C = n
	D = o
	goto d
i:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 59317
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, bC+67619, b+32)
	a = m.M
	l = aj
	n = ak
	o = 0
	p = f
	goto b
n:
	bB = 0
	l = bB
	n = a4
	o = bB
	p = f
	goto b
o:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if ai == 0 {
		B = af
		C = ag
		D = ah
		goto d
	}
	l = af
	n = ag
	o = ah
	p = ai
	goto b
q:
	if aU == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = Fn3997(m, cw, cx)
	a = m.M
	if aV != 0 {
		goto P
	}
	d = 1175
	c = I
	goto a
h:
	d = 1171
	c = W
	goto a
K:
	b0 = m.Env.PyObject_GetAttr(m, j, as)
	a = m.M
	h = b0
	goto L
M:
	if 1073741823 < E {
		d = ar
		c = z
		goto a
	}
	aT = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		d = ar
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = z
	goto h
r:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
Q:
	aD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	F = 0
	aE = m.Env.PyObject_VectorcallMethod(m, ca, b+48, int32(-2147483646), F)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto j
	}
	U = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		aH = U
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG
R:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if aE == 0 {
		W = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aE
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if G != 0 {
		goto S
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 59317
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aJ+67619, b)
	a = m.M
	d = 1172
	c = F
	goto a
N:
	ay = 0
	az = m.Env.PyObject_Call(m, h, av, ay)
	a = m.M
	if az != 0 {
		k = az
		goto r
	}
	w = h
	x = 1171
	y = ay
	goto c
O:
	T = 0
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, h, av, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		k = ax
		goto r
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 != 0 {
		w = h
		x = S
		y = T
		goto c
	}
	b6 = m.G1
	b7 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+53068)
	a = m.M
	w = h
	x = S
	y = T
	goto c
S:
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[82])))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aL == 0 {
		goto T
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, G, aK)
	a = m.M
	t = ch
U:
	if t != 0 {
		goto V
	}
	d = 1172
	c = F
	goto a
T:
	ci = m.Env.PyObject_GetAttr(m, G, aK)
	a = m.M
	t = ci
	goto U
V:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = Fn3997(m, cj, t)
	a = m.M
	if aM == 0 {
		V = 0
		af = V
		ag = 1172
		ah = V
		O = t
		ai = V
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aM
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if H == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 59317
		cl = m.G17
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aP+67619, b+16)
		a = m.M
		d = 1173
		c = 0
		goto a
	}
	co = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[83])))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aR == 0 {
		goto W
	}
	cq = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, H, aQ)
	a = m.M
	q = cq
X:
	I = 0
	if q != 0 {
		goto Y
	}
	d = 1173
	c = I
	goto a
W:
	cr = m.Env.PyObject_GetAttr(m, H, aQ)
	a = m.M
	q = cr
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	cs = m.G26
	if q == cs {
		goto u
	}
	ct = m.G14
	if q == ct {
		goto u
	}
	cu = m.G5
	if q != cu {
		goto Z
	}
u:
	cv = m.G26
	aU = base.B2i32(q == cv)
	goto q
Z:
	aS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aS {
		aU = aS
		goto q
	}
	d = 1174
	c = 0
	goto a
e:
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[85])))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cy, Y, cz)
	a = m.M
	if A == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		f = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
	f = A
v:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if J != 0 {
		goto ab
	}
	aj = 0
	ak = 1178
	goto i
P:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
aa:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto w
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a0, cB)
	a = m.M
	if cC != 0 {
		goto ac
	}
	d = 1176
	c = I
	goto a
w:
	a1 = Fn3814(m, Y)
	a = m.M
	if a1 != 0 {
		f = a1
		goto v
	}
	d = 1176
	c = I
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	cE = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[86])))
	cF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a3 == 0 {
		goto ad
	}
	cG = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, J, a2)
	a = m.M
	g = cG
ae:
	a4 = 1178
	if g == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G33
	if Z != cI {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[87])))
	i = Fn3998(m, b+76, cV)
	a = m.M
	if i == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if L != 0 {
		goto ai
	}
	aj = i
	ak = 1180
	goto i
ad:
	cH = m.Env.PyObject_GetAttr(m, J, a2)
	a = m.M
	g = cH
	goto ae
af:
	cJ = m.G27
	if Z != cJ {
		goto aj
	}
	cK = m.G27
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	K = cM
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K != 0 {
		goto ah
	}
	l = g
	n = a4
	o = 0
	p = f
	goto b
aj:
	cN = m.G25
	if Z == cN {
		cO = m.G25
		cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
		cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		K = cQ
		goto z
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[88])))
	cT = m.Env.PyObject_Format(m, g, cS)
	a = m.M
	K = cT
	goto z
ai:
	cX = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[89])))
	cY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bb == 0 {
		goto ak
	}
	cZ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, L, ba)
	a = m.M
	ab = cZ
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		goto am
	}
	l = i
	n = 1180
	o = 0
	p = f
	goto b
ak:
	c0 = m.Env.PyObject_GetAttr(m, L, ba)
	a = m.M
	ab = c0
	goto al
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if N == 0 {
		aj = i
		ak = 1181
		goto i
	}
	c2 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[90])))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bd == 0 {
		goto an
	}
	c4 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, N, bc)
	a = m.M
	r = c4
ao:
	if r != 0 {
		goto ap
	}
	l = i
	n = 1181
	o = 0
	p = f
	goto b
an:
	c5 = m.Env.PyObject_GetAttr(m, N, bc)
	a = m.M
	r = c5
	goto ao
ap:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = m.G32
	if c6 == c7 {
		goto aq
	}
	bi = b + 48 | 4
	s = 0
	u = f
	bj = -2147483648
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	da = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	db = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[91])))
	if v == 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bk + 1
at:
	bl = m.Env.PyObject_Vectorcall(m, u, bi, bj, v)
	a = m.M
	if s == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bl != 0 {
		am = bl
		goto l
	}
	d = 1176
	c = 0
	goto a
aq:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf + 1
av:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bi = b + 48
	s = ad
	u = ac
	bj = 1
	goto ar
as:
	by = 1176
	if s == 0 {
		l = i
		n = by
		o = r
		p = u
		goto b
	}
	af = i
	ag = by
	ah = r
	O = s
	ai = u
	goto o
}
func Fn5706(m *base.Module) int32 {
	a := m.M
	var S, b, u, f, o, T, U, V, W, X, v, p, Y, Z, aa, ab int32
	var ac, w, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, x, ao int32
	var ap, aq, ar, y, h, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, z, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, A int32
	var i, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, B, l, bi int32
	var bj, bk, bl, bm, bn, bo, C, n, bp, bq, br, bs, bt, bu, D, k int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, E, c, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl, cm, cn, co, cp, G, H, cq, cr int32
	var cs, ct, I, q, cu, cv, cw, cx, cy, J, j, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, K, d, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, L int32
	var N, O, s, P, t, Q, R, r int32
	var dn, do int64
	S = m.G0
	b = S - 288
	m.G0 = b
	u = -1
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		r = u
		goto b
	}
	o = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	v = Fn5721(m, b+60, b+64, V, W, X, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))) = v
	if v == 0 {
		goto a
	}
	p = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	w = Fn5721(m, b+56, b+64, aa, ab, ac, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	y = Fn5721(m, b+52, b+64, ap, aq, ar, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	z = Fn5721(m, b+48, b+64, aF, aG, aH, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	A = Fn5721(m, b+44, b+64, a4, a3, a2, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	dn = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	B = Fn5721(m, b+40, b+64, bf, bg, bh, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	C = Fn5721(m, b+36, b+64, bm, bn, bo, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	D = Fn5721(m, b+32, b+64, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	E = Fn5721(m, b+28, b+64, bD, bE, bF, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	do = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = do
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct
	I = Fn5721(m, b+24, b+64, cs, cr, cq, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	J = Fn5721(m, b+20, b+64, cw, cx, cy, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	K = Fn5721(m, b+16, b+64, cJ, cK, cL, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	L = Fn5721(m, b+12, b+64, dl, dk, dj, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		r = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	s = 0
	if O == s {
		R = s
		goto c
	}
	r = s
b:
	m.G0 = b + 288
	return r
c:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		r = u
		goto b
	}
	t = -1
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		r = t
		goto b
	}
	R = t
	goto c
}
func Fn6915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a3, b, S, t, T, B, U, C, V, D, W, E, a4, a5, F int32
	var X, G, Y, H, Z, u, a6, a7, a8, I, a9, ba, aa, ab, J, K int32
	var bb, L, N, g, h, bc, bd, be, bf, ac, bg, c, d, ad, bh, bi int32
	var bj, bk, l, O, ae, af, bl, ag, bm, bn, bo, bp, bq, ah, br, ai int32
	var bs, n, bt, aj, ak, al, bu, bv, am, an, ao, ap, bw, P, aq, bx int32
	var by, bz, bA, i, ar, bB, bC, e, as, at, bD, bE, bF, bG, au, av int32
	var aw, ax, o, ay, az, Q, bH, p, aA, q, aB, aC, bI, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, bJ, bK, bL, bM, bN, j, aM, k, aN, aO int32
	var v, aP, f, w, aQ, aR, aS, aT, aU, aV, r, x, bO, bP, bQ, y int32
	var aW, aX, z, aY, aZ, A, a0, a1, a2, s int32
	var bR, bS int64
	_, _, _ = a8, bN, bQ
	R = 0
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	S = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	if l3 == R {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto p
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 56993
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+106516, b+16)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	a2 = m.G1
	Fn6255(m, a2+56962, 2461, a2+2714)
	a = m.M
	s = 0
f:
	m.G0 = b + 112
	return s
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 56993
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 29060
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, x+106516, b+48)
	a = m.M
	goto d
F:
	r = h + 2
	goto b
G:
	r = h + 3
	goto b
H:
	r = l2 + K
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[265])))
	if d == ad {
		goto s
	}
	bh = m.G5
	if d == bh {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G33
	if bi != bj {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = l & 32
	ae = int32(uint32(l)>>2) & 7
	if ae == 1 {
		goto J
	}
	if ae != 2 {
		goto K
	}
	if O == 0 {
		goto L
	}
	if l&64 != 0 {
		goto M
	}
	af = 28
N:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(d+af))))
	n = bl
i:
	if n != 47 {
		goto h
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
O:
	al = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	am = m.Env.PyObject_VectorcallMethod(m, bv, b+80, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if am != 0 {
		f = am
		goto a
	}
	v = 2463
l:
	aP = m.G1
	Fn6255(m, aP+56962, v, aP+2714)
	a = m.M
	f = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	if d == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		s = f
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		s = f
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = f
	goto f
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		N = l2
		goto P
	}
	J = b + 96 + l2<<2
	K = 0
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		goto H
	}
	L = K + 1
	if ab^L != 3 {
		J = J + 4
		K = L
		goto Q
	}
	N = l2 + L
P:
	if uint32(l2) < 3 {
		goto g
	}
	g = b + 96 + N<<2
	h = N
R:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		r = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto S
	}
	r = h + 1
	goto b
C:
	I = 0
	a9 = m.G1
	ba = Fn6687(m, l3, T, b+80, I, b+96, l2, t, a9+56993, I)
	a = m.M
	if ba < I {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	a4 = m.G1
	a5 = Fn6687(m, l3, T, b+80, E, b+96, l2, t, a4+56993, E)
	a = m.M
	if a5 < E {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto q
D:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto r
S:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto G
	}
	ac = h + 4
	if ac != 3 {
		g = g + 16
		h = ac
		goto R
	}
	goto g
h:
	ap = Fn6847(m, c, d)
	a = m.M
	if 0 <= ap {
		goto Z
	}
	v = 2464
	goto l
I:
	bt = m.Env.PyObject_RichCompare(m, d, ad, int32(2))
	a = m.M
	aj = Fn6765(m, bt)
	a = m.M
	if 0 <= aj {
		goto aa
	}
	v = 2462
	goto l
K:
	if O == 0 {
		goto ab
	}
	if l&64 != 0 {
		goto ac
	}
	ah = 28
ad:
	ai = d + ah
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = bs
	goto i
L:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	n = bq
	goto i
J:
	if O == 0 {
		goto af
	}
	if l&64 != 0 {
		goto ag
	}
	ag = 28
ah:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+ag))))
	n = bm
	goto i
M:
	af = 20
	goto N
af:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	n = bo
	goto i
ag:
	ag = 20
	goto ah
ab:
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ai = br
	goto ae
ac:
	ah = 20
	goto ad
aa:
	if aj == 0 {
		goto h
	}
	goto s
Z:
	if ap == 0 {
		goto ai
	}
	bw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[267])))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		f = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[267])))
	f = by
	goto a
ai:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[265])))
	i = m.Env.PyNumber_Add(m, d, bA)
	a = m.M
	if i == 0 {
		v = 2466
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bC, b+80, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e != 0 {
		goto ak
	}
	j = 2467
c:
	aM = m.G1
	Fn6255(m, aM+56962, j, aM+2714)
	a = m.M
al:
	k = 0
o:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		f = k
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = k
	goto a
ak:
	bD = m.G26
	if e == bD {
		goto w
	}
	bE = m.G14
	if e == bE {
		goto w
	}
	bF = m.G5
	if e != bF {
		goto am
	}
w:
	bG = m.G26
	av = base.B2i32(e == bG)
an:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if av == 0 {
		goto ao
	}
	o = 2468
	ay = m.Env.PyObject_Size(m, i)
	a = m.M
	if ay == -1 {
		j = o
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if Q == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bH == 0 {
		goto y
	}
	p = m.Env.PyLong_FromSsize_t(m, ay)
	a = m.M
	if p == 0 {
		j = o
		goto c
	}
	aA = m.G5
	q = m.Env.PySlice_New(m, p, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if q == 0 {
		j = o
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aD = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if aD == 0 {
		j = o
		goto c
	}
	k = aD
	goto o
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	bK = m.G1
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, bK+71579, b)
	a = m.M
	j = o
	goto c
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aL = m.G1
	Fn6255(m, aL+56962, 2467, aL+2714)
	a = m.M
	goto al
am:
	au = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if au < 0 {
		goto ap
	}
	av = au
	goto an
ao:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		k = aG
		goto o
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	k = aI
	goto o
}
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, u, bL, K, L, ak, N, al, O, am, P, an, Q, ao, R int32
	var ap, S, bM, bN, aq, bO, ar, bP, as, n, at, bQ, au, bR, av, o int32
	var aw, bS, ax, bT, ay, p, bU, T, bV, U, bW, i, v, az, aA, w int32
	var aB, aC, aD, x, aE, V, W, X, Y, aF, Z, aG, aa, aH, bX, aI int32
	var bY, aJ, ab, bZ, aK, b0, aL, ac, b1, aM, b2, aN, q, b3, aO, aP int32
	var b4, b5, b6, e, j, k, r, s, d, f, b7, b8, b9, aQ, aR, aS int32
	var y, ad, ca, cb, cc, aT, aU, cd, ce, c, aV, aW, ae, aX, af, cf int32
	var g, aY, cg, ch, z, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, ci int32
	var cj, A, a9, ba, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, bk, ah int32
	var l, bl, bm, h, bn, bo, bp, bq, br, bs, B, bt, bu, C, bv, bw int32
	var ai, D, ck, cl, cm, E, bx, by, F, bz, bA, G, bB, bC, H, bD int32
	var bE, I, bF, bG, J, bH, bI, bJ, t int32
	var aj, cn, co, cp int64
	_, _, _ = b3, b6, cm
	bK = m.G0
	b = bK - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	u = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto w
	case 6:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 62420
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29060
	b3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto L
	}
	aO = q + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 3 {
		goto N
	}
	aP = 6
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, q+106516, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bJ = m.G1
	Fn6255(m, bJ+62394, 3063, bJ+2714)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 62420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, D+106516, b+32)
	a = m.M
	goto e
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto P
	}
	b7 = m.G1
	b8 = m.G6
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+52915)
	a = m.M
b:
	bk = m.G1
	Fn6255(m, bk+62394, 3071, bk+2714)
	a = m.M
	ah = 0
	if d == ah {
		h = ah
		goto l
	}
	l = ah
m:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		h = l
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		h = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
l:
	if s == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		t = h
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		t = h
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		t = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = h
	goto d
q:
	i = 0
	switch l2 + -3 {
	case 0:
		V = i
		W = i
		X = i
		goto y
	case 1:
		aC = i
		aD = i
		goto z
	case 2:
		aA = i
		goto A
	case 3:
		goto Q
	default:
		goto K
	}
r:
	S = 0
	bM = m.G1
	bN = Fn6687(m, l3, l1+l2<<2, b+64, S, b+96, l2, K, bM+62420, S)
	a = m.M
	if bN < S {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq != 0 {
		n = aq
		goto R
	}
	bO = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ar {
		goto S
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ar + 1
S:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	n = as
R:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		o = at
		goto T
	}
	bQ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < au {
		goto U
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = au + 1
U:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	o = av
T:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		p = aw
		goto V
	}
	bS = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto W
	}
	bT = m.G26
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
W:
	ay = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	p = ay
V:
	if 2 < uint32(l2) {
		e = n
		j = o
		k = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU != 0 {
		goto X
	}
	ai = l2
	goto k
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto v
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	goto w
X:
	T = l2 + 1
	if T == 3 {
		e = n
		j = o
		k = p
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bV == 0 {
		ai = T
		goto k
	}
	U = l2 + 2
	if U == 3 {
		e = n
		j = o
		k = p
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bW == 0 {
		ai = U
		goto k
	}
	e = n
	j = o
	k = p
	goto a
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if V != 0 {
		ab = V
		goto ah
	}
	bX = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aI {
		goto ai
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aI + 1
ai:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	ab = aJ
ah:
	if W != 0 {
		ac = W
		goto aj
	}
	bZ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aK {
		goto ak
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aK + 1
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	ac = aL
aj:
	if X != 0 {
		e = ab
		j = ac
		k = X
		goto a
	}
	b1 = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aM {
		goto al
	}
	b2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
al:
	aN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	e = ab
	j = ac
	k = aN
	goto a
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	V = x
	W = aC
	X = aD
	goto y
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aC = w
	aD = aA
	goto z
Q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	aA = v
	goto A
L:
	aO = q + 8377
	goto M
N:
	aP = 3
	goto O
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aR = b + 68
	aS = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[273])))
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[274])))
	if ad != ca {
		goto aq
	}
	aT = 24
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(y+aT)))
	if aU == 0 {
		goto B
	}
	cd = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aR, -2147483646, 0)
	a = m.M
	c = cd
as:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if c == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		af = ae
		goto at
	}
	aX = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	af = aX
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cf = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[275])))
	if g == 0 {
		goto au
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
av:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[276])))
	z = m.Env.PyObject_VectorcallMethod(m, ch, b+64, int32(-2147483645), g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if z == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aw:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	A = m.Env.PyObject_VectorcallMethod(m, cj, b+64, int32(-2147483647), a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if A != 0 {
		goto ax
	}
	bb = m.G1
	Fn6255(m, bb+62394, 3078, bb+2714)
	a = m.M
	l = 0
	goto m
B:
	ce = m.Env.PyObject_VectorcallDict(m, y, aR, int32(-2147483646), int32(0))
	a = m.M
	c = ce
	goto as
aq:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cb&8 == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aT = cc
	goto ar
au:
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		bi = ag
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh
ay:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		l = be
		goto m
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	l = bg
	goto m
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aQ, b, aR, q, r, v, s, aS, aT, g, k, aU, aV, aW, l int32
	var w, e, d, f, x, aX, aY, aZ, n, a0, a1, a2, y, z, A, B int32
	var C, a3, a4, a5, D, E, a6, a7, a8, F, G, a9, ba, bb, H, I int32
	var bc, bd, be, J, K, bf, bg, bh, L, N, bi, bj, bk, O, P, bl int32
	var bm, bn, Q, R, bo, bp, bq, S, T, br, bs, bt, U, V, bu, bv int32
	var bw, W, X, bx, by, bz, Y, Z, bA, bB, bC, aa, ab, bD, bE, bF int32
	var ac, ad, bG, bH, bI, ae, af, bJ, bK, bL, ag, ah, bM, bN, bO, ai int32
	var aj, bP, bQ, bR, ak, al, bS, bT, bU, am, an, bV, bW, bX, ao, ap int32
	var bY, bZ, b0, aq, ar, b1, b2, b3, as, at, b4, b5, b6, au, av, b7 int32
	var b8, b9, aw, ax, ca, cb, cc, ay, az, cd, ce, cf, aA, aB, cg, ch int32
	var ci, cj, h, aC, ck, cl, o, aD, aE, aF, aG, aH, aI, aJ, aK, c int32
	var aL, aM, j, aN, cm, t, p, aO, aP, i int32
	var cn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aW, aZ, a2, a5, a8, bb, be, bh, bk, bn, bq, bt, bw, bz, bC, bF
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bL, bO, bR, bU, bX, b0, b3, b6, b9, cc, cf, ci
	u = 0
	aQ = m.G0
	b = aQ - 608
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = u
	aR = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cn
	if l3 == u {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+448))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = n + 38311
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = n + 107136
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+106516, b+432)
	a = m.M
b:
	aP = m.G1
	Fn6255(m, aP+38134, 3569, aP+2714)
	a = m.M
	i = 0
c:
	m.G0 = b + 608
	return i
h:
	if 1073741823 < t {
		i = p
		goto c
	}
	aO = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		i = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = p
	goto c
d:
	aN = m.G1
	Fn6255(m, aN+38134, j, aN+2714)
	a = m.M
	if e != 0 {
		goto n
	}
	i = 0
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57114
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, C+67619, b+16)
	a = m.M
	c = 3571
a:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		j = c
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = c
	goto d
r:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if f != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59317
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, x+67619, b)
	a = m.M
	j = 3570
	goto d
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = l
	e = l
	goto e
g:
	s = 0
	aS = m.G1
	aT = Fn6687(m, l3, l1+l2<<2, b+496, s, b+492, l2, q, aS+38311, s)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if aT < s {
		goto r
	}
	if l2 != 0 {
		e = g
		goto e
	}
	if g != 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+480))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k + 38311
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k + 107136
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, k+106516, b+464)
	a = m.M
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 53618
		a6 = m.G17
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
		a8 = m.Env.PyErr_Format(m, a7, E+67619, b+32)
		a = m.M
		c = 3573
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 73537
		a9 = m.G17
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = m.Env.PyErr_Format(m, ba, G+67619, b+48)
		a = m.M
		c = 3574
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if H == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 23356
		bc = m.G17
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		be = m.Env.PyErr_Format(m, bd, I+67619, b+64)
		a = m.M
		c = 3575
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 26928
		bf = m.G17
		bg = *(*int32)(unsafe.Add(a, uint32(bf)))
		bh = m.Env.PyErr_Format(m, bg, K+67619, b+80)
		a = m.M
		c = 3576
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if L == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = N + 659
		bi = m.G17
		bj = *(*int32)(unsafe.Add(a, uint32(bi)))
		bk = m.Env.PyErr_Format(m, bj, N+67619, b+96)
		a = m.M
		c = 3577
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if O == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = P + 47781
		bl = m.G17
		bm = *(*int32)(unsafe.Add(a, uint32(bl)))
		bn = m.Env.PyErr_Format(m, bm, P+67619, b+112)
		a = m.M
		c = 3578
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if Q == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = R + 47772
		bo = m.G17
		bp = *(*int32)(unsafe.Add(a, uint32(bo)))
		bq = m.Env.PyErr_Format(m, bp, R+67619, b+128)
		a = m.M
		c = 3579
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if S == 0 {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = T + 25170
		br = m.G17
		bs = *(*int32)(unsafe.Add(a, uint32(br)))
		bt = m.Env.PyErr_Format(m, bs, T+67619, b+144)
		a = m.M
		c = 3580
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = V + 77176
		bu = m.G17
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		bw = m.Env.PyErr_Format(m, bv, V+67619, b+160)
		a = m.M
		c = 3581
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if W == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = X + 27631
		bx = m.G17
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		bz = m.Env.PyErr_Format(m, by, X+67619, b+176)
		a = m.M
		c = 3582
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if Y == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z + 76428
		bA = m.G17
		bB = *(*int32)(unsafe.Add(a, uint32(bA)))
		bC = m.Env.PyErr_Format(m, bB, Z+67619, b+192)
		a = m.M
		c = 3583
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if aa == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = ab + 72782
		bD = m.G17
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, ab+67619, b+208)
		a = m.M
		c = 3584
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if ac == 0 {
		ad = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = ad + 72709
		bG = m.G17
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, ad+67619, b+224)
		a = m.M
		c = 3585
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ae == 0 {
		af = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = af + 28469
		bJ = m.G17
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, af+67619, b+240)
		a = m.M
		c = 3586
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ag == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = ah + 12627
		bM = m.G17
		bN = *(*int32)(unsafe.Add(a, uint32(bM)))
		bO = m.Env.PyErr_Format(m, bN, ah+67619, b+256)
		a = m.M
		c = 3587
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ai == 0 {
		aj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = aj + 17573
		bP = m.G17
		bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
		bR = m.Env.PyErr_Format(m, bQ, aj+67619, b+272)
		a = m.M
		c = 3588
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ak == 0 {
		al = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = al + 67864
		bS = m.G17
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, al+67619, b+288)
		a = m.M
		c = 3589
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am == 0 {
		an = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = an + 80925
		bV = m.G17
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, an+67619, b+304)
		a = m.M
		c = 3590
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ao == 0 {
		ap = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = ap + 18656
		bY = m.G17
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
		b0 = m.Env.PyErr_Format(m, bZ, ap+67619, b+320)
		a = m.M
		c = 3591
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aq == 0 {
		ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = ar + 70117
		b1 = m.G17
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
		b3 = m.Env.PyErr_Format(m, b2, ar+67619, b+336)
		a = m.M
		c = 3592
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = at + 22416
		b4 = m.G17
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
		b6 = m.Env.PyErr_Format(m, b5, at+67619, b+352)
		a = m.M
		c = 3593
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if au == 0 {
		av = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = av + 80809
		b7 = m.G17
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, av+67619, b+368)
		a = m.M
		c = 3594
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw == 0 {
		ax = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = ax + 48463
		ca = m.G17
		cb = *(*int32)(unsafe.Add(a, uint32(ca)))
		cc = m.Env.PyErr_Format(m, cb, ax+67619, b+384)
		a = m.M
		c = 3595
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay == 0 {
		az = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = az + 59465
		cd = m.G17
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		cf = m.Env.PyErr_Format(m, ce, az+67619, b+400)
		a = m.M
		c = 3596
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aA == 0 {
		aB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = aB + 17755
		cg = m.G17
		ch = *(*int32)(unsafe.Add(a, uint32(cg)))
		ci = m.Env.PyErr_Format(m, ch, aB+67619, b+416)
		a = m.M
		c = 3597
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f
	cj = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[279])))
	if h == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
v:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[280])))
	o = m.Env.PyObject_VectorcallMethod(m, cl, b+496, int32(-2147483645), h)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if o != 0 {
		goto w
	}
	j = 3570
	goto d
u:
	c = 3570
	goto a
w:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aJ <= 1073741823) {
		i = e
		goto c
	}
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	t = aK
	p = e
	goto h
n:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	t = cm
	p = 0
	goto h
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bH, b, L, N, O, aa, bI, bJ, ab, bK, ac, bL, ad, P, ae int32
	var bM, af, bN, ag, Q, ah, bO, ai, bP, aj, R, ak, bQ, al, bR, am int32
	var S, bS, t, bT, bU, bV, u, an, ao, T, ap, bW, n, bX, aq, bY int32
	var ar, bZ, b0, b1, as, b2, at, U, V, e, v, w, au, c, b3, W int32
	var b4, q, av, x, b5, b6, b7, y, aw, ax, z, ay, az, A, aA, aB int32
	var B, aC, aD, aE, aF, b8, b9, ca, aG, i, cb, cc, X, Y, aH, aI int32
	var aJ, aK, o, g, aL, aM, aN, cd, k, aO, l, aP, aQ, aR, aS, aT int32
	var aU, ce, aV, cf, aW, cg, ch, aX, aY, aZ, ci, cj, ck, cl, a0, a1 int32
	var a2, a3, a4, cm, a5, cn, a6, co, cp, j, cq, a7, cr, a8, cs, ct int32
	var h, a9, ba, r, f, cu, bb, cv, bc, cw, cx, bd, be, bf, cy, bg int32
	var cz, bh, cA, cB, bi, cC, bj, cD, bk, cE, cF, bl, bm, bn, bo, C int32
	var D, bp, bq, E, F, br, bs, bt, bu, d, bv, p, G, bw, bx, H int32
	var by, bz, I, bA, bB, J, bC, bD, K, bE, bF, s int32
	var bG, cG, cH, cI int64
	_, _ = bV, b7
	Z = 0
	bH = m.G0
	b = bH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	L = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == Z {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107136
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, x+106516, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aE = m.G1
	Fn7155(m, aE+86832, 142, aE+2472)
	a = m.M
	s = 0
d:
	m.G0 = b + 128
	return s
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		s = p
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		s = p
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		s = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	s = p
	goto d
a:
	bv = m.G1
	Fn7155(m, bv+86832, d, bv+2472)
	a = m.M
	p = 0
	goto j
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G32
	if cb == cc {
		goto J
	}
	o = i
	g = 0
	aL = b + 68
	aM = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aN = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[285])))
	if k == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
M:
	l = m.Env.PyObject_Vectorcall(m, o, aL, aM, k)
	a = m.M
	if g == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if l != 0 {
		goto N
	}
	d = 194
	goto a
O:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto w
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aF, b9)
	a = m.M
	if ca != 0 {
		goto P
	}
	d = 194
	goto a
q:
	au = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[286])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[287])))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b3, W, b4)
	a = m.M
	if q == 0 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		i = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
	i = q
	goto o
s:
	if l2 != 1 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	bW = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bW)))
	if n < 1073741824 {
		goto R
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
S:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
x:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	b1 = m.G26
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < as {
		goto T
	}
	b2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b2))) = as + 1
T:
	at = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	U = m.G5
	V = U
	e = U
	v = U
	w = at
	goto q
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
t:
	bI = m.G1
	bJ = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, N, bI+86993)
	a = m.M
	if bJ < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab != 0 {
		P = ab
		goto U
	}
	bK = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ac {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac + 1
V:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	P = ad
U:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae != 0 {
		Q = ae
		goto W
	}
	bM = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < af {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = af + 1
X:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	Q = ag
W:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		R = ah
		goto Y
	}
	bO = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ai {
		goto Z
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai + 1
Z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	R = aj
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		S = ak
		goto aa
	}
	bQ = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < al {
		goto ab
	}
	bR = m.G26
	*(*int32)(unsafe.Add(a, uint32(bR))) = al + 1
ab:
	am = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	S = am
aa:
	if l2 != 0 {
		V = R
		e = P
		v = Q
		w = S
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bS != 0 {
		V = R
		e = P
		v = Q
		w = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107136
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, t+106516, b+32)
	a = m.M
	goto e
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto t
ad:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if 1073741821 < n {
		goto x
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n + 3
	goto x
R:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if n != 1073741823 {
		goto ad
	}
	goto S
w:
	aG = Fn7158(m, W)
	a = m.M
	if aG != 0 {
		i = aG
		goto o
	}
	d = 194
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
J:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aI + 1
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	o = X
	g = Y
	aL = b + 64
	aM = 1
	goto K
z:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	d = bt
	goto a
A:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		d = E
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		d = E
		goto a
	}
	bt = E
	bu = F
	goto z
B:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		d = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		d = C
		goto a
	}
	bt = C
	bu = D
	goto z
C:
	if a3 == 0 {
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a4 + 1
	f = e
b:
	cu = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[288])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if bc == 0 {
		goto ah
	}
	cw = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, f)
	a = m.M
	bd = cw
ai:
	if 0 <= bd {
		goto aj
	}
	E = 195
	F = f
	goto A
L:
	if g == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = 194
	D = o
	goto B
N:
	ce = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[289])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aW == 0 {
		goto ak
	}
	cg = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, l)
	a = m.M
	aX = cg
al:
	if 0 <= aX {
		goto am
	}
	E = 194
	F = l
	goto A
ak:
	ch = m.Env.PyObject_SetAttr(m, c, aV, l)
	a = m.M
	aX = ch
	goto al
am:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ci = m.G26
	if e == ci {
		goto E
	}
	cj = m.G14
	if e == cj {
		goto E
	}
	ck = m.G5
	if e != ck {
		goto an
	}
E:
	cl = m.G26
	a3 = base.B2i32(e == cl)
	goto C
an:
	a0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a0 {
		a3 = a0
		goto C
	}
	d = 195
	goto a
ag:
	cm = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[290])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a6 == 0 {
		goto ao
	}
	co = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = co
ap:
	if j != 0 {
		goto aq
	}
	d = 195
	goto a
ao:
	cp = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = cp
	goto ap
aq:
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[291])))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a8 == 0 {
		goto ar
	}
	cs = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, j, a7)
	a = m.M
	h = cs
as:
	if h != 0 {
		goto at
	}
	C = 195
	D = j
	goto B
ar:
	ct = m.Env.PyObject_GetAttr(m, j, a7)
	a = m.M
	h = ct
	goto as
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = h
	goto b
ah:
	cx = m.Env.PyObject_SetAttr(m, c, bb, f)
	a = m.M
	bd = cx
	goto ai
aj:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cy = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[292])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bh == 0 {
		goto au
	}
	cA = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, v)
	a = m.M
	bi = cA
av:
	if 0 <= bi {
		goto aw
	}
	d = 196
	goto a
au:
	cB = m.Env.PyObject_SetAttr(m, c, bg, v)
	a = m.M
	bi = cB
	goto av
aw:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[293])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+76))
	if bk == 0 {
		goto ax
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, w)
	a = m.M
	bl = cE
ay:
	if 0 <= bl {
		goto az
	}
	d = 197
	goto a
ax:
	cF = m.Env.PyObject_SetAttr(m, c, bj, w)
	a = m.M
	bl = cF
	goto ay
az:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		p = bm
		goto j
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	p = bo
	goto j
}
func Fn7282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bG, b, P, Q, R, ab, bH, bI, ac, bJ, ad, bK, ae, S, af int32
	var bL, ag, bM, ah, T, ai, bN, aj, bO, ak, U, al, bP, am, bQ, an int32
	var V, bR, w, bS, bT, bU, x, ao, ap, W, aq, bV, n, bW, ar, bX int32
	var as, bY, bZ, b0, at, b1, au, X, y, d, z, A, av, c, b2, Y int32
	var b3, p, aw, B, b4, b5, b6, C, ax, ay, D, az, aA, E, aB, aC int32
	var F, aD, aE, aF, aG, b7, b8, b9, aH, g, ca, cb, G, j, aI, aJ int32
	var aK, aL, cc, aM, Z, cd, aN, k, q, r, aO, aP, aQ, l, aR, aS int32
	var aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, aZ, a0, a1, ci, cj, ck int32
	var cl, a2, a3, a4, a5, a6, cm, a7, cn, a8, co, cp, i, cq, a9, cr int32
	var ba, cs, ct, h, bb, bc, s, e, cu, bd, cv, be, cw, cx, bf, bg int32
	var bh, cy, bi, cz, bj, cA, cB, bk, bl, bm, bn, t, u, bo, bp, H int32
	var I, bq, br, bs, bt, f, bu, o, J, bv, bw, K, bx, by, L, bz int32
	var bA, N, bB, bC, O, bD, bE, v int32
	var bF, cC, cD, cE int64
	_, _ = bU, b6
	aa = 0
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	P = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	if l3 == aa {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107136
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+106516, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aF = m.G1
	Fn7155(m, aF+84474, 256, aF+2472)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		v = o
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		v = o
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		v = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	v = o
	goto d
a:
	bu = m.G1
	Fn7155(m, bu+84474, f, bu+2472)
	a = m.M
	o = 0
	goto j
o:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cb = m.G32
	if ca != cb {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
L:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[297])))
	if aM == 0 {
		goto M
	}
	k = aM
	q = G
	r = j
	aO = b + 64
	aP = 1
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
O:
	l = m.Env.PyObject_Vectorcall(m, q, aO, aP, k)
	a = m.M
	if r == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if l != 0 {
		goto P
	}
	f = 301
	goto a
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	b7 = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aG, b8)
	a = m.M
	if b9 != 0 {
		goto R
	}
	f = 301
	goto a
q:
	av = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[286])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[298])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if p == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		g = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
	g = p
	goto o
s:
	if l2 != 1 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bV = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	if n < 1073741824 {
		goto T
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
U:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
y:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	b0 = m.G26
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto V
	}
	b1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
V:
	au = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	X = m.G5
	y = X
	d = X
	z = X
	A = au
	goto q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
t:
	bH = m.G1
	bI = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bH+86993)
	a = m.M
	if bI < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac != 0 {
		S = ac
		goto W
	}
	bJ = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ad {
		goto X
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	S = ae
W:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af != 0 {
		T = af
		goto Y
	}
	bL = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ag {
		goto Z
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ag + 1
Z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	T = ah
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		U = ai
		goto aa
	}
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto ab
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
ab:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	U = ak
aa:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		V = al
		goto ac
	}
	bP = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < am {
		goto ad
	}
	bQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am + 1
ad:
	an = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	V = an
ac:
	if l2 != 0 {
		y = S
		d = T
		z = U
		A = V
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR != 0 {
		y = S
		d = T
		z = U
		A = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107136
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, w+106516, b+32)
	a = m.M
	goto e
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto t
af:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if 1073741821 < n {
		goto y
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = n + 3
	goto y
T:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	if n != 1073741823 {
		goto af
	}
	goto U
x:
	aH = Fn7158(m, Y)
	a = m.M
	if aH != 0 {
		g = aH
		goto o
	}
	f = 301
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
z:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	f = bs
	goto a
A:
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		f = H
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		f = H
		goto a
	}
	bs = H
	bt = I
	goto z
r:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		f = t
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		f = t
		goto a
	}
	bs = t
	bt = u
	goto z
B:
	if a5 == 0 {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
	e = d
b:
	cu = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[288])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if be == 0 {
		goto ah
	}
	cw = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, e)
	a = m.M
	bf = cw
ai:
	if 0 <= bf {
		goto aj
	}
	H = 302
	I = e
	goto A
ak:
	t = 301
	u = g
	goto r
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	t = 301
	u = G
	goto r
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cd = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[297])))
	if aN == Z {
		goto ak
	}
	k = aN
	q = g
	r = Z
	aO = b + 68
	aP = -2147483648
	goto N
P:
	ce = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[289])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aY == 0 {
		goto al
	}
	cg = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cg
am:
	if 0 <= aZ {
		goto an
	}
	H = 301
	I = l
	goto A
al:
	ch = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = ch
	goto am
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ci = m.G26
	if d == ci {
		goto E
	}
	cj = m.G14
	if d == cj {
		goto E
	}
	ck = m.G5
	if d != ck {
		goto ao
	}
E:
	cl = m.G26
	a5 = base.B2i32(d == cl)
	goto B
ao:
	a2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a2 {
		a5 = a2
		goto B
	}
	f = 302
	goto a
ag:
	cm = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[290])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a8 == 0 {
		goto ap
	}
	co = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	i = co
aq:
	if i != 0 {
		goto ar
	}
	f = 302
	goto a
ap:
	cp = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	i = cp
	goto aq
ar:
	cq = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[291])))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if ba == 0 {
		goto as
	}
	cs = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, i, a9)
	a = m.M
	h = cs
at:
	if h != 0 {
		goto au
	}
	t = 302
	u = i
	goto r
as:
	ct = m.Env.PyObject_GetAttr(m, i, a9)
	a = m.M
	h = ct
	goto at
au:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	if s == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
ah:
	cx = m.Env.PyObject_SetAttr(m, c, bd, e)
	a = m.M
	bf = cx
	goto ai
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cy = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[293])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bj == 0 {
		goto av
	}
	cA = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, A)
	a = m.M
	bk = cA
aw:
	if 0 <= bk {
		goto ax
	}
	f = 303
	goto a
av:
	cB = m.Env.PyObject_SetAttr(m, c, bi, A)
	a = m.M
	bk = cB
	goto aw
ax:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		o = bl
		goto j
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	o = bn
	goto j
}
func Fn7423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, bL, b, u, O, P, ao, Q, ap, R, aq, S, ar, T, as, U int32
	var at, V, au, bM, bN, av, bO, v, aw, i, ax, bP, ay, bQ, az, j int32
	var aA, bR, aB, bS, aC, k, bT, W, bU, X, bV, Y, bW, Z, w, aD int32
	var aE, x, aF, aG, aH, y, aI, aa, ab, ac, ad, aJ, ae, aK, af, aL int32
	var ag, aM, bX, z, aN, ah, bY, aO, bZ, aP, ai, b0, aQ, b1, aR, o int32
	var b2, aS, aT, b3, b4, b5, e, d, f, p, q, r, s, g, b6, b7 int32
	var b8, aU, aV, aW, A, aj, b9, ca, cb, aX, aY, cc, cd, c, aZ, a0 int32
	var ak, a1, al, ce, h, a2, cf, cg, B, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, am, be, bf, bg, bh, l, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, C, bs, bt, D, bu, bv, E, F, ch, ci, cj, G int32
	var bw, bx, H, by, bz, I, bA, bB, J, bC, bD, K, bE, bF, L, bG int32
	var bH, N, bI, bJ, bK, t int32
	var an, ck, cl, cm, cn int64
	_, _, _ = b2, b5, cj
	n = 0
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	u = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == n {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	b2 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto M
	}
	aS = o + 7696
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 4 {
		goto O
	}
	aT = 7
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, o+106516, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bK = m.G1
	Fn7312(m, bK+83358, 226, bK+3488)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, F+106516, b+32)
	a = m.M
	goto f
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto Q
	}
	b6 = m.G1
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+52915)
	a = m.M
b:
	bh = m.G1
	Fn7312(m, bh+83358, 320, bh+3488)
	a = m.M
	l = 0
z:
	if s == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if D == 0 {
		t = l
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		t = l
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		t = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = l
	goto d
r:
	Z = 0
	switch l2 + -4 {
	case 0:
		aa = n
		ab = Z
		ac = Z
		goto B
	case 1:
		aG = Z
		aH = n
		goto C
	case 2:
		aE = n
		goto D
	case 3:
		goto R
	default:
		goto L
	}
s:
	bM = m.G1
	bN = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, O, bM+86993)
	a = m.M
	if bN < 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		i = av
		goto S
	}
	bO = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[303])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	i = v
S:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax != 0 {
		j = ax
		goto U
	}
	bP = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ay {
		goto V
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay + 1
V:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	j = az
U:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA != 0 {
		k = aA
		goto W
	}
	bR = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aB {
		goto X
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aB + 1
X:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	k = aC
W:
	if 3 < uint32(l2) {
		e = k
		d = i
		f = j
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT != 0 {
		goto Y
	}
	E = l2
	goto e
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	goto s
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto t
v:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto u
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto v
x:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto w
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto x
K:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto y
Y:
	W = l2 + 1
	if W == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bU == 0 {
		E = W
		goto e
	}
	X = l2 + 2
	if X == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+X<<2)))
	if bV == 0 {
		E = X
		goto e
	}
	Y = l2 + 3
	if Y == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bW == 0 {
		E = Y
		goto e
	}
	e = k
	d = i
	f = j
	goto a
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ab != 0 {
		ah = ab
		goto ak
	}
	bX = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[303])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aN + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	ah = z
ak:
	if ac != 0 {
		ai = ac
		goto am
	}
	bY = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aO {
		goto an
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aO + 1
an:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	ai = aP
am:
	if aa != 0 {
		e = aa
		d = ah
		f = ai
		goto a
	}
	b0 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aQ {
		goto ao
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	e = aR
	d = ah
	f = ai
	goto a
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aa = aH
	ab = y
	ac = aG
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	aG = x
	aH = aE
	goto C
R:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	aE = w
	goto D
M:
	aS = o + 8377
	goto N
O:
	aT = 4
	goto P
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aV = b + 68
	aW = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[304])))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[305])))
	if aj != b9 {
		goto at
	}
	aX = 24
au:
	aY = *(*int32)(unsafe.Add(a, uint32(A+aX)))
	if aY == 0 {
		goto E
	}
	cc = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aV, -2147483646, 0)
	a = m.M
	c = cc
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if c == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		al = ak
		goto aw
	}
	a1 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	al = a1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[306])))
	if h == 0 {
		goto ax
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a2 + 1
ay:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[307])))
	B = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483647), h)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if B == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		l = bb
		goto z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	l = bd
	goto z
E:
	cd = m.Env.PyObject_VectorcallDict(m, A, aV, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto av
at:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if ca&8 == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aX = cb
	goto au
ax:
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		bf = am
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto b
	}
	bf = be
az:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, c, X, bO, e, Y, k, Z, aa, bP, K, bQ, x, ab, F, bR int32
	var bS, bT, ac, ad, bU, bV, bW, ae, i, bX, bY, L, N, af, ag, ah int32
	var ai, aj, y, p, ak, d, al, am, an, ao, O, ap, aq, bZ, b0, b1 int32
	var b2, ar, b3, P, as, at, au, b4, b5, av, aw, ax, ay, b6, Q, b7 int32
	var z, az, aA, b8, b9, ca, aB, j, cb, cc, R, S, aC, aD, aE, aF int32
	var aG, A, q, aH, b, aI, aJ, aK, aL, aM, aN, aO, cd, ce, cf, cg int32
	var aP, aQ, aR, aS, aT, aU, ch, ci, aV, cj, ck, cl, r, aW, aX, aY int32
	var cm, aZ, cn, co, a0, cp, cq, cr, s, a1, a2, cs, a3, ct, cu, a4 int32
	var a5, a6, cv, a7, G, cw, cx, cy, a8, h, cz, a9, T, cA, ba, cB int32
	var cC, n, bb, bc, cD, H, cE, cF, cG, bd, l, be, bf, bg, cH, cI int32
	var bh, cJ, cK, bi, bj, bk, bl, bm, B, bn, bo, bp, bq, cL, cM, C int32
	var br, bs, bt, bu, bv, bw, bx, t, u, v, by, bz, bA, bB, bC, bD int32
	var o, I, bE, bF, U, V, W, f, g, bG, D, E, bH, bI, w, bJ int32
	var bK, bL, bM, J int32
	_ = bT
	bN = m.G0
	c = bN - 48
	m.G0 = c
	if l3 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto m
	}
	if X == 0 {
		goto l
	}
	bO = m.G1
	Fn8727(m, bO+87380, l3)
	a = m.M
m:
	ac = m.G1
	Fn8586(m, ac+87361, 599, ac+1614)
	a = m.M
	J = 0
c:
	m.G0 = c + 48
	return J
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto n
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		J = w
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		J = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	J = w
	goto c
d:
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		w = E
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		w = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = E
	goto b
a:
	bG = m.G1
	Fn8586(m, bG+87361, g, bG+1614)
	a = m.M
	D = f
	E = 0
	goto d
e:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = V
	g = W
	goto a
o:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if bE <= 1073741823 {
		goto M
	}
	f = o
	g = I
	goto a
f:
	f = d
	g = 605
	goto a
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	if aR == 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = m.G9
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[310])))
	if aU == ch {
		goto N
	}
	cj = m.G10
	if aU != cj {
		goto O
	}
N:
	ck = Fn8747(m, b, aV)
	a = m.M
	r = ck
P:
	aW = 608
	if r == 0 {
		f = b
		g = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	cm = m.G5
	if r == cm {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = m.G9
	co = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[311])))
	if aZ == cn {
		goto R
	}
	cp = m.G10
	if aZ != cp {
		goto S
	}
R:
	cq = Fn8747(m, b, a0)
	a = m.M
	s = cq
T:
	if s == 0 {
		f = b
		g = aW
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cs = m.G5
	if s != cs {
		goto r
	}
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	a4 = m.Env.PyObject_VectorcallMethod(m, cu, c+32, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if a4 != 0 {
		D = b
		E = a4
		goto d
	}
	f = b
	g = 609
	goto a
g:
	aQ = m.G1
	Fn8586(m, aQ+87361, 602, aQ+1614)
	a = m.M
	w = 0
	goto b
h:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G32
	if bX == bY {
		goto V
	}
	aj = c + 36
	y = i
	p = 0
	ak = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	d = Fn8572(m, y, aj, ak)
	a = m.M
	if p == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if d == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		aq = O
		goto X
	}
	ap = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
X:
	bZ = m.G26
	if d == bZ {
		goto w
	}
	b0 = m.G14
	if d == b0 {
		goto w
	}
	b1 = m.G5
	if d != b1 {
		goto Y
	}
w:
	b2 = m.G26
	P = aq
	as = base.B2i32(d != b2)
Z:
	if 1073741823 < P {
		goto x
	}
	at = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if as != 0 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	av = m.Env.PyObject_VectorcallMethod(m, b5, c+32, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if av == 0 {
		goto ac
	}
	D = d
	E = av
	goto d
ad:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto ae
	}
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, ad, bV)
	a = m.M
	if bW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ae = Fn8582(m, K)
	a = m.M
	if ae == 0 {
		goto g
	}
	i = ae
	goto h
l:
	if l2 != 2 {
		goto af
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
ag:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
ah:
	aa = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[308])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[309])))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bP, K, bQ)
	a = m.M
	if x == 0 {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		i = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	i = x
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 87380
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 29060
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, F+106516, c)
	a = m.M
	goto m
V:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto z
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aj = c + 32
	y = L
	p = N
	ak = 2
	goto W
Y:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		o = d
		I = 602
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	P = b3
	as = base.B2i32(ar == 0)
	goto Z
aa:
	ay = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[308])))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[314])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Q, b7)
	a = m.M
	if z == 0 {
		goto ak
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		j = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
	j = z
A:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = m.G32
	if cb == cc {
		goto al
	}
	aG = c + 36
	A = j
	q = 0
	aH = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	b = Fn8572(m, A, aG, aH)
	a = m.M
	if q == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if b == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cd = m.G26
	if b == cd {
		goto D
	}
	ce = m.G14
	if b == ce {
		goto D
	}
	cf = m.G5
	if b != cf {
		goto ao
	}
D:
	cg = m.G26
	aR = base.B2i32(b == cg)
	goto p
ac:
	f = d
	g = 603
	goto a
ak:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ap
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aA, b9)
	a = m.M
	if ca == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aB = Fn8582(m, Q)
	a = m.M
	if aB == 0 {
		goto f
	}
	j = aB
	goto A
al:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto E
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	aG = c + 32
	A = R
	q = S
	aH = 2
	goto am
ao:
	aP = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= aP {
		aR = aP
		goto p
	}
	o = b
	I = 605
	goto o
r:
	cv = m.G1
	a7 = 612
	G = m.Env.PyObject_Repr(m, k)
	a = m.M
	if G == 0 {
		f = b
		g = a7
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[315])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cy = m.G33
	if cx == cy {
		h = G
		goto as
	}
	a8 = Fn8723(m, G, cw)
	a = m.M
	if a8 == 0 {
		f = b
		g = a7
		goto a
	}
	h = a8
as:
	cz = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[316])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if ba == 0 {
		goto at
	}
	cB = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, T, a9)
	a = m.M
	n = cB
au:
	bb = 613
	bc = 0
	if n != 0 {
		goto av
	}
	t = 0
	u = bb
	v = bc
F:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if v == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if t == 0 {
		f = b
		g = u
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		f = b
		g = u
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD == 0 {
		U = t
		V = b
		W = u
		goto e
	}
	f = b
	g = u
	goto a
O:
	cl = m.Env.PyObject_GetItem(m, b, aV)
	a = m.M
	r = cl
	goto P
S:
	cr = m.Env.PyObject_GetItem(m, b, a0)
	a = m.M
	s = cr
	goto T
at:
	cC = m.Env.PyObject_GetAttr(m, T, a9)
	a = m.M
	n = cC
	goto au
av:
	cD = m.G1
	H = m.Env.PyObject_Repr(m, n)
	a = m.M
	if H == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[315])))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = m.G33
	if cF == cG {
		l = H
		goto aw
	}
	bd = Fn8723(m, H, cE)
	a = m.M
	if bd == 0 {
		goto H
	}
	l = bd
aw:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bj = 25
	bk = 31
	bl = 2
	bm = 7
	B = Fn8724(m, c+32, 4, cJ+cK+45, bi<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bi)>>(uint(bl)%32))&bm|(bh<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bh)>>(uint(bl)%32))&bm))
	a = m.M
	if B != 0 {
		goto ax
	}
	t = l
	u = 612
	v = bc
	goto F
H:
	t = 0
	u = bb
	v = n
	goto F
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	C = Fn8572(m, cM, c+28, -2147483647)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bt = 611
	if C == 0 {
		f = b
		g = bt
		goto a
	}
	bu = 0
	Fn8618(m, C, bu, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		f = b
		g = bt
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	bx = 611
	if bw == 0 {
		U = C
		V = b
		W = bx
		goto e
	}
	f = b
	g = bx
	goto a
M:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		f = o
		g = I
		goto a
	}
	U = o
	V = o
	W = I
	goto e
}
func Fn10225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ag, bF, z, ah, J, ai, K, aj, L, bG, bH, N, ak, O int32
	var al, A, bI, bJ, bK, P, bL, bM, am, Q, R, an, bN, ao, ap, S int32
	var p, q, bO, bP, bQ, bR, aq, i, e, ar, as, at, bS, bT, j, au int32
	var av, bU, bV, aw, ax, bW, bX, bY, ay, bZ, az, aA, T, b0, U, aB int32
	var b1, b2, aC, V, aD, b3, b4, aE, aF, aG, aH, aI, d, b5, aJ, b6 int32
	var aK, b7, b8, k, aL, aM, b9, ca, c, aN, W, aO, aP, aQ, cb, aR int32
	var cc, aS, cd, ce, l, B, aT, aU, r, n, s, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, cf, a4, cg, a5, ch, ci, a6, C, a7, cj, ck, cl int32
	var cm, a8, a9, ba, bb, X, cn, co, o, cp, cq, Y, Z, bc, bd, be int32
	var bf, aa, u, bg, bh, cr, cs, v, bi, bj, ab, bk, bl, bm, bn, ac int32
	var ad, f, g, h, bo, t, ae, af, bp, bq, br, bs, D, w, bt, bu int32
	var E, bv, bw, F, bx, by, x, G, ct, cu, cv, H, bz, bA, I, bB int32
	var bC, bD, y int32
	var cw int64
	var cx float64
	_, _ = bK, cv
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	cw = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto m
	}
	ah = l1 + l2<<2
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 78039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29060
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106516, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bD = m.G1
	Fn10030(m, bD+78014, 750, bD+1036)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 78039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, G+106516, b+32)
	a = m.M
	goto c
H:
	x = p + 2
	goto b
I:
	x = p + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
J:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
K:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto L
	}
	bU = m.G5
	if j == bU {
		goto p
	}
	bV = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[322])))
	if e == aw {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G27
	if ax != bW {
		goto M
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = bX & 1
q:
	if T == 0 {
		goto N
	}
p:
	b0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[323])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[323])))
	aC = b2
O:
	t = 0
	ae = aC
	af = e
r:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if t == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	D = af
	w = ae
P:
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		y = w
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		y = w
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		y = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = w
	goto e
u:
	am = (2 - l2) & 3
	if am == 0 {
		S = l2
		goto Q
	}
	Q = l2
	R = b + 72 + l2<<2
	an = am
R:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if bN == 0 {
		x = Q
		goto b
	}
	ao = Q + 1
	ap = an + -1
	if ap != 0 {
		Q = ao
		R = R + 4
		an = ap
		goto R
	}
	S = ao
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = S
	q = b + 72 + S<<2
S:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO == 0 {
		x = p
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bP != 0 {
		goto T
	}
	x = p + 1
	goto b
E:
	P = 0
	bL = m.G1
	bM = Fn10131(m, l3, ah, b+56, P, b+72, l2, z, bL+78039, P)
	a = m.M
	if bM < P {
		goto c
	}
	goto u
m:
	if l2 != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto f
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = 0
	bG = m.G1
	bH = Fn10131(m, l3, ah, b+56, L, b+72, l2, z, bG+78039, L)
	a = m.M
	if bH < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bQ == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bR == 0 {
		goto I
	}
	aq = p + 4
	if aq != 2 {
		p = aq
		q = q + 16
		goto S
	}
	goto f
a:
	bo = m.G1
	Fn10030(m, bo+78014, h, bo+1036)
	a = m.M
	t = f
	ae = 0
	af = g
	goto r
N:
	V = 0
	aD = 756
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[322])))
	aE = Fn10169(m, b4, e)
	a = m.M
	if V <= aE {
		goto Y
	}
	f = V
	g = e
	h = aD
	goto a
L:
	aA = m.G1
	Fn10030(m, aA+78014, 753, aA+1036)
	a = m.M
	D = e
	w = 0
	goto P
M:
	bY = m.G25
	if ax == bY {
		cx = *(*float64)(unsafe.Add(a, uint32(e)+8))
		T = base.F64_eq(cx, float64(0))
		goto q
	}
	ay = 0
	bZ = m.Env.PyObject_RichCompare(m, e, aw, int32(2))
	a = m.M
	az = Fn10150(m, bZ)
	a = m.M
	if ay <= az {
		T = az
		goto q
	}
	f = ay
	g = e
	h = 754
	goto a
Y:
	if aE == 0 {
		goto v
	}
	aF = Fn10200(m, e, j)
	a = m.M
	if 0 <= aF {
		goto Z
	}
	f = 0
	g = e
	h = aD
	goto a
g:
	b5 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[324])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aK == 0 {
		goto aa
	}
	b7 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	k = b7
ab:
	aL = 758
	if k == 0 {
		f = V
		g = d
		h = aL
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto k
	}
	W = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		aP = W
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO
ad:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if c != 0 {
		goto ae
	}
	f = 0
	g = d
	h = aL
	goto a
v:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		d = j
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		d = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = j
	goto g
Z:
	if aF == 0 {
		goto v
	}
	d = e
	goto g
aa:
	b8 = m.Env.PyObject_GetAttr(m, i, aJ)
	a = m.M
	k = b8
	goto ab
ae:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[326])))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto ag
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	l = cd
ah:
	B = 759
	if l == 0 {
		f = c
		g = d
		h = B
		goto a
	}
	aT = 0
	aU = m.Env.PyObject_Size(m, c)
	a = m.M
	if aU == -1 {
		s = aT
		goto w
	}
	r = m.Env.PyLong_FromSsize_t(m, aU)
	a = m.M
	if r == 0 {
		s = aT
		goto w
	}
	n = Fn10185(m, l, r, 1)
	a = m.M
	if n != 0 {
		goto ai
	}
	s = r
w:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if s == 0 {
		f = c
		g = d
		h = B
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		f = c
		g = d
		h = B
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	aZ = 759
	if aY == 0 {
		ac = aZ
		ad = s
		goto l
	}
	f = c
	g = d
	h = aZ
	goto a
ag:
	ce = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	l = ce
	goto ah
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = c
	g = d
	h = ac
	goto a
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	cf = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[326])))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if a5 == 0 {
		goto aj
	}
	ch = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, i, a4, n)
	a = m.M
	a6 = ch
ak:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if a6 < 0 {
		goto al
	}
	if 1073741823 < C {
		goto A
	}
	a7 = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cj = m.G26
	if c == cj {
		goto B
	}
	ck = m.G14
	if c == ck {
		goto B
	}
	cl = m.G5
	if c != cl {
		goto am
	}
B:
	cm = m.G26
	bb = base.B2i32(c == cm)
an:
	if bb != 0 {
		goto ao
	}
	X = 761
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[327])))
	o = Fn10011(m, co)
	a = m.M
	if o == 0 {
		f = c
		g = d
		h = X
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G32
	if cp == cq {
		goto ap
	}
	aa = 0
	u = o
	bg = b + 60
	bh = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	v = Fn10014(m, u, bg, bh, 0)
	a = m.M
	Fn9997(m, aa)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if v == 0 {
		f = c
		g = d
		h = X
		goto a
	}
	ab = 0
	Fn10067(m, v, ab, ab, ab)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		f = c
		g = d
		h = X
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	bm = 761
	if bl == 0 {
		ac = bm
		ad = v
		goto l
	}
	f = c
	g = d
	h = bm
	goto a
aj:
	ci = m.Env.PyObject_SetAttr(m, i, a4, n)
	a = m.M
	a6 = ci
	goto ak
al:
	if 1073741823 < C {
		f = c
		g = d
		h = B
		goto a
	}
	a9 = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	ba = 759
	if a9 != 0 {
		f = c
		g = d
		h = ba
		goto a
	}
	ac = ba
	ad = n
	goto l
am:
	a8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a8 {
		bb = a8
		goto an
	}
	f = c
	g = d
	h = 760
	goto a
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ar:
	t = c
	ae = c
	af = d
	goto r
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc + 1
as:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	aa = Z
	u = Y
	bg = b + 56
	bh = 2
	goto aq
}
func Fn10264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, ap, bW, H, aq, W, ar, X, as, Y, bX, bY, Z, at, aa int32
	var au, I, bZ, b0, b1, ab, b2, b3, av, ac, ad, aw, b4, ax, ay, ae int32
	var q, r, b5, b6, b7, b8, az, aA, aB, b9, af, ca, A, aC, aD, cb int32
	var cc, cd, aE, h, ce, aF, cf, aG, cg, ch, i, ag, aH, aI, ci, cj int32
	var ah, ai, aJ, aK, aL, aM, s, aN, B, aO, aP, c, aQ, aR, aS, aT int32
	var ck, cl, cm, cn, aU, aV, co, cp, d, cq, aW, aj, J, cr, cs, ct int32
	var aX, e, cu, aY, cv, aZ, cw, cx, k, a0, t, a1, a2, cy, K, cz int32
	var cA, cB, a3, j, a4, a5, ak, cC, cD, cE, a6, cF, cG, a7, a8, a9 int32
	var ba, bb, C, bc, bd, be, bf, cH, cI, al, am, bg, bh, bi, bj, an int32
	var bk, bl, D, E, bm, bn, bo, bp, bq, ao, br, bs, bt, bu, bv, bw int32
	var bx, u, v, w, x, by, bz, L, N, O, P, Q, bA, bB, l, n int32
	var o, p, bC, bD, bE, bF, bG, bH, bI, f, g, bJ, y, z, bK, bL int32
	var R, bM, bN, S, bO, bP, F, T, cJ, cK, cL, U, bQ, bR, V, bS int32
	var bT, bU, G int32
	var cM int64
	_, _ = b1, cL
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 56947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29060
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+106516, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bU = m.G1
	Fn10030(m, bU+56920, 1338, bU+1036)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 56947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29060
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+106516, b+32)
	a = m.M
	goto d
K:
	F = q + 2
	goto b
L:
	F = q + 3
	goto b
g:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[330])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[331])))
	ca = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b9, af, ca)
	a = m.M
	if A == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		h = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	h = A
q:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[332])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto N
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, h, aF)
	a = m.M
	i = cg
O:
	if i != 0 {
		goto P
	}
	ag = 0
	L = h
	N = ag
	O = ag
	P = 1341
	Q = ag
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
i:
	if p == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if l == 0 {
		f = n
		g = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		f = n
		g = o
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		f = n
		g = o
		goto a
	}
	bG = l
	bH = n
	bI = o
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	g = bI
a:
	bJ = m.G1
	Fn10030(m, bJ+56920, g, bJ+1036)
	a = m.M
	y = 0
	z = f
r:
	if z == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		G = y
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		G = y
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		G = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = y
	goto f
s:
	av = (2 - l2) & 3
	if av == 0 {
		ae = l2
		goto S
	}
	ac = l2
	ad = b + 64 + l2<<2
	aw = av
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b4 == 0 {
		F = ac
		goto b
	}
	ax = ac + 1
	ay = aw + -1
	if ay != 0 {
		ac = ax
		ad = ad + 4
		aw = ay
		goto T
	}
	ae = ax
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ae
	r = b + 64 + ae<<2
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		F = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto V
	}
	F = q + 1
	goto b
H:
	ab = 0
	b2 = m.G1
	b3 = Fn10131(m, l3, aq, b+80, ab, b+64, l2, H, b2+56947, ab)
	a = m.M
	if b3 < ab {
		goto d
	}
	goto s
o:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	bX = m.G1
	bY = Fn10131(m, l3, aq, b+80, Y, b+64, l2, H, bX+56947, Y)
	a = m.M
	if bY < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto p
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	az = q + 4
	if az != 2 {
		q = az
		r = r + 16
		goto U
	}
	goto g
m:
	f = 0
	g = 1341
	goto a
M:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aa
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aE = Fn10033(m, af)
	a = m.M
	if aE == 0 {
		goto m
	}
	h = aE
	goto q
N:
	ch = m.Env.PyObject_GetAttr(m, h, aF)
	a = m.M
	i = ch
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G32
	if ci == cj {
		goto ab
	}
	s = 0
	aN = b + 84
	B = i
	aO = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	aP = 0
	c = Fn10014(m, B, aN, aO, aP)
	a = m.M
	if s == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if c == 0 {
		goto m
	}
	ck = m.G26
	if c == ck {
		goto v
	}
	cl = m.G14
	if c == cl {
		goto v
	}
	cm = m.G5
	if c != cm {
		goto ad
	}
v:
	cn = m.G26
	aV = base.B2i32(c == cn)
ae:
	if aV == 0 {
		goto af
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[333])))
	d = Fn10011(m, cp)
	a = m.M
	if d != 0 {
		goto ag
	}
	f = c
	g = 1343
	goto a
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	s = ai
	aN = b + 80
	B = ah
	aO = 2
	goto ac
ad:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto ae
	}
	f = c
	g = 1342
	goto a
c:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if u == 0 {
		l = v
		n = c
		o = w
		p = x
		goto i
	}
	L = u
	N = v
	O = c
	P = w
	Q = x
	goto Q
y:
	bx = 0
	u = bx
	v = bx
	w = aW
	x = aj
	goto c
z:
	u = e
	v = t
	w = 1344
	x = 0
	goto c
af:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		y = bu
		z = c
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	y = bw
	z = c
	goto r
ag:
	cq = m.G1
	aW = 1343
	aj = 0
	J = m.Env.PyObject_Repr(m, aB)
	a = m.M
	if J == aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[334])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G33
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn10133(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[335])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aZ == 0 {
		goto ak
	}
	cw = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	k = cw
al:
	if k != 0 {
		goto am
	}
	u = e
	v = 0
	w = 1344
	x = aj
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	k = cx
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = 0
	t = Fn10014(m, k, b+80|4, -2147483648, a0)
	a = m.M
	if t == 0 {
		u = e
		v = a0
		w = 1344
		x = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cy = m.G1
	K = m.Env.PyObject_Repr(m, t)
	a = m.M
	if K == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[334])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G33
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn10133(m, K, cz)
	a = m.M
	if a3 == 0 {
		goto z
	}
	j = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = 25
	a9 = 31
	ba = 2
	bb = 7
	C = Fn10134(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
	a = m.M
	if C == 0 {
		u = e
		v = 0
		w = aW
		x = j
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G32
	if cH == cI {
		goto ao
	}
	an = 0
	bk = -2147483647
	bl = b + 76
	D = d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn10014(m, D, bl, bk, 0)
	a = m.M
	Fn9997(m, an)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bq = 1343
	if E == 0 {
		f = c
		g = bq
		goto a
	}
	ao = 0
	Fn10067(m, E, ao, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = c
		g = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = 1343
	if bs != 0 {
		f = c
		g = bt
		goto a
	}
	bG = E
	bH = c
	bI = bt
	goto R
ao:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	an = am
	bk = 2
	bl = b + 72
	D = al
	goto ap
}
func Fn10946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bO, b, c, bP, bQ, an, bR, bS, bT, bU, ao, bV, bW, ap, bX, bY int32
	var bZ, b0, g, v, w, aq, ar, b1, b2, B, as, at, au, av, J, W int32
	var b3, b4, b5, aw, ax, b6, b7, x, ay, az, aA, aB, b8, aC, aD, K int32
	var X, b9, ca, cb, aE, aF, cc, cd, n, aG, aH, ce, aI, cf, cg, aJ int32
	var ch, ci, aK, aL, L, cj, aM, aN, Y, ck, cl, aO, aP, Z, d, C int32
	var h, cm, cn, aQ, co, aa, aR, ab, aS, aT, ac, ad, aU, aV, cp, cq int32
	var cr, aW, aX, aY, aZ, a0, D, a1, N, a2, a3, y, a4, a5, cs, ct int32
	var e, a6, a7, ae, af, cu, cv, cw, cx, a8, a9, q, ba, z, bb, bc int32
	var cy, cz, o, bd, be, E, ag, r, O, bf, bg, F, cA, cB, cC, cD int32
	var bh, bi, bj, A, bk, bl, cE, cF, bm, bn, bo, ah, bp, bq, br, cG int32
	var ai, cH, G, bs, bt, cI, cJ, cK, bu, i, cL, cM, H, I, bv, bw int32
	var aj, ak, bx, by, p, s, P, Q, cN, cO, bz, bA, bB, bC, bD, bE int32
	var bF, bG, R, bH, bI, j, k, l, S, T, U, bJ, bK, t, u, bL int32
	var bM, f, al, cP, bN, V, am int32
	bO = m.G0
	b = bO - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bP {
	case 0:
		goto J
	case 1:
		goto K
	default:
		am = 0
	}
n:
	m.G0 = b + 16
	return am
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10753(m, l0)
	a = m.M
	am = V
	goto n
a:
	al = 0
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cP == al {
		V = al
		goto d
	}
	bN = m.G1
	Fn10943(m)
	a = m.M
	Fn10742(m, bN+79233, f, bN+3421)
	a = m.M
	V = al
	goto d
e:
	if u == 0 {
		f = t
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		f = t
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
	goto a
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		t = S
		u = U
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		t = S
		u = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = S
	u = U
	goto e
b:
	if k == 0 {
		t = j
		u = l
		goto e
	}
	S = j
	T = k
	U = l
	goto o
p:
	j = 133
	k = d
	l = 0
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	am = bA
	goto n
q:
	j = 133
	k = bF
	l = bG
	goto b
h:
	h = Z
i:
	if C != 0 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != cn {
		goto N
	}
	if aQ <= h {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(co+h<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR < 1073741824 {
		aT = aR
		ac = aa
		goto r
	}
	ad = aa
s:
	D = h + 1
	a1 = ad
O:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	if N == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a4 + 1
P:
	a5 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	e = m.Env.PyObject_VectorcallMethod(m, ct, b+4, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ae = 0
	af = 129
	if e == ae {
		j = af
		k = d
		l = ae
		goto b
	}
	cu = m.G26
	if e == cu {
		goto u
	}
	cv = m.G14
	if e == cv {
		goto u
	}
	cw = m.G5
	if e != cw {
		goto Q
	}
u:
	cx = m.G26
	a9 = base.B2i32(e == cx)
R:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9 == 0 {
		goto S
	}
	if 1073741823 < q {
		goto v
	}
	ba = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
T:
	bc = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	o = m.Env.PyObject_VectorcallMethod(m, cz, b+4, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if o == 0 {
		j = af
		k = d
		l = ae
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		r = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
	if E == 1073741823 {
		r = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E == 0 {
		ag = o
		goto x
	}
	r = o
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if O == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cA = m.G26
	if F == cA {
		goto y
	}
	cB = m.G14
	if F == cB {
		goto y
	}
	cC = m.G5
	if F != cC {
		goto U
	}
y:
	cD = m.G26
	bj = base.B2i32(F == cD)
V:
	if bj == 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bk + 1
X:
	bl = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bm = m.Env.PyObject_VectorcallMethod(m, cF, b+4, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if bm != 0 {
		goto Y
	}
	j = 131
	k = d
	l = 0
	goto b
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		f = v
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = v
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	if l2 == Y {
		bF = aN
		bG = Y
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = cl
	d = aN
	C = ck
	goto h
J:
	bQ = m.G5
	if l2 == bQ {
		goto aa
	}
	an = 124
	if l2 == 0 {
		f = an
		goto a
	}
	bR = m.G1
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.Env.PyErr_SetString(m, bT, bR+38801)
	a = m.M
	f = an
	goto a
aa:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[344])))
	bV = m.G33
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == 0 {
		goto ab
	}
	bX = m.G33
	bY = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, bX, ao)
	a = m.M
	g = bY
ac:
	v = 126
	if g == 0 {
		f = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
ad:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+4, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if B == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	au = b + 8
	av = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[346])))
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[347])))
	if W != b3 {
		goto ae
	}
	aw = 24
af:
	ax = *(*int32)(unsafe.Add(a, uint32(J+aw)))
	if ax == 0 {
		goto B
	}
	b6 = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, au, -2147483646, 0)
	a = m.M
	x = b6
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto D
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if x == 0 {
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	aC = b + 8
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[348])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[347])))
	if X != b9 {
		goto ah
	}
	aE = 24
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(K+aE)))
	if aF == 0 {
		goto E
	}
	cc = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aC, -2147483646, 0)
	a = m.M
	n = cc
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if n == 0 {
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	ce = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aI {
		goto ak
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aI + 1
ak:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = m.G11
	if aJ == ch {
		goto al
	}
	ci = m.G13
	if aJ != ci {
		goto am
	}
al:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		aL = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
	aL = 0
an:
	Z = aL
	d = n
	C = 0
	goto h
ab:
	bZ = m.G33
	b0 = m.Env.PyObject_GetAttr(m, bZ, ao)
	a = m.M
	g = b0
	goto ac
B:
	b7 = m.Env.PyObject_VectorcallDict(m, J, au, int32(-2147483646), int32(0))
	a = m.M
	x = b7
	goto ag
ae:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if b4&8 == 0 {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aw = b5
	goto af
E:
	cd = m.Env.PyObject_VectorcallDict(m, K, aC, int32(-2147483646), int32(0))
	a = m.M
	n = cd
	goto aj
ah:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if ca&8 == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aE = cb
	goto ai
am:
	L = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if L == 0 {
		f = 128
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	if aM != 0 {
		Z = -1
		d = L
		C = aM
		goto h
	}
	S = 128
	T = L
	U = 0
	goto o
W:
	br = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[349])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[350])))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ai, cH)
	a = m.M
	if G == 0 {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		i = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
	i = G
G:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ap
	}
	p = 0
	s = i
	P = -2147483646
	Q = b + 8
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	bz = 0
	bA = Fn10734(m, s, Q, P, bz)
	a = m.M
	if p == bz {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if bA != 0 {
		goto L
	}
	bF = d
	bG = 0
	goto q
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		V = aY
		goto d
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	V = a0
	goto d
M:
	aU = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aU != 0 {
		D = h
		a1 = aU
		goto O
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto f
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn10765(m, aV, cq)
	a = m.M
	if cr != 0 {
		goto aq
	}
	j = 128
	k = d
	l = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
	ad = ac
	goto s
N:
	if aQ <= h {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		ad = ab
		goto s
	}
	aT = aS
	ac = ab
	goto r
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
Q:
	a8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto R
	}
	j = af
	k = d
	l = e
	goto b
x:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	r = ag
	goto c
S:
	if 1073741823 < q {
		r = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		r = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		r = e
		goto c
	}
	ag = e
	goto x
U:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if bh <= bi {
		bj = bi
		goto V
	}
	j = 130
	k = d
	l = bh
	goto b
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		h = D
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq
	if bq != 0 {
		h = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = D
	goto i
ao:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto ar
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bt, cJ)
	a = m.M
	if cK == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bu = Fn10749(m, ai)
	a = m.M
	if bu == 0 {
		goto p
	}
	i = bu
	goto G
ap:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
at:
	aj = 3
	ak = b + 4
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		p = I
		s = H
		P = aj
		Q = ak
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		p = I
		s = H
		P = aj
		Q = ak
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = I
	s = H
	P = aj
	Q = ak
	goto l
}
func Fn11017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bM, b, ad, H, I, ae, J, af, K, ag, L, bN, bO, ah, bP int32
	var ai, bQ, aj, N, ak, bR, al, bS, am, O, bT, v, bU, bV, bW, w int32
	var an, ao, x, ap, aq, y, ar, P, Q, R, as, bX, at, bY, au, S int32
	var bZ, av, b0, aw, f, d, ax, b1, b2, b3, T, b4, p, ay, l, b5 int32
	var az, aA, aB, b6, b7, b8, z, aC, aD, A, aE, aF, aG, aH, b9, ca int32
	var cb, aI, g, cc, cd, U, V, aJ, aK, aL, aM, aN, aO, q, n, aP int32
	var c, aQ, aR, aS, aT, ce, cf, cg, ch, aU, aV, aW, aX, ci, W, cj int32
	var r, aY, aZ, ck, cl, cm, a0, a1, a2, a3, h, cn, co, X, Y, a4 int32
	var a5, a6, a7, o, a8, s, a9, ba, bb, bc, bd, be, bf, j, cp, bg int32
	var cq, bh, cr, cs, bi, bj, bk, ct, cu, cv, cw, bl, bm, cx, cy, bn int32
	var bo, Z, bp, bq, aa, i, cz, br, cA, bs, cB, cC, bt, bu, bv, ab int32
	var bw, cD, cE, cF, cG, bx, cH, by, cI, cJ, bz, bA, bB, B, C, bC int32
	var bD, e, bE, cK, D, ac, bF, k, E, bG, bH, F, bI, bJ, G, bK int32
	var bL, t int32
	var cL, cM int64
	_, _, _, _ = bW, b5, b8, cF
	u = 0
	bM = m.G0
	b = bM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ad = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == u {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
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
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70630
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	az = l + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto N
	}
	aA = 3
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto P
	}
	aB = l + 29060
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+106516, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aG = m.G1
	Fn10742(m, aG+70592, 599, aG+3421)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		t = k
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		t = k
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = k
	goto d
u:
	if 1073741823 < ac {
		k = D
		goto b
	}
	bF = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		k = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = D
	goto b
a:
	bE = m.G1
	Fn10742(m, bE+70592, e, bE+3421)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	D = 0
	ac = cK
	goto u
v:
	if aW == 0 {
		goto R
	}
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[349])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[354])))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ci, W, cj)
	a = m.M
	if r == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		h = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	h = r
w:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = m.G32
	if cn == co {
		goto T
	}
	o = 0
	a8 = b + 84
	s = h
	a9 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	ba = 0
	bb = Fn10734(m, s, a8, a9, ba)
	a = m.M
	if o == ba {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if bb != 0 {
		j = bb
		goto l
	}
	e = 601
	goto a
m:
	aV = m.G1
	Fn10742(m, aV+70592, 600, aV+3421)
	a = m.M
	k = 0
	goto b
n:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto V
	}
	aN = -2147483647
	aO = b + 84
	q = g
	n = 0
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aP = 0
	c = Fn10734(m, q, aO, aN, aP)
	a = m.M
	if n == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if c == 0 {
		goto m
	}
	ce = m.G26
	if f == ce {
		goto z
	}
	cf = m.G14
	if f == cf {
		goto z
	}
	cg = m.G5
	if f != cg {
		goto X
	}
z:
	ch = m.G26
	aW = base.B2i32(f == ch)
	goto v
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Z
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aH, ca)
	a = m.M
	if cb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn10749(m, T)
	a = m.M
	if aI == 0 {
		goto m
	}
	g = aI
	goto n
e:
	ax = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[349])))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[353])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b3, T, b4)
	a = m.M
	if p == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		g = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	g = p
	goto n
q:
	switch l2 + -1 {
	case 0:
		P = 0
		Q = u
		goto A
	case 1:
		aq = u
		goto B
	case 2:
		goto aa
	default:
		goto K
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	L = 0
	bN = m.G1
	bO = Fn10931(m, l3, l1+l2<<2, b+80, L, b+96, l2, H, bN+70630, L)
	a = m.M
	if bO < L {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		N = ah
		goto ab
	}
	bP = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ai {
		goto ac
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ai + 1
ac:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	N = aj
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		O = ak
		goto ad
	}
	bR = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < al {
		goto ae
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = al + 1
ae:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	O = am
ad:
	if l2 != 0 {
		f = N
		d = O
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bT != 0 {
		f = N
		d = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 70630
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 107136
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, v+106516, b+48)
	a = m.M
	goto f
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto r
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto s
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto t
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto aj
	}
	bX = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < at {
		goto ak
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	S = au
aj:
	if Q != 0 {
		f = S
		d = Q
		goto e
	}
	bZ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto al
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
al:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	f = S
	d = aw
	goto e
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	P = y
	Q = aq
	goto A
aa:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aq = x
	goto B
L:
	az = l + 8377
	goto M
N:
	aA = 1
	goto O
P:
	aB = l + 107136
	goto Q
V:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aN = 2
	aO = b + 80
	q = U
	n = V
	goto W
X:
	aU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aU {
		aW = aU
		goto v
	}
	e = 601
	goto a
l:
	cp = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[355])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if bh == 0 {
		goto aq
	}
	cr = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, j)
	a = m.M
	bi = cr
ar:
	if 0 <= bi {
		goto as
	}
	B = j
	C = 601
at:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		e = C
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = C
	goto a
R:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		j = a1
		goto l
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	j = a3
	goto l
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto D
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto au
	}
	e = 601
	goto a
D:
	a0 = Fn10749(m, W)
	a = m.M
	if a0 != 0 {
		h = a0
		goto w
	}
	e = 601
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
T:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a5 + 1
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	o = Y
	a8 = b + 80
	s = X
	a9 = 2
	goto U
aq:
	cs = m.Env.PyObject_SetAttr(m, c, bg, j)
	a = m.M
	bi = cs
	goto ar
as:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ct = m.G26
	if d == ct {
		goto G
	}
	cu = m.G14
	if d == cu {
		goto G
	}
	cv = m.G5
	if d != cv {
		goto ax
	}
G:
	cw = m.G26
	bm = base.B2i32(d == cw)
ay:
	if bm == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G27
	if cx != cy {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn < 1073741824 {
		bq = bn
		aa = d
		goto H
	}
	i = d
p:
	cz = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[356])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bs == 0 {
		goto aB
	}
	cB = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, i)
	a = m.M
	bt = cB
aC:
	if 0 <= bt {
		goto aD
	}
	B = i
	C = 602
	goto at
ax:
	bl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto ay
	}
	e = 602
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
	i = aa
	goto p
az:
	Z = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		i = Z
		goto p
	}
	bq = bp
	aa = Z
	goto H
aA:
	bo = m.Env.PyNumber_Long(m, d)
	a = m.M
	if bo != 0 {
		i = bo
		goto p
	}
	e = 602
	goto a
aB:
	cC = m.Env.PyObject_SetAttr(m, c, br, i)
	a = m.M
	bt = cC
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ab != 0 {
		goto aE
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 59317
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bw+67619, b+32)
	a = m.M
aF:
	e = 603
	goto a
aE:
	cG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[357])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if by == 0 {
		goto aG
	}
	cI = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, ab)
	a = m.M
	bz = cI
aH:
	if bz < 0 {
		goto aF
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA <= 1073741823 {
		goto aI
	}
	k = c
	goto b
aG:
	cJ = m.Env.PyObject_SetAttr(m, c, bx, ab)
	a = m.M
	bz = cJ
	goto aH
aI:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	D = c
	ac = bB
	goto u
}
