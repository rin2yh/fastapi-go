//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p101"
	"unsafe"
)

func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bP, d, bQ, U, V, aj, W, bR, bS, t, K, bT, bU, bV, L int32
	var ak, x, al, am, j, X, c, y, u, Y, e, an, ao, bW, bX, b int32
	var ap, aq, bY, bZ, b0, ar, b1, as, at, au, b2, av, aw, b3, b4, ax int32
	var b5, ay, az, b6, b7, aA, aB, b8, aC, b9, aD, ca, aE, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, p, l, cl, cm, cn, co, aF, aG, aH int32
	var aI, aJ, cp, Z, cq, A, aK, aL, cr, cs, ct, aM, n, cu, aN, cv int32
	var aO, cw, cx, k, N, aP, B, cy, cz, aa, ab, aQ, aR, aS, aT, aU int32
	var C, z, aV, aW, q, aX, aY, aZ, a0, a1, a2, a3, O, a4, cA, cB int32
	var ac, a5, ad, a6, a7, a8, a9, cC, cD, cE, ba, cF, bb, bc, bd, cG int32
	var be, bf, cH, cI, bg, cJ, bh, bi, cK, cL, bj, bk, cM, bl, cN, bm int32
	var cO, bn, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, v, cZ, ae, bo int32
	var af, bp, o, c0, c1, c2, c3, bq, br, s, bs, r, bt, P, bu, c4 int32
	var c5, D, E, F, bv, bw, bx, by, bz, G, c6, c7, bA, f, g, h int32
	var i, bB, ag, H, ah, I, bC, bD, bE, bF, bG, bH, Q, R, bI, bJ int32
	var w, S, bK, bL, bM, bN, T, c8, c9, da, bO, J int32
	var db int64
	_, _, _, _ = bV, cj, cX, da
	ai = 0
	bP = m.G0
	d = bP - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ai
	bQ = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = db
	if l3 == ai {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = T + 23345
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = T + 106664
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, T+106044, d+32)
	a = m.M
c:
	bO = m.G1
	Fn277(m, bO+23341, 171, bO+2009)
	a = m.M
	J = 0
e:
	m.G0 = d + 112
	return J
T:
	if t == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
i:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
U:
	am = 0
	j = m.Env.PyList_New(m, am)
	a = m.M
	if j == am {
		goto V
	}
	X = 0
	c = x
	y = X
	u = X
	Y = X
W:
	e = m.Env.PyLong_FromSsize_t(m, Y)
	a = m.M
	if e != 0 {
		goto X
	}
	f = c
	g = u
	h = y
	i = 174
a:
	bB = m.G1
	Fn277(m, bB+23341, i, bB+2009)
	a = m.M
	ag = f
	H = g
	ah = 0
	I = h
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if I == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if H == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if ag == 0 {
		w = ah
		goto l
	}
	Q = ag
	R = ah
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		w = R
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		w = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	w = R
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if S == 0 {
		J = w
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		J = w
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		J = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	J = w
	goto e
t:
	if l2 != 1 {
		goto S
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = L
	x = L
	goto i
u:
	W = 0
	bR = m.G1
	bS = Fn411(m, l3, l1+l2<<2, d+96, W, d+92, l2, U, bR+23345, W)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if bS < W {
		goto T
	}
	if l2 != 0 {
		x = t
		goto i
	}
	if t != 0 {
		x = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = K + 23345
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K + 106664
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+106044, d+64)
	a = m.M
	goto c
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = V
	goto u
f:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	bA = m.Env.PyUnicode_Join(m, c7, j)
	a = m.M
	if bA != 0 {
		ag = G
		H = b
		ah = bA
		I = e
		goto Y
	}
	f = G
	g = b
	h = e
	i = 183
	goto a
w:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		G = s
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		G = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = s
	goto f
V:
	bx = m.G1
	Fn277(m, bx+23341, 173, bx+2009)
	a = m.M
	Q = x
	R = 0
	goto Z
m:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		f = D
		g = b
		h = e
		i = F
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		f = D
		g = b
		h = e
		i = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = D
	g = b
	h = e
	i = F
	goto a
ac:
	r = m.Env.PyNumber_ToBase(m, s, int32(16))
	a = m.M
	if r != 0 {
		goto ad
	}
	f = s
	g = b
	h = e
	i = 182
	goto a
X:
	if y == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2])))
	b = m.Env.PyNumber_Lshift(m, bX, e)
	a = m.M
	if b == 0 {
		f = c
		g = u
		h = e
		i = 175
		goto a
	}
	if u == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G27
	if bY != bZ {
		goto ae
	}
	b0 = m.G5
	if b == b0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ar) {
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = b1 * (1 - ar&3)
	if as != 0 {
		goto ag
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		l = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	l = c
x:
	cl = m.G26
	if l == cl {
		goto y
	}
	cm = m.G14
	if l == cm {
		goto y
	}
	cn = m.G5
	if l != cn {
		goto ah
	}
y:
	co = m.G26
	aG = base.B2i32(l == co)
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aG == 0 {
		s = c
		goto A
	}
	aJ = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cp, Z, cq)
	a = m.M
	if A == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		n = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	n = A
B:
	cu = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[5])))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aO == 0 {
		goto ak
	}
	cw = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, n, aN)
	a = m.M
	k = cw
al:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto am
	}
	if 1073741823 < N {
		goto C
	}
	aP = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	B = m.Env.PyNumber_ToBase(m, b, int32(16))
	a = m.M
	if B == 0 {
		goto an
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cz = m.G32
	if cy == cz {
		goto ao
	}
	aU = -2147483646
	C = k
	z = 0
	aV = d + 100
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = z
	aW = 0
	q = Fn261(m, C, aV, aU, aW)
	a = m.M
	if z == aW {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if q != 0 {
		goto aq
	}
	f = c
	g = b
	h = e
	i = 177
	goto a
b:
	if p != 0 {
		l = p
		goto x
	}
	f = c
	g = b
	h = e
	i = 176
	goto a
ae:
	ck = m.Env.PyNumber_And(m, c, b)
	a = m.M
	p = ck
	goto b
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if aB == 0 {
		goto g
	}
	b8 = m.G39
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	if b8 != aC {
		p = aC
		goto b
	}
	b9 = m.G39
	aD = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aD {
		goto g
	}
	ca = m.G39
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = aE
	if aE != 0 {
		goto g
	}
	cb = m.G39
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 38
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cd
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 96
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, cg+106444, d)
	a = m.M
	f = c
	g = b
	h = e
	i = 176
	goto a
F:
	b5 = m.G27
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+48))
	if ay == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	if az == 0 {
		goto p
	}
	b6 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	p = b6
	goto b
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if b4&1 == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		p = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
	p = b
	goto b
ag:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(au) {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = b2 * (1 - au&3)
	if av != 0 {
		goto ar
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		p = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 1
	p = b
	goto b
ar:
	b3 = m.Env.PyLong_FromSsize_t(m, av&as)
	a = m.M
	p = b3
	goto b
ah:
	aF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto ai
	}
	D = c
	E = l
	F = 176
	goto m
A:
	bs = Y + 1
	if bs != 32 {
		c = s
		y = e
		u = b
		Y = bs
		goto W
	}
	goto ac
aj:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto G
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aL, cs)
	a = m.M
	if ct != 0 {
		goto as
	}
	f = c
	g = b
	h = e
	i = 177
	goto a
G:
	aM = Fn278(m, Z)
	a = m.M
	if aM != 0 {
		n = aM
		goto B
	}
	f = c
	g = b
	h = e
	i = 177
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	cx = m.Env.PyObject_GetAttr(m, n, aN)
	a = m.M
	k = cx
	goto al
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = m.G27
	if cC != cD {
		goto at
	}
	cE = m.G5
	if b == cE {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ba) {
		goto au
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cF * (1 - ba&3)
	if bb != 0 {
		goto av
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		v = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 1
	v = b
d:
	if v != 0 {
		goto aw
	}
	f = c
	g = b
	h = e
	i = 178
	goto a
an:
	ad = 177
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		f = c
		g = b
		h = e
		i = ad
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		f = c
		g = b
		h = e
		i = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = c
	g = b
	h = e
	i = ad
	goto a
am:
	ac = 177
	if 1073741823 < N {
		f = c
		g = b
		h = e
		i = ac
		goto a
	}
	a5 = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		f = c
		g = b
		h = e
		i = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = c
	g = b
	h = e
	i = ac
	goto a
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aQ + 1
ax:
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto J
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aU = 3
	C = aa
	z = ab
	aV = d + 96
	goto ap
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a3 <= O {
		goto K
	}
	if O <= a3>>1 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a4 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O + 1
	cA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cA+O<<2))) = q
	goto H
K:
	cB = m.Env.PyList_Append(m, j, q)
	a = m.M
	if cB != -1 {
		goto H
	}
	D = c
	E = q
	F = 177
	goto m
s:
	c0 = m.G26
	if o == c0 {
		goto L
	}
	c1 = m.G14
	if o == c1 {
		goto L
	}
	c2 = m.G5
	if o != c2 {
		goto aA
	}
L:
	c3 = m.G26
	br = base.B2i32(o == c3)
aB:
	if br == 0 {
		G = o
		goto f
	}
	s = o
	goto A
M:
	if 1073741823 < af {
		goto N
	}
	bp = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	o = bo
	goto s
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	bo = c
	af = ae
	goto M
at:
	cY = m.Env.PyNumber_InPlaceXor(m, c, b)
	a = m.M
	v = cY
	goto d
r:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+48))
	if bj == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	if bk == 0 {
		goto h
	}
	cM = m.G39
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	if cM != bl {
		v = bl
		goto d
	}
	cN = m.G39
	bm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bm {
		goto h
	}
	cO = m.G39
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = bn
	if bn != 0 {
		goto h
	}
	cP = m.G39
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 15710
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cR
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 96
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, cU+106444, d+16)
	a = m.M
	f = c
	g = b
	h = e
	i = 178
	goto a
P:
	cJ = m.G27
	bh = *(*int32)(unsafe.Add(a, uint32(cJ)+48))
	if bh == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if bi == 0 {
		goto r
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	v = cK
	goto d
au:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cI&1 == 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		o = c
		goto s
	}
	ae = bg + 1
	goto O
av:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bd) {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = cG * (1 - bd&3)
	if be != 0 {
		goto aC
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		o = c
		goto s
	}
	ae = bf + 1
	goto O
aC:
	cH = m.Env.PyLong_FromSsize_t(m, be^bb)
	a = m.M
	v = cH
	goto d
aw:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = v
	af = cZ
	goto M
aA:
	bq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aB
	}
	f = o
	g = b
	h = e
	i = 179
	goto a
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bt <= P {
		goto Q
	}
	if P <= bt>>1 {
		goto Q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bu + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c4+P<<2))) = r
	goto w
Q:
	c5 = m.Env.PyList_Append(m, j, r)
	a = m.M
	if c5 != -1 {
		goto w
	}
	D = s
	E = r
	F = 182
	goto m
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, g, bT, E, F, af, G, ag, H, ah, I, ai, J, aj, K int32
	var ak, L, al, N, bU, bV, bW, bX, am, bY, bZ, b0, b1, O, an, b2 int32
	var b3, P, ao, b4, b5, Q, ap, b6, b7, R, aq, ar, b8, as, b9, at int32
	var S, au, ca, av, cb, aw, T, cc, k, cd, ce, cf, l, ax, ay, U int32
	var az, V, aA, W, aB, X, aC, Y, aD, n, aE, aF, Z, aG, cg, aH int32
	var ch, aI, ci, cj, ck, cl, aa, aJ, cm, cn, ab, aK, co, cp, ac, aL int32
	var cq, cr, ad, aM, aN, cs, aO, ct, aP, ae, aQ, cu, aR, cv, aS, h int32
	var i, cw, aT, aU, aV, aW, aX, c, cx, aY, cy, d, cz, aZ, a0, a1 int32
	var cA, cB, cC, o, a2, a3, p, a4, a5, q, a6, a7, r, a8, a9, s int32
	var ba, bb, t, bc, bd, u, be, bf, bg, cD, bh, bi, cE, bj, cF, bk int32
	var cG, cH, bl, cI, bm, cJ, bn, cK, cL, bo, cM, bp, cN, bq, cO, cP int32
	var br, cQ, bs, cR, bt, cS, cT, bu, cU, bv, cV, bw, cW, cX, bx, by int32
	var bz, bA, e, bB, f, v, bC, bD, w, bE, bF, x, bG, bH, y, bI int32
	var bJ, z, bK, bL, A, bM, bN, B, bO, bP, C, bQ, bR, j int32
	var D, cY, cZ, c0, c1 int64
	_, _, _ = cf, cz, cC
	bS = m.G0
	b = bS - 144
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	g = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	if l3 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 86521
	cz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	aZ = d + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 1 {
		goto N
	}
	a0 = 7
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	if l2 < 1 {
		goto P
	}
	a1 = d + 29040
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, d+106044, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	bg = m.G1
	Fn277(m, bg+83762, 443, bg+2009)
	a = m.M
	j = 0
c:
	m.G0 = b + 144
	return j
B:
	bi = 0
	if bi <= bh {
		goto R
	}
	e = 457
a:
	bB = m.G1
	Fn277(m, bB+83762, e, bB+2009)
	a = m.M
	f = bi
C:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if A == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == 0 {
		j = f
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		j = f
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = f
	goto c
S:
	cD = m.Env.PyObject_SetAttr(m, c, aT, aX)
	a = m.M
	bh = cD
	goto B
d:
	cw = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[12])))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aY == 0 {
		goto S
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, aX)
	a = m.M
	bh = cy
	goto B
t:
	switch l2 + -1 {
	case 0:
		aF = 0
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto T
	default:
		goto K
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
u:
	N = 0
	bU = m.G1
	bV = Fn411(m, l3, l1+l2<<2, b+64, N, b+112, l2, E, bU+86521, N)
	a = m.M
	if bV < N {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bW != 0 {
		goto U
	}
	bX = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < am {
		goto V
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = am + 1
V:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 != 0 {
		goto W
	}
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[11])))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b2 != 0 {
		goto Y
	}
	b3 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[11])))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 != 0 {
		goto aa
	}
	b5 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[11])))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b6 != 0 {
		goto ac
	}
	b7 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ar != 0 {
		S = ar
		goto ae
	}
	b8 = m.G14
	as = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < as {
		goto af
	}
	b9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b9))) = as + 1
af:
	at = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	S = at
ae:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au != 0 {
		T = au
		goto ag
	}
	ca = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < av {
		goto ah
	}
	cb = m.G14
	*(*int32)(unsafe.Add(a, uint32(cb))) = av + 1
ah:
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	T = aw
ag:
	if l2 != 0 {
		h = S
		i = T
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cc != 0 {
		h = S
		i = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106664
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, k+106044, b+32)
	a = m.M
	goto e
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto u
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto v
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto w
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	goto x
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	goto z
J:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	goto A
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		aH = aF
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aH = cg
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	if aH != 0 {
		goto aq
	}
	ch = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aI {
		goto ar
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aI + 1
ar:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ck != 0 {
		goto as
	}
	cl = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[11])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
as:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cm != 0 {
		goto au
	}
	cn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[11])))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
au:
	co = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if co != 0 {
		goto aw
	}
	cp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[11])))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cq != 0 {
		goto ay
	}
	cr = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[11])))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN != 0 {
		ae = aN
		goto aA
	}
	cs = m.G14
	aO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aO {
		goto aB
	}
	ct = m.G14
	*(*int32)(unsafe.Add(a, uint32(ct))) = aO + 1
aB:
	aP = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	ae = aP
aA:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ != 0 {
		h = ae
		i = aQ
		goto d
	}
	cu = m.G14
	aR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aR {
		goto aC
	}
	cv = m.G14
	*(*int32)(unsafe.Add(a, uint32(cv))) = aR + 1
aC:
	aS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	h = ae
	i = aS
	goto d
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	aF = n
	goto D
F:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto E
G:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto F
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto G
I:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto H
T:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto I
L:
	aZ = d + 8377
	goto M
N:
	a0 = 1
	goto O
P:
	a1 = d + 106664
	goto Q
R:
	cE = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[13])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bk == 0 {
		goto aJ
	}
	cG = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, aW)
	a = m.M
	bl = cG
aK:
	if 0 <= bl {
		goto aL
	}
	e = 458
	goto a
aJ:
	cH = m.Env.PyObject_SetAttr(m, c, bj, aW)
	a = m.M
	bl = cH
	goto aK
aL:
	cI = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[14])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if bn == 0 {
		goto aM
	}
	cK = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, aV)
	a = m.M
	bo = cK
aN:
	if 0 <= bo {
		goto aO
	}
	e = 459
	goto a
aM:
	cL = m.Env.PyObject_SetAttr(m, c, bm, aV)
	a = m.M
	bo = cL
	goto aN
aO:
	cM = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[15])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bq == 0 {
		goto aP
	}
	cO = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, aU)
	a = m.M
	br = cO
aQ:
	if 0 <= br {
		goto aR
	}
	e = 460
	goto a
aP:
	cP = m.Env.PyObject_SetAttr(m, c, bp, aU)
	a = m.M
	br = cP
	goto aQ
aR:
	cQ = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[16])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if bt == 0 {
		goto aS
	}
	cS = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, h)
	a = m.M
	bu = cS
aT:
	if 0 <= bu {
		goto aU
	}
	e = 461
	goto a
aS:
	cT = m.Env.PyObject_SetAttr(m, c, bs, h)
	a = m.M
	bu = cT
	goto aT
aU:
	cU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bw == 0 {
		goto aV
	}
	cW = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, i)
	a = m.M
	bx = cW
aW:
	if 0 <= bx {
		goto aX
	}
	e = 462
	goto a
aV:
	cX = m.Env.PyObject_SetAttr(m, c, bv, i)
	a = m.M
	bx = cX
	goto aW
aX:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		f = by
		goto C
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	f = bA
	goto C
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 9627
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 106664
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+106044, b+48)
	a = m.M
a:
	cf = m.G1
	Fn780(m, cf+9600, 1213, cf+2244)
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
	Fn780(m, ca+9600, 1223, ca+2244)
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
	Fn780(m, b7+9600, 1223, b7+2244)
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
	c6 = Fn1035(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G34
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+55209, b+32)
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
	Fn780(m, bP+9600, H, bP+2244)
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
	c5 = m.G32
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
	V = Fn772(m, F, bF, bG)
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
	Fn780(m, bA+9600, 1223, bA+2244)
	a = m.M
	p = 0
	u = e
	goto d
o:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G32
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn772(m, w, aH, aI)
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
	cz = m.G13
	if aN == cz {
		goto ab
	}
	cA = m.G11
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
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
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
	cW = m.G32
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn772(m, D, bo, bp)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[19])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[24])))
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
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn783(m, ae)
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
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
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
	cj = Fn927(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+9627, ad)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 9627
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 106664
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+106044, b+80)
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
	ar = cK + 29040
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
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+106128, b)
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
	aW = 29040
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G34
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+55209, b+16)
	a = m.M
	goto e
aw:
	aW = 106664
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 106664
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 29040
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn1038(m, cO, 3)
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
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn783(m, al)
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
	c1 = m.G20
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
	bz = Fn783(m, ao)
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
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, c, X, b2, E, Y, N, Z, O, aa, b3, b4, P, ab, Q, ac int32
	var F, b5, b6, b7, b8, b9, ad, R, S, ae, ca, af, ag, T, v, w int32
	var cb, cc, cd, ce, ah, ai, aj, ak, al, b, cf, am, cg, ch, an, U int32
	var ao, ap, aq, ci, ar, cj, ck, as, at, au, av, cl, aw, cm, cn, ax int32
	var ay, az, aA, co, aB, cp, cq, aC, cr, aD, cs, aE, ct, cu, i, cv int32
	var aF, cw, aG, cx, cy, k, aH, aI, l, aJ, aK, aL, aM, cz, aN, cA int32
	var aO, cB, cC, aP, aQ, aR, cD, aS, cE, aT, cF, cG, j, cH, aU, cI int32
	var aV, cJ, cK, n, o, aW, aX, aY, aZ, cL, a0, cM, a1, cN, cO, p int32
	var a2, a3, q, a4, a5, a6, a7, cP, a8, cQ, a9, cR, cS, ba, bb, bc int32
	var cT, bd, cU, be, cV, cW, f, cX, bf, cY, bg, cZ, c0, e, bh, bi int32
	var c1, bj, c2, bk, V, c3, c4, W, bl, c5, c6, c7, c8, bm, bn, r int32
	var bo, bp, c9, bq, da, br, db, dc, bs, bt, bu, dd, bv, de, bw, df int32
	var dg, bx, s, dh, by, di, bz, dj, dk, bA, bB, bC, bD, bE, bF, bG int32
	var bH, G, H, z, bI, bJ, bK, bL, t, x, y, bM, bN, g, h, bO int32
	var bP, d, bQ, bR, A, B, bS, bT, u, I, bU, bV, C, J, dl, dm int32
	var dn, K, bW, bX, L, bY, bZ, b0, D int32
	var do int64
	_, _ = b7, dn
	b1 = m.G0
	c = b1 - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	X = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b2
	do = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = do
	if l3 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 86521
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 29040
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+106044, c)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if L == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	b0 = m.G1
	Fn1193(m, b0+83223, 225, b0+2429)
	a = m.M
	D = 0
g:
	m.G0 = c + 80
	return D
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if K == 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J + 86521
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J + 29040
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, J+106044, c+32)
	a = m.M
	goto e
J:
	C = v + 2
	goto c
K:
	C = v + 3
	goto c
h:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[27])))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[28])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if am == 0 {
		goto L
	}
	cg = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, b, ak, aj)
	a = m.M
	an = cg
M:
	U = 0
	if U <= an {
		goto N
	}
	d = 231
a:
	bQ = m.G1
	Fn1193(m, bQ+83223, d, bQ+2429)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bR == 0 {
		u = U
		goto j
	}
	A = U
	B = bR
n:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		u = A
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		u = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = A
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I == 0 {
		D = u
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		D = u
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		D = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = u
	goto g
o:
	ad = (2 - l2) & 3
	if ad == 0 {
		T = l2
		goto O
	}
	R = l2
	S = c + 72 + l2<<2
	ae = ad
P:
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if ca == 0 {
		C = R
		goto c
	}
	af = R + 1
	ag = ae + -1
	if ag != 0 {
		R = af
		S = S + 4
		ae = ag
		goto P
	}
	T = af
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = T
	w = c + 72 + T<<2
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if cb == 0 {
		C = v
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cc != 0 {
		goto R
	}
	C = v + 1
	goto c
G:
	b8 = m.G1
	b9 = Fn1234(m, l3, Y, c+56, c+72, l2, E, b8+86521)
	a = m.M
	if b9 < 0 {
		goto e
	}
	goto o
l:
	if l2 != 2 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	goto h
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = O
	b3 = m.G1
	b4 = Fn1234(m, l3, Y, c+56, c+72, l2, E, b3+86521)
	a = m.M
	if b4 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto o
H:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	goto m
R:
	cd = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cd == 0 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ce == 0 {
		goto K
	}
	ah = v + 4
	if ah != 2 {
		v = ah
		w = w + 16
		goto Q
	}
	goto h
L:
	ch = m.Env.PyObject_SetAttr(m, b, ak, aj)
	a = m.M
	an = ch
	goto M
N:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[29])))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[30])))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ar == 0 {
		goto W
	}
	cj = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, b, aq, ap)
	a = m.M
	as = cj
X:
	if 0 <= as {
		goto Y
	}
	d = 232
	goto a
W:
	ck = m.Env.PyObject_SetAttr(m, b, aq, ap)
	a = m.M
	as = ck
	goto X
Y:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aw == 0 {
		goto Z
	}
	cm = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, b, av, au)
	a = m.M
	ax = cm
aa:
	if 0 <= ax {
		goto ab
	}
	d = 233
	goto a
Z:
	cn = m.Env.PyObject_SetAttr(m, b, av, au)
	a = m.M
	ax = cn
	goto aa
ab:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34])))
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if aB == 0 {
		goto ac
	}
	cp = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, b, aA, az)
	a = m.M
	aC = cp
ad:
	if 0 <= aC {
		goto ae
	}
	d = 234
	goto a
ac:
	cq = m.Env.PyObject_SetAttr(m, b, aA, az)
	a = m.M
	aC = cq
	goto ad
ae:
	cr = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[32])))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aE == 0 {
		goto af
	}
	ct = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	i = ct
ag:
	if i != 0 {
		goto ah
	}
	d = 235
	goto a
af:
	cu = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	i = cu
	goto ag
ah:
	cv = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[34])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aG == 0 {
		goto ai
	}
	cx = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, aF)
	a = m.M
	k = cx
aj:
	aH = 235
	if k == 0 {
		bG = aH
		bH = i
		goto p
	}
	aI = 0
	l = Fn1251(m, i, k, aI)
	a = m.M
	if l == aI {
		G = k
		H = aH
		z = i
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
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
	cz = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[35])))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if aO == 0 {
		goto ak
	}
	cB = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, b, aN, l)
	a = m.M
	aP = cB
al:
	if 0 <= aP {
		goto am
	}
	g = 235
	h = l
b:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		d = g
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = g
	goto a
ai:
	cy = m.Env.PyObject_GetAttr(m, b, aF)
	a = m.M
	k = cy
	goto aj
d:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if y == 0 {
		d = x
		goto a
	}
	g = x
	h = y
	goto b
t:
	t = bK
	x = bL
	y = 0
	goto d
k:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if G == 0 {
		d = H
		goto a
	}
	bK = G
	bL = H
	goto t
p:
	G = 0
	H = bG
	z = bH
	goto k
ak:
	cC = m.Env.PyObject_SetAttr(m, b, aN, l)
	a = m.M
	aP = cC
	goto al
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cD = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aT == 0 {
		goto an
	}
	cF = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	j = cF
ao:
	if j != 0 {
		goto ap
	}
	d = 236
	goto a
an:
	cG = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	j = cG
	goto ao
ap:
	cH = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[32])))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aV == 0 {
		goto aq
	}
	cJ = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, b, aU)
	a = m.M
	n = cJ
ar:
	if n != 0 {
		goto as
	}
	g = 236
	h = j
	goto b
aq:
	cK = m.Env.PyObject_GetAttr(m, b, aU)
	a = m.M
	n = cK
	goto ar
as:
	o = Fn1251(m, j, n, 0)
	a = m.M
	if o == 0 {
		t = n
		x = 236
		y = j
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	cL = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[34])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a1 == 0 {
		goto at
	}
	cN = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	p = cN
au:
	a2 = 236
	if p == 0 {
		bG = a2
		bH = o
		goto p
	}
	a3 = 0
	q = Fn1251(m, o, p, a3)
	a = m.M
	if q == a3 {
		G = p
		H = a2
		z = o
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	cP = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[36])))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if a9 == 0 {
		goto av
	}
	cR = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, b, a8, q)
	a = m.M
	ba = cR
aw:
	if 0 <= ba {
		goto ax
	}
	g = 236
	h = q
	goto b
at:
	cO = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	p = cO
	goto au
av:
	cS = m.Env.PyObject_SetAttr(m, b, a8, q)
	a = m.M
	ba = cS
	goto aw
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	cT = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[36])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if be == 0 {
		goto ay
	}
	cV = m.T0[be].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	f = cV
az:
	if f != 0 {
		goto aA
	}
	d = 242
	goto a
ay:
	cW = m.Env.PyObject_GetAttr(m, b, bd)
	a = m.M
	f = cW
	goto az
aA:
	cX = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[37])))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bg == 0 {
		goto aB
	}
	cZ = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	e = cZ
aC:
	if e != 0 {
		goto aD
	}
	g = 242
	h = f
	goto b
aB:
	c0 = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	e = c0
	goto aC
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	c1 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[38])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	if bk == 0 {
		goto aE
	}
	V = 242
	c3 = m.G1
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+14034)
	a = m.M
	if c4 != 0 {
		bK = e
		bL = V
		goto t
	}
	W = 0
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, e, bj, W)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bl != 0 {
		r = bl
		goto C
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		t = e
		x = V
		y = W
		goto d
	}
	c6 = m.G1
	c7 = m.G24
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+52899)
	a = m.M
	t = e
	x = V
	y = W
	goto d
C:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	c9 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[39])))
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if br == 0 {
		goto aF
	}
	db = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, b, bq, r)
	a = m.M
	bs = db
aG:
	if 0 <= bs {
		goto aH
	}
	g = 242
	h = r
	goto b
aE:
	bm = 0
	bn = m.Env.PyObject_Call(m, e, bj, bm)
	a = m.M
	if bn != 0 {
		r = bn
		goto C
	}
	t = e
	x = 242
	y = bm
	goto d
aF:
	dc = m.Env.PyObject_SetAttr(m, b, bq, r)
	a = m.M
	bs = dc
	goto aG
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dd = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bw == 0 {
		goto aI
	}
	df = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, b, bv, al)
	a = m.M
	bx = df
aJ:
	if 0 <= bx {
		goto aK
	}
	d = 243
	goto a
aI:
	dg = m.Env.PyObject_SetAttr(m, b, bv, al)
	a = m.M
	bx = dg
	goto aJ
aK:
	s = m.Env.PyList_New(m, int32(0))
	a = m.M
	if s == 0 {
		d = 244
		goto a
	}
	dh = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[41])))
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(di)+76))
	if bz == 0 {
		goto aL
	}
	dj = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, b, by, s)
	a = m.M
	bA = dj
aM:
	if 0 <= bA {
		goto aN
	}
	g = 244
	h = s
	goto b
aL:
	dk = m.Env.PyObject_SetAttr(m, b, by, s)
	a = m.M
	bA = dk
	goto aM
aN:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		A = bD
		B = b
		goto n
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	A = bF
	B = b
	goto n
}
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, R, b, S, o, p, v, T, U, f, i, V, W, X, j, w int32
	var d, x, y, Y, Z, c, z, A, B, k, aa, ab, ac, C, D, ad int32
	var h, ae, af, q, ag, ah, ai, aj, E, e, ak, al, am, an, ao, r int32
	var F, G, H, ap, aq, I, s, J, ar, K, L, l, t, N, g, O int32
	var P, Q, n int32
	var as int64
	_, _ = X, ac
	u = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	S = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 81398
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106664
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+106044, b)
	a = m.M
a:
	Q = m.G1
	Fn1914(m, Q+81365, 129, Q+2217)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		n = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto e
p:
	ad = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	ae = m.G5
	if h != ae {
		goto q
	}
	af = m.G5
	if c != af {
		goto c
	}
f:
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = 0
	Fn1948(m, aq, I, I)
	a = m.M
	s = 132
i:
	J = m.G1
	Fn1914(m, J+81365, s, J+2217)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 0
	t = ar
r:
	if 1073741823 < t {
		g = l
		goto b
	}
	N = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	goto b
s:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
t:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto p
	}
	B = m.G1
	Fn1914(m, B+81365, 130, B+2217)
	a = m.M
	g = 0
	goto b
g:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
	goto d
h:
	T = m.G1
	U = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, o, T+81398)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto s
	}
	if l2 != 0 {
		d = f
		goto d
	}
	if f != 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 81398
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106664
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+106044, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto w
	}
	g = c
	goto b
k:
	if H == 0 {
		goto v
	}
	goto f
c:
	E = 131
	e = m.Env.PyObject_RichCompare(m, c, h, int32(2))
	a = m.M
	if e == 0 {
		s = E
		goto i
	}
	ak = m.G26
	if e == ak {
		goto l
	}
	al = m.G14
	if e == al {
		goto l
	}
	am = m.G5
	if e != am {
		goto x
	}
l:
	an = m.G26
	r = base.B2i32(e == an)
y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto m
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if r < 0 {
		s = E
		goto i
	}
	H = r
	goto k
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G25
	if q == ag {
		goto c
	}
	ah = m.G27
	if q != ah {
		goto z
	}
	if c == h {
		goto f
	}
	goto c
z:
	ai = m.G33
	if q != ai {
		goto c
	}
	if c == h {
		goto f
	}
	aj = m.Env.PyUnicode_Equal(m, c, h)
	a = m.M
	H = base.B2i32(aj != 0)
	goto k
x:
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	r = ao
	goto y
w:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	l = c
	t = L
	goto r
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aO, cB, T, aP, ar, aQ, as, aR, at, cC, cD, au, aS, av int32
	var aT, U, cE, cF, cG, aw, cH, cI, aU, ax, ay, aV, cJ, aW, aX, az int32
	var z, A, cK, cL, cM, cN, aY, B, aZ, aA, a0, cO, cP, D, a1, a2 int32
	var a3, cQ, a4, cR, a5, cS, cT, h, a6, aB, a7, cU, cV, a8, a9, ba int32
	var bb, bc, V, bd, cW, be, cX, aC, W, X, Y, bf, c, Z, E, bg int32
	var e, q, f, cY, cZ, bh, c0, aD, bi, aE, bj, bk, aF, aG, bl, bm int32
	var c1, c2, c3, aH, bn, bo, bp, bq, br, d, bs, bt, c4, c5, bu, bv int32
	var aa, bw, c6, bx, aI, by, bz, F, c7, c8, c9, da, bA, bB, bC, db int32
	var dc, dd, ab, bD, aJ, bE, bF, aK, bG, G, H, bH, bI, i, bJ, bK int32
	var de, aL, r, I, df, dg, bL, bM, bN, bO, bP, g, k, bQ, bR, bS int32
	var bT, bU, bV, dh, di, C, bW, bX, aM, bY, bZ, b0, dj, b1, dk, b2 int32
	var dl, b3, dm, dn, aN, b4, b5, b6, do, b7, b8, dp, dq, dr, s, j int32
	var t, u, v, b9, ca, cb, ac, ad, ae, af, ag, ah, ai, J, K, L int32
	var N, O, P, Q, cc, cd, w, aj, ak, al, x, y, ce, cf, cg, ch int32
	var ci, cj, ck, l, n, o, cl, cm, cn, co, cp, cq, p, am, cr, cs int32
	var an, ct, cu, R, ao, ds, dt, du, ap, cv, cw, aq, cx, cy, cz, S int32
	var dv int64
	_, _, _, _, _ = cG, da, dd, dr, du
	cA = m.G0
	b = cA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aO = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	dv = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	if l3 == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto c
	}
	if T == 0 {
		goto u
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto v
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 88036
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 29040
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, U+106044, b+48)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aq == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	cz = m.G1
	Fn2591(m, cz+87960, 463, cz+2886)
	a = m.M
	S = 0
e:
	m.G0 = b + 128
	return S
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cw
	if cw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 88036
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 29040
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ao+106044, b+80)
	a = m.M
	goto c
T:
	R = z + 2
	goto b
U:
	R = z + 3
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
V:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	D = m.Env.PyObject_VectorcallMethod(m, cP, b+104, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if D != 0 {
		goto W
	}
	a3 = m.G1
	Fn2591(m, a3+87960, 464, a3+2886)
	a = m.M
	p = 0
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an == 0 {
		S = p
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		S = p
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		S = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	S = p
	goto e
x:
	aU = (2 - l2) & 3
	if aU == 0 {
		az = l2
		goto X
	}
	ax = l2
	ay = b + 120 + l2<<2
	aV = aU
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cJ == 0 {
		R = ax
		goto b
	}
	aW = ax + 1
	aX = aV + -1
	if aX != 0 {
		ax = aW
		ay = ay + 4
		aV = aX
		goto Y
	}
	az = aW
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	z = az
	A = b + 120 + az<<2
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if cK == 0 {
		R = z
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cL != 0 {
		goto aa
	}
	R = z + 1
	goto b
Q:
	aw = 0
	cH = m.G1
	cI = Fn2694(m, l3, aP, b+104, aw, b+120, l2, T, cH+88036, aw)
	a = m.M
	if cI < aw {
		goto c
	}
	goto x
u:
	if l2 != 2 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aS {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aS + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aT {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aT + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	goto f
v:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	at = 0
	cC = m.G1
	cD = Fn2694(m, l3, aP, b+104, at, b+120, l2, T, cC+88036, at)
	a = m.M
	if cD < at {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
R:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	goto v
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cM == 0 {
		goto T
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cN == 0 {
		goto U
	}
	aY = z + 4
	if aY != 2 {
		z = aY
		A = A + 16
		goto Z
	}
	goto f
W:
	cQ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[48])))
	cR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a5 == 0 {
		goto af
	}
	cS = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, aA, a4)
	a = m.M
	h = cS
ag:
	if h != 0 {
		goto ah
	}
	a6 = m.G1
	Fn2591(m, a6+87960, 465, a6+2886)
	a = m.M
	aB = 0
	l = aB
	n = aB
	o = aB
h:
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if n == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		p = l
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		p = l
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = l
	goto g
af:
	cT = m.Env.PyObject_GetAttr(m, aA, a4)
	a = m.M
	h = cT
	goto ag
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G11
	if a7 == cU {
		goto ai
	}
	cV = m.G13
	if a7 != cV {
		goto aj
	}
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 <= 1073741823 {
		goto ak
	}
	c = h
	Z = 0
	E = 0
n:
	bg = 0
	e = bg
	q = Z
	f = bg
al:
	if E != 0 {
		goto am
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cY != cZ {
		goto an
	}
	if bh <= q {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c0+q<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bi < 1073741824 {
		bk = bi
		aF = aD
		goto z
	}
	aG = aD
A:
	d = aG
	bs = q + 1
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G13
	if bt == c4 {
		goto ap
	}
	c5 = m.G11
	if bt != c5 {
		goto aq
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu != 2 {
		F = bu
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		bx = bv
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = c6
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	if by <= 1073741823 {
		bF = aa
		aK = aI
		bG = by
		goto C
	}
	G = aa
	H = aI
D:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		g = G
		k = H
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI == 0 {
		bN = G
		bO = d
		bP = H
		goto E
	}
	g = G
	k = H
j:
	if e == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
as:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	C = m.Env.PyObject_VectorcallMethod(m, di, b+104, int32(-2147483647), bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if C != 0 {
		goto at
	}
	aM = 0
	ac = aM
	ad = c
	ae = 466
	af = g
	ag = k
	ah = aM
	ai = aM
G:
	if ad == 0 {
		w = ac
		aj = ae
		ak = af
		al = ag
		x = ah
		y = ai
		goto q
	}
	J = ac
	K = ad
	L = ae
	N = af
	O = ag
	P = ah
	Q = ai
H:
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		w = J
		aj = L
		ak = N
		al = O
		x = P
		y = Q
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		w = J
		aj = L
		ak = N
		al = O
		x = P
		y = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = J
	aj = L
	ak = N
	al = O
	x = P
	y = Q
q:
	if w == 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if y == 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto t
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ck = m.G1
	Fn2591(m, ck+87960, aj, ck+2886)
	a = m.M
	l = 0
	n = ak
	o = al
	goto h
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cb = 0
	ac = 0
	ad = s
	ae = t
	af = u
	ag = v
	ah = cb
	ai = cb
	goto G
J:
	if 1073741823 < aC {
		c = W
		Z = X
		E = Y
		goto n
	}
	bf = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		c = W
		Z = X
		E = Y
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = W
	Z = X
	E = Y
	goto n
aj:
	bb = 465
	bc = 0
	V = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if V != 0 {
		goto au
	}
	bd = 0
	s = bd
	j = h
	t = bb
	u = bc
	v = bd
	goto a
ak:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 0
	aC = a9
	W = h
	X = ba
	Y = ba
	goto J
au:
	cW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cW)+112))
	if be == 0 {
		s = V
		j = h
		t = bb
		u = bc
		v = 0
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = cX
	W = V
	X = -1
	Y = be
	goto J
K:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	do = Fn2729(m)
	a = m.M
	if do != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b7 = m.G1
	if r != 0 {
		goto aw
	}
	b8 = 29040
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7 + b8
	dp = m.G34
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, b7+55209, b+32)
	a = m.M
av:
	J = r
	K = c
	L = 465
	N = e
	O = f
	P = 0
	Q = 0
	goto H
ay:
	dj = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < b1 {
		goto az
	}
	dk = m.G26
	*(*int32)(unsafe.Add(a, uint32(dk))) = b1 + 1
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = m.G26
	if 1073741823 < b2 {
		aN = dl
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	dm = m.G26
	if b3 != 0 {
		aN = dm
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dn = m.G26
	aN = dn
M:
	l = aN
	n = g
	o = k
	goto h
i:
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
	bp = m.G14
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		l = bp
		n = e
		o = f
		goto h
	}
	br = m.G14
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	l = br
	n = e
	o = f
	goto h
am:
	bl = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bl != 0 {
		d = bl
		bs = q
		goto ao
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto i
	}
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = Fn2615(m, bm, c2)
	a = m.M
	if c3 != 0 {
		goto aA
	}
	aH = 0
	J = aH
	K = c
	L = 465
	N = e
	O = f
	P = aH
	Q = aH
	goto H
z:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
	aG = aF
	goto A
an:
	if bh <= q {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		aG = aE
		goto A
	}
	bk = bj
	aF = aE
	goto z
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
E:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	g = bN
	k = bP
	goto j
aq:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto aB
	}
	s = c
	j = d
	t = 465
	u = e
	v = f
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bG + 1
	G = bF
	H = aK
	goto D
aC:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD + 1
aD:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bE {
		G = ab
		H = aJ
		goto D
	}
	bF = ab
	aK = aJ
	bG = bE
	goto C
B:
	if F < 3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c7 = m.G1
	c8 = m.G34
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+106128, b)
	a = m.M
	s = c
	j = d
	t = 465
	u = e
	v = f
	goto a
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz == 2 {
		goto aC
	}
	F = bz
	goto B
aE:
	bA = 465
	if F < 0 {
		s = c
		j = d
		t = bA
		u = e
		v = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	bB = m.G1
	if F == 1 {
		goto aF
	}
	bC = 29040
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + bC
	db = m.G34
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bB+55209, b+16)
	a = m.M
	s = c
	j = d
	t = bA
	u = e
	v = f
	goto a
aF:
	bC = 106664
	goto aG
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	de = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(de)+112))
	r = m.T0[aL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if r == 0 {
		b4 = 0
		goto K
	}
	I = m.T0[aL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if I == 0 {
		b4 = 1
		goto K
	}
	df = m.T0[aL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dg = Fn2728(m, df, 2)
	a = m.M
	if !(0 <= dg) {
		ac = r
		ad = c
		ae = 465
		af = e
		ag = f
		ah = I
		ai = i
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		g = r
		k = I
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		g = r
		k = I
		goto j
	}
	bN = r
	bO = i
	bP = I
	goto E
at:
	bY = Fn2716(m, D, C)
	a = m.M
	if !(0 <= bY) {
		s = c
		j = C
		t = 466
		u = g
		v = k
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	if bY == 0 {
		e = g
		q = bs
		f = k
		goto al
	}
	goto ay
aw:
	b8 = 106664
	goto ax
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, cF, b, cG, ai, aj, aG, ak, cH, cI, r, K, cJ, cK, cL, L int32
	var aH, l, aI, e, N, cM, cN, cO, aJ, aK, cP, aL, cQ, aM, cR, cS int32
	var f, aN, aO, aP, cT, cU, aQ, aR, aS, O, cV, aT, al, am, aU, cW int32
	var an, P, Q, R, aV, S, j, D, aW, g, p, h, cX, cY, aX, cZ int32
	var ao, aY, ap, aZ, a0, aq, ar, a1, a2, c0, c1, c2, as, a3, a4, a5 int32
	var a6, a7, a8, c3, a9, c4, ba, c5, c6, bb, t, bc, bd, c7, be, c8 int32
	var bf, c9, da, db, dc, bg, bh, bi, bj, d, T, bk, dd, de, bl, bm int32
	var U, bn, df, bo, at, bp, bq, E, dg, dh, di, dj, au, br, bs, dk int32
	var dl, dm, V, bt, av, bu, bv, aw, bw, F, G, bx, by, k, bz, bA int32
	var dn, ax, s, H, bB, do, dp, bC, bD, bE, bF, bG, c, i, bH, bI int32
	var bJ, bK, bL, bM, dq, dr, n, bN, bO, ay, az, bP, bQ, ds, dt, o int32
	var bR, aA, bS, bT, bU, du, dv, dw, dx, bV, bW, bX, bY, bZ, b0, b1 int32
	var q, b2, b3, dy, aB, dz, dA, b4, b5, aC, aD, aE, b6, b7, b8, dB int32
	var b9, ca, dC, dD, dE, W, cb, cc, cd, ce, X, Y, Z, aa, cf, u int32
	var ab, ac, ad, ae, af, ag, cg, ch, I, ci, cj, ck, cl, cm, cn, co int32
	var v, w, x, y, z, A, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, B, cB, C, ah, cC, cD, cE, J int32
	var dF int64
	_, _, _, _, _ = cL, cO, dj, dm, dE
	aF = 0
	cF = m.G0
	b = cF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cG = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == aF {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 10025
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 106664
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+106044, b+48)
	a = m.M
a:
	cE = m.G1
	Fn2591(m, cE+10002, 1206, cE+2886)
	a = m.M
	J = 0
c:
	m.G0 = b + 112
	return J
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		J = C
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		J = C
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		J = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	J = C
	goto c
b:
	cB = m.G1
	Fn2591(m, cB+10002, B, cB+2886)
	a = m.M
	C = aI
	goto i
X:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[48])))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aM == 0 {
		goto Y
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	f = cR
Z:
	aN = 1207
	if f != 0 {
		goto aa
	}
	aO = 0
	al = aO
	am = aO
z:
	aU = 0
	v = al
	w = aN
	x = 0
	y = am
	z = aU
	A = aU
A:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto B
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if v == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if z == 0 {
		B = w
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		B = w
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		B = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = w
	goto b
ab:
	if r == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	aI = 0
	e = m.Env.PyList_New(m, aI)
	a = m.M
	if e != 0 {
		goto X
	}
	B = 1207
	goto b
x:
	if l2 != 1 {
		goto W
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	l = L
	goto n
y:
	ak = 0
	cH = m.G1
	cI = Fn2694(m, l3, l1+l2<<2, b+104, ak, b+100, l2, ai, cH+10025, ak)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cI < ak {
		goto ab
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 10025
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 106664
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, K+106044, b+80)
	a = m.M
	goto a
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto y
Y:
	cS = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	f = cS
	goto Z
d:
	aW = 0
	g = aW
	p = S
	h = aW
o:
	if D != 0 {
		goto ae
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cY = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cX != cY {
		goto af
	}
	if aX <= p {
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cZ+p<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aY < 1073741824 {
		a0 = aY
		aq = ao
		goto C
	}
	ar = ao
D:
	d = ar
	T = p + 1
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G13
	if bk == dd {
		goto ah
	}
	de = m.G11
	if bk != de {
		goto ai
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl != 2 {
		E = bl
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		bo = bm
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = df
aj:
	at = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	if bp <= 1073741823 {
		bv = U
		aw = at
		bw = bp
		goto F
	}
	F = U
	G = at
G:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		c = F
		i = G
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by == 0 {
		bE = F
		bF = d
		bG = G
		goto H
	}
	c = F
	i = G
f:
	if h == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
ak:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = m.Env.PyObject_VectorcallMethod(m, dr, b+104, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ay = 1208
	az = 0
	if n == az {
		aD = ay
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + 1
al:
	bQ = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = m.Env.PyObject_VectorcallMethod(m, dt, b+104, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto s
	}
	aA = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		bT = aA
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS
am:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if o == 0 {
		aD = ay
		goto r
	}
	du = m.G26
	if o == du {
		goto J
	}
	dv = m.G14
	if o == dv {
		goto J
	}
	dw = m.G5
	if o != dw {
		goto an
	}
J:
	dx = m.G26
	bY = base.B2i32(o == dx)
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if bY != 0 {
		g = i
		p = T
		h = c
		goto o
	}
	b1 = 1207
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		aD = b1
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dy <= aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dz+aB<<2))) = q
	g = i
	p = T
	h = c
	goto o
L:
	if 1073741823 < an {
		S = P
		j = Q
		D = R
		goto d
	}
	aV = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		S = P
		j = Q
		D = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = P
	j = Q
	D = R
	goto d
as:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	an = cW
	P = -1
	Q = O
	R = aT
	goto L
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = m.G11
	if aP == cT {
		goto at
	}
	cU = m.G13
	if aP != cU {
		goto au
	}
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ <= 1073741823 {
		goto av
	}
	S = 0
	j = f
	D = 0
	goto d
au:
	O = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if O != 0 {
		goto aw
	}
	al = f
	am = 0
	goto z
av:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 0
	an = aR
	P = aS
	Q = f
	R = aS
	goto L
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cV)+112))
	if aT != 0 {
		goto as
	}
	al = f
	am = O
	goto z
M:
	if I == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	v = ci
	w = cm
	x = cj
	y = j
	z = ck
	A = cl
	goto A
g:
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	I = ac
	ci = ab
	cj = ad
	ck = ae
	cl = af
	cm = ag
	goto M
u:
	cf = 1207
	if h == 0 {
		I = g
		ci = X
		cj = Y
		ck = Z
		cl = aa
		cm = cf
		goto M
	}
	u = h
	ab = X
	ac = g
	ad = Y
	ae = Z
	af = aa
	ag = cf
	goto g
O:
	X = 0
	Y = cc
	Z = cd
	aa = ce
	goto u
h:
	cb = 0
	X = d
	Y = cb
	Z = cb
	aa = W
	goto u
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dB = Fn2729(m)
	a = m.M
	if dB != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b9 = m.G1
	if s != 0 {
		goto ay
	}
	ca = 29040
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	dC = m.G34
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, b9+55209, b+32)
	a = m.M
ax:
	cc = s
	cd = 0
	ce = 0
	goto O
aA:
	aE = 0
	u = c
	ab = aE
	ac = i
	ad = az
	ae = aE
	af = aE
	ag = aD
	goto g
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto R
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if h == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	c3 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if ba == 0 {
		goto aB
	}
	c5 = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l, a9, e)
	a = m.M
	bb = c5
aC:
	t = 0
	if bb < t {
		v = t
		w = aN
		x = t
		y = t
		z = t
		A = t
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto S
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[52])))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bf == 0 {
		goto aD
	}
	c9 = m.G5
	da = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l, be, c9)
	a = m.M
	bg = da
aE:
	if 0 <= bg {
		goto aF
	}
	B = 1209
	goto b
ae:
	a1 = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a1 != 0 {
		d = a1
		T = p
		goto ag
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn2615(m, a2, c1)
	a = m.M
	if c2 != 0 {
		goto aG
	}
	as = 0
	cc = as
	cd = as
	ce = as
	goto O
C:
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 + 1
	ar = aq
	goto D
af:
	if aX <= p {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+16+p<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		ar = ap
		goto D
	}
	a0 = aZ
	aq = ap
	goto C
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aB:
	c6 = m.Env.PyObject_SetAttr(m, l, a9, e)
	a = m.M
	bb = c6
	goto aC
aD:
	db = m.G5
	dc = m.Env.PyObject_SetAttr(m, l, be, db)
	a = m.M
	bg = dc
	goto aE
aF:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		C = bh
		goto i
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	C = bj
	goto i
H:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	c = bE
	i = bG
	goto f
ai:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto aH
	}
	W = 0
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
	F = bv
	G = aw
	goto G
aI:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bt + 1
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bu {
		F = V
		G = av
		goto G
	}
	bv = V
	aw = av
	bw = bu
	goto F
E:
	if E < 3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dg = m.G1
	dh = m.G34
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+106128, b)
	a = m.M
	W = 0
	goto h
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq == 2 {
		goto aI
	}
	E = bq
	goto E
aK:
	au = 0
	if E < au {
		W = au
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	br = m.G1
	if E == 1 {
		goto aL
	}
	bs = 29040
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + bs
	dk = m.G34
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, br+55209, b+16)
	a = m.M
	W = au
	goto h
aL:
	bs = 106664
	goto aM
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	s = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if s == 0 {
		b6 = 0
		goto P
	}
	H = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if H == 0 {
		b6 = 1
		goto P
	}
	bB = 0
	do = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dp = Fn2728(m, do, 2)
	a = m.M
	if !(bB <= dp) {
		X = bB
		Y = s
		Z = k
		aa = H
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		c = s
		i = H
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		c = s
		i = H
		goto f
	}
	bE = s
	bF = k
	bG = H
	goto H
r:
	goto aA
an:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bV <= bW {
		bY = bW
		goto ao
	}
	bX = 0
	u = c
	ab = o
	ac = i
	ad = bX
	ae = bV
	af = bX
	ag = ay
	goto g
ar:
	dA = m.Env.PyList_Append(m, e, q)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aC = 0
	if dA == aC {
		g = i
		p = T
		h = c
		goto o
	}
	u = c
	ab = q
	ac = i
	ad = az
	ae = aC
	af = aC
	ag = b1
	goto g
ay:
	ca = 106664
	goto az
}
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ap, b4, U, aq, b5, b6, i, d, ar, f, V, b7, b8, b9 int32
	var ca, as, cb, cc, at, au, av, aw, D, W, X, cd, ax, Y, g, E int32
	var y, k, ce, cf, ay, cg, Z, az, aa, aA, ab, aB, ac, aC, aD, ch int32
	var ci, cj, ad, aE, aF, aG, aH, z, aI, e, aJ, aK, ck, cl, cm, cn int32
	var ae, co, cp, cq, aL, af, ag, cr, aM, aN, h, cs, aO, ct, aP, cu int32
	var cv, l, F, aQ, cw, aR, cx, aS, cy, cz, aT, cA, cB, cC, cD, aU int32
	var aV, c, aW, aX, aY, cE, G, cF, aZ, cG, a0, cH, a1, a2, cI, a3 int32
	var cJ, cK, a4, a5, a6, a7, a8, cL, a9, cM, ba, cN, bb, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, ah, cY, bc, cZ, bd, be, bf, c0, bg int32
	var bh, bi, c1, bj, c2, bk, bl, bm, c3, bn, c4, bo, bp, c5, bq, br int32
	var bs, c6, bt, c7, bu, c8, bv, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, H, ai, j, dj, aj, I, ak, bw, n, bx, dk, dl, dm, by, bz int32
	var dn, al, do, am, bA, bB, J, bC, K, dp, dq, dr, o, p, q, r int32
	var s, L, N, O, P, Q, bD, bE, t, u, v, w, x, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, A, bP, B, R, bQ, bR, S, bS, bT int32
	var bU, bV, ds, dt, du, dv, dw, bW, bX, T, bY, bZ, b0, C int32
	var dx int64
	var dy, dz, b1, an, dA, b2, ao, dB float64
	_, _, _, _, _ = ca, cW, dh, dr, dw
	b3 = m.G0
	b = b3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ap = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	dx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dx
	if l3 == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	aq = 0
	b5 = m.G1
	b6 = Fn3650(m, l3, l1+l2<<2, b+104, b+120, aq, U, b5+78932)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 < aq {
		goto R
	}
	if i != 0 {
		goto S
	}
	bU = b + 104
T:
	bV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bU)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV + 78932
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bV+96156, b+48)
	a = m.M
R:
	if i == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	b0 = m.G1
	Fn3552(m, b0+78913, 549, b0+3459)
	a = m.M
	C = 0
h:
	m.G0 = b + 128
	return C
D:
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if R == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if S == 0 {
		C = B
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		C = B
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		C = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	C = B
	goto h
f:
	bP = m.G1
	Fn3552(m, bP+78913, A, bP+3459)
	a = m.M
	B = ar
	goto D
e:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto E
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if v == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		A = w
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		A = w
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		A = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = w
	goto f
F:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		t = N
		u = O
		v = g
		w = P
		x = Q
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		t = N
		u = O
		v = g
		w = P
		x = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = N
	u = O
	v = g
	w = P
	x = Q
	goto e
c:
	if o == 0 {
		t = p
		u = q
		v = g
		w = r
		x = s
		goto e
	}
	L = o
	N = p
	O = q
	P = r
	Q = s
	goto F
i:
	o = e
	p = l
	q = 0
	r = F
	s = h
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 78932
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 29040
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, K+106044, b+16)
	a = m.M
	goto d
U:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = m.G11
	if as == cb {
		goto V
	}
	cc = m.G13
	if as != cc {
		goto W
	}
V:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at <= 1073741823 {
		goto X
	}
	Y = 0
	g = i
	E = 0
G:
	y = Y
	k = 0
Y:
	if E != 0 {
		goto Z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ce != cf {
		goto aa
	}
	if ay <= y {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(cg+y<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if az < 1073741824 {
		ab = Z
		aB = az
		goto H
	}
	ac = Z
I:
	aI = y + 1
	e = ac
ab:
	if k == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ck = m.G5
	if e != ck {
		goto ac
	}
	cl = m.G1
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+66863)
	a = m.M
	ae = 0
	co = m.G5
	L = co
	N = ae
	O = ae
	P = 553
	Q = ae
	goto F
B:
	if l2 != 0 {
		goto C
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 78932
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, V+96156, b)
	a = m.M
	goto d
S:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d == 0 {
		bU = b + 104 | 4
		goto T
	}
	ar = 0
	f = m.Env.PyList_New(m, ar)
	a = m.M
	if f != 0 {
		goto U
	}
	A = 552
	goto f
W:
	av = 553
	aw = 0
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D != 0 {
		goto ad
	}
	W = 0
	t = W
	u = W
	v = W
	w = av
	x = aw
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
	au = 0
	Y = au
	g = i
	E = au
	goto G
ad:
	X = 0
	cd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	if ax == X {
		t = X
		u = X
		v = D
		w = av
		x = aw
		goto e
	}
	Y = -1
	g = D
	E = ax
	goto G
ae:
	bC = 0
	o = e
	p = bC
	q = bC
	r = 552
	s = h
	goto c
j:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto J
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if k == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	if z == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	B = f
	goto D
Z:
	aC = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aC != 0 {
		aI = y
		e = aC
		goto ab
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto j
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn3576(m, aD, ci)
	a = m.M
	if cj != 0 {
		goto af
	}
	ad = 0
	o = k
	p = ad
	q = ad
	r = 553
	s = ad
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
	ac = ab
	goto I
aa:
	if ay <= y {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+16+y<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		ac = aa
		goto I
	}
	ab = aa
	aB = aA
	goto H
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = m.G9
	if cp != cq {
		goto ag
	}
	aL = m.Env.PyDict_Copy(m, e)
	a = m.M
	if aL != 0 {
		h = aL
		goto K
	}
	af = 0
	o = e
	p = af
	q = af
	r = 553
	s = af
	goto c
K:
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[56])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aP == 0 {
		goto ah
	}
	cu = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, e, aO)
	a = m.M
	l = cu
ai:
	F = 553
	if l != 0 {
		goto aj
	}
	aQ = 0
	o = e
	p = aQ
	q = aQ
	r = F
	s = h
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	cr = m.G9
	aM = Fn3548(m, cr, b+108, -2147483647, ag)
	a = m.M
	if aM != 0 {
		h = aM
		goto K
	}
	aN = 0
	o = e
	p = ag
	q = aN
	r = 553
	s = aN
	goto c
ah:
	cv = m.Env.PyObject_GetAttr(m, e, aO)
	a = m.M
	l = cv
	goto ai
aj:
	cw = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[57])))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if aS == 0 {
		goto ak
	}
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+14034)
	a = m.M
	if cz != 0 {
		goto i
	}
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l, aR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT != 0 {
		c = aT
		goto L
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto i
	}
	cB = m.G1
	cC = m.G24
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+52899)
	a = m.M
	goto i
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto M
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G25
	if aY != cE {
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G25
	if G != cF {
		goto am
	}
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.Env.PyFloat_FromDouble(m, base.F64_add(dy, dz))
	a = m.M
	if aZ != 0 {
		j = aZ
		goto a
	}
b:
	o = e
	p = 0
	q = c
	r = F
	s = h
	goto c
ak:
	aU = 0
	aV = m.Env.PyObject_Call(m, l, aR, aU)
	a = m.M
	if aV == aU {
		goto i
	}
	c = aV
	goto L
g:
	bx = 0
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	dm = m.Env.PyDict_SetItem(m, h, dl, n)
	a = m.M
	if dm < bx {
		o = e
		p = n
		q = bx
		r = F
		s = h
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dn <= al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al + 1
	do = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(do+al<<2))) = h
	J = 0
u:
	if J == 0 {
		y = aI
		k = e
		goto Y
	}
	goto ae
O:
	if 1073741823 < ak {
		n = I
		goto g
	}
	bw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		n = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = I
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	I = c
	ak = aj
	goto O
a:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	I = j
	ak = dj
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	j = d
	goto a
w:
	if H != 0 {
		j = H
		goto a
	}
	goto b
al:
	cX = m.G27
	if aY != cX {
		goto ao
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G27
	if ah != cY {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bc) {
		goto aq
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = cZ * (1 - bc&3)
	if bd != 0 {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto as
	}
	n = c
	goto g
am:
	cG = m.G27
	if G != cG {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto au
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cH * (1 - a0&3)
	if a1 != 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 < 1073741824 {
		ai = a2
		goto v
	}
	j = d
	goto a
at:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if cJ&1 == 0 {
		goto x
	}
	cK = m.G25
	a4 = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 0 {
		goto x
	}
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a6 != 0 {
		j = a6
		goto a
	}
	goto b
y:
	dA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = m.Env.PyFloat_FromDouble(m, base.F64_add(an, dA))
	a = m.M
	if a3 != 0 {
		j = a3
		goto a
	}
	goto b
av:
	an = base.F64_convert_i32_s(a1)
	goto y
au:
	b1 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b1, float64(-1)) != 0 {
		an = b1
		goto y
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		an = float64(-1)
		goto y
	}
	goto b
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto k
	}
	cL = m.G39
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cL != a9 {
		H = a9
		goto w
	}
	cM = m.G39
	ba = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ba {
		goto k
	}
	cN = m.G39
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = bb
	if bb != 0 {
		goto k
	}
	cO = m.G39
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 43
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 104
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+106444, b+64)
	a = m.M
	goto b
ao:
	di = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	H = di
	goto w
z:
	br = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if br == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 0 {
		goto l
	}
	c6 = m.G39
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if c6 != bt {
		H = bt
		goto w
	}
	c7 = m.G39
	bu = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bu {
		goto l
	}
	c8 = m.G39
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = bv
	if bv != 0 {
		goto l
	}
	c9 = m.G39
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 43
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = db
	de = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 104
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, de+106444, b+80)
	a = m.M
	goto b
ap:
	c3 = m.G25
	if ah != c3 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bn) {
		goto aw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = c4 * (1 - bn&3)
	if bo != 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp <= 1073741823 {
		goto ay
	}
	n = c
	goto g
Q:
	c2 = m.G27
	bk = *(*int32)(unsafe.Add(a, uint32(c2)+48))
	if bk == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		goto z
	}
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if bm != 0 {
		j = bm
		goto a
	}
	goto b
aq:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c1&1 == 0 {
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj < 1073741824 {
		ai = bj
		goto v
	}
	j = d
	goto a
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bf) {
		goto Q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = c0 * (1 - bf&3)
	if bg != 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bh {
		j = d
		goto a
	}
	ai = bh
	goto v
as:
	aj = be + 1
	goto P
az:
	bi = m.Env.PyLong_FromSsize_t(m, bg+bd)
	a = m.M
	if bi != 0 {
		j = bi
		goto a
	}
	goto b
A:
	dB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bq = m.Env.PyFloat_FromDouble(m, base.F64_add(ao, dB))
	a = m.M
	if bq != 0 {
		j = bq
		goto a
	}
	goto b
ax:
	ao = base.F64_convert_i32_s(bo)
	goto A
aw:
	b2 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b2, float64(-1)) != 0 {
		ao = b2
		goto A
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		ao = float64(-1)
		goto A
	}
	goto b
ay:
	aj = bp + 1
	goto P
an:
	am = m.Env.PyList_Append(m, f, h)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		J = am
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		J = am
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	J = am
	goto u
}
func Fn6937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cq, b, aE, al, am, aF, an, aG, ao, aH, ap, cr, cs, aI, ct int32
	var aJ, cu, aK, F, cv, aq, cw, G, aL, ar, as, aM, at, aN, cx, aO int32
	var cy, aP, z, cz, aQ, aR, cA, cB, cC, j, aS, H, aT, cD, cE, aU int32
	var I, cF, aV, cG, aW, cH, d, au, cI, cJ, h, aX, aY, aZ, a0, a1 int32
	var a2, a3, cK, cL, av, J, a4, a5, a6, a7, cM, a8, cN, a9, cO, cP int32
	var f, ba, cQ, cR, bb, bc, bd, be, bf, K, cS, bg, cT, aw, L, N int32
	var O, bh, P, c, A, k, l, cU, cV, bi, cW, ax, bj, ay, bk, az int32
	var bl, aA, bm, bn, cX, cY, cZ, bo, bp, bq, br, bs, bt, e, aB, bu int32
	var bv, bw, c0, aC, c1, B, bx, by, c2, c3, c4, bz, q, bA, bB, bC int32
	var c5, bD, c6, bE, c7, c8, t, bF, bG, c9, bH, da, bI, db, bJ, dc int32
	var dd, bK, de, bL, df, dg, g, bM, bN, dh, di, i, bO, aD, bP, bQ int32
	var bR, dj, dk, dl, dm, bS, bT, bU, bV, dn, bW, do, bX, dp, bY, dq int32
	var dr, C, bZ, b0, D, Q, R, S, b1, b2, n, o, p, b3, b4, T int32
	var U, u, v, w, x, b5, V, W, X, Y, Z, aa, ab, ac, b6, b7 int32
	var r, s, y, b8, b9, ca, cb, ad, cc, cd, ae, ce, cf, af, cg, ch int32
	var ci, ag, ds, dt, du, ah, cj, ck, ai, cl, cm, aj, cn, co, cp, E int32
	var dv, dw int64
	_, _, _ = cz, cC, du
	ak = 0
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == ak {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto i
	}
	if al == 0 {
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 40358
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29040
	cz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aQ = z + 7696
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto V
	}
	aR = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, z+106044, b)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	cp = m.G1
	Fn6255(m, cp+40332, 3045, cp+2714)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ck
	if ck != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 40358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 29040
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ag+106044, b+32)
	a = m.M
	goto i
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
X:
	cD = m.G5
	if j != cD {
		d = j
		goto g
	}
	cE = m.G5
	aU = 0
	I = m.Env.PySet_New(m, aU)
	a = m.M
	if I != 0 {
		goto Y
	}
	u = aU
	v = cE
	w = 3049
	x = 0
b:
	b5 = m.G1
	Fn6255(m, b5+40332, w, b5+2714)
	a = m.M
	V = u
	W = 0
	X = v
	Y = x
y:
	if Y == 0 {
		r = V
		s = W
		y = X
		goto l
	}
	Z = V
	aa = W
	ab = X
	ac = Y
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		r = Z
		s = aa
		y = ab
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		r = Z
		s = aa
		y = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	r = Z
	s = aa
	y = ab
l:
	if r == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		E = s
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		E = s
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		E = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	E = s
	goto f
t:
	switch l2 + -2 {
	case 0:
		ar = ak
		goto A
	case 1:
		goto aa
	default:
		goto S
	}
u:
	ap = 0
	cr = m.G1
	cs = Fn6687(m, l3, l1+l2<<2, b+64, ap, b+80, l2, al, cr+40358, ap)
	a = m.M
	if cs < ap {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		F = aI
		goto ab
	}
	ct = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aJ {
		goto ac
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aJ + 1
ac:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	F = aK
ab:
	if 1 < uint32(l2) {
		j = F
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cv == 0 {
		ci = l2
		goto x
	}
	aq = l2 + 1
	if aq == 2 {
		j = F
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+80+aq<<2)))
	if cw == 0 {
		ci = aq
		goto x
	}
	j = F
	goto a
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	goto u
w:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	goto v
R:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto w
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if ar != 0 {
		j = ar
		goto a
	}
	cx = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aO {
		goto ai
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aO + 1
ai:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	j = aP
	goto a
aa:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	ar = G
	goto A
T:
	aQ = z + 8377
	goto U
V:
	aR = 2
	goto W
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[61])))
	h = Fn6235(m, cJ, b+68, -2147483647, au)
	a = m.M
	if h != 0 {
		goto ak
	}
	u = au
	v = d
	w = 3050
	x = 0
	goto b
Y:
	cF = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aV {
		d = I
		goto g
	}
	cG = m.G5
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	if aW != 0 {
		d = I
		goto g
	}
	cH = m.G5
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	d = I
	goto g
ak:
	aX = 0
	aY = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	if !(aX <= aY) {
		u = aX
		v = d
		w = 3051
		x = h
		goto b
	}
	if aY != 1 {
		goto al
	}
	aZ = m.G14
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		a2 = aZ
		goto am
	}
	a1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	a2 = a1
am:
	Z = 0
	aa = a2
	ab = d
	ac = h
	goto Z
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	av = 0
	J = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), av)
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
	if J == 0 {
		u = av
		v = d
		w = 3053
		x = h
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	cM = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[63])))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if a9 == 0 {
		goto ao
	}
	cO = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, H, a8)
	a = m.M
	f = cO
ap:
	if f != 0 {
		goto aq
	}
	u = av
	v = d
	w = 3054
	x = h
	goto b
ao:
	cP = m.Env.PyObject_GetAttr(m, H, a8)
	a = m.M
	f = cP
	goto ap
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = m.G11
	if ba == cQ {
		goto ar
	}
	cR = m.G13
	if ba != cR {
		goto as
	}
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb <= 1073741823 {
		goto at
	}
	P = 0
	c = f
	A = 0
p:
	k = 0
	l = P
D:
	if A != 0 {
		goto au
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cU != cV {
		goto av
	}
	if bi <= l {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(cW+l<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bj < 1073741824 {
		az = ax
		bl = bj
		goto E
	}
	aA = ax
F:
	e = aA
	aB = l + 1
aw:
	if k == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bw = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[64])))
	aC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aC, c1)
	a = m.M
	if B == 0 {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		q = B
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bx + 1
	q = B
G:
	bA = m.Env.PyObject_IsInstance(m, e, q)
	a = m.M
	if bA != -1 {
		goto ay
	}
	bZ = q
	b0 = 3055
az:
	D = bZ
	Q = e
	R = c
	S = b0
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	if R == 0 {
		T = Q
		U = S
		goto r
	}
	n = Q
	o = R
	p = S
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		T = n
		U = p
		goto r
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		T = n
		U = p
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	T = n
	U = p
r:
	u = T
	v = d
	w = U
	x = h
	goto b
J:
	n = e
	o = c
	p = 3055
	goto c
K:
	if 1073741823 < aw {
		P = L
		c = N
		A = O
		goto p
	}
	bh = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		P = L
		c = N
		A = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	P = L
	c = N
	A = O
	goto p
as:
	be = 3054
	bf = 0
	K = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if K != 0 {
		goto aA
	}
	D = f
	Q = bf
	R = 0
	S = be
	goto H
at:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	bd = 0
	aw = bc
	L = bd
	N = f
	O = bd
	goto K
aA:
	cS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	if bg == 0 {
		D = f
		Q = bf
		R = K
		S = be
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cT
	L = -1
	N = K
	O = bg
	goto K
d:
	V = e
	W = C
	X = d
	Y = h
	goto y
L:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dr = m.G26
	C = dr
	goto d
aB:
	dn = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bW {
		goto aC
	}
	do = m.G26
	*(*int32)(unsafe.Add(a, uint32(do))) = bW + 1
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = m.G26
	if 1073741823 < bX {
		C = dp
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	dq = m.G26
	if bY != 0 {
		C = dq
		goto d
	}
	goto L
h:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bq = m.G14
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		bt = bq
		goto aD
	}
	bs = m.G14
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	bt = bs
aD:
	V = k
	W = bt
	X = d
	Y = h
	goto y
au:
	bm = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bm != 0 {
		e = bm
		aB = l
		goto aw
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto h
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = Fn6292(m, bn, cY)
	a = m.M
	if cZ != 0 {
		goto aE
	}
	n = k
	o = c
	p = 3054
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(az))) = bl + 1
	aA = az
	goto F
av:
	if bi <= l {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bk {
		aA = ay
		goto F
	}
	az = ay
	bl = bk
	goto E
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ax:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aF
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, by, c3)
	a = m.M
	if c4 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bz = Fn6258(m, aC)
	a = m.M
	if bz == 0 {
		goto J
	}
	q = bz
	goto G
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if bA == 0 {
		k = e
		l = aB
		goto D
	}
	c5 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[66])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bE == 0 {
		goto aG
	}
	c7 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, e, bD)
	a = m.M
	t = c7
aH:
	if t != 0 {
		goto aI
	}
	n = e
	o = c
	p = 3057
	goto c
aG:
	c8 = m.Env.PyObject_GetAttr(m, e, bD)
	a = m.M
	t = c8
	goto aH
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if t != aS {
		goto aJ
	}
	c9 = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bH {
		goto aK
	}
	da = m.G26
	*(*int32)(unsafe.Add(a, uint32(da))) = bH + 1
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	db = m.G26
	if 1073741823 < bI {
		C = db
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	dc = m.G26
	if bJ != 0 {
		C = dc
		goto d
	}
	goto L
aJ:
	dd = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[66])))
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bL == 0 {
		goto aL
	}
	df = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, e, bK)
	a = m.M
	g = df
aM:
	bM = 3059
	if g != 0 {
		goto aN
	}
	n = e
	o = c
	p = bM
	goto c
aL:
	dg = m.Env.PyObject_GetAttr(m, e, bK)
	a = m.M
	g = dg
	goto aM
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bN + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	i = m.Env.PyObject_VectorcallMethod(m, di, b+64, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto s
	}
	aD = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		bQ = aD
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP
aP:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if i == 0 {
		n = e
		o = c
		p = bM
		goto c
	}
	dj = m.G26
	if i == dj {
		goto P
	}
	dk = m.G14
	if i == dk {
		goto P
	}
	dl = m.G5
	if i != dl {
		goto aQ
	}
P:
	dm = m.G26
	bT = base.B2i32(i == dm)
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if bT == 0 {
		k = e
		l = aB
		goto D
	}
	goto aB
aQ:
	bS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bS {
		bT = bS
		goto aR
	}
	bZ = i
	b0 = 3059
	goto az
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 305
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+67737)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, ci+94152, c, ci+2472)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[68])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 308
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[71])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[72])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G32
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn7159(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 309
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 309
	goto a
m:
	aH = Fn7158(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 309
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G13
	if aS == cE {
		goto W
	}
	cF = m.G11
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G26
	if F == cR {
		goto s
	}
	cS = m.G14
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G26
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G26
	if G == cV {
		goto t
	}
	cW = m.G14
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G26
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G26
	if H == cZ {
		goto u
	}
	c0 = m.G14
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G26
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn7137(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 315
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 309
	b7 = 0
	dy = Fn7272(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 29040
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G34
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+55209, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 309
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+106128, b)
	a = m.M
	k = d
	l = 309
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 309
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 29040
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+55209, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 106664
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn7271(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 309
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 310
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[74])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn7137(m, R)
	a = m.M
	S = 312
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn7187(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[75])))
	bq = Fn7281(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 315
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[76])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 311
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 310
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 310
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G26
	if h == c9 {
		goto B
	}
	da = m.G14
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G26
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 311
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[76])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 316
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[74])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn7137(m, P)
	a = m.M
	Q = 317
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn7187(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[77])))
	o = Fn7149(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 320
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G26
	if i == dj {
		goto F
	}
	dk = m.G14
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G26
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 316
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[78])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn7137(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 320
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 106664
	goto ai
}
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 408
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+67737)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, ci+94152, c, ci+2472)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[68])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 411
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[71])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[72])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G32
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn7159(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 412
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 412
	goto a
m:
	aH = Fn7158(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 412
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G13
	if aS == cE {
		goto W
	}
	cF = m.G11
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G26
	if F == cR {
		goto s
	}
	cS = m.G14
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G26
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G26
	if G == cV {
		goto t
	}
	cW = m.G14
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G26
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G26
	if H == cZ {
		goto u
	}
	c0 = m.G14
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G26
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn7137(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 418
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 412
	b7 = 0
	dy = Fn7272(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 29040
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G34
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+55209, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 412
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+106128, b)
	a = m.M
	k = d
	l = 412
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 412
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 29040
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+55209, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 106664
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn7271(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 412
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 413
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[74])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn7137(m, R)
	a = m.M
	S = 415
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn7187(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[79])))
	bq = Fn7281(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 418
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[76])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 414
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 413
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 413
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G26
	if h == c9 {
		goto B
	}
	da = m.G14
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G26
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 414
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[76])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 419
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[74])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn7137(m, P)
	a = m.M
	Q = 420
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn7187(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[77])))
	o = Fn7149(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 423
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G26
	if i == dj {
		goto F
	}
	dk = m.G14
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G26
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 419
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[78])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn7137(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 423
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 106664
	goto ai
}
func Fn8742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, a0, cQ, U, a1, aC, a2, aD, a3, cR, cS, aE, a4, aF, a5 int32
	var V, cT, cU, cV, cW, cX, a6, aG, aH, a7, cY, a8, a9, aI, t, u int32
	var cZ, c0, c1, c2, ba, c3, bb, v, w, c4, bc, c5, c6, d, bd, c7 int32
	var be, c8, bf, c9, da, i, W, db, bg, dc, bh, dd, de, k, bi, bj int32
	var l, bk, bl, df, bm, dg, bn, dh, di, n, bo, bp, x, bq, br, c int32
	var bs, bt, bu, bv, bw, bx, by, dj, dk, bz, bA, X, bB, dl, bC, aJ int32
	var bD, bE, A, dm, dn, do, dp, aK, bF, bG, bH, dq, dr, ds, Y, bI int32
	var aL, bJ, bK, bL, aM, B, C, bM, bN, f, bO, bP, dt, aN, o, D int32
	var bQ, du, dv, bR, bS, bT, bU, bV, e, g, bW, dw, aO, dx, E, bX int32
	var bY, dy, dz, dA, bZ, h, b0, F, dB, dC, aP, aQ, b1, b2, b3, b4 int32
	var G, b5, y, b6, aR, b7, b8, b9, ca, cb, cc, Z, cd, ce, cf, cg int32
	var ch, dD, ci, cj, dE, dF, dG, ck, aa, ab, ac, aS, ad, ae, af, cl int32
	var cm, cn, co, H, I, z, J, K, L, cp, cq, N, aT, O, aU, aV int32
	var aW, aX, aY, cr, cs, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, ct, cu, P, Q, as, R, p, cv, cw, cx, aZ, at, au, av, aw int32
	var cy, cz, q, r, s, cA, cB, cC, cD, cE, cF, j, ax, cG, cH, ay int32
	var cI, cJ, S, az, dH, dI, dJ, aA, cK, cL, aB, cM, cN, cO, T int32
	var dK int64
	_, _, _, _, _ = cV, dp, ds, dG, dJ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dK = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto s
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 74171
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 29040
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, V+106044, b+48)
	a = m.M
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cM {
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	if cN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
h:
	cO = m.G1
	Fn8548(m, cO+74152, 870, cO+1614)
	a = m.M
	T = 0
d:
	m.G0 = b + 128
	return T
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cK {
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL
	if cL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 74171
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 29040
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, az+106044, b+80)
	a = m.M
	goto b
T:
	S = t + 2
	goto a
U:
	S = t + 3
	goto a
e:
	c3 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[82])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bc == 0 {
		goto V
	}
	c5 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, w, bb)
	a = m.M
	d = c5
W:
	if d != 0 {
		goto X
	}
	bd = m.G1
	Fn8548(m, bd+74152, 872, bd+1614)
	a = m.M
	j = 0
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		T = j
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cI {
		T = j
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ
	if cJ != 0 {
		T = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	T = j
	goto d
u:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aI = l2
		goto Y
	}
	aG = l2
	aH = b + 104 + l2<<2
	a7 = a6
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cY == 0 {
		S = aG
		goto a
	}
	a8 = aG + 1
	a9 = a7 + -1
	if a9 != 0 {
		aG = a8
		aH = aH + 4
		a7 = a9
		goto Z
	}
	aI = a8
Y:
	if uint32(l2+1) < 3 {
		goto e
	}
	t = aI
	u = b + 104 + aI<<2
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cZ == 0 {
		S = t
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if c0 != 0 {
		goto ab
	}
	S = t + 1
	goto a
Q:
	cW = m.G1
	cX = Fn8649(m, l3, a1, b+112, b+104, l2, U, cW+74171)
	a = m.M
	if cX < 0 {
		goto b
	}
	goto u
s:
	if l2 != 2 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	goto e
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	cR = m.G1
	cS = Fn8649(m, l3, a1, b+112, b+104, l2, U, cR+74171)
	a = m.M
	if cS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
R:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	goto t
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if c1 == 0 {
		goto T
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if c2 == 0 {
		goto U
	}
	ba = t + 4
	if ba != 2 {
		t = ba
		u = u + 16
		goto aa
	}
	goto e
V:
	c6 = m.Env.PyObject_GetAttr(m, w, bb)
	a = m.M
	d = c6
	goto W
X:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[82])))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bf == 0 {
		goto ag
	}
	c9 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, v, be)
	a = m.M
	i = c9
ah:
	if i != 0 {
		goto ai
	}
	W = 0
	H = W
	I = W
	z = d
	J = 872
	K = W
	L = W
j:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	N = 0
	if I == N {
		ag = H
		ah = N
		ai = N
		aj = J
		ak = K
		al = L
		goto w
	}
	aT = H
	O = I
	aU = N
	aV = N
	aW = J
	aX = K
	aY = L
x:
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	ag = aT
	ah = aV
	ai = aU
	aj = aW
	ak = aX
	al = aY
w:
	if ag == 0 {
		P = ah
		Q = ai
		as = aj
		R = ak
		p = al
		goto k
	}
	am = ag
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cu
	if cu != 0 {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = an
	Q = ao
	as = ap
	R = aq
	p = ar
k:
	if p == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	cx = m.G1
	Fn8548(m, cx+74152, as, cx+1614)
	a = m.M
	aZ = 0
	if R == aZ {
		q = P
		r = Q
		s = aZ
		goto m
	}
	at = P
	au = Q
	av = aZ
	aw = R
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cy {
		q = at
		r = au
		s = av
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz
	if cz != 0 {
		q = at
		r = au
		s = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	q = at
	r = au
	s = av
m:
	if i == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		j = s
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		j = s
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		j = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto f
ag:
	da = m.Env.PyObject_GetAttr(m, v, be)
	a = m.M
	i = da
	goto ah
ai:
	db = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[83])))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bh == 0 {
		goto al
	}
	dd = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, w, bg)
	a = m.M
	k = dd
am:
	if k != 0 {
		goto an
	}
	bi = 0
	ad = bi
	ae = 873
	af = bi
p:
	cl = m.G1
	Fn8548(m, cl+74152, ae, cl+1614)
	a = m.M
	cm = ad
	cn = af
	co = 0
ao:
	at = cm
	au = cn
	av = co
	aw = d
	goto ak
al:
	de = m.Env.PyObject_GetAttr(m, w, bg)
	a = m.M
	k = de
	goto am
an:
	bj = 0
	l = Fn8665(m, k, i, bj)
	a = m.M
	if l != 0 {
		goto ap
	}
	aa = bj
	ab = k
	ac = 873
q:
	aS = 0
	aT = aa
	O = ab
	aU = aS
	aV = aS
	aW = ac
	aX = d
	aY = aS
	goto x
ap:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	df = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[83])))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bn == 0 {
		goto aq
	}
	dh = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, v, bm)
	a = m.M
	n = dh
ar:
	bo = 873
	bp = 0
	if n != 0 {
		goto as
	}
	bs = 0
	bt = bp
at:
	H = bs
	I = 0
	z = l
	J = bo
	K = d
	L = bt
	goto j
aq:
	di = m.Env.PyObject_GetAttr(m, v, bm)
	a = m.M
	n = di
	goto ar
au:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G13
	if by == dj {
		goto av
	}
	dk = m.G11
	if by != dk {
		goto aw
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 2 {
		A = bz
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		bC = bA
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dl
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bD <= 1073741823 {
		bK = bD
		bL = X
		aM = aJ
		goto D
	}
	B = X
	C = aJ
E:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		e = B
		g = C
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = B
		bU = c
		bV = C
		goto F
	}
	e = B
	g = C
g:
	bW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[84])))
	aO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[85])))
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aO, dx)
	a = m.M
	if E == 0 {
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		h = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bX + 1
	h = E
G:
	b0 = 0
	F = Fn8665(m, d, i, b0)
	a = m.M
	if F != 0 {
		goto az
	}
	am = h
	an = e
	ao = g
	ap = 874
	aq = d
	ar = b0
	goto aj
as:
	x = Fn8665(m, d, n, 0)
	a = m.M
	if x == 0 {
		H = 0
		I = n
		z = l
		J = bo
		K = d
		L = bp
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	c = m.Env.PyNumber_Divmod(m, l, x)
	a = m.M
	if c != 0 {
		goto au
	}
	bs = x
	bt = 0
	goto at
I:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dD = Fn8547(m)
	a = m.M
	if dD != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	ci = m.G1
	if o != 0 {
		goto aB
	}
	cj = 29040
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ci+55209, b+32)
	a = m.M
aA:
	ck = 0
	ag = o
	ah = ck
	ai = ck
	aj = 873
	ak = d
	al = 0
	goto w
F:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	e = bT
	g = bV
	goto g
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dt)+112))
	o = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aE
	}
	cf = 0
	goto I
L:
	aa = 0
	ab = c
	ac = 873
	goto q
aw:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aD
	}
	goto L
D:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
	B = bL
	C = aM
	goto E
aF:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI + 1
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bJ {
		B = Y
		C = aL
		goto E
	}
	bK = bJ
	bL = Y
	aM = aL
	goto D
C:
	if A < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dm = m.G1
	dn = m.G34
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, dm+106128, b)
	a = m.M
	goto L
av:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE == 2 {
		goto aF
	}
	A = bE
	goto C
aH:
	aK = 0
	bF = 873
	if A < aK {
		aa = aK
		ab = c
		ac = bF
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bG = m.G1
	if A == 1 {
		goto aI
	}
	bH = 29040
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG + bH
	dq = m.G34
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bG+55209, b+16)
	a = m.M
	aa = aK
	ab = c
	ac = bF
	goto q
aI:
	bH = 106664
	goto aJ
aE:
	D = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		cf = 1
		goto I
	}
	bQ = 0
	du = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dv = Fn8542(m, du, 2)
	a = m.M
	if !(bQ <= dv) {
		H = o
		I = bQ
		z = D
		J = 873
		K = d
		L = f
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		e = o
		g = D
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		e = o
		g = D
		goto g
	}
	bT = o
	bU = f
	bV = D
	goto F
ay:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto M
	}
	dy = m.G20
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bY, dz)
	a = m.M
	if dA != 0 {
		goto aK
	}
	ad = e
	ae = 874
	af = g
	goto p
M:
	bZ = Fn8544(m, aO)
	a = m.M
	if bZ != 0 {
		h = bZ
		goto G
	}
	ad = e
	ae = 874
	af = g
	goto p
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
az:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G32
	if dB == dC {
		goto aL
	}
	G = h
	b5 = b + 116
	y = 0
	b6 = -2147483646
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aR = Fn8534(m, G, b5, b6)
	a = m.M
	if y == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto N
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if aR != 0 {
		goto aN
	}
	ad = e
	ae = 874
	af = g
	goto p
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b1 + 1
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b2 + 1
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	G = aP
	b5 = b + 112
	y = aQ
	b6 = 3
	goto aM
aN:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		cd = 0
		aT = cd
		O = aR
		aU = g
		aV = e
		aW = 874
		aX = d
		aY = cd
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ce + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	cm = e
	cn = g
	co = Z
	goto ao
aB:
	cj = 106664
	goto aC
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, ct, b, cu, ai, aj, aF, cv, cw, q, P, cx, cy, cz, Q, aG int32
	var e, aH, aI, cA, ak, cB, z, aJ, R, cC, cD, cE, aK, aL, aM, cF int32
	var cG, cH, aN, h, cI, aO, cJ, aP, cK, cL, g, aQ, aR, aS, aT, cM int32
	var cN, c, aU, al, aV, aW, aX, aY, cO, cP, aZ, a0, S, a1, cQ, a2 int32
	var am, a3, a4, A, cR, cS, cT, cU, a5, a6, cV, cW, cX, T, a7, an int32
	var a8, a9, ao, ba, B, C, bb, bc, f, bd, be, cY, ap, o, D, bf int32
	var cZ, c0, bg, bh, bi, bj, bk, d, i, bl, bm, c1, c2, c3, bn, c4 int32
	var aq, c5, E, bo, bp, c6, c7, c8, bq, j, c9, br, da, bs, db, dc int32
	var k, bt, bu, dd, de, ar, as, bv, bw, bx, by, F, bz, x, bA, df int32
	var dg, U, bB, bC, bD, bE, bF, bG, dh, at, di, G, bH, bI, dj, dk int32
	var dl, bJ, l, dm, bK, dn, bL, do, dp, n, bM, bN, bO, dq, dr, au int32
	var av, bP, bQ, bR, bS, H, bT, y, bU, ds, dt, V, bV, bW, bX, bY int32
	var bZ, b0, b1, r, b2, b3, aw, ax, b4, ay, W, az, aA, aB, aC, b5 int32
	var b6, X, Y, Z, aa, ab, b7, b8, b9, ca, cb, cc, cd, du, ce, cf int32
	var dv, dw, dx, s, t, u, v, ac, ad, ae, af, cg, ch, I, J, ag int32
	var ci, aD, K, L, N, cj, ck, cl, cm, cn, p, w, co, cp, ah, cq int32
	var cr, cs, O int32
	var dy int64
	_, _, _, _, _ = cz, cE, cU, cX, dx
	aE = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	cu = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	if l3 == aE {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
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
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 67245
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 106664
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, R+106044, b+48)
	a = m.M
a:
	cs = m.G1
	Fn9168(m, cs+67240, 261, cs+3054)
	a = m.M
	O = 0
e:
	m.G0 = b + 128
	return O
c:
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		O = p
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		O = p
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		O = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = p
	goto e
v:
	p = 0
	w = e
	goto c
f:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cn = m.G1
	Fn9168(m, cn+67240, 266, cn+3054)
	a = m.M
	goto v
i:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		p = K
		w = L
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		p = K
		w = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	p = K
	w = L
	goto c
g:
	ci = m.G1
	Fn9168(m, ci+67240, ag, ci+3054)
	a = m.M
	aD = 0
	if J == aD {
		p = aD
		w = I
		goto c
	}
	K = aD
	L = I
	N = J
	goto i
x:
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		I = ac
		J = ad
		ag = af
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		I = ac
		J = ad
		ag = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = ac
	J = ad
	ag = af
	goto g
b:
	if u == 0 {
		I = s
		J = t
		ag = v
		goto g
	}
	ac = s
	ad = t
	ae = u
	af = v
	goto x
y:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cc = 266
	cd = 0
	du = Fn9335(m)
	a = m.M
	if du != 0 {
		s = e
		t = cd
		u = o
		v = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	ce = m.G1
	if o != 0 {
		goto V
	}
	cf = 29040
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + cf
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ce+55209, b+32)
	a = m.M
	s = e
	t = cd
	u = o
	v = cc
	goto b
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	s = Y
	t = Z
	u = aa
	v = ab
	goto b
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto C
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	if ay == 0 {
		s = az
		t = aA
		u = aB
		v = aC
		goto b
	}
	X = ay
	Y = az
	Z = aA
	aa = aB
	ab = aC
	goto A
j:
	b4 = m.G1
	Fn9168(m, b4+67240, aw, b4+3054)
	a = m.M
	K = 0
	L = ax
	N = i
	goto i
k:
	aw = 268
	ax = d
	goto j
l:
	aw = 270
	ax = d
	goto j
m:
	b3 = m.G1
	Fn9168(m, b3+67240, 266, b3+3054)
	a = m.M
	goto v
n:
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[89])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aP == 0 {
		goto X
	}
	cK = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	g = cK
Y:
	if g != 0 {
		goto Z
	}
	aQ = 0
	X = h
	Y = e
	Z = aQ
	aa = aQ
	ab = 266
	goto A
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ab
	}
	cF = m.G20
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aM, cG)
	a = m.M
	if cH == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aN = Fn9175(m, ak)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto n
ac:
	if q == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
o:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ad:
	aI = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[87])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[88])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if z == 0 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		h = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	h = z
	goto n
s:
	if l2 != 1 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e = Q
	goto o
t:
	cv = m.G1
	cw = Fn9319(m, l3, l1+l2<<2, b+112, b+108, l2, ai, cv+67245)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cw < 0 {
		goto ac
	}
	if l2 != 0 {
		e = q
		goto o
	}
	if q != 0 {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 67245
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 106664
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, P+106044, b+80)
	a = m.M
	goto a
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto t
X:
	cL = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	g = cL
	goto Y
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cN, b+112, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto p
	}
	al = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		aW = al
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV
ah:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if c == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G13
	if aY == cO {
		goto ai
	}
	cP = m.G11
	if aY != cP {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		A = aZ
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		a2 = a0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a1 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cQ
ak:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		a9 = a3
		ao = am
		ba = S
		goto F
	}
	B = am
	C = S
G:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		d = B
		i = C
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc == 0 {
		bi = B
		bj = c
		bk = C
		goto H
	}
	d = B
	i = C
h:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+87)))
	c3 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[87])))
	if c2&8 == 0 {
		goto al
	}
	c4 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bn, aq, c5)
	a = m.M
	if E == 0 {
		goto am
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		j = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bo + 1
	j = E
J:
	c9 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[92])))
	da = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bs == 0 {
		goto an
	}
	db = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	k = db
ao:
	if k != 0 {
		goto ap
	}
	ac = d
	ad = i
	ae = j
	af = 268
	goto x
H:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	i = bk
	goto h
aj:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	o = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aq
	}
	b9 = 0
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	B = ao
	C = ba
	goto G
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
as:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= a8 {
		B = an
		C = T
		goto G
	}
	a9 = a8
	ao = an
	ba = T
	goto F
E:
	if A < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cR = m.G1
	cS = m.G34
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+106128, b)
	a = m.M
	goto f
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ar
	}
	A = a4
	goto E
at:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a5 = m.G1
	if A == 1 {
		goto au
	}
	a6 = 29040
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, a5+55209, b+16)
	a = m.M
	goto f
au:
	a6 = 106664
	goto av
aq:
	D = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		b9 = 1
		goto y
	}
	bf = 0
	cZ = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c0 = Fn9332(m, cZ, 2)
	a = m.M
	if !(bf <= c0) {
		ay = f
		W = D
		az = e
		aA = bf
		aB = o
		aC = 266
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(bg <= 1073741823) {
		d = D
		i = o
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		d = D
		i = o
		goto h
	}
	bi = D
	bj = f
	bk = o
	goto H
d:
	b2 = Fn9365(m, i, r, 0)
	a = m.M
	if b2 != 0 {
		K = b2
		L = r
		N = i
		goto i
	}
	aw = 271
	ax = r
	goto j
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = b1
	goto d
al:
	dh = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[93])))
	di = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, bn, at, di)
	a = m.M
	if G == 0 {
		goto aw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		l = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bH + 1
	l = G
M:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[92])))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto ax
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	n = do
ay:
	if n != 0 {
		goto az
	}
	bM = 0
	ay = bM
	W = l
	az = d
	aA = i
	aB = bM
	aC = 270
	goto B
am:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	c6 = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn9175(m, aq)
	a = m.M
	if bq == 0 {
		goto k
	}
	j = bq
	goto J
an:
	dc = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	k = dc
	goto ao
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = m.G32
	if dd == de {
		goto aB
	}
	F = k
	bz = b + 116
	x = 0
	bA = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg
	U = Fn9161(m, F, bz, bA)
	a = m.M
	if x == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if U == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		r = U
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		b1 = U
		goto L
	}
	r = U
	goto d
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw + 1
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	F = ar
	bz = b + 112
	x = as
	bA = 3
	goto aC
aw:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aF
	}
	dj = m.G20
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bI, dk)
	a = m.M
	if dl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bJ = Fn9175(m, at)
	a = m.M
	if bJ == 0 {
		goto l
	}
	l = bJ
	goto M
ax:
	dp = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	n = dp
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dr = m.G32
	if dq == dr {
		goto aG
	}
	H = n
	bT = b + 116
	y = 0
	bU = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	V = Fn9161(m, H, bT, bU)
	a = m.M
	if y == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if V == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		r = V
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		r = V
		goto d
	}
	b1 = V
	goto L
aG:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bQ + 1
aJ:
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
	H = au
	bT = b + 112
	y = av
	bU = 3
	goto aH
V:
	cf = 106664
	goto W
}
func Fn9387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bZ, b, ao, F, ap, S, aq, T, ar, U, as, b0, b1, V, at int32
	var W, au, X, av, G, b2, b3, b4, b5, b6, aw, ax, Y, Z, b7, aa int32
	var ab, p, q, b8, b9, ca, cb, ay, az, H, f, ac, ad, aA, cc, aB int32
	var aC, r, cd, ce, aD, aE, aF, aG, aH, c, aI, aJ, cf, cg, ch, ae int32
	var aK, aL, aM, aN, ci, af, cj, w, aO, aP, ck, cl, cm, aQ, i, cn int32
	var aR, co, aS, cp, cq, g, aT, aU, x, cr, cs, ag, ah, aV, aW, aX int32
	var aY, y, aZ, s, a0, t, a1, a2, a3, a4, a5, a6, a7, a8, ct, cu int32
	var cv, a9, ai, cw, ba, cx, cy, j, cz, cA, bb, cB, bc, cC, cD, cE int32
	var cF, k, bd, u, be, bf, bg, bh, cG, bi, bj, bk, aj, bl, bm, bn int32
	var bo, bp, bq, br, cH, bs, ak, cI, bt, cJ, cK, n, cL, bu, bv, bw int32
	var al, bx, by, v, bz, cM, cN, bA, bB, bC, z, cO, cP, cQ, cR, h int32
	var cS, am, bD, A, B, C, bE, bF, I, J, bG, bH, d, e, bI, l int32
	var o, bJ, bK, K, bL, bM, L, bN, bO, N, bP, bQ, D, O, cT, cU int32
	var cV, P, bR, bS, Q, bT, bU, R, bV, bW, bX, E int32
	var cW, cX, bY int64
	_, _, _ = b4, cd, cV
	an = 0
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == an {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto q
	}
	ap = l1 + l2<<2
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
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 37442
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29040
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+106044, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bX = m.G1
	Fn9168(m, bX+37424, 414, bX+3054)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 37442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29040
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+106044, b+32)
	a = m.M
	goto c
R:
	D = q + 2
	goto b
S:
	D = q + 3
	goto b
T:
	D = l2 + Z
	goto b
f:
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[98])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	if aA < 1 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cc != 20 {
		goto t
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99]))) = aC
	r = *(*int32)(unsafe.Add(a, uint32(aB+984068+aC<<2)+1736))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(r))) = bY
	cd = m.Env.PyObject_Init(m, r, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	c = r
U:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
W:
	cf = m.G5
	cg = m.G14
	ch = m.G26
	ae = base.B2i32(f == ch)
	aK = ae | (base.B2i32(f == cg) | base.B2i32(f == cf))
k:
	if aK != 0 {
		aM = ae
		goto u
	}
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto u
	}
	d = 421
	e = c
a:
	bI = m.G1
	Fn9168(m, bI+37424, d, bI+3054)
	a = m.M
	l = 0
	o = e
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		E = l
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		E = l
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		E = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = l
	goto e
w:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ab = l2
		goto X
	}
	Y = b + 80 + l2<<2
	Z = 0
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 == 0 {
		goto T
	}
	aa = Z + 1
	if ax^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Y
	}
	ab = l2 + aa
X:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 80 + ab<<2
	q = ab
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b8 == 0 {
		D = q
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b9 != 0 {
		goto aa
	}
	D = q + 1
	goto b
O:
	b5 = m.G1
	b6 = Fn9319(m, l3, ap, b+64, b+80, l2, F, b5+37442)
	a = m.M
	if b6 < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	b0 = m.G1
	b1 = Fn9319(m, l3, ap, b+64, b+80, l2, F, b0+37442)
	a = m.M
	if b1 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ca == 0 {
		goto R
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cb == 0 {
		goto S
	}
	ay = q + 4
	if ay != 3 {
		p = p + 16
		q = ay
		goto Z
	}
	goto f
t:
	ce = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aD = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if aD != 0 {
		c = aD
		goto U
	}
	aE = 414
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		d = aE
		e = aF
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	d = aE
	e = aH
	goto a
x:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		d = I
		e = c
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		d = I
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	e = c
	goto a
n:
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		d = C
		e = c
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		d = C
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	e = c
	goto a
o:
	if aK != 0 {
		br = ae
		goto y
	}
	bq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bq {
		br = bq
		goto y
	}
	d = 423
	e = c
	goto a
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bp = 422
	if k == 0 {
		d = bp
		e = c
		goto a
	}
	B = k
	C = bp
	goto n
u:
	if aM == 0 {
		goto o
	}
	aN = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[87])))
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[93])))
	cj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ci, af, cj)
	a = m.M
	if w == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		i = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	i = w
A:
	cn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[100])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aS == 0 {
		goto aj
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	g = cp
ak:
	if g != 0 {
		goto al
	}
	I = 421
	J = i
	goto x
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto B
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aP, cl)
	a = m.M
	if cm != 0 {
		goto am
	}
	d = 421
	e = c
	goto a
B:
	aQ = Fn9175(m, af)
	a = m.M
	if aQ != 0 {
		i = aQ
		goto A
	}
	d = 421
	e = c
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cq = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	g = cq
	goto ak
al:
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
	x = Fn9359(m, f, -1, 1)
	a = m.M
	if x == 0 {
		B = g
		C = 421
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G32
	if cr == cs {
		goto an
	}
	y = g
	aZ = -2147483647
	s = 0
	a0 = b + 68
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	t = Fn9161(m, y, a0, aZ)
	a = m.M
	if s == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if t != 0 {
		goto ap
	}
	d = 421
	e = c
	goto a
an:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV + 1
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	y = ag
	aZ = 2
	s = ah
	a0 = b + 64
	goto ao
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ct = m.G5
	if t != ct {
		goto o
	}
as:
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[101])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto at
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ai, a9)
	a = m.M
	j = cx
au:
	if j != 0 {
		goto av
	}
	d = 422
	e = c
	goto a
G:
	cu = m.G5
	if t != cu {
		goto o
	}
	goto as
at:
	cy = m.Env.PyObject_GetAttr(m, ai, a9)
	a = m.M
	j = cy
	goto au
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G11
	if cz != cA {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bb <= cB>>1 {
		goto ax
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+bc<<2)))
	k = cD
H:
	if k == 0 {
		goto I
	}
	bd = 0
	u = Fn9365(m, j, k, bd)
	a = m.M
	if u == bd {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = Fn9365(m, cG, u, 1)
	a = m.M
	if bi != 0 {
		goto ay
	}
	I = 422
	J = u
	goto x
aw:
	cF = Fn9381(m, f)
	a = m.M
	k = cF
	goto H
ax:
	cE = Fn9380(m, f)
	a = m.M
	k = cE
	goto H
I:
	goto ah
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto k
y:
	if br == 0 {
		goto h
	}
	cH = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[101])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bt == 0 {
		goto az
	}
	cJ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ak, bs)
	a = m.M
	n = cJ
aA:
	if n != 0 {
		goto aB
	}
	d = 424
	e = c
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bA = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if bA != 0 {
		goto aD
	}
	d = 426
	e = c
	goto a
az:
	cK = m.Env.PyObject_GetAttr(m, ak, bs)
	a = m.M
	n = cK
	goto aA
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = Fn9365(m, cL, n, 1)
	a = m.M
	if bu == 0 {
		B = n
		C = 424
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	h = Fn9159(m, z+857196, 0, cO, c, cP, cQ, cR)
	a = m.M
	if h == 0 {
		d = 428
		e = c
		goto a
	}
	cS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = am
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
aE:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= A {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	if A == 1073741823 {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		l = h
		o = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = h
	o = c
	goto g
}
func Fn10960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b5, b, h, an, b6, ab, ac, ao, b7, b8, ap, b9, aq, ca, ar int32
	var ad, cb, O, cc, cd, ce, P, as, at, ae, au, cf, av, cg, aw, w int32
	var ax, Q, x, ay, ch, az, aA, A, ci, R, cj, ck, cl, cm, aB, aC int32
	var aD, aE, aF, c, aG, cn, y, co, cp, cq, cr, aH, aI, cs, af, ct int32
	var cu, S, cv, cw, B, ag, aJ, aK, C, cx, cy, cz, cA, aL, aM, ah int32
	var aN, cB, aO, cC, ai, cD, D, aP, aQ, cE, cF, cG, aR, j, cH, aS int32
	var cI, aT, cJ, cK, g, aU, aV, i, cL, aW, cM, aX, aj, ak, cN, cO int32
	var aY, cP, cQ, cR, cS, aZ, k, a0, a1, a2, a3, E, z, al, a4, a5 int32
	var a6, cT, am, cU, F, a7, a8, cV, cW, cX, a9, l, cY, ba, cZ, bb int32
	var c0, c1, f, bc, bd, be, bf, bg, c2, c3, n, bh, bi, bj, T, bk int32
	var c4, bl, bm, q, c5, c6, bn, bo, bp, bq, o, br, bs, c7, G, c8 int32
	var c9, da, db, dc, H, bt, bu, bv, bw, dd, de, bx, by, bz, bA, bB int32
	var bC, bD, I, bE, bF, bG, bH, bI, bJ, bK, r, p, s, t, bL, bM int32
	var J, K, L, bN, bO, u, v, bP, bQ, d, e, bR, U, V, bS, bT int32
	var W, bU, bV, X, bW, bX, bY, bZ, Y, b0, b1, b2, b3, b4, N int32
	var df, Z int64
	_, _, _, _ = ce, ci, cl, c5
	aa = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == aa {
		N = aa
		goto d
	}
	an = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	df = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	if l3 == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto f
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 106664
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, R+106044, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b4 = m.G1
	Fn10704(m, b4+40291, 469, b4+3421)
	a = m.M
	N = aa
d:
	m.G0 = b + 80
	return N
p:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bY {
		N = V
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		N = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	N = V
	goto d
a:
	bR = m.G1
	Fn10704(m, bR+40291, e, bR+3421)
	a = m.M
	U = d
	V = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		y = w
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = cn
S:
	co = m.G26
	if y == co {
		goto s
	}
	cp = m.G14
	if y == cp {
		goto s
	}
	cq = m.G5
	if y != cq {
		goto T
	}
s:
	cr = m.G26
	aI = base.B2i32(y == cr)
U:
	if aI == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cs == 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	S = 483
	cv = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	B = Fn10696(m, cw, b+60, -2147483647, af)
	a = m.M
	if B == af {
		d = c
		e = S
		goto a
	}
	ag = 0
	Fn10738(m, B, ag, ag, ag)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		d = c
		e = S
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		d = c
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = c
	e = S
	goto a
u:
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+152))
	aB = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, Q, 0)
	a = m.M
	if aB != 0 {
		c = aB
		goto r
	}
	aC = 469
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		d = aD
		e = aC
		goto a
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	d = aF
	e = aC
	goto a
j:
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[109])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[110])))
	if ay < 1 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ch != 12 {
		goto u
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[110]))) = aA
	A = *(*int32)(unsafe.Add(a, uint32(az+1014372+aA<<2)+3724))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	ci = m.Env.PyObject_Init(m, A, Q)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	c = A
	goto r
m:
	if l2 != 1 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	cf = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < av {
		goto W
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = av + 1
W:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	w = aw
	goto j
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
n:
	b7 = m.G1
	b8 = Fn10893(m, l3, l1+l2<<2, b+56, h, b+72, l2, ab, b7+40323, 1)
	a = m.M
	if b8 < 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ad = ap
		goto X
	}
	b9 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aq {
		goto Y
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ad = ar
X:
	if l2 != 0 {
		w = ad
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cb != 0 {
		w = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 40323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 106664
	cc = m.G16
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+106044, b+32)
	a = m.M
	goto f
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto n
T:
	aH = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto U
	}
	d = c
	e = 482
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = m.G26
	if C == cx {
		goto v
	}
	cy = m.G14
	if C == cy {
		goto v
	}
	cz = m.G5
	if C != cz {
		goto aa
	}
v:
	cA = m.G26
	aM = base.B2i32(C == cA)
ab:
	if aM == 0 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		z = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = cB
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	a6 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[111])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[115])))
	cU = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cT, am, cU)
	a = m.M
	if F == 0 {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		l = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
	l = F
x:
	cY = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[116])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bb == 0 {
		goto ae
	}
	c0 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l, ba)
	a = m.M
	f = c0
af:
	if f != 0 {
		goto ag
	}
	bI = l
	bJ = 485
ah:
	bK = 0
	r = bK
	p = bI
	s = bJ
	t = bK
c:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if r == 0 {
		u = s
		v = t
		goto k
	}
	J = r
	K = s
	L = t
z:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		u = K
		v = L
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		u = K
		v = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = K
	v = L
k:
	if v == 0 {
		d = c
		e = u
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		d = c
		e = u
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		d = c
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	e = u
	goto a
aa:
	aL = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto ab
	}
	d = c
	e = 484
	goto a
ac:
	aO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[112])))
	cD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ai, cD)
	a = m.M
	if D == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		j = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aP + 1
	j = D
A:
	cH = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[113])))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aT == 0 {
		goto aj
	}
	cJ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	g = cJ
ak:
	if g != 0 {
		goto al
	}
	bI = j
	bJ = 484
	goto ah
ai:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aQ, cF)
	a = m.M
	if cG != 0 {
		goto am
	}
	d = c
	e = 484
	goto a
B:
	aR = Fn10711(m, ai)
	a = m.M
	if aR != 0 {
		j = aR
		goto A
	}
	d = c
	e = 484
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cK = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	g = cK
	goto ak
al:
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
	i = m.Env.PyDict_Copy(m, h)
	a = m.M
	if i == 0 {
		J = g
		K = 484
		L = 0
		goto z
	}
	cL = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[114])))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if aX == 0 {
		goto an
	}
	aj = 484
	ak = 0
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+14034)
	a = m.M
	if cO != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aY != 0 {
		k = aY
		goto D
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	cQ = m.G1
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+52899)
	a = m.M
	r = g
	p = i
	s = aj
	t = ak
	goto c
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	if E == 1073741823 {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		z = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = k
	goto b
an:
	aZ = m.Env.PyObject_Call(m, g, aW, i)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto D
	}
	r = g
	p = i
	s = 484
	t = 0
	goto c
ad:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto G
	}
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a8, cW)
	a = m.M
	if cX != 0 {
		goto ao
	}
	d = c
	e = 485
	goto a
G:
	a9 = Fn10711(m, am)
	a = m.M
	if a9 != 0 {
		l = a9
		goto x
	}
	d = c
	e = 485
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ae:
	c1 = m.Env.PyObject_GetAttr(m, l, ba)
	a = m.M
	f = c1
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
aq:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	n = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if n == 0 {
		J = f
		K = 486
		L = f
		goto z
	}
	bj = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[118])))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[119])))
	if bk < 1 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c4 != 32 {
		goto J
	}
	bl = m.G1
	bm = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[119]))) = bm
	q = *(*int32)(unsafe.Add(a, uint32(bl+1014372+bm<<2)+3760))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(q))) = Z
	c5 = m.Env.PyObject_Init(m, q, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	o = q
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bs + 1
at:
	c7 = m.G2
	G = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[124])))
	H = Fn10904(m, c8, c7+6068, c9, o, da, db, dc)
	a = m.M
	if H == 0 {
		I = o
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bx = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if bx != 0 {
		U = c
		V = bx
		goto p
	}
	d = c
	e = 485
	goto a
l:
	bE = 486
	bF = m.G1
	Fn10704(m, bF+35133, bE, bF+3421)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	r = f
	p = n
	s = bE
	t = f
	goto c
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+152))
	bn = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if bn != 0 {
		o = bn
		goto ar
	}
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		I = bo
		goto l
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	I = bq
	goto l
}
func Fn11028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b1, b, ao, E, ap, U, aq, V, ar, W, as, X, b2, b3, Y int32
	var at, Z, au, aa, av, F, b4, b5, b6, ab, b7, b8, aw, ax, ac, ad int32
	var b9, ae, af, n, o, ca, cb, cc, cd, ay, az, G, ce, cf, aA, cg int32
	var aB, aC, s, ch, ci, aD, aE, aF, aG, aH, d, aI, cj, ag, ck, t int32
	var aJ, aK, cl, cm, cn, aL, h, co, cp, ah, ai, aM, aN, aO, aP, p int32
	var u, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cq, aj, cr, v, aZ, a0 int32
	var cs, ct, cu, a1, i, cv, a2, cw, a3, cx, cy, c, a4, a5, a6, a7 int32
	var cz, ak, cA, w, a8, a9, cB, cC, cD, ba, q, bb, bc, H, al, cE int32
	var cF, cG, bd, be, cH, cI, g, bf, bg, bh, I, bi, cJ, bj, bk, k int32
	var cK, cL, bl, bm, bn, bo, j, bp, bq, cM, x, cN, cO, cP, cQ, cR int32
	var y, br, bs, bt, bu, cS, cT, bv, bw, bx, by, bz, bA, bB, z, J int32
	var bC, bD, bE, r, A, bF, bG, l, bH, am, bI, bJ, bK, e, f, bL int32
	var K, B, bM, bN, L, bO, bP, N, bQ, bR, O, bS, bT, C, P, cU int32
	var cV, cW, Q, bU, bV, R, bW, bX, S, bY, bZ, b0, D int32
	var cX, cY, T int64
	_, _, _, _ = b6, ch, cK, cW
	an = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == an {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto o
	}
	ap = l1 + l2<<2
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
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 22650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29040
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+106044, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	b0 = m.G1
	Fn10704(m, b0+22612, 999, b0+3421)
	a = m.M
	D = 0
e:
	m.G0 = b + 96
	return D
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 22650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 29040
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, P+106044, b+32)
	a = m.M
	goto c
P:
	C = o + 2
	goto b
Q:
	C = o + 3
	goto b
R:
	C = l2 + ad
	goto b
f:
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[129])))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[130])))
	if aA < 1 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cg != 12 {
		goto r
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[130]))) = aC
	s = *(*int32)(unsafe.Add(a, uint32(aB+1014372+aC<<2)+4012))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	ch = m.Env.PyObject_Init(m, s, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	d = s
S:
	aI = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[111])))
	ag = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[131])))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ag, ck)
	a = m.M
	if t == 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		h = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	h = t
s:
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G32
	if co == cp {
		goto U
	}
	p = 0
	u = h
	aQ = b + 68
	aR = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aS = 0
	aT = Fn10696(m, u, aQ, aR, aS)
	a = m.M
	if p == aS {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if aT != 0 {
		goto W
	}
	e = d
	f = 1002
a:
	bL = m.G1
	Fn10704(m, bL+22612, f, bL+3421)
	a = m.M
	K = e
	B = 0
X:
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		D = B
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		D = B
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		D = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = B
	goto e
v:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		af = l2
		goto Y
	}
	ac = b + 80 + l2<<2
	ad = 0
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b9 == 0 {
		goto R
	}
	ae = ad + 1
	if ax^ae != 3 {
		ac = ac + 4
		ad = ae
		goto Z
	}
	af = l2 + ae
Y:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + af<<2
	o = af
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if ca == 0 {
		C = o
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cb != 0 {
		goto ab
	}
	C = o + 1
	goto b
M:
	ab = 0
	b7 = m.G1
	b8 = Fn10893(m, l3, ap, b+64, ab, b+80, l2, E, b7+22650, ab)
	a = m.M
	if b8 < ab {
		goto c
	}
	goto v
o:
	if l2 != 3 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto f
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = 0
	b2 = m.G1
	b3 = Fn10893(m, l3, ap, b+64, X, b+80, l2, E, b2+22650, X)
	a = m.M
	if b3 < X {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto p
N:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto q
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cc == 0 {
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cd == 0 {
		goto Q
	}
	ay = o + 4
	if ay != 3 {
		n = n + 16
		o = ay
		goto aa
	}
	goto f
r:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aD = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aD != 0 {
		d = aD
		goto S
	}
	aE = 999
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		e = aF
		f = aE
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	e = aH
	f = aE
	goto a
T:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto w
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aK, cm)
	a = m.M
	if cn != 0 {
		goto ai
	}
	e = d
	f = 1002
	goto a
w:
	aL = Fn10711(m, ag)
	a = m.M
	if aL != 0 {
		h = aL
		goto s
	}
	e = d
	f = 1002
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	p = ai
	u = ah
	aQ = b + 64
	aR = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	aY = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[111])))
	aj = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[115])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aj, cr)
	a = m.M
	if v == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		i = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	i = v
y:
	cv = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[116])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a3 == 0 {
		goto am
	}
	cx = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, i, a2)
	a = m.M
	c = cx
an:
	if c != 0 {
		goto ao
	}
	r = i
	A = 1003
l:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c == 0 {
		e = d
		f = A
		goto a
	}
	l = A
m:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		e = d
		f = l
		goto a
	}
	am = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		bJ = am
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		e = d
		f = l
		goto a
	}
	bJ = bI
ap:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		e = d
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = d
	f = l
	goto a
al:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto A
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, a0, ct)
	a = m.M
	if cu != 0 {
		goto aq
	}
	e = d
	f = 1003
	goto a
A:
	a1 = Fn10711(m, aj)
	a = m.M
	if a1 != 0 {
		i = a1
		goto y
	}
	e = d
	f = 1003
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
am:
	cy = m.Env.PyObject_GetAttr(m, i, a2)
	a = m.M
	c = cy
	goto an
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
ar:
	a7 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111])))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[132])))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ak, cA)
	a = m.M
	if w == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		q = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a8 + 1
	q = w
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bb = b + 68
	bc = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[133])))
	al = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[134])))
	if al != cE {
		goto at
	}
	bd = 24
au:
	be = *(*int32)(unsafe.Add(a, uint32(H+bd)))
	if be == 0 {
		goto D
	}
	cH = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, bb, -2147483646, 0)
	a = m.M
	g = cH
av:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if g != 0 {
		goto aw
	}
	l = 1004
	goto m
as:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto F
	}
	cB = m.G20
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a9, cC)
	a = m.M
	if cD != 0 {
		goto ax
	}
	l = 1004
	goto m
F:
	ba = Fn10711(m, ak)
	a = m.M
	if ba != 0 {
		q = ba
		goto C
	}
	l = 1004
	goto m
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
D:
	cI = m.Env.PyObject_VectorcallDict(m, H, bb, int32(-2147483646), int32(0))
	a = m.M
	g = cI
	goto av
at:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al)+85)))
	if cF&8 == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)+28))
	bd = cG
	goto au
aw:
	bh = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[135])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[136])))
	if bi < 1 {
		goto G
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cJ != 32 {
		goto G
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136]))) = bk
	k = *(*int32)(unsafe.Add(a, uint32(bj+1014372+bk<<2)+4048))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(k))) = T
	cK = m.Env.PyObject_Init(m, k, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	j = k
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
az:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aA:
	cM = m.G2
	x = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	y = Fn10904(m, cN, cM+6073, cO, j, cP, cQ, cR)
	a = m.M
	if y == 0 {
		z = j
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bv = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483646), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if bv != 0 {
		K = d
		B = bv
		goto X
	}
	e = d
	f = 1003
	goto a
n:
	J = 1004
	bC = m.G1
	Fn10704(m, bC+34268, J, bC+3421)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		r = g
		A = J
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		r = g
		A = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = g
	A = J
	goto l
G:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+152))
	bl = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if bl != 0 {
		j = bl
		goto ay
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		z = bm
		goto n
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	z = bo
	goto n
}
func Fn12036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aC, cl, S, aD, ad, aE, ae, aF, cm, cn, af, aG, ag, aH int32
	var T, co, cp, cq, cr, cs, aI, ah, ai, aJ, ct, aK, aL, aj, o, p int32
	var cu, cv, cw, cx, aM, aN, j, h, cy, ak, cz, C, aO, aP, cA, cB int32
	var cC, aQ, g, cD, aR, cE, aS, cF, cG, q, al, cH, cI, am, an, aT int32
	var aU, aV, aW, D, aX, r, aY, s, aZ, a0, a1, a2, a3, a4, cJ, a5 int32
	var cK, a6, cL, cM, l, t, d, a7, a8, a9, ba, i, U, cN, cO, c int32
	var ao, bb, cP, cQ, bc, ap, cR, bd, be, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, bf, bg, bh, c0, e, bi, bj, bk, bl, c1, bm, c2, bn, c3, c4 int32
	var n, c5, c6, V, bo, bp, bq, br, c7, c8, bs, E, bt, bu, c9, aq int32
	var bv, da, db, F, dc, bw, dd, de, df, dg, u, dh, di, G, bx, by int32
	var ar, bz, bA, bB, bC, bD, bE, W, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, v, w, x, y, z, A, B, bQ, as, bR, X, at, au int32
	var bS, bT, bU, f, av, H, aw, ax, ay, az, aA, aB, bV, bW, I, J int32
	var K, L, N, O, P, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, k, Y, b9, ca, Z, cb, cc, Q, aa, dj, dk, dl, ab, cd, ce int32
	var ac, cf, cg, ch, R int32
	var dm, dn, do, ci, cj int64
	var dp float64
	_, _ = cq, dl
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	dm = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto d
	}
	if S == 0 {
		goto s
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 9345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29040
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, T+106044, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ch = m.G1
	Fn11761(m, ch+9320, 436, ch+1278)
	a = m.M
	R = 0
f:
	m.G0 = b + 80
	return R
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 9345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 29040
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+106044, b+32)
	a = m.M
	goto d
O:
	Q = o + 2
	goto c
P:
	Q = o + 3
	goto c
g:
	aN = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[141])))
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[142])))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ak, cz)
	a = m.M
	if C == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		g = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	g = C
u:
	cD = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[143])))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aS == 0 {
		goto R
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	q = cF
S:
	if q != 0 {
		goto T
	}
	al = 0
	as = al
	bR = 450
	X = g
	at = al
	au = al
U:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	bU = m.G1
	Fn11761(m, bU+9320, bR, bU+1278)
	a = m.M
	f = 0
	if at == f {
		I = as
		J = f
		K = f
		L = f
		N = f
		O = au
		P = f
		goto V
	}
	av = as
	H = at
	aw = f
	ax = au
	ay = f
	az = f
	aA = f
	aB = f
w:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	I = av
	J = aB
	K = az
	L = aw
	N = aA
	O = ax
	P = ay
V:
	if I == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if P == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if J == 0 {
		k = K
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		k = K
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		k = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = K
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		R = k
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		R = k
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		R = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	R = k
	goto f
y:
	aI = (2 - l2) & 3
	if aI == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 56 + l2<<2
	aJ = aI
X:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ct == 0 {
		Q = ah
		goto c
	}
	aK = ah + 1
	aL = aJ + -1
	if aL != 0 {
		ah = aK
		ai = ai + 4
		aJ = aL
		goto X
	}
	aj = aK
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = aj
	p = b + 56 + aj<<2
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if cu == 0 {
		Q = o
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cv != 0 {
		goto Z
	}
	Q = o + 1
	goto c
L:
	cr = m.G1
	cs = Fn11947(m, l3, aD, b+64, b+56, l2, S, cr+9345)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto y
s:
	if l2 != 2 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cm = m.G1
	cn = Fn11947(m, l3, aD, b+64, b+56, l2, S, cm+9345)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto t
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cw == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cx == 0 {
		goto P
	}
	aM = o + 4
	if aM != 2 {
		o = aM
		p = p + 16
		goto Y
	}
	goto g
a:
	bQ = m.G1
	Fn11761(m, bQ+9320, w, bQ+1278)
	a = m.M
	av = v
	H = s
	aw = x
	ax = y
	ay = z
	az = 0
	aA = A
	aB = B
	goto w
z:
	bP = 0
	av = d
	H = s
	aw = bL
	ax = bM
	ay = bP
	az = bN
	aA = bP
	aB = bO
	goto w
A:
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	bJ = m.G1
	Fn11761(m, bJ+9320, bE, bJ+1278)
	a = m.M
	bK = 0
	bL = bF
	bM = bG
	bN = bK
	bO = bK
	goto z
b:
	if e != 0 {
		goto ae
	}
	as = d
	bR = 453
	X = c
	at = s
	au = i
	goto U
af:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		goto ag
	}
	bh = bg
ah:
	c0 = m.Env.PyLong_FromLong(m, bh+-1)
	a = m.M
	e = c0
	goto b
q:
	bf = m.G1
	Fn11761(m, bf+9320, 449, bf+1278)
	a = m.M
	k = 0
	goto h
Q:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ai
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aP, cB)
	a = m.M
	if cC == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aQ = Fn11768(m, ak)
	a = m.M
	if aQ == 0 {
		goto q
	}
	g = aQ
	goto u
R:
	cG = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	q = cG
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G32
	if cH == cI {
		goto aj
	}
	D = g
	aX = b + 68
	r = 0
	aY = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn11754(m, D, aX, aY)
	a = m.M
	if r == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if s == 0 {
		goto q
	}
	cJ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[143])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a6 == 0 {
		goto al
	}
	cL = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	l = cL
am:
	if l != 0 {
		goto an
	}
	t = 0
	v = t
	w = 451
	x = t
	y = t
	z = t
	A = t
	B = t
	goto a
aj:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	D = am
	aX = b + 64
	r = an
	aY = 3
	goto ak
al:
	cM = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	l = cM
	goto am
an:
	d = Fn11994(m, l, s)
	a = m.M
	if d == 0 {
		a7 = 0
		bE = 451
		W = l
		bF = a7
		bG = a7
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	ba = 0
	i = m.Env.PyNumber_Rshift(m, j, s)
	a = m.M
	if i == 0 {
		U = 0
		v = d
		w = 452
		x = U
		y = U
		z = ba
		A = U
		B = U
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[144])))
	c = m.Env.PyNumber_Lshift(m, cO, d)
	a = m.M
	if c == 0 {
		ao = 0
		v = d
		w = 453
		x = ao
		y = i
		z = ba
		A = ao
		B = ao
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G27
	cQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[144])))
	if bb != cP {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&1 == 0 {
		goto ar
	}
	cR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = cR
	goto b
aq:
	cX = m.G25
	if bb != cX {
		goto as
	}
	dp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_add(dp, float64(-1)))
	a = m.M
	e = cY
	goto b
ar:
	bd = ap & 2
	be = int32(uint32(ap) >> 3)
	if be == 1 {
		goto af
	}
	if be != 2 {
		goto at
	}
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ci = dn<<30 | do
	if bd != 0 {
		goto au
	}
	cj = ci
av:
	cS = m.Env.PyLong_FromLongLong(m, cj+-1)
	a = m.M
	e = cS
	goto b
at:
	cT = m.G27
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	e = cW
	goto b
au:
	cj = 0 - ci
	goto av
as:
	cZ = m.Env.PyNumber_Subtract(m, c, bc)
	a = m.M
	e = cZ
	goto b
ag:
	bh = 0 - bg
	goto ah
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bk = 0
	bl = Fn11968(m, i, e)
	a = m.M
	if bk <= bl {
		goto aw
	}
	bC = 454
ax:
	bD = 0
	v = d
	w = bC
	x = e
	y = i
	z = bk
	A = bD
	B = bD
	goto a
aw:
	if bl == 0 {
		goto ay
	}
	c1 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[143])))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn == 0 {
		goto az
	}
	c3 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = c3
aA:
	if n != 0 {
		goto aB
	}
	bC = 455
	goto ax
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aC:
	bL = e
	bM = i
	bN = d
	bO = 0
	goto z
az:
	c4 = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = c4
	goto aA
aB:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[145])))
	V = Fn12037(m, n, c6, 8)
	a = m.M
	if V == 0 {
		bE = 455
		W = n
		bF = e
		bG = i
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	br = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	E = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483645), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if E == 0 {
		v = d
		w = 456
		x = e
		y = i
		z = V
		A = bs
		B = 0
		goto a
	}
	c9 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[148])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		F = aq
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[148])))
	F = db
aE:
	dc = m.G5
	if F == dc {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	de = m.G33
	if bw == de {
		goto J
	}
	if dd&268435456 == 0 {
		goto J
	}
aF:
	df = m.Env.PyNumber_Remainder(m, F, E)
	a = m.M
	u = df
aG:
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	dh = m.G34
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	G = Fn11754(m, di, b+68, -2147483647)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if G == 0 {
		goto i
	}
	ar = 0
	Fn11795(m, G, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	v = d
	w = 458
	x = e
	y = i
	z = V
	A = E
	B = F
	goto a
J:
	dg = m.Env.PyUnicode_Format(m, F, E)
	a = m.M
	u = dg
	goto aG
}
func Fn12082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, aF, b8, O, aG, ae, aH, af, aI, b9, ca, ag, aJ, ah, aK int32
	var P, cb, cc, cd, ce, cf, aL, ai, aj, aM, cg, aN, aO, ak, A, B int32
	var ch, ci, cj, ck, aP, j, k, al, C, cl, am, p, cm, aQ, an, aR int32
	var ao, aS, cn, Q, q, r, co, aT, cp, aU, cq, cr, n, R, S, cs int32
	var aV, ct, aW, cu, cv, s, c, aX, aY, aZ, a0, cw, cx, cy, cz, a1 int32
	var a2, a3, t, a4, a5, cA, a6, cB, a7, cC, cD, o, T, ap, cE, a8 int32
	var cF, a9, cG, cH, u, d, ba, bb, bc, bd, cI, cJ, cK, cL, be, bf int32
	var bg, v, bh, cM, bi, cN, bj, cO, cP, e, U, F, cQ, cR, bk, bl int32
	var bm, cS, V, aq, bn, f, cT, bo, cU, bp, cV, cW, g, cX, cY, ar int32
	var bq, br, as, cZ, at, i, bs, c0, c1, c2, c3, c4, W, au, bt, bu int32
	var bv, bw, G, c5, bx, av, aw, ax, c6, c7, ay, by, c8, c9, az, da int32
	var db, D, bz, dc, w, bA, bB, bC, bD, bE, H, bF, bG, X, h, bH int32
	var Y, bI, bJ, bK, bL, bM, bN, bO, bP, x, y, z, I, J, K, E int32
	var dd, de, df, aA, aB, bQ, aC, bR, bS, aD, bT, bU, aE, bV, bW, bX int32
	var l, Z, bY, bZ, aa, b0, b1, L, ab, dg, dh, di, ac, b2, b3, ad int32
	var b4, b5, b6, N int32
	var dj int64
	_, _ = cd, di
	b7 = m.G0
	b = b7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	dj = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	aG = l1 + l2<<2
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
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29040
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+106044, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	b6 = m.G1
	Fn11761(m, b6+91150, 720, b6+1278)
	a = m.M
	N = 0
g:
	m.G0 = b + 96
	return N
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 29040
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ab+106044, b+32)
	a = m.M
	goto e
P:
	L = A + 2
	goto c
Q:
	L = A + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(C)+92))
	am = cl
R:
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if p == 0 {
		goto S
	}
	cm = m.G5
	if p != cm {
		goto T
	}
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aQ != 0 {
		am = aQ
		goto R
	}
	an = 0
	Q = an
	q = an
	r = an
U:
	co = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[151])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aU == 0 {
		goto V
	}
	cq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	n = cq
W:
	R = 722
	S = 0
	if n == S {
		bO = S
		bP = R
		goto s
	}
	cs = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[151])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aW == 0 {
		goto X
	}
	cu = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	s = cu
Y:
	if s == 0 {
		x = n
		y = S
		z = R
		goto b
	}
	c = Fn12049(m, n, s)
	a = m.M
	if c == 0 {
		I = s
		J = n
		K = S
		E = R
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	cw = m.G26
	if c == cw {
		goto v
	}
	cx = m.G14
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto Z
	}
v:
	cz = m.G26
	a3 = base.B2i32(c == cz)
aa:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 == 0 {
		goto ab
	}
	if 1073741823 < t {
		goto w
	}
	a4 = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	cA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[152])))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a7 == a5 {
		goto ac
	}
	cC = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, k, a6)
	a = m.M
	o = cC
ad:
	T = 723
	ap = 0
	if o != 0 {
		goto ae
	}
	x = ap
	y = 0
	z = T
b:
	I = 0
	J = x
	K = y
	E = z
i:
	Fn11720(m, J)
	a = m.M
	Fn11720(m, I)
	a = m.M
	Fn11720(m, K)
	a = m.M
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn11961(m, C, de)
	a = m.M
	if df == 0 {
		goto af
	}
	aA = m.G1
	Fn11761(m, aA+91150, E, aA+1278)
	a = m.M
	Fn11960(m, C, b+64, b+92, b+88)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[153])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	Fn11955(m, C, q, Q, r)
	a = m.M
	l = aB
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		N = l
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		N = l
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		N = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	N = l
	goto g
A:
	aL = (2 - l2) & 3
	if aL == 0 {
		ak = l2
		goto ah
	}
	ai = l2
	aj = b + 80 + l2<<2
	aM = aL
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cg == 0 {
		L = ai
		goto c
	}
	aN = ai + 1
	aO = aM + -1
	if aO != 0 {
		ai = aN
		aj = aj + 4
		aM = aO
		goto ai
	}
	ak = aN
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = ak
	B = b + 80 + ak<<2
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		L = A
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ci != 0 {
		goto ak
	}
	L = A + 1
	goto c
M:
	ce = m.G1
	cf = Fn11947(m, l3, aG, b+64, b+80, l2, O, ce+91308)
	a = m.M
	if cf < 0 {
		goto e
	}
	goto A
q:
	if l2 != 2 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto h
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	b9 = m.G1
	ca = Fn11947(m, l3, aG, b+64, b+80, l2, O, b9+91308)
	a = m.M
	if ca < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	goto r
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cj == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ck == 0 {
		goto Q
	}
	aP = A + 4
	if aP != 2 {
		A = aP
		B = B + 16
		goto aj
	}
	goto h
T:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
ap:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
aq:
	cn = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	Q = p
	q = ao
	r = cn
	goto U
V:
	cr = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	n = cr
	goto W
s:
	x = 0
	y = bO
	z = bP
	goto b
X:
	cv = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	s = cv
	goto Y
Z:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto aa
	}
	x = a1
	y = c
	z = R
	goto b
a:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Q
	if Y == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		l = h
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		l = h
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto d
o:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = X
	goto a
ae:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[152])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto ar
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	u = cG
as:
	if u == 0 {
		x = ap
		y = o
		z = T
		goto b
	}
	d = Fn12049(m, o, u)
	a = m.M
	if d == 0 {
		I = u
		J = ap
		K = o
		E = T
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cI = m.G26
	if d == cI {
		goto D
	}
	cJ = m.G14
	if d == cJ {
		goto D
	}
	cK = m.G5
	if d != cK {
		goto at
	}
D:
	cL = m.G26
	bg = base.B2i32(d == cL)
au:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg == 0 {
		goto av
	}
	if 1073741823 < v {
		goto E
	}
	bh = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cM = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[154])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bj == 0 {
		goto aw
	}
	cO = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, k, bi)
	a = m.M
	e = cO
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	U = 724
	F = 0
	if e == F {
		bO = F
		bP = U
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = m.G27
	if cQ != cR {
		goto ay
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto az
	}
	f = e
p:
	cT = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[154])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bp == 0 {
		goto aA
	}
	cV = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, j, bo)
	a = m.M
	g = cV
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aC
	}
	I = f
	J = 0
	K = F
	E = U
	goto i
ab:
	if 1073741823 < t {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t == 0 {
		X = c
		goto o
	}
	h = c
	goto a
ac:
	cD = m.Env.PyObject_GetAttr(m, k, a6)
	a = m.M
	o = cD
	goto ad
ar:
	cH = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	u = cH
	goto as
at:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if be <= bf {
		bg = bf
		goto au
	}
	x = d
	y = be
	z = T
	goto b
F:
	if 1073741823 < aq {
		f = V
		goto p
	}
	bn = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		f = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = V
	goto p
ay:
	bm = m.Env.PyNumber_Long(m, e)
	a = m.M
	if bm == 0 {
		x = e
		y = F
		z = U
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bm
	aq = cS
	goto F
az:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	V = e
	aq = bl
	goto F
av:
	if 1073741823 < v {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		X = d
		goto o
	}
	h = d
	goto a
aw:
	cP = m.Env.PyObject_GetAttr(m, k, bi)
	a = m.M
	e = cP
	goto ax
aA:
	cW = m.Env.PyObject_GetAttr(m, j, bo)
	a = m.M
	g = cW
	goto aB
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = m.G27
	if cX != cY {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		br = ar
		goto aE
	}
	bq = ar + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = bq
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	at = br
	i = g
aF:
	if 1073741823 < at {
		goto G
	}
	bs = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	c0 = m.G5
	if f != c0 {
		goto aG
	}
	c1 = m.G5
	c2 = m.G26
	if i == c1 {
		w = c2
		goto j
	}
aH:
	dc = m.G14
	w = dc
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aI:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		h = H
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		h = H
		goto a
	}
	X = H
	goto o
aD:
	as = m.Env.PyNumber_Long(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as == 0 {
		I = f
		J = g
		K = F
		E = U
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	at = cZ
	i = as
	goto aF
aG:
	c3 = m.G5
	if i == c3 {
		goto aH
	}
	c4 = m.G26
	if f == i {
		w = c4
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if W != au {
		goto aJ
	}
	G = int32(uint32(W) >> 3)
aK:
	c5 = m.G26
	if G == 0 {
		D = c5
		goto J
	}
	if G == 1 {
		goto aL
	}
	bx = G<<2 + 8
	av = G
	aw = f + bx
	ax = i + bx
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = c6 - c7
	if uint32(av) < 2 {
		az = ay
		goto K
	}
	by = -4
	if ay == 0 {
		av = av + -1
		aw = aw + by
		ax = ax + by
		goto aM
	}
	az = ay
K:
	da = m.G26
	if az == 0 {
		D = da
		goto J
	}
L:
	db = m.G14
	D = db
J:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		w = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	w = D
	goto j
aJ:
	bt = 3
	bu = W & bt
	if bu != au&bt {
		goto L
	}
	bv = 3
	bw = int32(uint32(W) >> (uint(bv) % 32))
	if base.B2i32(bw-int32(uint32(au)>>(uint(bv)%32)) != 0)&base.B2i32(bu != 1) != 0 {
		goto L
	}
	G = bw
	goto aK
aL:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = c8 - c9
	goto K
af:
	Fn11955(m, C, q, Q, r)
	a = m.M
	bX = m.G1
	Fn11761(m, bX+91150, E, bX+1278)
	a = m.M
	l = 0
	goto d
}
func Fn12096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aD, cl, N, aE, ab, aF, ac, aG, cm, cn, ad, aH, ae, aI int32
	var O, co, cp, cq, cr, cs, aJ, af, ag, aK, ct, aL, aM, ah, w, x int32
	var cu, cv, cw, cx, aN, cy, aO, d, c, cz, aP, cA, cB, h, ai, aQ int32
	var aR, cC, aS, cD, aT, cE, cF, o, P, aU, aV, aW, aX, aY, aZ, a0 int32
	var cG, aj, C, Q, cH, cI, cJ, a1, g, cK, R, cL, cM, cN, a2, i int32
	var a3, cO, cP, a4, D, cQ, cR, a5, a6, a7, a8, a9, E, ba, bb, bc int32
	var bd, be, cS, cT, F, bf, bg, y, bh, bi, cU, bj, cV, bk, cW, cX int32
	var j, ak, al, cY, bl, cZ, bm, c0, c1, p, bn, bo, bp, bq, br, bs int32
	var c2, am, bt, c3, c4, c5, bu, c6, bv, c7, c8, k, an, ao, c9, bw int32
	var da, bx, db, dc, q, by, bz, bA, bB, bC, bD, dd, ap, bE, de, df int32
	var dg, bF, dh, bG, di, dj, l, aq, ar, dk, bH, dl, bI, dm, dn, r int32
	var bJ, bK, bL, bM, bN, bO, do, as, bP, dp, dq, dr, bQ, ds, bR, dt int32
	var du, n, at, au, dv, bS, dw, bT, dx, dy, s, bU, bV, bW, bX, bY int32
	var bZ, dz, av, b0, dA, dB, dC, aw, b1, dD, dE, b2, b3, b4, b5, b6 int32
	var G, H, I, J, b7, t, u, z, A, B, b8, S, T, U, V, W int32
	var ax, ay, az, aA, aB, aC, b9, ca, e, f, cb, cc, v, X, cd, ce int32
	var K, Y, dF, dG, dH, Z, cf, cg, aa, ch, ci, cj, L int32
	var dI int64
	_, _ = cq, dH
	ck = m.G0
	b = ck - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	dI = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto m
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto n
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 22273
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29040
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, O+106044, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cj = m.G1
	Fn11761(m, cj+22250, 863, cj+1278)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 22273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 29040
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, Y+106044, b+32)
	a = m.M
	goto e
J:
	K = w + 2
	goto c
K:
	K = w + 3
	goto c
h:
	cy = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[151])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aP == 0 {
		goto L
	}
	cA = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	h = cA
M:
	ai = 896
	aQ = 0
	if h != 0 {
		goto N
	}
	aR = 0
	z = aR
	A = ai
	B = aR
d:
	b8 = 0
	S = b8
	T = b8
	U = z
	V = A
	W = B
k:
	ax = S
	ay = 0
	az = T
	aA = U
	aB = V
	aC = W
o:
	Fn11720(m, ay)
	a = m.M
	Fn11720(m, az)
	a = m.M
	Fn11720(m, ax)
	a = m.M
	Fn11720(m, aC)
	a = m.M
	Fn11720(m, aA)
	a = m.M
	b9 = m.G1
	Fn11761(m, b9+22250, aB, b9+1278)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ca == 0 {
		v = aQ
		goto l
	}
	e = ca
	f = aQ
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		v = f
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		v = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = f
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		L = v
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		L = v
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		L = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = v
	goto g
p:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		ah = l2
		goto O
	}
	af = l2
	ag = b + 64 + l2<<2
	aK = aJ
P:
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ct == 0 {
		K = af
		goto c
	}
	aL = af + 1
	aM = aK + -1
	if aM != 0 {
		af = aL
		ag = ag + 4
		aK = aM
		goto P
	}
	ah = aL
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	w = ah
	x = b + 64 + ah<<2
Q:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if cu == 0 {
		K = w
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cv != 0 {
		goto R
	}
	K = w + 1
	goto c
G:
	cr = m.G1
	cs = Fn11947(m, l3, aE, b+80, b+64, l2, N, cr+22273)
	a = m.M
	if cs < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto h
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	cm = m.G1
	cn = Fn11947(m, l3, aE, b+80, b+64, l2, N, cm+22273)
	a = m.M
	if cn < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	goto n
R:
	cw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cw == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cx == 0 {
		goto K
	}
	aN = w + 4
	if aN != 2 {
		w = aN
		x = x + 16
		goto Q
	}
	goto h
L:
	cB = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	h = cB
	goto M
N:
	cC = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[151])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aT == 0 {
		goto W
	}
	cE = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	o = cE
X:
	if o != 0 {
		goto Y
	}
	P = 0
	ax = P
	ay = h
	az = P
	aA = P
	aB = ai
	aC = P
	goto o
W:
	cF = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	o = cF
	goto X
Y:
	aU = 0
	aV = Fn11968(m, h, o)
	a = m.M
	if !(aU <= aV) {
		aW = 0
		ax = aW
		ay = h
		az = o
		aA = aU
		aB = ai
		aC = aW
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if aV == 0 {
		goto Z
	}
	cG = m.G1
	aj = 898
	C = 0
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q == C {
		t = C
		u = aj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[155])))
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cJ = m.G33
	if cI == cJ {
		g = Q
		goto aa
	}
	a1 = Fn11948(m, Q, cH)
	a = m.M
	if a1 == 0 {
		t = C
		u = aj
		goto b
	}
	g = a1
aa:
	cK = m.G1
	R = m.Env.PyObject_Str(m, d)
	a = m.M
	if R == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[155])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cN = m.G33
	if cM == cN {
		i = R
		goto ab
	}
	a2 = Fn11948(m, R, cL)
	a = m.M
	if a2 == 0 {
		goto s
	}
	i = a2
ab:
	a3 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	D = 897
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = 25
	a7 = 31
	a8 = 2
	a9 = 7
	E = Fn11991(m, b+80, 4, cQ+cR+30, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
	a = m.M
	if E != 0 {
		goto ac
	}
	S = g
	T = 0
	U = C
	V = D
	W = i
	goto k
b:
	z = t
	A = u
	B = 0
	goto d
s:
	b7 = 0
	S = g
	T = b7
	U = C
	V = aj
	W = b7
	goto k
Z:
	cU = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[152])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bk == 0 {
		goto ad
	}
	cW = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	j = cW
ae:
	ak = 900
	al = 0
	if j == al {
		t = al
		u = ak
		goto b
	}
	cY = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[152])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bm == 0 {
		goto af
	}
	c0 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	p = c0
ag:
	if p == 0 {
		b4 = j
		b5 = al
		b6 = ak
		goto t
	}
	bn = 0
	bo = Fn11979(m, j, p)
	a = m.M
	if bn <= bo {
		goto ah
	}
	G = j
	H = p
	I = ak
	J = bn
i:
	S = 0
	T = G
	U = H
	V = I
	W = J
	goto k
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	F = Fn11754(m, cT, b+76, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if F == 0 {
		t = be
		u = D
		goto b
	}
	y = 0
	Fn11795(m, F, y, y, y)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		t = y
		u = D
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		t = y
		u = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = y
	A = D
	B = 0
	goto d
ad:
	cX = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	j = cX
	goto ae
af:
	c1 = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	p = c1
	goto ag
t:
	G = b4
	H = b5
	I = b6
	J = 0
	goto i
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if bo == 0 {
		goto ai
	}
	c2 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[158])))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		e = c
		f = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[158])))
	e = c
	f = c4
	goto a
ai:
	c5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[152])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bv == 0 {
		goto aj
	}
	c7 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	k = c7
ak:
	an = 902
	ao = 0
	if k == ao {
		b2 = an
		b3 = ao
		goto z
	}
	c9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[152])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bx == 0 {
		goto al
	}
	db = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	q = db
am:
	if q == 0 {
		z = k
		A = an
		B = ao
		goto d
	}
	by = 0
	bz = Fn11992(m, k, q)
	a = m.M
	if bz < by {
		G = q
		H = k
		I = an
		J = by
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if bz == 0 {
		goto an
	}
	dd = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[144])))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		e = c
		f = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[144])))
	e = c
	f = df
	goto a
aj:
	c8 = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	k = c8
	goto ak
z:
	z = 0
	A = b2
	B = b3
	goto d
al:
	dc = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	q = dc
	goto am
an:
	dg = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[154])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bG == 0 {
		goto ao
	}
	di = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	l = di
ap:
	aq = 905
	ar = 0
	if l == ar {
		t = ar
		u = aq
		goto b
	}
	dk = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[154])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bI == 0 {
		goto aq
	}
	dm = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	r = dm
ar:
	if r == 0 {
		b4 = l
		b5 = ar
		b6 = aq
		goto t
	}
	bJ = 0
	bK = Fn11979(m, l, r)
	a = m.M
	if bJ <= bK {
		goto as
	}
	G = l
	H = r
	I = aq
	J = bJ
	goto i
ao:
	dj = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	l = dj
	goto ap
aq:
	dn = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	r = dn
	goto ar
as:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if bK == 0 {
		goto at
	}
	do = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[158])))
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bP {
		e = c
		f = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bP + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[158])))
	e = c
	f = dq
	goto a
at:
	dr = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[154])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bR == 0 {
		goto au
	}
	dt = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	n = dt
av:
	at = 907
	au = 0
	if n == au {
		b2 = at
		b3 = au
		goto z
	}
	dv = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[154])))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bT == 0 {
		goto aw
	}
	dx = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	s = dx
ax:
	if s == 0 {
		z = n
		A = at
		B = au
		goto d
	}
	bU = 0
	bV = Fn11992(m, n, s)
	a = m.M
	if bV < bU {
		G = s
		H = n
		I = at
		J = bU
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bV == 0 {
		goto ay
	}
	dz = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[144])))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		e = c
		f = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 + 1
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[144])))
	e = c
	f = dB
	goto a
au:
	du = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	n = du
	goto av
aw:
	dy = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	s = dy
	goto ax
ay:
	dC = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[159])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b1 {
		e = c
		f = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1 + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[159])))
	e = c
	f = dE
	goto a
}
