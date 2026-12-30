//go:build !arm64 && !amd64

package p101

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p100"
	"unsafe"
)

func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, an, bX, J, ao, W, ap, X, aq, bY, ar, bZ, Y, as, Z int32
	var at, K, b0, b1, b2, b3, au, b4, av, aa, ab, aw, b5, ax, ay, ac int32
	var p, q, b6, b7, b8, b9, az, aA, L, y, ad, aB, ca, aC, aD, z int32
	var cb, cc, aE, aF, aG, aH, aI, i, aJ, e, ae, af, aK, aL, aM, aN int32
	var cd, ce, cf, aO, A, cg, ch, ci, cj, k, B, aP, ck, ag, cl, C int32
	var aQ, aR, cm, cn, co, aS, d, cp, aT, cq, aU, cr, cs, f, N, aV int32
	var ct, cu, ah, ai, aW, aX, aY, aZ, a0, D, r, a1, a2, c, a3, a4 int32
	var a5, a6, cv, cw, cx, cy, a7, a8, a9, ba, cz, cA, cB, cC, bb, bc int32
	var bd, cD, aj, cE, E, be, bf, cF, cG, cH, bg, g, cI, bh, cJ, bi int32
	var cK, cL, h, O, P, F, ak, bj, bk, bl, bm, bn, bo, cM, cN, al int32
	var am, bp, bq, br, bs, s, G, bt, bu, cO, cP, bv, Q, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, t, u, bF, bG, v, w, x, bH, bI, l int32
	var n, bJ, bK, o, j, bL, bM, R, bN, bO, S, bP, bQ, H, T, cQ int32
	var cR, cS, U, bR, bS, V, bT, bU, bV, I int32
	var cT int64
	_, _, _ = b2, cb, cS
	bW = m.G0
	b = bW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	an = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	cT = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 43737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27538
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, K+124398, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bV = m.G1
	Fn1486(m, bV+43705, 1002, bV+4243)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 43737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27538
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+124398, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	if aB < 1 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ca != 12 {
		goto s
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3]))) = aD
	z = *(*int32)(unsafe.Add(a, uint32(aC+958852+aD<<2)+1312))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	cb = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ae = 1003
	af = i
t:
	aK = m.G1
	Fn1486(m, aK+43705, ae, aK+4243)
	a = m.M
	o = af
	j = 0
h:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		I = j
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	av = (2 - l2) & 3
	if av == 0 {
		ac = l2
		goto T
	}
	aa = l2
	ab = b + 72 + l2<<2
	aw = av
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b5 == 0 {
		H = aa
		goto b
	}
	ax = aa + 1
	ay = aw + -1
	if ay != 0 {
		aa = ax
		ab = ab + 4
		aw = ay
		goto U
	}
	ac = ax
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ac
	q = b + 72 + ac<<2
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b6 == 0 {
		H = p
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b7 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	b3 = m.G1
	au = 0
	b4 = Fn1535(m, l3, ao, b+56, b+72, l2, J, b3+43737, au)
	a = m.M
	if b4 < au {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bY = m.G1
	ar = 0
	bZ = Fn1535(m, l3, ao, b+56, b+72, l2, J, bY+43737, ar)
	a = m.M
	if bZ < ar {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b8 == 0 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b9 == 0 {
		goto P
	}
	az = p + 4
	if az != 2 {
		p = az
		q = q + 16
		goto V
	}
	goto g
S:
	aL = 0
	aM = 1003
	aN = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	cf = m.Env.PyDict_SetItem(m, e, cd, ce)
	a = m.M
	if aL <= cf {
		goto ab
	}
	O = aL
	P = 0
	F = e
	ak = aM
w:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bl = m.G1
	Fn1486(m, bl+43705, ak, bl+4243)
	a = m.M
	bm = 0
	if P != 0 {
		v = O
		w = P
		x = bm
		goto i
	}
	l = O
	n = bm
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		o = i
		j = n
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	cc = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aE = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aE != 0 {
		i = aE
		goto Q
	}
	aF = 1002
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		ae = aF
		af = aG
		goto t
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	ae = aF
	af = aI
	goto t
i:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		l = v
		n = x
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bG
	w = k
	x = 0
	goto i
a:
	bF = m.G1
	Fn1486(m, bF+43705, u, bF+4243)
	a = m.M
	bG = t
	goto y
m:
	t = 0
	u = 1010
	goto a
c:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		v = c
		w = k
		x = bC
		goto i
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	v = c
	w = k
	x = bE
	goto i
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = m.G12
	if cM == cN {
		goto ad
	}
	s = 0
	G = h
	bt = b + 60
	bu = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	bv = 0
	Q = Fn1478(m, G, bt, bu, bv)
	a = m.M
	if s == bv {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 1013
	goto a
ab:
	aO = 0
	A = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	k = Fn1483(m, A+788180, aO, cg, i, ch, ci, cj)
	a = m.M
	if k == 0 {
		O = aO
		P = 0
		F = e
		ak = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[9])))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[11])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if C == 0 {
		goto ag
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	d = C
B:
	cp = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[12])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aU == 0 {
		goto ah
	}
	cr = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	f = cr
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aV = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G12
	if ct == cu {
		goto ak
	}
	a0 = b + 60
	D = f
	r = 0
	a1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	a2 = 0
	c = Fn1478(m, D, a0, a1, a2)
	a = m.M
	if r == a2 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cv = m.G18
	if y == cv {
		goto E
	}
	cw = m.G17
	if y == cw {
		goto E
	}
	cx = m.G5
	if y != cx {
		goto am
	}
E:
	cy = m.G18
	ba = base.B2i32(y == cy)
an:
	if ba == 0 {
		goto c
	}
	cz = m.G18
	if c == cz {
		goto F
	}
	cA = m.G17
	if c == cA {
		goto F
	}
	cB = m.G5
	if c != cB {
		goto ao
	}
F:
	cC = m.G18
	bc = base.B2i32(c == cC)
ap:
	if bc != 0 {
		goto c
	}
	bd = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[9])))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[13])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if E == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = be + 1
	g = E
G:
	cI = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[14])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bi == 0 {
		goto ar
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	h = cK
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	ak = 1013
	goto w
ag:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto at
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aR, cn)
	a = m.M
	if co == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aS = Fn1488(m, ag)
	a = m.M
	if aS == 0 {
		goto m
	}
	d = aS
	goto B
ah:
	cs = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	f = cs
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a8 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a9 = m.G1
	Fn1486(m, a9+43705, 1010, a9+4243)
	a = m.M
	bG = 0
	goto y
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
au:
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	a0 = b + 56
	D = ah
	r = ai
	a1 = 2
	goto al
am:
	a7 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a7 {
		ba = a7
		goto an
	}
	t = c
	u = 1012
	goto a
ao:
	bb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto ap
	}
	t = c
	u = 1012
	goto a
aq:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto J
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bf, cG)
	a = m.M
	if cH != 0 {
		goto aw
	}
	t = c
	u = 1013
	goto a
J:
	bg = Fn1488(m, aj)
	a = m.M
	if bg != 0 {
		g = bg
		goto G
	}
	t = c
	u = 1013
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cL = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	h = cL
	goto as
ad:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bp + 1
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
ay:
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
	s = am
	G = al
	bt = b + 56
	bu = 2
	goto ae
af:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bK, b, al, B, am, S, an, T, ao, U, ap, bL, bM, V, aq int32
	var W, ar, X, as, C, bN, bO, bP, bQ, bR, at, au, Y, Z, bS, aa int32
	var ab, n, o, bT, bU, bV, bW, av, g, aw, ax, ay, f, az, bX, ac int32
	var bY, r, aA, aB, bZ, b0, b1, aC, aD, h, b2, aE, b3, aF, b4, b5 int32
	var j, D, aG, b6, b7, ad, ae, aH, aI, aJ, aK, p, s, aL, aM, aN int32
	var t, aO, aP, aQ, aR, aS, aT, b8, b9, aU, ca, cb, cc, cd, ce, af int32
	var aV, cf, cg, E, ch, aW, ci, aX, cj, c, aY, ck, ag, cl, u, aZ int32
	var a0, cm, cn, co, a1, a2, a3, i, cp, a4, cq, a5, cr, cs, k, F int32
	var a6, ct, cu, ah, ai, a7, a8, a9, ba, q, v, bb, bc, bd, w, be int32
	var bf, bg, bh, bi, bj, cv, cw, bk, cx, cy, cz, cA, cB, bl, cC, cD int32
	var cE, cF, bm, bn, bo, bp, bq, br, bs, d, e, bt, cG, G, H, aj int32
	var bu, x, y, I, J, bv, bw, l, K, bx, by, L, bz, bA, N, bB int32
	var bC, z, O, cH, cI, cJ, P, bD, bE, Q, bF, bG, R, bH, bI, bJ int32
	var A int32
	var cK, cL int64
	_, _ = bP, cJ
	ak = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	if l3 == ak {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 47265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27538
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+124398, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bJ = m.G1
	Fn1610(m, bJ+47211, 131, bJ+1428)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 47265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27538
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, O+124398, b+32)
	a = m.M
	goto c
K:
	z = o + 2
	goto b
L:
	z = o + 3
	goto b
M:
	z = l2 + Z
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto O
	}
	az = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	ac = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if r == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		h = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
	h = r
t:
	b2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[19])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aF == 0 {
		goto Q
	}
	b4 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	j = b4
R:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto S
	}
	if 1073741823 < D {
		goto u
	}
	aG = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G12
	if b6 == b7 {
		goto T
	}
	p = 0
	s = j
	aL = b + 68
	aM = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = 0
	t = Fn1600(m, s, aL, aM, aN)
	a = m.M
	if p == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t != 0 {
		goto V
	}
	d = g
	e = 145
a:
	bt = m.G1
	Fn1610(m, bt+47211, e, bt+1428)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 0
	H = d
	aj = cG
W:
	if 1073741823 < aj {
		x = G
		y = H
		goto j
	}
	bu = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		x = G
		y = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = G
	y = H
j:
	if y == 0 {
		l = x
		goto k
	}
	I = x
	J = y
X:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		l = I
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		l = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = I
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		A = l
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		A = l
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		A = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = l
	goto e
w:
	at = 3
	au = l2 & at
	if au == at {
		ab = l2
		goto Y
	}
	Y = b + 80 + l2<<2
	Z = 0
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bS == 0 {
		goto M
	}
	aa = Z + 1
	if au^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Z
	}
	ab = l2 + aa
Y:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + ab<<2
	o = ab
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT == 0 {
		z = o
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bU != 0 {
		goto ab
	}
	z = o + 1
	goto b
H:
	bQ = m.G1
	bR = Fn1695(m, l3, am, b+64, b+80, l2, B, bQ+47265)
	a = m.M
	if bR < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bL = m.G1
	bM = Fn1695(m, l3, am, b+64, b+80, l2, B, bL+47265)
	a = m.M
	if bM < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
ab:
	bV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bV == 0 {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bW == 0 {
		goto L
	}
	av = o + 4
	if av != 3 {
		n = n + 16
		o = av
		goto aa
	}
	goto f
O:
	aD = m.G1
	Fn1610(m, aD+47211, 143, aD+1428)
	a = m.M
	I = 0
	J = g
	goto X
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto x
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aB, b0)
	a = m.M
	if b1 != 0 {
		goto ai
	}
	d = g
	e = 145
	goto a
x:
	aC = Fn1613(m, ac)
	a = m.M
	if aC != 0 {
		h = aC
		goto t
	}
	d = g
	e = 145
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Q:
	b5 = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	j = b5
	goto R
y:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = br
	e = bs
	goto a
n:
	cp = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[19])))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a5 == 0 {
		goto aj
	}
	cr = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, i, a4)
	a = m.M
	k = cr
ak:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto al
	}
	if 1073741823 < F {
		goto z
	}
	a6 = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = m.G12
	if ct == cu {
		goto am
	}
	q = 0
	v = k
	bb = b + 68
	bc = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bd = 0
	w = Fn1600(m, v, bb, bc, bd)
	a = m.M
	if q == bd {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if w != 0 {
		goto ao
	}
	d = c
	e = 152
	goto a
S:
	if D <= 1073741823 {
		goto ap
	}
	d = g
	e = 145
	goto a
T:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	p = ae
	s = ad
	aL = b + 64
	aM = 2
	goto U
V:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	b8 = m.G5
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[20])))
	if t == b8 {
		goto as
	}
	ca = m.Env.PyDict_SetItem(m, f, aU, ay)
	a = m.M
	if !(0 <= ca) {
		d = g
		e = 146
		goto a
	}
at:
	cd = m.G5
	if g != cd {
		c = g
		goto p
	}
	ce = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[21])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		E = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[21])))
	E = cg
au:
	ch = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aW {
		c = E
		goto p
	}
	ci = m.G5
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aX
	if aX != 0 {
		c = E
		goto p
	}
	cj = m.G5
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = E
p:
	aY = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[17])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if u == 0 {
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		i = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	i = u
	goto n
as:
	cb = m.G5
	cc = m.Env.PyDict_SetItem(m, f, aU, cb)
	a = m.M
	if 0 <= cc {
		goto at
	}
	d = g
	e = 148
	goto a
av:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto D
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a0, cn)
	a = m.M
	if co != 0 {
		goto aw
	}
	d = c
	e = 152
	goto a
D:
	a1 = Fn1613(m, ag)
	a = m.M
	if a1 != 0 {
		i = a1
		goto n
	}
	d = c
	e = 152
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ap:
	a2 = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	a3 = 145
	if a2 == 0 {
		bq = h
		br = g
		bs = a3
		goto y
	}
	d = g
	e = a3
	goto a
aj:
	cs = m.Env.PyObject_GetAttr(m, i, a4)
	a = m.M
	k = cs
	goto ak
al:
	if F <= 1073741823 {
		goto ax
	}
	d = c
	e = 152
	goto a
am:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	q = ai
	v = ah
	bb = b + 64
	bc = 2
	goto an
ao:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	cv = m.G5
	cw = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[23])))
	if w == cv {
		goto aA
	}
	cx = m.Env.PyDict_SetItem(m, f, bk, c)
	a = m.M
	if !(0 <= cx) {
		d = c
		e = 153
		goto a
	}
aB:
	cA = m.G5
	cB = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[24])))
	if ax != cA {
		goto aC
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[21])))
	cE = m.Env.PyDict_SetItem(m, f, bl, cD)
	a = m.M
	if 0 <= cE {
		goto G
	}
	d = c
	e = 158
	goto a
aA:
	cy = m.G5
	cz = m.Env.PyDict_SetItem(m, f, bk, cy)
	a = m.M
	if 0 <= cz {
		goto aB
	}
	d = c
	e = 155
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if bm <= 1073741823 {
		goto aD
	}
	x = f
	y = c
	goto j
aC:
	cF = m.Env.PyDict_SetItem(m, f, bl, ax)
	a = m.M
	if 0 <= cF {
		goto G
	}
	d = c
	e = 160
	goto a
aD:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	G = f
	H = c
	aj = bn
	goto W
ax:
	bo = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	bp = 152
	if bo != 0 {
		d = c
		e = bp
		goto a
	}
	bq = i
	br = c
	bs = bp
	goto y
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, bN, b, c, bO, bP, ag, bQ, bR, bS, h, ah, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, f, ai, b3, b4, N, aj, ak, al, am, O int32
	var an, b5, P, b6, x, ao, ap, b7, b8, b9, Q, q, d, r, s, C int32
	var aq, R, S, T, y, e, ar, as, at, au, ca, cb, cc, cd, av, aw int32
	var ax, ay, az, aA, ce, aB, cf, aC, cg, ch, U, aD, aE, ci, V, cj int32
	var ck, aF, cl, cm, cn, co, t, aG, aH, aI, aJ, aK, aL, aM, g, cp int32
	var cq, D, E, aN, aO, aP, aQ, z, aR, u, aS, cr, cs, ct, cu, cv int32
	var i, aT, aU, aV, aW, aX, aY, aZ, a0, a1, cw, j, a2, a3, k, cx int32
	var a4, a5, a6, v, cy, a7, a8, l, a9, ba, bb, F, cz, bc, n, cA int32
	var G, W, bd, be, bf, bg, w, A, bh, bi, bj, X, bk, bl, bm, bn int32
	var bo, bp, bq, cB, Y, o, cC, br, Z, bs, aa, bt, cD, bu, bv, bw int32
	var ab, bx, by, ac, bz, cE, bA, H, bB, bC, cF, cG, ad, bD, bE, cH int32
	var cI, p, I, bF, bG, J, bH, bI, K, bJ, bK, ae, cJ, bL, L, af int32
	var bM int64
	B = 0
	bN = m.G0
	b = bN - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto J
	case 1:
		goto K
	default:
		af = B
	}
q:
	m.G0 = b + 64
	return af
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2100(m, l0)
	a = m.M
	af = L
	goto q
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ae = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cJ == ae {
		L = ae
		goto d
	}
	bL = m.G1
	Fn2216(m)
	a = m.M
	Fn2087(m, bL+50163, p, bL+4378)
	a = m.M
	L = ae
	goto d
a:
	p = 530
	goto b
r:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G12
	if cp == cq {
		goto L
	}
	z = g
	aR = b | 4
	u = 0
	aS = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[25])))
	if i == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
N:
	aU = m.Env.PyObject_Vectorcall(m, z, aR, aS, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	if u == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	if aU == a1 {
		goto a
	}
	cw = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[26])))
	k = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if k == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+136))
	if a4 != 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		v = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 + 1
	v = k
u:
	cy = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[27])))
	l = m.Env.X_PyType_Lookup(m, a7, a8)
	a = m.M
	if l == 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+136))
	if ba != 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	bc = a9
	n = l
T:
	cA = m.G12
	if bc == cA {
		goto U
	}
	w = 0
	A = n
	bh = b + 4
	bi = -2147483648
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	X = Fn2073(m, A, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if w == bj {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	if X == bo {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cB
W:
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o == 0 {
		goto X
	}
	cC = m.G5
	if o != cC {
		goto Y
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if br != 0 {
		Y = br
		goto W
	}
	Z = 0
	bu = Z
	bv = Z
	bw = Z
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		bA = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bz + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bA = cE
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = bA
	goto q
K:
	q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bM
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bM
	if l2 != 0 {
		goto ab
	}
	C = 0
	Fn2058(m, C)
	a = m.M
	Fn2058(m, C)
	a = m.M
	Fn2058(m, C)
	a = m.M
	aq = m.G1
	Fn2087(m, aq+50083, 536, aq+4378)
	a = m.M
	Fn2214(m, l1, b+52, b+60, b+56)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if y == C {
		goto l
	}
	e = Fn2122(m, d, y, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if e == 0 {
		goto l
	}
	ca = m.G18
	if e == ca {
		goto A
	}
	cb = m.G17
	if e == cb {
		goto A
	}
	cc = m.G5
	if e != cc {
		goto ac
	}
A:
	cd = m.G18
	U = base.B2i32(e == cd)
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if U < 0 {
		goto l
	}
	if U != 0 {
		goto ae
	}
	ci = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2112(m, ci, R, S, T)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
l:
	Fn2215(m, l1, q, s, r)
	a = m.M
	goto a
J:
	bP = m.G5
	if l2 == bP {
		goto af
	}
	ag = 503
	if l2 == 0 {
		p = ag
		goto b
	}
	bQ = m.G1
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+36494)
	a = m.M
	p = ag
	goto b
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	b2 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if f == 0 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
ai:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[29])))
	N = m.Env.PyObject_VectorcallMethod(m, b4, b, int32(-2147483647), f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto C
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto D
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if N != 0 {
		goto aj
	}
ah:
	p = 519
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	an = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[30])))
	P = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, P, b6)
	a = m.M
	if x == O {
		goto ak
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	g = x
	goto r
ak:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto E
	}
	b7 = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, ap, b8)
	a = m.M
	if b9 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto a
E:
	Q = Fn2090(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	if Q != 0 {
		g = Q
		goto r
	}
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
c:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		L = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	L = aM
	goto d
ae:
	Fn2058(m, R)
	a = m.M
	Fn2058(m, S)
	a = m.M
	Fn2058(m, T)
	a = m.M
	Fn2215(m, l1, q, s, r)
	a = m.M
	goto c
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if t == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
an:
	cj = m.G1
	ck = m.Env.Py_EnterRecursiveCall(m, cj+12755)
	a = m.M
	if ck != 0 {
		goto G
	}
	aF = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, aB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aF != 0 {
		t = aF
		goto m
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl != 0 {
		goto G
	}
	cm = m.G1
	cn = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+51292)
	a = m.M
G:
	t = 0
	goto m
ac:
	ch = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	U = ch
	goto ad
ab:
	if q == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		goto c
	}
	ce = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[32])))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+64))
	if aC != 0 {
		goto an
	}
	cg = m.Env.PyObject_Call(m, d, aB, int32(0))
	a = m.M
	t = cg
	goto m
L:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = E
	aR = b
	u = D
	aS = 2
	goto M
O:
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetObject(m, cI, a3)
	a = m.M
	goto a
P:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, k, j, a2)
	a = m.M
	if a6 == 0 {
		goto a
	}
	v = a6
	goto u
j:
	ad = 530
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		p = ad
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		p = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = ad
	goto b
Q:
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetObject(m, cG, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
R:
	F = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l, j, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	if F == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = cz
	n = F
	goto T
U:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	w = W
	A = G
	bh = b
	bi = 1
	goto V
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
as:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bt {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt + 1
at:
	cD = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	bu = cD
	bv = o
	bw = aa
	goto Z
}
func Fn3026(m *base.Module, l0 int32) int32 {
	a := m.M
	var bL, c, bM, af, bN, bO, bP, ag, ah, E, L, ai, aj, ak, al, am int32
	var an, N, bQ, bR, bS, bT, O, ao, P, ap, bU, aq, Q, bV, ar, bW int32
	var as, at, au, av, R, aw, ax, S, F, T, U, ay, az, aA, G, bX int32
	var H, bY, aB, aC, aD, aE, aF, V, I, bZ, aG, W, b0, b1, b2, aH int32
	var b3, aI, w, aJ, aK, aL, aM, b4, b5, aN, b6, b7, b8, b9, X, ca int32
	var cb, cc, cd, Y, ce, cf, aO, cg, ch, j, Z, ci, aP, cj, ck, aQ int32
	var cl, p, cm, q, aR, cn, aS, t, aT, co, cp, cq, aU, aV, aW, aX int32
	var aY, cr, cs, r, aZ, ct, a0, u, a1, cu, cv, cw, a2, a3, a4, a5 int32
	var aa, cx, cy, cz, b, J, l, ab, a6, cA, cB, cC, x, cD, cE, cF int32
	var cG, n, cH, y, cI, cJ, cK, a7, cL, cM, a8, a9, ba, bb, z, k int32
	var bc, bd, cN, cO, cP, ac, be, cQ, cR, cS, A, cT, cU, cV, cW, o int32
	var cX, B, cY, cZ, c0, bf, c1, c2, bg, bh, bi, bj, bk, bl, c3, c4 int32
	var s, c5, bm, bn, c6, c7, c8, bo, bp, bq, br, v, bs, bt, c9, da int32
	var db, bu, bv, C, D, bw, bx, by, f, g, i, h, bz, bA, bB, bC int32
	var bD, bE, bF, d, e, dc, bG, dd, de, ad, bH, K, df, bI, bJ, dg int32
	var dh, di, dj, dk, dl, bK, ae int32
	var dm int64
	_, _, _, _ = bU, cH, cX, c5
	bL = m.G0
	c = bL - 256
	m.G0 = c
	bM = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[33])))
	if af == 0 {
		goto v
	}
	if af != l0 {
		goto w
	}
	ae = 0
i:
	m.G0 = c + 256
	return ae
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + 1
x:
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34]))) = E
	L = 0
	if E != 0 {
		goto y
	}
	d = L
	e = 1
a:
	dc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[33])))
	if bG == 0 {
		goto z
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[34])))
	if d^1|base.B2i32(de == 0) != 0 {
		K = bG
		goto A
	}
	ad = m.G1
	Fn3035(m, ad+67392, e, ad+3530)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	if bH == 0 {
		goto c
	}
	K = bH
A:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[33]))) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[33])))
	if dl != 0 {
		goto B
	}
	bK = -1
C:
	ae = bK
	goto i
w:
	bN = m.G1
	bO = m.G6
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, bP, bN+123417)
	a = m.M
	ae = -1
	goto i
y:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
D:
	aj = m.G1
	ak = m.Env.PyImport_AddModuleRef(m, aj+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35]))) = ak
	if ak == 0 {
		d = L
		e = 1
		goto a
	}
	al = m.G1
	am = m.Env.PyImport_AddModuleRef(m, al+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[36]))) = am
	if am == 0 {
		d = L
		e = 1
		goto a
	}
	an = 0
	N = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	bS = m.Env.PyObject_SetAttrString(m, bQ, N+95542, bR)
	a = m.M
	if !(an <= bS) {
		d = an
		e = 1
		goto a
	}
	bT = m.G7
	O = *(*int32)(unsafe.Add(a, uint32(bT)))
	if O&-65536 == 51314688 {
		goto E
	}
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(O) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(O)>>(uint(ao)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P + 67397
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P + 54148
	ap = c + 48
	bU = m.Env.PyOS_snprintf(m, ap, int32(200), P+72410, c+ao)
	a = m.M
	aq = 1
	Q = 0
	bV = m.Env.PyErr_WarnEx(m, Q, ap, aq)
	a = m.M
	if bV < Q {
		d = Q
		e = aq
		goto a
	}
E:
	ar = 0
	bW = m.G1
	as = m.Env.PyTuple_New(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[37]))) = as
	if as == 0 {
		d = ar
		e = 1
		goto a
	}
	at = 0
	au = m.G1
	av = m.Env.PyBytes_FromStringAndSize(m, au+124857, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[38]))) = av
	if av == 0 {
		d = at
		e = 1
		goto a
	}
	R = 0
	aw = m.G1
	ax = m.Env.PyUnicode_FromStringAndSize(m, aw+124857, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39]))) = ax
	if ax == R {
		d = R
		e = 1
		goto a
	}
	S = 0
	F = S
	T = S
	U = S
F:
	ay = m.G1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+268720+F))))
	aA = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, ay+268896+T, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	if G == aA {
		H = G
		goto j
	}
	if uint32(U) < 5 {
		H = G
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	H = bX
j:
	if H != 0 {
		goto G
	}
	d = 0
	e = 1
	goto a
H:
	aD = m.G1
	aE = aD + 268896 + aB
	aF = m.Env.PyBytes_FromStringAndSize(m, aE, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[40]))) = aF
	V = 1
	I = 0
	if aF == I {
		d = I
		e = V
		goto a
	}
	bZ = m.G1
	aG = m.Env.PyBytes_FromStringAndSize(m, aE+21, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[41]))) = aG
	if aG == 0 {
		d = I
		e = V
		goto a
	}
	W = 96
I:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+970084+W)))
	b2 = m.Env.PyObject_Hash(m, b1)
	a = m.M
	if b2 == -1 {
		d = I
		e = V
		goto a
	}
	aH = W + 4
	if aH != 272 {
		W = aH
		goto I
	}
	b3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	aI = 1
	w = m.Env.PyTuple_Pack(m, aI, c)
	a = m.M
	if w == 0 {
		goto J
	}
	aJ = m.G1
	aK = Fn3027(m, 0, aJ+809680, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[42]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		aN = aK
		goto K
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[42])))
	aN = b5
K:
	if aN != 0 {
		goto k
	}
J:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto k
	}
	d = aI
	e = 1
	goto a
G:
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(bY+970084+F+96))) = H
	aB = T + az
	aC = U + 1
	if aC != 42 {
		F = F + 4
		T = aB
		U = aC
		goto F
	}
	goto H
k:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto d
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[43])))
	if b9 == 0 {
		goto M
	}
	X = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	cd = m.Env.PyObject_SetAttr(m, ca, cb, cc)
	a = m.M
	if cd < 0 {
		goto d
	}
M:
	Y = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Y == 0 {
		goto d
	}
	ce = m.G1
	cf = m.Env.PyDict_GetItemString(m, Y, ce+67397)
	a = m.M
	if cf != 0 {
		goto N
	}
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[33])))
	ch = m.Env.PyDict_SetItemString(m, Y, aO+67397, cg)
	a = m.M
	if ch < 0 {
		goto d
	}
N:
	j = m.G1
	Z = m.G16
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = j + 970344
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = j + 970324
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))) = j + 970316
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ci
	dm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dm
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = aP
	if aP == 0 {
		goto d
	}
	cj = Fn3028(m)
	a = m.M
	if cj < 0 {
		goto d
	}
	ck = Fn3029(m)
	a = m.M
	if ck < 0 {
		goto d
	}
	aQ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cl
	p = 1
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[56])))
	q = Fn3030(m, cm, c+48)
	a = m.M
	if q != 0 {
		goto O
	}
	d = p
	e = 4
	goto a
d:
	bF = 1
	d = bF
	e = bF
	goto a
O:
	aR = 4
	cn = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[55])))
	t = Fn3031(m, q, aS)
	a = m.M
	if t == 0 {
		C = aR
		D = q
		goto e
	}
	aT = 0
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[34])))
	cq = m.Env.PyDict_SetItem(m, cp, aS, t)
	a = m.M
	if cq < aT {
		f = t
		g = aR
		i = q
		h = aT
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aY = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[58])))
	r = Fn3030(m, cs, c+48)
	a = m.M
	if r != 0 {
		goto P
	}
	d = p
	e = 5
	goto a
b:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if h == 0 {
		d = p
		e = g
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		d = p
		e = g
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		d = p
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = p
	e = g
	goto a
o:
	f = bw
	g = bx
	i = by
	h = 0
	goto b
e:
	bw = 0
	bx = C
	by = D
	goto o
P:
	aZ = 5
	ct = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[57])))
	u = Fn3031(m, r, a0)
	a = m.M
	if u == 0 {
		C = aZ
		D = r
		goto e
	}
	a1 = 0
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[34])))
	cw = m.Env.PyDict_SetItem(m, cv, a0, u)
	a = m.M
	if cw < a1 {
		f = u
		g = aZ
		i = r
		h = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aa = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[59])))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[60])))
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[61])))
	b = Fn3032(m, cx, cy, cz)
	a = m.M
	if b == 0 {
		d = p
		e = 8
		goto a
	}
	J = 14
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		C = J
		D = b
		goto e
	}
	ab = 0
	a6 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62])))
	cB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[63])))
	cC = m.Env.PyDict_SetItem(m, l, cA, cB)
	a = m.M
	if cC < ab {
		f = l
		g = J
		i = b
		h = ab
		goto b
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	n = Fn3033(m, x+809648, cD, cE, cF, cG)
	a = m.M
	if n == 0 {
		f = l
		g = J
		i = b
		h = ab
		goto b
	}
	cH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	if y == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = m.G16
	cK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[66])))
	if cI != cJ {
		goto Q
	}
	cL = m.Env.PyDict_SetItem(m, b, a7, n)
	a = m.M
	a8 = cL
R:
	a9 = 0
	if a9 <= a8 {
		goto S
	}
	f = a9
	g = J
	i = b
	h = n
	goto b
Q:
	cM = m.Env.PyObject_SetItem(m, b, a7, n)
	a = m.M
	a8 = cM
	goto R
S:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	z = 18
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		C = z
		D = b
		goto e
	}
	bc = 0
	bd = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[67])))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[68])))
	cP = m.Env.PyDict_SetItem(m, k, cN, cO)
	a = m.M
	if cP < bc {
		f = bc
		g = z
		i = b
		h = k
		goto b
	}
	ac = 0
	be = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62])))
	cR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[69])))
	cS = m.Env.PyDict_SetItem(m, k, cQ, cR)
	a = m.M
	if cS < ac {
		f = ac
		g = z
		i = b
		h = k
		goto b
	}
	A = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	o = Fn3033(m, A+809664, cT, cU, cV, cW)
	a = m.M
	if o == 0 {
		f = ac
		g = z
		i = b
		h = k
		goto b
	}
	cX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	if B == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = m.G16
	c0 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[72])))
	if cY != cZ {
		goto T
	}
	c1 = m.Env.PyDict_SetItem(m, b, bf, o)
	a = m.M
	bg = c1
U:
	bh = 0
	if bh <= bg {
		goto V
	}
	f = o
	g = z
	i = b
	h = bh
	goto b
T:
	c2 = m.Env.PyObject_SetItem(m, b, bf, o)
	a = m.M
	bg = c2
	goto U
V:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bk = 8
	bl = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[59])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[37])))
	s = Fn3034(m, c3, c4, b)
	a = m.M
	if s == 0 {
		C = bk
		D = b
		goto e
	}
	c5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bm = 0
	bn = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[59])))
	c8 = m.Env.PyDict_SetItem(m, c6, c7, s)
	a = m.M
	if c8 < bm {
		f = s
		g = bk
		i = b
		h = bm
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto d
	}
	bs = 0
	bt = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[34])))
	da = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[73])))
	db = m.Env.PyDict_SetItem(m, c9, da, v)
	a = m.M
	if !(bs <= db) {
		bw = bs
		bx = 1
		by = v
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
z:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto c
	}
	dh = m.G1
	di = m.G3
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+67392)
	a = m.M
	goto c
B:
	bK = 0
	goto C
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, an, cd, P, Q, ao, R, ce, cf, ap, cg, aq, ch, ar, S int32
	var ci, C, cj, ck, cl, D, as, at, T, au, cm, av, cn, aw, f, co int32
	var ax, c, cp, ay, cq, E, cr, cs, ct, F, az, aA, aB, cu, k, cv int32
	var cw, cx, cy, aC, aD, aE, aF, cz, cA, cB, cC, aG, aH, aI, aJ, aK int32
	var cD, cE, cF, cG, aL, aM, cH, G, cI, aN, cJ, cK, o, aO, cL, U int32
	var cM, w, aP, aQ, cN, cO, cP, aR, cQ, aS, cR, cS, n, aT, aU, cT int32
	var V, cU, x, aV, aW, cV, cW, cX, aX, t, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ba, bb, bc, bd, be, v, cY, W, p int32
	var cZ, bf, X, bg, Y, bh, c0, q, g, h, Z, bi, aa, c1, r, bj int32
	var c2, c3, H, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, c4, e, c5, s, c6, l, c7, c8, c9, y, ab, ac int32
	var bB, bC, ad, ae, bD, af, da, ag, bE, db, bF, ah, bG, ai, aj, bH int32
	var bI, ak, bJ, dc, j, I, dd, de, bK, J, bL, bM, bN, df, bO, dg int32
	var bP, K, bQ, bR, bS, bT, dh, bU, di, bV, dj, dk, bW, L, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, z, A, b5, b6, al, am, i, b7, d, N int32
	var b8, b9, O, ca, cb, B int32
	var dl int64
	_, _ = cl, ct
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	an = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	dl = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 14254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 124857
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+124398, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aB = m.G1
	Fn3445(m, aB+14220, 655, aB+4445)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
z:
	if k != 0 {
		goto T
	}
	i = 657
a:
	b7 = m.G1
	Fn3445(m, b7+14220, i, b7+4445)
	a = m.M
	d = 0
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		B = d
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		B = d
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		B = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = d
	goto e
U:
	cu = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	k = cu
	goto z
j:
	co = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[76])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if ay == 0 {
		goto U
	}
	cq = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	k = cq
	goto z
x:
	if l2 != 1 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	cm = m.G18
	av = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < av {
		goto W
	}
	cn = m.G18
	*(*int32)(unsafe.Add(a, uint32(cn))) = av + 1
W:
	aw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	f = aw
	goto j
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
y:
	R = 0
	ce = m.G1
	cf = Fn3571(m, l3, l1+l2<<2, b+56, R, b+72, l2, P, ce+14254, R)
	a = m.M
	if cf < R {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		S = ap
		goto X
	}
	cg = m.G18
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aq {
		goto Y
	}
	ch = m.G18
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq + 1
Y:
	ar = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	S = ar
X:
	if l2 != 0 {
		f = S
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci != 0 {
		f = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 14254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 124857
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, C+124398, b+32)
	a = m.M
	goto g
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto y
T:
	cv = m.G18
	if k == cv {
		goto A
	}
	cw = m.G17
	if k == cw {
		goto A
	}
	cx = m.G5
	if k != cx {
		goto aa
	}
A:
	cy = m.G18
	aD = base.B2i32(k == cy)
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aD == 0 {
		goto C
	}
	cz = m.G18
	if f == cz {
		goto D
	}
	cA = m.G17
	if f == cA {
		goto D
	}
	cB = m.G5
	if f != cB {
		goto ac
	}
D:
	cC = m.G18
	aH = base.B2i32(f == cC)
ad:
	if aH != 0 {
		goto C
	}
	aI = m.G18
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		d = aI
		goto b
	}
	aK = m.G18
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	d = aK
	goto b
k:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	i = am
	goto a
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		i = A
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		i = A
		goto a
	}
	al = z
	am = A
	goto k
aa:
	aC = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto ab
	}
	z = k
	A = 657
	goto l
C:
	cD = m.G18
	if f == cD {
		goto E
	}
	cE = m.G17
	if f == cE {
		goto E
	}
	cF = m.G5
	if f != cF {
		goto ae
	}
E:
	cG = m.G18
	aM = base.B2i32(f == cG)
af:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aM == 0 {
		goto ag
	}
	cI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[77])))
	if G == 0 {
		goto ah
	}
	cJ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	o = cJ
ai:
	if o != 0 {
		goto aj
	}
	i = 661
	goto a
ac:
	aG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto ad
	}
	i = 658
	goto a
ae:
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto af
	}
	i = 660
	goto a
F:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(v)+92))
	W = cY
ak:
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	if p == 0 {
		goto al
	}
	cZ = m.G5
	if p != cZ {
		goto am
	}
al:
	bf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bf != 0 {
		W = bf
		goto ak
	}
	X = 0
	q = X
	g = X
	h = X
an:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		aa = Z
		goto ao
	}
	bi = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	aa = bi
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	c1 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[78])))
	if r == 0 {
		goto ap
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 1
aq:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[79])))
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), r)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if H == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if h == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bw = m.G18
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		d = bw
		goto b
	}
	by = m.G18
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	d = by
	goto b
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if o != u {
		goto F
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		d = bc
		goto b
	}
	be = m.G17
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	d = be
	goto b
ag:
	cQ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[80])))
	if G == 0 {
		goto ar
	}
	cR = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	n = cR
as:
	aT = 664
	if n == 0 {
		i = aT
		goto a
	}
	aU = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[81])))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[82])))
	cU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cT, V, cU)
	a = m.M
	if x == 0 {
		goto at
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		t = x
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	t = x
L:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto M
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if n != t {
		goto F
	}
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		d = a2
		goto b
	}
	a4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	d = a4
	goto b
ah:
	cK = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	o = cK
	goto ai
aj:
	aO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[81])))
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[82])))
	cM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cL, U, cM)
	a = m.M
	if w == 0 {
		goto au
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		u = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
	u = w
	goto p
au:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto O
	}
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aQ, cO)
	a = m.M
	if cP != 0 {
		goto av
	}
	z = o
	A = 661
	goto l
O:
	aR = Fn3464(m, U)
	a = m.M
	if aR != 0 {
		u = aR
		goto p
	}
	z = o
	A = 661
	goto l
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ar:
	cS = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	n = cS
	goto as
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		i = aT
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 664
	if a6 != 0 {
		i = a7
		goto a
	}
	al = n
	am = a7
	goto k
at:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto aw
	}
	cV = m.G22
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aW, cW)
	a = m.M
	if cX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aX = Fn3464(m, V)
	a = m.M
	if aX == 0 {
		goto P
	}
	t = aX
	goto L
am:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
ax:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bh + 1
ay:
	c0 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	g = c0
	h = Y
	goto an
f:
	bA = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bA != 0 {
		goto az
	}
	e = 0
aA:
	c5 = m.G42
	s = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = m.G9
	if e == s {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(c6)))
	if e == l {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto Q
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if c9&64 == 0 {
		goto Q
	}
	if s == 0 {
		goto aB
	}
	y = 1
	if e == s {
		j = y
		goto c
	}
	if e == l {
		j = y
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ab != 0 {
		goto aC
	}
	ac = e
aD:
	if ac == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if bB != s {
		ac = bB
		goto aD
	}
	j = y
c:
	I = j
r:
	bK = I
aF:
	if bK == 0 {
		goto aG
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(v)+88))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = bL
	if J == bL {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	df = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bO {
		goto aH
	}
	dg = m.G17
	*(*int32)(unsafe.Add(a, uint32(dg))) = bO + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = q
	if K == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	dh = m.G17
	if g == 0 {
		d = dh
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	di = m.G17
	if 1073741823 < bU {
		d = di
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	dj = m.G17
	if bV != 0 {
		d = dj
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dk = m.G17
	d = dk
	goto b
ap:
	if 1073741823 < aa {
		goto f
	}
	bz = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	e = c4
	goto aA
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = q
	if L == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	b1 = 667
	if g == 0 {
		i = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		i = b1
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 667
	if b3 == 0 {
		al = g
		am = b4
		goto k
	}
	i = b4
	goto a
Q:
	dd = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dd != 0 {
		goto q
	}
	de = m.Env.PyErr_GivenExceptionMatches(m, e, l)
	a = m.M
	bK = de
	goto aF
aB:
	bF = 1
	if e == l {
		j = bF
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ah == 0 {
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if 1 <= bG {
		goto aJ
	}
	I = 0
	goto r
aE:
	da = m.G24
	if s == da {
		j = y
		goto c
	}
	ag = e
aK:
	if ag == 0 {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bE != l {
		ag = bE
		goto aK
	}
	j = y
	goto c
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if !(1 <= bC) {
		I = 0
		goto r
	}
	ad = ab + 16
	ae = bC + -1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = base.B2i32(bD == s) | base.B2i32(bD == l)
	if af != 0 {
		j = af
		goto c
	}
	if ae != 0 {
		ad = ad + 4
		ae = ae + -1
		goto aM
	}
	j = af
	goto c
aL:
	db = m.G24
	I = base.B2i32(l == db)
	goto r
aI:
	ak = e
aN:
	if ak == 0 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+128))
	if bJ != l {
		ak = bJ
		goto aN
	}
	j = bF
	goto c
aJ:
	ai = ah + 16
	aj = bG + -1
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	bI = base.B2i32(bH == l)
	if bH == l {
		j = bI
		goto c
	}
	if aj != 0 {
		ai = ai + 4
		aj = aj + -1
		goto aP
	}
	j = bI
	goto c
aO:
	dc = m.G24
	j = base.B2i32(l == dc)
	goto c
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, aa, ab, aB, ac, cm, cn, aC, co, aD, cp, aE, l int32
	var cq, I, cr, cs, ct, J, aF, aG, ad, aH, cu, aI, cv, aJ, cw, K int32
	var cx, cy, cz, L, aK, aL, aM, aN, N, O, ae, cA, cB, aO, d, y int32
	var z, A, aP, cC, af, cD, B, aQ, aR, cE, cF, cG, aS, s, cH, ag int32
	var t, cI, aT, ah, aU, ai, aV, cJ, P, e, f, aW, cK, aj, cL, C int32
	var aX, aY, cM, cN, cO, aZ, h, ak, a0, al, cP, u, a1, cQ, cR, p int32
	var a2, a3, a4, a5, cS, a6, cT, a7, cU, cV, x, a8, a9, cW, cX, D int32
	var E, ba, bb, am, an, bc, bd, Q, q, R, v, be, F, bf, bg, bh int32
	var bi, bj, bk, bl, S, bm, bn, bo, bp, bq, br, ao, bs, r, bt, bu int32
	var bv, bw, bx, cY, c, cZ, w, c0, j, c1, c2, c3, G, ap, aq, by int32
	var bz, ar, as, bA, at, c4, au, bB, c5, bC, av, bD, aw, ax, bE, bF int32
	var ay, bG, c6, i, T, c7, c8, bH, U, bI, bJ, bK, c9, bL, da, bM int32
	var V, bN, bO, bP, bQ, db, bR, dc, bS, dd, de, bT, W, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, n, df, b2, dg, b3, dh, di, k, X, b4, b5 int32
	var dj, dk, b6, b7, az, b8, b9, ca, cb, cc, cd, ce, o, cf, g, Y int32
	var cg, ch, Z, ci, cj, H int32
	var dl int64
	_, _ = ct, cz
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	dl = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 39516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 124857
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+124398, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aM = m.G1
	Fn3445(m, aM+39503, 873, aM+4445)
	a = m.M
	H = 0
g:
	m.G0 = b + 80
	return H
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		H = g
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		H = g
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = g
	goto g
c:
	cf = m.G1
	Fn3445(m, cf+39503, o, cf+4445)
	a = m.M
	g = 0
	goto b
e:
	if y == 0 {
		goto O
	}
	aP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81])))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[83])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, af, cD)
	a = m.M
	if B == 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		n = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ + 1
	n = B
z:
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[84])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if b3 == 0 {
		goto Q
	}
	dh = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	k = dh
R:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	b4 = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	b6 = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto l
	}
	az = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		b9 = az
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8
U:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if b6 != 0 {
		g = b6
		goto b
	}
	o = 878
	goto c
B:
	aN = m.G18
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = b + 60
	ae = base.B2i32(l == aN)
	if l == aN {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cA = m.G17
	if l == cA {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cB = m.G5
	if l == cB {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aO {
		d = N
		y = aO
		z = l
		A = O
		goto e
	}
	o = 877
	goto c
x:
	if l2 != 1 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cu = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto W
	}
	cv = m.G18
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
W:
	aJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = cw
	y = 1
	z = aJ
	A = b + 60
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
y:
	ac = 0
	cm = m.G1
	cn = Fn3571(m, l3, l1+l2<<2, b+56, ac, b+72, l2, aa, cm+39516, ac)
	a = m.M
	if cn < ac {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		l = aC
		goto X
	}
	co = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aD {
		goto Y
	}
	cp = m.G18
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD + 1
Y:
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	l = aE
X:
	if l2 != 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 39516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 124857
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+124398, b+32)
	a = m.M
	goto i
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto y
C:
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	o = cd
	goto c
O:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ag = cH
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if t == 0 {
		goto ab
	}
	cI = m.G5
	if t != cI {
		goto ac
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aT != 0 {
		ag = aT
		goto aa
	}
	ah = 0
	P = ah
	e = ah
	f = ah
ad:
	aW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	aj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cK, aj, cL)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		h = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	h = C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		al = ak
		goto af
	}
	a0 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	al = a0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	cP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[78])))
	if u == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
ah:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[87])))
	p = m.Env.PyObject_VectorcallMethod(m, cR, b+56, int32(-2147483647), u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if p != 0 {
		goto ai
	}
	r = 0
h:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if r == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if bx != 0 {
		goto aj
	}
	c = 0
ak:
	cZ = m.G42
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = m.G9
	if c == w {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c == j {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto H
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c3&64 == 0 {
		goto H
	}
	if w == 0 {
		goto al
	}
	G = 1
	if c == w {
		i = G
		goto a
	}
	if c == j {
		i = G
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap != 0 {
		goto am
	}
	aq = c
an:
	if aq == 0 {
		goto ao
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if by != w {
		aq = by
		goto an
	}
	i = G
a:
	T = i
n:
	bH = T
ap:
	if bH == 0 {
		goto aq
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bI
	if U == bI {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	c9 = m.G17
	bL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bL {
		goto ar
	}
	da = m.G17
	*(*int32)(unsafe.Add(a, uint32(da))) = bL + 1
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	if V == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto p
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	db = m.G17
	if e == 0 {
		g = db
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = m.G17
	if 1073741823 < bR {
		g = dc
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	dd = m.G17
	if bS != 0 {
		g = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	de = m.G17
	g = de
	goto b
P:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aR, cF)
	a = m.M
	if cG != 0 {
		goto as
	}
	o = 878
	goto c
I:
	aS = Fn3464(m, af)
	a = m.M
	if aS != 0 {
		n = aS
		goto z
	}
	o = 878
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
at:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	cJ = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = cJ
	f = ai
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto av
	}
	cM = m.G22
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aY, cN)
	a = m.M
	if cO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn3464(m, aj)
	a = m.M
	if aZ == 0 {
		goto d
	}
	h = aZ
	goto D
ag:
	ao = 0
	if 1073741823 < al {
		r = ao
		goto h
	}
	bs = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		r = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = ao
	goto h
ai:
	cS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[88])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a7 == 0 {
		goto aw
	}
	cU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	x = cU
ax:
	if x == 0 {
		r = p
		goto h
	}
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
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G12
	if cW == cX {
		goto ay
	}
	Q = -2147483647
	q = 0
	R = A
	v = h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	be = 0
	F = Fn3456(m, v, R, Q, be)
	a = m.M
	if q == be {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if F == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	if S == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = F
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		g = F
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = F
	goto b
aw:
	cV = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	x = cV
	goto ax
ay:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
aA:
	am = 2
	an = b + 56
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Q = am
	q = E
	R = an
	v = D
	goto r
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = cY
	goto ak
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	if W == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bY = 880
	if e == 0 {
		o = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		o = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 880
	if b0 == 0 {
		cd = b1
		ce = e
		goto C
	}
	o = b1
	goto c
H:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if c7 != 0 {
		goto m
	}
	c8 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	bH = c8
	goto ap
al:
	bC = 1
	if c == j {
		i = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if av == 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= bD {
		goto aC
	}
	T = 0
	goto n
ao:
	c4 = m.G24
	if w == c4 {
		i = G
		goto a
	}
	au = c
aD:
	if au == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bB != j {
		au = bB
		goto aD
	}
	i = G
	goto a
am:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if !(1 <= bz) {
		T = 0
		goto n
	}
	ar = ap + 16
	as = bz + -1
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = base.B2i32(bA == w) | base.B2i32(bA == j)
	if at != 0 {
		i = at
		goto a
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aF
	}
	i = at
	goto a
aE:
	c5 = m.G24
	T = base.B2i32(j == c5)
	goto n
aB:
	ay = c
aG:
	if ay == 0 {
		goto aH
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bG != j {
		ay = bG
		goto aG
	}
	i = bC
	goto a
aC:
	aw = av + 16
	ax = bD + -1
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(bE == j)
	if bE == j {
		i = bF
		goto a
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto aI
	}
	i = bF
	goto a
aH:
	c6 = m.G24
	i = base.B2i32(j == c6)
	goto a
Q:
	di = m.Env.PyObject_GetAttr(m, n, b2)
	a = m.M
	k = di
	goto R
S:
	if !(X <= 1073741823) {
		o = 878
		goto c
	}
	cb = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	cc = 878
	if cb != 0 {
		o = cc
		goto c
	}
	cd = cc
	ce = n
	goto C
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, aa, ab, aB, ac, cm, cn, aC, co, aD, cp, aE, l int32
	var cq, I, cr, cs, ct, J, aF, aG, ad, aH, cu, aI, cv, aJ, cw, K int32
	var cx, cy, cz, L, aK, aL, aM, aN, N, O, ae, cA, cB, aO, d, y int32
	var z, A, aP, cC, af, cD, B, aQ, aR, cE, cF, cG, aS, s, cH, ag int32
	var t, cI, aT, ah, aU, ai, aV, cJ, P, e, f, aW, cK, aj, cL, C int32
	var aX, aY, cM, cN, cO, aZ, h, ak, a0, al, cP, u, a1, cQ, cR, p int32
	var a2, a3, a4, a5, cS, a6, cT, a7, cU, cV, x, a8, a9, cW, cX, D int32
	var E, ba, bb, am, an, bc, bd, Q, q, R, v, be, F, bf, bg, bh int32
	var bi, bj, bk, bl, S, bm, bn, bo, bp, bq, br, ao, bs, r, bt, bu int32
	var bv, bw, bx, cY, c, cZ, w, c0, j, c1, c2, c3, G, ap, aq, by int32
	var bz, ar, as, bA, at, c4, au, bB, c5, bC, av, bD, aw, ax, bE, bF int32
	var ay, bG, c6, i, T, c7, c8, bH, U, bI, bJ, bK, c9, bL, da, bM int32
	var V, bN, bO, bP, bQ, db, bR, dc, bS, dd, de, bT, W, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, n, df, b2, dg, b3, dh, di, k, X, b4, b5 int32
	var dj, dk, b6, b7, az, b8, b9, ca, cb, cc, cd, ce, o, cf, g, Y int32
	var cg, ch, Z, ci, cj, H int32
	var dl int64
	_, _ = ct, cz
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	dl = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 65267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 124857
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+124398, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aM = m.G1
	Fn3445(m, aM+65254, 884, aM+4445)
	a = m.M
	H = 0
g:
	m.G0 = b + 80
	return H
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		H = g
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		H = g
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = g
	goto g
c:
	cf = m.G1
	Fn3445(m, cf+65254, o, cf+4445)
	a = m.M
	g = 0
	goto b
e:
	if y == 0 {
		goto O
	}
	aP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81])))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[83])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, af, cD)
	a = m.M
	if B == 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		n = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ + 1
	n = B
z:
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[84])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if b3 == 0 {
		goto Q
	}
	dh = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	k = dh
R:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	b4 = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	b6 = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto l
	}
	az = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		b9 = az
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8
U:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if b6 != 0 {
		g = b6
		goto b
	}
	o = 890
	goto c
B:
	aN = m.G18
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = b + 60
	ae = base.B2i32(l == aN)
	if l == aN {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cA = m.G17
	if l == cA {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cB = m.G5
	if l == cB {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aO {
		d = N
		y = aO
		z = l
		A = O
		goto e
	}
	o = 889
	goto c
x:
	if l2 != 1 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cu = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto W
	}
	cv = m.G18
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
W:
	aJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = cw
	y = 1
	z = aJ
	A = b + 60
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
y:
	ac = 0
	cm = m.G1
	cn = Fn3571(m, l3, l1+l2<<2, b+56, ac, b+72, l2, aa, cm+65267, ac)
	a = m.M
	if cn < ac {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		l = aC
		goto X
	}
	co = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aD {
		goto Y
	}
	cp = m.G18
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD + 1
Y:
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	l = aE
X:
	if l2 != 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 65267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 124857
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+124398, b+32)
	a = m.M
	goto i
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto y
C:
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	o = cd
	goto c
O:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ag = cH
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if t == 0 {
		goto ab
	}
	cI = m.G5
	if t != cI {
		goto ac
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aT != 0 {
		ag = aT
		goto aa
	}
	ah = 0
	P = ah
	e = ah
	f = ah
ad:
	aW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	aj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cK, aj, cL)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		h = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	h = C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		al = ak
		goto af
	}
	a0 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	al = a0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	cP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[78])))
	if u == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
ah:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[87])))
	p = m.Env.PyObject_VectorcallMethod(m, cR, b+56, int32(-2147483647), u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if p != 0 {
		goto ai
	}
	r = 0
h:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if r == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if bx != 0 {
		goto aj
	}
	c = 0
ak:
	cZ = m.G42
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = m.G9
	if c == w {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c == j {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto H
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c3&64 == 0 {
		goto H
	}
	if w == 0 {
		goto al
	}
	G = 1
	if c == w {
		i = G
		goto a
	}
	if c == j {
		i = G
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap != 0 {
		goto am
	}
	aq = c
an:
	if aq == 0 {
		goto ao
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if by != w {
		aq = by
		goto an
	}
	i = G
a:
	T = i
n:
	bH = T
ap:
	if bH == 0 {
		goto aq
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bI
	if U == bI {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	c9 = m.G17
	bL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bL {
		goto ar
	}
	da = m.G17
	*(*int32)(unsafe.Add(a, uint32(da))) = bL + 1
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	if V == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto p
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	db = m.G17
	if e == 0 {
		g = db
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = m.G17
	if 1073741823 < bR {
		g = dc
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	dd = m.G17
	if bS != 0 {
		g = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	de = m.G17
	g = de
	goto b
P:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aR, cF)
	a = m.M
	if cG != 0 {
		goto as
	}
	o = 890
	goto c
I:
	aS = Fn3464(m, af)
	a = m.M
	if aS != 0 {
		n = aS
		goto z
	}
	o = 890
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
at:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	cJ = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = cJ
	f = ai
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto av
	}
	cM = m.G22
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aY, cN)
	a = m.M
	if cO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn3464(m, aj)
	a = m.M
	if aZ == 0 {
		goto d
	}
	h = aZ
	goto D
ag:
	ao = 0
	if 1073741823 < al {
		r = ao
		goto h
	}
	bs = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		r = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = ao
	goto h
ai:
	cS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[88])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a7 == 0 {
		goto aw
	}
	cU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	x = cU
ax:
	if x == 0 {
		r = p
		goto h
	}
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
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G12
	if cW == cX {
		goto ay
	}
	Q = -2147483647
	q = 0
	R = A
	v = h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	be = 0
	F = Fn3456(m, v, R, Q, be)
	a = m.M
	if q == be {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if F == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	if S == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = F
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		g = F
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = F
	goto b
aw:
	cV = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	x = cV
	goto ax
ay:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
aA:
	am = 2
	an = b + 56
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Q = am
	q = E
	R = an
	v = D
	goto r
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = cY
	goto ak
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	if W == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bY = 892
	if e == 0 {
		o = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		o = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 892
	if b0 == 0 {
		cd = b1
		ce = e
		goto C
	}
	o = b1
	goto c
H:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if c7 != 0 {
		goto m
	}
	c8 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	bH = c8
	goto ap
al:
	bC = 1
	if c == j {
		i = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if av == 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= bD {
		goto aC
	}
	T = 0
	goto n
ao:
	c4 = m.G24
	if w == c4 {
		i = G
		goto a
	}
	au = c
aD:
	if au == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bB != j {
		au = bB
		goto aD
	}
	i = G
	goto a
am:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if !(1 <= bz) {
		T = 0
		goto n
	}
	ar = ap + 16
	as = bz + -1
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = base.B2i32(bA == w) | base.B2i32(bA == j)
	if at != 0 {
		i = at
		goto a
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aF
	}
	i = at
	goto a
aE:
	c5 = m.G24
	T = base.B2i32(j == c5)
	goto n
aB:
	ay = c
aG:
	if ay == 0 {
		goto aH
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bG != j {
		ay = bG
		goto aG
	}
	i = bC
	goto a
aC:
	aw = av + 16
	ax = bD + -1
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(bE == j)
	if bE == j {
		i = bF
		goto a
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto aI
	}
	i = bF
	goto a
aH:
	c6 = m.G24
	i = base.B2i32(j == c6)
	goto a
Q:
	di = m.Env.PyObject_GetAttr(m, n, b2)
	a = m.M
	k = di
	goto R
S:
	if !(X <= 1073741823) {
		o = 890
		goto c
	}
	cb = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	cc = 890
	if cb != 0 {
		o = cc
		goto c
	}
	cd = cc
	ce = n
	goto C
}
func Fn3738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, b, am, b2, U, V, an, W, ao, X, b3, b4, ap, b5, aq, b6 int32
	var ar, Y, b7, z, b8, b9, ca, A, as, at, B, au, Z, aa, av, cb int32
	var aw, cc, ax, h, cd, ay, u, ce, ab, k, cf, az, ac, p, cg, aA int32
	var aB, aC, ch, ci, cj, C, aD, aE, aF, aG, ad, aH, ck, l, c, d int32
	var aI, aJ, cl, ae, cm, v, aK, aL, cn, co, cp, aM, g, cq, aN, cr int32
	var aO, cs, ct, e, aP, aQ, cu, cv, q, r, aR, aS, af, ag, aT, aU int32
	var i, n, D, E, aV, w, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, x, F, a9, ba, f, bb, G, bc, bd, be, bf, bg, H int32
	var bh, bi, bj, bk, cw, I, o, j, cx, bl, cy, cz, cA, cB, cC, ah int32
	var bm, bn, ai, cD, bo, aj, bp, cE, cF, ak, bq, cG, cH, cI, cJ, br int32
	var bs, cK, cL, cM, cN, al, s, bt, J, bu, bv, bw, bx, by, bz, K int32
	var bA, bB, L, bC, bD, N, bE, bF, bG, O, bH, bI, P, bJ, bK, Q int32
	var bL, bM, bN, R, bO, bP, bQ, bR, bS, bT, bU, bV, bW, t, S, bX int32
	var bY, T, bZ, b0, y int32
	var cO int64
	_, _, _ = ca, cg, cj
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	cO = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	if l3 == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52364
	cg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aA = p + 6718
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto V
	}
	aB = 2
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto X
	}
	aC = p + 27538
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+124398, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aF = m.G1
	Fn3445(m, aF+52351, 1239, aF+4445)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
G:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[81])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[83])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ae, cm)
	a = m.M
	if v == aI {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		g = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	g = v
H:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[93])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto aa
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	e = cs
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if e == 0 {
		f = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto I
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G12
	if cu == cv {
		goto ac
	}
	i = 0
	n = e
	D = b + 60
	E = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aV = 0
	w = Fn3456(m, n, D, E, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if i == aV {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto J
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if w == a0 {
		goto ad
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	if c == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 == 0 {
		goto L
	}
b:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		t = bU
		goto M
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	t = bW
M:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		y = t
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		y = t
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		y = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	y = t
	goto e
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
af:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
ag:
	ck = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = ad
	d = ck
	goto G
f:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ab = ce
ah:
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	if k == 0 {
		goto ai
	}
	cf = m.G5
	if k != cf {
		goto ae
	}
ai:
	az = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if az != 0 {
		ab = az
		goto ah
	}
	ac = 0
	l = ac
	c = ac
	d = ac
	goto G
D:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto N
	case 1:
		goto aj
	default:
		goto S
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
E:
	X = 0
	b3 = m.G1
	b4 = Fn3571(m, l3, l1+l2<<2, b+56, X, b+72, l2, U, b3+52364, X)
	a = m.M
	if b4 < X {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		Y = ap
		goto ak
	}
	b5 = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aq {
		goto al
	}
	b6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq + 1
al:
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	Y = ar
ak:
	if l2 != 0 {
		h = Y
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b7 != 0 {
		h = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 52364
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, z+124398, b+32)
	a = m.M
	goto h
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto E
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto F
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if Z != 0 {
		h = Z
		goto f
	}
	cb = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aw {
		goto ap
	}
	cc = m.G17
	*(*int32)(unsafe.Add(a, uint32(cc))) = aw + 1
ap:
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	h = ax
	goto f
aj:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	Z = B
	goto N
T:
	aA = p + 7192
	goto U
V:
	aB = 1
	goto W
X:
	aC = p + 124857
	goto Y
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
a:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if f == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+88))
	cw = m.G54
	I = 1245
	if bk == bj {
		s = I
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cw)))
	if o == j {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if bl&67108864 == 0 {
		goto ar
	}
	cy = Fn3462(m, o, j)
	a = m.M
	ak = cy
O:
	if ak == 0 {
		s = I
		goto c
	}
r:
	bq = m.G1
	Fn3445(m, bq+52351, 1245, bq+4445)
	a = m.M
	Fn3446(m, u, b+92, b+84, b+88)
	a = m.M
	cG = m.G18
	if h == cG {
		goto P
	}
	cH = m.G17
	if h == cH {
		goto P
	}
	cI = m.G5
	if h != cI {
		goto as
	}
P:
	cJ = m.G18
	bs = base.B2i32(h == cJ)
at:
	if bs != 0 {
		goto au
	}
	cK = m.Env.PyThreadState_Get(m)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3484(m, cK, cL, cM, cN)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	s = 1248
c:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = l
	if J == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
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
	if d == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto v
	}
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto w
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bG = m.G1
	Fn3445(m, bG+52351, s, bG+4445)
	a = m.M
	t = 0
	goto M
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto Q
	}
	cn = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aL, co)
	a = m.M
	if cp != 0 {
		goto av
	}
	f = 0
	goto a
Q:
	aM = Fn3464(m, ae)
	a = m.M
	if aM != 0 {
		g = aM
		goto H
	}
	f = 0
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aa:
	ct = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	e = ct
	goto ab
ac:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
aw:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	af = 2
	ag = b + 56
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		i = q
		n = r
		D = ag
		E = af
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		i = q
		n = r
		D = ag
		E = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = q
	n = r
	D = ag
	E = af
	goto j
ad:
	x = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == x {
		f = x
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		f = x
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = x
	goto a
au:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(u)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = l
	if R == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto b
	}
	goto L
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+84))
	if -1 < cA {
		goto g
	}
	if -1 < bl {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cB&1073741824 == 0 {
		goto g
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if cC&64 == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ah == 0 {
		goto ay
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bm < 1 {
		s = I
		goto c
	}
	bn = bm
	ai = ah + 16
az:
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cD == j {
		goto r
	}
	bo = bn + -1
	if bo == 0 {
		s = I
		goto c
	}
	bn = bo
	ai = ai + 4
	goto az
g:
	cF = m.Env.PyErr_GivenExceptionMatches(m, o, j)
	a = m.M
	ak = cF
	goto O
ay:
	aj = o
aA:
	if aj == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if bp != j {
		aj = bp
		goto aA
	}
	goto r
aB:
	cE = m.G24
	ak = base.B2i32(j == cE)
	goto O
as:
	br = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= br {
		bs = br
		goto at
	}
	s = 1247
	goto c
}
func Fn4222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, ai, bJ, D, aj, O, ak, P, al, bK, bL, Q, am, R, an int32
	var E, bM, bN, bO, bP, bQ, ao, S, T, ap, bR, aq, ar, U, r, s int32
	var bS, bT, bU, bV, as, bW, at, k, d, bX, au, bY, bZ, g, b0, b1 int32
	var b2, b3, av, aw, ax, ay, az, b4, aA, b5, aB, b6, b7, h, aC, aD int32
	var b8, b9, c, aE, V, aF, aG, aH, ca, aI, aJ, cb, cc, cd, ce, aK int32
	var aL, aM, l, aN, cf, cg, n, aO, aP, aQ, W, aR, aS, ch, ci, cj int32
	var aT, aU, aV, X, ck, cl, aW, cm, aX, cn, co, cp, cq, aY, aZ, a0 int32
	var j, a1, a2, a3, cr, cs, p, a4, a5, a6, a7, a8, ct, cu, cv, a9 int32
	var ba, bb, bc, bd, be, t, bf, bg, bh, v, cw, cx, o, cy, cz, Y int32
	var Z, bi, bj, bk, bl, aa, w, bm, bn, cA, cB, x, bo, bp, ab, bq int32
	var br, e, f, bs, bt, F, ac, ad, ae, af, ag, cC, cD, cE, cF, cG int32
	var u, q, y, bu, bv, bw, ah, cH, G, H, z, bx, A, by, i, I int32
	var bz, bA, J, bB, bC, B, K, cI, cJ, cK, L, bD, bE, N, bF, bG int32
	var bH, C int32
	var cL int64
	var cM float64
	_, _, _ = bO, cG, cK
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ai = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	cL = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto n
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 45582
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 27538
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, E+124398, b+16)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bH = m.G1
	Fn4106(m, bH+45565, 267, bH+3479)
	a = m.M
	C = 0
g:
	m.G0 = b + 96
	return C
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 45582
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 27538
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, K+124398, b+48)
	a = m.M
	goto e
J:
	B = r + 2
	goto c
K:
	B = r + 3
	goto c
h:
	bW = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[96])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if au == 0 {
		goto L
	}
	bY = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	g = bY
M:
	if g != 0 {
		goto N
	}
	A = 268
i:
	by = m.G1
	Fn4106(m, by+45565, A, by+3479)
	a = m.M
	i = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		C = i
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		C = i
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		C = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = i
	goto g
p:
	ao = (2 - l2) & 3
	if ao == 0 {
		U = l2
		goto O
	}
	S = l2
	T = b + 88 + l2<<2
	ap = ao
P:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if bR == 0 {
		B = S
		goto c
	}
	aq = S + 1
	ar = ap + -1
	if ar != 0 {
		S = aq
		T = T + 4
		ap = ar
		goto P
	}
	U = aq
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = U
	s = b + 88 + U<<2
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS == 0 {
		B = r
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bT != 0 {
		goto R
	}
	B = r + 1
	goto c
G:
	bP = m.G1
	bQ = Fn4198(m, l3, aj, b+72, b+88, l2, D, bP+45582)
	a = m.M
	if bQ < 0 {
		goto e
	}
	goto p
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	goto h
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	bK = m.G1
	bL = Fn4198(m, l3, aj, b+72, b+88, l2, D, bK+45582)
	a = m.M
	if bL < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	goto o
R:
	bU = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bU == 0 {
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bV == 0 {
		goto K
	}
	as = r + 4
	if as != 2 {
		r = as
		s = s + 16
		goto Q
	}
	goto h
L:
	bZ = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	g = bZ
	goto M
N:
	b0 = m.G18
	if g == b0 {
		goto q
	}
	b1 = m.G17
	if g == b1 {
		goto q
	}
	b2 = m.G5
	if g != b2 {
		goto W
	}
q:
	b3 = m.G18
	ax = base.B2i32(g == b3)
X:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if ax == 0 {
		goto Y
	}
	b4 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[96])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aB == 0 {
		goto Z
	}
	b6 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	h = b6
aa:
	aC = 269
	if h == 0 {
		A = aC
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	c = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto l
	}
	V = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		aG = V
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF
ac:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if c == 0 {
		A = aC
		goto i
	}
	ca = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[98])))
	if c == aI {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G26
	if aJ != cb {
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = cc & 1
s:
	if X == 0 {
		goto t
	}
ad:
	ck = m.Env.PyObject_Size(m, k)
	a = m.M
	switch ck + 1 {
	case 0:
		e = c
		f = 270
		goto a
	case 1:
		goto t
	default:
	}
	cl = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[96])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aX == 0 {
		goto af
	}
	cn = m.G5
	co = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, cn)
	a = m.M
	aY = co
ag:
	if 0 <= aY {
		goto ah
	}
	e = c
	f = 271
a:
	bs = m.G1
	Fn4106(m, bs+45565, f, bs+3479)
	a = m.M
	ah = e
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	G = ah
	H = cH
	z = 0
u:
	if 1073741823 < H {
		i = z
		goto b
	}
	bx = H + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		i = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = z
	goto b
d:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bw = m.G1
	Fn4106(m, bw+45565, y, bw+3479)
	a = m.M
	if u != 0 {
		ah = u
		goto ai
	}
	i = 0
	goto b
W:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if av <= aw {
		ax = aw
		goto X
	}
	u = av
	q = g
	y = 268
	goto d
m:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = m.G1
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+9060, b)
	a = m.M
	u = ad
	q = ae
	y = af
	goto d
w:
	ad = j
	ae = p
	af = 273
	ag = a6
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	G = F
	H = ac
	z = F
	goto u
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt <= 1073741823 {
		goto ak
	}
	i = c
	goto b
t:
	bd = 275
	be = m.Env.PyObject_Size(m, k)
	a = m.M
	if be == -1 {
		e = c
		f = bd
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if t == 0 {
		e = c
		f = bd
		goto a
	}
	bf = Fn4223(m, c, t)
	a = m.M
	if 0 <= bf {
		goto al
	}
	u = c
	q = t
	y = 275
	goto d
Y:
	aL = 280
	aM = m.Env.PyObject_Size(m, k)
	a = m.M
	if aM == -1 {
		A = aL
		goto i
	}
	l = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if l == 0 {
		A = aL
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	n = m.Env.PyObject_VectorcallMethod(m, cg, b+72, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if n != 0 {
		goto an
	}
	e = l
	f = 281
	goto a
Z:
	b7 = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	h = b7
	goto aa
ae:
	cd = m.G10
	if aJ == cd {
		cM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		X = base.F64_eq(cM, float64(0))
		goto s
	}
	ce = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	aK = Fn4208(m, ce)
	a = m.M
	if 0 <= aK {
		X = aK
		goto s
	}
	e = c
	f = 270
	goto a
an:
	aQ = 281
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if aR == 0 {
		ad = l
		ae = n
		af = aQ
		ag = W
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS == 0 {
		ad = l
		ae = n
		af = aQ
		ag = W
		goto m
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[100])))
	cj = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, k, ci, n)
	a = m.M
	if !(0 <= cj) {
		u = l
		q = n
		y = 281
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(aV <= 1073741823) {
		i = l
		goto b
	}
	F = l
	ac = aV + 1
	goto x
af:
	cp = m.G5
	cq = m.Env.PyObject_SetAttr(m, d, aW, cp)
	a = m.M
	aY = cq
	goto ag
ah:
	aZ = 272
	a0 = m.Env.PyObject_Size(m, k)
	a = m.M
	if a0 == -1 {
		e = c
		f = aZ
		goto a
	}
	j = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if j == 0 {
		e = c
		f = aZ
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	p = m.Env.PyObject_VectorcallMethod(m, cs, b+72, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if p == 0 {
		e = j
		f = 273
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	if a7 == 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if a8 == 0 {
		goto w
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[100])))
	cv = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, k, cu, p)
	a = m.M
	if !(0 <= cv) {
		u = j
		q = p
		y = 273
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		i = j
		goto b
	}
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	G = j
	H = bc
	z = j
	goto u
al:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if bf == 0 {
		goto aj
	}
	v = 276
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[101])))
	o = Fn4103(m, cx)
	a = m.M
	if o == 0 {
		e = c
		f = v
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cz = m.G12
	if cy == cz {
		goto ap
	}
	aa = 0
	w = o
	bm = b + 76
	bn = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	x = Fn4115(m, w, bm, bn)
	a = m.M
	Fn4091(m, aa)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if x == 0 {
		e = c
		f = v
		goto a
	}
	ab = 0
	Fn4154(m, x, ab, ab, ab)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		e = c
		f = v
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		e = c
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c
	f = v
	goto a
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bj {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bj + 1
as:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	aa = Z
	w = Y
	bm = b + 72
	bn = 2
	goto aq
ak:
	F = c
	ac = bt + 1
	goto x
}
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, aj, bS, C, ak, Q, al, R, am, bT, bU, S, an, T, ao int32
	var D, bV, bW, bX, bY, bZ, ap, U, V, aq, b0, ar, as, W, q, r int32
	var b1, b2, b3, b4, at, b5, au, e, c, b6, av, b7, b8, h, aw, b9 int32
	var ca, ax, E, ay, cb, cc, cd, ce, az, aA, cf, cg, F, aB, aC, aD int32
	var aE, aF, ch, ci, G, aG, aH, aI, aJ, aK, aL, aM, aN, aO, H, cj int32
	var aP, ck, j, aQ, cl, cm, I, aR, aS, aT, aU, aV, aW, aX, cn, X int32
	var co, u, aY, aZ, cp, cq, cr, a0, f, cs, a1, ct, a2, cu, cv, g int32
	var a3, a4, a5, cw, a6, cx, cy, Y, cz, cA, a7, cB, a8, cC, cD, cE int32
	var cF, J, i, cG, Z, a9, cH, cI, ba, cJ, k, bb, cK, cL, K, bc int32
	var bd, be, bf, bg, bh, bi, bj, aa, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, v, ab, ac, ad, bv, bw, ae, af, ag, ah, bx, w, x int32
	var y, z, by, bz, l, n, o, bA, bB, bC, bD, bE, bF, d, bG, ai int32
	var bH, s, t, bI, bJ, p, L, bK, bL, A, N, cM, cN, cO, O, bM int32
	var bN, P, bO, bP, bQ, B int32
	var cP int64
	_, _ = bX, cO
	bR = m.G0
	b = bR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto o
	}
	ak = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 23033
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27538
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, D+124398, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bQ = m.G1
	Fn4106(m, bQ+23017, 874, bQ+3479)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 23033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27538
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+124398, b+32)
	a = m.M
	goto d
P:
	A = q + 2
	goto b
Q:
	A = q + 3
	goto b
g:
	b5 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[105])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if av == 0 {
		goto R
	}
	b7 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	h = b7
S:
	aw = 875
	if h == 0 {
		d = aw
		goto a
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[106])))
	ax = Fn4223(m, h, ca)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax < 0 {
		goto T
	}
	if 1073741823 < E {
		goto q
	}
	ay = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ax == 0 {
		goto U
	}
	cb = m.G18
	if e == cb {
		goto r
	}
	cc = m.G17
	if e == cc {
		goto r
	}
	cd = m.G5
	if e != cd {
		goto V
	}
r:
	ce = m.G18
	aO = base.B2i32(e == ce)
W:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO != 0 {
		goto X
	}
	if 1073741823 < H {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
Y:
	cj = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	j = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[108])))
	if j == 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
aa:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[109])))
	I = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483645), j)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if I != 0 {
		goto ab
	}
	d = 877
a:
	bG = m.G1
	Fn4106(m, bG+23017, d, bG+3479)
	a = m.M
	ai = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == ai {
		p = ai
		goto j
	}
	s = ai
	t = bH
k:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		p = s
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		p = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = s
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = p
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		B = p
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		B = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = p
	goto f
u:
	ap = (2 - l2) & 3
	if ap == 0 {
		W = l2
		goto ac
	}
	U = l2
	V = b + 56 + l2<<2
	aq = ap
ad:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b0 == 0 {
		A = U
		goto b
	}
	ar = U + 1
	as = aq + -1
	if as != 0 {
		U = ar
		V = V + 4
		aq = as
		goto ad
	}
	W = ar
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = W
	r = b + 56 + W<<2
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b1 == 0 {
		A = q
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b2 != 0 {
		goto af
	}
	A = q + 1
	goto b
M:
	bY = m.G1
	bZ = Fn4198(m, l3, ak, b+64, b+56, l2, C, bY+23033)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto u
o:
	if l2 != 2 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto g
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bT = m.G1
	bU = Fn4198(m, l3, ak, b+64, b+56, l2, C, bT+23033)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto p
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b3 == 0 {
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b4 == 0 {
		goto Q
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto ae
	}
	goto g
R:
	b8 = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	h = b8
	goto S
v:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	d = bF
	goto a
h:
	if n == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		d = o
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		d = o
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		d = o
		goto a
	}
	bE = l
	bF = o
	goto v
m:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		l = w
		n = y
		o = z
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		l = w
		n = y
		o = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = w
	n = y
	o = z
	goto h
w:
	bx = 0
	w = bx
	x = c
	y = bx
	z = 879
	goto m
x:
	if af == 0 {
		l = ae
		n = ag
		o = ah
		goto h
	}
	w = ae
	x = af
	y = ag
	z = ah
	goto m
n:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	ae = 0
	af = ab
	ag = ac
	ah = ad
	goto x
Z:
	bu = 0
	v = c
	ab = bu
	ac = bu
	ad = 877
	goto n
z:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	s = bt
	t = c
	goto k
T:
	if 1073741823 < E {
		d = aw
		goto a
	}
	aM = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	aN = 875
	if aM == 0 {
		bE = h
		bF = aN
		goto v
	}
	d = aN
	goto a
U:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if F != 0 {
		goto al
	}
	d = 882
	goto a
V:
	az = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= az {
		aO = az
		goto W
	}
	d = 876
	goto a
al:
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if G == 0 {
		d = 883
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL < 1073741824 {
		bs = aL
		goto z
	}
	s = aK
	t = c
	goto k
c:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741824 <= br {
		s = bq
		t = c
		goto k
	}
	bs = br
	goto z
E:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto c
X:
	if 1073741823 < H {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
an:
	aX = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[112])))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[113])))
	co = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cn, X, co)
	a = m.M
	if u == 0 {
		goto ao
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		f = u
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
	f = u
F:
	cs = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[114])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a2 == 0 {
		goto ap
	}
	cu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	g = cu
aq:
	if g != 0 {
		goto ar
	}
	v = f
	ab = c
	ac = 0
	ad = 879
	goto n
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW == 0 {
		bp = I
		goto E
	}
	goto c
ao:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto as
	}
	cp = m.G22
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aZ, cq)
	a = m.M
	if cr == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a0 = Fn4119(m, X)
	a = m.M
	if a0 == 0 {
		goto w
	}
	f = a0
	goto F
ap:
	cv = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	g = cv
	goto aq
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a5 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	a6 = b + 68
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[116])))
	cy = m.G27
	Y = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cx != Y {
		goto at
	}
	a7 = 24
au:
	cB = m.G27
	a8 = *(*int32)(unsafe.Add(a, uint32(cB+a7)))
	if a8 == 0 {
		goto H
	}
	cC = m.G27
	cD = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, cC, a6, -2147483646, 0)
	a = m.M
	J = cD
av:
	if J != 0 {
		goto aw
	}
	w = 0
	x = c
	y = g
	z = 880
	goto m
H:
	cE = m.G27
	cF = m.Env.PyObject_VectorcallDict(m, cE, a6, int32(-2147483646), int32(0))
	a = m.M
	J = cF
	goto av
at:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if cz&8 == 0 {
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	a7 = cA
	goto au
aw:
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		v = J
		ab = c
		ac = g
		ad = 880
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	cG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[115])))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		ba = Z
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[115])))
	ba = cI
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cJ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[108])))
	if k == 0 {
		bk = i
		bl = c
		bm = g
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
az:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[109])))
	K = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483645), k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if K != 0 {
		goto aA
	}
	aa = 0
	bk = aa
	bl = aa
	bm = aa
ay:
	ae = bk
	af = bl
	ag = bm
	ah = 879
	goto x
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto c
	}
	bp = K
	goto E
}
func Fn5995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ay, bK, F, az, aa, aA, ab, aB, bL, bM, ac, aC, ad, aD int32
	var G, bN, bO, bP, bQ, bR, aE, ae, af, aF, bS, aG, aH, ag, s, t int32
	var bT, bU, bV, bW, aI, H, I, aJ, bX, bY, bZ, c, aK, b0, j, ah int32
	var b1, b2, b3, aL, aM, v, ai, b4, b5, e, k, aN, b6, b7, b8, aj int32
	var b9, aO, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, w, aP int32
	var f, l, ak, cm, aQ, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, x, cz, J, g, cA, aR, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, K, al, am, an, aS, aT, cM, aU, cN, aV, cO, cP, d, ao int32
	var L, cQ, y, cR, cS, ap, cT, cU, cV, h, aW, aX, aY, cW, cX, cY int32
	var cZ, c0, aq, aZ, a0, a1, c1, z, a2, a3, a4, c2, c3, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, i, N, c4, c5, c6, c7, bd, O, c8, c9, da int32
	var be, ar, as, at, bf, A, bg, bh, bi, bj, bk, bl, db, dc, au, av int32
	var bm, bn, bo, bp, aw, bq, br, B, C, bs, bt, bu, bv, u, bw, bx int32
	var n, o, P, Q, R, S, T, U, V, by, ax, bz, p, q, bA, bB int32
	var r, W, bC, bD, D, X, dd, de, df, Y, bE, bF, Z, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _, _ = bP, bZ, b8, df
	bJ = m.G0
	b = bJ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ay = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	dg = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 53303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27538
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+124398, b+32)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	bI = m.G1
	Fn5680(m, bI+53239, 700, bI+3791)
	a = m.M
	E = 0
f:
	m.G0 = b + 144
	return E
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 53303
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 27538
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, X+124398, b+64)
	a = m.M
	goto d
J:
	D = s + 2
	goto b
K:
	D = s + 3
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto L
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 44910
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aJ+62460, b)
	a = m.M
	n = 0
	o = 701
a:
	P = 0
	Q = n
	R = P
	S = P
	T = P
	U = o
	V = P
m:
	Fn5630(m, R)
	a = m.M
	Fn5630(m, V)
	a = m.M
	Fn5630(m, Q)
	a = m.M
	Fn5630(m, T)
	a = m.M
	Fn5630(m, S)
	a = m.M
	by = m.G1
	Fn5680(m, by+53239, U, by+3791)
	a = m.M
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == ax {
		r = ax
		goto n
	}
	p = ax
	q = bz
h:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		r = p
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		r = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		E = r
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		E = r
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		E = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = r
	goto f
s:
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto M
	}
	ae = l2
	af = b + 96 + l2<<2
	aF = aE
N:
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if bS == 0 {
		D = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto N
	}
	ag = aG
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ag
	t = b + 96 + ag<<2
O:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if bT == 0 {
		D = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bU != 0 {
		goto P
	}
	D = s + 1
	goto b
G:
	bQ = m.G1
	bR = Fn5882(m, l3, az, b+112, b+96, l2, F, bQ+53303)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto s
q:
	if l2 != 2 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bL = m.G1
	bM = Fn5882(m, l3, az, b+112, b+96, l2, F, bL+53303)
	a = m.M
	if bM < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto r
P:
	bV = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bV == 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bW == 0 {
		goto K
	}
	aI = s + 4
	if aI != 2 {
		s = aI
		t = t + 16
		goto O
	}
	goto g
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		j = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = b0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if b1 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if b3&268435456 != 0 {
		goto i
	}
	v = 702
	ai = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[119])))
	e = Fn5661(m, b5)
	a = m.M
	if e != 0 {
		goto W
	}
	aW = 0
	aX = ai
	aY = v
X:
	a8 = aW
	a9 = aX
	ba = 0
	bb = aY
Y:
	bc = 0
	Q = a8
	R = a9
	S = bc
	T = ba
	U = bb
	V = bc
	goto m
o:
	N = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	O = 7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = 25
	as = 31
	at = 2
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = Fn5891(m, b+112, O, c8+c9+da+81, be<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(be)>>(uint(at)%32))&O|(bd<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bd)>>(uint(at)%32))&O)|(bf<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bf)>>(uint(at)%32))&O))
	a = m.M
	if A != 0 {
		goto Z
	}
	Q = f
	R = ai
	S = i
	T = g
	U = 703
	V = e
	goto m
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if z == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a4 {
		p = c
		q = c
		goto h
	}
	a7 = a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
	p = c
	q = c
	goto h
ac:
	c1 = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(c1 != 0)
	goto c
ad:
	cW = m.G18
	if h == cW {
		goto v
	}
	cX = m.G17
	if h == cX {
		goto v
	}
	cY = m.G5
	if h != cY {
		goto ae
	}
v:
	cZ = m.G18
	aq = base.B2i32(h == cZ)
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a1 = 0
	if a1 <= aq {
		z = aq
		goto c
	}
	a8 = 0
	a9 = d
	ba = a1
	bb = ao
	goto Y
i:
	cM = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[124])))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aV == 0 {
		goto ag
	}
	cO = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ah, aU)
	a = m.M
	d = cO
ah:
	ao = 705
	L = 0
	if d == L {
		n = L
		o = ao
		goto a
	}
	cQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[125])))
	cR = m.G5
	if y != cR {
		goto ai
	}
	cS = m.G5
	if d != cS {
		goto j
	}
	z = 1
	goto c
V:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
W:
	k = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if k != 0 {
		goto aj
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 44910
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aN+62460, b+16)
	a = m.M
ak:
	aP = 0
	al = aP
	am = aP
	an = 703
x:
	Q = al
	R = ai
	S = 0
	T = am
	U = an
	V = e
	goto m
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G27
	if ak != cm {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ <= 1073741823 {
		goto am
	}
	J = l
	g = l
an:
	cA = m.G27
	if J != cA {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		i = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	i = c
	goto o
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = m.G27
	if aj != b9 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
	ca = *(*int32)(unsafe.Add(a, uint32(H)+16))
	w = ca
p:
	if w != 0 {
		f = w
		goto y
	}
	goto ak
ap:
	cb = m.G26
	if aj == cb {
		cc = m.G26
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ce
		goto p
	}
	cf = m.G10
	if aj == cf {
		cg = m.G10
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ci
		goto p
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[126])))
	cl = m.Env.PyObject_Format(m, k, ck)
	a = m.M
	w = cl
	goto p
k:
	if x != 0 {
		goto aq
	}
	al = f
	am = 0
	an = 703
	goto x
al:
	co = m.G26
	if ak != co {
		goto ar
	}
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	x = cr
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = cn
	goto k
ar:
	cs = m.G10
	if ak == cs {
		ct = m.G10
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		x = cv
		goto k
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[126])))
	cy = m.Env.PyObject_Format(m, l, cx)
	a = m.M
	x = cy
	goto k
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = cz
	g = x
	goto an
ao:
	cB = m.G26
	if J != cB {
		goto as
	}
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = cE
z:
	if K != 0 {
		i = K
		goto o
	}
	al = f
	am = g
	an = 703
	goto x
as:
	cF = m.G10
	if J == cF {
		cG = m.G10
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = cI
		goto z
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[126])))
	cL = m.Env.PyObject_Format(m, c, cK)
	a = m.M
	K = cL
	goto z
ag:
	cP = m.Env.PyObject_GetAttr(m, ah, aU)
	a = m.M
	d = cP
	goto ah
j:
	h = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if h != 0 {
		goto ad
	}
	aW = L
	aX = d
	aY = ao
	goto X
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G10
	if ap == cT {
		goto j
	}
	cU = m.G26
	if ap != cU {
		goto at
	}
	if d != y {
		goto j
	}
	z = 1
	goto c
at:
	cV = m.G27
	if ap != cV {
		goto j
	}
	if d != y {
		goto ac
	}
	z = 1
	goto c
ae:
	c0 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aq = c0
	goto af
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G27
	if c2 != c3 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a5 {
		p = c
		q = c
		goto h
	}
	a7 = a5
	goto ab
au:
	a6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if a6 != 0 {
		p = a6
		q = c
		goto h
	}
	n = L
	o = 707
	goto a
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G12
	if db == dc {
		goto av
	}
	aw = 0
	bq = b + 108
	br = -2147483647
	B = e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	C = Fn5667(m, B, bq, br)
	a = m.M
	Fn5630(m, aw)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if C != 0 {
		goto ax
	}
	n = 0
	o = v
	goto a
av:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aw = av
	bq = b + 104
	br = 2
	B = au
	goto aw
ax:
	u = 0
	Fn5715(m, C, u, u, u)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		n = u
		o = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		n = u
		o = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = u
	o = v
	goto a
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bN, b, aj, B, ak, O, al, P, am, Q, an, bO, bP, R, ao int32
	var S, ap, T, aq, C, bQ, bR, bS, bT, bU, ar, as, U, V, bV, W int32
	var X, j, k, bW, bX, bY, bZ, at, b0, c, D, s, b1, b2, b3, au int32
	var av, b4, aw, b5, ax, b6, b7, l, t, b8, b9, ay, az, aA, ca, Y int32
	var cb, u, aB, aC, cc, cd, ce, aD, e, cf, aE, cg, aF, ch, ci, n int32
	var cj, ck, Z, aa, aG, aH, aI, aJ, v, aK, o, aL, g, aM, aN, aO int32
	var aP, aQ, aR, cl, cm, cn, co, aS, aT, aU, aV, aW, aX, aY, cp, aZ int32
	var cq, a0, cr, cs, ab, ct, a1, cu, a2, cv, cw, p, w, cx, cy, a3 int32
	var a4, a5, cz, ac, cA, x, a6, a7, cB, cC, cD, a8, f, cE, a9, cF int32
	var ba, cG, cH, q, cI, cJ, ad, ae, bb, bc, bd, be, y, bf, r, bg int32
	var h, bh, bi, bj, bk, bl, bm, cK, cL, cM, cN, bn, bo, bp, bq, br int32
	var bs, bt, cO, bu, cP, bv, cQ, cR, af, E, F, bw, bx, ag, ah, d int32
	var by, bz, i, G, bA, bB, H, bC, bD, I, bE, bF, z, J, cS, cT int32
	var cU, K, bG, bH, L, bI, bJ, N, bK, bL, bM, A int32
	var cV, cW int64
	_, _ = bS, cU
	ai = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aj = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == ai {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto p
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 60951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27538
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, C+124398, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bM = m.G1
	Fn7156(m, bM+60921, 27, bM+3439)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 60951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27538
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, J+124398, b+32)
	a = m.M
	goto c
N:
	z = k + 2
	goto b
O:
	z = k + 3
	goto b
P:
	z = l2 + V
	goto b
f:
	b0 = m.G18
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b0 == s {
		goto s
	}
	b1 = m.G17
	if s == b1 {
		goto s
	}
	b2 = m.G5
	if s != b2 {
		goto Q
	}
s:
	b3 = m.G18
	av = base.B2i32(s == b3)
R:
	if av == 0 {
		goto j
	}
	b4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[129])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ax == 0 {
		goto S
	}
	b6 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = b6
T:
	t = 42
	if l == 0 {
		d = t
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if b9&268435456 == 0 {
		goto u
	}
	aA = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[130])))
	Y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[131])))
	cb = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ca, Y, cb)
	a = m.M
	if u == 0 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		e = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	e = u
v:
	cf = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[129])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aF == 0 {
		goto V
	}
	ch = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	n = ch
W:
	if n == 0 {
		goto X
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G12
	if cj == ck {
		goto Y
	}
	v = e
	aK = b + 68
	o = 0
	aL = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = Fn7155(m, v, aK, aL)
	a = m.M
	if o == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if g == 0 {
		d = t
		goto a
	}
	cl = m.G18
	if g == cl {
		goto y
	}
	cm = m.G17
	if g == cm {
		goto y
	}
	cn = m.G5
	if g != cn {
		goto aa
	}
y:
	co = m.G18
	aW = base.B2i32(g == co)
ab:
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
	if aW == 0 {
		goto u
	}
	cp = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a0 == 0 {
		goto ac
	}
	cr = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	ab = cr
ad:
	if ab != 0 {
		i = ab
		goto g
	}
	d = 43
a:
	by = m.G1
	Fn7156(m, by+60921, d, by+3439)
	a = m.M
	i = 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		A = i
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		A = i
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		A = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = i
	goto e
A:
	ar = 3
	as = l2 & ar
	if as == ar {
		X = l2
		goto ae
	}
	U = b + 80 + l2<<2
	V = 0
af:
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if bV == 0 {
		goto P
	}
	W = V + 1
	if as^W != 3 {
		U = U + 4
		V = W
		goto af
	}
	X = l2 + W
ae:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + X<<2
	k = X
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if bW == 0 {
		z = k
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bX != 0 {
		goto ah
	}
	z = k + 1
	goto b
K:
	bT = m.G1
	bU = Fn7196(m, l3, ak, b+64, b+80, l2, B, bT+60951)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto A
p:
	if l2 != 3 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	goto f
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bO = m.G1
	bP = Fn7196(m, l3, ak, b+64, b+80, l2, B, bO+60951)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto A
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto q
L:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto r
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bY == 0 {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bZ == 0 {
		goto O
	}
	at = k + 4
	if at != 3 {
		j = j + 16
		k = at
		goto ag
	}
	goto f
j:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		i = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	i = D
	goto g
Q:
	au = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= au {
		av = au
		goto R
	}
	d = 41
	goto a
S:
	b7 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = b7
	goto T
n:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = ah
	goto a
B:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		d = F
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		d = F
		goto a
	}
	ag = E
	ah = F
	goto n
u:
	ct = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[132])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a2 == 0 {
		goto ao
	}
	cv = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	p = cv
ap:
	w = 44
	if p == 0 {
		d = w
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if cy&268435456 == 0 {
		goto j
	}
	a5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[131])))
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ac, cA)
	a = m.M
	if x == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		f = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	f = x
D:
	cE = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[132])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if ba == 0 {
		goto ar
	}
	cG = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	q = cG
as:
	if q == 0 {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = m.G12
	if cI == cJ {
		goto au
	}
	y = f
	bf = b + 68
	r = 0
	bg = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	h = Fn7155(m, y, bf, bg)
	a = m.M
	if r == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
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
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if h == 0 {
		d = w
		goto a
	}
	cK = m.G18
	if h == cK {
		goto G
	}
	cL = m.G17
	if h == cL {
		goto G
	}
	cM = m.G5
	if h != cM {
		goto aw
	}
G:
	cN = m.G18
	br = base.B2i32(h == cN)
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if br == 0 {
		goto j
	}
	cO = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[132])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bv == 0 {
		goto ay
	}
	cQ = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	af = cQ
az:
	if af != 0 {
		i = af
		goto g
	}
	d = 45
	goto a
U:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto aA
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aC, cd)
	a = m.M
	if ce == 0 {
		d = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aD = Fn7158(m, Y)
	a = m.M
	if aD == 0 {
		d = t
		goto a
	}
	e = aD
	goto v
V:
	ci = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	n = ci
	goto W
X:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		d = t
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 42
	if aU == 0 {
		ag = e
		ah = aV
		goto n
	}
	d = aV
	goto a
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto I
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	v = Z
	aK = b + 64
	o = aa
	aL = 2
	goto Z
aa:
	aS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aS {
		aW = aS
		goto ab
	}
	E = g
	F = 42
	goto B
ac:
	cs = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	ab = cs
	goto ad
ao:
	cw = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	p = cw
	goto ap
aq:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aD
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a7, cC)
	a = m.M
	if cD == 0 {
		d = w
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a8 = Fn7158(m, ac)
	a = m.M
	if a8 == 0 {
		d = w
		goto a
	}
	f = a8
	goto D
ar:
	cH = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	q = cH
	goto as
at:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		d = w
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	bq = 44
	if bp != 0 {
		d = bq
		goto a
	}
	ag = f
	ah = bq
	goto n
au:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bc {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc + 1
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	y = ad
	bf = b + 64
	r = ae
	bg = 2
	goto av
aw:
	bn = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bn {
		br = bn
		goto ax
	}
	E = h
	F = 44
	goto B
ay:
	cR = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	af = cR
	goto az
}
func Fn7632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, cZ, b, a2, c0, aq, c1, K, a3, a4, c2, c3, c4, ar, as, a5 int32
	var L, a6, a7, a8, a9, ba, bb, bc, h, c5, at, t, c6, bd, au, be int32
	var av, bf, c7, aw, i, j, bg, bh, c8, ax, c9, N, bi, bj, da, db int32
	var dc, ay, o, dd, de, Z, aa, bk, bl, bm, bn, O, bo, z, bp, A int32
	var bq, br, bs, bt, bu, ab, bv, bw, bx, by, bz, bA, ac, bB, bC, ad int32
	var bD, bE, k, az, bF, B, bG, C, bH, c, g, bI, df, aA, dg, P int32
	var bJ, bK, dh, di, dj, bL, d, dk, dl, dm, dn, bM, do, bN, aB, bO int32
	var aC, aD, bP, bQ, aE, bR, dp, Q, bS, aF, aG, bT, dq, bU, aH, D int32
	var dr, ds, dt, ae, aI, bV, aJ, bW, du, bX, aK, bY, dv, bZ, R, aL int32
	var dw, aM, dx, e, dy, dz, dA, dB, b0, dC, b1, aN, b2, aO, aP, b3 int32
	var b4, aQ, b5, dD, S, b6, aR, aS, b7, dE, b8, aT, E, dF, dG, dH int32
	var af, aU, b9, aV, ca, dI, cb, aW, cc, dJ, cd, T, aX, dK, aY, dL int32
	var dM, dN, dO, dP, dQ, ce, cf, ag, cg, ch, dR, dS, ah, ci, cj, ck int32
	var cl, cm, cn, ai, co, dT, aZ, dU, U, cp, cq, dV, dW, dX, cr, f int32
	var F, u, cs, dY, dZ, d0, d1, d2, V, W, ct, cu, a0, cv, cw, v int32
	var p, aj, ak, cx, d3, d4, X, cy, cz, cA, cB, cC, cD, Y, a1, cE int32
	var cF, w, x, G, H, I, cG, al, cH, cI, cJ, cK, cL, cM, q, r int32
	var s, am, cN, cO, l, J, n, an, cP, cQ, ao, cR, cS, cT, cU, cV int32
	var cW, cX, cY, y int32
	_ = dS
	ap = 0
	cZ = m.G0
	b = cZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	a2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[133])))
	aq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if K == ap {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = K
aa:
	a6 = m.Env.PyObject_IsInstance(m, l1, L)
	a = m.M
	if a6 != -1 {
		goto ab
	}
	a7 = 0
	q = a7
	r = 501
	s = a7
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am == 0 {
		l = q
		J = r
		n = s
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		l = q
		J = r
		n = s
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		l = q
		J = r
		n = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	l = q
	J = r
	n = s
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	cX = m.G1
	cY = 0
	Fn7462(m, cX+cY, J, cX+1676)
	a = m.M
	y = cY
a:
	m.G0 = b + 32
	return y
Y:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	c2 = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a4, c3)
	a = m.M
	if c4 != 0 {
		goto ac
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	l = ar
	J = 501
	n = ar
	goto d
E:
	as = Fn7469(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if as != 0 {
		L = as
		goto aa
	}
	a5 = 0
	l = a5
	J = 501
	n = a5
	goto d
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	if a6 == ba {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bb {
		y = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb + 1
	y = l1
	goto a
ad:
	bc = 4
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	at = c5
ae:
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
		goto af
	}
	c6 = m.G5
	if t != c6 {
		goto ag
	}
af:
	bd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bd != 0 {
		at = bd
		goto ae
	}
	au = 0
	aw = au
	i = au
	j = au
ah:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[133])))
	ax = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[134])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ax, c9)
	a = m.M
	if N == bg {
		goto ai
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bi + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	o = N
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	de = m.G12
	if dd == de {
		goto al
	}
	O = o
	bo = -2147483647
	z = 0
	bp = b + bc
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = Fn7459(m, O, bp, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if z == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	if A == 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aw
	if ab == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j != 0 {
		goto ao
	}
	y = A
	goto a
ag:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
ap:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bf + 1
aq:
	c7 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	aw = t
	i = av
	j = c7
	goto ah
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	k = *(*int32)(unsafe.Add(a, uint32(h)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k != 0 {
		goto ar
	}
	bF = 0
	c = bF
	g = bF
v:
	bI = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[133])))
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[135])))
	dg = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, df, aA, dg)
	a = m.M
	if P == 0 {
		goto as
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		d = P
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	d = P
H:
	if c == d {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	if -1 < dl {
		goto w
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dm&64 == 0 {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if -1 < bM {
		goto I
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if do&64 == 0 {
		goto I
	}
	bN = 1
	if c == d {
		Q = bN
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aB == 0 {
		goto at
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 1 <= bO {
		goto au
	}
	bS = 0
av:
	aM = bS
J:
	if aM != 0 {
		goto e
	}
	dx = m.G9
	e = *(*int32)(unsafe.Add(a, uint32(dx)))
	if c == e {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+84))
	if -1 < dz {
		goto x
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dA&64 == 0 {
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dB)+84))
	if -1 < b0 {
		goto K
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dC&64 == 0 {
		goto K
	}
	b1 = 1
	if c == e {
		S = b1
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aN == 0 {
		goto aw
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if 1 <= b2 {
		goto ax
	}
	b6 = 0
ay:
	aY = b6
L:
	if aY != 0 {
		goto e
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = Fn7484(m, c, dM)
	a = m.M
	if dN != 0 {
		goto e
	}
	dO = m.G42
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = Fn7484(m, c, dP)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	Fn7485(m, h, c, k, g)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if dQ != 0 {
		goto h
	}
	w = 504
	x = ag
c:
	G = 0
	H = w
	I = x
N:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aw
	if al == 0 {
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	if cI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		q = G
		r = H
		s = I
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		q = G
		r = H
		s = I
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		q = G
		r = H
		s = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = G
	r = H
	s = I
	goto m
ai:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bj, db)
	a = m.M
	if dc == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	ay = Fn7469(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ay == 0 {
		goto b
	}
	o = ay
	goto ak
al:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto O
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	O = aa
	bo = 2
	z = Z
	bp = b
	goto am
an:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto b
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(bz <= 1073741823) {
		y = A
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		y = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = A
	goto a
ar:
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
aC:
	C = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if C == 0 {
		c = B
		g = 0
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		c = B
		g = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bH + 1
	c = B
	g = C
	goto v
P:
	w = 505
	x = 0
	goto c
as:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aD
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bK, di)
	a = m.M
	if dj == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bL = Fn7469(m, aA)
	a = m.M
	if bL == 0 {
		goto P
	}
	d = bL
	goto H
h:
	ai = m.G1
	co = 0
	Fn7462(m, ai+co, 504, ai+1676)
	a = m.M
	Fn7560(m, h, b+24, b+20, b+28)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[136])))
	dU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aZ, dU)
	a = m.M
	if U == co {
		goto aE
	}
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cp {
		f = U
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cp + 1
	f = U
Q:
	F = 506
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto aF
	}
	G = f
	H = F
	I = 0
	goto N
e:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if k == 0 {
		goto S
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dR == g {
		goto S
	}
	dS = m.Env.PyException_SetTraceback(m, k, g)
	a = m.M
S:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = k
	if ah == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if c == 0 {
		goto B
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto B
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if g == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
w:
	dw = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aM = dw
	goto J
I:
	if bM&67108864 == 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aF {
		goto aG
	}
	aL = 0
T:
	aM = aL
	goto J
f:
	bS = Q
	goto av
at:
	aE = c
aH:
	if aE == 0 {
		goto aI
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bR != d {
		aE = bR
		goto aH
	}
	Q = bN
	goto f
au:
	aC = aB + 16
	aD = bO + -1
aJ:
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = base.B2i32(bP == d)
	if bP == d {
		Q = bQ
		goto f
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD + -1
		goto aJ
	}
	Q = bQ
	goto f
aI:
	dp = m.G24
	Q = base.B2i32(d == dp)
	goto f
aG:
	aG = d + 16
	bT = aF
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c == dq {
		goto aL
	}
	bU = bT + -1
	if bU != 0 {
		aG = aG + 4
		bT = bU
		goto aK
	}
	aH = 0
aM:
	D = *(*int32)(unsafe.Add(a, uint32(d+16+aH<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+84))
	if -1 < ds {
		goto i
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if dt&64 == 0 {
		goto i
	}
	ae = 1
	if c == D {
		R = ae
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aI == 0 {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bV < 1 {
		goto i
	}
	aJ = aI + 16
	bW = bV
aO:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if du == D {
		R = ae
		goto j
	}
	bX = bW + -1
	if bX == 0 {
		goto i
	}
	aJ = aJ + 4
	bW = bX
	goto aO
aL:
	aL = 1
	goto T
j:
	aL = R
	goto T
aP:
	R = 0
	goto j
i:
	bZ = aH + 1
	if bZ != aF {
		aH = bZ
		goto aM
	}
	goto aP
aN:
	aK = c
aQ:
	if aK == 0 {
		goto aR
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bY != D {
		aK = bY
		goto aQ
	}
	R = ae
	goto j
aR:
	dv = m.G24
	if D == dv {
		R = ae
		goto j
	}
	goto i
x:
	dK = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	aY = dK
	goto L
K:
	if b0&67108864 == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aR {
		goto aS
	}
	aX = 0
U:
	aY = aX
	goto L
g:
	b6 = S
	goto ay
aw:
	aQ = c
aT:
	if aQ == 0 {
		goto aU
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if b5 != e {
		aQ = b5
		goto aT
	}
	S = b1
	goto g
ax:
	aO = aN + 16
	aP = b2 + -1
aV:
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b4 = base.B2i32(b3 == e)
	if b3 == e {
		S = b4
		goto g
	}
	if aP != 0 {
		aO = aO + 4
		aP = aP + -1
		goto aV
	}
	S = b4
	goto g
aU:
	dD = m.G24
	S = base.B2i32(e == dD)
	goto g
aS:
	aS = e + 16
	b7 = aR
aW:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if c == dE {
		goto aX
	}
	b8 = b7 + -1
	if b8 != 0 {
		aS = aS + 4
		b7 = b8
		goto aW
	}
	aT = 0
aY:
	E = *(*int32)(unsafe.Add(a, uint32(e+16+aT<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if -1 < dG {
		goto k
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if dH&64 == 0 {
		goto k
	}
	af = 1
	if c == E {
		T = af
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aU == 0 {
		goto aZ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if b9 < 1 {
		goto k
	}
	aV = aU + 16
	ca = b9
a0:
	dI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if dI == E {
		T = af
		goto l
	}
	cb = ca + -1
	if cb == 0 {
		goto k
	}
	aV = aV + 4
	ca = cb
	goto a0
aX:
	aX = 1
	goto U
l:
	aX = T
	goto U
a1:
	T = 0
	goto l
k:
	cd = aT + 1
	if cd != aR {
		aT = cd
		goto aY
	}
	goto a1
aZ:
	aW = c
a2:
	if aW == 0 {
		goto a3
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if cc != E {
		aW = cc
		goto a2
	}
	T = af
	goto l
a3:
	dJ = m.G24
	if E == dJ {
		T = af
		goto l
	}
	goto k
V:
	w = 506
	x = 0
	goto c
aE:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a4
	}
	dV = m.G22
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, cq, dW)
	a = m.M
	if dX == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cr = Fn7469(m, aZ)
	a = m.M
	if cr == 0 {
		goto V
	}
	f = cr
	goto Q
aF:
	cs = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[137])))
	d0 = m.Env.PyDict_SetItem(m, u, dZ, l1)
	a = m.M
	if d0 < cs {
		G = f
		H = F
		I = u
		goto N
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G12
	if d1 == d2 {
		goto a5
	}
	v = f
	p = cs
	aj = b | bc
	ak = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	cx = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d4
	X = Fn7459(m, v, aj, ak)
	a = m.M
	if p == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	Y = 0
	if X == Y {
		w = F
		x = Y
		goto c
	}
	a1 = 0
	Fn7495(m, X, a1, a1, a1)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		w = F
		x = Y
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		w = F
		x = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	w = F
	x = Y
	goto c
a5:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ct + 1
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cu + 1
a7:
	a0 = 4
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		v = V
		p = W
		aj = b
		ak = a0
		goto C
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		v = V
		p = W
		aj = b
		ak = a0
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = V
	p = W
	aj = b
	ak = a0
	goto C
}
func Fn8029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, af, bN, G, ag, O, ah, P, ai, bO, bP, Q, aj, R, ak int32
	var H, bQ, bR, bS, bT, bU, al, S, T, am, bV, an, ao, U, q, r int32
	var bW, bX, bY, bZ, ap, c, aq, f, b0, ar, as, b1, V, b2, w, at int32
	var au, b3, b4, b5, av, b6, aw, b7, W, b8, x, ax, ay, b9, ca, cb int32
	var az, cc, X, cd, y, aA, aB, ce, cf, cg, aC, k, aD, aE, aF, ch int32
	var aG, ci, aH, cj, ck, j, cl, aI, cm, aJ, cn, co, aK, aL, aM, cp int32
	var aN, cq, aO, cr, cs, z, aP, ct, cu, s, cv, cw, A, aQ, aR, Y int32
	var aS, aT, aU, aV, h, cx, cy, Z, aa, aW, aX, aY, aZ, a0, B, t int32
	var a1, l, a2, a3, a4, a5, cz, a6, cA, a7, cB, cC, a8, a9, ba, i int32
	var cD, cE, ab, ac, bb, bc, bd, be, bf, C, u, bg, n, bh, bi, bj int32
	var bk, cF, bl, cG, bm, cH, cI, bn, o, p, bo, bp, bq, br, bs, bt int32
	var ad, ae, g, cJ, bu, cK, bv, cL, cM, bw, bx, by, bz, d, e, bA int32
	var v, D, bB, bC, I, bD, bE, J, bF, bG, E, K, cN, cO, cP, L int32
	var bH, bI, N, bJ, bK, bL, F int32
	var cQ int64
	_, _ = bS, cP
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cQ = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto n
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27538
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, H+124398, b)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bL = m.G1
	Fn7895(m, bL+90183, 83, bL+2740)
	a = m.M
	F = 0
g:
	m.G0 = b + 80
	return F
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27538
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, K+124398, b+32)
	a = m.M
	goto e
J:
	E = q + 2
	goto c
K:
	E = q + 3
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
L:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if ar&100663296 == 0 {
		goto M
	}
	as = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[142])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[143])))
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b1, V, b2)
	a = m.M
	if w == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		i = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	i = w
p:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G12
	if cD == cE {
		goto O
	}
	bf = b + 60
	C = i
	u = 0
	bg = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	n = Fn7888(m, C, bf, bg)
	a = m.M
	if u == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if n != 0 {
		goto Q
	}
	d = c
	e = 87
a:
	bA = m.G1
	Fn7895(m, bA+90183, e, bA+2740)
	a = m.M
	v = 0
	D = d
r:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		F = v
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		F = v
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		F = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	F = v
	goto g
t:
	al = (2 - l2) & 3
	if al == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 72 + l2<<2
	am = al
S:
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if bV == 0 {
		E = S
		goto c
	}
	an = S + 1
	ao = am + -1
	if ao != 0 {
		S = an
		T = T + 4
		am = ao
		goto S
	}
	U = an
R:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = U
	r = b + 72 + U<<2
T:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if bW == 0 {
		E = q
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bX != 0 {
		goto U
	}
	E = q + 1
	goto c
G:
	bT = m.G1
	bU = Fn8023(m, l3, ag, b+56, b+72, l2, G, bT+93776)
	a = m.M
	if bU < 0 {
		goto e
	}
	goto t
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto h
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bO = m.G1
	bP = Fn8023(m, l3, ag, b+56, b+72, l2, G, bO+93776)
	a = m.M
	if bP < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto o
U:
	bY = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bY == 0 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bZ == 0 {
		goto K
	}
	ap = q + 4
	if ap != 2 {
		q = ap
		r = r + 16
		goto T
	}
	goto h
b:
	cJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[144])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if bv == 0 {
		goto Z
	}
	cL = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, f, bu, g)
	a = m.M
	bw = cL
aa:
	if 0 <= bw {
		goto ab
	}
	d = g
	e = 99
	goto a
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = ae
	goto b
u:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	d = c
	e = bt
	goto a
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		g = c
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br == 0 {
		ad = n
		ae = c
		goto l
	}
	g = c
	goto b
d:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		d = c
		e = p
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp == 0 {
		bs = o
		bt = p
		goto u
	}
	d = c
	e = p
	goto a
M:
	b6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[142])))
	if ar&268435456 == 0 {
		goto ad
	}
	b7 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[145])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aw, W, b8)
	a = m.M
	if x == 0 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		h = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	h = x
v:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = m.G12
	if cx == cy {
		goto af
	}
	a0 = b + 60
	B = h
	t = 0
	a1 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	l = Fn7888(m, B, a0, a1)
	a = m.M
	if t == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if l != 0 {
		goto ah
	}
	d = c
	e = 89
	goto a
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	b3 = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, au, b4)
	a = m.M
	if b5 != 0 {
		goto ai
	}
	d = c
	e = 87
	goto a
x:
	av = Fn7900(m, V)
	a = m.M
	if av != 0 {
		i = av
		goto p
	}
	d = c
	e = 87
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ad:
	cc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[146])))
	cd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aw, X, cd)
	a = m.M
	if y == 0 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
	k = y
y:
	aD = m.Env.PyObject_IsInstance(m, c, k)
	a = m.M
	if aD != -1 {
		goto ak
	}
	o = k
	p = 90
	goto d
ae:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto z
	}
	b9 = m.G22
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, ay, ca)
	a = m.M
	if cb != 0 {
		goto al
	}
	d = c
	e = 89
	goto a
z:
	az = Fn7900(m, W)
	a = m.M
	if az != 0 {
		h = az
		goto v
	}
	d = c
	e = 89
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto A
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aB, cf)
	a = m.M
	if cg != 0 {
		goto am
	}
	d = c
	e = 90
	goto a
A:
	aC = Fn7900(m, X)
	a = m.M
	if aC != 0 {
		k = aC
		goto y
	}
	d = c
	e = 90
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aD == 0 {
		goto an
	}
	ch = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[147])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aH == 0 {
		goto ao
	}
	cj = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	j = cj
ap:
	if j != 0 {
		goto aq
	}
	d = c
	e = 91
	goto a
ar:
	aV = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		g = z
		goto b
	}
	ad = c
	ae = z
	goto l
an:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[148])))
	s = Fn7882(m, cu)
	a = m.M
	if s != 0 {
		goto as
	}
	d = c
	e = 94
	goto a
ao:
	ck = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	j = ck
	goto ap
aq:
	cl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[147])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aJ == 0 {
		goto at
	}
	cn = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, f, aI, j)
	a = m.M
	aK = cn
au:
	if 0 <= aK {
		goto av
	}
	o = j
	p = 91
	goto d
at:
	co = m.Env.PyObject_SetAttr(m, f, aI, j)
	a = m.M
	aK = co
	goto au
av:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[144])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aO == 0 {
		goto aw
	}
	cr = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	z = cr
ax:
	if z != 0 {
		goto ay
	}
	d = c
	e = 92
	goto a
aw:
	cs = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	z = cs
	goto ax
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto ar
	}
	g = z
	goto b
as:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[149])))
	A = Fn7934(m, s, cw)
	a = m.M
	if A == 0 {
		o = s
		p = 94
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	Y = 0
	Fn7933(m, A, Y, Y, Y)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(aS <= 1073741823) {
		d = c
		e = 94
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	aU = 94
	if aT != 0 {
		d = c
		e = aU
		goto a
	}
	bs = A
	bt = aU
	goto u
af:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aW {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
az:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aA:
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
	a0 = b + 56
	B = Z
	t = aa
	a1 = 2
	goto ag
ah:
	cz = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[147])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if a7 == 0 {
		goto aB
	}
	cB = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, f, a6, l)
	a = m.M
	a8 = cB
aC:
	if 0 <= a8 {
		goto aD
	}
	o = l
	p = 89
	goto d
aB:
	cC = m.Env.PyObject_SetAttr(m, f, a6, l)
	a = m.M
	a8 = cC
	goto aC
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		g = c
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba == 0 {
		ad = l
		ae = c
		goto l
	}
	g = c
	goto b
O:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bf = b + 56
	C = ab
	u = ac
	bg = 2
	goto P
Q:
	cF = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[147])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bm == 0 {
		goto aG
	}
	cH = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, f, bl, n)
	a = m.M
	bn = cH
aH:
	if 0 <= bn {
		goto ac
	}
	o = n
	p = 87
	goto d
aG:
	cI = m.Env.PyObject_SetAttr(m, f, bl, n)
	a = m.M
	bn = cI
	goto aH
Z:
	cM = m.Env.PyObject_SetAttr(m, f, bu, g)
	a = m.M
	bw = cM
	goto aa
ab:
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		v = bx
		D = g
		goto r
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	v = bz
	D = g
	goto r
}
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, aA, bO, ak, al, aB, am, aC, bP, bQ, aD, bR, S, aE, an int32
	var bS, T, bT, bU, bV, U, aF, aG, V, aH, ao, ap, aI, bW, W, aJ int32
	var h, X, aq, Y, bX, ar, n, bY, aK, as, t, bZ, aL, aM, aN, b0 int32
	var b1, b2, Z, aO, aP, aQ, aR, at, aS, b3, u, v, w, aT, b4, b5 int32
	var b6, aU, b7, b8, b9, aV, aW, aX, aY, aZ, a0, c, aa, a1, au, E int32
	var ca, x, cb, cc, F, a2, a3, y, a4, a5, o, p, a6, cd, ce, z int32
	var cf, av, cg, a7, i, ch, ci, cj, ck, cl, ab, a8, a9, cm, cn, G int32
	var ba, co, bb, cp, cq, cr, cs, ct, aw, ax, j, bc, bd, A, be, H int32
	var bf, bg, bh, cu, cv, g, bi, q, bj, bk, cw, cx, cy, cz, cA, B int32
	var I, bl, bm, ay, az, bn, bo, ac, r, J, ad, bp, cB, cC, C, bq int32
	var br, bs, bt, ae, af, bu, bv, bw, bx, K, L, N, O, by, bz, d int32
	var e, f, ag, bA, bB, k, P, l, ah, bC, bD, bE, bF, bG, bH, bI int32
	var s, ai, bJ, bK, aj, bL, bM, Q int32
	var cD int64
	var cE, cF, cG, R, D, cH, cI float64
	_, _, _ = bV, bZ, b2
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	cD = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto j
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 58707
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aL = t + 6718
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto Q
	}
	aM = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto S
	}
	aN = t + 27538
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, t+124398, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aQ = m.G1
	Fn7895(m, aQ+58656, 355, aQ+2740)
	a = m.M
	Q = 0
f:
	m.G0 = b + 96
	return Q
x:
	aT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b4 = m.G10
	if aT != b4 {
		goto U
	}
	cE = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = cE
y:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto z
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto z
	}
	aU = 0
	b7 = m.G9
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = Fn8033(m, Y, b8)
	a = m.M
	if b9 != 0 {
		goto V
	}
	o = 369
	p = 0
d:
	Fn8035(m, Y, v, w, u)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		d = aU
		e = o
		f = p
		goto a
	}
	K = a6
	L = aU
	N = o
	O = p
A:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		d = L
		e = N
		f = O
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		d = L
		e = N
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = L
	e = N
	f = O
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		k = d
		P = e
		l = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		k = d
		P = e
		l = f
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	if bB != 0 {
		k = d
		P = e
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = d
	P = e
	l = f
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bI = m.G1
	Fn7895(m, bI+58656, P, bI+2740)
	a = m.M
	s = 0
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		Q = s
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bL {
		Q = s
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM
	if bM != 0 {
		Q = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = s
	goto f
W:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
Y:
	b3 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	u = b3
	v = at
	w = n
	goto x
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ar = bX
Z:
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	if n == 0 {
		goto aa
	}
	bY = m.G5
	if n != bY {
		goto W
	}
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aK != 0 {
		ar = aK
		goto Z
	}
	as = 0
	u = as
	v = as
	w = as
	goto x
u:
	switch l2 + -1 {
	case 0:
		ao = 0
		goto B
	case 1:
		goto ab
	default:
		goto N
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
v:
	bP = m.G1
	bQ = Fn8023(m, l3, l1+l2<<2, b+64, b+56, l2, ak, bP+58707)
	a = m.M
	if bQ < 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD != 0 {
		an = aD
		goto ac
	}
	bR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[152])))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	an = S
ac:
	if l2 != 0 {
		h = an
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS != 0 {
		h = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 58707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 124857
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, T+124398, b+32)
	a = m.M
	goto j
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	goto v
M:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto w
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	if ao != 0 {
		h = ao
		goto h
	}
	bW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[152])))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	h = W
	goto h
ab:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	ao = V
	goto B
O:
	aL = t + 7192
	goto P
Q:
	aM = 1
	goto R
S:
	aN = t + 124857
	goto T
U:
	b5 = m.G26
	if aT == b5 {
		cF = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = cF
		goto y
	}
	cG = Fn8072(m, X)
	a = m.M
	R = cG
	goto y
aj:
	cd = m.G5
	ce = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[153])))
	if c == cd {
		goto C
	}
	cf = m.G5
	if z == cf {
		goto C
	}
	if z == c {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 15 < uint32(av) {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if base.F64_ge(D, base.F64_convert_i32_s(cg*(1-av&3))) != 0 {
		goto c
	}
	j = 0
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if j == 0 {
		goto al
	}
	A = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	if A != 0 {
		goto am
	}
	be = 0
	d = be
	e = 373
	f = be
	goto a
V:
	au = m.G1
	Fn7895(m, au+58656, 369, au+2740)
	a = m.M
	Fn8034(m, Y, b+92, b+88, b+84)
	a = m.M
	E = 371
	ca = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	x = Fn7882(m, ca)
	a = m.M
	if x != 0 {
		goto an
	}
	o = E
	p = 0
	goto d
z:
	if v == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	c = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	aa = 372
	a1 = 0
	if c != 0 {
		goto aj
	}
	d = a1
	e = aa
	f = 0
	goto a
an:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[154])))
	F = Fn7934(m, x, cc)
	a = m.M
	if F == 0 {
		o = E
		p = x
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	y = 0
	Fn7933(m, F, y, y, y)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		o = E
		p = y
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		o = E
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = E
	p = y
	goto d
F:
	ax = 0
	if aw < ax {
		d = ax
		e = aa
		f = ax
		goto a
	}
	j = aw
	goto b
G:
	cs = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	ct = Fn8073(m, cs)
	a = m.M
	aw = ct
	goto F
c:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G10
	if bb != cp {
		goto ao
	}
	cH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cI = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_le(cH, cI) == 0 {
		goto ap
	}
	j = 1
	goto b
i:
	ba = 0
	if ba <= G {
		goto aq
	}
	d = ba
	e = aa
	f = 0
	goto a
C:
	cm = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	cn = Fn8073(m, cm)
	a = m.M
	G = cn
	goto i
ak:
	if uint64(base.I64_reinterpret_f64(D)<<1) < 18437736874454810624 {
		goto ar
	}
	if base.F64_ge(D, float64(0)) != 0 {
		goto c
	}
	j = 0
	goto b
ar:
	a7 = av & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto as
	}
	if 1 < uint32(a7) {
		goto c
	}
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		j = 0
		goto b
	}
at:
	i = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	if i != 0 {
		goto au
	}
	d = a1
	e = aa
	f = 0
	goto a
as:
	if a7 == 0 {
		j = 0
		goto b
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto at
au:
	ch = m.G18
	if i == ch {
		goto H
	}
	ci = m.G17
	if i == ci {
		goto H
	}
	cj = m.G5
	if i != cj {
		goto av
	}
H:
	ck = m.G18
	ab = base.B2i32(i == ck)
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		G = ab
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		G = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = ab
	goto i
av:
	cl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ab = cl
	goto aw
aq:
	if G == 0 {
		j = 0
		goto b
	}
	co = m.G5
	if c == co {
		goto G
	}
	goto c
ap:
	j = 0
	goto b
ao:
	cq = m.G26
	if bb != cq {
		goto G
	}
	cr = Fn8074(m, c, h)
	a = m.M
	aw = cr
	goto F
I:
	k = 0
	P = bw
	l = bx
	goto g
al:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[148])))
	g = Fn7882(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	bi = 375
	if g != 0 {
		goto ax
	}
	d = bh
	e = bi
	f = 0
	goto a
am:
	H = m.Env.PyNumber_TrueDivide(m, A, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H == 0 {
		bw = 373
		bx = 0
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		s = H
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		s = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = H
	goto o
ax:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		bj = 0
		K = g
		L = bj
		N = 378
		O = bj
		goto A
	}
	bk = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[155])))
	cy = m.Env.PyDict_SetItem(m, q, cx, h)
	a = m.M
	if !(bk <= cy) {
		K = g
		L = q
		N = 378
		O = bk
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = m.G12
	if cz == cA {
		goto ay
	}
	ac = -2147483645
	r = g
	J = 0
	ad = b + 64 | 4
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bp = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = Fn7888(m, r, ad, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	Fn7861(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if C == ae {
		d = ae
		e = bi
		f = ae
		goto a
	}
	af = 0
	Fn7933(m, C, af, af, af)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bw = 375
	bx = af
	goto I
ay:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
az:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	ay = 4
	az = b + 64
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ac = ay
	r = B
	J = I
	ad = az
	goto t
}
func Fn8361(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, J, K, b2, L, N, c, O, P, b3, Q, R, d, S, T, b4 int32
	var U, V, e, W, X, b5, Y, Z, f, aa, ab, b6, ac, ad, g, ae int32
	var af, b7, ag, ah, h, ai, aj, b8, ak, al, i, am, an, b9, ao, ap int32
	var j, aq, ar, ca, as, at, k, au, av, cb, aw, ax, l, ay, az, cc int32
	var aA, aB, n, aC, aD, cd, aE, aF, o, aG, aH, ce, aI, aJ, p, aK int32
	var aL, cf, aM, aN, q, aO, aP, cg, aQ, aR, r, aS, aT, ch, aU, aV int32
	var s, aW, aX, ci, aY, aZ, t, a0, a1, cj, a2, a3, u, a4, a5, ck int32
	var a6, a7, v, a8, a9, cl, ba, bb, w, bc, bd, cm, be, bf, x, bg int32
	var bh, cn, bi, bj, y, bk, bl, co, bm, bn, z, bo, bp, cp, bq, br int32
	var A, bs, bt, cq, bu, bv, B, bw, bx, cr, by, bz, C, bA, bB, cs int32
	var bC, bD, D, bE, bF, ct, bG, bH, E, bI, bJ, cu, bK, bL, F, bM int32
	var bN, cv, bO, bP, G, bQ, bR, cw, bS, bT, H, bU, bV, cx, bW, bX int32
	var I, bY, bZ, cy, b0, b1 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		b2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b2))) = K + 1
	}
	if b == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		b3 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b3))) = P + 1
	}
	if c == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		b4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b4))) = T + 1
	}
	if d == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		b5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b5))) = X + 1
	}
	if e == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		b6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b6))) = ab + 1
	}
	if f == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		b7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b7))) = af + 1
	}
	if g == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		b8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b8))) = aj + 1
	}
	if h == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		b9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b9))) = an + 1
	}
	if i == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		ca = m.G5
		*(*int32)(unsafe.Add(a, uint32(ca))) = ar + 1
	}
	if j == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		cb = m.G5
		*(*int32)(unsafe.Add(a, uint32(cb))) = av + 1
	}
	if k == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		cc = m.G5
		*(*int32)(unsafe.Add(a, uint32(cc))) = az + 1
	}
	if l == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		cd = m.G5
		*(*int32)(unsafe.Add(a, uint32(cd))) = aD + 1
	}
	if n == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		ce = m.G5
		*(*int32)(unsafe.Add(a, uint32(ce))) = aH + 1
	}
	if o == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		cf = m.G5
		*(*int32)(unsafe.Add(a, uint32(cf))) = aL + 1
	}
	if p == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		cg = m.G5
		*(*int32)(unsafe.Add(a, uint32(cg))) = aP + 1
	}
	if q == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		ch = m.G5
		*(*int32)(unsafe.Add(a, uint32(ch))) = aT + 1
	}
	if r == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		ci = m.G5
		*(*int32)(unsafe.Add(a, uint32(ci))) = aX + 1
	}
	if s == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		cj = m.G5
		*(*int32)(unsafe.Add(a, uint32(cj))) = a1 + 1
	}
	if t == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
	} else {
		ck = m.G5
		*(*int32)(unsafe.Add(a, uint32(ck))) = a5 + 1
	}
	if u == 0 {
	} else {
		a6 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a6 {
		} else {
			a7 = a6 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a7
			if a7 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
	} else {
		cl = m.G5
		*(*int32)(unsafe.Add(a, uint32(cl))) = a9 + 1
	}
	if v == 0 {
	} else {
		ba = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < ba {
		} else {
			bb = ba + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = bb
			if bb != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = bd + 1
	}
	if w == 0 {
	} else {
		be = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < be {
		} else {
			bf = be + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bf
			if bf != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = bh + 1
	}
	if x == 0 {
	} else {
		bi = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bi {
		} else {
			bj = bi + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bj
			if bj != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = bl + 1
	}
	if y == 0 {
	} else {
		bm = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bm {
		} else {
			bn = bm + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bn
			if bn != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = bp + 1
	}
	if z == 0 {
	} else {
		bq = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bq {
		} else {
			br = bq + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = br
			if br != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = bt + 1
	}
	if A == 0 {
	} else {
		bu = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bu {
		} else {
			bv = bu + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bv
			if bv != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = bx + 1
	}
	if B == 0 {
	} else {
		by = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < by {
		} else {
			bz = by + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bz
			if bz != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = bB + 1
	}
	if C == 0 {
	} else {
		bC = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bC {
		} else {
			bD = bC + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bD
			if bD != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = bF + 1
	}
	if D == 0 {
	} else {
		bG = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bG {
		} else {
			bH = bG + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bH
			if bH != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = bJ + 1
	}
	if E == 0 {
	} else {
		bK = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bK {
		} else {
			bL = bK + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bL
			if bL != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = bN + 1
	}
	if F == 0 {
	} else {
		bO = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bO {
		} else {
			bP = bO + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bP
			if bP != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = bR + 1
	}
	if G == 0 {
	} else {
		bS = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bS {
		} else {
			bT = bS + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bT
			if bT != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = bV + 1
	}
	if H == 0 {
	} else {
		bW = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < bW {
		} else {
			bX = bW + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = bX
			if bX != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = bZ + 1
	}
	if I == 0 {
	} else {
		b0 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b0 {
		} else {
			b1 = b0 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b1
			if b1 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, h, U, z, A, B, V, r, bj, bk, bl, bm, W, bn, bo int32
	var bp, bq, X, br, bs, bt, bu, Y, bv, bw, bx, by, Z, bz, bA, bB int32
	var bC, aa, bD, bE, bF, bG, ab, bH, bI, bJ, bK, ac, bL, bM, bN, bO int32
	var ad, bP, bQ, bR, bS, ae, bT, bU, bV, bW, af, bX, bY, bZ, b0, ag int32
	var b1, b2, ah, s, ai, t, aj, b3, ak, al, am, C, b4, an, b5, b6 int32
	var b7, b8, ao, b9, ca, cb, cc, ap, cd, ce, cf, cg, aq, ch, ci, cj int32
	var ck, ar, cl, cm, cn, co, as, cp, cq, cr, cs, at, ct, cu, cv, cw int32
	var au, cx, cy, cz, cA, av, cB, cC, cD, cE, aw, cF, cG, ax, u, ay int32
	var i, cH, az, aA, cI, cJ, cK, D, E, v, aB, aC, aD, aE, n, o int32
	var aF, w, F, G, H, I, J, K, L, N, O, P, aG, aH, cL, aI int32
	var aJ, e, cM, cN, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, d, Q, R, a0, a1, cO, cP, cQ, a2, cR, cS int32
	var cT, p, a3, cU, cV, cW, cX, f, q, cY, a4, a5, a6, a7, a8, a9 int32
	var ba, cZ, x, S, bb, j, g, bc, bd, T, y, be, bf, bg, bh int32
	var k, c0, c1, c2, c3, c4, c5, l int64
	_, _ = cK, cM
	bi = m.G0
	b = bi - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	h = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < z {
		D = z
		goto j
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70230
	cH = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	if -1 < l2 {
		goto u
	}
	az = i + 7192
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if -1 < l2 {
		goto w
	}
	aA = i + 27538
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, i+124398, b)
	a = m.M
	D = 0
j:
	E = D
y:
	v = *(*int32)(unsafe.Add(a, uint32(b+80+E)))
	if v == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aD = E + 4
	if aD != 48 {
		E = aD
		goto y
	}
	aE = m.G1
	Fn8298(m, aE+70214, 1865, aE+2515)
	a = m.M
	bh = 0
z:
	m.G0 = b + 128
	return bh
d:
	aF = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[164])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[165])))
	if aH < 1 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cL != 52 {
		goto l
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[165]))) = aJ
	e = *(*int32)(unsafe.Add(a, uint32(aI+1023940+aJ<<2)+2544))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	cM = m.Env.PyObject_Init(m, e, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
L:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto M
	}
	Q = 2027
	R = c
m:
	a0 = m.G1
	Fn8298(m, a0+70214, Q, a0+2515)
	a = m.M
	j = 0
	g = R
a:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	T = 0
N:
	y = *(*int32)(unsafe.Add(a, uint32(b+80+T)))
	if y == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	bg = T + 4
	if bg != 48 {
		T = bg
		goto N
	}
	bh = j
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	o = n
	goto d
i:
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		goto t
	}
k:
	r = 0
	bj = m.G1
	bk = Fn8423(m, l3, l1+l2<<2, b+32, r, b+80|4, r, A, bj+70230, r)
	a = m.M
	if bk < r {
		D = z
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bl != 0 {
		goto Q
	}
	bm = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W {
		goto R
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = W + 1
R:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bp != 0 {
		goto S
	}
	bq = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < X {
		goto T
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = X + 1
T:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
S:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt != 0 {
		goto U
	}
	bu = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Y {
		goto V
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Y + 1
V:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bx != 0 {
		goto W
	}
	by = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Z {
		goto X
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Z + 1
X:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
W:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		goto Y
	}
	bC = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aa {
		goto Z
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aa + 1
Z:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF != 0 {
		goto aa
	}
	bG = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ab {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab + 1
ab:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bJ != 0 {
		goto ac
	}
	bK = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ac {
		goto ad
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac + 1
ad:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		goto ae
	}
	bO = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ad {
		goto af
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ad + 1
af:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR != 0 {
		goto ag
	}
	bS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ae {
		goto ah
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ae + 1
ah:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV != 0 {
		goto ai
	}
	bW = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < af {
		goto aj
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = af + 1
aj:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bZ != 0 {
		goto ak
	}
	b0 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ag {
		goto al
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ag + 1
al:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		o = ah
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		n = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
	n = s
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto k
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 != 0 {
		goto an
	}
	b8 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ao {
		goto ao
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ao + 1
ao:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
an:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cb != 0 {
		goto ap
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto aq
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
aq:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cf != 0 {
		goto ar
	}
	cg = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aq {
		goto as
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq + 1
as:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cj != 0 {
		goto at
	}
	ck = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ar {
		goto au
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ar + 1
au:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
at:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != 0 {
		goto av
	}
	co = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < as {
		goto aw
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = as + 1
aw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
av:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cr != 0 {
		goto ax
	}
	cs = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < at {
		goto ay
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = at + 1
ay:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cu
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		goto az
	}
	cw = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < au {
		goto aA
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = au + 1
aA:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
az:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cz != 0 {
		goto aB
	}
	cA = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < av {
		goto aC
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = av + 1
aC:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD != 0 {
		goto aD
	}
	cE = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aw {
		goto aE
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aw + 1
aE:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax != 0 {
		o = ax
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		n = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	n = u
	goto b
p:
	b4 = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < an {
		goto aF
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = an + 1
aF:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto p
O:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		C = ak
		goto f
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	C = am
	goto f
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= aj {
		C = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b3 == 0 {
		goto p
	}
	goto o
u:
	az = i + 6718
	goto v
w:
	aA = i + 124857
	goto x
M:
	a1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[166])))
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[167])))
	cQ = m.Env.PyDict_SetItem(m, d, cO, cP)
	a = m.M
	if cQ < 0 {
		goto g
	}
	a2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[168])))
	cS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[167])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if cT < 0 {
		goto g
	}
	p = m.G1
	a3 = 0
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	f = Fn8280(m, p+890720, a3, cU, c, cV, cW, cX)
	a = m.M
	if f == a3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	cY = m.G5
	if aG != cY {
		goto aG
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto aH
	}
	j = f
	g = c
	goto a
l:
	cN = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aK = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto A
	}
	aL = 1865
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		Q = aL
		R = aM
		goto m
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	Q = aL
	R = aO
	goto m
q:
	if 1073741823 < S {
		j = x
		g = c
		goto a
	}
	bb = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		j = x
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = x
	g = c
	goto a
aG:
	a9 = Fn8514(m, f, aG)
	a = m.M
	if a9 != 0 {
		goto aI
	}
	ba = m.G1
	Fn8298(m, ba+70214, 2065, ba+2515)
	a = m.M
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	x = a9
	S = cZ
	goto q
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	a8 = m.G1
	Fn8298(m, a8+70214, 2027, a8+2515)
	a = m.M
	j = 0
	g = c
	goto a
aH:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	x = f
	S = a5
	goto q
}
func Fn9054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, s, U, D, V, E, W, F, X, a5, a6, G, Y int32
	var H, Z, I, aa, t, a7, a8, a9, ba, bb, ab, ac, J, K, bc, L int32
	var N, f, g, bd, be, bf, bg, ad, bh, bi, h, ae, bj, bk, i, af int32
	var ag, bl, ah, bm, O, bn, l, ai, aj, bo, bp, bq, ak, d, br, al int32
	var bs, am, bt, bu, c, u, an, ao, bv, P, bw, n, ap, aq, bx, by int32
	var bz, ar, j, bA, bB, Q, R, as, at, au, av, o, k, aw, ax, v int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var p, aO, aP, aQ, e, w, aR, aS, x, aT, aU, y, aV, aW, q, z int32
	var bC, bD, bE, A, aX, aY, B, aZ, a0, C, a1, a2, a3, r int32
	var bF, bG int64
	_, _ = a9, bE
	S = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == S {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	U = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+124398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a3 = m.G1
	Fn8736(m, a3+55301, 2668, a3+3760)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 55341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, z+124398, b+32)
	a = m.M
	goto c
E:
	q = g + 2
	goto b
F:
	q = g + 3
	goto b
G:
	q = l2 + K
	goto b
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if i == 0 {
		goto I
	}
	bl = m.G5
	if i == bl {
		goto i
	}
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[176])))
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bm, O, bn)
	a = m.M
	if l == 0 {
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	d = l
r:
	br = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[178])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if am == 0 {
		goto K
	}
	bt = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	c = bt
L:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto M
	}
	if 1073741823 < u {
		goto s
	}
	an = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[176])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[179])))
	bw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bv, P, bw)
	a = m.M
	if n == 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		j = n
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	j = n
t:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G12
	if bA == bB {
		goto O
	}
	o = c
	k = 0
	aw = b + 68
	ax = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	v = Fn8729(m, o, aw, ax)
	a = m.M
	if k == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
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
	if v == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		p = aG
		goto w
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	p = aI
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		e = p
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		e = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = p
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		r = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		r = e
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = e
	goto e
x:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto Q
	}
	J = b + 80 + l2<<2
	K = 0
R:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if bc == 0 {
		goto G
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto R
	}
	N = l2 + L
Q:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + N<<2
	g = N
S:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		q = g
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto T
	}
	q = g + 1
	goto b
B:
	ba = m.G1
	bb = Fn8873(m, l3, U, b+64, b+80, l2, s, ba+55341)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
n:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a5 = m.G1
	a6 = Fn8873(m, l3, U, b+64, b+80, l2, s, a5+55341)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto o
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto p
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto F
	}
	ad = g + 4
	if ad != 3 {
		f = f + 16
		g = ad
		goto S
	}
	goto f
I:
	aQ = m.G1
	Fn8736(m, aQ+55301, 2670, aQ+3760)
	a = m.M
	e = 0
	goto k
a:
	aN = m.G1
	Fn8736(m, aN+55301, 2672, aN+3760)
	a = m.M
	p = 0
	goto w
y:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
z:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto a
	}
	aM = c
	goto y
M:
	if 1073741823 < u {
		goto a
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ == 0 {
		aM = d
		goto y
	}
	goto a
J:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto aa
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aj, bp)
	a = m.M
	if bq == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ak = Fn8739(m, O)
	a = m.M
	if ak == 0 {
		goto a
	}
	d = ak
	goto r
K:
	bu = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	c = bu
	goto L
N:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ab
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aq, by)
	a = m.M
	if bz == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ar = Fn8739(m, P)
	a = m.M
	if ar == 0 {
		goto z
	}
	j = ar
	goto t
O:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	o = Q
	k = R
	aw = b + 64
	ax = 3
	goto P
}
func Fn9094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, cb, b, cc, aq, ar, aT, cd, ce, q, Q, cf, cg, ch, R, aU int32
	var C, S, i, T, ci, cj, ck, aV, aW, c, aX, cl, aY, as, at, y int32
	var au, r, s, cm, aZ, cn, co, cp, cq, f, a0, a1, av, a2, cr, cs int32
	var a3, ct, cu, a4, t, a5, cv, cw, aw, a6, a7, cx, z, cy, a8, a9 int32
	var o, ba, bb, g, h, cz, d, bc, bd, be, e, bf, bg, cA, D, cB int32
	var cC, ax, cD, cE, cF, cG, bh, bi, bj, j, cH, cI, cJ, cK, cL, ay int32
	var bk, bl, bm, cM, cN, cO, E, cP, cQ, az, cR, cS, cT, cU, bn, k int32
	var cV, cW, cX, cY, cZ, aA, bo, bp, bq, c0, c1, c2, br, bs, bt, c3 int32
	var aB, c4, F, bu, aC, bv, U, bw, c5, bx, c6, c7, c8, by, l, c9 int32
	var da, V, aD, bz, bA, bB, bC, G, bD, bE, bF, db, W, bG, bH, bI int32
	var bJ, bK, H, dc, bL, bM, dd, de, A, B, bN, aE, aF, aG, bO, bP int32
	var n, X, Y, Z, bQ, bR, aa, ab, ac, bS, bT, aH, aI, aJ, aK, aL int32
	var aM, ad, bU, bV, aN, aO, aP, aQ, bW, ae, bX, bY, bZ, df, af, ag int32
	var ah, aR, ai, aj, b0, I, J, K, L, N, ak, al, am, an, ao, b1 int32
	var b2, u, v, p, w, x, b3, b4, b5, b6, b7, b8, ap, b9, ca, O int32
	var P int32
	var dg int64
	_, _ = ch, ck
	aS = 0
	cb = m.G0
	b = cb - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	cc = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	if l3 == aS {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 22110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 124857
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+124398, b)
	a = m.M
b:
	bS = m.G1
	Fn8736(m, bS+22089, 3145, bS+3760)
	a = m.M
	O = 0
	P = b
e:
	m.G0 = P + 80
	return O
f:
	if v == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if w == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if ap == 0 {
		O = u
		P = p
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b9 {
		O = u
		P = p
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ca
	if ca != 0 {
		O = u
		P = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	O = u
	P = p
	goto e
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b1 {
		u = ak
		v = am
		p = b
		w = an
		x = ao
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b2
	if b2 != 0 {
		u = ak
		v = am
		p = b
		w = an
		x = ao
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	u = ak
	v = am
	p = b
	w = an
	x = ao
	goto f
g:
	if J == 0 {
		u = I
		v = K
		p = b
		w = L
		x = N
		goto f
	}
	ak = I
	al = J
	am = K
	an = L
	ao = N
	goto A
B:
	if 1073741823 < aR {
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		goto g
	}
	b0 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	I = af
	J = ag
	K = ah
	L = ai
	N = aj
	goto g
C:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	bZ = m.G1
	Fn8736(m, bZ+22089, bW, bZ+3760)
	a = m.M
	if i != 0 {
		goto X
	}
	I = 0
	J = aN
	K = aO
	L = aP
	N = aQ
	goto g
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	aN = aJ
	aO = aI
	aP = aK
	aQ = aL
	bW = aM
	goto C
D:
	aH = 0
	aI = aH
	aJ = S
	aK = aH
	aL = aH
	aM = bT
	goto p
Y:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto Z
	}
	bT = 3148
	goto D
aa:
	if q == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	i = m.Env.PySet_New(m, S)
	a = m.M
	if i != 0 {
		goto Y
	}
	bT = 3147
	goto D
y:
	if l2 != 1 {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	C = R
	goto r
z:
	cd = m.G1
	ce = Fn8873(m, l3, l1+l2<<2, b+56, b+52, l2, aq, cd+22110)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ce < 0 {
		goto aa
	}
	if l2 != 0 {
		C = q
		goto r
	}
	if q != 0 {
		C = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 22110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 124857
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, Q+124398, b+32)
	a = m.M
	goto b
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto z
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = C
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != 0 {
		goto ae
	}
	as = 0
	aE = as
	aF = as
	aG = as
af:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO <= 1073741823 {
		goto ag
	}
	ak = i
	al = c
	am = aE
	an = aF
	ao = aG
	goto A
E:
	aN = c
	aO = f
	aP = r
	aQ = s
	bW = 3153
	goto C
h:
	aI = f
	aJ = c
	aK = aa
	aL = ab
	aM = ac
	goto p
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		aa = X
		ab = Y
		ac = Z
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		aa = X
		ab = Y
		ac = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aa = X
	ab = Y
	ac = Z
	goto h
a:
	X = d
	Y = e
	Z = n
	goto F
G:
	n = 3162
	goto a
ae:
	at = 0
	y = at
	au = aY
	r = at
	s = at
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au <= cm>>1 {
		goto ai
	}
	aZ = au + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = *(*int32)(unsafe.Add(a, uint32(cn+aZ<<2)))
	f = co
aj:
	if f != 0 {
		goto ak
	}
	aI = y
	aJ = c
	aK = r
	aL = s
	aM = 3151
	goto p
al:
	aE = f
	aF = A
	aG = B
	goto af
ai:
	cp = m.G1
	cq = Fn8996(m, cp+1028668, c)
	a = m.M
	f = cq
	goto aj
ak:
	if y == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if a2&536870912 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cr = m.G16
	cs = m.G1
	if av == cr {
		goto an
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[181])))
	ct = m.G35
	if av != ct {
		goto ao
	}
an:
	cu = m.Env.PyDict_Size(m, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 + 1
ap:
	o = f
	ba = cu
	bb = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g = r
	h = s
c:
	cz = Fn8893(m, o, ba, b+76, b+72, b+68, bb)
	a = m.M
	switch cz + 1 {
	case 0:
		X = g
		Y = h
		Z = 3153
		goto F
	case 1:
		goto ar
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if h == be {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto u
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cA = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[182])))
	cB = m.G5
	if D != cB {
		goto as
	}
	cC = m.G5
	if d != cC {
		goto i
	}
v:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+87)))
	if cN&2 != 0 {
		g = d
		h = e
		goto c
	}
at:
	cO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[183])))
	cP = m.G5
	if E != cP {
		goto au
	}
	cQ = m.G5
	if d != cQ {
		goto j
	}
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if br&268435456 == 0 {
		aC = br
		goto H
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[176])))
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[184])))
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c3, aB, c4)
	a = m.M
	if F == bs {
		goto av
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		l = F
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bu + 1
	l = F
I:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = m.G12
	if c9 == da {
		goto aw
	}
	G = l
	bD = 0
	bE = -2147483647
	bF = b + 60
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	db = Fn8729(m, G, bF, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	bK = 3162
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		n = bK
		goto a
	}
	dc = m.Env.PySet_Add(m, i, H)
	a = m.M
	if dc == -1 {
		n = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
ay:
	g = d
	h = e
	goto c
d:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN != 0 {
		y = f
		au = bN
		r = A
		s = B
		goto ah
	}
	goto al
L:
	o = a8
	ba = 0
	bb = a9
	goto aq
M:
	a8 = t
	a9 = 0
	goto L
am:
	if a2&33554432 == 0 {
		A = r
		B = s
		goto d
	}
	cy = m.Env.PyList_Extend(m, c, f)
	a = m.M
	if cy != -1 {
		A = r
		B = s
		goto d
	}
	aa = r
	ab = s
	ac = 3168
	goto h
ao:
	if a3 == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z == 0 {
		goto E
	}
	a8 = z
	a9 = 0
	goto L
az:
	cx = m.Env.PyObject_GetIter(m, f)
	a = m.M
	z = cx
	goto k
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cv = m.G13
	if a5 == cv {
		goto M
	}
	cw = m.G14
	if a5 == cw {
		goto M
	}
	aw = m.Env.PyObject_GetIter(m, t)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		z = aw
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		z = aw
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	z = aw
	goto k
aB:
	n = 3166
	goto a
N:
	if bm == 0 {
		goto at
	}
	goto v
i:
	bj = 3154
	j = m.Env.PyObject_RichCompare(m, d, D, int32(2))
	a = m.M
	if j == 0 {
		n = bj
		goto a
	}
	cH = m.G18
	if j == cH {
		goto O
	}
	cI = m.G17
	if j == cI {
		goto O
	}
	cJ = m.G5
	if j != cJ {
		goto aC
	}
O:
	cK = m.G18
	ay = base.B2i32(j == cK)
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if ay < 0 {
		n = bj
		goto a
	}
	bm = ay
	goto N
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		A = g
		B = h
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		A = g
		B = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = g
	B = h
	goto d
as:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G10
	if ax == cD {
		goto i
	}
	cE = m.G26
	if ax != cE {
		goto aE
	}
	if d == D {
		goto v
	}
	goto i
aE:
	cF = m.G27
	if ax != cF {
		goto i
	}
	if d == D {
		goto v
	}
	cG = m.Env.PyUnicode_Equal(m, d, D)
	a = m.M
	bm = base.B2i32(cG != 0)
	goto N
aC:
	cL = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ay = cL
	goto aD
aF:
	if aC&33554432 == 0 {
		g = d
		h = e
		goto c
	}
	de = m.Env.PyList_Extend(m, c, e)
	a = m.M
	if de != -1 {
		g = d
		h = e
		goto c
	}
	goto aB
Q:
	dd = m.Env.PyList_Append(m, c, e)
	a = m.M
	if dd != -1 {
		g = d
		h = e
		goto c
	}
	n = 3164
	goto a
av:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aG
	}
	c6 = m.G22
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bx, c7)
	a = m.M
	if c8 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	by = Fn8739(m, aB)
	a = m.M
	if by == 0 {
		goto G
	}
	l = by
	goto I
H:
	if aC&536870912 == 0 {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv <= U {
		goto Q
	}
	if U <= bv>>1 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c5+U<<2))) = e
	goto ay
R:
	if bq != 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	aC = c1
	goto H
j:
	bn = 3161
	k = m.Env.PyObject_RichCompare(m, d, E, int32(2))
	a = m.M
	if k == 0 {
		n = bn
		goto a
	}
	cV = m.G18
	if k == cV {
		goto S
	}
	cW = m.G17
	if k == cW {
		goto S
	}
	cX = m.G5
	if k != cX {
		goto aI
	}
S:
	cY = m.G18
	aA = base.B2i32(k == cY)
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto T
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if aA < 0 {
		n = bn
		goto a
	}
	bq = aA
	goto R
au:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G10
	if az == cR {
		goto j
	}
	cS = m.G26
	if az != cS {
		goto aK
	}
	if d == E {
		goto w
	}
	goto j
aK:
	cT = m.G27
	if az != cT {
		goto j
	}
	if d == E {
		goto w
	}
	cU = m.Env.PyUnicode_Equal(m, d, E)
	a = m.M
	bq = base.B2i32(cU != 0)
	goto R
aI:
	cZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aA = cZ
	goto aJ
aw:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto U
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	G = aD
	bD = V
	bE = 2
	bF = b + 56
	goto ax
ag:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	af = i
	ag = c
	ah = aE
	aR = bP
	ai = aF
	aj = aG
	goto B
X:
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	af = 0
	ag = aN
	ah = aO
	aR = df
	ai = aP
	aj = aQ
	goto B
}
func Fn9275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b9, b, P, ca, aa, t, cb, as, ab, at, ac, au, cc, w, f int32
	var g, h, cd, ce, n, av, cf, cg, ch, Q, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, ci, ad, cj, B, aF, aG, aH, aI, ck, R, u, o, cl int32
	var aJ, cm, cn, co, cp, cq, ae, aK, af, aL, cr, aM, ag, aN, cs, ct int32
	var ah, aO, v, aP, aQ, cu, cv, cw, cx, C, aR, aS, D, aT, i, aU int32
	var cy, aV, aW, aX, ai, aY, E, aZ, aj, a0, cz, cA, cB, a1, j, cC int32
	var cD, ak, al, a2, a3, a4, a5, a6, F, x, a7, cE, cF, cG, a8, a9 int32
	var ba, bb, e, cH, bc, bd, cI, cJ, y, be, am, bf, bg, bh, bi, an int32
	var c, bj, bk, S, cK, bl, cL, cM, cN, cO, G, ao, bm, bn, cP, bo int32
	var cQ, cR, cS, cT, cU, bp, cV, bq, cW, H, br, cX, bs, I, bt, bu int32
	var bv, cY, cZ, c0, c1, J, bw, bx, by, bz, bA, bB, bC, K, L, bD int32
	var bE, bF, bG, T, bH, bI, bJ, bK, bL, bM, z, U, V, c2, c3, W int32
	var bN, bO, bP, bQ, bR, bS, ap, p, q, bT, X, bU, bV, bW, bX, bY int32
	var bZ, k, l, Y, b0, b1, r, s, b2, b3, b4, b5, d, Z, b6, b7 int32
	var N, O, b8, aq, ar int32
	_ = c3
	A = 0
	b9 = m.G0
	b = b9 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aa = ca
N:
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	if t == 0 {
		goto O
	}
	cb = m.G5
	if t != cb {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if as != 0 {
		aa = as
		goto N
	}
	ab = 0
	w = ab
	f = ab
	g = ab
Q:
	h = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[185])))
	n = Fn9112(m, ce, h, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == h {
		goto d
	}
	av = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[186])))
	cg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[185])))
	ch = m.Env.PyDict_SetItem(m, cf, cg, n)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if ch < 0 {
		goto R
	}
	if 1073741823 < Q {
		goto z
	}
	aw = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	if f == ax {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aE = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[186])))
	ad = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[187])))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ad, cj)
	a = m.M
	if B == 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		j = B
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aF + 1
	j = B
A:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = m.G12
	if cC == cD {
		goto T
	}
	a6 = b + 4
	F = j
	x = 0
	a7 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	cG = Fn9118(m, F, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	if x == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto V
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = 1043
	s = cH
e:
	if s == 0 {
		d = r
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		d = r
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		d = r
		goto a
	}
	b4 = r
	b5 = s
W:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	d = b4
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z == 0 {
		N = b
		O = d
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		N = b
		O = d
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		N = b
		O = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	N = b
	O = d
f:
	b8 = m.G1
	Fn9125(m, b8+37690, O, b8+2093)
	a = m.M
	aq = N
	ar = 0
C:
	m.G0 = aq + 32
	return ar
P:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
X:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
Y:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	w = t
	f = ac
	g = cc
	goto Q
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Y == 0 {
		r = k
		s = l
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		r = k
		s = l
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		r = k
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = k
	s = l
	goto e
c:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = w
	if X == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		k = p
		l = q
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		k = p
		l = q
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		k = p
		l = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = p
	l = q
	goto b
D:
	Fn9277(m, D, b+24, b+12, b+8)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bD
	if T == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if K == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if c2 == z {
		goto F
	}
	c3 = m.Env.PyException_SetTraceback(m, V, z)
	a = m.M
F:
	W = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = V
	if W == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	p = 1042
	q = v
	goto c
g:
	bC = 0
	K = bC
	L = bC
	bD = aV
	goto D
G:
	k = 1043
	l = 0
	goto b
S:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto Z
	}
	cz = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, a0, cA)
	a = m.M
	if cB == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	a1 = Fn9128(m, ad)
	a = m.M
	if a1 == 0 {
		goto G
	}
	j = a1
	goto A
d:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ck = m.G3
	R = 1040
	if aI == aH {
		p = R
		q = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if aJ&67108864 == 0 {
		goto aa
	}
	cm = Fn9276(m, u, o)
	a = m.M
	ah = cm
H:
	if ah == 0 {
		p = R
		q = h
		goto c
	}
w:
	aO = m.G1
	Fn9125(m, aO+37690, 1040, aO+2093)
	a = m.M
	Fn9277(m, P, b+28, b+20, b+16)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
ab:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	cw = m.G3
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	C = Fn9118(m, cx, b+4, -2147483647)
	a = m.M
	if C == aQ {
		goto x
	}
	Fn9194(m, C, v)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(D)+92))
	i = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if i == aU {
		goto ac
	}
	cy = m.G5
	if i != cy {
		goto ad
	}
ac:
	aV = 0
	if i == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto g
R:
	if 1073741823 < Q {
		goto d
	}
	aG = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < aJ {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ae == 0 {
		goto ae
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aK < 1 {
		p = R
		q = h
		goto c
	}
	af = ae + 16
	aL = aK
af:
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if cr == o {
		goto w
	}
	aM = aL + -1
	if aM == 0 {
		p = R
		q = h
		goto c
	}
	af = af + 4
	aL = aM
	goto af
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	ah = ct
	goto H
ae:
	ag = u
ag:
	if ag == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if aN != o {
		ag = aN
		goto ag
	}
	goto w
ah:
	cs = m.G24
	ah = base.B2i32(o == cs)
	goto H
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
ai:
	E = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if E != 0 {
		goto aj
	}
	aj = 0
I:
	K = ai
	L = aj
	bD = i
	goto D
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		aj = E
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
	aj = E
	goto I
T:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	a6 = b
	F = ak
	x = al
	a7 = 2
	goto U
V:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
am:
	bd = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	y = m.Env.PyObject_VectorcallMethod(m, cJ, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be < 1073741824 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
y:
	bi = 1043
	if y == 0 {
		d = bi
		goto a
	}
	an = 0
	c = Fn9278(m, y, an, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == an {
		d = bi
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	cK = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[192])))
	if c == bl {
		goto L
	}
	cL = m.G5
	if c == cL {
		I = S
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G27
	if cM != cN {
		goto ao
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cO != 1 {
		I = S
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = G & 32
	bm = int32(uint32(G)>>2) & 7
	if bm == 1 {
		goto ap
	}
	if bm != 2 {
		goto aq
	}
	if ao == 0 {
		goto ar
	}
	if G&64 != 0 {
		goto as
	}
	bn = 28
at:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+bn))))
	H = cP
j:
	if H == 50 {
		goto L
	}
	I = S
i:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if I != 0 {
		goto au
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = m.G3
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	J = Fn9118(m, c1, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	if J != 0 {
		goto av
	}
	N = b
	O = 1044
	goto f
an:
	am = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bg = am
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto y
aw:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf
	goto ax
L:
	I = 1
	goto i
ao:
	br = 0
	cX = m.Env.PyObject_RichCompare(m, c, bl, int32(2))
	a = m.M
	bs = Fn9197(m, cX)
	a = m.M
	if br <= bs {
		I = bs
		goto i
	}
	k = 1043
	l = br
	goto b
aq:
	if ao == 0 {
		goto ay
	}
	if G&64 != 0 {
		goto az
	}
	bp = 28
aA:
	bq = c + bp
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(bq)))
	H = cW
	goto j
ar:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	H = cU
	goto j
ap:
	if ao == 0 {
		goto aC
	}
	if G&64 != 0 {
		goto aD
	}
	bo = 28
aE:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bo))))
	H = cQ
	goto j
as:
	bn = 20
	goto at
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	H = cS
	goto j
aD:
	bo = 20
	goto aE
ay:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bq = cV
	goto aB
az:
	bp = 20
	goto aA
au:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		aq = b
		ar = bz
		goto C
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	aq = b
	ar = bB
	goto C
av:
	Fn9194(m, J, 0)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		d = 1044
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	by = 1044
	if bx != 0 {
		d = by
		goto a
	}
	b4 = by
	b5 = J
	goto W
}
