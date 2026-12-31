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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 107423
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+106803, b+48)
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
	ct = m.Env.PyErr_Format(m, cs, cq+71830, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w + 107423
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+106803, b+80)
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
	bV = m.Env.PyErr_Format(m, bU, bS+107203, b+16)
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
	cj = m.Env.PyErr_Format(m, ci, cg+107203, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 44100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29060
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+106803, b)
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
	Fn1332(m, bK+44073, 298, bK+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 44100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+106803, b+32)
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
	bS = Fn1408(m, l3, ag, b+80, S, b+64, l2, A, bR+44100, S)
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
	bN = Fn1408(m, l3, ag, b+80, O, b+64, l2, A, bM+44100, O)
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
	Fn1332(m, bx+44073, d, bx+2799)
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
	cp = m.Env.PyErr_Format(m, co, R+106803, b+32)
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
	bT = m.Env.PyErr_Format(m, bS, E+106803, b)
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
	m.Env.PyErr_SetString(m, cm, ck+53319)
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
	dD = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L + 52021
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L + 107423
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, L+106803, b+112)
	a = m.M
b:
	bM = m.G1
	Fn2591(m, bM+52007, 29, bM+2886)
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
	Fn2591(m, bD+52007, p, bD+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 70589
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[26])))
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
	bQ = Fn2694(m, l3, l1+l2<<2, b+168, ah, b+164, l2, af, bP+52021, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J + 52021
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J + 107423
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+106803, b+144)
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
	m.Env.PyErr_SetString(m, dB, dz+71605)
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
	r = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[27])))
	if r == 0 {
		goto x
	}
	cp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[28])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[29])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[29])))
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
	cf = m.Env.PyErr_Format(m, ce, aM+55889, b+80)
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
	cc = m.Env.PyErr_Format(m, cb, b9+106887, b+64)
	a = m.M
	goto H
ak:
	aN = 107423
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
	s = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[27])))
	if s == 0 {
		goto A
	}
	cO = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[28])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[29])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[29])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
	cy = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	i = cy
	goto c
af:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[30])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[30])))
	cX = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	g = cX
	goto d
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[30])))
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
	t = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[27])))
	if t == 0 {
		goto C
	}
	da = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[28])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[29])))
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[29])))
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[30])))
	dj = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	j = dj
	goto e
aG:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[30])))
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
func Fn3149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aH, b, aI, z, A, J, aJ, aK, i, p, aL, aM, aN, q, K int32
	var f, g, aO, B, j, aP, L, C, r, aQ, aR, aS, N, O, P, D int32
	var Q, aT, s, c, d, R, S, aU, aV, l, T, U, aW, V, W, aX int32
	var X, aY, Y, t, Z, aa, ab, ac, aZ, ad, a0, ae, a1, a2, n, a3 int32
	var k, h, a4, af, a5, a6, a7, a8, a9, E, ag, ah, F, ba, ai, G int32
	var aj, bb, bc, H, bd, u, ak, v, al, am, be, an, bf, ao, w, ap int32
	var aq, ar, as, bg, at, bh, au, bi, bj, av, x, aw, ax, ay, az, aA int32
	var aB, aC, aD, bk, e, y, aE, aF, aG, o int32
	var bl int64
	_, _ = aN, aS
	I = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aI = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == I {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 24692
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107423
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+106803, b)
	a = m.M
b:
	aG = m.G1
	Fn3061(m, aG+24680, 47, aG+1860)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
q:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
x:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	l = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aW = m.G1
	if l == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aX = m.G14
	X = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < X {
		goto z
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(aY))) = X + 1
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+92))
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	if t == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aZ = m.G14
	if d == 0 {
		e = aZ
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = m.G14
	if 1073741823 < ad {
		e = a0
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	a1 = m.G14
	if ae != 0 {
		e = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a2 = m.G14
	e = a2
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		o = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		o = e
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = e
	goto c
A:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
B:
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
C:
	aT = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	s = j
	c = D
	d = aT
	goto q
D:
	if i == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = aO
E:
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j == 0 {
		goto F
	}
	aP = m.G5
	if j != aP {
		goto A
	}
F:
	L = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if L != 0 {
		B = L
		goto E
	}
	C = 0
	s = C
	c = C
	d = C
	goto q
o:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	f = q
	goto h
p:
	aJ = m.G1
	aK = Fn3150(m, l3, l1+l2<<2, b+56, b+52, l2, z, aJ+24692)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto D
	}
	if l2 != 0 {
		f = i
		goto h
	}
	if i != 0 {
		f = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 24692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107423
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+106803, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto p
y:
	n = *(*int32)(unsafe.Add(a, uint32(g)+88))
	a3 = m.G51
	if n == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	if k != h {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 0
	v = n
J:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	be = m.G26
	an = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < an {
		goto K
	}
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(bf))) = an + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	if w == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bg = m.G26
	if d == 0 {
		e = bg
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = m.G26
	if 1073741823 < at {
		e = bh
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	bi = m.G26
	if au != 0 {
		e = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bj = m.G26
	e = bj
	goto a
d:
	av = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = s
	if x == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l != 0 {
		goto L
	}
	aA = 53
M:
	if l != 0 {
		goto N
	}
	aB = aW + 1860
O:
	if d == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bk = m.G1
	Fn3061(m, bk+24680, aA, aB)
	a = m.M
	e = 0
	goto a
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	if af&67108864 == 0 {
		goto P
	}
	a5 = Fn3151(m, k, h)
	a = m.M
	H = a5
t:
	if H == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+88))
	u = bd
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ak
	if u == ak {
		goto i
	}
	v = u
	goto J
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	if -1 < a7 {
		goto e
	}
	if -1 < af {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if a8&1073741824 == 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if a9&64 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if E == 0 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ag < 1 {
		goto d
	}
	ah = ag
	F = E + 16
R:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if ba == h {
		u = n
		goto u
	}
	ai = ah + -1
	if ai == 0 {
		goto d
	}
	ah = ai
	F = F + 4
	goto R
e:
	bc = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	H = bc
	goto t
Q:
	G = k
S:
	if G == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if aj != h {
		G = aj
		goto S
	}
	u = n
	goto u
T:
	bb = m.G23
	H = base.B2i32(h == bb)
	goto t
L:
	aA = 0
	goto M
N:
	aB = 0
	goto O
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
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69049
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
	b4 = m.Env.PyErr_Format(m, b3, o+106803, b)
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
	Fn3061(m, aw+69037, 268, aw+1860)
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
	Fn3061(m, bA+69037, e, bA+1860)
	a = m.M
	B = 0
	C = d
	goto p
r:
	b5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[36])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[36])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[42])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[43])))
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
	Fn3061(m, az+69037, 275, az+1860)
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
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
	bM = Fn3150(m, l3, l1+l2<<2, b+64, b+56, l2, O, bL+69049)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 69049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107423
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+106803, b+32)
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
	at = o + 107423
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
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[39])))
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[40])))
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
	W = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[44])))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		n = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a1 + 1
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[44])))
	n = cx
	goto c
t:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[45])))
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
	X = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[46])))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		n = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[38])))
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
	cx = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107423
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, L+106803, b)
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
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[48])))
	V = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[51])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[48])))
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[52])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107423
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, J+106803, b+32)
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
	cf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[48])))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[53])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[54])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cR = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 81199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+106803, b)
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
	Fn3552(m, bx+81161, 60, bx+3459)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 81199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29060
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, T+106803, b+32)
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
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	bO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	bP = m.Env.PyDict_SetItem(m, e, bN, bO)
	a = m.M
	if bP < 0 {
		goto s
	}
	au = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[59])))
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[60])))
	bS = m.Env.PyDict_SetItem(m, e, bQ, bR)
	a = m.M
	if bS < 0 {
		goto s
	}
	bT = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[61])))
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
	Fn3552(m, bl+81161, h, bl+3459)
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
	bG = Fn3650(m, l3, aj, b+64, b+56, l2, C, bF+81199)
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
	bB = Fn3650(m, l3, aj, b+64, b+56, l2, C, bA+81199)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[62])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[63])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[64])))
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
	Fn3552(m, aR+81161, 61, aR+3459)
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
	Fn3552(m, aQ+81161, 61, aQ+3459)
	a = m.M
	goto C
S:
	bW = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = bW
	goto T
U:
	bX = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[65])))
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
	E = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[66])))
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
	p = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[64])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[67])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[68])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[69])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[70])))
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
	m.Env.PyErr_SetString(m, bS, bQ+68460)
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
	Fn3811(m, bL+53000, d, bL+1634)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[71])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[72])))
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
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 59568
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, bC+67870, b+32)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 59568
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aJ+67870, b)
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
	m.Env.PyErr_SetString(m, b8, b6+53319)
	a = m.M
	w = h
	x = S
	y = T
	goto c
S:
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[76])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 59568
		cl = m.G17
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aP+67870, b+16)
		a = m.M
		d = 1173
		c = 0
		goto a
	}
	co = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[77])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[78])))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[79])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[80])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[81])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	cT = m.Env.PyObject_Format(m, g, cS)
	a = m.M
	K = cT
	goto z
ai:
	cX = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[83])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[84])))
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
	v = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[85])))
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
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aX, b, aY, r, s, x, t, aZ, a0, g, k, a1, a2, a3, l int32
	var y, f, d, n, z, a4, a5, a6, o, a7, a8, a9, A, B, ba, C int32
	var bb, D, bc, bd, e, E, F, G, H, be, bf, bg, I, J, bh, bi int32
	var bj, K, L, bk, bl, bm, N, O, bn, bo, bp, P, Q, bq, br, bs int32
	var R, S, bt, bu, bv, T, U, bw, bx, by, V, W, bz, bA, bB, X int32
	var Y, bC, bD, bE, Z, aa, bF, bG, bH, ab, ac, bI, bJ, bK, ad, ae int32
	var bL, bM, bN, af, ag, bO, bP, bQ, ah, ai, bR, bS, bT, aj, ak, bU int32
	var bV, bW, al, am, bX, bY, bZ, an, ao, b0, b1, b2, ap, aq, b3, b4 int32
	var b5, ar, as, b6, b7, b8, at, au, b9, ca, cb, av, aw, cc, cd, ce int32
	var ax, ay, cf, cg, ch, az, aA, ci, cj, ck, aB, aC, cl, cm, cn, aD int32
	var aE, co, cp, cq, cr, h, aF, cs, ct, p, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, c, aQ, u, aR, aS, aT, i, aU, cu, v, q, aV int32
	var aW, j int32
	var cv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a6, a9, bg, bj, bm, bp, bs, bv, by, bB, bE, bH, bK, bN, bQ
	_, _, _, _, _, _, _, _, _, _, _, _ = bT, bW, bZ, b2, b5, b8, cb, ce, ch, ck, cn, cq
	w = 0
	aX = m.G0
	b = aX - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = w
	aY = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	if l3 == w {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+432))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = o + 38311
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = o + 107423
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+106803, b+416)
	a = m.M
c:
	aW = m.G1
	Fn3811(m, aW+38180, 1480, aW+1634)
	a = m.M
	j = 0
d:
	m.G0 = b + 592
	return j
h:
	if 1073741823 < v {
		j = q
		goto d
	}
	aV = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = q
	goto d
b:
	aU = m.G1
	Fn3811(m, aU+38180, i, aU+1634)
	a = m.M
	if f != 0 {
		goto o
	}
	j = 0
	goto d
p:
	ba = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[87])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if D == 0 {
		goto q
	}
	bc = m.T0[D].(func(*base.Module, int32, int32) int32)(m, n, C)
	a = m.M
	e = bc
r:
	E = 1481
	if e == 0 {
		i = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
s:
	G = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if G != 0 {
		goto t
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 57365
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, H+67870, b+16)
	a = m.M
	c = 1482
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		i = c
		goto b
	}
	u = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		aS = u
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		i = c
		goto b
	}
	aS = aR
u:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	goto b
v:
	if g == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if n != 0 {
		goto p
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 59568
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, z+67870, b)
	a = m.M
	i = 1481
	goto b
f:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = l
	f = l
	goto e
g:
	t = 0
	aZ = m.G1
	a0 = Fn3972(m, l3, l1+l2<<2, b+480, t, b+476, l2, r, aZ+38311, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if a0 < t {
		goto v
	}
	if l2 != 0 {
		f = g
		goto e
	}
	if g != 0 {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+464))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = k + 38311
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = k + 107423
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, k+106803, b+448)
	a = m.M
	goto c
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = s
	goto g
q:
	bd = m.Env.PyObject_GetAttr(m, n, C)
	a = m.M
	e = bd
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if I == 0 {
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 53869
		bh = m.G17
		bi = *(*int32)(unsafe.Add(a, uint32(bh)))
		bj = m.Env.PyErr_Format(m, bi, J+67870, b+32)
		a = m.M
		c = 1484
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if K == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 73815
		bk = m.G17
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		bm = m.Env.PyErr_Format(m, bl, L+67870, b+48)
		a = m.M
		c = 1485
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if N == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 23356
		bn = m.G17
		bo = *(*int32)(unsafe.Add(a, uint32(bn)))
		bp = m.Env.PyErr_Format(m, bo, O+67870, b+64)
		a = m.M
		c = 1486
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 26928
		bq = m.G17
		br = *(*int32)(unsafe.Add(a, uint32(bq)))
		bs = m.Env.PyErr_Format(m, br, Q+67870, b+80)
		a = m.M
		c = 1487
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if R == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = S + 659
		bt = m.G17
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		bv = m.Env.PyErr_Format(m, bu, S+67870, b+96)
		a = m.M
		c = 1488
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if T == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 48004
		bw = m.G17
		bx = *(*int32)(unsafe.Add(a, uint32(bw)))
		by = m.Env.PyErr_Format(m, bx, U+67870, b+112)
		a = m.M
		c = 1489
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if V == 0 {
		W = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = W + 47995
		bz = m.G17
		bA = *(*int32)(unsafe.Add(a, uint32(bz)))
		bB = m.Env.PyErr_Format(m, bA, W+67870, b+128)
		a = m.M
		c = 1490
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if X == 0 {
		Y = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y + 25170
		bC = m.G17
		bD = *(*int32)(unsafe.Add(a, uint32(bC)))
		bE = m.Env.PyErr_Format(m, bD, Y+67870, b+144)
		a = m.M
		c = 1491
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == 0 {
		aa = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa + 77463
		bF = m.G17
		bG = *(*int32)(unsafe.Add(a, uint32(bF)))
		bH = m.Env.PyErr_Format(m, bG, aa+67870, b+160)
		a = m.M
		c = 1492
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ab == 0 {
		ac = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac + 27631
		bI = m.G17
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		bK = m.Env.PyErr_Format(m, bJ, ac+67870, b+176)
		a = m.M
		c = 1493
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ad == 0 {
		ae = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae + 76715
		bL = m.G17
		bM = *(*int32)(unsafe.Add(a, uint32(bL)))
		bN = m.Env.PyErr_Format(m, bM, ae+67870, b+192)
		a = m.M
		c = 1494
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if af == 0 {
		ag = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = ag + 73060
		bO = m.G17
		bP = *(*int32)(unsafe.Add(a, uint32(bO)))
		bQ = m.Env.PyErr_Format(m, bP, ag+67870, b+208)
		a = m.M
		c = 1495
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ah == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = ai + 72987
		bR = m.G17
		bS = *(*int32)(unsafe.Add(a, uint32(bR)))
		bT = m.Env.PyErr_Format(m, bS, ai+67870, b+224)
		a = m.M
		c = 1496
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aj == 0 {
		ak = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = ak + 28469
		bU = m.G17
		bV = *(*int32)(unsafe.Add(a, uint32(bU)))
		bW = m.Env.PyErr_Format(m, bV, ak+67870, b+240)
		a = m.M
		c = 1497
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if al == 0 {
		am = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = am + 12627
		bX = m.G17
		bY = *(*int32)(unsafe.Add(a, uint32(bX)))
		bZ = m.Env.PyErr_Format(m, bY, am+67870, b+256)
		a = m.M
		c = 1498
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if an == 0 {
		ao = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = ao + 17573
		b0 = m.G17
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
		b2 = m.Env.PyErr_Format(m, b1, ao+67870, b+272)
		a = m.M
		c = 1499
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ap == 0 {
		aq = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq + 68115
		b3 = m.G17
		b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
		b5 = m.Env.PyErr_Format(m, b4, aq+67870, b+288)
		a = m.M
		c = 1500
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ar == 0 {
		as = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = as + 81212
		b6 = m.G17
		b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
		b8 = m.Env.PyErr_Format(m, b7, as+67870, b+304)
		a = m.M
		c = 1501
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if at == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = au + 18656
		b9 = m.G17
		ca = *(*int32)(unsafe.Add(a, uint32(b9)))
		cb = m.Env.PyErr_Format(m, ca, au+67870, b+320)
		a = m.M
		c = 1502
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if av == 0 {
		aw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = aw + 70368
		cc = m.G17
		cd = *(*int32)(unsafe.Add(a, uint32(cc)))
		ce = m.Env.PyErr_Format(m, cd, aw+67870, b+336)
		a = m.M
		c = 1503
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ax == 0 {
		ay = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = ay + 81096
		cf = m.G17
		cg = *(*int32)(unsafe.Add(a, uint32(cf)))
		ch = m.Env.PyErr_Format(m, cg, ay+67870, b+352)
		a = m.M
		c = 1504
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if az == 0 {
		aA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = aA + 48686
		ci = m.G17
		cj = *(*int32)(unsafe.Add(a, uint32(ci)))
		ck = m.Env.PyErr_Format(m, cj, aA+67870, b+368)
		a = m.M
		c = 1505
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aB == 0 {
		aC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = aC + 59716
		cl = m.G17
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aC+67870, b+384)
		a = m.M
		c = 1506
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aD == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = aE + 17755
		co = m.G17
		cp = *(*int32)(unsafe.Add(a, uint32(co)))
		cq = m.Env.PyErr_Format(m, cp, aE+67870, b+400)
		a = m.M
		c = 1507
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	cr = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[88])))
	if h == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aF + 1
z:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[89])))
	p = m.Env.PyObject_VectorcallMethod(m, ct, b+480, int32(-2147483645), h)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if p == 0 {
		i = E
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO <= 1073741823 {
		goto A
	}
	j = f
	goto d
y:
	c = 1481
	goto a
A:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	v = aP
	q = f
	goto h
o:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	v = cu
	q = 0
	goto h
}
func Fn4620(m *base.Module) int32 {
	a := m.M
	var a1, b, F, a2, G, f, a3, a4, a5, a6, a7, a8, H, u, a9, ba int32
	var I, J, bb, K, L, N, O, bc, P, j, bd, be, bf, bg, Q, R int32
	var bh, S, v, bi, bj, T, d, bk, bl, bm, bn, bo, bp, bq, br, U int32
	var k, bs, bt, bu, bv, V, W, bw, X, p, bx, by, bz, Y, e, bA int32
	var bB, bC, bD, bE, bF, bG, bH, Z, q, bI, bJ, bK, aa, w, bL, bM int32
	var ab, x, bN, bO, ac, ad, bP, ae, y, bQ, bR, af, z, bS, bT, ag int32
	var h, bU, bV, bW, bX, bY, ah, ai, bZ, aj, r, b0, b1, b2, ak, g int32
	var b3, b4, b5, b6, b7, b8, al, c, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, am, l, cj, ck, cl, cm, an, A, cn, ao, s, co, cp, cq int32
	var ap, aq, cr, ar, i, cs, ct, cu, cv, cw, as, at, cx, au, B, cy int32
	var cz, av, aw, cA, ax, ay, cB, az, n, cC, cD, cE, cF, aA, cG, aB int32
	var cH, aC, aD, cI, aE, aF, aG, cJ, aH, aI, cK, aJ, aK, C, cL, cM int32
	var aL, aM, cN, aN, cO, aO, cP, aP, cQ, aQ, cR, aR, aS, cS, aT, D int32
	var cT, cU, aU, E, cV, cW, aV, t, cX, cY, cZ, aW, o, c0, c1, c2 int32
	var c3, aX, c4, aY, c5, aZ, a0 int32
	var c6, c7 int64
	a1 = m.G0
	b = a1 - 48
	m.G0 = b
	F = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	H = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[105]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[107]))) = P
	if P == 0 {
		goto a
	}
	j = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	Q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117]))) = T
	if T == 0 {
		goto a
	}
	d = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	U = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[124]))) = X
	if X == 0 {
		goto a
	}
	p = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	Z = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = Z
	if Z == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131]))) = ab
	if ab == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138]))) = ag
	if ag == 0 {
		goto a
	}
	h = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	ah = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[142]))) = aj
	if aj == 0 {
		goto a
	}
	r = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	ak = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	al = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))) = al
	if al == 0 {
		goto a
	}
	c = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	am = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	an = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158]))) = an
	if an == 0 {
		goto a
	}
	A = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	c7 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[166]))) = ar
	if ar == 0 {
		goto a
	}
	i = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	as = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[171]))) = au
	if au == 0 {
		goto a
	}
	B = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173]))) = av
	if av == 0 {
		goto a
	}
	aw = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	ax = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175]))) = ax
	if ax == 0 {
		goto a
	}
	ay = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	az = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[176]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	aA = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177]))) = aA
	if aA == 0 {
		goto a
	}
	cG = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	aB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[179]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[180])))
	aE = m.G5
	aF = m.Env.PySlice_New(m, cI, aE, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[181]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[183]))) = aH
	if aH == 0 {
		goto a
	}
	aI = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[184])))
	aJ = m.G5
	aK = m.Env.PySlice_New(m, cK, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[185]))) = aK
	if aK == 0 {
		goto a
	}
	C = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	aL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[186]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[187]))) = aN
	if aN == 0 {
		goto a
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	aO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	aP = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[189]))) = aP
	if aP == 0 {
		goto a
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[190]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[192]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	aU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[194]))) = aU
	if aU == 0 {
		goto a
	}
	E = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	aV = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195]))) = aV
	if aV == 0 {
		goto a
	}
	t = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	aW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199]))) = aW
	if aW == 0 {
		goto a
	}
	o = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200]))) = aX
	if aX == 0 {
		goto a
	}
	c4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	aY = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	aZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[202]))) = aZ
	if aZ != 0 {
		a0 = 0
		goto b
	}
a:
	a0 = -1
b:
	m.G0 = b + 48
	return a0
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
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	v = Fn5721(m, b+60, b+64, V, W, X, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208]))) = v
	if v == 0 {
		goto a
	}
	p = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	w = Fn5721(m, b+56, b+64, aa, ab, ac, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	y = Fn5721(m, b+52, b+64, ap, aq, ar, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	z = Fn5721(m, b+48, b+64, aF, aG, aH, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	A = Fn5721(m, b+44, b+64, a4, a3, a2, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	dn = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	B = Fn5721(m, b+40, b+64, bf, bg, bh, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	C = Fn5721(m, b+36, b+64, bm, bn, bo, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	D = Fn5721(m, b+32, b+64, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[283]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[290])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	E = Fn5721(m, b+28, b+64, bD, bE, bF, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[293]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	do = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = do
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct
	I = Fn5721(m, b+24, b+64, cs, cr, cq, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[335])))
	J = Fn5721(m, b+20, b+64, cw, cx, cy, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[336]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347])))
	K = Fn5721(m, b+16, b+64, cJ, cK, cL, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[348]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	L = Fn5721(m, b+12, b+64, dl, dk, dj, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373]))) = L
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
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, as, b7, O, at, aa, au, ab, av, ac, b8, b9, ad, aw, ae int32
	var ax, P, ca, cb, cc, af, cd, ce, ay, ag, ah, az, cf, aA, aB, ai int32
	var r, s, cg, ch, ci, cj, aC, j, ck, cl, cm, aD, aE, cn, aF, aG int32
	var Q, aj, co, cp, cq, aH, aI, cr, cs, g, aJ, aK, aL, ct, cu, c int32
	var aM, ak, aN, aO, aP, aQ, cv, cw, aR, aS, R, aT, cx, aU, al, aV int32
	var aW, u, cy, cz, cA, cB, aX, aY, aZ, cC, cD, cE, S, a0, am, a1 int32
	var a2, a3, an, v, w, a4, a5, d, a6, a7, a8, cF, ao, k, x, a9 int32
	var cG, cH, ba, bb, bc, bd, be, e, f, bf, cI, ap, cJ, y, bg, bh int32
	var cK, cL, cM, bi, h, cN, bj, cO, bk, cP, cQ, l, z, A, B, C int32
	var bl, bm, bn, bo, bp, bq, br, bs, cR, cS, cT, T, bt, bu, aq, bv int32
	var bw, bx, U, by, bz, bA, bB, bC, bD, bE, bF, cU, bG, bH, cV, cW int32
	var cX, bI, D, E, F, G, H, bJ, bK, bL, bM, bN, bO, bP, bQ, n int32
	var t, o, bR, ar, I, J, K, bS, bT, p, q, bU, bV, bW, i, V int32
	var bX, bY, W, bZ, b0, L, X, cY, cZ, c0, Y, b1, b2, Z, b3, b4 int32
	var b5, N int32
	var c1 int64
	_, _, _, _, _ = cc, cB, cE, cX, c0
	b6 = m.G0
	b = b6 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	as = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	c1 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	if l3 == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto o
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 29060
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, P+106803, b+48)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	b5 = m.G1
	Fn6255(m, b5+27192, 932, b5+2714)
	a = m.M
	N = 0
e:
	m.G0 = b + 128
	return N
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 29060
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, X+106803, b+80)
	a = m.M
	goto c
P:
	L = r + 2
	goto a
Q:
	L = r + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto R
	}
	ck = m.G1
	cl = m.G6
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+53166)
	a = m.M
q:
	bW = m.G1
	Fn6255(m, bW+27192, 933, bW+2714)
	a = m.M
	i = 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		N = i
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		N = i
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		N = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	N = i
	goto e
r:
	ay = (2 - l2) & 3
	if ay == 0 {
		ai = l2
		goto S
	}
	ag = l2
	ah = b + 104 + l2<<2
	az = ay
T:
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cf == 0 {
		L = ag
		goto a
	}
	aA = ag + 1
	aB = az + -1
	if aB != 0 {
		ag = aA
		ah = ah + 4
		az = aB
		goto T
	}
	ai = aA
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = ai
	s = b + 104 + ai<<2
U:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if cg == 0 {
		L = r
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ch != 0 {
		goto V
	}
	L = r + 1
	goto a
M:
	af = 0
	cd = m.G1
	ce = Fn6687(m, l3, at, b+112, af, b+104, l2, O, cd+27298, af)
	a = m.M
	if ce < af {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	goto f
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = 0
	b8 = m.G1
	b9 = Fn6687(m, l3, at, b+112, ac, b+104, l2, O, b8+27298, ac)
	a = m.M
	if b9 < ac {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto p
V:
	ci = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ci == 0 {
		goto P
	}
	cj = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cj == 0 {
		goto Q
	}
	aC = r + 4
	if aC != 2 {
		r = aC
		s = s + 16
		goto U
	}
	goto f
R:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	aF = b + 116
	aG = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[376])))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[377])))
	if aj != co {
		goto ab
	}
	aH = 24
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(Q+aH)))
	if aI == 0 {
		goto s
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, aF, -2147483646, 0)
	a = m.M
	g = cr
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if g == 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cu, b+112, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto k
	}
	ak = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		aO = ak
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN
af:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if c == 0 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G13
	if aQ == cv {
		goto ag
	}
	cw = m.G11
	if aQ != cw {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR != 2 {
		u = aR
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		aU = aS
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aT + 1
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = cx
ai:
	al = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	if aV <= 1073741823 {
		a2 = aV
		a3 = R
		an = al
		goto v
	}
	v = R
	w = al
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		e = v
		f = w
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		bc = v
		bd = c
		be = w
		goto x
	}
	e = v
	f = w
h:
	bf = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[379])))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[380])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ap, cJ)
	a = m.M
	if y == 0 {
		goto aj
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		h = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bg + 1
	h = y
y:
	cN = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[381])))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bk == 0 {
		goto ak
	}
	cP = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, h, bj)
	a = m.M
	l = cP
al:
	if l != 0 {
		goto am
	}
	z = e
	A = 934
	B = h
	C = f
z:
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		n = z
		t = A
		o = C
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm == 0 {
		bN = z
		bO = A
		bP = B
		bQ = C
		goto A
	}
	n = z
	t = A
	o = C
b:
	bR = m.G1
	Fn6255(m, bR+27192, t, bR+2714)
	a = m.M
	ar = 0
	if n == ar {
		p = ar
		q = o
		goto l
	}
	I = n
	J = ar
	K = o
B:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		p = J
		q = K
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		p = J
		q = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = J
	q = K
l:
	if q == 0 {
		i = p
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		i = p
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		i = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
	goto g
s:
	cs = m.Env.PyObject_VectorcallDict(m, Q, aF, int32(-2147483646), int32(0))
	a = m.M
	g = cs
	goto ad
ab:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if cp&8 == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aH = cq
	goto ac
A:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	n = bN
	t = bO
	o = bQ
	goto b
C:
	if D == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if G == 0 {
		n = E
		t = F
		o = H
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		n = E
		t = F
		o = H
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		n = E
		t = F
		o = H
		goto b
	}
	bN = E
	bO = F
	bP = G
	bQ = H
	goto A
D:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cU = Fn6738(m)
	a = m.M
	if cU != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bG = m.G1
	if k != 0 {
		goto ao
	}
	bH = 29060
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG + bH
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bG+55889, b+32)
	a = m.M
an:
	bI = 0
	D = k
	E = bI
	F = 933
	G = 0
	H = bI
	goto C
F:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	D = bw
	E = bz
	F = bx
	G = by
	H = bA
	goto C
n:
	bv = m.G1
	Fn6255(m, bv+27192, aq, bv+2714)
	a = m.M
	I = e
	J = 0
	K = f
	goto B
H:
	aq = 934
	goto n
am:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bp = 0
	bq = Fn6788(m, e, l)
	a = m.M
	if bp <= bq {
		goto aq
	}
	bw = 0
	bx = 934
	U = l
	by = bp
	bz = e
	bA = f
	goto F
x:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	e = bc
	f = be
	goto h
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	k = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto as
	}
	bD = 0
	goto D
K:
	a6 = 0
	z = a6
	A = 933
	B = c
	C = a6
	goto z
ah:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto ar
	}
	goto K
v:
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 + 1
	v = a3
	w = an
	goto w
at:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
au:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= a1 {
		v = S
		w = am
		goto w
	}
	a2 = a1
	a3 = S
	an = am
	goto v
u:
	if u < 3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cy = m.G1
	cz = m.G34
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+106887, b)
	a = m.M
	goto K
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW == 2 {
		goto at
	}
	u = aW
	goto u
av:
	aX = 0
	if u < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aY = m.G1
	if u == 1 {
		goto ax
	}
	aZ = 29060
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + aZ
	cC = m.G34
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, aY+55889, b+16)
	a = m.M
aw:
	z = aX
	A = 933
	B = c
	C = 0
	goto z
ax:
	aZ = 107423
	goto ay
as:
	x = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if x == 0 {
		bD = 1
		goto D
	}
	a9 = 0
	cG = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cH = Fn6741(m, cG, 2)
	a = m.M
	if !(a9 <= cH) {
		bw = k
		bx = 933
		U = x
		by = d
		bz = a9
		bA = 0
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		e = k
		f = x
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		e = k
		f = x
		goto h
	}
	bc = k
	bd = d
	be = x
	goto x
aj:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto az
	}
	cK = m.G20
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bh, cL)
	a = m.M
	if cM == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bi = Fn6258(m, ap)
	a = m.M
	if bi == 0 {
		goto H
	}
	h = bi
	goto y
ak:
	cQ = m.Env.PyObject_GetAttr(m, h, bj)
	a = m.M
	l = cQ
	goto al
aq:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if bq == 0 {
		goto aA
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[382])))
	cT = m.Env.PyObject_SetItem(m, f, cS, aD)
	a = m.M
	if !(0 <= cT) {
		aq = 935
		goto n
	}
aA:
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T == 0 {
		aq = 936
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = e
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = f
	I = e
	J = T
	K = f
	goto B
ao:
	bH = 107423
	goto ap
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
	bL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[386])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 62671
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
	b6 = m.Env.PyErr_Format(m, b5, q+106803, b)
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
	Fn6255(m, bJ+62645, 3063, bJ+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 62671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, D+106803, b+32)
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
	m.Env.PyErr_SetString(m, b9, b7+53166)
	a = m.M
b:
	bk = m.G1
	Fn6255(m, bk+62645, 3071, bk+2714)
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
	bN = Fn6687(m, l3, l1+l2<<2, b+64, S, b+96, l2, K, bM+62671, S)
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
	y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[376])))
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[377])))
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
	g = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[387])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[388])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[389])))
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
	Fn6255(m, bb+62645, 3078, bb+2714)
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
	cn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[390])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = n + 107423
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+106803, b+432)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57365
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, C+67870, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59568
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, x+67870, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k + 107423
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, k+106803, b+464)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 53869
		a6 = m.G17
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
		a8 = m.Env.PyErr_Format(m, a7, E+67870, b+32)
		a = m.M
		c = 3573
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 73815
		a9 = m.G17
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = m.Env.PyErr_Format(m, ba, G+67870, b+48)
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
		be = m.Env.PyErr_Format(m, bd, I+67870, b+64)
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
		bh = m.Env.PyErr_Format(m, bg, K+67870, b+80)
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
		bk = m.Env.PyErr_Format(m, bj, N+67870, b+96)
		a = m.M
		c = 3577
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if O == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = P + 48004
		bl = m.G17
		bm = *(*int32)(unsafe.Add(a, uint32(bl)))
		bn = m.Env.PyErr_Format(m, bm, P+67870, b+112)
		a = m.M
		c = 3578
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if Q == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = R + 47995
		bo = m.G17
		bp = *(*int32)(unsafe.Add(a, uint32(bo)))
		bq = m.Env.PyErr_Format(m, bp, R+67870, b+128)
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
		bt = m.Env.PyErr_Format(m, bs, T+67870, b+144)
		a = m.M
		c = 3580
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = V + 77463
		bu = m.G17
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		bw = m.Env.PyErr_Format(m, bv, V+67870, b+160)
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
		bz = m.Env.PyErr_Format(m, by, X+67870, b+176)
		a = m.M
		c = 3582
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if Y == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z + 76715
		bA = m.G17
		bB = *(*int32)(unsafe.Add(a, uint32(bA)))
		bC = m.Env.PyErr_Format(m, bB, Z+67870, b+192)
		a = m.M
		c = 3583
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if aa == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = ab + 73060
		bD = m.G17
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, ab+67870, b+208)
		a = m.M
		c = 3584
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if ac == 0 {
		ad = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = ad + 72987
		bG = m.G17
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, ad+67870, b+224)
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
		bL = m.Env.PyErr_Format(m, bK, af+67870, b+240)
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
		bO = m.Env.PyErr_Format(m, bN, ah+67870, b+256)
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
		bR = m.Env.PyErr_Format(m, bQ, aj+67870, b+272)
		a = m.M
		c = 3588
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ak == 0 {
		al = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = al + 68115
		bS = m.G17
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, al+67870, b+288)
		a = m.M
		c = 3589
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am == 0 {
		an = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = an + 81212
		bV = m.G17
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, an+67870, b+304)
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
		b0 = m.Env.PyErr_Format(m, bZ, ap+67870, b+320)
		a = m.M
		c = 3591
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aq == 0 {
		ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = ar + 70368
		b1 = m.G17
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
		b3 = m.Env.PyErr_Format(m, b2, ar+67870, b+336)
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
		b6 = m.Env.PyErr_Format(m, b5, at+67870, b+352)
		a = m.M
		c = 3593
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if au == 0 {
		av = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = av + 81096
		b7 = m.G17
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, av+67870, b+368)
		a = m.M
		c = 3594
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw == 0 {
		ax = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = ax + 48686
		ca = m.G17
		cb = *(*int32)(unsafe.Add(a, uint32(ca)))
		cc = m.Env.PyErr_Format(m, cb, ax+67870, b+384)
		a = m.M
		c = 3595
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay == 0 {
		az = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = az + 59716
		cd = m.G17
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		cf = m.Env.PyErr_Format(m, ce, az+67870, b+400)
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
		ci = m.Env.PyErr_Format(m, ch, aB+67870, b+416)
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
	h = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[391])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[392])))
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
	cG = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[395])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107423
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, x+106803, b)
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
	Fn7155(m, aE+87119, 142, aE+2472)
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
	Fn7155(m, bv+87119, d, bv+2472)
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
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[397])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[398])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[399])))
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
	bJ = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, N, bI+87280)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107423
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, t+106803, b+32)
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
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[400])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[401])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[402])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[403])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[404])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[405])))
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
	ck = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[409])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87280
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
	b5 = m.Env.PyErr_Format(m, b4, o+106803, b)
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
	Fn7312(m, bK+83645, 226, bK+3488)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29060
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, F+106803, b+32)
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
	m.Env.PyErr_SetString(m, b8, b6+53166)
	a = m.M
b:
	bh = m.G1
	Fn7312(m, bh+83645, 320, bh+3488)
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
	bN = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, O, bM+87280)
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
	v = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[410])))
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
	z = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[410])))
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
	A = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[411])))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[412])))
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
	h = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[413])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[414])))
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
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8747(m, bO+87667, l3)
	a = m.M
m:
	ac = m.G1
	Fn8606(m, ac+87648, 599, ac+1614)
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
	Fn8606(m, bG+87648, g, bG+1614)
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
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[417])))
	if aU == ch {
		goto N
	}
	cj = m.G10
	if aU != cj {
		goto O
	}
N:
	ck = Fn8767(m, b, aV)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[418])))
	if aZ == cn {
		goto R
	}
	cp = m.G10
	if aZ != cp {
		goto S
	}
R:
	cq = Fn8767(m, b, a0)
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[419])))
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
	Fn8606(m, aQ+87648, 602, aQ+1614)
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
	d = Fn8592(m, y, aj, ak)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[420])))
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
	ae = Fn8602(m, K)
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
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[415])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[416])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 87667
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 29060
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, F+106803, c)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[415])))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[421])))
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
	b = Fn8592(m, A, aG, aH)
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
	aB = Fn8602(m, Q)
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[422])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cy = m.G33
	if cx == cy {
		h = G
		goto as
	}
	a8 = Fn8743(m, G, cw)
	a = m.M
	if a8 == 0 {
		f = b
		g = a7
		goto a
	}
	h = a8
as:
	cz = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[423])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[422])))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = m.G33
	if cF == cG {
		l = H
		goto aw
	}
	bd = Fn8743(m, H, cE)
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
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[425])))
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
	B = Fn8744(m, c+32, 4, cJ+cK+45, bi<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bi)>>(uint(bl)%32))&bm|(bh<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bh)>>(uint(bl)%32))&bm))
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
	C = Fn8592(m, cM, c+28, -2147483647)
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
	Fn8638(m, C, bu, bu)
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
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	c3 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[427])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 15426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29060
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, D+106803, b)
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
	Fn9226(m, b9+15421, 214, b9+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 15426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29060
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, O+106803, b+32)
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
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[428])))
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[429])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[430])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[431])))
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
	Fn9226(m, b0+15421, n, b0+3054)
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
	ci = Fn9377(m, l3, av, b+64, b+56, l2, C, ch+15426)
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
	cd = Fn9377(m, l3, av, b+64, b+56, l2, C, cc+15426)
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
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[428])))
	ad = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[429])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[432])))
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
	r = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[433])))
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
	aK = Fn9233(m, Y)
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
	aR = Fn9233(m, ad)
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
func Fn10451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, af, bz, I, ag, V, ah, W, ai, bA, bB, X, aj, Y, ak int32
	var J, bC, bD, bE, bF, bG, al, Z, aa, am, bH, an, ao, ab, C, D int32
	var bI, bJ, bK, bL, ap, aq, j, c, bM, ac, bN, E, ar, as, bO, bP int32
	var bQ, at, k, au, K, av, bR, L, aw, bS, ax, bT, bU, bV, ay, d int32
	var az, bW, aA, bX, bY, bZ, b0, b1, aB, aC, aD, aE, aF, t, aG, b2 int32
	var aH, b3, aI, b4, b5, l, b6, aJ, b7, aK, b8, b9, u, aL, e, aM int32
	var aN, aO, aP, ca, cb, cc, cd, aQ, aR, v, aS, ce, aT, cf, aU, cg int32
	var ch, n, ci, aV, cj, aW, ck, cl, w, f, aX, aY, aZ, a0, cm, cn int32
	var co, cp, a1, a2, a3, x, a4, cq, a5, cr, a6, cs, ct, o, cu, a7 int32
	var cv, a8, cw, cx, y, a9, p, ba, bb, bc, bd, F, N, z, q, A int32
	var be, bf, O, bg, bh, bi, bj, ad, ae, P, Q, bk, bl, bm, bn, g int32
	var bo, cy, r, s, h, i, bp, bq, B, R, br, bs, G, S, cz, cA int32
	var cB, T, bt, bu, U, bv, bw, bx, H int32
	var cC int64
	_, _ = bE, cB
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cC = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	if l3 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto n
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, J+106803, b)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bx = m.G1
	Fn10331(m, bx+91882, 319, bx+2132)
	a = m.M
	H = 0
h:
	m.G0 = b + 80
	return H
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 92067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 29060
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, S+106803, b+32)
	a = m.M
	goto f
P:
	G = C + 2
	goto e
Q:
	G = C + 3
	goto e
i:
	aq = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[436])))
	ac = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[437])))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bM, ac, bN)
	a = m.M
	if E == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		k = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
	k = E
o:
	au = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if au == -1 {
		goto S
	}
	if 1073741823 < K {
		goto p
	}
	av = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if au != 0 {
		goto T
	}
	bR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[438])))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		r = c
		s = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	r = c
	s = L
c:
	if r == 0 {
		B = s
		goto k
	}
	h = r
	i = s
b:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		B = i
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		B = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = i
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		H = B
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		H = B
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	if bs != 0 {
		H = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	H = B
	goto h
q:
	al = (2 - l2) & 3
	if al == 0 {
		ab = l2
		goto U
	}
	Z = l2
	aa = b + 56 + l2<<2
	am = al
V:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bH == 0 {
		G = Z
		goto e
	}
	an = Z + 1
	ao = am + -1
	if ao != 0 {
		Z = an
		aa = aa + 4
		am = ao
		goto V
	}
	ab = an
U:
	if uint32(l2+1) < 3 {
		goto i
	}
	C = ab
	D = b + 56 + ab<<2
W:
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI == 0 {
		G = C
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if bJ != 0 {
		goto X
	}
	G = C + 1
	goto e
M:
	bF = m.G1
	bG = Fn10423(m, l3, ag, b+64, b+56, l2, I, bF+92067)
	a = m.M
	if bG < 0 {
		goto f
	}
	goto q
m:
	if l2 != 2 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto i
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	bA = m.G1
	bB = Fn10423(m, l3, ag, b+64, b+56, l2, I, bA+92067)
	a = m.M
	if bB < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto q
N:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
X:
	bK = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if bK == 0 {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bL == 0 {
		goto Q
	}
	ap = C + 4
	if ap != 2 {
		C = ap
		D = D + 16
		goto W
	}
	goto i
a:
	bo = m.G1
	Fn10331(m, bo+91882, g, bo+2132)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = cy
	s = 0
	goto c
R:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto r
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	g = 320
	goto a
r:
	at = Fn10324(m, ac)
	a = m.M
	if at != 0 {
		k = at
		goto o
	}
	g = 320
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	g = bn
	goto a
t:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		g = Q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		g = Q
		goto a
	}
	bm = P
	bn = Q
	goto s
u:
	if ad == 0 {
		g = ae
		goto a
	}
	P = ad
	Q = ae
	goto t
v:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	ad = bg
	ae = bh
	goto u
d:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if z == 0 {
		g = A
		goto a
	}
	O = z
	bg = 0
	bh = A
	goto v
y:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF == 0 {
		goto ad
	}
	if 1073741823 < t {
		goto z
	}
	aG = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	b2 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[439])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aI == 0 {
		goto ae
	}
	b4 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	l = b4
af:
	if l != 0 {
		goto ag
	}
	g = 323
	goto a
S:
	if K <= 1073741823 {
		goto ah
	}
	g = 320
	goto a
T:
	bS = m.G9
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto ai
	}
	bT = m.G9
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[440])))
	ay = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	d = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto A
	}
	bW = m.G9
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aA
	if aA != 0 {
		goto A
	}
	bX = m.G9
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
A:
	if d == 0 {
		g = 322
		goto a
	}
	bY = m.G26
	if d == bY {
		goto B
	}
	bZ = m.G14
	if d == bZ {
		goto B
	}
	b0 = m.G5
	if d != b0 {
		goto aj
	}
B:
	b1 = m.G26
	aF = base.B2i32(d == b1)
	goto y
aj:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aB <= aC {
		aF = aC
		goto y
	}
	z = aB
	q = d
	A = 322
	goto d
ah:
	aD = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	aE = 320
	if aD != 0 {
		g = aE
		goto a
	}
	bm = k
	bn = aE
	goto s
ag:
	b6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[439])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aK == 0 {
		goto ak
	}
	b8 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, j, aJ)
	a = m.M
	u = b8
al:
	aL = 323
	if u != 0 {
		goto am
	}
	z = 0
	q = l
	A = aL
	goto d
ad:
	if 1073741823 < t {
		r = c
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	if t == 1073741823 {
		r = c
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		r = c
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	s = d
	goto c
ae:
	b5 = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	l = b5
	goto af
ak:
	b9 = m.Env.PyObject_GetAttr(m, j, aJ)
	a = m.M
	u = b9
	goto al
am:
	e = Fn10452(m, l, u)
	a = m.M
	if e == 0 {
		z = u
		q = l
		A = aL
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	ca = m.G26
	if e == ca {
		goto E
	}
	cb = m.G14
	if e == cb {
		goto E
	}
	cc = m.G5
	if e != cc {
		goto an
	}
E:
	cd = m.G26
	aR = base.B2i32(e == cd)
ao:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		goto ap
	}
	if 1073741823 < v {
		goto F
	}
	aS = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	ce = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[441])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aU == 0 {
		goto aq
	}
	cg = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	n = cg
ar:
	if n != 0 {
		goto as
	}
	g = 324
	goto a
an:
	aQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ao
	}
	ad = e
	ae = 323
	goto u
l:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = c
	i = N
	goto b
as:
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[441])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aW == 0 {
		goto at
	}
	ck = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	w = ck
au:
	if w != 0 {
		goto av
	}
	P = n
	Q = 324
	goto t
ap:
	if 1073741823 < v {
		h = c
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		h = c
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		N = e
		goto l
	}
	h = c
	i = e
	goto b
aq:
	ch = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	n = ch
	goto ar
at:
	cl = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	w = cl
	goto au
av:
	f = Fn10452(m, n, w)
	a = m.M
	if f == 0 {
		O = w
		bg = n
		bh = 324
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	cm = m.G26
	if f == cm {
		goto I
	}
	cn = m.G14
	if f == cn {
		goto I
	}
	co = m.G5
	if f != co {
		goto aw
	}
I:
	cp = m.G26
	a3 = base.B2i32(f == cp)
ax:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		goto ay
	}
	if 1073741823 < x {
		goto J
	}
	a4 = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[442])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a6 == 0 {
		goto az
	}
	cs = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	o = cs
aA:
	if o != 0 {
		goto aB
	}
	g = 325
	goto a
aw:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ax
	}
	z = a1
	q = f
	A = 324
	goto d
aB:
	cu = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[442])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if a8 == 0 {
		goto aC
	}
	cw = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, j, a7)
	a = m.M
	y = cw
aD:
	a9 = 325
	if y != 0 {
		goto aE
	}
	z = 0
	q = o
	A = a9
	goto d
ay:
	if 1073741823 < x {
		h = c
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	if x == 1073741823 {
		h = c
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x == 0 {
		N = f
		goto l
	}
	h = c
	i = f
	goto b
az:
	ct = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	o = ct
	goto aA
aC:
	cx = m.Env.PyObject_GetAttr(m, j, a7)
	a = m.M
	y = cx
	goto aD
aE:
	p = Fn10452(m, o, y)
	a = m.M
	if p == 0 {
		z = y
		q = o
		A = a9
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		h = c
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	if F == 1073741823 {
		h = c
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		h = c
		i = p
		goto b
	}
	N = p
	goto l
}
func Fn10470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, ad, bI, N, O, ae, P, af, bJ, bK, ag, bL, ah, bM, ai int32
	var Q, bN, B, bO, bP, bQ, C, aj, ak, D, al, R, S, am, bR, an int32
	var bS, ao, E, bT, o, F, bU, k, ap, bV, bW, G, l, aq, ar, p int32
	var bX, as, at, au, bY, bZ, b0, H, av, aw, ax, ay, b1, T, b2, s int32
	var az, aA, b3, b4, b5, aB, aC, g, b6, b7, U, V, aD, aE, aF, aG int32
	var q, aH, t, aI, f, aJ, aK, aL, aM, W, b8, b9, ca, cb, aN, aO int32
	var aP, aQ, aR, u, cc, cd, h, ce, cf, X, Y, aS, aT, aU, aV, Z int32
	var v, aW, aX, cg, ch, w, aY, aZ, x, a0, a1, a2, ci, a3, cj, a4 int32
	var ck, cl, c, a5, aa, cm, cn, n, a6, co, cp, r, a7, a8, a9, ba int32
	var bb, bc, cq, bd, I, cr, cs, ct, be, i, bf, cu, cv, cw, bg, bh int32
	var bi, bj, bk, ab, bl, bm, bn, bo, d, e, bp, J, bq, br, bs, bt int32
	var bu, bv, bw, ac, y, z, bx, by, bz, bA, bB, bC, j, K, bD, bE int32
	var L, bF, bG, A int32
	var cx int64
	_, _, _ = bQ, bX, b0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cx = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 7284
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	as = p + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 1 {
		goto N
	}
	at = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if l2 < 1 {
		goto P
	}
	au = p + 29060
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, p+106803, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	ax = m.G1
	Fn10331(m, ax+7264, 394, ax+2132)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		A = j
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		A = j
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		A = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	A = j
	goto d
q:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if l == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if y == 0 {
		j = z
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		j = z
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		j = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	j = z
	goto b
j:
	y = ac
	z = 0
	goto q
s:
	bw = m.G1
	Fn10331(m, bw+7264, bv, bw+2132)
	a = m.M
	ac = bu
	goto j
t:
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bu = br
	bv = bq
	goto s
a:
	bp = m.G1
	Fn10331(m, bp+7264, e, bp+2132)
	a = m.M
	ac = d
	goto j
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G32
	if b6 == b7 {
		goto R
	}
	q = 0
	aH = b + 68
	t = g
	aI = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn10323(m, t, aH, aI)
	a = m.M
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
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	W = 0
	if f != 0 {
		goto T
	}
	d = W
	e = 399
	goto a
U:
	aC = m.G1
	Fn10331(m, aC+7264, 396, aC+2132)
	a = m.M
	j = F
	goto b
V:
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[436])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[447])))
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b1, T, b2)
	a = m.M
	if s == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		g = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	g = s
	goto k
e:
	bT = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = 0
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[445])))
	k = Fn10315(m, bU, F, F)
	a = m.M
	if k == F {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	G = 0
	l = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), G)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if l != 0 {
		goto V
	}
	d = G
	e = 398
	goto a
n:
	switch l2 + -1 {
	case 0:
		R = 0
		goto x
	case 1:
		goto Y
	default:
		goto K
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
o:
	bJ = m.G1
	bK = Fn10423(m, l3, l1+l2<<2, b+64, b+56, l2, N, bJ+7284)
	a = m.M
	if bK < 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag != 0 {
		Q = ag
		goto Z
	}
	bL = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ah {
		goto aa
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ah + 1
aa:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	Q = ai
Z:
	if l2 != 0 {
		E = Q
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		E = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 7284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107423
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+106803, b+32)
	a = m.M
	goto f
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto o
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto p
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	if R != 0 {
		E = R
		goto e
	}
	bR = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an {
		goto ae
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = an + 1
ae:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	E = ao
	goto e
Y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	R = D
	goto x
L:
	as = p + 8377
	goto M
N:
	at = 1
	goto O
P:
	au = p + 107423
	goto Q
W:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	b3 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aA, b4)
	a = m.M
	if b5 != 0 {
		goto ag
	}
	d = G
	e = 399
	goto a
y:
	aB = Fn10324(m, T)
	a = m.M
	if aB != 0 {
		g = aB
		goto k
	}
	d = G
	e = 399
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	q = V
	aH = b + 64
	t = U
	aI = 2
	goto S
T:
	b8 = m.G26
	if f == b8 {
		goto A
	}
	b9 = m.G14
	if f == b9 {
		goto A
	}
	ca = m.G5
	if f != ca {
		goto aj
	}
A:
	cb = m.G26
	aP = base.B2i32(f == cb)
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if aP == 0 {
		goto al
	}
	u = 400
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[452])))
	h = Fn10321(m, cd)
	a = m.M
	if h == 0 {
		d = W
		e = u
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cf = m.G32
	if ce == cf {
		goto am
	}
	Z = 0
	v = h
	aW = b + 68
	aX = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	w = Fn10323(m, v, aW, aX)
	a = m.M
	Fn10305(m, Z)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	x = 0
	if w == x {
		d = x
		e = u
		goto a
	}
	a0 = 0
	Fn10362(m, w, a0, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		d = x
		e = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		d = x
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	e = u
	goto a
aj:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ak
	}
	J = f
	bq = 399
	br = aN
	goto t
al:
	ci = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[448])))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a4 == 0 {
		goto ao
	}
	ck = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	c = ck
ap:
	if c != 0 {
		goto aq
	}
	d = W
	e = 403
	goto a
am:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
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
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	Z = Y
	v = X
	aW = b + 64
	aX = 2
	goto an
ao:
	cl = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	c = cl
	goto ap
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[451])))
	if n == 0 {
		goto au
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
av:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[454])))
	r = m.Env.PyObject_VectorcallMethod(m, cp, b+64, int32(-2147483646), n)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if r != 0 {
		goto aw
	}
	bu = 0
	bv = 403
	goto s
au:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto m
	}
	ab = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		bm = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl
ax:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	bo = m.G1
	Fn10331(m, bo+7264, 403, bo+2132)
	a = m.M
	ac = 0
	goto j
aw:
	cq = m.G1
	bd = 410
	I = m.Env.PyObject_Str(m, r)
	a = m.M
	if I == 0 {
		d = r
		e = bd
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[455])))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ct = m.G33
	if cs == ct {
		i = I
		goto H
	}
	be = Fn10441(m, I, cr)
	a = m.M
	if be != 0 {
		i = be
		goto H
	}
	d = r
	e = bd
	goto a
H:
	bf = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = Fn10442(m, b+64, 3, cw+169, bg<<25>>31+int32(uint32(bg)>>2)&7)
	a = m.M
	if bh == 0 {
		J = i
		bq = 404
		br = r
		goto t
	}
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
	y = r
	z = bh
	goto q
}
