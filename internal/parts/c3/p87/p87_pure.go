//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p86"
	"unsafe"
)

func Fn1368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bF, b, bG, X, Y, at, bH, bI, h, K, bJ, bK, bL, L, au int32
	var c, N, Z, aa, bM, bN, av, O, bO, bP, bQ, aw, ax, bR, bS, bT int32
	var ay, q, az, aA, bU, ab, bV, A, aB, aC, bW, bX, bY, aD, ac, B int32
	var aE, aF, aG, aH, aI, aJ, ad, bZ, b0, f, b1, aK, b2, aL, b3, b4 int32
	var d, ae, aM, aN, b5, b6, P, Q, aO, aP, aQ, aR, aS, C, af, aT int32
	var aU, r, aV, aW, ag, ah, aX, aY, i, b7, ai, j, b8, aZ, aj, a0 int32
	var ak, a1, b9, al, s, t, ca, cb, a2, a3, D, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, am, u, cl, g, cm, a4, cn, a5, co, cp, e, a6 int32
	var a7, cq, cr, E, F, a8, a9, an, ao, ba, bb, k, R, G, S, H int32
	var bc, bd, I, be, bf, bg, l, n, v, bh, T, bi, bj, bk, bl, bm int32
	var bn, w, x, bo, bp, bq, U, br, bs, ap, y, z, V, bt, bu, bv int32
	var bw, W, bx, by, bz, bA, bB, cs, aq, ar, o, p, bC, bD, bE, J int32
	var ct int64
	_, _ = bL, bQ
	as = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bG = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	if l3 == as {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto a
	}
	if X == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 22732
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 89434
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, O+88888, b)
	a = m.M
a:
	bE = m.G1
	Fn1227(m, bE+22709, 128, bE+1069)
	a = m.M
	J = 0
e:
	m.G0 = b + 80
	return J
d:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		J = p
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		J = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = p
	goto e
t:
	if aq == 0 {
		J = ar
		goto e
	}
	o = aq
	p = ar
	goto d
f:
	if aa&268435456 != 0 {
		goto g
	}
	bR = m.G41
	if Z == bR {
		goto g
	}
	if aa&134217728 != 0 {
		goto g
	}
	bS = m.G41
	bT = m.Env.PyType_IsSubtype(m, Z, bS)
	a = m.M
	if bT == 0 {
		goto u
	}
g:
	ay = m.Env.PyObject_Size(m, c)
	a = m.M
	if ay == -1 {
		goto v
	}
	q = m.Env.PyLong_FromSsize_t(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if q != 0 {
		goto K
	}
	az = 0
	ap = 138
	y = az
	z = az
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	if y == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	bB = m.G1
	Fn1227(m, bB+22709, ap, bB+1069)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aq = cs
	ar = 0
	goto t
L:
	if h == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if aa&16777216 == N {
		goto f
	}
	bM = m.G11
	if c == bM {
		goto f
	}
	bN = m.G12
	if c == bN {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
M:
	aq = c
	ar = c
	goto t
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	c = L
	goto l
s:
	bH = m.G1
	bI = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, X, bH+22732)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto L
	}
	if l2 != 0 {
		c = h
		goto l
	}
	if h != 0 {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 22732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, K+88888, b+32)
	a = m.M
	goto a
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	ap = bo
	y = bp
	z = bq
	goto w
b:
	bo = w
	bp = 0
	bq = x
	goto x
v:
	w = 138
	x = 0
	goto b
u:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ai = b7
P:
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	if j == 0 {
		goto Q
	}
	b8 = m.G5
	if j != b8 {
		goto R
	}
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aZ != 0 {
		ai = aZ
		goto P
	}
	aj = 0
	al = aj
	s = aj
	t = aj
S:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G26
	if ca != cb {
		goto T
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		v = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	v = c
y:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = al
	if T == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		o = c
		p = v
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		o = c
		p = v
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		o = c
		p = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = c
	p = v
	goto d
K:
	aA = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bU, ab, bV)
	a = m.M
	if A == 0 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = A
W:
	aE = 0
	aF = Fn1369(m, q, B)
	a = m.M
	if aE <= aF {
		goto X
	}
	w = 138
	x = aE
	goto b
U:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aC, bX)
	a = m.M
	if bY != 0 {
		goto Y
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	w = 138
	x = aD
	goto b
z:
	ac = Fn1230(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	if ac == 0 {
		goto v
	}
	B = ac
	goto W
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
X:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if aF == ad {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	f = Fn1220(m, b0)
	a = m.M
	if f == 0 {
		ap = 139
		y = ad
		z = 0
		goto w
	}
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aL == 0 {
		goto Z
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, f, aK)
	a = m.M
	d = b3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ae = 139
	if d != 0 {
		goto ab
	}
	bo = ae
	bp = f
	bq = 0
	goto x
Z:
	b4 = m.Env.PyObject_GetAttr(m, f, aK)
	a = m.M
	d = b4
	goto aa
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = m.G28
	if b5 == b6 {
		goto ac
	}
	aS = b + 60
	C = d
	af = 0
	aT = -2147483648
ad:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	r = Fn1223(m, C, aS, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Fn1203(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	if r == ag {
		w = ae
		x = ag
		goto b
	}
	ah = 0
	Fn1264(m, r, ah, ah)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	w = ae
	x = ah
	goto b
ac:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aS = b + 56
	C = Q
	af = P
	aT = 1
	goto ad
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 + 1
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1 + 1
ah:
	b9 = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	al = j
	s = ak
	t = b9
	goto S
T:
	a3 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if a3 != 0 {
		v = a3
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = Fn1363(m, i, cd)
	a = m.M
	if ce != 0 {
		goto p
	}
	cf = m.G38
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = Fn1363(m, i, cg)
	a = m.M
	if ch != 0 {
		goto p
	}
	ci = m.G23
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn1363(m, i, cj)
	a = m.M
	if ck != 0 {
		goto p
	}
	l = 142
	n = D
c:
	Fn1365(m, i, s, al, t)
	a = m.M
	w = l
	x = n
	goto b
p:
	am = m.G1
	Fn1227(m, am+22709, 142, am+1069)
	a = m.M
	Fn1364(m, i, b+72, b+68, b+76)
	a = m.M
	u = 144
	cl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	g = Fn1220(m, cl)
	a = m.M
	if g == 0 {
		l = u
		n = D
		goto c
	}
	cm = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a5 == 0 {
		goto ai
	}
	co = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	e = co
aj:
	if e != 0 {
		goto ak
	}
	l = u
	n = g
	goto c
ai:
	cp = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	e = cp
	goto aj
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G28
	if cq == cr {
		goto al
	}
	k = e
	R = b + 60
	G = 0
	S = -2147483648
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = Fn1223(m, k, R, S)
	a = m.M
	Fn1203(m, G)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	I = 0
	if H == I {
		l = u
		n = I
		goto c
	}
	be = 0
	Fn1264(m, H, be, be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		l = u
		n = I
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		l = u
		n = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = u
	n = I
	goto c
al:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
an:
	an = 1
	ao = b + 56
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		k = E
		R = ao
		G = F
		S = an
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		k = E
		R = ao
		G = F
		S = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = E
	R = ao
	G = F
	S = an
	goto q
}
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, b, aA, b1, L, aB, ae, aC, af, aD, b2, b3, ag, aE, ah, aF int32
	var N, b4, b5, b6, b7, b8, aG, ai, aj, aH, b9, aI, aJ, ak, n, o int32
	var ca, cb, cc, cd, aK, p, aL, O, al, ce, aM, cf, aN, cg, ch, c int32
	var aO, q, am, aP, aQ, an, aR, aS, P, ao, ci, cj, f, ck, aT, cl int32
	var aU, cm, cn, d, aV, aW, co, cp, ap, aq, aX, aY, aZ, a0, a1, r int32
	var Q, a2, cq, i, a3, B, a4, a5, a6, a7, R, a8, a9, ba, bb, bc int32
	var bd, cr, be, cs, bf, ct, cu, g, bg, bh, cv, bi, s, bj, bk, bl int32
	var bm, bn, C, bo, cw, cx, h, cy, bp, cz, bq, cA, cB, e, br, bs int32
	var cC, cD, ar, as, bt, bu, bv, bw, S, t, bx, by, cE, j, bz, D int32
	var bA, bB, bC, bD, T, at, au, bE, bF, bG, bH, U, V, bI, av, aw int32
	var ax, ay, az, bJ, u, v, w, x, bK, bL, y, z, E, A, F, G int32
	var H, I, bM, W, X, Y, bN, bO, k, l, bP, bQ, Z, bR, bS, aa int32
	var bT, bU, J, ab, cF, cG, cH, ac, bV, bW, ad, bX, bY, bZ, K int32
	var cI int64
	_, _ = b6, cH
	b0 = m.G0
	b = b0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	cI = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto o
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 24573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 18628
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, N+88888, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	bZ = m.G1
	Fn1227(m, bZ+24550, 216, bZ+1069)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bV {
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bW
	if bW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 24573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 18628
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, ab+88888, b+32)
	a = m.M
	goto c
G:
	J = n + 2
	goto a
H:
	J = n + 3
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = m.Env.PyObject_Size(m, O)
	a = m.M
	if al != -1 {
		goto I
	}
	bL = 217
J:
	y = 0
	z = y
	E = y
	A = y
	F = y
	G = y
	H = y
	I = bL
g:
	Fn1203(m, E)
	a = m.M
	Fn1203(m, G)
	a = m.M
	Fn1203(m, H)
	a = m.M
	Fn1203(m, F)
	a = m.M
	bM = m.G1
	Fn1227(m, bM+24550, I, bM+1069)
	a = m.M
	if A == 0 {
		k = z
		l = aL
		goto j
	}
	W = z
	X = aL
	Y = A
K:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		k = W
		l = X
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		k = W
		l = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	k = W
	l = X
j:
	if k == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		K = l
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		K = l
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU
	if bU != 0 {
		K = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = l
	goto e
q:
	aG = (2 - l2) & 3
	if aG == 0 {
		ak = l2
		goto L
	}
	ai = l2
	aj = b + 72 + l2<<2
	aH = aG
M:
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b9 == 0 {
		J = ai
		goto a
	}
	aI = ai + 1
	aJ = aH + -1
	if aJ != 0 {
		ai = aI
		aj = aj + 4
		aH = aJ
		goto M
	}
	ak = aI
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = ak
	o = b + 72 + ak<<2
N:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if ca == 0 {
		J = n
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cb != 0 {
		goto O
	}
	J = n + 1
	goto a
D:
	b7 = m.G1
	b8 = Fn1354(m, l3, aB, b+56, b+72, l2, L, b7+24573)
	a = m.M
	if b8 < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aF + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto f
p:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	b2 = m.G1
	b3 = Fn1354(m, l3, aB, b+56, b+72, l2, L, b2+24573)
	a = m.M
	if b3 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto p
O:
	cc = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cc == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cd == 0 {
		goto H
	}
	aK = n + 4
	if aK != 2 {
		n = aK
		o = o + 16
		goto N
	}
	goto f
I:
	ce = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aN == 0 {
		goto T
	}
	cg = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, p, aM)
	a = m.M
	c = cg
U:
	if c != 0 {
		goto V
	}
	bL = 219
	goto J
T:
	ch = m.Env.PyObject_GetAttr(m, p, aM)
	a = m.M
	c = ch
	goto U
V:
	aO = 220
	q = m.Env.PyLong_FromSsize_t(m, al)
	a = m.M
	if q != 0 {
		goto W
	}
	am = 0
	u = am
	v = am
	w = am
	x = aO
b:
	bK = 0
	z = bK
	E = bK
	A = c
	F = u
	G = v
	H = w
	I = x
	goto g
W:
	aP = 0
	aQ = Fn1408(m, q, c)
	a = m.M
	if !(aP <= aQ) {
		an = 0
		z = an
		E = q
		A = c
		F = an
		G = aP
		H = an
		I = aO
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if aQ == 0 {
		goto X
	}
	P = 221
	ao = 0
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3])))
	f = Fn1220(m, cj)
	a = m.M
	if f == ao {
		az = ao
		goto m
	}
	ck = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[8])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aU == 0 {
		goto Y
	}
	cm = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, f, aT)
	a = m.M
	d = cm
Z:
	if d != 0 {
		goto aa
	}
	u = 0
	v = ao
	w = f
	x = P
	goto b
m:
	bJ = 0
	u = bJ
	v = az
	w = bJ
	x = P
	goto b
X:
	cr = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[9])))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if bf == 0 {
		goto ab
	}
	ct = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, p, be)
	a = m.M
	g = ct
ac:
	bg = 0
	if g != 0 {
		goto ad
	}
	bh = 0
	u = bh
	v = bg
	w = bh
	x = 223
	goto b
Y:
	cn = m.Env.PyObject_GetAttr(m, f, aT)
	a = m.M
	d = cn
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G28
	if co == cp {
		goto ae
	}
	a1 = b + 60
	r = d
	Q = 0
	a2 = -2147483648
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	cq = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[10])))
	if i == 0 {
		a8 = r
		a9 = Q
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ah:
	B = m.Env.PyObject_Vectorcall(m, r, a1, a2, i)
	a = m.M
	Fn1203(m, Q)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	R = 0
	if B != 0 {
		goto ai
	}
	a8 = 0
	a9 = R
ag:
	u = a8
	v = a9
	w = 0
	x = P
	goto b
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + 1
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aY + 1
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	a1 = b + 56
	r = ap
	Q = aq
	a2 = 1
	goto af
ai:
	ba = 0
	Fn1264(m, B, ba, ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		az = R
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		az = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bd = 0
	u = bd
	v = R
	w = bd
	x = P
	goto b
ab:
	cu = m.Env.PyObject_GetAttr(m, p, be)
	a = m.M
	g = cu
	goto ac
ad:
	cv = m.G5
	if g == cv {
		goto w
	}
	bi = 224
	s = m.Env.PyLong_FromSsize_t(m, al)
	a = m.M
	if s == 0 {
		U = bg
		V = bi
		goto h
	}
	bj = 0
	bk = Fn1369(m, s, g)
	a = m.M
	if bj <= bk {
		goto al
	}
	bl = 0
	z = g
	E = s
	A = c
	F = bl
	G = bj
	H = bl
	I = bi
	goto g
n:
	z = g
	E = 0
	A = c
	F = av
	G = aw
	H = ax
	I = ay
	goto g
h:
	bI = 0
	av = bI
	aw = U
	ax = bI
	ay = V
	goto n
w:
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bH + 1
am:
	W = g
	X = O
	Y = c
	goto K
al:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if bk == 0 {
		goto w
	}
	C = 225
	bo = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[3])))
	h = Fn1220(m, cx)
	a = m.M
	if h != 0 {
		goto an
	}
	at = bo
	au = 0
y:
	av = at
	aw = au
	ax = 0
	ay = C
	goto n
ao:
	bE = 0
	Fn1264(m, D, bE, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		U = T
		V = C
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		U = T
		V = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	U = T
	V = C
	goto h
an:
	cy = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[11])))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bq == 0 {
		goto ap
	}
	cA = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	e = cA
aq:
	if e != 0 {
		goto ar
	}
	av = bo
	aw = 0
	ax = h
	ay = C
	goto n
ap:
	cB = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	e = cB
	goto aq
ar:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cD = m.G28
	if cC == cD {
		goto as
	}
	S = 0
	t = e
	bx = b + 60
	by = -2147483648
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cE = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[10])))
	if j == 0 {
		at = S
		au = t
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
au:
	D = m.Env.PyObject_Vectorcall(m, t, bx, by, j)
	a = m.M
	Fn1203(m, S)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	T = 0
	if D != 0 {
		goto ao
	}
	at = 0
	au = T
	goto y
as:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bt {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bt + 1
av:
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aw:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	S = as
	t = ar
	bx = b + 56
	by = 1
	goto at
}
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bJ, b, bK, Z, aa, al, bL, bM, s, G, bN, bO, bP, H, am int32
	var I, z, J, an, bQ, bR, bS, K, bT, bU, bV, ao, ap, bW, aq, bX int32
	var ar, bY, bZ, k, as, at, au, av, b0, b1, l, b2, aw, b3, ax, b4 int32
	var b5, d, ay, az, aA, aB, aC, n, b6, b7, L, t, aD, aE, aF, aG int32
	var b8, aH, ab, b9, aI, A, u, aJ, aK, aL, aM, B, aN, aO, aP, aQ int32
	var aR, aS, aT, C, ac, aU, aV, aW, aX, N, ad, ca, cb, cc, aY, aZ int32
	var cd, ce, y, a0, ae, a1, O, cf, c, a2, a3, cg, a4, ch, ci, cj int32
	var a5, e, ck, a6, af, cl, a7, ag, cm, cn, a8, co, cp, cq, cr, a9 int32
	var D, ba, bb, cs, f, bc, bd, ct, be, cu, cv, cw, g, cx, bf, ah int32
	var cy, bg, cz, cA, bh, cB, cC, cD, cE, bi, P, bj, bk, bl, bm, E int32
	var Q, bn, bo, ai, bp, h, i, j, bq, br, R, S, bs, aj, bt, bu int32
	var T, U, V, bv, bw, bx, W, X, v, w, x, by, o, p, q, bz int32
	var bA, bB, bC, bD, bE, bF, bG, r, Y, bH, bI, F int32
	var cF int64
	_, _, _, _, _ = bP, bS, bV, cj, cw
	ak = 0
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	bK = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	if l3 == ak {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto b
	}
	if Z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 25223
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+88888, b+48)
	a = m.M
b:
	bF = m.G1
	Fn1227(m, bF+25174, 607, bF+1069)
	a = m.M
	F = 0
e:
	m.G0 = b + 128
	return F
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		F = r
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		F = r
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		F = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = r
	goto e
p:
	bG = m.G1
	Fn1227(m, bG+25174, 608, bG+1069)
	a = m.M
	r = 0
	goto d
J:
	bW = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[13])))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if ar == 0 {
		goto K
	}
	bY = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, J, aq)
	a = m.M
	k = bY
L:
	if k == 0 {
		goto p
	}
	as = 610
	at = m.Env.PyObject_Size(m, I)
	a = m.M
	if at == -1 {
		ae = as
		goto q
	}
	au = 0
	av = m.Env.PyObject_Size(m, k)
	a = m.M
	if av == -1 {
		v = as
		w = au
		x = au
		goto c
	}
	if at <= av {
		goto M
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[3])))
	l = Fn1220(m, b1)
	a = m.M
	if l != 0 {
		goto N
	}
	ae = 611
q:
	a1 = 0
	v = ae
	w = a1
	x = a1
c:
	by = m.G1
	Fn1227(m, by+25174, v, by+1069)
	a = m.M
	o = w
	p = x
	q = 0
f:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if p == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if o == 0 {
		r = q
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = q
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = q
	goto d
O:
	if s == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if J != 0 {
		goto J
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 36739
	bQ = m.G19
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, an+48262, b)
	a = m.M
	goto p
n:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	I = H
	goto l
o:
	bL = m.G1
	bM = Fn1354(m, l3, l1+l2<<2, b+112, b+108, l2, Z, bL+25223)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		I = s
		goto l
	}
	if s != 0 {
		I = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 25223
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 89434
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+88888, b+80)
	a = m.M
	goto b
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto o
K:
	bZ = m.Env.PyObject_GetAttr(m, J, aq)
	a = m.M
	k = bZ
	goto L
g:
	v = W
	w = 0
	x = X
	goto c
s:
	v = 615
	w = f
	x = c
	goto c
t:
	o = bw
	p = bx
	q = 0
	goto f
h:
	bv = m.G1
	Fn1227(m, bv+25174, T, bv+1069)
	a = m.M
	bw = U
	bx = V
	goto t
i:
	aj = 615
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		T = aj
		U = f
		V = c
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		T = aj
		U = f
		V = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	T = aj
	U = f
	V = c
	goto h
j:
	bs = m.G1
	Fn1227(m, bs+25174, S, bs+1069)
	a = m.M
	bw = 0
	bx = R
	goto t
a:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		R = h
		S = j
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		R = h
		S = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = h
	S = j
	goto j
m:
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	ai = 0
	bp = 611
	if Q == ai {
		R = ai
		S = bp
		goto j
	}
	h = ai
	i = Q
	j = bp
	goto a
R:
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	E = n
	Q = L
	goto m
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	cf = m.G9
	c = Fn1223(m, cf, b+116, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if c != 0 {
		goto T
	}
	v = a0
	w = O
	x = 0
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	aW = b + 116
	aX = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[14])))
	ad = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[15])))
	if ad != ca {
		goto U
	}
	aY = 24
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(N+aY)))
	if aZ == 0 {
		goto x
	}
	cd = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aW, -2147483646, 0)
	a = m.M
	y = cd
W:
	a0 = 613
	if y != 0 {
		goto S
	}
	ae = a0
	goto q
N:
	b2 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[16])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if ax == 0 {
		goto X
	}
	b4 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, l, aw)
	a = m.M
	d = b4
Y:
	if d != 0 {
		goto Z
	}
	E = l
	Q = 0
	goto m
X:
	b5 = m.Env.PyObject_GetAttr(m, l, aw)
	a = m.M
	d = b5
	goto Y
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aA = 0
	aB = 611
	aC = m.Env.PyObject_Size(m, k)
	a = m.M
	if aC == -1 {
		h = aA
		i = d
		j = aB
		goto a
	}
	n = m.Env.PyLong_FromSsize_t(m, aC)
	a = m.M
	if n == 0 {
		h = aA
		i = d
		j = aB
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G28
	if b6 != b7 {
		goto aa
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	b8 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[10])))
	if aH == 0 {
		goto R
	}
	A = L
	u = aH
	aJ = b + 112
	aK = t
	aL = 1
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
ae:
	B = m.Env.PyObject_Vectorcall(m, A, aJ, aL, u)
	a = m.M
	Fn1203(m, aK)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if B != 0 {
		goto af
	}
	aT = 0
	T = 611
	U = aT
	V = aT
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[10])))
	if aI == ab {
		E = n
		Q = d
		goto m
	}
	A = d
	u = aI
	aJ = b + 116
	aK = ab
	aL = -2147483648
	goto ad
af:
	C = 0
	Fn1264(m, B, C, C)
	a = m.M
	ac = 611
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		W = ac
		X = C
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		W = ac
		X = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	W = ac
	X = C
	goto g
x:
	ce = m.Env.PyObject_VectorcallDict(m, N, aW, int32(-2147483646), int32(0))
	a = m.M
	y = ce
	goto W
U:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cb&8 == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aY = cc
	goto V
T:
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cg == 0 {
		a4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4 + 36739
		ch = m.G19
		ci = *(*int32)(unsafe.Add(a, uint32(ch)))
		cj = m.Env.PyErr_Format(m, ci, a4+48262, b+16)
		a = m.M
		v = 614
		w = O
		x = c
		goto c
	}
	a5 = 614
	e = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e == 0 {
		v = a5
		w = O
		x = c
		goto c
	}
	ck = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[17])))
	af = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	if a7 == 0 {
		goto ag
	}
	ag = 614
	cm = m.G1
	cn = m.Env.Py_EnterRecursiveCall(m, cm+9520)
	a = m.M
	if cn != 0 {
		h = c
		i = e
		j = ag
		goto a
	}
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, af, a6, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a8 != 0 {
		D = a8
		goto D
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co != 0 {
		h = c
		i = e
		j = ag
		goto a
	}
	cp = m.G1
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+36487)
	a = m.M
	h = c
	i = e
	j = ag
	goto a
D:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	cs = m.G9
	f = Fn1223(m, cs, b+116, -2147483647)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if f == 0 {
		W = a5
		X = c
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ct != 0 {
		goto ah
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 14402
	cu = m.G19
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, be+48262, b+32)
	a = m.M
	goto s
ag:
	a9 = m.Env.PyObject_Call(m, af, a6, e)
	a = m.M
	if a9 != 0 {
		D = a9
		goto D
	}
	h = c
	i = e
	j = 614
	goto a
ah:
	g = m.Env.PyDict_Copy(m, f)
	a = m.M
	if g == 0 {
		goto s
	}
	cx = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[17])))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if bg == 0 {
		goto ai
	}
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+9520)
	a = m.M
	if cA != 0 {
		goto i
	}
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, ah, bf, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bh != 0 {
		P = bh
		goto G
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto i
	}
	cC = m.G1
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+36487)
	a = m.M
	goto i
G:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		o = f
		p = c
		q = P
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		o = f
		p = c
		q = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
	p = c
	q = P
	goto f
ai:
	bi = m.Env.PyObject_Call(m, ah, bf, g)
	a = m.M
	if bi == 0 {
		goto i
	}
	P = bi
	goto G
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, r, bz, K, L, ag, N, bA, bB, ah, bC, ai, bD, aj, O int32
	var ak, bE, al, bF, am, P, an, bG, ao, bH, ap, Q, aq, bI, ar, bJ int32
	var as, R, at, bK, s, au, S, bL, t, bM, bN, bO, u, av, aw, T int32
	var ax, bP, l, bQ, ay, az, bR, aA, bS, bT, aB, U, bU, bV, bW, bX int32
	var v, aC, w, V, c, W, X, Y, bY, aD, bZ, n, b0, b1, x, b2 int32
	var b3, b4, y, aE, aF, z, aG, aH, A, aI, aJ, B, aK, aL, C, aM int32
	var aN, aO, Z, b5, b6, b7, b8, aP, f, b9, ca, cb, cc, cd, aa, aQ int32
	var aR, aS, ce, aT, cf, aU, cg, aV, ch, ci, d, aW, cj, ab, ck, o int32
	var aX, aY, cl, cm, cn, aZ, g, co, cp, ac, ad, a0, a1, a2, a3, e int32
	var h, a4, a5, a6, cq, k, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var ae, bh, bi, i, j, bj, D, p, bk, bl, E, bm, bn, F, bo, bp int32
	var G, bq, br, H, bs, bt, I, bu, bv, J, bw, bx, q int32
	var af, cr, cs, ct int64
	_, _ = bO, b4
	by = m.G0
	b = by - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	r = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	cr = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if l3 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto g
	}
	if K == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 60546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 89434
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, x+88888, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	aO = m.G1
	Fn1783(m, aO+60520, 395, aO+2303)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
w:
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		q = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		q = p
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = p
	goto c
a:
	bj = m.G1
	Fn1783(m, bj+60520, j, bj+2303)
	a = m.M
	D = i
	p = 0
	goto w
d:
	aW = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ab, ck)
	a = m.M
	if o == 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		g = o
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
	g = o
y:
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cp = m.G28
	if co == cp {
		goto K
	}
	e = 0
	h = g
	a4 = -2147483648
	a5 = b + 96 | 4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	a6 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	k = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
	if k == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
N:
	a8 = m.Env.PyObject_Vectorcall(m, h, a5, a4, k)
	a = m.M
	if e == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if a8 != 0 {
		D = d
		p = a8
		goto w
	}
	i = d
	j = 419
	goto a
e:
	ce = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aT {
		goto O
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aT + 1
O:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = m.G5
	if 1073741823 < aU {
		d = cg
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	ch = m.G5
	if aV != 0 {
		d = ch
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ci = m.G5
	d = ci
	goto d
B:
	if aS != 0 {
		goto e
	}
	d = c
	goto d
f:
	aP = 416
	f = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if f != 0 {
		goto P
	}
	i = c
	j = aP
	goto a
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G27
	if Z == b5 {
		goto f
	}
	b6 = m.G26
	if Z != b6 {
		goto R
	}
	if c == n {
		goto e
	}
	goto f
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
S:
	bZ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[26])))
	b0 = m.G5
	if n != b0 {
		goto Q
	}
	b1 = m.G5
	if c != b1 {
		goto f
	}
	goto e
u:
	if l2 != 1 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bP = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bP)))
	if l < 1073741824 {
		goto U
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
V:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	U = bR
W:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	if 1073741823 < U {
		goto C
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = U + 1
C:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[26])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = m.G5
	V = w
	c = v
	W = w
	X = w
	Y = w
	goto s
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
v:
	N = 0
	bA = m.G1
	bB = Fn1888(m, l3, l1+l2<<2, b+96, N, b+64, l2, K, bA+60546, N)
	a = m.M
	if bB < N {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		O = ah
		goto Y
	}
	bC = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ai {
		goto Z
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ai + 1
Z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	O = aj
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		P = ak
		goto aa
	}
	bE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < al {
		goto ab
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	P = am
aa:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		Q = an
		goto ac
	}
	bG = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ao {
		goto ad
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao + 1
ad:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	Q = ap
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		R = aq
		goto ae
	}
	bI = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ar {
		goto af
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar + 1
af:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	R = as
ae:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		S = at
		goto ag
	}
	bK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[26])))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	S = s
ag:
	if l2 != 0 {
		V = R
		c = S
		W = O
		X = P
		Y = Q
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bL != 0 {
		V = R
		c = S
		W = O
		X = P
		Y = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 60546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, t+88888, b+32)
	a = m.M
	goto g
H:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto v
aj:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if l < 1073741822 {
		goto ak
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	goto C
U:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if l != 1073741823 {
		goto aj
	}
	goto V
ak:
	bT = m.G5
	aB = l + 3
	*(*int32)(unsafe.Add(a, uint32(bT))) = aB
	U = aB
	goto W
R:
	b7 = m.G10
	if Z != b7 {
		goto f
	}
	if c == n {
		goto e
	}
	b8 = m.Env.PyUnicode_Equal(m, c, n)
	a = m.M
	aS = base.B2i32(b8 != 0)
	goto B
P:
	b9 = m.G11
	if f == b9 {
		goto D
	}
	ca = m.G12
	if f == ca {
		goto D
	}
	cb = m.G5
	if f != cb {
		goto al
	}
D:
	cc = m.G11
	aa = base.B2i32(f == cc)
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if 0 <= aa {
		aS = aa
		goto B
	}
	i = c
	j = aP
	goto a
al:
	cd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	aa = cd
	goto am
J:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto F
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aY, cm)
	a = m.M
	if cn != 0 {
		goto an
	}
	i = d
	j = 419
	goto a
F:
	aZ = Fn1799(m, ab)
	a = m.M
	if aZ != 0 {
		g = aZ
		goto y
	}
	i = d
	j = 419
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
K:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	e = ad
	h = ac
	a4 = 1
	a5 = b + 96
	goto L
M:
	if e == 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ae = 419
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		i = d
		j = ae
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		i = d
		j = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	j = ae
	goto a
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 59480
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5029
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 18628
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn1783(m, a6+59454, 1718, a6+2303)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn1888(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+59480, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4318
	goto G
H:
	aP = i + 89434
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn1783(m, bA+59454, 1750, bA+2303)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn1799(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 61521
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5029
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 18628
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn1783(m, a6+61495, 1775, a6+2303)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn1888(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+61521, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4318
	goto G
H:
	aP = i + 89434
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn1783(m, bA+61495, 1812, bA+2303)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn1799(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 59644
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5029
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 18628
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn1783(m, a6+59618, 1995, a6+2303)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn1888(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+59644, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4318
	goto G
H:
	aP = i + 89434
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn1783(m, bA+59618, 2029, bA+2303)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn1799(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 59601
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5029
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 18628
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn1783(m, a6+59575, 2054, a6+2303)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn1888(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+59601, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4318
	goto G
H:
	aP = i + 89434
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn1783(m, bA+59575, 2088, bA+2303)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn1799(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, i, bD, ak, r, A, B, al, C, bE, bF, am, s, an, D int32
	var ao, bG, ap, bH, aq, E, ar, bI, as, bJ, at, F, au, bK, av, bL int32
	var aw, G, ax, bM, ay, bN, az, H, aA, bO, aB, bP, aC, I, aD, bQ int32
	var aE, bR, aF, J, aG, bS, aH, bT, aI, K, aJ, bU, aK, bV, aL, L int32
	var bW, t, bX, bY, bZ, N, aM, u, aN, b0, j, b1, aO, aP, b2, aQ int32
	var b3, b4, aR, O, b5, b6, aS, v, b7, b8, b9, w, P, x, aT, aU int32
	var aV, aW, ca, cb, Q, cc, cd, aX, ce, cf, R, cg, ch, aY, ci, cj int32
	var S, ck, cl, aZ, cm, cn, T, co, cp, d, k, U, V, W, X, Y int32
	var Z, aa, ab, a0, cq, cr, ac, cs, n, a1, a2, ct, cu, cv, a3, e int32
	var cw, cx, ad, ae, a4, a5, a6, a7, c, g, a8, a9, ba, cy, h, bb int32
	var f, bc, bd, be, bf, bg, bh, bi, cz, af, cA, o, bj, bk, bl, cB int32
	var cC, cD, ag, cE, ah, p, bm, cF, cG, cH, bn, bo, bp, bq, br, bs int32
	var bt, bu, cI, bv, bw, y, ai, bx, l, aj, z, by, bz, bA, bB int32
	var q, cJ, cK, cL, cM, cN int64
	_, _ = bZ, b9
	bC = m.G0
	b = bC - 160
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	i = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	cJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	r = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < r {
		w = r
		goto c
	}
	if A == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 59555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, v+88888, b)
	a = m.M
	w = 0
c:
	P = w
A:
	x = *(*int32)(unsafe.Add(a, uint32(b+64+P)))
	if x == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	aV = P + 4
	if aV != 40 {
		P = aV
		goto A
	}
	aW = m.G1
	Fn1783(m, aW+59529, 3050, aW+2303)
	a = m.M
	bB = 0
B:
	m.G0 = b + 160
	return bB
e:
	a0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if n == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a1 + 1
	e = n
m:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G28
	if cw == cx {
		goto D
	}
	c = 0
	g = e
	a8 = b + 112 | 4
	a9 = -2147483648
E:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	ba = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	h = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[44])))
	if h == 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bb + 1
G:
	f = m.Env.PyObject_Vectorcall(m, g, a8, a9, h)
	a = m.M
	if c == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if f == 0 {
		goto b
	}
	bi = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[22])))
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[45])))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cz, af, cA)
	a = m.M
	if o == 0 {
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if bj < 1073741824 {
		goto I
	}
	if k != o {
		goto g
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if bv <= 1073741823 {
		goto J
	}
	l = f
a:
	aj = 0
K:
	z = *(*int32)(unsafe.Add(a, uint32(b+64+aj)))
	if z == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	bA = aj + 4
	if bA != 40 {
		aj = bA
		goto K
	}
	bB = l
	goto B
p:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	if 1073741823 < Q {
		goto L
	}
	cd = m.G5
	aX = Q + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aX
	R = aX
M:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	if 1073741823 < R {
		goto N
	}
	ch = m.G5
	aY = R + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = aY
	S = aY
O:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	if 1073741823 < S {
		goto P
	}
	cl = m.G5
	aZ = S + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aZ
	T = aZ
Q:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	if 1073741823 < T {
		goto R
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = T + 1
R:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	k = u
	U = d
	V = d
	W = d
	X = d
	Y = d
	Z = d
	aa = d
	ab = d
	goto e
q:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	Q = cb
	goto p
k:
	if l2 != 1 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aM + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	u = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	b0 = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b0)))
	if j < 1073741824 {
		goto U
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
V:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = b2
W:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	if 1073741823 < O {
		goto q
	}
	b6 = m.G5
	aS = O + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aS
	Q = aS
	goto p
l:
	C = 0
	bE = m.G1
	bF = Fn1888(m, l3, l1+l2<<2, b+112, C, b+64, l2, A, bE+59555, C)
	a = m.M
	if bF < C {
		w = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am != 0 {
		D = am
		goto X
	}
	s = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	D = s
X:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		E = ao
		goto Z
	}
	bG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ap {
		goto aa
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	E = aq
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		F = ar
		goto ab
	}
	bI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < as {
		goto ac
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	F = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au != 0 {
		G = au
		goto ad
	}
	bK = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < av {
		goto ae
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	G = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax != 0 {
		H = ax
		goto af
	}
	bM = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ay {
		goto ag
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	H = az
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA != 0 {
		I = aA
		goto ah
	}
	bO = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aB {
		goto ai
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aB + 1
ai:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	I = aC
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD != 0 {
		J = aD
		goto aj
	}
	bQ = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aE {
		goto ak
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	J = aF
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		K = aG
		goto al
	}
	bS = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aH {
		goto am
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	K = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		L = aJ
		goto an
	}
	bU = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aK {
		goto ao
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	L = aL
an:
	if l2 != 0 {
		k = D
		U = L
		V = E
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bW != 0 {
		k = D
		U = L
		V = E
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 59555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, t+88888, b+32)
	a = m.M
	w = r
	goto c
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto l
aq:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if j < 1073741822 {
		goto ar
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	goto q
U:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	if j != 1073741823 {
		goto aq
	}
	goto V
ar:
	b4 = m.G5
	aR = j + 3
	*(*int32)(unsafe.Add(a, uint32(b4))) = aR
	O = aR
	goto W
L:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	R = cf
	goto M
N:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	S = cj
	goto O
P:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	T = cn
	goto Q
r:
	if 1073741823 < ai {
		l = y
		goto a
	}
	bx = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		l = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = y
	goto a
s:
	bu = m.G1
	Fn1783(m, bu+59529, bt, bu+2303)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	y = 0
	ai = cI
	goto r
t:
	bt = 3101
	goto s
u:
	bs = m.G1
	Fn1783(m, bs+59529, 3089, bs+2303)
	a = m.M
	l = 0
	goto a
C:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto as
	}
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a2, cu)
	a = m.M
	if cv == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a3 = Fn1799(m, ac)
	a = m.M
	if a3 == 0 {
		goto u
	}
	e = a3
	goto m
D:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
at:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	c = ae
	g = ad
	a8 = b + 112
	a9 = 1
	goto E
b:
	br = m.G1
	Fn1783(m, br+59529, 3089, br+2303)
	a = m.M
	l = 0
	goto a
F:
	if c == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[43])))
	cH = m.Env.PyObject_SetItem(m, f, cG, k)
	a = m.M
	if 0 <= cH {
		goto h
	}
	bt = 3102
	goto s
w:
	if 1073741823 < ah {
		goto x
	}
	bm = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if k == p {
		goto h
	}
	goto g
H:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, bl, cC)
	a = m.M
	if cD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	ag = Fn1799(m, af)
	a = m.M
	if ag == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cE
	p = ag
	goto w
I:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	ah = bk
	p = o
	goto w
x:
	if k == p {
		goto h
	}
	goto g
J:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	y = f
	ai = bw
	goto r
}
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, i, bF, T, U, ag, V, ah, W, bG, bH, ai, bI, aj, bJ int32
	var ak, n, al, bK, am, bL, an, o, ao, bM, ap, bN, aq, p, ar, bO int32
	var as, bP, at, q, au, bQ, av, bR, aw, r, ax, bS, ay, bT, az, s int32
	var bU, X, bV, Y, aA, Z, aB, bW, h, bX, aC, aD, bY, aE, bZ, b0 int32
	var aF, aa, b1, b2, aG, t, b3, b4, b5, b6, b7, ab, b8, b9, aH, ca int32
	var cb, ac, cc, cd, f, u, v, w, x, y, z, aI, ce, cf, cg, ad int32
	var ch, j, aJ, aK, ci, cj, ck, aL, d, cl, cm, ae, af, aM, aN, aO int32
	var aP, c, e, aQ, aR, aS, cn, g, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, k, A, a6, a7, B, a8, a9, C, ba, bb, D int32
	var bc, bd, E, be, bf, F, bg, bh, G, bi, bj, H, bk, bl, bm, I int32
	var co, cp, cq, J, bn, bo, K, bp, bq, L, br, bs, N, bt, bu, O int32
	var bv, bw, P, bx, by, Q, bz, bA, R, bB, bC, bD, l int32
	var S, cr, cs, ct, cu int64
	_, _ = b5, cq
	bE = m.G0
	b = bE - 144
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	i = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	cr = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	if l3 == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 60202
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, t+88888, b)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	bD = m.G1
	Fn1783(m, bD+60176, 3914, bD+2303)
	a = m.M
	l = 0
c:
	m.G0 = b + 144
	return l
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 60202
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, I+88888, b+32)
	a = m.M
	goto e
d:
	aI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ad, ch)
	a = m.M
	if j == 0 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		d = j
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	d = j
z:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G28
	if cl == cm {
		goto I
	}
	c = 0
	e = d
	aQ = b + 96 | 4
	aR = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	aS = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	g = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[52])))
	if g == 0 {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
L:
	aU = m.Env.PyObject_Vectorcall(m, e, aQ, aR, g)
	a = m.M
	if c == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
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
	if aU == 0 {
		goto a
	}
	k = aU
M:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		l = k
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		l = k
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = k
	goto c
C:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	if 1073741823 < ab {
		goto N
	}
	b9 = m.G5
	aH = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH
	ac = aH
O:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	if 1073741823 < ac {
		goto P
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ac + 1
P:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	u = f
	v = f
	w = f
	x = f
	y = f
	z = f
	goto d
D:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ab = b7
	goto C
v:
	if l2 != 2 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bW = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	if h < 1073741824 {
		goto S
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
T:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	aa = bY
U:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	if 1073741823 < aa {
		goto D
	}
	b2 = m.G5
	aG = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aG
	ab = aG
	goto C
w:
	W = 0
	bG = m.G1
	bH = Fn1888(m, l3, l1+l2<<2, b+96, W, b+64, l2, T, bG+60202, W)
	a = m.M
	if bH < W {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		n = ai
		goto V
	}
	bI = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aj {
		goto W
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aj + 1
W:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	n = ak
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		o = al
		goto X
	}
	bK = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < am {
		goto Y
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = am + 1
Y:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	o = an
X:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao != 0 {
		p = ao
		goto Z
	}
	bM = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ap {
		goto aa
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	p = aq
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar != 0 {
		q = ar
		goto ab
	}
	bO = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < as {
		goto ac
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	q = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au != 0 {
		r = au
		goto ad
	}
	bQ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < av {
		goto ae
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	r = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax != 0 {
		s = ax
		goto af
	}
	bS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay {
		goto ag
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	s = az
af:
	if 1 < uint32(l2) {
		u = n
		v = s
		w = o
		x = p
		y = q
		z = r
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bU == 0 {
		bm = l2
		goto y
	}
	X = l2 + 1
	if X == 2 {
		u = n
		v = s
		w = o
		x = p
		y = q
		z = r
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if bV == 0 {
		bm = X
		goto y
	}
	u = n
	v = s
	w = o
	x = p
	y = q
	z = r
	goto d
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto w
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ag + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto x
aj:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if h < 1073741822 {
		goto ak
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	goto D
S:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if h != 1073741823 {
		goto aj
	}
	goto T
ak:
	b0 = m.G5
	aF = h + 3
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF
	aa = aF
	goto U
N:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ac = cb
	goto O
a:
	a5 = m.G1
	Fn1783(m, a5+60176, 3952, a5+2303)
	a = m.M
	k = 0
	goto M
H:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto al
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aK, cj)
	a = m.M
	if ck == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aL = Fn1799(m, ad)
	a = m.M
	if aL == 0 {
		goto a
	}
	d = aL
	goto z
I:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
am:
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	c = af
	e = ae
	aQ = b + 96
	aR = 1
	goto J
K:
	if c == 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a0, b, V, s, W, D, X, E, Y, F, Z, a1, a2, G, aa int32
	var H, ab, I, ac, t, a3, a4, a5, a6, a7, ad, ae, J, K, a8, L int32
	var N, g, h, a9, ba, bb, bc, af, c, ag, bd, d, be, bf, bg, bh int32
	var ah, ai, bi, O, aj, bj, bk, ak, bl, P, bm, l, al, am, bn, bo int32
	var bp, an, e, bq, br, Q, R, ao, ap, aq, ar, n, i, as, at, u int32
	var au, av, aw, ax, ay, az, aA, bs, aB, bt, aC, bu, bv, j, S, bw int32
	var bx, by, aD, aE, aF, aG, aH, T, aI, aJ, v, o, p, aK, k, f int32
	var aL, aM, w, aN, aO, x, aP, aQ, y, aR, aS, q, z, bz, bA, bB int32
	var A, aT, aU, B, aV, aW, C, aX, aY, aZ, r int32
	var bC, bD int64
	_, _ = a5, bB
	U = 0
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == U {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+88888, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aZ = m.G1
	Fn2990(m, aZ+8547, 140, aZ+2285)
	a = m.M
	r = 0
e:
	m.G0 = b + 112
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 8560
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 18628
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, z+88888, b+32)
	a = m.M
	goto c
D:
	q = h + 2
	goto a
E:
	q = h + 3
	goto a
F:
	q = l2 + K
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
G:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	be = m.G11
	if c == be {
		goto q
	}
	bf = m.G12
	if c == bf {
		goto q
	}
	bg = m.G5
	if c != bg {
		goto H
	}
q:
	bh = m.G11
	ai = base.B2i32(c == bh)
I:
	if ai != 0 {
		goto J
	}
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		k = c
		f = O
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[55])))
	k = c
	f = bk
j:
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		r = f
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		r = f
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = f
	goto e
s:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		N = l2
		goto K
	}
	J = b + 64 + l2<<2
	K = 0
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == 0 {
		goto F
	}
	L = K + 1
	if ae^L != 3 {
		J = J + 4
		K = L
		goto L
	}
	N = l2 + L
K:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 64 + N<<2
	h = N
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		q = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto N
	}
	q = h + 1
	goto a
A:
	a6 = m.G1
	a7 = Fn3045(m, l3, W, b+80, b+64, l2, s, a6+8560)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto s
n:
	if l2 != 3 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a1 = m.G1
	a2 = Fn3045(m, l3, W, b+80, b+64, l2, s, a1+8560)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto o
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto p
N:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto E
	}
	af = h + 4
	if af != 3 {
		g = g + 16
		h = af
		goto M
	}
	goto f
b:
	aK = m.G1
	Fn2990(m, aK+8547, p, aK+2285)
	a = m.M
	k = o
	f = 0
	goto j
H:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto I
	}
	o = c
	p = 141
	goto b
J:
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[56])))
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if l == 0 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		e = l
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	e = l
t:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G28
	if bq == br {
		goto V
	}
	n = e
	i = 0
	as = b + 84
	at = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	u = Fn2989(m, n, as, at)
	a = m.M
	if i == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if u != 0 {
		goto X
	}
	o = c
	p = 143
	goto b
U:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Y
	}
	o = c
	p = 143
	goto b
v:
	an = Fn2997(m, P)
	a = m.M
	if an != 0 {
		e = an
		goto t
	}
	o = c
	p = 143
	goto b
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
V:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	n = Q
	i = R
	as = b + 80
	at = 2
	goto W
X:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
ab:
	bs = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[58])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aC == 0 {
		goto ac
	}
	bu = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	j = bu
ad:
	if j == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	S = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aD = m.Env.PyObject_VectorcallMethod(m, by, b+80, int32(-2147483642), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if aD == 0 {
		goto af
	}
	k = u
	f = aD
	goto j
ac:
	bv = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	j = bv
	goto ad
g:
	o = u
	p = v
	goto b
ae:
	T = 144
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		v = T
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		v = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = T
	goto g
af:
	v = 144
	goto g
}
func Fn4397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bH, b, q, bI, bJ, ag, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ah, K, bT, ai, bU, bV, s, aj, ak, bW, t, al, am, bX, bY, r int32
	var an, ao, C, bZ, ap, L, b0, aq, b1, b2, ar, D, as, u, at, b3 int32
	var b4, b5, c, au, av, aw, b6, N, b7, b8, b9, ca, cb, cc, ax, ay int32
	var cd, az, aA, aB, aC, ce, cf, cg, ch, aD, ci, cj, E, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aE, f, cx, O, cy, cz int32
	var cA, cB, cC, P, aF, aG, cD, cE, cF, cG, cH, cI, Q, aH, aI, d int32
	var cJ, aJ, cK, cL, cM, cN, cO, cP, aK, aL, cQ, aM, aN, x, aO, aP int32
	var cR, aQ, cS, aR, aS, cT, cU, F, aT, aU, G, H, e, aV, aW, R int32
	var aX, aY, aZ, a0, cV, I, a1, a2, k, cW, y, S, cX, g, cY, h int32
	var cZ, c0, c1, c2, a3, c3, a4, T, a5, U, V, a6, a7, W, a8, c4 int32
	var z, a9, X, Y, ba, c5, bb, Z, v, c6, c7, c8, J, aa, bc, ab int32
	var bd, c9, be, ac, bf, da, bg, A, ad, db, ae, dc, i, bh, bi, dd int32
	var bj, j, bk, l, bl, bm, bn, bo, B, bp, bq, br, bs, n, o, p int32
	var bt, bu, bv, bw, bx, by, bz, de, df, w, bA, bB, dg, dh, bC, bD int32
	var bE, bF, di, bG int32
	var dj int64
	_, _ = cw, cC
	af = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bI {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bG = af
	}
L:
	m.G0 = b + 80
	return bG
s:
	di = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = di
	goto L
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4308(m, l0)
	a = m.M
	goto s
b:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW == 0 {
		goto h
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if S != 0 {
		goto M
	}
	g = 0
N:
	cY = m.G37
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	if g == h {
		i = S
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if -1 < c0 {
		goto l
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if c1&64 == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < a3 {
		goto t
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if c3&64 == 0 {
		goto t
	}
	a4 = 1
	if g == h {
		z = a4
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if T == 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 <= a5 {
		goto Q
	}
	a9 = 0
R:
	ae = a9
u:
	if ae == 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)+88))
	i = dc
O:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bh
	if i != 0 {
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	n = dd
	o = bj
	p = bh
e:
	if n == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz + 33445
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	w = m.Env.PyObject_CallFunction(m, df, bz+18628, b)
	a = m.M
	if w != 0 {
		goto T
	}
	if i == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB == 0 {
		bE = i
		goto v
	}
c:
	bF = m.G1
	Fn4298(m, bF+79869, k, bF+1355)
	a = m.M
	goto h
U:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
i:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		goto h
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = a0 + 1
	goto h
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if e == 1 {
		goto U
	}
	if e != 0 {
		k = aw
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto i
j:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = G
	goto a
q:
	cJ = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[62])))
	if aJ != cK {
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cL == 0 {
		goto W
	}
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+2970)
	a = m.M
	x = -1
x:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		e = x
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		G = x
		H = d
		goto j
	}
	e = x
	goto a
k:
	if f != 0 {
		goto X
	}
	Fn4398(m, c)
	a = m.M
	e = -1
	goto a
Y:
	if 1073741823 < D {
		k = C
		goto b
	}
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		k = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = C
	goto b
K:
	if l2 != 0 {
		goto i
	}
	k = 96
	goto b
J:
	bJ = m.G5
	if l2 == bJ {
		goto Z
	}
	ag = 92
	if l2 == 0 {
		k = ag
		goto b
	}
	bK = m.G1
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+48817)
	a = m.M
	k = ag
	goto b
Z:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[63])))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bR = m.Env.PyObject_SetItem(m, bO, bP, bQ)
	a = m.M
	if !(0 <= bR) {
		k = 93
		goto b
	}
	bS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[64])))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if ai == 0 {
		goto aa
	}
	bU = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, K, ah)
	a = m.M
	s = bU
ab:
	if s != 0 {
		goto ac
	}
	k = 94
	goto b
aa:
	bV = m.Env.PyObject_GetAttr(m, K, ah)
	a = m.M
	s = bV
	goto ab
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bW = m.G5
	if s != bW {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)+16))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
ad:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	r = m.Env.PyObject_VectorcallMethod(m, bY, b+48, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	C = 95
	if r == 0 {
		k = C
		goto b
	}
	bZ = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[64])))
	L = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aq == 0 {
		goto ae
	}
	b1 = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, L, ap, r)
	a = m.M
	ar = b1
af:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar < 0 {
		goto Y
	}
	if 1073741823 < D {
		goto r
	}
	as = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(q)+16))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
ag:
	dj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(dj, int64(32))
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	c = m.Env.PyObject_VectorcallMethod(m, b5, b+48, int32(-2147483644), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aw = 96
	if c == 0 {
		k = aw
		goto b
	}
	b6 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	if N != b7 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b8 == 0 {
		goto ai
	}
	b9 = m.G1
	ca = m.G6
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+2970)
	a = m.M
	e = -1
	goto a
ae:
	b2 = m.Env.PyObject_SetAttr(m, L, ap, r)
	a = m.M
	ar = b2
	goto af
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if aB == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto B
	}
	ce = m.T0[aC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = ce
	goto k
ai:
	cc = m.G5
	ax = Fn4313(m, c, cc, b+76)
	a = m.M
	if ax != 1 {
		e = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	if az == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aA == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aA
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
B:
	cf = m.G72
	if N != cf {
		goto D
	}
	cg = m.Env.PyGen_GetCode(m, c)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+25)))
	if ch&1 == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aD {
		d = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
	d = c
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[66])))
	E = m.Env.PyObject_VectorcallMethod(m, cj, b+48, int32(-2147483647), int32(0))
	a = m.M
	if E != 0 {
		f = E
		goto k
	}
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_ExceptionMatches(m, cl)
	a = m.M
	if cm == 0 {
		f = E
		goto k
	}
	cn = m.G1
	co = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[66])))
	cq = m.Env.PyObject_HasAttr(m, c, cp)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, co)
	a = m.M
	if cq != 0 {
		f = E
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = m.G1
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+33611, b+32)
	a = m.M
	e = -1
	goto a
X:
	cx = m.Env.PyIter_Check(m, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cx != 0 {
		goto ak
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = m.G1
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, cz+89228, b+16)
	a = m.M
	P = -1
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		e = P
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		G = P
		H = f
		goto j
	}
	e = P
	goto a
ak:
	cD = m.G73
	cE = m.G1
	if O == cD {
		goto al
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[62])))
	if O != cF {
		d = f
		goto q
	}
al:
	cG = m.G1
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+48944)
	a = m.M
	Q = -1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		e = Q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI == 0 {
		G = Q
		H = f
		goto j
	}
	e = Q
	goto a
V:
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	aQ = m.T0[cR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ == 0 {
		goto am
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	if aR == 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
W:
	cP = m.G5
	aK = Fn4313(m, d, cP, b+76)
	a = m.M
	if aK != 1 {
		x = aK
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+40))
	if aM == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto x
am:
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = Fn4328(m, cT, b+76)
	a = m.M
	if cU != 0 {
		goto ao
	}
	F = 0
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = F
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		e = F
		goto a
	}
	G = F
	H = d
	goto j
ao:
	F = -1
	goto ap
M:
	cX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	g = cX
	goto N
l:
	db = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	ae = db
	goto u
t:
	if a3&67108864 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= X {
		goto aq
	}
	ad = 0
G:
	ae = ad
	goto u
d:
	a9 = z
	goto R
P:
	W = g
ar:
	if W == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if a8 != h {
		W = a8
		goto ar
	}
	z = a4
	goto d
Q:
	U = T + 16
	V = a5 + -1
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = base.B2i32(a6 == h)
	if a6 == h {
		z = a7
		goto d
	}
	if V != 0 {
		U = U + 4
		V = V + -1
		goto at
	}
	z = a7
	goto d
as:
	c4 = m.G18
	z = base.B2i32(h == c4)
	goto d
aq:
	Y = h + 16
	ba = X
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g == c5 {
		goto av
	}
	bb = ba + -1
	if bb != 0 {
		Y = Y + 4
		ba = bb
		goto au
	}
	Z = 0
aw:
	v = *(*int32)(unsafe.Add(a, uint32(h+16+Z<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if c8&64 == 0 {
		goto f
	}
	J = 1
	if g == v {
		A = J
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aa == 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bc < 1 {
		goto f
	}
	ab = aa + 16
	bd = bc
ay:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c9 == v {
		A = J
		goto g
	}
	be = bd + -1
	if be == 0 {
		goto f
	}
	ab = ab + 4
	bd = be
	goto ay
av:
	ad = 1
	goto G
g:
	ad = A
	goto G
az:
	A = 0
	goto g
f:
	bg = Z + 1
	if bg != X {
		Z = bg
		goto aw
	}
	goto az
ax:
	ac = g
aA:
	if ac == 0 {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if bf != v {
		ac = bf
		goto aA
	}
	A = J
	goto g
aB:
	da = m.G18
	if v == da {
		A = J
		goto g
	}
	goto f
S:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
aC:
	l = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if l == 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
H:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = i
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if l == 0 {
		n = B
		o = 0
		p = j
		goto e
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		n = B
		o = l
		p = j
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		n = B
		o = l
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = B
	o = l
	p = j
	goto e
I:
	if l != 0 {
		goto aF
	}
	n = B
	o = 0
	p = j
	goto e
v:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto c
T:
	m.Env.PyException_SetCause(m, w, i)
	a = m.M
	dg = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetObject(m, dh, w)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto c
	}
	bE = w
	goto v
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, s, bz, ah, Q, R, ai, S, aj, T, ak, U, al, bA, bB int32
	var am, bC, t, an, l, ao, bD, u, ap, n, aq, v, ar, o, bE, V int32
	var bF, W, bG, w, as, X, Y, at, Z, au, aa, av, bH, x, aw, ax int32
	var bI, y, ay, z, az, p, bJ, aA, aB, bK, bL, bM, h, q, i, f int32
	var bN, bO, bP, d, aC, bQ, bR, aD, aE, A, ab, bS, bT, bU, aF, aG int32
	var bV, bW, c, aH, aI, j, ac, aJ, ad, bX, g, aK, bY, bZ, B, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, b0, aT, b1, aU, b2, b3, aV, b4, aW int32
	var b5, aX, b6, b7, aY, b8, aZ, b9, a0, ca, cb, cc, cd, a1, a2, a3 int32
	var a4, ae, a5, a6, a7, e, a8, k, C, a9, ba, D, bb, bc, E, bd int32
	var be, F, bf, bg, G, bh, bi, H, bj, bk, af, I, ce, cf, cg, J int32
	var bl, bm, K, bn, bo, L, bp, bq, N, br, bs, O, bt, bu, P, bv int32
	var bw, bx, r int32
	var ag, ch, ci, cj int64
	_, _, _ = bJ, bM, cg
	by = m.G0
	b = by - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	s = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	ch = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	bJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto F
	}
	aA = p + 4318
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 3 {
		goto H
	}
	aB = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, p+88888, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bx = m.G1
	Fn5875(m, bx+65581, 191, bx+1686)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	ce = m.G13
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, I+88888, b+32)
	a = m.M
	goto e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto J
	}
	bN = m.G1
	bO = m.G6
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, bP, bN+36336)
	a = m.M
	e = 200
a:
	a8 = m.G1
	Fn5875(m, a8+65581, e, a8+1686)
	a = m.M
	k = 0
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		r = k
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		r = k
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = k
	goto d
q:
	switch l2 + -3 {
	case 0:
		X = 0
		goto w
	case 1:
		goto K
	default:
		goto E
	}
r:
	bA = m.G1
	bB = Fn6007(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bA+68419)
	a = m.M
	if bB < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		l = am
		goto L
	}
	bC = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[71])))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	l = t
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		n = ao
		goto N
	}
	bD = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[72])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	n = u
N:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		o = aq
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ar + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	o = v
P:
	if 2 < uint32(l2) {
		h = l
		q = o
		i = n
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto R
	}
	af = l2
	goto k
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
R:
	V = l2 + 1
	if V == 3 {
		h = l
		q = o
		i = n
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bF == 0 {
		af = V
		goto k
	}
	W = l2 + 2
	if W == 3 {
		h = l
		q = o
		i = n
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bG == 0 {
		af = W
		goto k
	}
	h = l
	q = o
	i = n
	goto b
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		ax = X
		goto Z
	}
	bH = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[71])))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	ax = x
Z:
	bI = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[72])))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	h = ax
	q = z
	i = y
	goto b
K:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	X = w
	goto w
F:
	aA = p + 5029
	goto G
H:
	aB = 3
	goto I
J:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = b + 68
	aE = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[73])))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[74])))
	if ab != bS {
		goto af
	}
	aF = 24
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(A+aF)))
	if aG == 0 {
		goto x
	}
	bV = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aD, -2147483646, 0)
	a = m.M
	c = bV
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	j = 200
	if c == 0 {
		e = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		ad = ac
		goto ai
	}
	aJ = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	ad = aJ
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bX = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
	if g == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
ak:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[76])))
	B = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483645), g)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if B == 0 {
		e = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	b0 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[77])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aU == 0 {
		goto al
	}
	b2 = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, h)
	a = m.M
	aV = b2
am:
	if 0 <= aV {
		goto an
	}
	e = 202
	goto a
x:
	bW = m.Env.PyObject_VectorcallDict(m, A, aD, int32(-2147483646), int32(0))
	a = m.M
	c = bW
	goto ah
af:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if bT&8 == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aF = bU
	goto ag
aj:
	if 1073741823 < ad {
		e = j
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		a6 = ae
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		e = j
		goto a
	}
	a6 = a5
ao:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = j
	goto a
al:
	b3 = m.Env.PyObject_SetAttr(m, d, aT, h)
	a = m.M
	aV = b3
	goto am
an:
	b4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[78])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aX == 0 {
		goto ap
	}
	b6 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, i)
	a = m.M
	aY = b6
aq:
	if 0 <= aY {
		goto ar
	}
	e = 203
	goto a
ap:
	b7 = m.Env.PyObject_SetAttr(m, d, aW, i)
	a = m.M
	aY = b7
	goto aq
ar:
	b8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[79])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if a0 == 0 {
		goto as
	}
	ca = m.G5
	cb = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, aZ, ca)
	a = m.M
	a1 = cb
at:
	if 0 <= a1 {
		goto au
	}
	e = 204
	goto a
as:
	cc = m.G5
	cd = m.Env.PyObject_SetAttr(m, d, aZ, cc)
	a = m.M
	a1 = cd
	goto at
au:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		k = a2
		goto v
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	k = a4
	goto v
}
func Fn7304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bE, b, bF, P, Q, ae, R, bG, bH, n, E, bI, bJ, bK, F int32
	var af, j, bL, ag, bM, ah, bN, G, bO, bP, bQ, ai, aj, bR, e, S int32
	var ak, bS, al, bT, am, bU, bV, r, bW, bX, f, an, ao, ap, aq, ar int32
	var as, at, bY, bZ, au, av, aw, w, b0, ax, b1, H, T, I, J, ay int32
	var K, d, x, l, k, b2, b3, az, b4, U, aA, V, aB, aC, W, X int32
	var aD, aE, b5, b6, b7, aF, aG, aH, aI, aJ, y, c, aK, aL, aM, aN int32
	var b8, b9, z, aO, aP, aQ, aR, ca, cb, aS, cc, aT, cd, aU, ce, cf int32
	var aV, aW, cg, ch, A, aX, aY, aZ, a0, ci, a1, a2, cj, ck, B, a3 int32
	var a4, a5, a6, cl, a7, a8, cm, cn, s, a9, ba, bb, bc, co, cp, cq int32
	var bd, cr, be, cs, ct, t, cu, cv, cw, cx, C, bf, bg, bh, bi, bj int32
	var bk, bl, Y, bm, bn, bo, bp, bq, br, bs, bt, bu, Z, g, h, i int32
	var bv, aa, ab, bw, ac, bx, o, p, by, L, N, u, v, bz, bA, q int32
	var O, bB, bC, bD, D int32
	var cy int64
	_, _ = bK, bQ
	ad = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bF = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == ad {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 56631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 89434
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+88888, b)
	a = m.M
b:
	bD = m.G1
	Fn7211(m, bD+56615, 170, bD+2436)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
n:
	S = 171
	if e != 0 {
		goto L
	}
	o = S
	p = 0
c:
	by = m.G1
	Fn7211(m, by+56615, o, by+2436)
	a = m.M
	L = p
	N = 0
o:
	if L == 0 {
		q = N
		goto g
	}
	u = L
	v = N
h:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		q = v
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		q = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = v
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		D = q
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = q
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = q
	goto d
M:
	bR = m.Env.PyObject_GetAttr(m, j, ag)
	a = m.M
	e = bR
	goto n
N:
	if n == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	bL = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[81])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ah == 0 {
		goto M
	}
	bN = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, j, ag)
	a = m.M
	e = bN
	goto n
l:
	if l2 != 1 {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	j = F
	goto i
m:
	R = 0
	bG = m.G1
	bH = Fn7273(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bG+56631, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < R {
		goto N
	}
	if l2 != 0 {
		j = n
		goto i
	}
	if n != 0 {
		j = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 56631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 89434
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, E+88888, b+32)
	a = m.M
	goto b
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto m
L:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
Q:
	bS = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[82])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if am == 0 {
		goto R
	}
	bU = m.T0[am].(func(*base.Module, int32, int32) int32)(m, j, al)
	a = m.M
	r = bU
S:
	if r == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if f != 0 {
		goto U
	}
	o = S
	p = 0
	goto c
R:
	bV = m.Env.PyObject_GetAttr(m, j, al)
	a = m.M
	r = bV
	goto S
s:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx
	if bx != 0 {
		o = aa
		p = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	o = aa
	p = ab
	goto c
a:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		o = g
		p = h
		goto c
	}
	aa = g
	ab = h
	bw = bv
	ac = i
	goto s
t:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bu = 171
	Z = 0
	if w == Z {
		o = bu
		p = Z
		goto c
	}
	g = bu
	h = Z
	i = w
	goto a
v:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	g = bo
	h = bq
	i = br
	goto a
T:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		o = S
		p = 0
		goto c
	}
	Y = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bm = 171
	bn = 0
	if Y != 0 {
		aa = bm
		ab = bn
		bw = Y
		ac = e
		goto s
	}
	bo = bm
	bp = e
	bq = bn
	br = e
	goto v
U:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = m.G20
	if at == bY {
		goto V
	}
	bZ = m.G21
	if at != bZ {
		goto W
	}
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au <= 1073741823 {
		goto X
	}
	K = 0
	d = f
	x = 0
j:
	l = K
	k = 0
e:
	if x != 0 {
		goto Y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G20
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b2 != b3 {
		goto Z
	}
	if az <= l {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b4+l<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if aA < 1073741824 {
		aC = aA
		W = U
		goto w
	}
	X = U
x:
	y = l + 1
	c = X
aa:
	if k == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ab:
	aN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	z = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if z != 0 {
		goto ac
	}
	g = 172
	h = c
	i = d
	goto a
z:
	if 1073741823 < T {
		K = H
		d = I
		x = J
		goto j
	}
	ay = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		K = H
		d = I
		x = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = H
	d = I
	x = J
	goto j
W:
	w = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if w == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ax == 0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = -1
	T = b1
	I = w
	J = ax
	goto z
X:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	aw = 0
	H = aw
	T = av
	I = f
	J = aw
	goto z
ad:
	cq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[81])))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if be == 0 {
		goto ae
	}
	cs = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	t = cs
af:
	if t != 0 {
		goto ag
	}
	g = 180
	h = c
	i = d
	goto a
f:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI <= 1073741823 {
		goto ah
	}
	L = k
	N = aH
	goto o
Y:
	aD = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aD != 0 {
		y = l
		c = aD
		goto aa
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto f
	}
	b5 = m.G37
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn7303(m, aE, b6)
	a = m.M
	if b7 != 0 {
		goto ai
	}
	g = 171
	h = k
	i = d
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
	X = W
	goto x
Z:
	if az <= l {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		X = V
		goto x
	}
	aC = aB
	W = V
	goto w
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ah:
	aJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	L = k
	N = aJ
	goto o
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	ca = m.G5
	if z == ca {
		goto aj
	}
	cb = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aS {
		goto ak
	}
	cc = m.G12
	*(*int32)(unsafe.Add(a, uint32(cc))) = aS + 1
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = m.G12
	if 1073741823 < aT {
		u = c
		v = cd
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	ce = m.G12
	if aU != 0 {
		u = c
		v = ce
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cf = m.G12
	u = c
	v = cf
	goto h
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
al:
	aW = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, ch, b+64, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		g = 174
		h = c
		i = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	ci = m.G5
	if A != ci {
		l = y
		k = c
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
am:
	a2 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if B == 0 {
		g = 175
		h = c
		i = d
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cl = m.G5
	if B != cl {
		l = y
		k = c
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
an:
	a8 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if s == 0 {
		g = 176
		h = c
		i = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	co = m.G5
	if s != co {
		l = y
		k = c
		goto e
	}
ao:
	goto ad
H:
	cp = m.G5
	if s != cp {
		l = y
		k = c
		goto e
	}
	goto ao
ae:
	ct = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	t = ct
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	cw = m.G38
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	C = Fn7206(m, cx, b+68, -2147483646)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bh = 179
	if C == 0 {
		g = bh
		h = c
		i = d
		goto a
	}
	Fn7286(m, C)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		g = bh
		h = c
		i = d
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	bk = 179
	if bj == 0 {
		bo = bk
		bp = C
		bq = c
		br = d
		goto v
	}
	g = bk
	h = c
	i = d
	goto a
}
func Fn7629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, e, Y, ax, cc, Z, ay, az, cd, aA, ce, cf, S, aB, aC, cg int32
	var ch, aD, ci, F, c, aa, aE, d, aF, aG, aH, aI, aJ, cj, ab, ck int32
	var G, aK, aL, cl, cm, cn, aM, f, co, aN, cp, aO, cq, cr, r, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, cs, ac, ct, H, aY, aZ, cu, cv int32
	var cw, a0, g, cx, a1, cy, a2, cz, cA, h, a3, a4, a5, a6, cB, cC int32
	var ad, ae, a7, a8, a9, ba, bb, I, z, bc, T, bd, be, bf, bg, bh int32
	var bi, b, cD, cE, cF, af, cG, cH, cI, cJ, J, bj, cK, U, bk, cL int32
	var bl, bm, bn, cM, bo, cN, bp, cO, bq, br, cP, ag, cQ, cR, cS, cT int32
	var K, bs, cU, V, bt, cV, bu, bv, bw, cW, bx, cX, by, cY, bz, bA int32
	var bB, ah, L, N, bC, cZ, c0, i, ai, A, bD, c1, bE, c2, aj, c3 int32
	var O, bF, c4, bG, bH, c5, c6, c7, c8, c9, ak, da, P, al, bI, db int32
	var dc, bJ, dd, am, de, Q, bK, df, dg, bL, bM, dh, di, dj, dk, dl int32
	var an, dm, W, ao, dn, ap, bN, X, aq, bO, do, ar, bP, dp, as, bQ int32
	var dq, bR, bS, bT, bU, at, j, k, l, n, bV, s, t, u, v, w int32
	var x, bW, bX, bY, bZ, b0, b1, b2, b3, o, p, q, b4, au, av, aw int32
	var B, C, D, b5, b6, y, E, b7, b8, b9, ca, R int32
	cb = m.G0
	e = cb - 16
	m.G0 = e
	if l2 == 0 {
		goto s
	}
	Y = 0
	ax = m.Env.PyDict_Size(m, l2)
	a = m.M
	if ax < Y {
		R = Y
		goto c
	}
	if ax == 0 {
		goto s
	}
	cc = m.G1
	Fn7630(m, cc+47681, l2)
	a = m.M
	R = Y
c:
	m.G0 = e + 16
	return R
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Z {
		az = Z
		goto N
	}
	ay = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	az = ay
N:
	cd = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aA {
		S = az
		goto O
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aA + 1
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = cf
O:
	if 1073741823 < S {
		aC = S
		goto P
	}
	aB = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	aC = aB
P:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = m.G5
	if 1 <= cg {
		goto Q
	}
	i = 0
	ai = aC
	A = ch
R:
	if 1073741823 < ai {
		goto t
	}
	bD = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
t:
	c1 = m.G5
	if A != c1 {
		goto S
	}
	bE = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[90])))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aj, c3)
	a = m.M
	if O == 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if bF < 1073741824 {
		goto U
	}
	c4 = m.G5
	if O != c4 {
		goto f
	}
g:
	aq = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	do = m.G5
	if bO < 1073741824 {
		as = aq
		bQ = bO
		goto u
	}
	B = i
	C = aq
	D = do
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		y = B
		E = C
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		y = B
		E = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = B
	E = C
i:
	if y == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b9 {
		R = E
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ca
	if ca != 0 {
		R = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	R = E
	goto c
v:
	if aw == 0 {
		y = au
		E = av
		goto i
	}
	B = au
	C = av
	D = aw
	goto h
a:
	b4 = m.G1
	Fn7499(m, b4+47672, q, b4+2191)
	a = m.M
	au = o
	av = 0
	aw = p
	goto v
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
w:
	if t == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if x == 0 {
		o = s
		p = u
		q = w
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		o = s
		p = u
		q = w
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		o = s
		p = u
		q = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = s
	p = u
	q = w
	goto a
b:
	bV = 0
	s = j
	t = k
	u = l
	v = bV
	w = n
	x = bV
	goto d
m:
	j = d
	k = 0
	l = c
	n = at
	goto b
x:
	at = 94
	goto m
y:
	at = 95
	goto m
z:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	j = b
	k = 0
	l = bT
	n = bU
	goto b
Q:
	aD = 0
	ci = m.G5
	F = aD
	c = ci
	aa = l1 + 16
	aE = aD
V:
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
W:
	if F == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	aI = m.G5
	if d == aI {
		L = aI
		N = c
		goto e
	}
	aJ = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[92])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ab, ck)
	a = m.M
	if G == 0 {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		f = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	f = G
A:
	co = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[93])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aO == 0 {
		goto Y
	}
	cq = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	r = cq
Z:
	aP = 94
	if r != 0 {
		goto aa
	}
	aQ = 0
	s = d
	t = f
	u = c
	v = aQ
	w = aP
	x = aQ
	goto d
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = L
	ai = c0
	A = N
	goto R
e:
	bC = aE + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bC < cZ {
		F = L
		c = N
		aa = aa + 4
		aE = bC
		goto V
	}
	goto ab
X:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ac
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aL, cm)
	a = m.M
	if cn == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aM = Fn7512(m, ab)
	a = m.M
	if aM == 0 {
		goto x
	}
	f = aM
	goto A
Y:
	cr = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	r = cr
	goto Z
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aT = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if aT == -1 {
		aU = 0
		s = d
		t = aU
		u = c
		v = r
		w = aP
		x = aU
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if aT != 0 {
		goto ad
	}
	b = d
o:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&8 == 0 {
		goto ae
	}
	cF = m.G10
	if c != cF {
		goto af
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cH
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	J = Fn7493(m, cJ, e+12, -2147483647)
	a = m.M
	bj = 99
	cK = m.G10
	if J == af {
		j = b
		k = af
		l = cK
		n = bj
		goto b
	}
	U = 0
	Fn7543(m, J, U, U)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	cL = m.G10
	if 1073741823 < bk {
		j = b
		k = U
		l = cL
		n = bj
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	bm = 99
	bn = m.G10
	if bl != 0 {
		j = b
		k = U
		l = bn
		n = bm
		goto b
	}
	bS = J
	bT = bn
	bU = bm
	goto z
ad:
	aX = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[90])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[92])))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ac, ct)
	a = m.M
	if H == 0 {
		goto ag
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		g = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
	g = H
D:
	cx = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[95])))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a2 == 0 {
		goto ah
	}
	cz = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	h = cz
ai:
	a3 = 95
	if h != 0 {
		goto aj
	}
	a4 = 0
	s = d
	t = a4
	u = c
	v = a4
	w = a3
	x = g
	goto d
ag:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ak
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aZ, cv)
	a = m.M
	if cw == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a0 = Fn7512(m, ac)
	a = m.M
	if a0 == 0 {
		goto y
	}
	g = a0
	goto D
ah:
	cA = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	h = cA
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G28
	if cB == cC {
		goto al
	}
	bb = -2147483647
	I = h
	z = 0
	bc = e + 12
am:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	T = Fn7493(m, I, bc, bb)
	a = m.M
	if z == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if T == 0 {
		at = a3
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		b = T
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		b = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = T
	goto o
al:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7 + 1
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8 + 1
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bb = 2
	I = ad
	z = ae
	bc = e + 8
	goto am
q:
	L = b
	N = ah
	goto e
H:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = bB
	goto q
ae:
	cP = m.G32
	if c != cP {
		goto ap
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR
	cS = m.G13
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	K = Fn7493(m, cT, e+12, -2147483647)
	a = m.M
	bs = 104
	cU = m.G32
	if K == ag {
		j = b
		k = ag
		l = cU
		n = bs
		goto b
	}
	V = 0
	Fn7543(m, K, V, V)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	cV = m.G32
	if 1073741823 < bt {
		j = b
		k = V
		l = cV
		n = bs
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	bv = 104
	bw = m.G32
	if bu == 0 {
		bS = K
		bT = bw
		bU = bv
		goto z
	}
	j = b
	k = V
	l = bw
	n = bv
	goto b
af:
	cM = m.G32
	bo = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bo {
		goto aq
	}
	cN = m.G32
	*(*int32)(unsafe.Add(a, uint32(cN))) = bo + 1
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = m.G32
	if !(bp <= 1073741823) {
		L = b
		N = cO
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	br = m.G32
	if bq == 0 {
		bB = br
		goto H
	}
	ah = br
	goto q
ap:
	cW = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bx {
		goto ar
	}
	cX = m.G10
	*(*int32)(unsafe.Add(a, uint32(cX))) = bx + 1
ar:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = m.G10
	if !(by <= 1073741823) {
		L = b
		N = cY
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	bA = m.G10
	if bz != 0 {
		ah = bA
		goto q
	}
	bB = bA
	goto H
S:
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bR + 1
as:
	au = i
	av = A
	aw = A
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(as))) = bQ + 1
	dq = m.G5
	B = i
	C = as
	D = dq
	goto h
at:
	ar = m.G32
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	dp = m.G5
	if 1073741824 <= bP {
		B = i
		C = ar
		D = dp
		goto h
	}
	as = ar
	bQ = bP
	goto u
f:
	bJ = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[90])))
	am = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[91])))
	de = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dd, am, de)
	a = m.M
	if Q == 0 {
		goto au
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bK < 1073741824 {
		goto av
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	X = dg
r:
	if X&268435456 == 0 {
		goto at
	}
	goto g
I:
	if 1073741823 < al {
		goto J
	}
	bI = al + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	db = m.G5
	if P != db {
		goto f
	}
	goto g
T:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.G5
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bH, c6)
	a = m.M
	if c8 != 0 {
		goto aw
	}
	o = i
	p = c7
	q = 108
	goto a
U:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	P = O
	al = bG
	goto I
K:
	c9 = m.G5
	ak = Fn7512(m, aj)
	a = m.M
	if ak != 0 {
		goto ax
	}
	o = i
	p = c9
	q = 108
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ax:
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = ak
	al = da
	goto I
J:
	dc = m.G5
	if P == dc {
		goto g
	}
	goto f
L:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if 1073741823 < ao {
		X = ap
		goto r
	}
	bN = ao + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bN
	if bN != 0 {
		X = ap
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = ap
	goto r
au:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto M
	}
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.G5
	dk = m.Env.PyErr_GivenExceptionMatches(m, bM, di)
	a = m.M
	if dk != 0 {
		goto ay
	}
	o = i
	p = dj
	q = 108
	goto a
av:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	W = Q
	ao = bL
	goto L
M:
	dl = m.G5
	an = Fn7512(m, am)
	a = m.M
	if an != 0 {
		goto az
	}
	o = i
	p = dl
	q = 108
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
az:
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	W = an
	ao = dm
	goto L
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bC, b, bD, Q, R, Y, S, bE, bF, u, B, bG, bH, bI, C int32
	var Z, c, bJ, aa, bK, ab, bL, D, bM, bN, bO, ac, ad, bP, h, ae int32
	var bQ, af, bR, ag, bS, bT, y, bU, bV, E, ah, ai, aj, ak, al, am int32
	var an, ao, bW, ap, bX, aq, bY, bZ, j, ar, as, at, b0, b1, o, au int32
	var T, av, aw, ax, b2, b3, b4, b5, ay, az, aA, aB, aC, aD, b6, aE int32
	var b7, aF, b8, b9, d, ca, aG, cb, aH, cc, cd, i, U, t, aI, ce int32
	var cf, aJ, aK, aL, cg, V, F, aM, e, ch, aN, ci, aO, cj, ck, f int32
	var cl, aP, cm, cn, co, cp, G, aQ, aR, aS, cq, H, aT, aU, aV, g int32
	var cr, aW, cs, ct, aX, cu, aY, cv, cw, aZ, I, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, cx, a8, cy, a9, cz, cA, k, ba, bb, bc, cB, cC, J int32
	var bd, W, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cD, l int32
	var p, q, r, s, bq, br, K, L, N, O, bs, bt, v, w, x, bu int32
	var bv, bw, bx, n, by, z, P, bz, bA, bB, A int32
	var cE int64
	_, _ = bI, bO
	X = 0
	bC = m.G0
	b = bC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bD = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cE
	if l3 == X {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 30970
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 89434
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+88888, b)
	a = m.M
c:
	bB = m.G1
	Fn7925(m, bB+30933, 1519, bB+2114)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
o:
	if h != 0 {
		goto I
	}
	n = 1520
a:
	by = m.G1
	Fn7925(m, by+30933, n, by+2114)
	a = m.M
	z = 0
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		A = z
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		A = z
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		A = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = z
	goto e
J:
	bP = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	h = bP
	goto o
K:
	if u == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
g:
	bJ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ab == 0 {
		goto J
	}
	bL = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	h = bL
	goto o
m:
	if l2 != 1 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto g
n:
	S = 0
	bE = m.G1
	bF = Fn8017(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bE+30970, S)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bF < S {
		goto K
	}
	if l2 != 0 {
		c = u
		goto g
	}
	if u != 0 {
		c = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 30970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 89434
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+88888, b+32)
	a = m.M
	goto c
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto n
I:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
N:
	bQ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[98])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ag == 0 {
		goto O
	}
	bS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	y = bS
P:
	if y != 0 {
		goto Q
	}
	K = h
	L = 1520
	N = 0
	O = h
R:
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		v = L
		w = N
		x = O
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		v = L
		w = N
		x = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = L
	w = N
	x = O
h:
	if x == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if w == 0 {
		n = v
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		n = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		n = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = v
	goto a
O:
	bT = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	y = bT
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	E = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if E == 0 {
		n = 1520
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	bW = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[97])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aq == 0 {
		goto S
	}
	bY = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	j = bY
T:
	ar = 1521
	if j == 0 {
		n = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
U:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = m.Env.PyObject_VectorcallMethod(m, b1, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto j
	}
	T = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		aw = T
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto j
	}
	aw = av
V:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if o == 0 {
		n = ar
		goto a
	}
	b2 = m.G11
	if o == b2 {
		goto u
	}
	b3 = m.G12
	if o == b3 {
		goto u
	}
	b4 = m.G5
	if o != b4 {
		goto W
	}
u:
	b5 = m.G11
	aB = base.B2i32(o == b5)
X:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if aB != 0 {
		goto f
	}
	b6 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[101])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aF == 0 {
		goto Y
	}
	b8 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	d = b8
Z:
	if d != 0 {
		goto aa
	}
	n = 1522
	goto a
S:
	bZ = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	j = bZ
	goto T
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if p == 0 {
		v = q
		w = r
		x = s
		goto h
	}
	K = p
	L = q
	N = r
	O = s
	goto R
W:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ay <= az {
		aB = az
		goto X
	}
	aA = 0
	l = o
	p = aA
	q = 1521
	r = ay
	s = aA
	goto b
x:
	cD = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, cD, bn)
	a = m.M
	l = d
	p = bm
	q = t
	r = bo
	s = e
	goto b
y:
	l = d
	p = f
	q = t
	r = 0
	s = e
	goto b
f:
	cx = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[97])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a9 == 0 {
		goto ab
	}
	cz = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	k = cz
ac:
	ba = 1523
	if k == 0 {
		n = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
ad:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	J = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto k
	}
	W = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		bf = W
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto k
	}
	bf = be
ae:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if J == 0 {
		n = ba
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = bj
		goto p
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = bl
	goto p
Y:
	b9 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	d = b9
	goto Z
aa:
	ca = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[103])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aH == 0 {
		goto af
	}
	cc = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	i = cc
ag:
	U = 0
	t = 1522
	if i != 0 {
		goto ah
	}
	aI = 0
	l = d
	p = U
	q = t
	r = aI
	s = aI
	goto b
af:
	cd = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	i = cd
	goto ag
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cf = m.G21
	if ce != cf {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ <= 1073741823 {
		goto aj
	}
	e = i
l:
	ch = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[104])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aO == 0 {
		goto ak
	}
	cj = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	f = cj
al:
	if f != 0 {
		goto am
	}
	l = d
	p = U
	q = t
	r = 0
	s = e
	goto b
A:
	if 1073741823 < V {
		e = F
		goto l
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		e = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = F
	goto l
ai:
	aL = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if aL != 0 {
		goto an
	}
	l = d
	p = U
	q = t
	r = i
	s = 0
	goto b
aj:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	V = aK
	F = i
	goto A
an:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	V = cg
	F = aL
	goto A
ak:
	ck = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	f = ck
	goto al
am:
	cl = m.G1
	aP = m.G5
	cm = m.G13
	if f == aP {
		bm = aP
		bn = cl + 48097
		bo = 0
		bp = cm
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G9
	if cn != co {
		goto ao
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if cp != 1 {
		goto ap
	}
	g = f
d:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cr)+64))
	if aW == 0 {
		goto aq
	}
	cs = m.G1
	ct = m.Env.Py_EnterRecursiveCall(m, cs+9520)
	a = m.M
	if ct == 0 {
		goto ar
	}
	l = d
	p = 0
	q = t
	r = g
	s = e
	goto b
B:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = aV
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	cq = m.G9
	H = Fn7937(m, cq, b+60, -2147483647)
	a = m.M
	if H == aS {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		g = H
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		g = H
		goto d
	}
	aV = H
	goto B
ap:
	G = m.Env.PyDict_Copy(m, f)
	a = m.M
	if G == 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		g = G
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR == 0 {
		aV = G
		goto B
	}
	g = G
	goto d
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto f
aq:
	aZ = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if aZ != 0 {
		I = aZ
		goto C
	}
	l = d
	p = 0
	q = t
	r = g
	s = e
	goto b
ar:
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aX != 0 {
		I = aX
		goto C
	}
	cu = m.G1
	aY = 0
	cv = m.G16
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		l = d
		p = aY
		q = t
		r = g
		s = e
		goto b
	}
	bm = aY
	bn = cu + 36487
	bo = g
	bp = cv
	goto x
ab:
	cA = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	k = cA
	goto ac
}
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cz, b, cA, am, an, aO, ao, cB, cC, p, W, cD, cE, cF, X int32
	var aP, z, cG, aQ, cH, aR, cI, Y, cJ, cK, cL, aS, aT, cM, q, aU int32
	var ap, c, aq, aV, aW, cN, cO, cP, cQ, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, cR, cS, a7, ar, a8, a9, as, ba, bb, bc, bd, cT, f int32
	var be, cU, cV, bf, d, bg, bh, bi, cW, cX, bj, bk, Z, bl, cY, at int32
	var aa, bm, cZ, bn, au, bo, bp, A, c0, c1, c2, c3, bq, br, bs, c4 int32
	var c5, c6, ab, bt, ac, bu, av, bv, bw, bx, aw, by, B, C, D, bz int32
	var bA, g, bB, bC, bD, c7, c8, ad, r, bE, c9, w, da, E, db, dc int32
	var bF, bG, bH, bI, bJ, bK, e, h, i, bL, bM, bN, bO, dd, de, x int32
	var bP, bQ, y, F, G, H, I, J, bR, bS, bT, bU, bV, bW, bX, ae int32
	var ax, ay, bY, bZ, df, dg, dh, di, dj, K, b0, az, L, aA, aB, aC int32
	var aD, b1, b2, aE, aF, N, aG, aH, b3, b4, O, b5, b6, b7, b8, b9 int32
	var af, ca, cb, cc, P, Q, R, S, T, U, cd, ce, cf, cg, ch, ci int32
	var cj, ck, j, k, l, n, o, cl, cm, cn, aI, aJ, aK, aL, aM, ag int32
	var ah, ai, aj, ak, co, cp, s, t, u, v, cq, cr, cs, ct, cu, cv int32
	var al, cw, cx, cy, V int32
	var dk int64
	_, _, _, _, _ = cF, cL, c3, c6, dj
	aN = 0
	cz = m.G0
	b = cz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	cA = m.G1
	dk = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	if l3 == aN {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 49343
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 89434
	cJ = m.G13
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, Y+88888, b+48)
	a = m.M
b:
	cy = m.G1
	Fn8555(m, cy+49269, 186, cy+2168)
	a = m.M
	V = 0
c:
	m.G0 = b + 112
	return V
p:
	if q != 0 {
		goto P
	}
	aU = 0
	aZ = aU
	a0 = aU
	a1 = 188
Q:
	a2 = 0
	j = aZ
	k = a0
	l = a2
	n = a2
	o = a1
a:
	cl = m.G1
	Fn8555(m, cl+49269, o, cl+2168)
	a = m.M
	aI = j
	aJ = k
	aK = l
	aL = n
	aM = 0
R:
	if aJ == 0 {
		s = aI
		t = aK
		u = aL
		v = aM
		goto e
	}
	ag = aI
	ah = aJ
	ai = aK
	aj = aL
	ak = aM
S:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		s = ag
		t = ai
		u = aj
		v = ak
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp
	if cp != 0 {
		s = ag
		t = ai
		u = aj
		v = ak
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	s = ag
	t = ai
	u = aj
	v = ak
e:
	if s == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if t == 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	if u == 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if al == 0 {
		V = v
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		V = v
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		V = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	V = v
	goto c
T:
	cM = m.Env.PyObject_GetAttr(m, z, aQ)
	a = m.M
	q = cM
	goto p
U:
	if p == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
i:
	cG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[106])))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aR == 0 {
		goto T
	}
	cI = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, z, aQ)
	a = m.M
	q = cI
	goto p
n:
	if l2 != 1 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	z = X
	goto i
o:
	ao = 0
	cB = m.G1
	cC = Fn8685(m, l3, l1+l2<<2, b+104, ao, b+100, l2, am, cB+49343, ao)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cC < ao {
		goto U
	}
	if l2 != 0 {
		z = p
		goto i
	}
	if p != 0 {
		z = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W + 49343
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 89434
	cD = m.G13
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, W+88888, b+80)
	a = m.M
	goto b
N:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	goto o
q:
	cn = 0
	aI = cn
	aJ = c
	aK = cn
	aL = 0
	aM = cm
	goto R
r:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	j = cf
	k = cg
	l = ci
	n = cj
	o = ck
	goto a
s:
	if R == 0 {
		j = P
		k = Q
		l = S
		n = T
		o = U
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		j = P
		k = Q
		l = S
		n = T
		o = U
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		j = P
		k = Q
		l = S
		n = T
		o = U
		goto a
	}
	cf = P
	cg = Q
	ch = R
	ci = S
	cj = T
	ck = U
	goto r
t:
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	P = b5
	Q = b6
	R = b7
	S = ca
	T = b8
	U = b9
	goto s
v:
	if N == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = 0
	if aH == O {
		P = aE
		Q = c
		R = aF
		S = O
		T = O
		U = aG
		goto s
	}
	b5 = aE
	b6 = c
	b7 = aF
	b8 = O
	b9 = aG
	af = aH
	ca = O
	goto t
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto w
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	aE = az
	aF = aA
	N = aB
	aG = aD
	aH = aC
	goto v
x:
	if a3 != 0 {
		goto X
	}
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		cm = a4
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	cm = a6
	goto q
P:
	ap = 0
	c = Fn8709(m, q, ap, ap)
	a = m.M
	if c == 0 {
		aq = 0
		az = ap
		L = q
		aA = aq
		aB = aq
		aC = aq
		aD = 188
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cN = m.G11
	if c == cN {
		goto z
	}
	cO = m.G12
	if c == cO {
		goto z
	}
	cP = m.G5
	if c != cP {
		goto Y
	}
z:
	cQ = m.G11
	a3 = base.B2i32(c == cQ)
	goto x
Y:
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aX <= aY {
		a3 = aY
		goto x
	}
	aZ = aX
	a0 = c
	a1 = 189
	goto Q
X:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+87)))
	if cS&16 == 0 {
		goto Z
	}
	a7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[108])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741824 <= a8 {
		f = ar
		goto A
	}
	bb = ar
	bc = a8
	bd = a7 + 828504
aa:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + 1
	cT = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = cT
A:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bf = 0
	d = m.Env.PyObject_VectorcallMethod(m, cV, b+104, int32(-2147483646), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if d != 0 {
		goto ac
	}
	j = f
	k = c
	l = bf
	n = 0
	o = 194
	goto a
Z:
	a9 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[107])))
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ba {
		f = as
		goto A
	}
	bb = as
	bc = ba
	bd = a9 + 830292
	goto aa
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G21
	if bi == cW {
		goto ad
	}
	cX = m.G20
	if bi != cX {
		goto ae
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj != 3 {
		A = bj
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		at = bk
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = cY
af:
	aa = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bm {
		bn = at
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = cZ
ag:
	au = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(au)))
	if bo <= 1073741823 {
		bw = Z
		bx = aa
		aw = au
		by = bo
		goto D
	}
	B = Z
	C = aa
	D = au
E:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		e = B
		h = C
		i = D
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA == 0 {
		bH = B
		bI = d
		bJ = C
		bK = D
		goto F
	}
	e = B
	h = C
	i = D
d:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bN + 1
ah:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	x = m.Env.PyObject_VectorcallMethod(m, de, b+104, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if x != 0 {
		goto ai
	}
	j = f
	k = e
	l = h
	n = i
	o = 195
	goto a
l:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto I
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	df = Fn8717(m)
	a = m.M
	if df != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	dg = m.G1
	dh = m.G38
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+37992, b+32)
	a = m.M
aj:
	K = 0
	b0 = 194
	if r == K {
		aE = f
		aF = K
		N = ae
		aG = b0
		aH = K
		goto v
	}
	az = f
	L = r
	aA = K
	aB = ae
	aC = K
	aD = b0
	goto k
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bV = Fn8716(m, y, i)
	a = m.M
	if bV != 0 {
		goto al
	}
	b5 = f
	b6 = e
	b7 = 0
	b8 = i
	b9 = 195
	af = y
	ca = h
	goto t
m:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		j = f
		k = F
		l = H
		n = I
		o = J
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		j = f
		k = F
		l = H
		n = I
		o = J
		goto a
	}
	cf = f
	cg = F
	ch = G
	ci = H
	cj = I
	ck = J
	goto r
F:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	e = bH
	h = bJ
	i = bK
	goto d
am:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	r = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto an
	}
	bE = 0
	ae = bE
	ax = c7 + 18628
	ay = bE
	goto l
L:
	bB = 0
	F = c
	G = d
	H = bB
	I = bB
	J = 194
	goto m
ae:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto am
	}
	goto L
D:
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
	B = bw
	C = bx
	D = aw
	goto E
ao:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
aq:
	av = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bv {
		B = ab
		C = ac
		D = av
		goto E
	}
	bw = ab
	bx = ac
	aw = av
	by = bv
	goto D
C:
	if A < 4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	c0 = m.G1
	c1 = m.G38
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, c0+88972, b)
	a = m.M
	goto L
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp == 3 {
		goto ao
	}
	A = bp
	goto C
ar:
	bq = 0
	if A < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	br = m.G1
	if A == 1 {
		goto at
	}
	bs = 18628
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + bs
	c4 = m.G38
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, br+37992, b+16)
	a = m.M
as:
	F = c
	G = d
	H = 0
	I = bq
	J = 194
	goto m
at:
	bs = 89434
	goto au
an:
	c9 = m.G1
	w = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w == 0 {
		ae = 0
		ax = c9 + 89434
		ay = 1
		goto l
	}
	da = m.G1
	E = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if E == 0 {
		ae = w
		ax = da + 18628
		ay = 2
		goto l
	}
	db = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dc = Fn8715(m, db, 3)
	a = m.M
	if !(0 <= dc) {
		az = f
		L = r
		aA = g
		aB = w
		aC = E
		aD = 194
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		e = r
		h = w
		i = E
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		e = r
		h = w
		i = E
		goto d
	}
	bH = r
	bI = g
	bJ = w
	bK = E
	goto F
ai:
	y = Fn8716(m, x, h)
	a = m.M
	if y != 0 {
		goto ak
	}
	F = e
	G = x
	H = h
	I = i
	J = 195
	goto m
al:
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto M
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	ag = f
	ah = e
	ai = h
	aj = i
	ak = bV
	goto S
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bz, b, bA, Q, R, am, S, bB, bC, r, A, bD, bE, bF, B int32
	var an, c, C, ao, bG, bH, D, bI, bJ, bK, ap, aq, E, bL, T, s int32
	var bM, ar, U, as, V, at, bN, v, j, k, au, av, bO, bP, g, aw int32
	var ax, ay, az, bQ, bR, x, aA, W, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, l, aO, aP, f, aQ, bS, F, t, o, bT, aR int32
	var bU, bV, bW, bX, bY, X, aS, Y, aT, bZ, aU, Z, aV, b0, b1, aa int32
	var aW, h, p, b2, b3, ab, b4, b5, b6, ac, aX, aY, b7, n, i, G int32
	var aZ, H, a0, ad, a1, b8, b9, ca, cb, cc, cd, ce, ae, cf, cg, a2 int32
	var a3, a4, ch, ci, a5, cj, af, a6, ck, cl, ag, q, ah, a7, a8, ai int32
	var cm, cn, y, a9, ba, w, bb, bc, d, e, bd, I, be, bf, bg, bh int32
	var bi, bj, J, bk, bl, K, bm, bn, L, bo, bp, bq, br, N, bs, bt int32
	var bu, co, aj, ak, O, bv, u, P, bw, bx, by, z int32
	var cp int64
	_, _ = bF, bK
	al = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bA = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	if l3 == al {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 16221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 89434
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+88888, b)
	a = m.M
c:
	by = m.G1
	Fn8555(m, by+16208, 1209, by+2168)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		z = u
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		z = u
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		z = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = u
	goto e
x:
	if 1073741823 < ak {
		u = O
		goto f
	}
	bv = ak + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv
	if bv != 0 {
		u = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	u = O
	goto f
y:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+88))
	bS = m.G80
	F = 1216
	if aQ == f {
		d = f
		e = F
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	o = *(*int32)(unsafe.Add(a, uint32(bS)))
	if t == o {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if aR&67108864 == 0 {
		goto J
	}
	bU = Fn8702(m, t, o)
	a = m.M
	aa = bU
z:
	if aa == 0 {
		d = f
		e = F
		goto a
	}
i:
	aW = m.G1
	Fn8555(m, aW+16208, 1216, aW+2168)
	a = m.M
	Fn8696(m, E, b+76, b+68, b+72)
	a = m.M
	h = 1218
	p = m.Env.PyObject_Repr(m, c)
	a = m.M
	if p == 0 {
		d = f
		e = h
		goto a
	}
	b2 = m.G5
	b3 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[112])))
	if p == b2 {
		goto K
	}
	b4 = m.G5
	if ab != b4 {
		goto L
	}
K:
	b5 = m.Env.PyNumber_Add(m, ab, p)
	a = m.M
	ac = b5
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if ac != 0 {
		goto N
	}
	d = p
	e = h
a:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = v
	if I == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	bu = m.G1
	Fn8555(m, bu+16208, e, bu+2168)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = c
	ak = co
	O = 0
	goto x
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		u = l
		goto f
	}
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	aj = l
	ak = aP
	O = l
	goto x
O:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = bL
P:
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	if s == 0 {
		goto Q
	}
	bM = m.G5
	if s != bM {
		goto R
	}
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ar != 0 {
		T = ar
		goto P
	}
	U = 0
	v = U
	j = U
	k = U
S:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
T:
	av = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bP, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if g == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
U:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	x = m.Env.PyObject_VectorcallMethod(m, bR, b+56, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA < 1073741824 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
r:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if x == aE {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	if j == aH {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if k == 0 {
		l = x
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		l = x
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		l = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = x
	goto d
W:
	if r == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
u:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
X:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&16 != 0 {
		goto O
	}
	l = c
	goto d
v:
	if l2 != 1 {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	c = B
	goto u
w:
	S = 0
	bB = m.G1
	bC = Fn8685(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bB+16221, S)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bC < S {
		goto W
	}
	if l2 != 0 {
		c = r
		goto u
	}
	if r != 0 {
		c = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 16221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 89434
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, A+88888, b+32)
	a = m.M
	goto c
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto w
R:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
aa:
	V = *(*int32)(unsafe.Add(a, uint32(s)+4))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ab:
	bN = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	v = s
	j = V
	k = bN
	goto S
V:
	W = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = W
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto r
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB
	goto ad
J:
	bV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto g
	}
	if -1 < aR {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if bX&1073741824 == 0 {
		goto g
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if bY&64 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if X == 0 {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aS < 1 {
		d = f
		e = F
		goto a
	}
	Y = X + 16
	aT = aS
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bZ == o {
		goto i
	}
	aU = aT + -1
	if aU == 0 {
		d = f
		e = F
		goto a
	}
	Y = Y + 4
	aT = aU
	goto af
g:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	aa = b1
	goto z
ae:
	Z = t
ag:
	if Z == 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	if aV != o {
		Z = aV
		goto ag
	}
	goto i
ah:
	b0 = m.G18
	aa = base.B2i32(o == b0)
	goto z
L:
	b6 = m.Env.PyUnicode_Concat(m, ab, p)
	a = m.M
	ac = b6
	goto M
N:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	b7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[116])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G != 0 {
		goto ai
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aZ < 1073741824 {
		ad = n
		a1 = aZ
		goto D
	}
	q = n
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	cm = m.G80
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	y = Fn8545(m, cn, b+60, -2147483647)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if y == 0 {
		d = ai
		e = h
		goto a
	}
	w = 0
	Fn8588(m, y, w, w, w)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		d = w
		e = h
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		d = w
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = w
	e = h
	goto a
aj:
	if G <= H^2147483647 {
		goto ak
	}
	b8 = m.G1
	b9 = m.G23
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+10099)
	a = m.M
	d = f
	e = h
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 1
	q = ad
	goto h
ai:
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H != 0 {
		goto aj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= a0 {
		q = i
		goto h
	}
	ad = i
	a1 = a0
	goto D
ak:
	if i == n {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if cb != 1 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cc != -1 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = m.G10
	if cd != ce {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ae&3 != 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = m.G10
	if cf != cg {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = 2
	a4 = 7
	if uint32(int32(uint32(ae)>>(uint(a3)%32))&a4) < uint32(int32(uint32(a2)>>(uint(a3)%32))&a4) {
		goto b
	}
	if ae&64 == 0 {
		goto al
	}
	if a2&64 == 0 {
		goto b
	}
al:
	ch = m.Env.PyUnicode_Resize(m, b+64, H+G)
	a = m.M
	if ch != 0 {
		d = f
		e = h
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = 0
	cj = m.Env.PyUnicode_CopyCharacters(m, ci, G, n, a5, H)
	a = m.M
	if a5 <= cj {
		goto am
	}
	d = 0
	e = h
	goto a
G:
	if ag == 0 {
		d = f
		e = h
		goto a
	}
	q = ag
	goto h
b:
	cl = m.Env.PyUnicode_Concat(m, i, n)
	a = m.M
	ag = cl
	goto G
am:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		q = af
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = ck
	goto G
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, bF, b, bG, ah, ai, aA, bH, bI, z, K, bJ, bK, bL, L, aB int32
	var C, bM, aC, bN, aD, bO, N, bP, bQ, bR, aE, aF, bS, f, aj, aG int32
	var O, D, aH, aI, bT, bU, h, E, ak, bV, aJ, aK, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, P, Q, b7, al, R, aL, d, aM, aN int32
	var aO, aP, aQ, b8, b9, i, aR, am, ca, aS, aT, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, S, aU, cm, T, an, aV, c, aW, ao, aX int32
	var aY, aZ, cn, co, j, a0, a1, a2, a3, ap, cp, a4, a5, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, U, cB, V, aq, a6, e, ar, as int32
	var a7, a8, at, cC, cD, k, au, cE, a9, ba, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, W, bb, cQ, X, av, bc, g, aw, bd, be, cR int32
	var cS, l, ax, cT, bf, bg, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, Y, c5, Z, ay, bh, n, c6, aa, bi, c7, c8, c9, da, db, bj int32
	var F, G, H, I, bk, bl, bm, ab, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, ac, ad, ae, af, by, o, p, q, r, s, dc, dd, de int32
	var df, dg, t, u, v, w, x, y, bz, B, bA, bB, A, ag, bC, bD int32
	var bE, J int32
	var dh int64
	_, _, _ = bL, bR, dg
	az = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	bG = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	if l3 == az {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 89434
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, N+88888, b+16)
	a = m.M
c:
	bE = m.G1
	Fn8860(m, bE+72702, 331, bE+2241)
	a = m.M
	J = 0
d:
	m.G0 = b + 128
	return J
p:
	if f == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if aG != 0 {
		goto I
	}
	O = 0
	o = O
	p = O
	q = O
	r = O
	s = aj
a:
	dc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G13
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+52105, b)
	a = m.M
	t = o
	u = 0
	v = p
	w = q
	x = r
	y = 0
b:
	Fn8835(m, u)
	a = m.M
	Fn8835(m, x)
	a = m.M
	Fn8835(m, t)
	a = m.M
	Fn8835(m, v)
	a = m.M
	Fn8835(m, w)
	a = m.M
	Fn8835(m, y)
	a = m.M
	bz = m.G1
	Fn8860(m, bz+72702, 333, bz+2241)
	a = m.M
	B = 0
f:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		A = B
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		A = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = B
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		J = A
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bC {
		J = A
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD
	if bD != 0 {
		J = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	J = A
	goto d
J:
	bS = m.Env.PyObject_GetAttr(m, C, aC)
	a = m.M
	f = bS
	goto p
K:
	if z == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
h:
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[118])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto J
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, C, aC)
	a = m.M
	f = bO
	goto p
n:
	if l2 != 1 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	C = L
	goto h
o:
	bH = m.G1
	bI = Fn8960(m, l3, l1+l2<<2, b+80, b+76, l2, ah, bH+72712)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bI < 0 {
		goto K
	}
	if l2 != 0 {
		C = z
		goto h
	}
	if z != 0 {
		C = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 72712
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, K+88888, b+48)
	a = m.M
	goto c
F:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aA {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aA + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto o
q:
	by = 0
	o = aM
	p = by
	q = by
	r = d
	s = aN
	goto a
e:
	t = ac
	u = ad
	v = ae
	w = af
	x = d
	y = 0
	goto b
H:
	bx = m.G1
	Fn8860(m, bx+72702, 332, bx+2241)
	a = m.M
	A = 0
	goto g
I:
	D = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == D {
		o = D
		p = D
		q = D
		r = D
		s = aj
		goto a
	}
	aI = 0
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[119])))
	h = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	if h == 0 {
		E = 0
		t = aI
		u = E
		v = E
		w = E
		x = E
		y = E
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = m.G10
	if ak != bV {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ <= 1073741823 {
		goto O
	}
	d = h
i:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aO == aM {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto q
	}
	aQ = 0
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[121])))
	i = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, b9)
	a = m.M
	if i != 0 {
		goto P
	}
	aR = 0
	a0 = aR
	a1 = aQ
	a2 = aR
Q:
	a3 = 0
	t = a0
	u = a3
	v = a1
	w = a2
	x = d
	y = a3
	goto b
r:
	if 1073741823 < al {
		d = R
		goto i
	}
	aL = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		d = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = R
	goto i
N:
	bW = m.G26
	if ak != bW {
		goto R
	}
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	P = bZ
s:
	if P != 0 {
		goto S
	}
	Q = 0
	t = aI
	u = h
	v = Q
	w = Q
	x = Q
	y = Q
	goto b
O:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	al = aK
	R = h
	goto r
R:
	b0 = m.G27
	if ak == b0 {
		b1 = m.G27
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		P = b3
		goto s
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[120])))
	b6 = m.Env.PyObject_Format(m, h, b5)
	a = m.M
	P = b6
	goto s
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	al = b7
	R = P
	goto r
T:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = m.G10
	if ap != cp {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 <= 1073741823 {
		goto V
	}
	e = j
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)+56))
	if a7 == ar {
		o = c
		p = e
		q = ar
		r = d
		s = as
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		o = c
		p = e
		q = ar
		r = d
		s = as
		goto a
	}
	at = 0
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[122])))
	k = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, cD)
	a = m.M
	if k != 0 {
		goto W
	}
	ac = c
	ad = at
	ae = e
	af = 0
	goto e
P:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ca = m.G10
	if am != ca {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS <= 1073741823 {
		goto Y
	}
	c = i
k:
	aW = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aX != 0 {
		goto Z
	}
	o = c
	p = aW
	q = 0
	r = d
	s = ao
	goto a
t:
	if 1073741823 < an {
		c = T
		goto k
	}
	aV = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		c = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = T
	goto k
X:
	cb = m.G26
	if am != cb {
		goto aa
	}
	cc = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = ce
u:
	if S != 0 {
		goto ab
	}
	aU = 0
	ac = aU
	ad = i
	ae = aQ
	af = aU
	goto e
Y:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	T = i
	an = aT
	goto t
aa:
	cf = m.G27
	if am == cf {
		cg = m.G27
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		S = ci
		goto u
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[120])))
	cl = m.Env.PyObject_Format(m, i, ck)
	a = m.M
	S = cl
	goto u
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	T = S
	an = cm
	goto t
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		o = c
		p = aW
		q = 0
		r = d
		s = ao
		goto a
	}
	aZ = 0
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[123])))
	j = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, co)
	a = m.M
	if j != 0 {
		goto T
	}
	a0 = c
	a1 = 0
	a2 = aZ
	goto Q
v:
	if 1073741823 < aq {
		e = V
		goto j
	}
	a6 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		e = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = V
	goto j
U:
	cq = m.G26
	if ap != cq {
		goto ac
	}
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	U = ct
w:
	if U != 0 {
		goto ad
	}
	ac = c
	ad = j
	ae = 0
	af = aZ
	goto e
V:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	V = j
	aq = a5
	goto v
ac:
	cu = m.G27
	if ap == cu {
		cv = m.G27
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		U = cx
		goto w
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[120])))
	cA = m.Env.PyObject_Format(m, j, cz)
	a = m.M
	U = cA
	goto w
ad:
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	V = U
	aq = cB
	goto v
W:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cE = m.G10
	if au != cE {
		goto ae
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a9 <= 1073741823 {
		goto af
	}
	g = k
l:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if bd == 0 {
		o = c
		p = e
		q = g
		r = d
		s = aw
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		o = c
		p = e
		q = g
		r = d
		s = aw
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[124])))
	l = m.T0[be].(func(*base.Module, int32, int32) int32)(m, f, cS)
	a = m.M
	if l == 0 {
		ac = c
		ad = at
		ae = e
		af = g
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cT = m.G10
	if ax != cT {
		goto ag
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf <= 1073741823 {
		goto ah
	}
	n = l
m:
	c6 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = 25
	G = 31
	H = 2
	I = 7
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ab = Fn9032(m, b+80, 9, c7+c8+c9+da+db+4, bj<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bj)>>(uint(H)%32))&I|(bi<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bi)>>(uint(H)%32))&I)|(bk<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bk)>>(uint(H)%32))&I)|(bl<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bl)>>(uint(H)%32))&I)|(bm<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bm)>>(uint(H)%32))&I))
	a = m.M
	if ab == 0 {
		t = c
		u = at
		v = e
		w = g
		x = d
		y = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		B = ab
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		B = ab
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	B = ab
	goto f
B:
	if 1073741823 < av {
		g = X
		goto l
	}
	bc = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		g = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = X
	goto l
ae:
	cF = m.G26
	if au != cF {
		goto ai
	}
	cG = m.G26
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	W = cI
C:
	if W != 0 {
		goto aj
	}
	bb = 0
	t = c
	u = k
	v = e
	w = bb
	x = d
	y = bb
	goto b
af:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	X = k
	av = ba
	goto B
ai:
	cJ = m.G27
	if au == cJ {
		cK = m.G27
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
		cM = m.T0[cL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		W = cM
		goto C
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[120])))
	cP = m.Env.PyObject_Format(m, k, cO)
	a = m.M
	W = cP
	goto C
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	X = W
	av = cQ
	goto B
D:
	if 1073741823 < ay {
		n = Z
		goto m
	}
	bh = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		n = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = Z
	goto m
ag:
	cU = m.G26
	if ax != cU {
		goto ak
	}
	cV = m.G26
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+44))
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = cX
E:
	if Y != 0 {
		goto al
	}
	t = c
	u = l
	v = e
	w = g
	x = d
	y = 0
	goto b
ah:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	Z = l
	ay = bg
	goto D
ak:
	cY = m.G27
	if ax == cY {
		cZ = m.G27
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
		c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		Y = c1
		goto E
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[120])))
	c4 = m.Env.PyObject_Format(m, l, c3)
	a = m.M
	Y = c4
	goto E
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = Y
	ay = c5
	goto D
}
func Fn9371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b1, b, b2, ak, al, aF, am, b3, b4, v, P, b5, b6, b7, Q int32
	var aG, F, aH, aI, b8, an, b9, G, aJ, R, ca, cb, cc, aK, aL, aM int32
	var cd, ce, cf, aN, ao, aO, j, cg, ch, S, ap, aP, aQ, aR, aS, A int32
	var aT, H, aU, aq, f, aV, aW, aX, aY, aZ, ar, as, a0, ci, a1, cj int32
	var a2, ck, cl, d, a3, a4, I, cm, cn, c, a5, at, a6, a7, a8, a9 int32
	var co, ba, cp, cq, cr, bb, cs, ct, bc, cu, bd, be, bf, bg, w, bh int32
	var bi, cv, cw, au, av, bj, bk, cx, T, U, J, aw, ax, ay, k, bl int32
	var bm, bn, bo, K, h, g, i, cy, V, bp, bq, e, br, bs, bt, cz int32
	var cA, B, L, bu, bv, az, aA, bw, bx, l, x, W, X, aB, y, by int32
	var bz, bA, bB, bC, bD, cB, cC, bE, bF, bG, bH, bI, bJ, Y, Z, aa int32
	var ab, bK, bL, ac, bM, n, o, p, q, ad, bN, bO, C, z, D, E int32
	var N, ae, bP, bQ, bR, cD, af, aC, ag, ah, ai, aD, bS, r, s, t int32
	var u, bT, bU, bV, bW, bX, bY, aj, bZ, b0, O int32
	var cE int64
	_, _, _ = b7, cc, cr
	aE = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	b2 = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	if l3 == aE {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto a
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 651
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 89434
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, R+88888, b+16)
	a = m.M
a:
	aO = m.G1
	Fn9206(m, aO+611, 141, aO+2134)
	a = m.M
	O = 0
d:
	m.G0 = b + 96
	return O
b:
	if r == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		O = u
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		O = u
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	O = u
	goto d
w:
	if 1073741823 < aD {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	bS = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	r = af
	s = ag
	t = ah
	u = ai
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	bR = m.G1
	Fn9206(m, bR+611, N, bR+2134)
	a = m.M
	if z != 0 {
		goto J
	}
	r = C
	s = D
	t = E
	u = 0
	goto b
K:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	ci = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[127])))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a2 == a0 {
		goto L
	}
	ck = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, F, a1)
	a = m.M
	d = ck
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a3 = 143
	if d != 0 {
		goto N
	}
	ac = 0
k:
	bM = 0
	n = ac
	o = bM
	p = bM
	q = a3
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = n
	z = f
	D = o
	E = p
	N = q
	goto c
l:
	as = 0
	C = as
	z = as
	D = ar
	E = as
	N = 142
	goto c
x:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ch = m.G28
	if cg == ch {
		goto O
	}
	A = 0
	aT = b + 76
	H = j
	aU = -2147483648
P:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	f = Fn9204(m, H, aT, aU, aq)
	a = m.M
	if A == aq {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if f != 0 {
		goto K
	}
	ar = aZ
	goto l
Q:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto z
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aM, ce)
	a = m.M
	if cf != 0 {
		goto R
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ar = aN
	goto l
S:
	if v == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[128])))
	an = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[129])))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, b8, an, b9)
	a = m.M
	if G == aH {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	j = G
	goto x
u:
	if l2 != 1 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	F = Q
	goto n
v:
	am = 0
	b3 = m.G1
	b4 = Fn9333(m, l3, l1+l2<<2, b+72, am, b+68, l2, ak, b3+651, am)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < am {
		goto S
	}
	if l2 != 0 {
		F = v
		goto n
	}
	if v != 0 {
		F = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 651
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 89434
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, P+88888, b+48)
	a = m.M
	goto a
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto v
z:
	ao = Fn9209(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao != 0 {
		j = ao
		goto x
	}
	ar = 0
	goto l
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
O:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	A = ap
	aT = b + 72
	H = S
	aU = 1
	goto P
L:
	cl = m.Env.PyObject_GetAttr(m, F, a1)
	a = m.M
	d = cl
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
Y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cn, b+72, int32(-2147483647), I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto o
	}
	at = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		a7 = at
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6
Z:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		ac = I
		goto k
	}
	co = m.G5
	if c == co {
		ba = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ba + 13808
		cp = m.G4
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, ba+89139, b)
		a = m.M
		ac = I
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G9
	ct = m.G1
	if bb == cs {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[131])))
	cu = m.G22
	if bb != cu {
		goto ab
	}
aa:
	bd = m.Env.PyDict_Size(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto ac
	}
	J = c
	aw = bd
	ax = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	ay = 0
	if J == ay {
		n = I
		o = ay
		p = ay
		q = a3
		goto e
	}
	k = J
	bl = aw
	bm = ax
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	h = K
	g = K
	i = K
D:
	cy = Fn9372(m, k, bl, b+88, b+84, b+92, bm)
	a = m.M
	switch cy + 1 {
	case 0:
		Y = h
		Z = g
		aa = i
		ab = 143
		goto ae
	case 1:
		goto af
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = m.G28
	if cz == cA {
		goto ah
	}
	l = 0
	x = e
	W = -2147483648
	X = b + 76
r:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	y = Fn9204(m, x, X, W, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if l == aB {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if y != 0 {
		goto ai
	}
	bI = g
	bJ = 144
aj:
	Y = V
	Z = bI
	aa = e
	ab = bJ
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = Y
	o = Z
	p = aa
	q = ab
	goto e
F:
	k = w
	bl = 0
	bm = bg
	goto ad
ab:
	if bc == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bg = 0
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483647), bg)
	a = m.M
	if w != 0 {
		goto al
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ac = bh
	goto k
ac:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be + bf
	J = c
	aw = bd
	ax = bf
	goto B
f:
	J = T
	aw = U
	ax = 0
	goto B
ak:
	cx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = cx
	U = 0
	goto f
al:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = m.G21
	if bi == cv {
		goto F
	}
	cw = m.G20
	if bi == cw {
		goto F
	}
	au = m.Env.PyObject_GetIter(m, w)
	a = m.M
	av = 0
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		T = au
		U = av
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		T = au
		U = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	T = au
	U = av
	goto f
af:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto am
	}
	r = h
	s = g
	t = i
	u = f
	goto b
an:
	bI = y
	bJ = 146
	goto aj
ah:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bv + 1
ap:
	az = 1
	aA = b + 72
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = B
	x = L
	W = az
	X = aA
	goto r
ai:
	if g == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = m.G5
	if y == cB {
		h = V
		g = y
		i = e
		goto D
	}
	cC = m.Env.PyObject_SetItem(m, f, V, y)
	a = m.M
	if 0 <= cC {
		h = V
		g = y
		i = e
		goto D
	}
	goto an
am:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	af = h
	aC = f
	ag = g
	ah = i
	ai = f
	aD = bH
	goto w
J:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	af = C
	aC = z
	ag = D
	ah = E
	ai = 0
	aD = cD
	goto w
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b2, b, az, aA, e, aB, b3, aa, ab, aC, ac, aD, aE, aF, b4 int32
	var aG, b5, aH, ad, ae, aI, b6, aJ, aK, af, t, u, b7, b8, b9, ca int32
	var aL, ag, aM, ah, aN, I, cb, cc, cd, aO, ai, l, ce, aj, n, cf int32
	var aP, ak, aQ, al, aR, cg, o, c, d, ch, aS, ci, aT, cj, ck, f int32
	var aU, cl, cm, g, aV, am, aW, aX, aY, cn, co, x, y, aZ, a0, an int32
	var ao, a1, a2, J, h, p, K, ap, i, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, cp, bd, z, cq, q, j, cr, be, cs, ct, cu, cv, cw int32
	var aq, bf, ar, bg, cx, bh, as, bi, cy, cz, at, cA, L, bj, N, bk int32
	var bl, cB, bm, cC, bn, O, bo, bp, bq, br, bs, bt, cD, P, bu, cE int32
	var cF, bv, Q, bw, bx, by, bz, bA, au, bB, bC, bD, av, aw, cG, cH int32
	var A, bE, cI, ax, bF, cJ, bG, bH, bI, bJ, bK, bL, r, s, bM, R int32
	var S, T, U, B, C, D, E, bN, bO, k, v, w, V, bP, bQ, W int32
	var bR, bS, bT, bU, F, X, cK, cL, cM, Y, bV, bW, Z, bX, bY, bZ int32
	var b0, b1, G, H int32
	var cN int64
	_, _ = cd, cM
	ay = 0
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	az = 2
	if az < l2 {
		goto H
	}
	aA = az
I:
	e = m.Env.PyTuple_FromArray(m, l1+8, aA+-2)
	a = m.M
	if e == 0 {
		G = b
		H = ay
		goto c
	}
	aB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	cN = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto z
	}
	if aa == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
J:
	aE = 2
	if l2 < aE {
		goto N
	}
	aF = aE
O:
	b4 = m.G1
	aG = 0
	b5 = Fn9333(m, l3, l1+l2<<2, b+56, 0, b+72, aF, aa, b4+29715, aG)
	a = m.M
	if b5 < aG {
		goto z
	}
	if 1 < l2 {
		goto d
	}
	aH = (2 - l2) & 3
	if aH == 0 {
		af = l2
		goto P
	}
	ad = b + 72 + l2<<2
	ae = l2
	aI = aH
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b6 == 0 {
		F = ae
		goto e
	}
	aJ = ae + 1
	aK = aI + -1
	if aK != 0 {
		ad = ad + 4
		ae = aJ
		aI = aK
		goto Q
	}
	af = aJ
P:
	if uint32(l2+1) < 3 {
		goto d
	}
	t = b + 72 + af<<2
	u = af
R:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b7 == 0 {
		F = u
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if b8 != 0 {
		goto S
	}
	F = u + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 29715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 18628
	cK = m.G13
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, X+88888, b+32)
	a = m.M
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW
	if bW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	b1 = m.G1
	Fn9206(m, b1+29648, 211, b1+2134)
	a = m.M
	G = b
	H = ay
c:
	m.G0 = G + 80
	return H
H:
	aA = l2
	goto I
T:
	F = u + 2
	goto e
U:
	F = u + 3
	goto e
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aj = ce
V:
	n = *(*int32)(unsafe.Add(a, uint32(aj)))
	if n == 0 {
		goto W
	}
	cf = m.G5
	if n != cf {
		goto X
	}
W:
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aP != 0 {
		aj = aP
		goto V
	}
	ak = 0
	o = ak
	c = ak
	d = ak
Y:
	ch = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[127])))
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aT == 0 {
		goto Z
	}
	cj = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, ai, aS)
	a = m.M
	f = cj
aa:
	if f == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto k
	}
	am = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		aX = am
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW
ac:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G28
	if cn == co {
		goto ad
	}
	J = -2147483648
	h = 0
	p = g
	K = b + 60
l:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn9204(m, p, K, J, ap)
	a = m.M
	if h == ap {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if i == 0 {
		goto j
	}
	if c == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	cp = m.G5
	if i == cp {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd <= 1073741823 {
		goto ae
	}
	R = i
	S = b
	T = i
	U = e
C:
	if R == 0 {
		k = S
		v = T
		w = U
		goto q
	}
	B = R
	C = S
	D = T
	E = U
D:
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		k = C
		v = D
		w = E
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		k = C
		v = D
		w = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = C
	v = D
	w = E
q:
	V = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if V == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if W == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= bT {
		G = k
		H = v
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		G = k
		H = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = k
	H = v
	goto c
y:
	if l2 < 2 {
		goto af
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto d
N:
	aF = l2
	goto O
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b9 == 0 {
		goto T
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if ca == 0 {
		goto U
	}
	aL = u + 4
	if aL != 2 {
		t = t + 16
		u = aL
		goto R
	}
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 29715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 18628
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, I+88888, b)
	a = m.M
	goto f
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ + 1
ai:
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
aj:
	cg = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	c = al
	d = cg
	goto Y
Z:
	ck = m.Env.PyObject_GetAttr(m, ai, aS)
	a = m.M
	f = ck
	goto aa
ae:
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
	R = i
	S = b
	T = i
	U = e
	goto C
a:
	bM = m.G1
	Fn9206(m, bM+29648, s, bM+2134)
	a = m.M
	R = r
	S = b
	T = 0
	U = e
	goto C
E:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	r = bJ
	s = bK
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	cG = m.G46
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	A = Fn9204(m, cH, b+60, -2147483647, aw)
	a = m.M
	bE = 220
	cI = m.G5
	if A == aw {
		r = cI
		s = bE
		goto a
	}
	ax = 0
	Fn9240(m, A, ax, ax, ax)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	cJ = m.G5
	if 1073741823 < bF {
		r = cJ
		s = bE
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	bH = 220
	bI = m.G5
	if bG != 0 {
		r = bI
		s = bH
		goto a
	}
	bJ = bI
	bK = bH
	bL = A
	goto E
g:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = o
	if Q == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bA = 213
	au = 0
	if d == au {
		r = au
		s = bA
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		r = au
		s = bA
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	bD = 213
	av = 0
	if bC == av {
		bJ = av
		bK = bD
		bL = d
		goto E
	}
	r = av
	s = bD
	goto a
b:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cD == 0 {
		goto ak
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	cE = m.G5
	if 1073741823 < bu {
		B = cE
		C = b
		D = P
		E = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bu + 1
	cF = m.G5
	B = cF
	C = b
	D = P
	E = e
	goto D
j:
	z = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cq = m.G46
	if z == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cq)))
	if q != j {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	N = z
am:
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	cB = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < bm {
		goto an
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = bm + 1
an:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = o
	if O == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	if c == 0 {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if d == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
ad:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0 + 1
ap:
	an = 1
	ao = b + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		J = an
		h = y
		p = x
		K = ao
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		J = an
		h = y
		p = x
		K = ao
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	J = an
	h = y
	p = x
	K = ao
	goto l
al:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cr)+84))
	if be&67108864 == 0 {
		goto aq
	}
	cs = Fn9342(m, q, j)
	a = m.M
	at = cs
F:
	if at == 0 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)+88))
	L = cA
G:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bj
	if L == bj {
		goto v
	}
	N = L
	goto am
aq:
	ct = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	if -1 < cu {
		goto h
	}
	if -1 < be {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cv&1073741824 == 0 {
		goto h
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if cw&64 == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aq == 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bf < 1 {
		goto g
	}
	ar = aq + 16
	bg = bf
as:
	cx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cx == j {
		L = z
		goto G
	}
	bh = bg + -1
	if bh == 0 {
		goto g
	}
	ar = ar + 4
	bg = bh
	goto as
h:
	cz = m.Env.PyErr_GivenExceptionMatches(m, q, j)
	a = m.M
	at = cz
	goto F
ar:
	as = q
at:
	if as == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(as)+128))
	if bi != j {
		as = bi
		goto at
	}
	L = z
	goto G
au:
	cy = m.G18
	at = base.B2i32(j == cy)
	goto F
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b1, b, b2, ak, al, aF, am, b3, b4, v, P, b5, b6, b7, Q int32
	var aG, F, aH, aI, b8, an, b9, G, aJ, R, ca, cb, cc, aK, aL, aM int32
	var cd, ce, cf, aN, ao, aO, j, cg, ch, S, ap, aP, aQ, aR, aS, A int32
	var aT, H, aU, aq, f, aV, aW, aX, aY, aZ, ar, as, a0, ci, a1, cj int32
	var a2, ck, cl, d, a3, a4, I, cm, cn, c, a5, at, a6, a7, a8, a9 int32
	var co, ba, cp, cq, cr, bb, cs, ct, bc, cu, bd, be, bf, bg, w, bh int32
	var bi, cv, cw, au, av, bj, bk, cx, T, U, J, aw, ax, ay, k, bl int32
	var bm, bn, bo, K, h, g, i, cy, e, bp, bq, V, br, bs, bt, cz int32
	var cA, B, L, bu, bv, az, aA, bw, bx, l, x, W, X, aB, y, by int32
	var bz, bA, bB, bC, bD, cB, cC, bE, bF, bG, bH, bI, bJ, Y, Z, aa int32
	var ab, bK, bL, ac, bM, n, o, p, q, ad, bN, bO, C, z, D, E int32
	var N, ae, bP, bQ, bR, cD, af, aC, ag, ah, ai, aD, bS, r, s, t int32
	var u, bT, bU, bV, bW, bX, bY, aj, bZ, b0, O int32
	var cE int64
	_, _, _ = b7, cc, cr
	aE = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	b2 = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	if l3 == aE {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto a
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 651
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 89434
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, R+88888, b+16)
	a = m.M
a:
	aO = m.G1
	Fn9206(m, aO+580, 337, aO+2134)
	a = m.M
	O = 0
d:
	m.G0 = b + 96
	return O
b:
	if r == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		O = u
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		O = u
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	O = u
	goto d
w:
	if 1073741823 < aD {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	bS = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	r = af
	s = ag
	t = ah
	u = ai
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	bR = m.G1
	Fn9206(m, bR+580, N, bR+2134)
	a = m.M
	if z != 0 {
		goto J
	}
	r = C
	s = D
	t = E
	u = 0
	goto b
K:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	ci = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[127])))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a2 == a0 {
		goto L
	}
	ck = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, F, a1)
	a = m.M
	d = ck
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a3 = 339
	if d != 0 {
		goto N
	}
	ac = 0
k:
	bM = 0
	n = ac
	o = bM
	p = bM
	q = a3
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = n
	z = f
	D = o
	E = p
	N = q
	goto c
l:
	as = 0
	C = as
	z = as
	D = ar
	E = as
	N = 338
	goto c
x:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ch = m.G28
	if cg == ch {
		goto O
	}
	A = 0
	aT = b + 76
	H = j
	aU = -2147483648
P:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	f = Fn9204(m, H, aT, aU, aq)
	a = m.M
	if A == aq {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if f != 0 {
		goto K
	}
	ar = aZ
	goto l
Q:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto z
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aM, ce)
	a = m.M
	if cf != 0 {
		goto R
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ar = aN
	goto l
S:
	if v == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[128])))
	an = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[135])))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, b8, an, b9)
	a = m.M
	if G == aH {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	j = G
	goto x
u:
	if l2 != 1 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	F = Q
	goto n
v:
	am = 0
	b3 = m.G1
	b4 = Fn9333(m, l3, l1+l2<<2, b+72, am, b+68, l2, ak, b3+651, am)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < am {
		goto S
	}
	if l2 != 0 {
		F = v
		goto n
	}
	if v != 0 {
		F = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 651
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 89434
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, P+88888, b+48)
	a = m.M
	goto a
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto v
z:
	ao = Fn9209(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao != 0 {
		j = ao
		goto x
	}
	ar = 0
	goto l
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
O:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	A = ap
	aT = b + 72
	H = S
	aU = 1
	goto P
L:
	cl = m.Env.PyObject_GetAttr(m, F, a1)
	a = m.M
	d = cl
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
Y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cn, b+72, int32(-2147483647), I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto o
	}
	at = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		a7 = at
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6
Z:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		ac = I
		goto k
	}
	co = m.G5
	if c == co {
		ba = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ba + 13808
		cp = m.G4
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, ba+89139, b)
		a = m.M
		ac = I
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G9
	ct = m.G1
	if bb == cs {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[131])))
	cu = m.G22
	if bb != cu {
		goto ab
	}
aa:
	bd = m.Env.PyDict_Size(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto ac
	}
	J = c
	aw = bd
	ax = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	ay = 0
	if J == ay {
		n = I
		o = ay
		p = ay
		q = a3
		goto e
	}
	k = J
	bl = aw
	bm = ax
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	h = K
	g = K
	i = K
D:
	cy = Fn9372(m, k, bl, b+88, b+84, b+92, bm)
	a = m.M
	switch cy + 1 {
	case 0:
		Y = h
		Z = g
		aa = i
		ab = 339
		goto ae
	case 1:
		goto af
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = m.G28
	if cz == cA {
		goto ah
	}
	l = 0
	x = e
	W = -2147483648
	X = b + 76
r:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	y = Fn9204(m, x, X, W, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if l == aB {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if y != 0 {
		goto ai
	}
	bI = g
	bJ = 340
aj:
	Y = e
	Z = bI
	aa = V
	ab = bJ
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = Y
	o = Z
	p = aa
	q = ab
	goto e
F:
	k = w
	bl = 0
	bm = bg
	goto ad
ab:
	if bc == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bg = 0
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483647), bg)
	a = m.M
	if w != 0 {
		goto al
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ac = bh
	goto k
ac:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be + bf
	J = c
	aw = bd
	ax = bf
	goto B
f:
	J = T
	aw = U
	ax = 0
	goto B
ak:
	cx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = cx
	U = 0
	goto f
al:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = m.G21
	if bi == cv {
		goto F
	}
	cw = m.G20
	if bi == cw {
		goto F
	}
	au = m.Env.PyObject_GetIter(m, w)
	a = m.M
	av = 0
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		T = au
		U = av
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		T = au
		U = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	T = au
	U = av
	goto f
af:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto am
	}
	r = h
	s = g
	t = i
	u = f
	goto b
an:
	bI = y
	bJ = 342
	goto aj
ah:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bv + 1
ap:
	az = 1
	aA = b + 72
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = B
	x = L
	W = az
	X = aA
	goto r
ai:
	if g == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = m.G5
	if y == cB {
		h = e
		g = y
		i = V
		goto D
	}
	cC = m.Env.PyObject_SetItem(m, f, y, V)
	a = m.M
	if 0 <= cC {
		h = e
		g = y
		i = V
		goto D
	}
	goto an
am:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	af = h
	aC = f
	ag = g
	ah = i
	ai = f
	aD = bH
	goto w
J:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	af = C
	aC = z
	ag = D
	ah = E
	ai = 0
	aD = cD
	goto w
}
