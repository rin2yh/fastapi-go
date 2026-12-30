//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p82"
	"unsafe"
)

func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, am, b3, U, V, an, W, ao, X, b4, b5, ap, b6, aq, b7 int32
	var ar, Y, b8, F, b9, ca, cb, G, as, at, H, au, Z, aa, av, cc int32
	var aw, cd, ax, e, c, ay, ce, az, cf, aA, cg, x, ch, aB, aC, aD int32
	var ci, cj, ck, I, aE, aF, aG, cl, k, aH, cm, cn, co, cp, aI, aJ int32
	var aK, aL, aM, aN, cq, r, aO, cr, cs, g, aP, aQ, aR, aS, aT, ct int32
	var cu, cv, cw, aU, aV, aW, aX, d, cx, aY, cy, ab, cz, z, aZ, a0 int32
	var cA, cB, cC, cD, cE, a1, n, cF, cG, ac, ad, a2, a3, a4, a5, A int32
	var y, a6, a7, a8, a9, ba, bb, bc, bd, cH, cI, be, cJ, bf, cK, h int32
	var cL, cM, cN, cO, bg, bh, cP, cQ, bi, cR, bj, cS, cT, p, bk, cU int32
	var ae, cV, B, bl, bm, cW, cX, cY, bn, s, bo, bp, bq, br, bs, af int32
	var bt, cZ, c0, C, bu, bv, bw, bx, ag, by, c1, c2, D, bz, bA, bB int32
	var bC, bD, f, bE, c3, c4, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, J, K, L, N, O, bQ, bR, t, u, v, w, bS, bT, l, i int32
	var j, bU, ah, ai, aj, P, c5, ak, Q, R, al, bV, o, q, bW, bX int32
	var S, bY, bZ, T, b0, b1, E int32
	var c6 int64
	_, _, _ = cb, ch, ck
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	c6 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	if l3 == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 112278
	ch = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	aB = x + 6181
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto T
	}
	aC = 2
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto V
	}
	aD = x + 30144
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, x+122397, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	aG = m.G1
	Fn388(m, aG+112259, 1137, aG+2351)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
o:
	if k != 0 {
		goto X
	}
	aH = m.G1
	Fn388(m, aH+112259, 1142, aH+2351)
	a = m.M
	o = 0
	q = e
c:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		E = o
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		E = o
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		E = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = o
	goto e
Y:
	cl = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	k = cl
	goto o
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
Z:
	ce = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[2])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aA == 0 {
		goto Y
	}
	cg = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	k = cg
	goto o
l:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto q
	case 1:
		goto aa
	default:
		goto Q
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
m:
	X = 0
	b4 = m.G1
	b5 = Fn524(m, l3, l1+l2<<2, b+56, X, b+72, l2, U, b4+112278, X)
	a = m.M
	if b5 < X {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		Y = ap
		goto ab
	}
	b6 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aq {
		goto ac
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	Y = ar
ab:
	if l2 != 0 {
		e = Y
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b8 != 0 {
		e = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 112278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122975
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+122397, b+32)
	a = m.M
	goto h
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto m
P:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto n
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if Z != 0 {
		e = Z
		goto f
	}
	cc = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aw {
		goto ag
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aw + 1
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	e = ax
	goto f
aa:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Z = H
	goto q
R:
	aB = x + 7131
	goto S
T:
	aC = 1
	goto U
V:
	aD = x + 122975
	goto W
X:
	cm = m.G31
	if k == cm {
		goto r
	}
	cn = m.G30
	if k == cn {
		goto r
	}
	co = m.G5
	if k != co {
		goto ai
	}
r:
	cp = m.G31
	aK = base.B2i32(k == cp)
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if aK != 0 {
		goto ak
	}
	d = 0
al:
	cx = m.G5
	if e != cx {
		h = e
		goto t
	}
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6])))
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[10])))
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ab, cz)
	a = m.M
	if z == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		n = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	n = z
u:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = m.G43
	if cF == cG {
		goto an
	}
	A = n
	y = 0
	a6 = b + 60
	a7 = -2147483648
ao:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	a9 = Fn399(m, A, a6, a7)
	a = m.M
	if y == a8 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	cH = m.G5
	if a9 != 0 {
		goto ap
	}
	l = 1148
	i = cH
	j = d
a:
	bU = m.G1
	Fn388(m, bU+112259, l, bU+2351)
	a = m.M
	ah = 0
	if j == ah {
		o = ah
		q = i
		goto c
	}
	ai = ah
	aj = i
	P = j
w:
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	ak = c5
	Q = ai
	R = aj
	al = P
aq:
	if 1073741823 < ak {
		o = Q
		q = R
		goto c
	}
	bV = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bV
	if bV != 0 {
		o = Q
		q = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	o = Q
	q = R
	goto c
g:
	if w == 0 {
		l = t
		i = u
		j = v
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		l = t
		i = u
		j = v
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		l = t
		i = u
		j = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = t
	i = u
	j = v
	goto a
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		t = K
		u = L
		v = N
		w = O
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		t = K
		u = L
		v = N
		w = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = K
	u = L
	v = N
	w = O
	goto g
y:
	J = bM
	K = bN
	L = bO
	N = bP
	O = 0
	goto x
ai:
	aI = 0
	aJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aI <= aJ {
		aK = aJ
		goto aj
	}
	bM = k
	bN = 1142
	bO = e
	bP = aI
	goto y
z:
	bL = m.G1
	Fn388(m, bL+112259, bI, bL+2351)
	a = m.M
	ai = 0
	aj = bJ
	P = bK
	goto w
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cq = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[3])))
	if r != 0 {
		goto as
	}
	aT = c
at:
	t = 1143
	u = e
	v = 0
	w = aT
	goto g
au:
	ct = m.G31
	if g == ct {
		goto A
	}
	cu = m.G30
	if g == cu {
		goto A
	}
	cv = m.G5
	if g != cv {
		goto av
	}
A:
	cw = m.G31
	aV = base.B2i32(g == cw)
aw:
	if aV == 0 {
		d = g
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW <= 1073741823 {
		goto ax
	}
	o = g
	q = e
	goto c
as:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
ay:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	g = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483647), r)
	a = m.M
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
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if g != 0 {
		goto au
	}
	aT = 0
	goto at
av:
	aU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto aw
	}
	bI = 1144
	bJ = e
	bK = g
	goto z
ax:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	ak = aX
	Q = g
	R = e
	al = g
	goto aq
t:
	cL = m.G31
	if c == cL {
		goto D
	}
	cM = m.G30
	if c == cM {
		goto D
	}
	cN = m.G5
	if c != cN {
		goto az
	}
D:
	cO = m.G31
	bh = base.B2i32(c == cO)
aA:
	if bh == 0 {
		goto aB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cP
aC:
	if 1073741823 < ag {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
aD:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, c2, b+56, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if D != 0 {
		goto aE
	}
	l = 1155
	i = h
	j = d
	goto a
am:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto F
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.G5
	cD = m.Env.PyErr_GivenExceptionMatches(m, a0, cB)
	a = m.M
	if cD != 0 {
		goto aF
	}
	l = 1148
	i = cC
	j = d
	goto a
F:
	cE = m.G5
	a1 = Fn410(m, ab)
	a = m.M
	if a1 != 0 {
		n = a1
		goto u
	}
	l = 1148
	i = cE
	j = d
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
an:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a2 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3 + 1
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	A = ac
	y = ad
	a6 = b + 56
	a7 = 1
	goto ao
ap:
	cI = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < be {
		goto H
	}
	cJ = m.G5
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bf
	if bf != 0 {
		goto H
	}
	cK = m.G5
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
H:
	h = a9
	goto t
az:
	bg = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto aA
	}
	l = 1150
	i = h
	j = d
	goto a
b:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bF = m.Env.PyObject_VectorcallMethod(m, c4, b+56, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if bF == 0 {
		goto aJ
	}
	ai = bF
	aj = h
	P = f
	goto w
J:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = bD
	goto b
aB:
	cQ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[5])))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bj == 0 {
		goto aK
	}
	cS = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, h, bi)
	a = m.M
	p = cS
aL:
	if p != 0 {
		goto aM
	}
	l = 1150
	i = h
	j = d
	goto a
aK:
	cT = m.Env.PyObject_GetAttr(m, h, bi)
	a = m.M
	p = cT
	goto aL
aM:
	bk = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ae, cV)
	a = m.M
	if B == 0 {
		goto aN
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		s = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bl + 1
	s = B
K:
	bo = Fn630(m, p, s)
	a = m.M
	if 0 <= bo {
		goto aO
	}
	J = p
	K = 1150
	L = h
	N = d
	O = s
	goto x
L:
	bM = p
	bN = 1150
	bO = h
	bP = d
	goto y
aN:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aP
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bm, cX)
	a = m.M
	if cY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bn = Fn410(m, ae)
	a = m.M
	if bn == 0 {
		goto L
	}
	s = bn
	goto K
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo == 0 {
		ag = af
		goto aC
	}
	if 1073741823 < af {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
aQ:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483647), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if C == 0 {
		l = 1153
		i = h
		j = d
		goto a
	}
	if d == 0 {
		f = C
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		f = C
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx == 0 {
		bD = C
		goto J
	}
	f = C
	goto b
aE:
	if d == 0 {
		f = D
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		f = D
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		f = D
		goto b
	}
	bD = D
	goto J
aJ:
	bI = 1157
	bJ = h
	bK = f
	goto z
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bX, b, ao, U, V, ap, W, aq, X, ar, Y, bY, bZ, as, b0 int32
	var at, b1, au, D, b2, Z, b3, E, av, aa, ab, aw, ac, ax, b4, ay int32
	var b5, az, y, b6, aA, aB, b7, b8, b9, u, l, aC, d, aD, ca, ad int32
	var cb, z, aE, aF, cc, cd, ce, aG, k, cf, cg, ae, af, aH, aI, aJ int32
	var aK, A, aL, v, aM, c, aN, aO, aP, aQ, F, aR, aS, ch, ci, aT int32
	var aU, cj, aV, ck, aW, cl, cm, i, ag, cn, co, cp, cq, aX, aY, aZ int32
	var a0, cr, a1, cs, a2, ct, cu, j, cv, cw, cx, cy, a3, a4, a5, a6 int32
	var a7, cz, o, a8, cA, cB, e, a9, ba, bb, bc, bd, cC, cD, cE, cF int32
	var be, G, bf, bg, bh, bi, bj, bk, bl, w, bm, bn, bo, cG, cH, n int32
	var bp, bq, cI, p, br, cJ, cK, bs, bt, bu, bv, bw, bx, by, ah, bz int32
	var bA, q, r, s, bB, bC, bD, bE, bF, f, g, h, bG, H, ai, aj int32
	var cL, ak, I, al, J, bH, x, B, cM, am, an, K, bI, t, L, bJ int32
	var bK, N, bL, bM, O, bN, bO, bP, P, cN, cO, cP, Q, bQ, bR, R int32
	var bS, bT, S, bU, bV, bW, C int32
	var cQ, cR int64
	_, _, _ = b6, b9, cP
	T = 0
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == T {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto g
	}
	if U == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 113326
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aA = y + 6181
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 2 {
		goto S
	}
	aB = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, y+122397, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	bW = m.G1
	Fn388(m, bW+113307, 1290, bW+2351)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 113326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30144
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+122397, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
U:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
	ad = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14])))
	cb = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ad, cb)
	a = m.M
	if z == 0 {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		k = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	k = z
s:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cg = m.G43
	if cf == cg {
		goto W
	}
	A = k
	aL = b + 68
	v = 0
	aM = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = Fn399(m, A, aL, aM)
	a = m.M
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	F = 0
	if c != 0 {
		goto Y
	}
	f = F
	g = l
	h = 1292
a:
	bG = m.G1
	Fn388(m, bG+113307, h, bG+2351)
	a = m.M
	H = f
	ai = g
	aj = 0
Z:
	if H == 0 {
		x = ai
		B = aj
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = H
	I = ai
	al = cL
	J = aj
aa:
	if 1073741823 < al {
		x = I
		B = J
		goto e
	}
	bH = al + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH
	if bH != 0 {
		x = I
		B = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = I
	B = J
e:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	am = cM
	an = x
	K = B
ab:
	if 1073741823 < am {
		t = K
		goto k
	}
	bI = am + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bI
	if bI != 0 {
		t = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	t = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		C = t
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		C = t
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		C = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	C = t
	goto d
n:
	switch l2 + -2 {
	case 0:
		aa = T
		goto u
	case 1:
		goto ac
	default:
		goto P
	}
o:
	Y = 0
	bY = m.G1
	bZ = Fn524(m, l3, l1+l2<<2, b+64, Y, b+80, l2, U, bY+113326, Y)
	a = m.M
	if bZ < Y {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		D = as
		goto ad
	}
	b0 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto ae
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
ae:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	D = au
ad:
	if 1 < uint32(l2) {
		u = D
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b2 == 0 {
		bP = l2
		goto r
	}
	Z = l2 + 1
	if Z == 2 {
		u = D
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+80+Z<<2)))
	if b3 == 0 {
		bP = Z
		goto r
	}
	u = D
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	goto o
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	goto p
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto q
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	if aa != 0 {
		u = aa
		goto b
	}
	b4 = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ay {
		goto ak
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ay + 1
ak:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	u = az
	goto b
ac:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	aa = E
	goto u
Q:
	aA = y + 7131
	goto R
S:
	aB = 2
	goto T
v:
	f = 0
	g = l
	h = 1292
	goto a
V:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto am
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aF, cd)
	a = m.M
	if ce == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aG = Fn410(m, ad)
	a = m.M
	if aG == 0 {
		goto v
	}
	k = aG
	goto s
W:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
an:
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	A = ae
	aL = b + 64
	v = af
	aM = 2
	goto X
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[15])))
	if c != ci {
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto aq
	}
	t = c
	goto k
ap:
	cj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aW == 0 {
		goto ar
	}
	cl = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, d, aV)
	a = m.M
	i = cl
as:
	ag = 1296
	if i == 0 {
		f = F
		g = c
		h = ag
		goto a
	}
	cn = m.G31
	if i == cn {
		goto y
	}
	co = m.G30
	if i == co {
		goto y
	}
	cp = m.G5
	if i != cp {
		goto at
	}
y:
	cq = m.G31
	aY = base.B2i32(i == cq)
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if aY != 0 {
		goto A
	}
	cr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[2])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a2 == 0 {
		goto av
	}
	ct = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	j = ct
aw:
	if j == 0 {
		f = F
		g = c
		h = ag
		goto a
	}
	cv = m.G31
	if j == cv {
		goto B
	}
	cw = m.G30
	if j == cw {
		goto B
	}
	cx = m.G5
	if j != cx {
		goto ax
	}
B:
	cy = m.G31
	a4 = base.B2i32(j == cy)
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if a4 != 0 {
		goto A
	}
	w = 0
az:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aB:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cI = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[3])))
	if p == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
aC:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[16])))
	bs = m.Env.PyObject_VectorcallMethod(m, cK, b+64, int32(-2147483646), p)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if bs != 0 {
		H = w
		ai = c
		aj = bs
		goto Z
	}
	f = w
	g = c
	h = 1302
	goto a
aq:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	am = aU
	an = c
	K = c
	goto ab
ar:
	cm = m.Env.PyObject_GetAttr(m, d, aV)
	a = m.M
	i = cm
	goto as
I:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	f = bD
	g = c
	h = bF
	goto a
f:
	if r == 0 {
		f = q
		g = c
		h = s
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		f = q
		g = c
		h = s
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		f = q
		g = c
		h = s
		goto a
	}
	bD = q
	bE = r
	bF = s
	goto I
J:
	if bj == 0 {
		w = e
		goto az
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto aD
	}
	x = c
	B = e
	goto e
K:
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		f = F
		g = c
		h = ag
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	bh = 1296
	bi = 0
	if bg != 0 {
		f = bi
		g = c
		h = bh
		goto a
	}
	bD = bi
	bE = G
	bF = bh
	goto I
at:
	aX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aX < 0 {
		G = i
		goto K
	}
	aY = aX
	goto au
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cz = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	if o != 0 {
		goto aF
	}
	bd = d
aG:
	q = 0
	r = bd
	s = 1297
	goto f
av:
	cu = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	j = cu
	goto aw
ax:
	a3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a3 < 0 {
		G = j
		goto K
	}
	a4 = a3
	goto ay
aH:
	cC = m.G31
	if e == cC {
		goto L
	}
	cD = m.G30
	if e == cD {
		goto L
	}
	cE = m.G5
	if e != cE {
		goto aI
	}
L:
	cF = m.G31
	bj = base.B2i32(e == cF)
	goto J
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
aJ:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	e = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483646), o)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto M
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	if e != 0 {
		goto aH
	}
	bd = 0
	goto aG
aI:
	be = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= be {
		bj = be
		goto J
	}
	f = e
	g = c
	h = 1298
	goto a
aD:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	ak = e
	I = c
	al = bl
	J = e
	goto aa
E:
	ah = 1302
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		q = w
		r = n
		s = ah
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		q = w
		r = n
		s = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = w
	r = n
	s = ah
	goto f
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, ag, bI, L, N, ah, O, ai, P, bJ, bK, aj, bL, ak, bM int32
	var al, Q, bN, F, bO, bP, bQ, G, am, an, H, ao, R, S, ap, bR int32
	var aq, bS, ar, g, f, as, bT, at, bU, au, bV, t, bW, av, aw, ax int32
	var bX, bY, bZ, I, ay, az, aA, b0, h, aB, b1, b2, b3, b4, aC, aD int32
	var aE, aF, aG, b5, b6, b7, b8, aH, aI, aJ, aK, aL, b9, aM, ca, T int32
	var cb, y, aN, aO, cc, cd, ce, cf, cg, aP, l, ch, ci, U, V, aQ int32
	var aR, aS, aT, z, u, aU, aV, aW, aX, aY, aZ, a0, a1, cj, ck, a2 int32
	var cl, a3, cm, i, cn, a4, co, a5, cp, cq, d, a6, W, cr, cs, c int32
	var a7, a8, X, A, ct, a9, cu, cv, cw, Y, cx, cy, cz, ba, cA, cB int32
	var cC, cD, bb, cE, B, Z, cF, bc, aa, bd, be, bf, bg, C, cG, bh int32
	var ab, ac, ad, cH, cI, ae, bi, cJ, af, cK, cL, cM, bj, cN, cO, cP int32
	var cQ, cR, cS, bk, cT, cU, cV, bl, cW, cX, cY, cZ, c0, c1, bm, c2 int32
	var c3, c4, c5, c6, c7, bn, c8, c9, bo, da, D, db, bp, bq, dc, dd int32
	var o, br, e, bs, bt, bu, bv, v, q, r, s, bw, bx, by, bz, j int32
	var k, bA, n, p, bB, bC, J, bD, bE, K, bF, bG, E int32
	var de int64
	var df, dg, w, x float64
	_, _, _ = bQ, bW, bZ
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	de = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = de
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto k
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56760
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	av = t + 6181
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 1 {
		goto O
	}
	aw = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	if l2 < 1 {
		goto Q
	}
	ax = t + 30144
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, t+122397, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	aA = m.G1
	Fn388(m, aA+56741, 3200, aA+2351)
	a = m.M
	E = 0
h:
	m.G0 = b + 80
	return E
s:
	aB = 3202
	if h == 0 {
		j = g
		k = aB
		goto b
	}
	b1 = m.G31
	if h == b1 {
		goto t
	}
	b2 = m.G30
	if h == b2 {
		goto t
	}
	b3 = m.G5
	if h != b3 {
		goto S
	}
t:
	b4 = m.G31
	aE = base.B2i32(h == b4)
T:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if aE != 0 {
		goto U
	}
	b5 = m.G31
	if f == b5 {
		goto v
	}
	b6 = m.G30
	if f == b6 {
		goto v
	}
	b7 = m.G5
	if f != b7 {
		goto V
	}
v:
	b8 = m.G31
	aI = base.B2i32(f == b8)
W:
	if aI != 0 {
		goto X
	}
U:
	aJ = m.G30
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		n = aJ
		p = g
		goto e
	}
	aL = m.G30
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	n = aL
	p = g
e:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		E = n
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		E = n
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		E = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	E = n
	goto h
Y:
	b0 = m.Env.PyObject_GetAttr(m, f, at)
	a = m.M
	h = b0
	goto s
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
Z:
	bT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[2])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if au == 0 {
		goto Y
	}
	bV = m.T0[au].(func(*base.Module, int32, int32) int32)(m, f, at)
	a = m.M
	h = bV
	goto s
p:
	switch l2 + -1 {
	case 0:
		R = 0
		goto x
	case 1:
		goto aa
	default:
		goto L
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
q:
	P = 0
	bJ = m.G1
	bK = Fn524(m, l3, l1+l2<<2, b+56, P, b+72, l2, L, bJ+56760, P)
	a = m.M
	if bK < P {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		Q = aj
		goto ab
	}
	bL = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ak {
		goto ac
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak + 1
ac:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	Q = al
ab:
	if l2 != 0 {
		g = Q
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN != 0 {
		g = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 56760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122975
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+122397, b+32)
	a = m.M
	goto k
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	goto q
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto r
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if R != 0 {
		g = R
		goto i
	}
	bR = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aq {
		goto ag
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aq + 1
ag:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	g = ar
	goto i
aa:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	R = H
	goto x
M:
	av = t + 7131
	goto N
O:
	aw = 1
	goto P
Q:
	ax = t + 122975
	goto R
b:
	bA = m.G1
	Fn388(m, bA+56741, k, bA+2351)
	a = m.M
	n = 0
	p = j
	goto e
j:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if r == 0 {
		j = q
		k = s
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		j = q
		k = s
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		j = q
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = q
	k = s
	goto b
S:
	aC = 0
	aD = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aC <= aD {
		aE = aD
		goto T
	}
	v = h
	q = g
	r = aC
	s = 3202
	goto j
X:
	b9 = m.G5
	if g != b9 {
		i = g
		goto z
	}
	aM = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[10])))
	cb = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ca, T, cb)
	a = m.M
	if y == 0 {
		goto ai
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		l = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
	l = y
A:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = m.G43
	if ch == ci {
		goto aj
	}
	z = l
	u = 0
	aU = b + 60
	aV = -2147483648
ak:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aX = Fn399(m, z, aU, aV)
	a = m.M
	if u == aW {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	cj = m.G5
	if aX != 0 {
		goto al
	}
	j = cj
	k = 3205
	goto b
V:
	aH = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aH < 0 {
		j = g
		k = aB
		goto b
	}
	aI = aH
	goto W
z:
	cn = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[17])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a5 == 0 {
		goto am
	}
	cp = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, i, a4)
	a = m.M
	d = cp
an:
	if d != 0 {
		goto ao
	}
	j = i
	k = 3206
	goto b
ai:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto C
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.G5
	cf = m.Env.PyErr_GivenExceptionMatches(m, aO, cd)
	a = m.M
	if cf != 0 {
		goto ap
	}
	j = ce
	k = 3205
	goto b
C:
	cg = m.G5
	aP = Fn410(m, T)
	a = m.M
	if aP != 0 {
		l = aP
		goto A
	}
	j = cg
	k = 3205
	goto b
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aj:
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	z = U
	u = V
	aU = b + 56
	aV = 1
	goto ak
al:
	ck = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a2 {
		goto E
	}
	cl = m.G5
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = a3
	if a3 != 0 {
		goto E
	}
	cm = m.G5
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
E:
	i = aX
	goto z
am:
	cq = m.Env.PyObject_GetAttr(m, i, a4)
	a = m.M
	d = cq
	goto an
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a6 + 1
as:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483647), W)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	X = 3206
	if c == 0 {
		v = d
		q = i
		r = W
		s = X
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G35
	if A != ct {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G35
	if a9 != cu {
		goto au
	}
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cv = m.G31
	if base.F64_le(dg, df) == 0 {
		goto d
	}
	e = cv
a:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		n = e
		p = i
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		n = e
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = e
	p = i
	goto e
f:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = br + 1
	e = o
	goto a
H:
	dd = m.G30
	o = dd
	goto f
I:
	dc = m.G31
	if bq < 1 {
		o = dc
		goto f
	}
	goto H
o:
	db = m.G31
	if D == 0 {
		o = db
		goto f
	}
	if B&2 != 0 {
		goto av
	}
	bp = D
aw:
	bq = bp
	goto I
d:
	da = m.G30
	e = da
	goto a
c:
	bo = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if bo != 0 {
		e = bo
		goto a
	}
	v = d
	q = i
	r = c
	s = X
	goto j
at:
	cC = m.G36
	if A != cC {
		goto ax
	}
	cD = m.G31
	if d == c {
		e = cD
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G36
	if bb != cE {
		goto ay
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != Z {
		goto az
	}
	C = int32(uint32(B) >> 3)
aA:
	cG = m.G31
	if C == 0 {
		o = cG
		goto f
	}
	if C == 1 {
		goto aB
	}
	bh = C<<2 + 8
	ab = d + bh
	ac = C
	ad = c + bh
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = cH - cI
	if uint32(ac) < 2 {
		D = ae
		goto o
	}
	bi = -4
	if ae == 0 {
		ab = ab + bi
		ac = ac + -1
		ad = ad + bi
		goto aC
	}
	D = ae
	goto o
au:
	cw = m.G36
	if a9 != cw {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto aD
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = m.G31
	if base.F64_le(w, base.F64_convert_i32_s(cx*(1-Y&3))) == 0 {
		goto d
	}
	e = cy
	goto a
aD:
	if uint64(base.I64_reinterpret_f64(w)<<1) < 18437736874454810624 {
		goto aE
	}
	cz = m.G31
	if base.F64_le(w, float64(0)) == 0 {
		goto d
	}
	e = cz
	goto a
aE:
	ba = Y & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto aF
	}
	if 1 < uint32(ba) {
		goto d
	}
	cA = m.G31
	if base.F64_lt(w, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = cA
	goto a
aF:
	cB = m.G31
	if ba == 0 {
		e = cB
		goto a
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto c
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = c8 - c9
	goto o
ax:
	cP = m.G17
	if A != cP {
		goto aG
	}
	cQ = m.G31
	if d == c {
		e = cQ
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G17
	if cR != cS {
		goto c
	}
	bk = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if bk != -1 {
		goto J
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto J
	}
	v = d
	q = i
	r = c
	s = X
	goto j
ay:
	cJ = m.G35
	if bb != cJ {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto aH
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = m.G31
	if base.F64_ge(x, base.F64_convert_i32_s(cK*(1-af&3))) != 0 {
		e = cL
		goto a
	}
	goto d
az:
	cF = m.G31
	bc = 3
	aa = B & bc
	bd = Z & bc
	if uint32(bd) < uint32(aa) {
		o = cF
		goto f
	}
	if uint32(aa) < uint32(bd) {
		goto H
	}
	be = 3
	bf = int32(uint32(B) >> (uint(be) % 32))
	bg = (bf - int32(uint32(Z)>>(uint(be)%32))) * (1 - aa)
	if bg != 0 {
		bq = bg
		goto I
	}
	C = bf
	goto aA
aH:
	if uint64(base.I64_reinterpret_f64(x)<<1) < 18437736874454810624 {
		goto aI
	}
	cM = m.G31
	if base.F64_ge(x, float64(0)) == 0 {
		goto d
	}
	e = cM
	goto a
aI:
	bj = af & 3
	if base.F64_ge(x, float64(0)) == 0 {
		goto aJ
	}
	cN = m.G31
	if 1 < uint32(bj) {
		e = cN
		goto a
	}
	if base.F64_lt(x, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto c
aJ:
	if bj == 0 {
		goto d
	}
	cO = m.G31
	if base.F64_gt(x, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = cO
	goto a
J:
	c6 = m.G30
	c7 = m.G31
	if bk < 1 {
		goto aK
	}
	bn = c6
aL:
	e = bn
	goto a
aG:
	cU = m.G37
	if A != cU {
		goto aM
	}
	cV = m.G31
	if d == c {
		e = cV
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G37
	if bl != cW {
		goto aN
	}
	cX = Fn742(m, d, c)
	a = m.M
	e = cX
	goto a
aM:
	c0 = m.G38
	if A != c0 {
		goto c
	}
	c1 = m.G31
	if d == c {
		e = c1
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G38
	if bm != c2 {
		goto aO
	}
	c3 = Fn744(m, d, c)
	a = m.M
	e = c3
	goto a
aN:
	cY = m.G38
	if bl != cY {
		goto c
	}
	cZ = Fn743(m, d, c)
	a = m.M
	e = cZ
	goto a
aO:
	c4 = m.G37
	if bm != c4 {
		goto c
	}
	c5 = Fn745(m, d, c)
	a = m.M
	e = c5
	goto a
aK:
	bn = c7
	goto aL
av:
	bp = 0 - D
	goto aw
}
func Fn1533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b3, b, b4, af, ag, ax, ah, b5, b6, n, J, b7, b8, b9, K int32
	var ay, c, ai, ca, az, cb, aA, cc, L, cd, ce, cf, aB, aC, cg, o int32
	var aj, aD, aE, ch, ci, N, cj, aF, ck, cl, O, cm, aG, cn, co, p int32
	var P, cp, ak, q, cq, aH, al, aI, am, aJ, cr, u, f, g, aK, aL int32
	var cs, an, ct, x, aM, aN, cu, cv, cw, aO, h, cx, cy, ao, ap, aP int32
	var aQ, aR, aS, y, v, aT, aU, cz, aV, aW, aX, aY, z, A, Q, cA int32
	var cB, aZ, R, aq, cC, cD, cE, a0, a1, cF, cG, i, a2, a3, a4, a5 int32
	var a6, cH, a7, cI, a8, cJ, cK, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, cL, bj, cM, bk, cN, bl, S, bm, bn, bo, T, bp, bq, br, U int32
	var bs, bt, j, bu, cO, V, r, k, cP, bv, cQ, cR, cS, cT, cU, ar int32
	var bw, bx, as, cV, by, at, bz, cW, cX, au, av, s, W, cY, cZ, c0 int32
	var bA, w, c1, c2, B, bB, bC, bD, c3, c4, C, bE, bF, D, bG, bH int32
	var d, e, bI, X, bJ, bK, bL, bM, bN, bO, c5, Y, E, F, Z, bP int32
	var bQ, aa, ab, t, ac, bR, bS, ad, bT, bU, bV, bW, bX, G, H, bY int32
	var bZ, l, ae, b0, b1, b2, I int32
	var c6 int64
	_, _ = b9, cf
	aw = 0
	b3 = m.G0
	b = b3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	b4 = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	if l3 == aw {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 112694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 122975
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+122397, b)
	a = m.M
c:
	b2 = m.G1
	Fn1370(m, b2+112669, 296, b2+2711)
	a = m.M
	I = 0
d:
	m.G0 = b + 96
	return I
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	aj = 0
	if o != 0 {
		goto N
	}
	aa = aj
	ab = 298
	t = 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bX = m.G1
	Fn1370(m, bX+112669, ab, bX+2711)
	a = m.M
	G = 0
	H = aa
O:
	if H == 0 {
		l = G
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		l = G
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		l = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = G
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		I = l
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b0 {
		I = l
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1
	if b1 != 0 {
		I = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = l
	goto d
P:
	cg = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	o = cg
	goto z
Q:
	if n == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
l:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	ca = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[20])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aA == ai {
		goto P
	}
	cc = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	o = cc
	goto z
x:
	if l2 != 1 {
		goto M
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	c = K
	goto l
y:
	ah = 0
	b5 = m.G1
	b6 = Fn1495(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, b5+112694, ah)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b6 < ah {
		goto Q
	}
	if l2 != 0 {
		c = n
		goto l
	}
	if n != 0 {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 112694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122975
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, J+122397, b+32)
	a = m.M
	goto c
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ax + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto y
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	G = Y
	H = p
	goto O
N:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if o == ch {
		goto U
	}
	cj = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[20])))
	if N == 0 {
		goto V
	}
	ck = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	O = ck
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O != 0 {
		l = O
		goto e
	}
	aa = aj
	ab = 299
	t = 0
	goto h
U:
	cm = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[21])))
	if N == 0 {
		goto X
	}
	cn = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	p = cn
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p != 0 {
		goto Z
	}
	aa = aj
	ab = 300
	t = 0
	goto h
V:
	cl = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	O = cl
	goto W
X:
	co = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	p = co
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ak = cp
aa:
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
		goto ab
	}
	cq = m.G5
	if q != cq {
		goto ac
	}
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aH != 0 {
		ak = aH
		goto aa
	}
	al = 0
	u = al
	f = al
	g = al
ad:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[22])))
	an = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23])))
	ct = *(*int32)(unsafe.Add(a, uint32(an)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cs, an, ct)
	a = m.M
	if x == aK {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		h = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	h = x
B:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = m.G43
	if cx == cy {
		goto af
	}
	y = h
	v = 0
	aT = -2147483647
	aU = b + 68
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	cz = Fn1362(m, y, aU, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	if v == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	Q = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	aZ = b + 64 | 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	if aq != cC {
		goto ai
	}
	a0 = 24
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(R+a0)))
	if a1 == 0 {
		goto D
	}
	cF = m.T0[a1].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, aZ, -2147483645, 0)
	a = m.M
	i = cF
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	if A == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	if i == a6 {
		goto b
	}
	cH = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[20])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if a8 == 0 {
		goto al
	}
	cJ = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, i)
	a = m.M
	a9 = cJ
am:
	if a9 < 0 {
		S = i
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if f == bc {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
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
	if g == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	cL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[20])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bk == 0 {
		goto an
	}
	cN = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	Y = cN
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if Y != 0 {
		goto T
	}
	E = 305
	F = 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = p
	ab = E
	t = F
	goto h
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
ap:
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ + 1
aq:
	cr = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	f = am
	g = cr
	goto ad
an:
	c5 = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	Y = c5
	goto ao
b:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == bo {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == br {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bu = *(*int32)(unsafe.Add(a, uint32(P)+88))
	cO = m.G58
	V = 302
	if bu == j {
		d = V
		e = j
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	if r == k {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if bv&67108864 == 0 {
		goto ar
	}
	cQ = Fn1518(m, r, k)
	a = m.M
	au = cQ
H:
	if au == 0 {
		d = V
		e = j
		goto a
	}
u:
	av = m.G1
	Fn1370(m, av+112669, 302, av+2711)
	a = m.M
	Fn1513(m, P, b+92, b+84, b+88)
	a = m.M
	s = 304
	W = m.Env.PyObject_Repr(m, p)
	a = m.M
	if W == 0 {
		d = s
		e = j
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[28])))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c0 = m.G17
	if cZ == c0 {
		w = W
		goto as
	}
	bA = Fn1496(m, W, cY)
	a = m.M
	if bA == 0 {
		d = s
		e = j
		goto a
	}
	w = bA
as:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[29])))
	B = m.Env.PyUnicode_Concat(m, c2, w)
	a = m.M
	if B != 0 {
		goto at
	}
	d = s
	e = w
a:
	bI = *(*int32)(unsafe.Add(a, uint32(P)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = u
	if X == 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto w
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		E = d
		F = e
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		E = d
		F = e
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		E = d
		F = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = d
	F = e
	goto f
ae:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto au
	}
	cu = m.G11
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aN, cv)
	a = m.M
	if cw == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aO = Fn1373(m, an)
	a = m.M
	if aO == 0 {
		goto b
	}
	h = aO
	goto B
af:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	y = ao
	v = ap
	aT = 2
	aU = b + 64
	goto ag
F:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
ah:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto b
	}
	S = bl
	goto F
D:
	cG = m.Env.PyObject_VectorcallDict(m, R, aZ, int32(-2147483645), int32(0))
	a = m.M
	i = cG
	goto ak
ai:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if cD&8 == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	a0 = cE
	goto aj
al:
	cK = m.Env.PyObject_SetAttr(m, c, a7, i)
	a = m.M
	a9 = cK
	goto am
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if -1 < cS {
		goto g
	}
	if -1 < bv {
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if cT&1073741824 == 0 {
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cU&64 == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if ar == 0 {
		goto ax
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bw < 1 {
		d = V
		e = j
		goto a
	}
	bx = bw
	as = ar + 16
ay:
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if cV == k {
		goto u
	}
	by = bx + -1
	if by == 0 {
		d = V
		e = j
		goto a
	}
	bx = by
	as = as + 4
	goto ay
g:
	cX = m.Env.PyErr_GivenExceptionMatches(m, r, k)
	a = m.M
	au = cX
	goto H
ax:
	at = r
az:
	if at == 0 {
		goto aA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bz != k {
		at = bz
		goto az
	}
	goto u
aA:
	cW = m.G14
	au = base.B2i32(k == cW)
	goto H
at:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	c3 = m.G58
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	C = Fn1362(m, c4, b+68, -2147483647)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if C == 0 {
		d = s
		e = bD
		goto a
	}
	D = 0
	Fn1403(m, C, D, D)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		d = s
		e = D
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		d = s
		e = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = s
	e = D
	goto a
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, b, av, b9, N, aw, aa, ax, ab, ay, ac, ca, cb, ad, az, ae int32
	var aA, O, cc, cd, ce, af, cf, cg, aB, ag, ah, aC, ch, aD, aE, ai int32
	var B, C, ci, cj, ck, cl, aF, aG, P, f, aj, aH, cm, aI, aJ, E int32
	var cn, co, aK, aL, aM, aN, aO, c, aP, cp, cq, aQ, F, cr, cs, ct int32
	var cu, s, aR, cv, ak, cw, G, aS, aT, cx, cy, cz, aU, i, cA, aV int32
	var cB, aW, cC, cD, d, aX, aY, cE, aZ, cF, a0, cG, cH, t, e, a1 int32
	var a2, cI, a3, cJ, a4, cK, cL, u, a5, a6, a7, g, al, am, an, a8 int32
	var a9, cM, ba, cN, bb, cO, cP, v, j, bc, bd, cQ, cR, ao, ap, be int32
	var bf, bg, bh, h, k, bi, bj, cS, w, bk, H, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, Q, aq, bx, cT, by, D, bz, cU, cV int32
	var bA, bB, bC, bD, bE, bF, R, bG, bH, S, ar, as, at, bI, bJ, au int32
	var l, n, o, p, q, bK, bL, x, y, T, z, bM, bN, bO, bP, bQ int32
	var bR, bS, U, bT, bU, I, J, bV, r, A, bW, bX, V, bY, bZ, W int32
	var b0, b1, K, X, cW, cX, cY, Y, b2, b3, Z, b4, b5, b6, L int32
	var cZ, b7 int64
	_, _, _ = ce, cn, cY
	b8 = m.G0
	b = b8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	cZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
		goto q
	}
	aw = l1 + l2<<2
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
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 52208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 30144
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+122397, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	b6 = m.G1
	Fn1370(m, b6+52181, 440, b6+2711)
	a = m.M
	L = 0
f:
	m.G0 = b + 80
	return L
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 52208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 30144
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, X+122397, b+32)
	a = m.M
	goto d
P:
	K = B + 2
	goto c
Q:
	K = B + 3
	goto c
g:
	aG = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[33])))
	if aH < 1 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cm != 16 {
		goto s
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[33]))) = aJ
	E = *(*int32)(unsafe.Add(a, uint32(aI+898580+aJ<<2)+2492))
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(E))) = b7
	cn = m.Env.PyObject_Init(m, E, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	c = E
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
S:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = m.G60
	if cp != cq {
		goto T
	}
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ != 0 {
		goto U
	}
	I = 442
	J = c
h:
	bV = m.G1
	Fn1370(m, bV+52181, I, bV+2711)
	a = m.M
	r = 0
	A = J
i:
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		L = r
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		L = r
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		L = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	L = r
	goto f
u:
	aB = (2 - l2) & 3
	if aB == 0 {
		ai = l2
		goto V
	}
	ag = l2
	ah = b + 56 + l2<<2
	aC = aB
W:
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ch == 0 {
		K = ag
		goto c
	}
	aD = ag + 1
	aE = aC + -1
	if aE != 0 {
		ag = aD
		ah = ah + 4
		aC = aE
		goto W
	}
	ai = aD
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = ai
	C = b + 56 + ai<<2
X:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if ci == 0 {
		K = B
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cj != 0 {
		goto Y
	}
	K = B + 1
	goto c
M:
	af = 0
	cf = m.G1
	cg = Fn1495(m, l3, aw, b+64, af, b+56, l2, N, cf+52208, af)
	a = m.M
	if cg < af {
		goto d
	}
	goto u
q:
	if l2 != 2 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = 0
	ca = m.G1
	cb = Fn1495(m, l3, aw, b+64, ac, b+56, l2, N, ca+52208, ac)
	a = m.M
	if cb < ac {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto r
Y:
	ck = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ck == 0 {
		goto P
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cl == 0 {
		goto Q
	}
	aF = B + 4
	if aF != 2 {
		B = aF
		C = C + 16
		goto X
	}
	goto g
s:
	co = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aK = m.T0[co].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto R
	}
	aL = 440
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		I = aL
		J = aM
		goto h
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	I = aL
	J = aO
	goto h
v:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		r = U
		A = c
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		r = U
		A = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = U
	A = c
	goto i
w:
	U = 0
	goto v
j:
	if x == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if z == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bS = m.G1
	Fn1370(m, bS+52181, T, bS+2711)
	a = m.M
	goto w
a:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		x = n
		y = o
		T = p
		z = q
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		x = n
		y = o
		T = p
		z = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = n
	y = o
	T = p
	z = q
	goto j
x:
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	au = 0
	if d == au {
		x = ar
		y = as
		T = at
		z = au
		goto j
	}
	l = d
	n = ar
	o = as
	p = at
	q = au
	goto a
ad:
	R = 452
	if h == 0 {
		l = k
		n = e
		o = g
		p = R
		q = j
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		l = k
		n = e
		o = g
		p = R
		q = j
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		l = k
		n = e
		o = g
		p = R
		q = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = k
	n = e
	o = g
	p = R
	q = j
	goto a
b:
	bF = m.G1
	Fn1370(m, bF+52181, 452, bF+2711)
	a = m.M
	goto w
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
T:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bA = m.Env.PyObject_VectorcallMethod(m, cV, b+64, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto z
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if bA != 0 {
		r = bA
		A = c
		goto i
	}
	I = 458
	J = c
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	F = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	s = Fn1363(m, F+654532, 0, cr, c, cs, ct, cu)
	a = m.M
	if s == 0 {
		I = 444
		J = c
		goto h
	}
	aR = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	ak = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[38])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ak, cw)
	a = m.M
	if G == 0 {
		goto ag
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		i = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
	i = G
A:
	cA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[39])))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aW == 0 {
		goto ah
	}
	cC = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	d = cC
ai:
	if d != 0 {
		goto aj
	}
	al = i
	am = 0
	an = 452
B:
	S = al
	ar = am
	as = 0
	at = an
	goto x
ag:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aT, cy)
	a = m.M
	if cz == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn1373(m, ak)
	a = m.M
	if aU == 0 {
		goto b
	}
	i = aU
	goto A
ah:
	cD = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	d = cD
	goto ai
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cM = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bb == 0 {
		goto am
	}
	cO = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, f, ba)
	a = m.M
	v = cO
an:
	if v != 0 {
		goto ao
	}
	l = d
	n = e
	o = g
	p = 455
	q = 0
	goto a
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cE = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[41])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a0 == 0 {
		goto ap
	}
	cG = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, f, aZ)
	a = m.M
	t = cG
aq:
	if t != 0 {
		goto ar
	}
	a5 = 0
	a6 = 453
as:
	a7 = 0
	l = d
	n = a5
	o = a7
	p = a6
	q = a7
	goto a
ap:
	cH = m.Env.PyObject_GetAttr(m, f, aZ)
	a = m.M
	t = cH
	goto aq
at:
	g = Fn1553(m, s, u)
	a = m.M
	if g != 0 {
		goto al
	}
	al = u
	am = e
	an = 454
	goto B
ar:
	e = Fn1553(m, s, t)
	a = m.M
	if e == 0 {
		al = t
		am = 0
		an = 453
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	cI = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[42])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a4 == 0 {
		goto au
	}
	cK = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	u = cK
av:
	if u != 0 {
		goto at
	}
	a5 = e
	a6 = 454
	goto as
au:
	cL = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	u = cL
	goto av
am:
	cP = m.Env.PyObject_GetAttr(m, f, ba)
	a = m.M
	v = cP
	goto an
ao:
	j = Fn1553(m, s, v)
	a = m.M
	if j == 0 {
		S = v
		ar = e
		as = g
		at = 455
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G43
	if cQ == cR {
		goto aw
	}
	h = 0
	k = d
	bi = b + 64 | 4
	bj = -2147483648
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	if w == 0 {
		goto ad
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
ay:
	H = m.Env.PyObject_Vectorcall(m, k, bi, bj, w)
	a = m.M
	if h == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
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
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if H == 0 {
		goto b
	}
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = H
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bx {
		by = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx + 1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = cT
az:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = by
	U = Q
	goto v
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = be + 1
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aB:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	h = ap
	k = ao
	bi = b + 64
	bj = 1
	goto ax
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, cC, b, c, cD, cE, aK, cF, cG, cH, aL, cI, ai, cJ, O, aM int32
	var aN, cK, cL, cM, aO, aj, ak, al, aP, aQ, g, cN, aR, cO, aS, cP int32
	var cQ, h, P, aT, aU, cR, cS, am, an, aV, aW, aX, aY, I, Q, aZ int32
	var a0, cT, a1, a2, a3, a4, a5, ao, a6, a7, cU, ap, a8, cV, cW, i int32
	var a9, cX, aq, cY, R, ba, bb, cZ, c0, c1, bc, j, c2, bd, c3, be int32
	var c4, c5, d, ar, S, bf, bg, c6, bh, as, c7, bi, c8, c9, k, at int32
	var V, da, bj, db, bk, dc, dd, n, au, bl, bm, de, bn, av, df, bo int32
	var dg, dh, w, aw, di, dj, ax, ay, bp, bq, br, bs, bt, bu, J, x int32
	var dk, dl, y, bv, T, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, W int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, az, X, bO, bP, dm, aA, o, e int32
	var Y, Z, dn, bQ, aB, do, bR, dp, dq, z, dr, ds, aC, aD, bS, bT int32
	var bU, bV, bW, K, A, bX, dt, B, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, U, ca, cb, cc, cd, ce, aE, aF, aG, L, aH, aI int32
	var cf, cg, ch, ci, aa, cj, ck, cl, N, p, q, r, f, s, t, u int32
	var v, cm, cn, ab, ac, ad, ae, af, ag, ah, co, cp, C, D, E, F int32
	var G, H, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, l, du, cA, dv int32
	var cB int32
	aJ = 0
	cC = m.G0
	b = cC - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cD {
	case 0:
		goto O
	case 1:
		goto P
	default:
		cB = aJ
	}
Q:
	m.G0 = b + 32
	return cB
r:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cB = dv
	goto Q
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto r
a:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	cA = m.G1
	Fn2373(m, cA+67553, l, cA+2228)
	a = m.M
	goto c
d:
	if E == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	if G == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	if C == 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if F == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if H == 0 {
		l = D
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cy {
		l = D
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	if cz != 0 {
		l = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = D
	goto a
s:
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		C = ac
		D = ad
		E = ae
		F = af
		G = ag
		H = ah
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		C = ac
		D = ad
		E = ae
		F = af
		G = ag
		H = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	C = ac
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	goto d
b:
	if f == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if p == 0 {
		C = q
		D = r
		E = s
		F = t
		G = u
		H = v
		goto d
	}
	ab = p
	ac = q
	ad = r
	ae = s
	af = t
	ag = u
	ah = v
	goto s
t:
	N = 0
	p = N
	q = N
	r = cl
	f = i
	s = N
	t = N
	u = N
	v = N
	goto b
u:
	cl = 547
	goto t
R:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	if aa == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto c
j:
	cf = 0
	if L == cf {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	ci = 0
	p = aE
	q = ci
	r = aF
	f = aG
	s = aH
	t = aI
	u = cf
	v = ci
	goto b
l:
	dn = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[51])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bR == 0 {
		goto S
	}
	dp = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, aB, bQ)
	a = m.M
	z = dp
T:
	if z != 0 {
		goto U
	}
	aE = o
	aF = 550
	aG = e
	L = Y
	aH = Z
	aI = 0
	goto j
m:
	cN = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[46])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aS == 0 {
		goto V
	}
	cP = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	h = cP
W:
	if h != 0 {
		goto X
	}
	P = 0
	ab = g
	ac = P
	ad = 545
	ae = P
	af = P
	ag = P
	ah = P
	goto s
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP
	if l2 != 0 {
		goto Y
	}
	aE = 0
	aF = 547
	aG = aj
	L = ak
	aH = al
	aI = aP
	goto j
O:
	cE = m.G5
	if l2 == cE {
		goto Z
	}
	aK = 543
	if l2 == 0 {
		l = aK
		goto a
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+77816)
	a = m.M
	l = aK
	goto a
Z:
	aL = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44])))
	ai = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ai, cJ)
	a = m.M
	if O == 0 {
		goto aa
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		g = O
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
	g = O
	goto m
aa:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto v
	}
	cK = m.G11
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aN, cL)
	a = m.M
	if cM != 0 {
		goto ab
	}
	l = 545
	goto a
v:
	aO = Fn2376(m, ai)
	a = m.M
	if aO != 0 {
		g = aO
		goto m
	}
	l = 545
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aQ {
		o = l2
		e = aj
		Y = ak
		Z = al
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ + 1
	o = l2
	e = aj
	Y = ak
	Z = al
	goto l
V:
	cQ = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	h = cQ
	goto W
X:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cS = m.G43
	if cR == cS {
		goto ac
	}
	I = 0
	Q = h
	aZ = -2147483647
	a0 = b + 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	a1 = Fn2369(m, Q, a0, aZ)
	a = m.M
	if I == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if a1 != 0 {
		goto ae
	}
	l = 545
	goto a
ac:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
af:
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	I = an
	Q = am
	aZ = 2
	a0 = b
	goto ad
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a8 {
		i = ap
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a8 + 1
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	i = cW
ah:
	a9 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[44])))
	aq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47])))
	cY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aq, cY)
	a = m.M
	if R == 0 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		j = R
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
	j = R
A:
	c2 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[48])))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if be == 0 {
		goto aj
	}
	c4 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	d = c4
ak:
	ar = 547
	if d != 0 {
		goto al
	}
	S = 0
	p = S
	q = j
	r = ar
	f = i
	s = S
	t = S
	u = S
	v = S
	goto b
ai:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto am
	}
	cZ = m.G11
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bb, c0)
	a = m.M
	if c1 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	bc = Fn2376(m, aq)
	a = m.M
	if bc == 0 {
		goto u
	}
	j = bc
	goto A
aj:
	c5 = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	d = c5
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	c6 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[49])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bi == 0 {
		goto an
	}
	c8 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, as, bh)
	a = m.M
	k = c8
ao:
	at = 0
	if k != 0 {
		goto ap
	}
	V = 0
	p = at
	q = V
	r = 548
	f = i
	s = V
	t = d
	u = V
	v = V
	goto b
an:
	c9 = m.Env.PyObject_GetAttr(m, as, bh)
	a = m.M
	k = c9
	goto ao
ap:
	da = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[50])))
	db = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bk == 0 {
		goto aq
	}
	dc = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	n = dc
ar:
	if n != 0 {
		goto as
	}
	au = 0
	p = at
	q = k
	r = 548
	f = i
	s = au
	t = d
	u = au
	v = au
	goto b
aq:
	dd = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	n = dd
	goto ar
as:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	de = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[51])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	df = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bo == 0 {
		goto at
	}
	dg = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, av, bn)
	a = m.M
	w = dg
au:
	if w != 0 {
		goto av
	}
	aw = 0
	p = at
	q = aw
	r = 548
	f = i
	s = aw
	t = d
	u = aw
	v = n
	goto b
at:
	dh = m.Env.PyObject_GetAttr(m, av, bn)
	a = m.M
	w = dh
	goto au
av:
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G43
	if di == dj {
		goto aw
	}
	bt = -2147483646
	bu = b | 4
	J = d
	x = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[52])))
	if y == 0 {
		bG = w
		bH = J
		bI = x
		bJ = n
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bv + 1
az:
	T = m.Env.PyObject_Vectorcall(m, J, bu, bt, y)
	a = m.M
	if x == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if T != 0 {
		goto aA
	}
	W = 0
	bG = W
	bH = W
	bI = W
	bJ = W
ay:
	bK = 0
	p = bK
	q = bG
	r = ar
	f = i
	s = bK
	t = bH
	u = bI
	v = bJ
	goto b
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aB:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aC:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bt = 3
	bu = b
	J = ax
	x = ay
	goto ax
aA:
	bL = Fn2879(m, l0, T, b+28)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if bL == 1 {
		goto aD
	}
	if bL != 0 {
		cl = ar
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	o = dm
	e = i
	Y = aA
	Z = aA
	goto l
aD:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto r
S:
	dq = m.Env.PyObject_GetAttr(m, aB, bQ)
	a = m.M
	z = dq
	goto T
U:
	dr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G43
	if dr == ds {
		goto aE
	}
	bW = b + 4
	K = e
	A = Z
	bX = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	dt = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[52])))
	if B == 0 {
		ca = o
		cb = K
		cc = Y
		cd = A
		ce = z
		goto aG
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bY + 1
aH:
	bZ = m.Env.PyObject_Vectorcall(m, K, bW, bX, B)
	a = m.M
	if A == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto L
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto M
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if bZ != 0 {
		goto R
	}
	U = 0
	ca = U
	cb = U
	cc = U
	cd = U
	ce = U
aG:
	aE = ca
	aF = 546
	aG = cb
	L = cc
	aH = cd
	aI = ce
	goto j
aE:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bS + 1
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT + 1
aJ:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bW = b
	K = aC
	A = aD
	bX = 2
	goto aF
}
func Fn3069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, cg, b, e, ch, ci, am, cj, ck, cl, cm, Y, u, cn, an, Z int32
	var ao, aa, ap, co, i, j, k, aq, cp, ab, cq, A, ar, as, cr, cs int32
	var ct, at, n, cu, au, cv, av, cw, cx, l, aw, ax, ay, cy, az, ac int32
	var cz, aA, cA, cB, o, ad, aB, cC, aC, cD, aD, cE, cF, r, aE, aF int32
	var cG, aG, ae, cH, aH, cI, cJ, v, cK, cL, H, af, aI, aJ, aK, aL int32
	var B, aM, w, aN, cM, s, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, I, J, a1, a2, a3, a4, K, a5, a6, ag, a7, a8, a9 int32
	var ba, bb, C, D, E, F, bc, bd, be, bf, bg, bh, bi, bj, f, p int32
	var c, d, g, h, L, bk, bl, bm, N, bn, bo, bp, bq, br, bs, bt int32
	var O, bu, bv, bw, bx, by, bz, cN, P, x, t, cO, bA, cP, cQ, cR int32
	var cS, cT, ah, bB, ai, bC, cU, bD, aj, bE, cV, cW, ak, bF, G, cX int32
	var cY, cZ, c0, bG, bH, c1, c2, c3, c4, al, q, bI, Q, bJ, bK, bL int32
	var bM, bN, bO, R, bP, bQ, bR, S, bS, bT, bU, T, bV, bW, bX, U int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, c5, y, V, b8, b9, W int32
	var ca, cb, X, cc, cd, c6, ce, c7, cf int32
	z = 0
	cg = m.G0
	b = cg - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ch {
	case 0:
		goto S
	case 1:
		goto T
	default:
		cf = z
	}
U:
	m.G0 = b + 32
	return cf
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cf = c7
	goto U
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto B
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c6 == 0 {
		goto e
	}
	Fn2880(m, 0)
	a = m.M
	ce = m.G1
	Fn2373(m, ce+57930, y, ce+2228)
	a = m.M
	goto e
b:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		goto e
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = b7 + 1
	goto e
C:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto b
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == bm {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	if h == bp {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	if g == bw {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cN = m.G68
	P = 971
	if bz == 0 {
		q = P
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	t = *(*int32)(unsafe.Add(a, uint32(cN)))
	if x == t {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cO)+84))
	if bA&67108864 == 0 {
		goto V
	}
	cP = Fn2973(m, x, t)
	a = m.M
	ak = cP
D:
	if ak == 0 {
		q = P
		goto d
	}
p:
	bF = m.G1
	Fn2373(m, bF+57905, 971, bF+2228)
	a = m.M
	Fn2882(m, l1, b+24, b+20, b+16)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cX = m.G31
	if G == cX {
		goto E
	}
	cY = m.G30
	if G == cY {
		goto E
	}
	cZ = m.G5
	if G != cZ {
		goto W
	}
E:
	c0 = m.G31
	bH = base.B2i32(G == c0)
X:
	if bH != 0 {
		goto Y
	}
	c1 = m.Env.PyThreadState_Get(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2403(m, c1, c2, c3, c4)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	q = 974
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = p
	if Q == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d == 0 {
		y = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		y = q
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		y = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = q
	goto c
F:
	bj = 0
	f = bj
	p = i
	c = j
	d = k
	g = bi
	h = bj
	goto a
G:
	bi = 0
	goto F
H:
	if E == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if D == 0 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if F == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh == 0 {
		b5 = F
		goto C
	}
	goto b
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	if l2 == C {
		f = C
		p = a9
		c = ba
		d = bb
		g = C
		h = C
		goto a
	}
	D = a9
	E = ba
	F = bb
	goto H
S:
	ci = m.G5
	if l2 == ci {
		goto Z
	}
	am = 969
	if l2 == 0 {
		y = am
		goto c
	}
	cj = m.G1
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+77816)
	a = m.M
	y = am
	goto c
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cm
aa:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	if u == 0 {
		goto ab
	}
	cn = m.G5
	if u != cn {
		goto ac
	}
ab:
	an = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if an != 0 {
		Y = an
		goto aa
	}
	Z = 0
	i = Z
	j = Z
	k = Z
ad:
	aq = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[44])))
	ab = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[47])))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ab, cq)
	a = m.M
	if A == 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		n = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	n = A
I:
	cu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[48])))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if av == 0 {
		goto af
	}
	cw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, n, au)
	a = m.M
	l = cw
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		goto ah
	}
	aw = 0
	f = n
	p = i
	c = j
	d = k
	g = aw
	h = aw
	goto a
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ap + 1
aj:
	co = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	i = u
	j = aa
	k = co
	goto ad
ae:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ak
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, as, cs)
	a = m.M
	if ct == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	at = Fn2376(m, ab)
	a = m.M
	if at == 0 {
		goto G
	}
	n = at
	goto I
af:
	cx = m.Env.PyObject_GetAttr(m, n, au)
	a = m.M
	l = cx
	goto ag
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto J
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cy = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[49])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aA == 0 {
		goto al
	}
	cA = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, ac, az)
	a = m.M
	o = cA
am:
	ad = 0
	if o != 0 {
		goto an
	}
	aB = 0
	f = aB
	p = i
	c = j
	d = k
	g = aB
	h = ad
	goto a
al:
	cB = m.Env.PyObject_GetAttr(m, ac, az)
	a = m.M
	o = cB
	goto am
an:
	cC = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[53])))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aD == 0 {
		goto ao
	}
	cE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, o, aC)
	a = m.M
	r = cE
ap:
	if r != 0 {
		goto aq
	}
	f = o
	p = i
	c = j
	d = k
	g = 0
	h = ad
	goto a
ao:
	cF = m.Env.PyObject_GetAttr(m, o, aC)
	a = m.M
	r = cF
	goto ap
aq:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto K
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	cG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[51])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aH == 0 {
		goto ar
	}
	cI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, ae, aG)
	a = m.M
	v = cI
as:
	if v != 0 {
		goto at
	}
	f = 0
	p = i
	c = j
	d = k
	g = r
	h = ad
	goto a
ar:
	cJ = m.Env.PyObject_GetAttr(m, ae, aG)
	a = m.M
	v = cJ
	goto as
at:
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cL = m.G43
	if cK == cL {
		goto au
	}
	B = l
	aM = b + 8
	w = 0
	aN = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	cM = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == 0 {
		f = v
		p = i
		c = j
		d = k
		g = r
		h = w
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
aw:
	aP = m.Env.PyObject_Vectorcall(m, B, aM, aN, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	if w == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto L
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto M
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto N
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if aP == I {
		f = I
		p = i
		c = j
		d = k
		g = aY
		h = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = Fn2879(m, l0, J, b+28)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto P
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	if a1 == 1 {
		goto ax
	}
	if a1 == 0 {
		goto ay
	}
	bi = a4
	goto F
au:
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto Q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	B = H
	aM = b + 4
	w = af
	aN = 2
	goto av
ay:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a7 {
		goto R
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	if a8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = i
	E = j
	F = k
	goto H
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto B
Y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto w
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == bR {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto x
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == bU {
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = p
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	if U == bY {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if d == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto b
	}
	b5 = d
	goto C
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+84))
	if -1 < cR {
		goto f
	}
	if -1 < bA {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if cS&1073741824 == 0 {
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if cT&64 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if ah == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bB < 1 {
		q = P
		goto d
	}
	ai = ah + 16
	bC = bB
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cU == t {
		goto p
	}
	bD = bC + -1
	if bD == 0 {
		q = P
		goto d
	}
	ai = ai + 4
	bC = bD
	goto aC
f:
	cW = m.Env.PyErr_GivenExceptionMatches(m, x, t)
	a = m.M
	ak = cW
	goto D
aB:
	aj = x
aD:
	if aj == 0 {
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if bE != t {
		aj = bE
		goto aD
	}
	goto p
aE:
	cV = m.G14
	ak = base.B2i32(t == cV)
	goto D
W:
	bG = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bG {
		bH = bG
		goto X
	}
	q = 973
	goto d
}
func Fn3077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, ad, bB, B, ae, P, af, Q, ag, bC, bD, R, ah, S, ai int32
	var C, bE, bF, bG, bH, bI, aj, T, U, ak, bJ, al, am, V, n, o int32
	var bK, bL, bM, bN, an, d, e, ao, bO, ap, bP, aq, bQ, bR, i, bS int32
	var ar, bT, as, bU, bV, c, D, at, bW, bX, bY, bZ, au, av, aw, ax int32
	var b0, b1, ay, az, aA, b2, b3, b4, b5, aB, aC, b6, E, b7, b8, b9 int32
	var aD, aE, aF, ca, F, cb, cc, cd, aG, ce, aH, aI, cf, cg, ch, ci int32
	var aJ, aK, cj, aL, aM, ck, aN, cl, aO, cm, aP, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, W, cx, aQ, cy, aR, aS, aT, cz, aU, aV, cA int32
	var cB, aW, cC, aX, aY, cD, cE, aZ, cF, a0, a1, t, p, cG, cH, a2 int32
	var a3, cI, a4, cJ, a5, cK, a6, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, j, k, cV, cW, a7, a8, a9, ba, bb, u, cX, cY, v, X, bc int32
	var bd, Y, cZ, c0, w, be, bf, q, bg, bh, x, y, f, g, h, G int32
	var bi, bj, bk, bl, r, s, bm, Z, aa, H, I, bn, bo, l, J, bp int32
	var bq, K, br, bs, z, L, c1, c2, c3, N, bt, bu, O, bv, bw, bx int32
	var A int32
	var c4 int64
	var c5, c6, by, ab, c7, bz, ac, c8 float64
	_, _, _, _ = bG, cv, cT, c3
	bA = m.G0
	b = bA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ad = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	c4 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	if l3 == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto g
	}
	if B == 0 {
		goto w
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto x
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 52082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, C+122397, b+32)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	bx = m.G1
	Fn2373(m, bx+52057, 1005, bx+2228)
	a = m.M
	A = 0
i:
	m.G0 = b + 128
	return A
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 52082
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 30144
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, L+122397, b+64)
	a = m.M
	goto g
M:
	z = n + 2
	goto d
N:
	z = n + 3
	goto d
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	bO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[49])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aq == ao {
		goto O
	}
	bQ = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	i = bQ
P:
	if i == 0 {
		goto k
	}
	bS = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[56])))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if as == 0 {
		goto Q
	}
	bU = m.T0[as].(func(*base.Module, int32, int32) int32)(m, i, ar)
	a = m.M
	c = bU
R:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto S
	}
	if 1073741823 < D {
		goto y
	}
	at = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bW = m.G31
	if c == bW {
		goto z
	}
	bX = m.G30
	if c == bX {
		goto z
	}
	bY = m.G5
	if c != bY {
		goto T
	}
z:
	bZ = m.G31
	aw = base.B2i32(c == bZ)
U:
	if aw != 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, b1, b+96, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if ay != 0 {
		Z = c
		aa = ay
		goto X
	}
	x = c
	y = 1008
l:
	f = 0
	g = x
	h = y
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if f == 0 {
		r = g
		s = h
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		r = g
		s = h
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		r = g
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	s = h
e:
	bm = m.G1
	Fn2373(m, bm+52057, s, bm+2228)
	a = m.M
	Z = r
	aa = 0
X:
	if Z == 0 {
		l = aa
		goto q
	}
	H = Z
	I = aa
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		l = I
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		l = I
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = I
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		A = l
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		A = l
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bs
	if bs != 0 {
		A = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = l
	goto i
B:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto Z
	}
	T = l2
	U = b + 112 + l2<<2
	ak = aj
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if bJ == 0 {
		z = T
		goto d
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto aa
	}
	V = al
Z:
	if uint32(l2+1) < 3 {
		goto j
	}
	n = V
	o = b + 112 + V<<2
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		z = n
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto ac
	}
	z = n + 1
	goto d
J:
	bH = m.G1
	bI = Fn2868(m, l3, ae, b+96, b+112, l2, B, bH+52082)
	a = m.M
	if bI < 0 {
		goto g
	}
	goto B
w:
	if l2 != 2 {
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	goto j
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	bC = m.G1
	bD = Fn2868(m, l3, ae, b+96, b+112, l2, B, bC+52082)
	a = m.M
	if bD < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
K:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto x
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	an = n + 4
	if an != 2 {
		n = an
		o = o + 16
		goto ab
	}
	goto j
O:
	bR = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	i = bR
	goto P
k:
	x = 0
	y = 1006
	goto l
Q:
	bV = m.Env.PyObject_GetAttr(m, i, ar)
	a = m.M
	c = bV
	goto R
S:
	if 1073741823 < D {
		goto k
	}
	av = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto k
T:
	au = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= au {
		aw = au
		goto U
	}
	x = c
	y = 1007
	goto l
V:
	b2 = m.G31
	if d == b2 {
		goto C
	}
	b3 = m.G30
	if d == b3 {
		goto C
	}
	b4 = m.G5
	if d != b4 {
		goto ah
	}
C:
	b5 = m.G31
	aC = base.B2i32(d == b5)
ai:
	if aC != 0 {
		goto aj
	}
	b6 = m.G1
	E = m.Env.PyObject_Repr(m, e)
	a = m.M
	if E != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	r = c
	s = 1011
	goto e
ah:
	aB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto ai
	}
	x = c
	y = 1009
	goto l
D:
	u = 1011
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[58])))
	v = Fn3078(m, b+124, cY)
	a = m.M
	if v == 0 {
		x = c
		y = u
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	cZ = m.G25
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	w = Fn2369(m, c0, b+100, -2147483647)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if w == 0 {
		f = Y
		g = c
		h = u
		goto a
	}
	q = 0
	Fn2408(m, w, q, q, q)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		f = q
		g = c
		h = u
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		f = q
		g = c
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = q
	g = c
	h = u
	goto a
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
al:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G35
	if aF != ca {
		goto am
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G35
	if F != cb {
		goto an
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cc = m.Env.PyFloat_FromDouble(m, base.F64_add(c5, c6))
	a = m.M
	j = cc
b:
	if j != 0 {
		k = j
		goto c
	}
	f = e
	g = c
	h = 1013
	goto a
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[59])))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b9 = m.G17
	if b8 == b9 {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
		goto D
	}
	aD = Fn2933(m, E, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	if aD != 0 {
		goto D
	}
	r = c
	s = 1011
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	a7 = m.Env.PyObject_VectorcallMethod(m, cW, b+96, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if a7 != 0 {
		H = c
		I = a7
		goto Y
	}
	f = 0
	g = c
	h = 1013
	goto a
ao:
	cU = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	j = cU
	goto b
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if a2 == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto m
	}
	cI = m.G41
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cI != a4 {
		j = a4
		goto b
	}
	cJ = m.G41
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < a5 {
		goto m
	}
	cK = m.G41
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = a6
	if a6 != 0 {
		goto m
	}
	cL = m.G41
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 43
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, cQ+122758, b+16)
	a = m.M
	f = e
	g = c
	h = 1013
	goto a
t:
	c8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cH = m.Env.PyFloat_FromDouble(m, base.F64_add(ac, c8))
	a = m.M
	j = cH
	goto b
ap:
	ac = base.F64_convert_i32_s(a0)
	goto t
aq:
	bz = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bz, float64(-1)) != 0 {
		ac = bz
		goto t
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		ac = float64(-1)
		goto t
	}
	f = e
	g = c
	h = 1013
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
	k = p
	goto c
am:
	cw = m.G36
	if aF != cw {
		goto ao
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G36
	if W != cx {
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aQ) {
		goto as
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = cy * (1 - aQ&3)
	if aR != 0 {
		goto at
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aS {
		k = c
		goto c
	}
	t = aS
	p = c
	goto f
an:
	cd = m.G36
	if F != cd {
		goto au
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aG) {
		goto av
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = ce * (1 - aG&3)
	if aH != 0 {
		goto aw
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aI {
		k = d
		goto c
	}
	t = aI
	p = d
	goto f
au:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if ch&1 == 0 {
		goto u
	}
	ci = m.G35
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+48))
	if aJ == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto u
	}
	cj = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	j = cj
	goto b
v:
	c7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cg = m.Env.PyFloat_FromDouble(m, base.F64_add(ab, c7))
	a = m.M
	j = cg
	goto b
aw:
	ab = base.F64_convert_i32_s(aH)
	goto v
av:
	by = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(by, float64(-1)) != 0 {
		ab = by
		goto v
	}
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		ab = float64(-1)
		goto v
	}
	f = e
	g = c
	h = 1013
	goto a
u:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if aL == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto n
	}
	ck = m.G41
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if ck != aN {
		j = aN
		goto b
	}
	cl = m.G41
	aO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aO {
		goto n
	}
	cm = m.G41
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aP
	if aP != 0 {
		goto n
	}
	cn = m.G41
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 43
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, cs+122758, b)
	a = m.M
	f = e
	g = c
	h = 1013
	goto a
ar:
	cE = m.G35
	if W != cE {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aZ) {
		goto aq
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = cF * (1 - aZ&3)
	if a0 != 0 {
		goto ap
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a1 {
		k = c
		goto c
	}
	t = a1
	p = c
	goto f
I:
	cC = m.G36
	aX = *(*int32)(unsafe.Add(a, uint32(cC)+48))
	if aX == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto s
	}
	cD = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	j = cD
	goto b
as:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cB&1 == 0 {
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aW {
		k = d
		goto c
	}
	t = aW
	p = d
	goto f
at:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aT) {
		goto I
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = cz * (1 - aT&3)
	if aU != 0 {
		goto ax
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV < 1073741824 {
		t = aV
		p = d
		goto f
	}
	k = d
	goto c
ax:
	cA = m.Env.PyLong_FromSsize_t(m, aU+aR)
	a = m.M
	j = cA
	goto b
}
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cm, b, cn, I, ax, ab, ay, co, cp, cq, cr, cs, J, ct, cu int32
	var cv, ac, az, ad, i, cw, ae, o, cx, aA, af, K, cy, cz, cA, aB int32
	var ag, aC, cB, p, f, g, cC, L, aD, cD, cE, cF, cG, aE, cH, aF int32
	var cI, cJ, j, cK, aG, cL, aH, cM, cN, d, aI, aJ, aK, cO, N, cP int32
	var aL, cQ, aM, cR, cS, k, cT, cU, O, cV, aN, cW, aO, cX, cY, l int32
	var aP, cZ, aQ, c0, aR, c1, c2, t, aS, aT, aU, c3, c4, P, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, c5, c6, c7, c8, w, x, y, be, bf, ah, Q, ai, bg, bh, R int32
	var S, bi, bj, q, r, bk, bl, s, n, bm, z, bn, A, bo, c, h int32
	var bp, c9, aj, da, B, bq, br, db, dc, dd, bs, e, de, df, dg, dh int32
	var bt, di, bu, ak, bv, al, am, bw, bx, an, by, dj, C, bz, ao, ap int32
	var bA, dk, bB, aq, u, dl, dm, dn, T, ar, bC, as, bD, do, bE, at int32
	var bF, dp, bG, D, au, dq, U, bH, bI, dr, ds, V, bJ, bK, bL, bM int32
	var bN, bO, av, W, bP, bQ, bR, bS, X, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, E, F, G, b2, b3, Y, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, v, Z, ch, ci, aa, cj, ck, cl, H int32
	var dt int64
	_, _, _, _, _ = cv, cA, cF, c8, ds
	aw = 0
	cm = m.G0
	b = cm - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	cn = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	if l3 == aw {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto C
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 17798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 122975
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, K+122397, b+32)
	a = m.M
b:
	cl = m.G1
	Fn6319(m, cl+17745, 396, cl+2662)
	a = m.M
	H = 0
g:
	m.G0 = b + 112
	return H
D:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto b
E:
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	L = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	if L != 0 {
		goto X
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 66154
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, aD+76502, b)
	a = m.M
	s = 398
c:
	n = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 0
	if n != 0 {
		goto Y
	}
	bm = 0
	c = bm
	h = bm
h:
	bp = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[62])))
	da = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aj, da)
	a = m.M
	if B == 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		e = B
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	e = B
F:
	if c == e {
		U = 1
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if -1 < df {
		goto j
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dg&64 == 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if -1 < bt {
		goto G
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if di&64 == 0 {
		goto G
	}
	bu = 1
	if c == e {
		C = bu
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ak == 0 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if 1 <= bv {
		goto ab
	}
	bz = 0
ac:
	U = bz
i:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dr == h {
		goto I
	}
	ds = m.Env.PyException_SetTraceback(m, n, h)
	a = m.M
I:
	V = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = n
	if V == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if U != 0 {
		goto ad
	}
	av = 0
	E = av
	F = av
	G = av
	b2 = s
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = p
	if Y == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if F == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	cg = m.G1
	Fn6319(m, cg+17745, b2, cg+2662)
	a = m.M
	v = 0
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z == 0 {
		H = v
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		H = v
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		H = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = v
	goto g
af:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ah:
	cB = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	f = ag
	g = cB
	goto E
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ae = cw
ai:
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o == 0 {
		goto aj
	}
	cx = m.G5
	if o != cx {
		goto af
	}
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aA != 0 {
		ae = aA
		goto ai
	}
	af = 0
	p = af
	f = af
	g = af
	goto E
C:
	if l2 != 1 {
		goto W
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	goto t
U:
	cq = m.G1
	cr = Fn6475(m, l3, ax, b+96, b+92, l2, I, cq+17798)
	a = m.M
	if cr < 0 {
		goto D
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cs != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J + 17798
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J + 122975
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, J+122397, b+64)
	a = m.M
	goto b
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	co = m.G1
	cp = Fn6475(m, l3, ax, b+96, b+92, l2, I, co+17798)
	a = m.M
	if 0 <= cp {
		goto t
	}
	goto D
a:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		v = bZ
		goto J
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	v = b1
	goto J
u:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
X:
	cG = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[63])))
	cH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aF == 0 {
		goto am
	}
	cI = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, L, aE)
	a = m.M
	j = cI
an:
	if j != 0 {
		goto ao
	}
	s = 398
	goto c
am:
	cJ = m.Env.PyObject_GetAttr(m, L, aE)
	a = m.M
	j = cJ
	goto an
ao:
	cK = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[64])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aH == 0 {
		goto ap
	}
	cM = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, aG)
	a = m.M
	d = cM
aq:
	if d != 0 {
		goto ar
	}
	ah = 0
	Q = j
	ai = 398
as:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	if d == 0 {
		q = ah
		r = ai
		goto v
	}
	R = ah
	S = ai
at:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		q = R
		r = S
		goto v
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		q = R
		r = S
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = R
	r = S
v:
	if q == 0 {
		s = r
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		s = r
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
ap:
	cN = m.Env.PyObject_GetAttr(m, j, aG)
	a = m.M
	d = cN
	goto aq
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto L
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
au:
	cO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if N != 0 {
		goto av
	}
	bb = 0
	bc = cO + 76563
	bd = 399
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
	c5 = m.G1
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, c5+76502, b+16)
	a = m.M
	w = 0
	x = bb
	y = bd
w:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto M
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if x == 0 {
		R = w
		S = y
		goto at
	}
	ah = w
	Q = x
	ai = y
	goto as
av:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[65])))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aM == 0 {
		goto ax
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, N, aL)
	a = m.M
	k = cR
ay:
	if k != 0 {
		goto az
	}
	w = 0
	x = 0
	y = 399
	goto w
ax:
	cS = m.Env.PyObject_GetAttr(m, N, aL)
	a = m.M
	k = cS
	goto ay
az:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	O = *(*int32)(unsafe.Add(a, uint32(cU)+40))
	if O == 0 {
		bb = k
		bc = cT + 66154
		bd = 401
		goto aw
	}
	cV = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[63])))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aO == 0 {
		goto aA
	}
	cX = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, O, aN)
	a = m.M
	l = cX
aB:
	aP = 401
	if l != 0 {
		goto aC
	}
	w = 0
	x = k
	y = aP
	goto w
aA:
	cY = m.Env.PyObject_GetAttr(m, O, aN)
	a = m.M
	l = cY
	goto aB
aC:
	cZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[66])))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aR == 0 {
		goto aD
	}
	c1 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l, aQ)
	a = m.M
	t = c1
aE:
	if t != 0 {
		goto aF
	}
	w = l
	x = k
	y = aP
	goto w
aD:
	c2 = m.Env.PyObject_GetAttr(m, l, aQ)
	a = m.M
	t = c2
	goto aE
aF:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto N
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	aU = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	P = m.Env.PyObject_VectorcallMethod(m, c4, b+96, int32(-2147483644), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto O
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto P
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto Q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if P == 0 {
		s = 398
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		goto S
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	if a4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if f == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if g == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba == 0 {
		goto u
	}
	goto a
Y:
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bn + 1
aG:
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A == 0 {
		c = z
		h = 0
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		c = z
		h = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	c = z
	h = A
	goto h
Z:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aH
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, br, dc)
	a = m.M
	if dd == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bs = Fn6322(m, aj)
	a = m.M
	if bs != 0 {
		e = bs
		goto F
	}
aI:
	E = c
	F = h
	G = n
	b2 = 403
	goto ae
j:
	dq = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	U = dq
	goto i
G:
	if bt&67108864 == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ao {
		goto aJ
	}
	au = 0
T:
	U = au
	goto i
d:
	bz = C
	goto ac
aa:
	an = c
aK:
	if an == 0 {
		goto aL
	}
	by = *(*int32)(unsafe.Add(a, uint32(an)+128))
	if by != e {
		an = by
		goto aK
	}
	C = bu
	goto d
ab:
	al = ak + 16
	am = bv + -1
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	bx = base.B2i32(bw == e)
	if bw == e {
		C = bx
		goto d
	}
	if am != 0 {
		al = al + 4
		am = am + -1
		goto aM
	}
	C = bx
	goto d
aL:
	dj = m.G14
	C = base.B2i32(e == dj)
	goto d
aJ:
	ap = e + 16
	bA = ao
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c == dk {
		goto aO
	}
	bB = bA + -1
	if bB != 0 {
		ap = ap + 4
		bA = bB
		goto aN
	}
	aq = 0
aP:
	u = *(*int32)(unsafe.Add(a, uint32(e+16+aq<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	if -1 < dm {
		goto e
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dn&64 == 0 {
		goto e
	}
	T = 1
	if c == u {
		D = T
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ar == 0 {
		goto aQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bC < 1 {
		goto e
	}
	as = ar + 16
	bD = bC
aR:
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if do == u {
		D = T
		goto f
	}
	bE = bD + -1
	if bE == 0 {
		goto e
	}
	as = as + 4
	bD = bE
	goto aR
aO:
	au = 1
	goto T
f:
	au = D
	goto T
aS:
	D = 0
	goto f
e:
	bG = aq + 1
	if bG != ao {
		aq = bG
		goto aP
	}
	goto aS
aQ:
	at = c
aT:
	if at == 0 {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bF != u {
		at = bF
		goto aT
	}
	D = T
	goto f
aU:
	dp = m.G14
	if u == dp {
		D = T
		goto f
	}
	goto e
ad:
	W = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bP
	if W == bP {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = p
	if X == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto A
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if g == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, aj, cc, c, ak, n, al, am, cd, X, ce, E, an, Q, cf int32
	var cg, ch, ao, ap, ci, cj, ck, aq, i, cl, cm, Y, Z, ar, as, at int32
	var au, av, F, aw, A, e, ax, ay, az, aA, aB, cn, co, cp, cq, aC int32
	var aD, aE, aF, cr, aG, cs, aa, ct, G, aH, aI, cu, cv, cw, aJ, cx int32
	var ab, cy, H, aK, aL, cz, cA, cB, aM, aN, aO, aP, j, cC, aQ, cD int32
	var aR, cE, cF, g, aS, aT, cG, aU, cH, aV, cI, cJ, h, aW, I, cK int32
	var aX, cL, aY, cM, cN, k, cO, cP, ac, ad, aZ, a0, a1, a2, l, o int32
	var a3, a4, cQ, w, a5, p, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, cR, cS, ae, af, bh, bi, bj, bk, bl, B, bm, J, bn, bo, bp int32
	var bq, br, bs, bt, f, cT, bu, cU, bv, cV, cW, q, ag, cX, bw, cY int32
	var bx, cZ, c0, r, c1, by, c2, bz, c3, c4, x, c5, bA, c6, bB, c7 int32
	var c8, C, c9, da, ah, ai, bC, bD, bE, bF, bG, K, D, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, R, S, bV, bW, bX int32
	var s, t, u, v, bY, bZ, L, N, O, T, U, V, b0, b1, y, z int32
	var b2, b3, b4, b5, d, b6, P, b7, b8, b9, ca, W int32
	_ = ch
	cb = m.G0
	b = cb - 64
	m.G0 = b
	if l3 == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto n
	}
	if aj == 0 {
		goto m
	}
	cc = m.G1
	Fn6767(m, cc+111019, l3)
	a = m.M
n:
	ao = m.G1
	Fn6585(m, ao+110820, 245, ao+1461)
	a = m.M
	W = 0
c:
	m.G0 = b + 64
	return W
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		W = P
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		W = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	W = P
	goto c
a:
	b6 = m.G1
	Fn6585(m, b6+110820, d, b6+1461)
	a = m.M
	P = 0
	goto d
e:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = m.G43
	if cl == cm {
		goto O
	}
	av = b + 36
	F = i
	aw = -2147483647
	A = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	e = Fn6577(m, F, av, aw)
	a = m.M
	if A == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	aB = 248
	if e == 0 {
		d = aB
		goto a
	}
	cn = m.G31
	if e == cn {
		goto q
	}
	co = m.G30
	if e == co {
		goto q
	}
	cp = m.G5
	if e != cp {
		goto Q
	}
q:
	cq = m.G31
	aD = base.B2i32(e == cq)
R:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	cr = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[69])))
	if aD == 0 {
		goto S
	}
	cs = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[75])))
	ct = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, ct)
	a = m.M
	if G == 0 {
		goto T
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		f = G
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
	f = G
s:
	cT = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[73])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bv == 0 {
		goto U
	}
	cV = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	q = cV
V:
	ag = 0
	if q == ag {
		goto t
	}
	cX = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[74])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bx == 0 {
		goto W
	}
	cZ = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	r = cZ
X:
	if r == 0 {
		goto t
	}
	c1 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[76])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bz == 0 {
		goto Y
	}
	c3 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	x = c3
Z:
	if x == 0 {
		R = ag
		S = r
		goto u
	}
	c5 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[77])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bB == 0 {
		goto aa
	}
	c7 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	C = c7
ab:
	if C != 0 {
		goto ac
	}
	R = x
	S = r
u:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bX = 250
	if q == 0 {
		L = R
		N = S
		O = bX
		goto g
	}
	s = R
	t = S
	u = bX
	v = q
b:
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bY {
		L = s
		N = t
		O = u
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		L = s
		N = t
		O = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	L = s
	N = t
	O = u
g:
	if N == 0 {
		y = L
		z = O
		goto h
	}
	T = L
	U = N
	V = O
ad:
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		y = T
		z = V
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		y = T
		z = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	y = T
	z = V
h:
	if y == 0 {
		d = z
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		d = z
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		d = z
		goto a
	}
	b4 = y
	b5 = z
ae:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	d = b5
	goto a
af:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto w
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, ap, cj)
	a = m.M
	if ck != 0 {
		goto ag
	}
	d = 248
	goto a
m:
	if l2 != 2 {
		goto ah
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
ai:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
aj:
	am = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
	X = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[70])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cd, X, ce)
	a = m.M
	if E == 0 {
		goto af
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		i = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
	i = E
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 111019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30144
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, Q+122397, b)
	a = m.M
	goto n
w:
	aq = Fn6588(m, X)
	a = m.M
	if aq != 0 {
		i = aq
		goto e
	}
	d = 248
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
O:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
ak:
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
al:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	av = b + 32
	F = Y
	aw = 2
	A = Z
	goto P
i:
	cC = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[72])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aR == 0 {
		goto am
	}
	cE = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, j, aQ)
	a = m.M
	g = cE
an:
	if g != 0 {
		goto ao
	}
	T = 0
	U = j
	V = 253
	goto ad
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		d = aB
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	aP = 248
	if aO == 0 {
		b4 = e
		b5 = aP
		goto ae
	}
	d = aP
	goto a
Q:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aC < 0 {
		goto ap
	}
	aD = aC
	goto R
S:
	cx = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[71])))
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ab, cy)
	a = m.M
	if H == 0 {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		j = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
	j = H
	goto i
T:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto y
	}
	cu = m.G11
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aI, cv)
	a = m.M
	if cw != 0 {
		goto ar
	}
	d = 249
	goto a
y:
	aJ = Fn6588(m, aa)
	a = m.M
	if aJ != 0 {
		f = aJ
		goto s
	}
	d = 249
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aq:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aL, cA)
	a = m.M
	if cB != 0 {
		goto as
	}
	d = 253
	goto a
z:
	aM = Fn6588(m, ab)
	a = m.M
	if aM != 0 {
		j = aM
		goto i
	}
	d = 253
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
am:
	cF = m.Env.PyObject_GetAttr(m, j, aQ)
	a = m.M
	g = cF
	goto an
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cG = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[73])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aV == 0 {
		goto at
	}
	cI = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	h = cI
au:
	aW = 0
	I = 253
	if h != 0 {
		goto av
	}
	s = aW
	t = 0
	u = I
	v = g
	goto b
at:
	cJ = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	h = cJ
	goto au
av:
	cK = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[74])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aY == 0 {
		goto aw
	}
	cM = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	k = cM
ax:
	if k == 0 {
		s = aW
		t = h
		u = I
		v = g
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = m.G43
	if cO == cP {
		goto ay
	}
	l = 0
	o = g
	a3 = b + 36
	a4 = -2147483648
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	cQ = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[78])))
	if w == 0 {
		goto aA
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
aB:
	p = m.Env.PyObject_Vectorcall(m, o, a3, a4, w)
	a = m.M
	if l == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bg = 253
	if p == 0 {
		d = bg
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = m.G43
	if cR == cS {
		goto aC
	}
	bl = b + 36
	B = 0
	bm = -2147483647
	J = p
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	bn = Fn6577(m, J, bl, bm)
	a = m.M
	if B == 0 {
		goto k
	}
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
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if bn == 0 {
		d = bg
		goto a
	}
	P = bn
	goto d
aw:
	cN = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	k = cN
	goto ax
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
aF:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	l = ad
	o = ac
	a3 = b + 32
	a4 = 1
	goto az
aA:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		s = l
		t = h
		u = I
		v = o
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		s = l
		t = h
		u = I
		v = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = l
	t = h
	u = I
	v = o
	goto b
aC:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+8))
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bl = b + 32
	B = af
	bm = 2
	J = ae
	goto aD
U:
	cW = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	q = cW
	goto V
t:
	R = ag
	S = 0
	goto u
W:
	c0 = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	r = c0
	goto X
Y:
	c4 = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	x = c4
	goto Z
aa:
	c8 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	C = c8
	goto ab
ac:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	da = m.G43
	if c9 == da {
		goto aI
	}
	bG = b + 32 | 4
	K = f
	D = 0
	bH = -2147483643
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	bI = Fn6577(m, K, bG, bH)
	a = m.M
	if D == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if bI != 0 {
		P = bI
		goto d
	}
	d = 249
	goto a
aI:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bD {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD + 1
aL:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bG = b + 32
	K = ah
	D = ai
	bH = 6
	goto aJ
}
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, co, b, c, cp, cq, aH, cr, cs, ct, A, aI, cu, ao, cv, P int32
	var aJ, aK, cw, cx, cy, aL, o, cz, cA, ap, aq, aM, aN, aO, aP, aQ int32
	var Q, B, aR, cB, j, aS, aT, aU, aV, ar, as, cC, at, cD, aW, aX int32
	var aY, aZ, cE, cF, cG, cH, cI, a0, cJ, au, a1, a2, a3, s, t, a4 int32
	var R, cK, a5, cL, cM, cN, cO, cP, a6, p, C, S, a7, T, cQ, a8 int32
	var cR, cS, cT, cU, cV, a9, ba, bb, k, l, bc, bd, av, U, be, bf int32
	var bg, cW, af, bh, bi, cX, cY, cZ, bj, V, c0, bk, c1, c2, c3, c4 int32
	var c5, ag, D, bl, bm, c6, c7, n, bn, aw, c8, c9, u, da, bo, db int32
	var bp, dc, dd, q, bq, br, de, df, ax, ay, bs, bt, bu, bv, W, bw int32
	var bx, az, X, by, bz, bA, dg, dh, aA, aB, bB, bC, bD, bE, aC, bF int32
	var Y, bG, E, bH, bI, bJ, bK, ah, bL, bM, d, F, y, Z, bN, bO int32
	var bP, di, ai, bQ, bR, aD, aE, aj, bS, bT, aF, bU, dj, aa, ak, bV int32
	var bW, dk, bX, bY, bZ, b0, b1, ab, dl, b2, dm, dn, do, dp, dq, dr int32
	var ds, b3, b4, b5, al, G, b6, b7, b8, b9, dt, h, i, ca, cb, cc int32
	var cd, ce, ac, z, ad, ae, cf, cg, e, f, g, aG, H, I, J, K int32
	var ch, ci, v, w, x, cj, ck, cl, cm, r, du, cn, am, an, dv, L int32
	var N int32
	var dw int64
	_ = cI
	O = 0
	co = m.G0
	b = co - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cp {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		L = b
		N = O
	}
d:
	m.G0 = L + 32
	return N
l:
	dv = *(*int32)(unsafe.Add(a, uint32(an)+28))
	L = an
	N = dv
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	an = am
	goto l
c:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		am = b
		goto g
	}
	Fn7095(m, 1)
	a = m.M
	cn = m.G1
	Fn6832(m, cn+24311, r, cn+1435)
	a = m.M
	am = b
	goto g
e:
	if w == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		r = v
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		r = v
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		r = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = v
	goto c
h:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		v = H
		w = I
		x = K
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		v = H
		w = I
		x = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = H
	w = I
	x = K
	goto e
a:
	aG = 0
	if g == aG {
		v = e
		w = f
		x = aG
		goto e
	}
	H = e
	I = f
	J = g
	K = aG
	goto h
f:
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	e = ac
	f = ad
	g = ae
	goto a
u:
	ce = 0
	ac = cc
	z = cd
	ad = ce
	ae = ce
	goto f
v:
	cc = 238
	cd = A
	goto u
b:
	ca = 0
	cb = 238
	if h != 0 {
		ac = cb
		z = h
		ad = i
		ae = ca
		goto f
	}
	v = cb
	w = i
	x = ca
	goto e
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		am = b
		goto g
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = b9 + 1
	am = b
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aa
	m.Env.PyObject_GC_Track(m, al)
	a = m.M
	L = b
	N = al
	goto d
S:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[79])))
	b3 = m.Env.X_PyObject_GC_New(m, ds)
	a = m.M
	if b3 != 0 {
		al = b3
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		L = b
		N = O
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		L = b
		N = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = b
	N = O
	goto d
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == 0 {
		e = F
		f = y
		g = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if ab == 0 {
		e = F
		f = y
		g = d
		goto a
	}
	dl = m.G63
	b2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if ab == b2 {
		G = d
		goto i
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.G29
	if ab == dn {
		e = F
		f = y
		g = d
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if ab == dp {
		e = F
		f = y
		g = d
		goto a
	}
	dq = Fn6869(m, ab, b2)
	a = m.M
	if dq != 0 {
		G = d
		goto i
	}
	e = F
	f = y
	g = d
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	if aj == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		aa = aF
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = dj
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aE
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	dk = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[80])))
	if bX == 0 {
		goto S
	}
	bY = m.G1
	bZ = bX + -1
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[80]))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+937076+bZ<<2+2488)))
	m.Env.X_Py_NewReference(m, b0)
	a = m.M
	al = b0
	goto x
j:
	F = 239
	y = 0
	Z = Fn7112(m, d)
	a = m.M
	if Z == y {
		e = F
		f = y
		g = d
		goto a
	}
	bN = Fn7091(m, l0, Z, b+28)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	if bN == 1 {
		goto V
	}
	if bN != 0 {
		goto T
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = di
	aE = d
	goto n
k:
	m.Env.PyErr_Clear(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[81])))
	n = Fn6822(m, c7)
	a = m.M
	if n != 0 {
		goto W
	}
	r = 239
	goto c
A:
	bd = l2
	av = bc
B:
	switch av {
	case 0:
		goto X
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	Fn6787(m, cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = Fn7126(m, k, cY)
	a = m.M
	if cZ == 0 {
		goto Y
	}
	h = k
	i = l
	goto b
R:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bb
	if l2 != 0 {
		d = ba
		goto j
	}
	e = 240
	f = bb
	g = ba
	goto a
Q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	if l2 != 0 {
		goto Z
	}
	S = 239
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == 0 {
		e = S
		f = C
		g = p
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if T == 0 {
		e = S
		f = C
		g = p
		goto a
	}
	cQ = m.G63
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if T == a8 {
		G = p
		goto i
	}
	cR = m.G22
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G29
	if T == cS {
		e = S
		f = C
		g = p
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if T == cU {
		e = S
		f = C
		g = p
		goto a
	}
	cV = Fn6869(m, T, a8)
	a = m.M
	if cV == 0 {
		e = S
		f = C
		g = p
		goto a
	}
	G = p
	goto i
P:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a4 == 0 {
		h = t
		i = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if R == 0 {
		h = t
		i = s
		goto b
	}
	cK = m.G63
	a5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if R == a5 {
		ag = t
		D = s
		goto k
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.G29
	if R == cM {
		h = t
		i = s
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if R == cO {
		h = t
		i = s
		goto b
	}
	cP = Fn6869(m, R, a5)
	a = m.M
	if cP == 0 {
		h = t
		i = s
		goto b
	}
	ag = t
	D = s
	goto k
O:
	cq = m.G5
	if l2 == cq {
		goto ab
	}
	aH = 235
	if l2 == 0 {
		r = aH
		goto c
	}
	cr = m.G1
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+34095)
	a = m.M
	r = aH
	goto c
ab:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		r = 238
		goto c
	}
	aI = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[82])))
	ao = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[81])))
	cv = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ao, cv)
	a = m.M
	if P == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		o = P
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
	o = P
C:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cA = m.G43
	if cz == cA {
		goto ad
	}
	aQ = -2147483647
	Q = o
	B = 0
	aR = b + 20
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cB
	j = Fn6824(m, Q, aR, aQ)
	a = m.M
	if B == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	ar = 238
	as = 0
	if j != 0 {
		goto af
	}
	ac = ar
	z = A
	ad = as
	ae = 0
	goto f
ac:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ag
	}
	cw = m.G11
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aK, cx)
	a = m.M
	if cy == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aL = Fn6835(m, ao)
	a = m.M
	if aL == 0 {
		goto v
	}
	o = aL
	goto C
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	aQ = 2
	Q = ap
	B = aq
	aR = b + 16
	goto ae
af:
	cC = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[83])))
	if at != cD {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if aW <= 1073741823 {
		goto ak
	}
	a3 = j
al:
	k = A
	l = a3
	bc = 0
	goto A
F:
	if 1073741823 < au {
		goto G
	}
	a2 = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	a3 = a1
	goto al
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if aY == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ != 0 {
		goto an
	}
am:
	cE = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, cF+30007, b)
	a = m.M
	ac = ar
	z = A
	ad = as
	ae = j
	goto f
ak:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	au = aX
	a1 = j
	goto F
an:
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a0 == 0 {
		ac = ar
		z = A
		ad = as
		ae = j
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	au = cJ
	a1 = a0
	goto F
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6 + 1
ao:
	k = t
	l = s
	bc = 1
	goto A
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a9 {
		aD = l2
		aE = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 + 1
	aD = l2
	aE = p
	goto n
ap:
	bd = cW
	av = 1
	goto B
Y:
	av = 0
	goto B
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		h = k
		i = l
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if V == 0 {
		h = k
		i = l
		goto b
	}
	c0 = m.G63
	bk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if V == bk {
		ag = k
		D = l
		goto k
	}
	c1 = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.G29
	if V == c2 {
		h = k
		i = l
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if V == c4 {
		h = k
		i = l
		goto b
	}
	c5 = Fn6869(m, V, bk)
	a = m.M
	if c5 == 0 {
		h = k
		i = l
		goto b
	}
	ag = k
	D = l
	goto k
X:
	U = Fn7112(m, l)
	a = m.M
	if U == 0 {
		h = k
		i = l
		goto b
	}
	be = Fn7091(m, l0, U, b+28)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	if be == 1 {
		goto ar
	}
	if be != 0 {
		goto aq
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	an = b
	goto l
W:
	bn = 0
	aw = 239
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[84])))
	u = Fn6822(m, c9)
	a = m.M
	if u == 0 {
		H = aw
		I = bn
		J = n
		K = 0
		goto h
	}
	da = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[85])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bp == 0 {
		goto as
	}
	dc = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, u, bo)
	a = m.M
	q = dc
at:
	if q == 0 {
		H = aw
		I = bn
		J = n
		K = u
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	de = *(*int32)(unsafe.Add(a, uint32(q)+4))
	df = m.G43
	if de == df {
		goto au
	}
	W = q
	bw = -2147483646
	bx = b + 20
	az = 0
av:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	dw = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dw
	X = Fn6824(m, W, bx, bw)
	a = m.M
	Fn6787(m, az)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if X != 0 {
		goto aw
	}
	bA = 0
	H = aw
	I = bA
	J = n
	K = bA
	goto h
as:
	dd = m.Env.PyObject_GetAttr(m, u, bo)
	a = m.M
	q = dd
	goto at
au:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs + 1
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	W = ax
	bw = 3
	bx = b + 16
	az = ay
	goto av
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dh = m.G43
	if dg == dh {
		goto az
	}
	aC = 0
	bF = -2147483647
	Y = n
	bG = b + 20
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	E = Fn6824(m, Y, bG, bF)
	a = m.M
	Fn6787(m, aC)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if E != 0 {
		goto aB
	}
	r = 239
	goto c
az:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	aC = aB
	bF = 2
	Y = aA
	bG = b + 16
	goto aA
aB:
	ah = Fn7114(m, E)
	a = m.M
	if ah == 0 {
		cc = 239
		cd = E
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		d = ah
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		d = ah
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = ah
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	an = b
	goto l
}
func Fn7128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, co, b, c, cp, cq, aH, cr, cs, ct, A, aI, cu, ao, cv, P int32
	var aJ, aK, cw, cx, cy, aL, o, cz, cA, ap, aq, aM, aN, aO, aP, aQ int32
	var Q, B, aR, cB, j, aS, aT, aU, aV, ar, as, cC, at, cD, aW, aX int32
	var aY, aZ, cE, cF, cG, cH, cI, a0, cJ, au, a1, a2, a3, s, t, a4 int32
	var R, cK, a5, cL, cM, cN, cO, cP, a6, p, C, S, a7, T, cQ, a8 int32
	var cR, cS, cT, cU, cV, a9, ba, bb, k, l, bc, bd, av, U, be, bf int32
	var bg, cW, af, bh, bi, cX, cY, cZ, bj, V, c0, bk, c1, c2, c3, c4 int32
	var c5, ag, D, bl, bm, c6, c7, n, bn, aw, c8, c9, u, da, bo, db int32
	var bp, dc, dd, q, bq, br, de, df, ax, ay, bs, bt, bu, bv, W, bw int32
	var bx, az, X, by, bz, bA, dg, dh, aA, aB, bB, bC, bD, bE, aC, bF int32
	var Y, bG, E, bH, bI, bJ, bK, ah, bL, bM, d, F, y, Z, bN, bO int32
	var bP, di, ai, bQ, bR, aD, aE, aj, bS, bT, aF, bU, dj, aa, ak, bV int32
	var bW, dk, bX, bY, bZ, b0, b1, ab, dl, b2, dm, dn, do, dp, dq, dr int32
	var ds, b3, b4, b5, al, G, b6, b7, b8, b9, dt, h, i, ca, cb, cc int32
	var cd, ce, ac, z, ad, ae, cf, cg, e, f, g, aG, H, I, J, K int32
	var ch, ci, v, w, x, cj, ck, cl, cm, r, du, cn, am, an, dv, L int32
	var N int32
	var dw int64
	_ = cI
	O = 0
	co = m.G0
	b = co - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cp {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		L = b
		N = O
	}
d:
	m.G0 = L + 32
	return N
l:
	dv = *(*int32)(unsafe.Add(a, uint32(an)+28))
	L = an
	N = dv
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	an = am
	goto l
c:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		am = b
		goto g
	}
	Fn7095(m, 1)
	a = m.M
	cn = m.G1
	Fn6832(m, cn+11203, r, cn+1435)
	a = m.M
	am = b
	goto g
e:
	if w == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		r = v
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		r = v
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		r = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = v
	goto c
h:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		v = H
		w = I
		x = K
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		v = H
		w = I
		x = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = H
	w = I
	x = K
	goto e
a:
	aG = 0
	if g == aG {
		v = e
		w = f
		x = aG
		goto e
	}
	H = e
	I = f
	J = g
	K = aG
	goto h
f:
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	e = ac
	f = ad
	g = ae
	goto a
u:
	ce = 0
	ac = cc
	z = cd
	ad = ce
	ae = ce
	goto f
v:
	cc = 246
	cd = A
	goto u
b:
	ca = 0
	cb = 246
	if h != 0 {
		ac = cb
		z = h
		ad = i
		ae = ca
		goto f
	}
	v = cb
	w = i
	x = ca
	goto e
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		am = b
		goto g
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = b9 + 1
	am = b
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aa
	m.Env.PyObject_GC_Track(m, al)
	a = m.M
	L = b
	N = al
	goto d
S:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[79])))
	b3 = m.Env.X_PyObject_GC_New(m, ds)
	a = m.M
	if b3 != 0 {
		al = b3
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		L = b
		N = O
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		L = b
		N = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = b
	N = O
	goto d
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == 0 {
		e = F
		f = y
		g = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if ab == 0 {
		e = F
		f = y
		g = d
		goto a
	}
	dl = m.G63
	b2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if ab == b2 {
		G = d
		goto i
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.G29
	if ab == dn {
		e = F
		f = y
		g = d
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if ab == dp {
		e = F
		f = y
		g = d
		goto a
	}
	dq = Fn6869(m, ab, b2)
	a = m.M
	if dq != 0 {
		G = d
		goto i
	}
	e = F
	f = y
	g = d
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	if aj == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		aa = aF
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = dj
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aE
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	dk = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[80])))
	if bX == 0 {
		goto S
	}
	bY = m.G1
	bZ = bX + -1
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[80]))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+937076+bZ<<2+2488)))
	m.Env.X_Py_NewReference(m, b0)
	a = m.M
	al = b0
	goto x
j:
	F = 247
	y = 0
	Z = Fn7112(m, d)
	a = m.M
	if Z == y {
		e = F
		f = y
		g = d
		goto a
	}
	bN = Fn7091(m, l0, Z, b+28)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	if bN == 1 {
		goto V
	}
	if bN != 0 {
		goto T
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = di
	aE = d
	goto n
k:
	m.Env.PyErr_Clear(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[81])))
	n = Fn6822(m, c7)
	a = m.M
	if n != 0 {
		goto W
	}
	r = 247
	goto c
A:
	bd = l2
	av = bc
B:
	switch av {
	case 0:
		goto X
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	Fn6787(m, cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = Fn7126(m, k, cY)
	a = m.M
	if cZ == 0 {
		goto Y
	}
	h = k
	i = l
	goto b
R:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bb
	if l2 != 0 {
		d = ba
		goto j
	}
	e = 248
	f = bb
	g = ba
	goto a
Q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	if l2 != 0 {
		goto Z
	}
	S = 247
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == 0 {
		e = S
		f = C
		g = p
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if T == 0 {
		e = S
		f = C
		g = p
		goto a
	}
	cQ = m.G63
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if T == a8 {
		G = p
		goto i
	}
	cR = m.G22
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G29
	if T == cS {
		e = S
		f = C
		g = p
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if T == cU {
		e = S
		f = C
		g = p
		goto a
	}
	cV = Fn6869(m, T, a8)
	a = m.M
	if cV == 0 {
		e = S
		f = C
		g = p
		goto a
	}
	G = p
	goto i
P:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a4 == 0 {
		h = t
		i = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if R == 0 {
		h = t
		i = s
		goto b
	}
	cK = m.G63
	a5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if R == a5 {
		ag = t
		D = s
		goto k
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.G29
	if R == cM {
		h = t
		i = s
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if R == cO {
		h = t
		i = s
		goto b
	}
	cP = Fn6869(m, R, a5)
	a = m.M
	if cP == 0 {
		h = t
		i = s
		goto b
	}
	ag = t
	D = s
	goto k
O:
	cq = m.G5
	if l2 == cq {
		goto ab
	}
	aH = 243
	if l2 == 0 {
		r = aH
		goto c
	}
	cr = m.G1
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+34095)
	a = m.M
	r = aH
	goto c
ab:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		r = 246
		goto c
	}
	aI = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[82])))
	ao = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[81])))
	cv = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ao, cv)
	a = m.M
	if P == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		o = P
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
	o = P
C:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cA = m.G43
	if cz == cA {
		goto ad
	}
	aQ = -2147483647
	Q = o
	B = 0
	aR = b + 20
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cB
	j = Fn6824(m, Q, aR, aQ)
	a = m.M
	if B == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	ar = 246
	as = 0
	if j != 0 {
		goto af
	}
	ac = ar
	z = A
	ad = as
	ae = 0
	goto f
ac:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ag
	}
	cw = m.G11
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aK, cx)
	a = m.M
	if cy == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aL = Fn6835(m, ao)
	a = m.M
	if aL == 0 {
		goto v
	}
	o = aL
	goto C
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	aQ = 2
	Q = ap
	B = aq
	aR = b + 16
	goto ae
af:
	cC = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[83])))
	if at != cD {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if aW <= 1073741823 {
		goto ak
	}
	a3 = j
al:
	k = A
	l = a3
	bc = 0
	goto A
F:
	if 1073741823 < au {
		goto G
	}
	a2 = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	a3 = a1
	goto al
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if aY == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ != 0 {
		goto an
	}
am:
	cE = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, cF+30007, b)
	a = m.M
	ac = ar
	z = A
	ad = as
	ae = j
	goto f
ak:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	au = aX
	a1 = j
	goto F
an:
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a0 == 0 {
		ac = ar
		z = A
		ad = as
		ae = j
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	au = cJ
	a1 = a0
	goto F
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6 + 1
ao:
	k = t
	l = s
	bc = 1
	goto A
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a9 {
		aD = l2
		aE = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 + 1
	aD = l2
	aE = p
	goto n
ap:
	bd = cW
	av = 1
	goto B
Y:
	av = 0
	goto B
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		h = k
		i = l
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if V == 0 {
		h = k
		i = l
		goto b
	}
	c0 = m.G63
	bk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if V == bk {
		ag = k
		D = l
		goto k
	}
	c1 = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.G29
	if V == c2 {
		h = k
		i = l
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if V == c4 {
		h = k
		i = l
		goto b
	}
	c5 = Fn6869(m, V, bk)
	a = m.M
	if c5 == 0 {
		h = k
		i = l
		goto b
	}
	ag = k
	D = l
	goto k
X:
	U = Fn7112(m, l)
	a = m.M
	if U == 0 {
		h = k
		i = l
		goto b
	}
	be = Fn7091(m, l0, U, b+28)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	if be == 1 {
		goto ar
	}
	if be != 0 {
		goto aq
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	an = b
	goto l
W:
	bn = 0
	aw = 247
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[84])))
	u = Fn6822(m, c9)
	a = m.M
	if u == 0 {
		H = aw
		I = bn
		J = n
		K = 0
		goto h
	}
	da = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[86])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bp == 0 {
		goto as
	}
	dc = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, u, bo)
	a = m.M
	q = dc
at:
	if q == 0 {
		H = aw
		I = bn
		J = n
		K = u
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	de = *(*int32)(unsafe.Add(a, uint32(q)+4))
	df = m.G43
	if de == df {
		goto au
	}
	W = q
	bw = -2147483646
	bx = b + 20
	az = 0
av:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	dw = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dw
	X = Fn6824(m, W, bx, bw)
	a = m.M
	Fn6787(m, az)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if X != 0 {
		goto aw
	}
	bA = 0
	H = aw
	I = bA
	J = n
	K = bA
	goto h
as:
	dd = m.Env.PyObject_GetAttr(m, u, bo)
	a = m.M
	q = dd
	goto at
au:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs + 1
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	W = ax
	bw = 3
	bx = b + 16
	az = ay
	goto av
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dh = m.G43
	if dg == dh {
		goto az
	}
	aC = 0
	bF = -2147483647
	Y = n
	bG = b + 20
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	E = Fn6824(m, Y, bG, bF)
	a = m.M
	Fn6787(m, aC)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if E != 0 {
		goto aB
	}
	r = 247
	goto c
az:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB + 1
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC + 1
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	aC = aB
	bF = 2
	Y = aA
	bG = b + 16
	goto aA
aB:
	ah = Fn7114(m, E)
	a = m.M
	if ah == 0 {
		cc = 247
		cd = E
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		d = ah
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		d = ah
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = ah
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	an = b
	goto l
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, cb, b, c, cc, cd, aq, W, ce, cf, cg, ch, ar, X, ci, as int32
	var cj, ck, e, Y, at, cl, cm, cn, co, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, cp, aI, Z, cq, aJ, cr, cs, f, ct int32
	var cu, cv, cw, aK, aL, aM, aN, aO, cx, aa, s, cy, aP, ab, aQ, ac int32
	var aR, cz, A, B, C, t, aS, aT, cA, cB, D, aU, aV, aW, aX, aY int32
	var aZ, ad, a0, a1, E, F, G, a2, a3, a4, a5, a6, a7, cC, a8, ae int32
	var cD, a9, cE, N, ba, bb, n, o, p, w, cF, cG, cH, af, O, cI int32
	var q, cJ, bc, ag, cK, bd, cL, cM, x, cN, cO, ah, ai, be, bf, bg int32
	var bh, H, bi, aj, bj, I, bk, bl, bm, bn, ak, bo, bp, bq, al, br int32
	var bs, cP, cQ, cR, bt, u, J, bu, bv, K, bw, cS, cT, P, bx, by int32
	var bz, bA, bB, bC, Q, cU, cV, cW, v, g, h, i, j, bD, R, bE int32
	var bF, bG, bH, bI, bJ, cX, d, bK, bL, bM, cY, cZ, y, bN, am, bO int32
	var bP, bQ, an, bR, bS, bT, bU, S, bV, bW, ao, bX, bY, bZ, b0, c0 int32
	var k, l, T, b1, b2, r, L, U, b3, b4, V, b5, b6, b7, b8, c1 int32
	var b9, c2, ca int32
	var ap int64
	_ = cT
	z = 0
	cb = m.G0
	b = cb - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cc {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		ca = z
	}
S:
	m.G0 = b + 32
	return ca
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = c2
	goto S
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto e
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == 0 {
		goto f
	}
	b9 = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, b9+72676, L, b9+1407)
	a = m.M
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	r = l
	L = k
	goto d
g:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		goto f
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = b0 + 1
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	bK = 262
	if d != 0 {
		goto T
	}
	r = 0
	L = bK
	goto d
U:
	cX = m.Env.PyObject_GetAttr(m, ae, a8)
	a = m.M
	d = cX
	goto w
b:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	if R == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		k = g
		l = h
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		k = g
		l = h
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		k = g
		l = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = g
	l = h
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	cU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
x:
	bw = m.Env.PyThreadState_Get(m)
	a = m.M
	if J == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if cS == u {
		goto y
	}
	cT = m.Env.PyException_SetTraceback(m, J, u)
	a = m.M
y:
	P = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	*(*int32)(unsafe.Add(a, uint32(bw)+88)) = J
	if P == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if K == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	v = bt
	g = 260
	h = Q
	i = bu
	j = bv
	goto b
q:
	w = 0
	Fn7923(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn7923(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	cF = m.G70
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn8141(m, l1, cG)
	a = m.M
	if cH != 0 {
		goto W
	}
	v = n
	g = 257
	h = w
	i = o
	j = p
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
c:
	cC = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[87])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a9 == 0 {
		goto U
	}
	cE = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ae, a8)
	a = m.M
	d = cE
	goto w
z:
	if F == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if G == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
A:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if aF == 0 {
		goto c
	}
	cp = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[88])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aJ == 0 {
		goto Y
	}
	cr = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, Z, aI)
	a = m.M
	f = cr
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		r = Y
		L = at
		goto d
	}
	ct = m.G31
	if f == ct {
		goto C
	}
	cu = m.G30
	if f == cu {
		goto C
	}
	cv = m.G5
	if f != cv {
		goto aa
	}
C:
	cw = m.G31
	aM = base.B2i32(f == cw)
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if aM != 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = cx
ac:
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	if s == 0 {
		goto ad
	}
	cy = m.G5
	if s != cy {
		goto ae
	}
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aP != 0 {
		aa = aP
		goto ac
	}
	ab = 0
	A = ab
	B = ab
	C = ab
af:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aS + 1
ag:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+8, int32(-2147483647), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	if D == aW {
		n = A
		o = B
		p = C
		goto q
	}
	aX = Fn8133(m, l0, D, b+28)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aX == 1 {
		goto X
	}
	if aX != 0 {
		n = A
		o = B
		p = C
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = A
	F = B
	G = C
	goto z
R:
	if l2 != 0 {
		goto g
	}
	k = 262
	l = 0
	goto a
Q:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ap
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ap
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if l2 != 0 {
		bt = aC
		u = aD
		J = aE
		bu = az
		bv = aB
		K = aA
		goto x
	}
	v = aC
	g = 259
	h = 0
	i = az
	j = aB
	goto b
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 != 0 {
		E = aw
		F = ax
		G = ay
		goto z
	}
	n = aw
	o = ax
	p = ay
	goto q
O:
	cd = m.G5
	if l2 == cd {
		goto ah
	}
	aq = 254
	W = 0
	if l2 == W {
		k = aq
		l = W
		goto a
	}
	ce = m.G1
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+77816)
	a = m.M
	k = aq
	l = W
	goto a
ah:
	ch = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[90])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if as == 0 {
		goto ai
	}
	cj = m.T0[as].(func(*base.Module, int32, int32) int32)(m, X, ar)
	a = m.M
	e = cj
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Y = 0
	at = 255
	if e == Y {
		r = Y
		L = at
		goto d
	}
	cl = m.G31
	if e == cl {
		goto H
	}
	cm = m.G30
	if e == cm {
		goto H
	}
	cn = m.G5
	if e != cn {
		goto ak
	}
H:
	co = m.G31
	aF = base.B2i32(e == co)
	goto A
ai:
	ck = m.Env.PyObject_GetAttr(m, X, ar)
	a = m.M
	e = ck
	goto aj
ak:
	au = 0
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if au <= av {
		aF = av
		goto A
	}
	k = 255
	l = au
	goto a
Y:
	cs = m.Env.PyObject_GetAttr(m, Z, aI)
	a = m.M
	f = cs
	goto Z
aa:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aK <= aL {
		aM = aL
		goto ab
	}
	k = 255
	l = aK
	goto a
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
al:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
am:
	cz = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	A = s
	B = ac
	C = cz
	goto af
W:
	af = m.G1
	Fn7957(m, af+72486, 257, af+1407)
	a = m.M
	Fn8136(m, l1, b+24, b+20, b+16)
	a = m.M
	O = 259
	cI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[91])))
	q = Fn7947(m, cI)
	a = m.M
	if q == 0 {
		v = n
		g = O
		h = w
		i = o
		j = p
		goto b
	}
	cJ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[87])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bd == 0 {
		goto an
	}
	cL = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ag, bc)
	a = m.M
	x = cL
ao:
	if x != 0 {
		goto ap
	}
	v = n
	g = O
	h = q
	i = o
	j = p
	goto b
an:
	cM = m.Env.PyObject_GetAttr(m, ag, bc)
	a = m.M
	x = cM
	goto ao
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cO = m.G43
	if cN == cO {
		goto aq
	}
	H = q
	bi = b + 12
	aj = 0
	bj = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	I = Fn7949(m, H, bi, bj)
	a = m.M
	Fn7923(m, aj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	ak = 0
	if I == ak {
		v = n
		g = O
		h = ak
		i = o
		j = p
		goto b
	}
	bo = Fn8133(m, l0, I, b+28)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	if bo == 1 {
		goto V
	}
	if bo != 0 {
		v = n
		g = O
		h = ak
		i = o
		j = p
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = n
	u = cR
	J = cP
	bu = o
	bv = p
	K = cQ
	goto x
aq:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
at:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	H = ah
	bi = b + 8
	aj = ai
	bj = 2
	goto ar
T:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
au:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	y = m.Env.PyObject_VectorcallMethod(m, cZ, b+8, int32(-2147483647), bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN < 1073741824 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
u:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	if y == an {
		r = an
		L = bK
		goto d
	}
	bR = Fn8133(m, l0, y, b+28)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	if bR == 1 {
		goto aw
	}
	if bR == 0 {
		goto ax
	}
	k = 262
	l = bU
	goto a
av:
	am = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bP = am
az:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto u
ay:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
	goto az
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bY
	if bY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto g
aw:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, ck, b, cl, am, an, aK, ao, cm, cn, q, R, co, cp, cq, S int32
	var aL, ap, aM, H, cr, aq, r, cs, aN, ar, T, ct, cu, cv, aO, aP int32
	var aQ, as, aR, cw, s, d, e, aS, aT, cx, at, cy, I, aU, aV, cz int32
	var cA, cB, au, h, cC, cD, y, z, aW, aX, av, aw, aY, aZ, i, t int32
	var U, V, ax, A, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, W int32
	var bb, bc, f, X, bd, be, ay, bf, cE, B, u, j, cF, bg, cG, cH int32
	var cI, cJ, cK, az, bh, bi, aA, cL, bj, aB, bk, cM, cN, Y, cO, aC int32
	var cP, v, cQ, cR, C, bl, cS, cT, cU, bm, bn, bo, bp, bq, cV, aD int32
	var cW, J, br, bs, cX, cY, cZ, bt, g, c0, c1, K, L, bu, bv, aE int32
	var aF, bw, bx, k, w, Z, aa, aG, N, by, bz, bA, bB, ab, bC, bD int32
	var bE, ac, bF, bG, bH, ad, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, c, bT, c2, c3, bU, aH, bV, bW, l, n, D, E, F, bX int32
	var af, bY, bZ, b0, b1, O, b2, b3, o, G, p, P, ag, b4, b5, ah int32
	var b6, b7, ai, b8, b9, ca, cb, cc, cd, ce, aI, aj, ak, cf, cg, x int32
	var al, ch, ci, cj, Q int32
	var c4 int64
	_, _ = cq, cv
	aJ = 0
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	cl = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == aJ {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 71553
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 122975
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, T+122397, b)
	a = m.M
b:
	cj = m.G1
	Fn8628(m, cj+71549, 653, cj+726)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
H:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[94])))
	at = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[95])))
	cy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cx, at, cy)
	a = m.M
	if I == aS {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aU + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	h = I
T:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cD = m.G43
	if cC == cD {
		goto U
	}
	i = 0
	t = h
	U = aM
	V = -2147483648
i:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	A = Fn8626(m, t, U, V, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	if i == ax {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	if A == 0 {
		goto V
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if d == a4 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if e == 0 {
		c = A
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		c = A
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba == 0 {
		bS = A
		goto J
	}
	c = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bU = 0
	aH = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483646), bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if aH != 0 {
		goto X
	}
	o = bU
	G = c
	p = 0
	P = 660
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ce = m.G1
	Fn8628(m, ce+71549, P, ce+726)
	a = m.M
	aI = 0
	if G == aI {
		x = aI
		goto r
	}
	aj = aI
	ak = G
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		x = aj
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		x = aj
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = aj
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		Q = x
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		Q = x
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		Q = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	Q = x
	goto f
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ + 1
aa:
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ab:
	cw = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = as
	e = cw
	goto H
ac:
	if q == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aM = b + 60
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aq = cr
ad:
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r == 0 {
		goto ae
	}
	cs = m.G5
	if r != cs {
		goto Z
	}
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aN != 0 {
		aq = aN
		goto ad
	}
	ar = 0
	s = ar
	d = ar
	e = ar
	goto H
F:
	if l2 != 1 {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	ap = S
	goto s
G:
	ao = 0
	cm = m.G1
	cn = Fn8746(m, l3, l1+l2<<2, b+56, ao, b+52, l2, am, cm+71553, ao)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn < ao {
		goto ac
	}
	if l2 != 0 {
		ap = q
		goto s
	}
	if q != 0 {
		ap = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 71553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 122975
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, R+122397, b+32)
	a = m.M
	goto b
P:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto G
t:
	bX = *(*int32)(unsafe.Add(a, uint32(H)+92))
	af = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = s
	if af == 0 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto u
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	O = 0
	if e == O {
		o = D
		G = O
		p = E
		P = F
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		o = D
		G = O
		p = E
		P = F
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		o = D
		G = O
		p = E
		P = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = D
	G = O
	p = E
	P = F
	goto g
a:
	D = 0
	E = l
	F = n
	goto t
w:
	l = 0
	n = 659
	goto a
J:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = bS
	goto c
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == f {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	bf = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cE = m.G15
	B = 656
	if bf == ay {
		l = f
		n = B
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cE)))
	if u == j {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cF)+84))
	if bg&67108864 == 0 {
		goto ah
	}
	cG = Fn8788(m, u, j)
	a = m.M
	if cG != 0 {
		goto e
	}
	l = f
	n = B
	goto a
R:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ai
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aV, cA)
	a = m.M
	if cB == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	au = Fn8635(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if au == 0 {
		goto d
	}
	h = au
	goto T
U:
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	av = 1
	aw = b + 56
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		i = y
		t = z
		U = aw
		V = av
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		i = y
		t = z
		U = aw
		V = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = y
	t = z
	U = aw
	V = av
	goto i
V:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
e:
	Y = m.G1
	Fn8628(m, Y+71549, 656, Y+726)
	a = m.M
	Fn8781(m, H, b+76, b+68, b+72)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	aC = 658
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98])))
	v = Fn8617(m, cP, b+56, 1)
	a = m.M
	if v == 0 {
		l = f
		n = aC
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[97])))
	C = Fn8772(m, v, cR)
	a = m.M
	if C == 0 {
		D = v
		E = f
		F = aC
		goto t
	}
	bl = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[94])))
	cT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[95])))
	cU = m.Env.PyDict_SetItem(m, cS, cT, C)
	a = m.M
	if 0 <= cU {
		goto al
	}
	D = v
	E = C
	F = aC
	goto t
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+84))
	if -1 < cI {
		goto h
	}
	if -1 < bg {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cJ&1073741824 == 0 {
		goto h
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if cK&64 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if az == 0 {
		goto am
	}
	bh = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bh < 1 {
		l = f
		n = B
		goto a
	}
	bi = bh
	aA = az + 16
an:
	cL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cL == j {
		goto e
	}
	bj = bi + -1
	if bj == 0 {
		l = f
		n = B
		goto a
	}
	bi = bj
	aA = aA + 4
	goto an
h:
	cN = m.Env.PyErr_GivenExceptionMatches(m, u, j)
	a = m.M
	if cN == 0 {
		l = f
		n = B
		goto a
	}
	goto e
am:
	aB = u
ao:
	if aB == 0 {
		goto ap
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bk == j {
		goto e
	}
	aB = bk
	goto ao
ap:
	cM = m.G14
	if j == cM {
		goto e
	}
	l = f
	n = B
	goto a
al:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bq = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[94])))
	aD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[95])))
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cV, aD, cW)
	a = m.M
	if J == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		g = J
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
	g = J
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = m.G43
	if c0 == c1 {
		goto ar
	}
	k = 0
	w = g
	Z = -2147483648
	aa = aM
y:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	N = Fn8626(m, w, aa, Z, aG)
	a = m.M
	if k == aG {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if N == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		goto A
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == bE {
		goto B
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == bH {
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = s
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if ae == bL {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bM {
		goto D
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	if d == 0 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if e == 0 {
		c = N
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		c = N
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		c = N
		goto c
	}
	bS = N
	goto J
aq:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto as
	}
	cX = m.G11
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bs, cY)
	a = m.M
	if cZ == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bt = Fn8635(m, aD)
	a = m.M
	if bt == 0 {
		goto w
	}
	g = bt
	goto N
ar:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bu + 1
at:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
au:
	aE = 1
	aF = b + 56
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		k = L
		w = K
		Z = aE
		aa = aF
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		k = L
		w = K
		Z = aE
		aa = aF
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = L
	w = K
	Z = aE
	aa = aF
	goto y
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aj = aH
	ak = c
	goto Y
}
func Fn10753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bP, bQ, bR, bS, af, ag int64
	var bT, b, P, bU, A, ah, Q, ai, R, aj, S, ak, T, al, bV, bW int32
	var U, am, V, an, W, ao, X, ap, B, bX, bY, bZ, b0, b1, aq, ar int32
	var Y, as, Z, b2, at, au, aa, k, l, b3, b4, b5, b6, av, aw, b7 int32
	var ax, f, g, b8, ay, b9, ca, d, az, cb, cc, n, ab, aA, aB, aC int32
	var cd, ce, cf, cg, ch, ci, cj, ck, aD, aE, cl, o, j, aF, aG, cm int32
	var aH, cn, aI, co, cp, aJ, aK, aL, cq, aM, cr, aN, cs, ct, h, aO int32
	var cu, aP, aQ, cv, cw, cx, cy, aR, cz, q, aS, aT, aU, aV, cA, cB int32
	var i, aW, aX, cC, cD, cE, cF, aY, aZ, a0, a1, a2, a3, cG, cH, C int32
	var a4, a5, a6, a7, cI, a8, cJ, a9, cK, cL, e, ba, r, cM, cN, cO int32
	var cP, s, cQ, cR, D, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, cS, cT, t, bn, bo, bp, bq, u, v, br, bs, w, E, x, bt int32
	var bu, bv, bw, ac, ad, c, bx, p, F, by, bz, G, bA, bB, H, bC int32
	var bD, I, bE, bF, y, J, cU, cV, cW, K, bG, bH, L, bI, bJ, N int32
	var bK, bL, O, bM, bN, bO, z int32
	var cX, cY float64
	_, _ = bZ, cW
	ae = 0
	bT = m.G0
	b = bT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	P = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bP = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto p
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 10628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+122397, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	bO = m.G1
	Fn10638(m, bO+10605, 160, bO+1126)
	a = m.M
	z = 0
f:
	m.G0 = b + 112
	return z
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 10628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30144
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, J+122397, b+32)
	a = m.M
	goto d
P:
	y = l + 2
	goto b
Q:
	y = l + 3
	goto b
g:
	b7 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[102])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ay == 0 {
		goto R
	}
	b9 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	d = b9
S:
	if d != 0 {
		goto T
	}
	c = 161
a:
	bx = m.G1
	Fn10638(m, bx+10605, c, bx+1126)
	a = m.M
	p = 0
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		z = p
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		z = p
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		z = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = p
	goto f
u:
	aq = 0
	ar = (aq - l2) & 3
	if ar == aq {
		aa = l2
		goto U
	}
	Y = b + 96 + l2<<2
	as = ar
	Z = l2
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b2 == 0 {
		y = Z
		goto b
	}
	at = Z + 1
	au = as + -1
	if au != 0 {
		Y = Y + 4
		as = au
		Z = at
		goto V
	}
	aa = at
U:
	if uint32(l2+-1) < 3 {
		goto g
	}
	k = b + 96 + aa<<2
	l = aa
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 == 0 {
		y = l
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if b4 != 0 {
		goto X
	}
	y = l + 1
	goto b
M:
	b0 = m.G1
	b1 = Fn10726(m, l3, ah, b+64, b+96, l2, A, b0+10628)
	a = m.M
	if b1 < 0 {
		goto d
	}
	goto u
p:
	if l2 != 4 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	goto g
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	bV = m.G1
	bW = Fn10726(m, l3, ah, b+64, b+96, l2, A, bV+10628)
	a = m.M
	if bW < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto u
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto r
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto s
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if b5 == 0 {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b6 == 0 {
		goto Q
	}
	av = 4
	aw = l + av
	if aw != av {
		k = k + 16
		l = aw
		goto W
	}
	goto g
R:
	ca = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	d = ca
	goto S
T:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G36
	cc = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[103])))
	if az != cb {
		goto ag
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab&1 == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		j = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
	j = n
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[102])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aI == 0 {
		goto ai
	}
	co = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, g, aH, j)
	a = m.M
	aJ = co
aj:
	if 0 <= aJ {
		goto ak
	}
	u = j
	v = 161
x:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		c = v
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs == 0 {
		ac = u
		ad = v
		goto o
	}
	c = v
	goto a
o:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c = ad
	goto a
y:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if w == 0 {
		c = x
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		c = x
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		c = x
		goto a
	}
	ac = w
	ad = x
	goto o
c:
	if o != 0 {
		j = o
		goto v
	}
	w = 0
	E = d
	x = 161
	goto y
al:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aB != 0 {
		goto am
	}
	aE = aD
an:
	cl = m.Env.PyLong_FromLong(m, aE+1)
	a = m.M
	o = cl
	goto c
ag:
	ci = m.G35
	if az != ci {
		goto ao
	}
	cX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cj = m.Env.PyFloat_FromDouble(m, base.F64_add(cX, float64(1)))
	a = m.M
	o = cj
	goto c
ah:
	aB = ab & 2
	aC = int32(uint32(ab) >> 3)
	if aC == 1 {
		goto al
	}
	if aC != 2 {
		goto ap
	}
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	af = bR<<30 | bS
	if aB != 0 {
		goto aq
	}
	ag = af
ar:
	cd = m.Env.PyLong_FromLongLong(m, ag+1)
	a = m.M
	o = cd
	goto c
ap:
	ce = m.G36
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	o = ch
	goto c
aq:
	ag = 0 - af
	goto ar
ao:
	ck = m.Env.PyNumber_InPlaceAdd(m, d, n)
	a = m.M
	o = ck
	goto c
am:
	aE = 0 - aD
	goto an
ai:
	cp = m.Env.PyObject_SetAttr(m, g, aH, j)
	a = m.M
	aJ = cp
	goto aj
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cq = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[102])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aN == 0 {
		goto as
	}
	cs = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, g, aM)
	a = m.M
	h = cs
at:
	aO = 162
	if h == 0 {
		c = aO
		goto a
	}
	cu = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
	if h != aP {
		goto au
	}
	q = 1
h:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if q == 0 {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
av:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	i = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), aV)
	a = m.M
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
	if i == 0 {
		c = aO
		goto a
	}
	cC = m.G31
	if i == cC {
		goto E
	}
	cD = m.G30
	if i == cD {
		goto E
	}
	cE = m.G5
	if i != cE {
		goto aw
	}
E:
	cF = m.G31
	aZ = base.B2i32(i == cF)
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if aZ != 0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
ay:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	C = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if C != 0 {
		goto az
	}
	c = 163
	goto a
as:
	ct = m.Env.PyObject_GetAttr(m, g, aM)
	a = m.M
	h = ct
	goto at
au:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = m.G36
	if aQ != cv {
		goto aA
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cw&-6 != 8 {
		q = 0
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = base.B2i32(cz == 1)
	goto h
aA:
	cx = m.G35
	if aQ == cx {
		cY = *(*float64)(unsafe.Add(a, uint32(h)+8))
		q = base.F64_eq(cY, float64(1))
		goto h
	}
	cy = m.Env.PyObject_RichCompare(m, h, aP, int32(2))
	a = m.M
	aR = Fn10748(m, cy)
	a = m.M
	if 0 <= aR {
		q = aR
		goto h
	}
	u = h
	v = 162
	goto x
C:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bm = 167
	cS = m.G75
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	t = Fn10641(m, cT, b+68, -2147483648)
	a = m.M
	if t == 0 {
		c = bm
		goto a
	}
	bn = 0
	Fn10670(m, t, bn, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		c = bm
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	bq = 167
	if bp != 0 {
		c = bq
		goto a
	}
	ac = t
	ad = bq
	goto o
aw:
	aY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aY {
		aZ = aY
		goto ax
	}
	u = i
	v = 162
	goto x
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	cI = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[106])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a9 == 0 {
		goto aB
	}
	cK = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	e = cK
aC:
	if e != 0 {
		goto aD
	}
	c = 165
	goto a
aB:
	cL = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	e = cL
	goto aC
aD:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
aE:
	r = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	cP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	s = Fn10637(m, r+828340, 0, cM, cN, cO, cP)
	a = m.M
	if s == 0 {
		w = e
		E = e
		x = 165
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	D = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if D == 0 {
		c = 165
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		p = bj
		goto t
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	p = bl
	goto t
}
func Fn12227(m *base.Module) int32 {
	a := m.M
	var aA, b, O, c, l, aB, aC, aD, aE, aF, aG, P, d, aH, aI, aJ int32
	var aK, aL, aM, aN, Q, s, aO, aP, aQ, aR, aS, R, t, aT, aU, aV int32
	var aW, aX, S, n, aY, aZ, a0, a1, a2, a3, T, u, a4, a5, a6, a7 int32
	var a8, U, v, a9, ba, bb, bc, bd, V, w, be, bf, bg, bh, bi, W int32
	var x, bj, bk, bl, bm, bn, X, e, bo, bp, bq, br, bs, bt, bu, Y int32
	var y, bv, bw, bx, by, bz, Z, z, bA, bB, bC, bD, bE, aa, o, bF int32
	var bG, bH, bI, bJ, bK, ab, f, bL, bM, bN, bO, bP, bQ, bR, ac, A int32
	var bS, bT, bU, bV, bW, ad, B, bX, bY, bZ, b0, b1, ae, C, b2, b3 int32
	var b4, b5, b6, af, g, b7, b8, b9, ca, cb, cc, cd, ag, D, ce, cf int32
	var cg, ch, ci, ah, E, cj, ck, cl, cm, cn, ai, F, co, cp, cq, cr int32
	var cs, aj, p, ct, cu, cv, cw, cx, cy, ak, q, cz, cA, cB, cC, cD int32
	var cE, al, G, cF, cG, cH, cI, cJ, am, H, cK, cL, cM, cN, cO, an int32
	var h, cP, cQ, cR, cS, cT, cU, cV, ao, i, cW, cX, cY, cZ, c0, c1 int32
	var c2, ap, r, c3, c4, c5, c6, c7, c8, aq, I, c9, da, db, dc, dd int32
	var ar, j, de, df, dg, dh, di, dj, dk, as, k, dl, dm, dn, do, dp int32
	var dq, dr, at, J, ds, dt, du, dv, dw, au, av, aw, L, ax, N, ay int32
	var az, K int32
	aA = m.G0
	b = aA - 144
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = O
		goto b
	}
	l = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	P = Fn12237(m, b+128, b+132, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	Q = Fn12237(m, b+124, b+132, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))) = Q
	if Q == 0 {
		goto a
	}
	s = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	R = Fn12237(m, b+120, b+132, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128]))) = R
	if R == 0 {
		goto a
	}
	t = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	S = Fn12237(m, b+116, b+132, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	T = Fn12237(m, b+112, b+132, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))) = T
	if T == 0 {
		goto a
	}
	u = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127])))
	U = Fn12237(m, b+108, b+132, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	V = Fn12237(m, b+104, b+132, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	W = Fn12237(m, b+100, b+132, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[148])))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	X = Fn12237(m, b+96, b+132, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	Y = Fn12237(m, b+92, b+132, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	by = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	Z = Fn12237(m, b+88, b+132, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	aa = Fn12237(m, b+84, b+132, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[162]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	ab = Fn12237(m, b+80, b+132, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166]))) = ab
	if ab == 0 {
		goto a
	}
	f = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	ac = Fn12237(m, b+76, b+132, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = ac
	if ac == 0 {
		goto a
	}
	A = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	ad = Fn12237(m, b+72, b+132, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175]))) = ad
	if ad == 0 {
		goto a
	}
	B = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	ae = Fn12237(m, b+68, b+132, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178]))) = ae
	if ae == 0 {
		goto a
	}
	C = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	af = Fn12237(m, b+64, b+132, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	ag = Fn12237(m, b+60, b+132, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))) = ag
	if ag == 0 {
		goto a
	}
	D = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	ah = Fn12237(m, b+56, b+132, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[188]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
	ai = Fn12237(m, b+52, b+132, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[115])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	aj = Fn12237(m, b+48, b+132, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194]))) = aj
	if aj == 0 {
		goto a
	}
	p = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	ak = Fn12237(m, b+44, b+132, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	al = Fn12237(m, b+40, b+132, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202]))) = al
	if al == 0 {
		goto a
	}
	G = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	am = Fn12237(m, b+36, b+132, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206]))) = am
	if am == 0 {
		goto a
	}
	H = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[208])))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	an = Fn12237(m, b+32, b+132, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[210]))) = an
	if an == 0 {
		goto a
	}
	h = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	ao = Fn12237(m, b+28, b+132, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	ap = Fn12237(m, b+24, b+132, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222])))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	aq = Fn12237(m, b+20, b+132, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224]))) = aq
	if aq == 0 {
		goto a
	}
	I = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	ar = Fn12237(m, b+16, b+132, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[227]))) = ar
	if ar == 0 {
		goto a
	}
	j = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de
	df = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	as = Fn12237(m, b+12, b+132, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231]))) = as
	if as == 0 {
		goto a
	}
	k = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	at = Fn12237(m, b+8, b+132, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234]))) = at
	if at == 0 {
		goto a
	}
	J = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[115])))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[157])))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236])))
	au = Fn12237(m, b+4, b+132, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[237]))) = au
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		K = 0
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	L = 0
	if aw == L {
		az = L
		goto c
	}
	K = L
b:
	m.G0 = b + 144
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = az
	goto b
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		K = O
		goto b
	}
	N = -1
	ay = ax + N
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		K = N
		goto b
	}
	az = N
	goto c
}
func Fn12693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cq, c, aG, cr, al, cs, F, aH, aI, ct, cu, cv, aJ, o, cw, cx int32
	var aK, X, aL, aM, aN, aO, am, v, cy, an, w, cz, aP, ao, aQ, ap int32
	var aR, cA, x, d, e, aS, cB, aq, cC, G, aT, aU, cD, cE, cF, aV int32
	var k, cG, aW, cH, aX, cI, cJ, l, aY, aZ, cK, cL, H, I, a0, a1 int32
	var ar, as, a2, a3, p, Y, y, Z, at, f, a4, a5, a6, a7, a8, cM int32
	var au, cN, J, a9, ba, cO, cP, cQ, bb, av, aw, bc, i, cR, bd, cS int32
	var be, cT, cU, h, aa, bf, bg, cV, ax, cW, K, bh, bi, cX, cY, cZ int32
	var bj, j, c0, bk, c1, bl, c2, c3, n, ab, bm, c4, c5, L, N, bn int32
	var bo, ay, az, bp, bq, q, ac, z, ad, c6, c7, br, O, bs, bt, bu int32
	var bv, c8, c9, P, Q, bw, bx, aA, aB, by, bz, r, ae, af, A, bA int32
	var ag, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, R, S, T, bV, bW, bX, bY, bZ, b, g, U int32
	var da, B, s, db, b0, dc, dd, de, df, dg, aC, b1, aD, b2, dh, b3 int32
	var aE, b4, di, dj, aF, dk, ah, b5, ai, b6, b7, dl, b8, dm, b9, aj int32
	var ca, cb, cc, cd, dn, ce, do, cf, dp, dq, cg, ak, ch, ci, cj, ck int32
	var cl, cm, t, u, cn, C, D, V, W, co, cp, E int32
	cq = m.G0
	c = cq - 16
	m.G0 = c
	aG = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[238])))
	al = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[239])))
	cs = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cr, al, cs)
	a = m.M
	if F == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		o = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
	o = F
z:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[240])))
	aK = m.Env.PyObject_HasAttrWithError(m, o, cx)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK == -1 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	aL = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aK != 0 {
		goto T
	}
	aM = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		E = aM
		goto c
	}
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	E = aO
c:
	m.G0 = c + 16
	return E
g:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		E = V
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		E = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = V
	goto c
d:
	if D == 0 {
		E = C
		goto c
	}
	V = C
	W = D
	goto g
b:
	cn = m.G1
	Fn12445(m, cn+86183, u, cn+854)
	a = m.M
	C = 0
	D = t
	goto d
B:
	t = 0
	u = 1013
	goto b
R:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto U
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aI, cu)
	a = m.M
	if cv == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aJ = Fn12448(m, al)
	a = m.M
	if aJ == 0 {
		goto B
	}
	o = aJ
	goto z
a:
	U = *(*int32)(unsafe.Add(a, uint32(v)+88))
	da = m.G67
	if U == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = *(*int32)(unsafe.Add(a, uint32(da)))
	if B != s {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 0
	ai = U
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	dl = m.G30
	b8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < b8 {
		goto X
	}
	dm = m.G30
	*(*int32)(unsafe.Add(a, uint32(dm))) = b8 + 1
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = x
	if aj == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	dn = m.G30
	if e == 0 {
		C = dn
		D = b
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	do = m.G30
	if 1073741823 < ce {
		C = do
		D = b
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	dp = m.G30
	if cf != 0 {
		C = dp
		D = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dq = m.G30
	C = dq
	D = b
	goto d
k:
	b = 0
	g = 1016
	goto a
C:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	b = bY
	g = bZ
	goto a
l:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		b = S
		g = T
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		b = S
		g = T
		goto a
	}
	bX = R
	bY = S
	bZ = T
	goto C
m:
	cR = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[241])))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if be == 0 {
		goto Y
	}
	cT = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	h = cT
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == 0 {
		goto aa
	}
	if 1073741823 < aa {
		goto D
	}
	bf = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bg = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[238])))
	ax = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[239])))
	cW = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ax, cW)
	a = m.M
	if K == 0 {
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		j = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	j = K
E:
	c0 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[240])))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bl == 0 {
		goto ac
	}
	c2 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, j, bk)
	a = m.M
	n = c2
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto ae
	}
	if 1073741823 < ab {
		goto F
	}
	bm = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c5 = m.G43
	if c4 == c5 {
		goto af
	}
	q = 0
	ac = am
	z = n
	ad = -2147483646
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c7
	br = 0
	O = Fn12434(m, z, ac, ad, br)
	a = m.M
	if q == br {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if O == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = m.G43
	if c8 == c9 {
		goto ag
	}
	r = 0
	ae = -2147483647
	af = am
	A = h
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	bA = 0
	ag = Fn12434(m, A, af, ae, bA)
	a = m.M
	if r == bA {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	if ag != 0 {
		goto ah
	}
	b = f
	g = 1017
	goto a
S:
	av = 1013
	aw = 0
	if 1073741823 < X {
		t = aw
		u = av
		goto b
	}
	bc = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		t = aw
		u = av
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	t = aw
	u = av
	goto b
T:
	am = c + 8
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(v)+92))
	an = cy
ai:
	w = *(*int32)(unsafe.Add(a, uint32(an)))
	if w == 0 {
		goto aj
	}
	cz = m.G5
	if w != cz {
		goto ak
	}
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if aP != 0 {
		an = aP
		goto ai
	}
	ao = 0
	x = ao
	d = ao
	e = ao
al:
	aS = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[238])))
	aq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[239])))
	cC = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aq, cC)
	a = m.M
	if G == 0 {
		goto am
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		k = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aT + 1
	k = G
J:
	cG = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[243])))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aX == 0 {
		goto an
	}
	cI = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, k, aW)
	a = m.M
	l = cI
ao:
	if l != 0 {
		goto ap
	}
	R = k
	S = 0
	T = 1016
	goto l
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
aq:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
ar:
	cA = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	d = ap
	e = cA
	goto al
am:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto as
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aU, cE)
	a = m.M
	if cF == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aV = Fn12448(m, aq)
	a = m.M
	if aV == 0 {
		goto k
	}
	k = aV
	goto J
an:
	cJ = m.Env.PyObject_GetAttr(m, k, aW)
	a = m.M
	l = cJ
	goto ao
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto K
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cL = m.G43
	if cK == cL {
		goto at
	}
	p = 0
	Y = am
	y = l
	Z = -2147483648
s:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	f = Fn12434(m, y, Y, Z, at)
	a = m.M
	if p == at {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if f == 0 {
		goto k
	}
	a8 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[238])))
	au = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[239])))
	cN = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cM, au, cN)
	a = m.M
	if J == 0 {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		i = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	i = J
	goto m
at:
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a0 + 1
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
aw:
	ar = 1
	as = c + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		p = I
		Y = as
		y = H
		Z = ar
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		p = I
		Y = as
		y = H
		Z = ar
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = I
	Y = as
	y = H
	Z = ar
	goto s
au:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto M
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, ba, cP)
	a = m.M
	if cQ != 0 {
		goto ax
	}
	b = f
	g = 1017
	goto a
M:
	bb = Fn12448(m, au)
	a = m.M
	if bb != 0 {
		i = bb
		goto m
	}
	b = f
	g = 1017
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
Y:
	cU = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	h = cU
	goto Z
p:
	R = h
	S = f
	T = 1017
	goto l
aa:
	if aa <= 1073741823 {
		goto ay
	}
	b = f
	g = 1017
	goto a
ab:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto az
	}
	cX = m.G11
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bi, cY)
	a = m.M
	if cZ == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bj = Fn12448(m, ax)
	a = m.M
	if bj == 0 {
		goto p
	}
	j = bj
	goto E
ac:
	c3 = m.Env.PyObject_GetAttr(m, j, bk)
	a = m.M
	n = c3
	goto ad
ae:
	if 1073741823 < ab {
		goto N
	}
	bS = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	R = h
	S = f
	T = 1017
	goto l
af:
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bn + 1
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
aB:
	ay = 3
	az = c + 4
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		q = N
		ac = az
		z = L
		ad = ay
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		q = N
		ac = az
		z = L
		ad = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = N
	ac = az
	z = L
	ad = ay
	goto n
ag:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw + 1
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bx + 1
aD:
	aA = 2
	aB = c + 4
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		r = Q
		ae = aA
		af = aB
		A = P
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		r = Q
		ae = aA
		af = aB
		A = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = Q
	ae = aA
	af = aB
	A = P
	goto q
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if d == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bP = m.G31
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		V = bP
		W = f
		goto g
	}
	bR = m.G31
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	V = bR
	W = f
	goto g
ay:
	bT = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	bU = 1017
	if bT != 0 {
		b = f
		g = bU
		goto a
	}
	bX = i
	bY = f
	bZ = bU
	goto C
e:
	cg = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = x
	if ak == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if e == 0 {
		t = b
		u = g
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		t = b
		u = g
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		t = b
		u = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = b
	u = g
	goto b
V:
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if b0&67108864 == 0 {
		goto aE
	}
	dc = Fn12571(m, B, s)
	a = m.M
	aF = dc
P:
	if aF == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(v)+88))
	ah = dk
Q:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = b5
	if ah == b5 {
		goto h
	}
	ai = ah
	goto W
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto f
	}
	if -1 < b0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if df&1073741824 == 0 {
		goto f
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if dg&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aC == 0 {
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if b1 < 1 {
		goto e
	}
	aD = aC + 16
	b2 = b1
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dh == s {
		ah = U
		goto Q
	}
	b3 = b2 + -1
	if b3 == 0 {
		goto e
	}
	aD = aD + 4
	b2 = b3
	goto aG
f:
	dj = m.Env.PyErr_GivenExceptionMatches(m, B, s)
	a = m.M
	aF = dj
	goto P
aF:
	aE = B
aH:
	if aE == 0 {
		goto aI
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if b4 != s {
		aE = b4
		goto aH
	}
	ah = U
	goto Q
aI:
	di = m.G14
	aF = base.B2i32(s == di)
	goto P
}
func Fn13061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bS, b, ax, P, ay, ag, az, ah, aA, ai, aB, bT, bU, aj, aC int32
	var ak, aD, al, aE, Q, bV, bW, bX, bY, bZ, aF, aG, am, an, b0, ao int32
	var ap, v, w, b1, b2, b3, b4, aH, d, aI, x, j, aJ, b5, b6, b7 int32
	var b8, aq, b9, ca, cb, cc, c, aK, aL, aM, aN, aO, aP, cd, ar, ce int32
	var E, aQ, aR, cf, cg, ch, aS, l, aT, aU, aV, aW, R, S, y, e int32
	var aX, aY, aZ, ci, cj, T, ck, cl, cm, cn, co, cp, h, a0, a1, U int32
	var a2, a3, cq, F, cr, a4, cs, ct, cu, cv, cw, as, a5, a6, a7, cx int32
	var at, cy, G, a8, a9, cz, cA, cB, ba, n, bb, bc, bd, be, V, z int32
	var k, bf, cC, au, cD, H, bg, bh, cE, cF, cG, bi, o, A, bj, bk int32
	var f, bl, bm, bn, bo, bp, cH, cI, W, cJ, cK, cL, cM, cN, cO, i int32
	var bq, br, bs, X, bt, bu, bv, bw, g, I, J, K, B, C, D, p int32
	var q, r, s, t, bx, Y, L, by, bz, Z, bA, bB, aa, bC, bD, ab int32
	var bE, bF, N, ac, cP, cQ, cR, ad, bG, bH, ae, bI, bJ, af, bK, bL int32
	var bM, O int32
	var cS, cT int64
	var cU, bN, u, av, bO, bP, bQ, bR, cV, cW, cX, cY, cZ, c0 float64
	_, _ = bX, cR
	aw = 0
	bS = m.G0
	b = bS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == aw {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto q
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 4883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30144
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, Q+122397, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	bM = m.G1
	Fn12988(m, bM+4874, 109, bM+779)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 4883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 30144
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, ac+122397, b+32)
	a = m.M
	goto e
R:
	N = w + 2
	goto d
S:
	N = w + 3
	goto d
T:
	N = l2 + an
	goto d
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
U:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G35
	b6 = m.G1
	if aJ != b5 {
		goto V
	}
	cU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	u = cU
i:
	av = base.F64_copysign(base.F64_sub(u, base.F64_trunc(u)), u)
	bO = float64(0)
	if base.F64_lt(av, bO) != 0 {
		goto W
	}
	bP = bO
X:
	bQ = float64(0)
	if base.F64_ne(av, bQ) != 0 {
		goto Y
	}
	bR = bQ
Z:
	cc = m.Env.PyFloat_FromDouble(m, bR)
	a = m.M
	c = cc
aa:
	aK = 0
	if c != 0 {
		goto ab
	}
	aL = aK
ac:
	aM = 0
	p = aM
	q = d
	r = aM
	s = aL
	t = 110
b:
	Fn12981(m, p)
	a = m.M
	Fn12981(m, r)
	a = m.M
	Fn12981(m, s)
	a = m.M
	bx = m.G1
	Fn12988(m, bx+4874, t, bx+779)
	a = m.M
	Y = q
	L = 0
ad:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		O = L
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		O = L
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		O = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = L
	goto g
u:
	aF = 3
	aG = l2 & aF
	if aG == aF {
		ap = l2
		goto ae
	}
	am = b + 80 + l2<<2
	an = 0
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b0 == 0 {
		goto T
	}
	ao = an + 1
	if aG^ao != 3 {
		am = am + 4
		an = ao
		goto af
	}
	ap = l2 + ao
ae:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 80 + ap<<2
	w = ap
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 == 0 {
		N = w
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b2 != 0 {
		goto ah
	}
	N = w + 1
	goto d
O:
	bY = m.G1
	bZ = Fn13028(m, l3, ay, b+64, b+80, l2, P, bY+4883)
	a = m.M
	if bZ < 0 {
		goto e
	}
	goto u
q:
	if l2 != 3 {
		goto Q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto h
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	bT = m.G1
	bU = Fn13028(m, l3, ay, b+64, b+80, l2, P, bT+4883)
	a = m.M
	if bU < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto u
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto r
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	goto s
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b4 == 0 {
		goto S
	}
	aH = w + 4
	if aH != 3 {
		v = v + 16
		w = aH
		goto ag
	}
	goto h
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aP = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[246])))
	ar = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[247])))
	ce = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ar, ce)
	a = m.M
	if E == 0 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		l = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
	l = E
w:
	aT = 0
	aU = Fn13043(m, c, l)
	a = m.M
	if aT <= aU {
		goto ap
	}
	I = l
	J = aT
	K = 111
j:
	p = I
	q = c
	r = 0
	s = J
	t = K
	goto b
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[248])))
	b8 = m.G36
	if aJ != b8 {
		goto aq
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq&1 != 0 {
		u = float64(0)
		goto i
	}
	if 15 < uint32(aq) {
		goto ar
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = base.F64_convert_i32_s(b9 * (1 - aq&2))
	goto i
aq:
	cb = m.Env.PyNumber_Remainder(m, d, b7)
	a = m.M
	c = cb
	goto aa
ar:
	bN = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bN, float64(-1)) != 0 {
		u = bN
		goto i
	}
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		u = float64(-1)
		goto i
	}
	aL = 0
	goto ac
W:
	bP = float64(1)
	goto X
Y:
	bR = base.F64_add(av, bP)
	goto Z
c:
	p = 0
	q = c
	r = B
	s = C
	t = D
	goto b
x:
	B = 0
	C = aK
	D = 111
	goto c
ao:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto as
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aR, cg)
	a = m.M
	if ch == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aS = Fn13060(m, ar)
	a = m.M
	if aS == 0 {
		goto x
	}
	l = aS
	goto w
ap:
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
	if aU == 0 {
		goto at
	}
	R = 0
	S = 112
	y = Fn13031(m, x, j)
	a = m.M
	if y != 0 {
		goto au
	}
	B = 0
	C = R
	D = S
	goto c
a:
	Y = c
	L = g
	goto ad
at:
	cq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[249])))
	cr = m.G5
	if F == cr {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G35
	if a4 != cs {
		goto av
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = *(*float64)(unsafe.Add(a, uint32(F)+8))
	if base.F64_lt(cX, cY) != 0 {
		goto A
	}
B:
	a7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[246])))
	at = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[250])))
	cy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cx, at, cy)
	a = m.M
	if G == 0 {
		goto aw
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		n = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
	n = G
C:
	bb = 0
	bc = Fn13043(m, c, n)
	a = m.M
	if bb <= bc {
		goto ax
	}
	B = n
	C = bb
	D = 115
	goto c
au:
	e = Fn13059(m, y, c)
	a = m.M
	if e == 0 {
		I = y
		J = R
		K = S
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G35
	cj = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[251])))
	if aZ != ci {
		goto ay
	}
	ck = m.G5
	if T == ck {
		goto az
	}
	cV = *(*float64)(unsafe.Add(a, uint32(T)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cl = m.Env.PyFloat_FromDouble(m, base.F64_mul(cV, cW))
	a = m.M
	h = cl
o:
	if h == 0 {
		B = e
		C = R
		D = S
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	U = Fn13030(m, j, h)
	a = m.M
	if U == 0 {
		I = h
		J = R
		K = S
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		g = U
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		g = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = U
	goto a
ay:
	cn = m.G36
	if aZ != cn {
		goto aA
	}
	co = Fn13063(m, e, T)
	a = m.M
	h = co
	goto o
az:
	cm = Fn13062(m, e)
	a = m.M
	h = cm
	goto o
aA:
	cp = m.Env.PyNumber_Multiply(m, e, T)
	a = m.M
	h = cp
	goto o
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		g = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	g = x
	goto a
F:
	a5 = 0
	if a5 <= as {
		goto aB
	}
	B = 0
	C = a5
	D = 113
	goto c
z:
	cv = m.Env.PyObject_RichCompare(m, c, F, int32(0))
	a = m.M
	cw = Fn13039(m, cv)
	a = m.M
	as = cw
	goto F
av:
	ct = m.G36
	if a4 != ct {
		goto z
	}
	if c == F {
		goto B
	}
	cu = Fn13038(m, c, F)
	a = m.M
	as = cu
	goto F
aB:
	if as == 0 {
		goto B
	}
	goto A
G:
	bw = 0
	B = bw
	C = bw
	D = 115
	goto c
aw:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aC
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, a9, cA)
	a = m.M
	if cB == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	ba = Fn13060(m, at)
	a = m.M
	if ba == 0 {
		goto G
	}
	n = ba
	goto C
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if bc == 0 {
		goto aD
	}
	V = 0
	z = 116
	k = Fn13031(m, x, j)
	a = m.M
	if k != 0 {
		goto aE
	}
	I = V
	J = 0
	K = z
	goto j
I:
	p = V
	q = c
	r = k
	s = 0
	t = z
	goto b
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv <= 1073741823 {
		goto aF
	}
	g = j
	goto a
aE:
	bf = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[246])))
	au = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[250])))
	cD = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cC, au, cD)
	a = m.M
	if H == 0 {
		goto aG
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		o = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
	o = H
J:
	A = Fn13031(m, o, c)
	a = m.M
	if A != 0 {
		goto aH
	}
	p = o
	q = c
	r = k
	s = 0
	t = z
	goto b
aG:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aI
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bh, cF)
	a = m.M
	if cG == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bi = Fn13060(m, au)
	a = m.M
	if bi == 0 {
		goto I
	}
	o = bi
	goto J
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	f = Fn13059(m, k, A)
	a = m.M
	if f == 0 {
		p = V
		q = c
		r = k
		s = A
		t = z
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cH = m.G35
	cI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[251])))
	if bp != cH {
		goto aJ
	}
	cJ = m.G5
	if W == cJ {
		goto aK
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(W)+8))
	c0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cK = m.Env.PyFloat_FromDouble(m, base.F64_mul(cZ, c0))
	a = m.M
	i = cK
p:
	if i != 0 {
		goto aL
	}
	bq = 0
	p = f
	q = c
	r = bq
	s = bq
	t = z
	goto b
aJ:
	cM = m.G36
	if bp != cM {
		goto aM
	}
	cN = Fn13063(m, f, W)
	a = m.M
	i = cN
	goto p
aK:
	cL = Fn13062(m, f)
	a = m.M
	i = cL
	goto p
aM:
	cO = m.Env.PyNumber_Multiply(m, f, W)
	a = m.M
	i = cO
	goto p
aL:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	X = Fn13030(m, j, i)
	a = m.M
	if X == 0 {
		I = V
		J = i
		K = z
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		g = X
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		g = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = X
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
	g = j
	goto a
}
func Fn14139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, V, cd, C, ap, W, aq, X, ar, Y, as, Z, at, aa, ce int32
	var cf, ab, au, ac, av, ad, aw, ae, ax, D, cg, ch, ci, af, cj, ck int32
	var ay, az, ag, aA, ah, cl, aB, aC, ai, p, q, cm, cn, co, cp, aD int32
	var aE, cq, aj, aF, aG, aH, k, r, cr, aI, cs, aJ, ct, cu, l, aK int32
	var aL, aM, aN, aO, aP, aQ, cv, ak, cw, u, aR, aS, cx, cy, cz, aT int32
	var n, aU, aV, aW, aX, cA, aY, cB, aZ, cC, cD, s, a0, cE, cF, c int32
	var a1, a2, a3, a4, a5, cG, cH, a6, a7, E, a8, cI, a9, al, ba, bb int32
	var v, cJ, cK, cL, cM, bc, bd, be, cN, cO, cP, F, bf, am, bg, an int32
	var bh, bi, w, x, bj, bk, e, bl, bm, cQ, ao, g, y, cR, cS, bn int32
	var bo, bp, bq, br, f, o, cT, bs, bt, bu, bv, bw, bx, G, by, z int32
	var bz, bA, bB, bC, bD, bE, bF, bG, cU, bH, bI, cV, cW, cX, h, t int32
	var bJ, bK, bL, H, I, J, bM, bN, i, j, bO, bP, bQ, bR, bS, K int32
	var bT, d, L, bU, bV, N, bW, bX, O, bY, bZ, P, b0, b1, A, Q int32
	var cY, cZ, c0, R, b2, b3, S, b4, b5, T, b6, b7, U, b8, b9, ca int32
	var B int32
	var cb, c1, c2 int64
	_, _, _, _, _ = ci, cM, cP, cX, c0
	cc = m.G0
	b = cc - 160
	m.G0 = b
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	V = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	c1 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	if l3 == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto t
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 30144
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, D+122397, b+48)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if S == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if T == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if U == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	ca = m.G1
	Fn13806(m, ca+97293, 512, ca+2690)
	a = m.M
	B = 0
g:
	m.G0 = b + 160
	return B
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if R == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 30144
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Q+122397, b+80)
	a = m.M
	goto e
R:
	A = q + 2
	goto b
S:
	A = q + 3
	goto b
h:
	cq = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cq != aj {
		goto T
	}
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		d = aF
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	d = aH
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if L == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if O == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if P == 0 {
		B = d
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		B = d
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		B = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = d
	goto g
x:
	ay = 0
	az = (ay - l2) & 3
	if az == ay {
		ai = l2
		goto U
	}
	ag = b + 144 + l2<<2
	aA = az
	ah = l2
V:
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cl == 0 {
		A = ah
		goto b
	}
	aB = ah + 1
	aC = aA + -1
	if aC != 0 {
		ag = ag + 4
		aA = aC
		ah = aB
		goto V
	}
	ai = aB
U:
	if uint32(l2+-1) < 3 {
		goto h
	}
	p = b + 144 + ai<<2
	q = ai
W:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if cm == 0 {
		A = q
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cn != 0 {
		goto X
	}
	A = q + 1
	goto b
O:
	af = 0
	cj = m.G1
	ck = Fn14062(m, l3, ap, b+112, af, b+144, l2, C, cj+98082, af)
	a = m.M
	if ck < af {
		goto e
	}
	goto x
t:
	if l2 != 4 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	goto h
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = 0
	ce = m.G1
	cf = Fn14062(m, l3, ap, b+112, aa, b+144, l2, C, ce+98082, aa)
	a = m.M
	if cf < aa {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto x
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	goto v
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	goto w
X:
	co = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if co == 0 {
		goto R
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cp == 0 {
		goto S
	}
	aD = 4
	aE = q + aD
	if aE != aD {
		p = p + 16
		q = aE
		goto W
	}
	goto h
T:
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cr = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[255])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aJ == 0 {
		goto ag
	}
	ct = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, r, aI)
	a = m.M
	l = ct
ah:
	if l != 0 {
		goto ai
	}
	K = 524
p:
	bT = m.G1
	Fn13806(m, bT+97293, K, bT+2690)
	a = m.M
	d = 0
	goto a
ag:
	cu = m.Env.PyObject_GetAttr(m, r, aI)
	a = m.M
	l = cu
	goto ah
ai:
	aK = m.Env.PyObject_IsSubclass(m, aj, l)
	a = m.M
	if aK != -1 {
		goto aj
	}
	h = l
	t = 524
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	bL = m.G1
	Fn13806(m, bL+97293, t, bL+2690)
	a = m.M
	d = 0
	goto a
d:
	if j == 0 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bS = m.G1
	Fn13806(m, bS+97293, 527, bS+2690)
	a = m.M
	d = 0
	goto a
z:
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		i = I
		j = J
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		i = I
		j = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = I
	j = J
	goto d
aj:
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
	if aK == 0 {
		goto ak
	}
	aN = m.G31
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		d = aN
		goto a
	}
	aP = m.G31
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	d = aP
	goto a
ak:
	aQ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[256])))
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[257])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ak, cw)
	a = m.M
	if u == 0 {
		goto al
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		n = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
	n = u
B:
	aU = m.Env.PyObject_IsSubclass(m, aj, n)
	a = m.M
	if aU != -1 {
		goto am
	}
	h = n
	t = 526
	goto c
al:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto C
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aS, cy)
	a = m.M
	if cz != 0 {
		goto an
	}
	K = 526
	goto p
C:
	aT = Fn13809(m, ak)
	a = m.M
	if aT != 0 {
		n = aT
		goto B
	}
	K = 526
	goto p
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
am:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aU == 0 {
		goto ao
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + 1
ap:
	cA = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[255])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aZ == 0 {
		goto aq
	}
	cC = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, r, aY)
	a = m.M
	s = cC
ar:
	if s != 0 {
		goto as
	}
	a0 = 0
	H = k
	I = a0
	J = a0
	goto z
E:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bG = 0
	cU = Fn14141(m)
	a = m.M
	if cU != 0 {
		i = bG
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bH = m.G1
	if g != 0 {
		goto at
	}
	bI = 30144
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH + bI
	cV = m.G25
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bH+59132, b+32)
	a = m.M
	i = bG
	j = g
	goto d
s:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		d = z
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = z
	goto a
av:
	G = 0
	Fn13839(m, f, G, G, G)
	a = m.M
	by = m.G1
	Fn13806(m, by+97293, 530, by+2690)
	a = m.M
	z = G
	goto s
ao:
	bv = m.G30
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		d = bv
		goto a
	}
	bx = m.G30
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	d = bx
	goto a
aq:
	cD = m.Env.PyObject_GetAttr(m, r, aY)
	a = m.M
	s = cD
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	c = m.Env.PyObject_VectorcallMethod(m, cF, b+112, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if c == 0 {
		K = 527
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = m.G21
	if a5 == cG {
		goto aw
	}
	cH = m.G20
	if a5 != cH {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 2 {
		v = a6
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		a9 = a7
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = cI
ay:
	al = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if ba <= 1073741823 {
		an = al
		bh = ba
		bi = E
		goto K
	}
	w = al
	x = E
L:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		f = w
		o = x
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk == 0 {
		bp = c
		bq = w
		br = x
		goto M
	}
	f = w
	o = x
i:
	cT = m.G5
	if f != cT {
		goto av
	}
	bs = m.G31
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		z = bs
		goto s
	}
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	z = bu
	goto s
M:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bq
	o = br
	goto i
ax:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto az
	}
	h = c
	t = 527
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
	w = an
	x = bi
	goto L
aA:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
aB:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= bg {
		w = am
		x = F
		goto L
	}
	an = am
	bh = bg
	bi = F
	goto K
J:
	if v < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cJ = m.G1
	cK = m.G25
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, cJ+122481, b)
	a = m.M
	h = c
	t = 527
	goto c
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb == 2 {
		goto aA
	}
	v = bb
	goto J
aC:
	bc = 527
	if v < 0 {
		h = c
		t = bc
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	bd = m.G1
	if v != 0 {
		goto aD
	}
	be = 30144
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + be
	cN = m.G25
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, bd+59132, b+16)
	a = m.M
	h = c
	t = bc
	goto c
aD:
	be = 122975
	goto aE
az:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	g = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g == 0 {
		bD = 0
		goto E
	}
	y = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y == 0 {
		bD = 1
		goto E
	}
	cR = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cS = Fn14140(m, cR)
	a = m.M
	if cS < 0 {
		H = y
		I = e
		J = g
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		f = y
		o = g
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		f = y
		o = g
		goto i
	}
	bp = e
	bq = y
	br = g
	goto M
at:
	bI = 122975
	goto au
}
