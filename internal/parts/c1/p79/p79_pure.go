//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p78"
	"unsafe"
)

func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cx = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 5508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 95378
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, L+94797, b)
	a = m.M
c:
	aq = m.G1
	Fn814(m, aq+5485, 84, aq+3294)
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
	Fn814(m, bC+5485, e, bC+3294)
	a = m.M
	f = 0
	goto b
f:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	V = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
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
	ca = m.G21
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
	c = Fn811(m, C, aH, aI)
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
	bR = m.G15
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
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[1])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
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
	bI = Fn915(m, l3, l1+l2<<2, b+64, b+60, l2, S, bH+5508)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 5508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 95378
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, J+94797, b+32)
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
	ap = Fn817(m, U)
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
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, at, bX)
	a = m.M
	if bY == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	au = Fn817(m, V)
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
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, ax, b2)
	a = m.M
	if b3 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ay = Fn817(m, W)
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
	b6 = m.G15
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
	aC = Fn817(m, X)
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
	cb = m.G12
	if c == cb {
		goto B
	}
	cc = m.G11
	if c == cc {
		goto B
	}
	cd = m.G5
	if c != cd {
		goto ag
	}
B:
	ce = m.G12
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
	cf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6])))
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
	cl = m.G21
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
	d = Fn811(m, E, a0, a1)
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
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aU, ci)
	a = m.M
	if cj != 0 {
		goto an
	}
	e = 87
	goto a
G:
	aV = Fn817(m, aa)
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
	cm = m.G12
	if d == cm {
		goto I
	}
	cn = m.G11
	if d == cn {
		goto I
	}
	co = m.G5
	if d != co {
		goto aq
	}
I:
	cp = m.G12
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
	cq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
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
	cw = m.G21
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
	k = Fn811(m, G, bh, bi)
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
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, bb, ct)
	a = m.M
	if cu != 0 {
		goto ax
	}
	e = 88
	goto a
M:
	bc = Fn817(m, ad)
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
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bU, b, e, U, V, al, W, am, bV, bW, an, bX, p, ao, q int32
	var ap, bY, aq, bZ, ar, r, as, b0, at, b1, au, s, av, b2, aw, b3 int32
	var ax, t, ay, b4, az, b5, aA, u, aB, b6, aC, b7, aD, v, aE, b8 int32
	var aF, b9, aG, w, ca, X, cb, Y, aH, Z, aI, aJ, cc, x, aK, aa int32
	var aL, cd, aM, ce, aN, ab, aO, cf, aP, cg, aQ, ac, aR, ch, aS, ci int32
	var aT, ad, aU, cj, aV, ck, aW, ae, aX, cl, aY, cm, aZ, af, a0, cn int32
	var a1, co, a2, y, cp, cq, cr, f, g, h, i, j, k, l, cs, a3 int32
	var ct, ag, cu, a4, cv, cw, c, ah, a5, ai, cx, d, a6, cy, cz, a7 int32
	var a8, a9, ba, bb, bc, bd, aj, be, bf, bg, bh, n, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, F, bu int32
	var bv, G, bw, bx, H, by, bz, bA, I, cA, cB, cC, J, bB, bC, K int32
	var bD, bE, L, bF, bG, N, bH, bI, O, bJ, bK, P, bL, bM, Q, bN int32
	var bO, R, bP, bQ, S, bR, bS, bT, o int32
	var T, cD, cE, cF, cG, cH int64
	_, _ = cr, cC
	ak = 0
	bU = m.G0
	b = bU - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	e = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == ak {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 51406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, y+94797, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if N == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if S == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	bT = m.G1
	Fn969(m, bT+51376, 193, bT+4316)
	a = m.M
	o = 0
d:
	m.G0 = b + 160
	return o
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 51406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24961
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+94797, b+32)
	a = m.M
	goto e
b:
	cs = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[14])))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a4 == 0 {
		goto E
	}
	cv = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, ag, a3)
	a = m.M
	c = cv
F:
	if c == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		ai = ah
		goto G
	}
	a5 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ai = a5
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cx = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[15])))
	if d == 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
I:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[16])))
	a7 = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), d)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if a7 == 0 {
		goto a
	}
	n = a7
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if E == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if F == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto t
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if G == 0 {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	H = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if H == 0 {
		o = n
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		o = n
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = n
	goto d
v:
	if l2 != 2 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ != 0 {
		aa = aJ
		goto M
	}
	cc = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[13])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	aa = x
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aL != 0 {
		ab = aL
		goto O
	}
	cd = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aM {
		goto P
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM + 1
P:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	ab = aN
O:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO != 0 {
		ac = aO
		goto Q
	}
	cf = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aP {
		goto R
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aP + 1
R:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	ac = aQ
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aR != 0 {
		ad = aR
		goto S
	}
	ch = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aS {
		goto T
	}
	ci = m.G12
	*(*int32)(unsafe.Add(a, uint32(ci))) = aS + 1
T:
	aT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	ad = aT
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU != 0 {
		ae = aU
		goto U
	}
	cj = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aV {
		goto V
	}
	ck = m.G11
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV + 1
V:
	aW = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	ae = aW
U:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX != 0 {
		af = aX
		goto W
	}
	cl = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aY {
		goto X
	}
	cm = m.G11
	*(*int32)(unsafe.Add(a, uint32(cm))) = aY + 1
X:
	aZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	af = aZ
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a0 != 0 {
		f = ab
		g = aa
		h = ac
		i = ad
		j = ae
		k = af
		l = a0
		goto b
	}
	cn = m.G11
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a1 {
		goto Y
	}
	co = m.G11
	*(*int32)(unsafe.Add(a, uint32(co))) = a1 + 1
Y:
	a2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	f = ab
	g = aa
	h = ac
	i = ad
	j = ae
	k = af
	l = a2
	goto b
w:
	bV = m.G1
	bW = Fn1066(m, l3, l1+l2<<2, b+64, b+112, l2, U, bV+51406)
	a = m.M
	if bW < 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an != 0 {
		q = an
		goto Z
	}
	bX = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[13])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	q = p
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap != 0 {
		r = ap
		goto ab
	}
	bY = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aq {
		goto ac
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	r = ar
ab:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 0 {
		s = as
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	s = au
ad:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		t = av
		goto af
	}
	b2 = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aw {
		goto ag
	}
	b3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b3))) = aw + 1
ag:
	ax = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	t = ax
af:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		u = ay
		goto ah
	}
	b4 = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < az {
		goto ai
	}
	b5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b5))) = az + 1
ai:
	aA = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	u = aA
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB != 0 {
		v = aB
		goto aj
	}
	b6 = m.G11
	aC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aC {
		goto ak
	}
	b7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC + 1
ak:
	aD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	v = aD
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE != 0 {
		w = aE
		goto al
	}
	b8 = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aF {
		goto am
	}
	b9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b9))) = aF + 1
am:
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aG
	w = aG
al:
	if 1 < uint32(l2) {
		f = r
		g = q
		h = s
		i = t
		j = u
		k = v
		l = w
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if ca == 0 {
		bA = l2
		goto y
	}
	X = l2 + 1
	if X == 2 {
		f = r
		g = q
		h = s
		i = t
		j = u
		k = v
		l = w
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+112+X<<2)))
	if cb == 0 {
		bA = X
		goto y
	}
	f = r
	g = q
	h = s
	i = t
	j = u
	k = v
	l = w
	goto b
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	goto w
C:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	goto x
E:
	cw = m.Env.PyObject_GetAttr(m, ag, a3)
	a = m.M
	c = cw
	goto F
a:
	bh = m.G1
	Fn969(m, bh+51376, 207, bh+4316)
	a = m.M
	n = 0
	goto J
H:
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		bf = aj
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto a
	}
	bf = be
ap:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, ao, bR, aa, ap, bS, bT, c, aq, ar, as, bU, bV, bW, bX int32
	var bY, at, au, ab, bZ, b0, b1, b2, av, b3, ac, b4, x, aw, ax, b5 int32
	var b6, b7, ay, j, b8, az, b9, aA, ca, cb, e, y, ad, aB, aC, aD int32
	var cc, ae, cd, z, aE, aF, ce, cf, cg, aG, f, ch, ci, af, ag, aH int32
	var aI, aJ, aK, k, aL, g, aM, ah, cj, ck, n, aN, I, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, cl, aY, cm, aZ, cn, co, d, cp, cq int32
	var cr, cs, a0, a1, a2, a3, ct, J, cu, a4, cv, cw, ai, cx, a5, cy int32
	var cz, o, a6, cA, aj, cB, A, a7, a8, cC, cD, cE, a9, h, cF, ba int32
	var cG, bb, cH, cI, p, cJ, cK, ak, al, bc, bd, be, bf, w, bg, q int32
	var bh, cL, r, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, am, bt int32
	var bu, K, bv, L, bw, bx, s, l, t, u, v, by, bz, N, cM, cN int32
	var cO, bA, O, P, Q, R, bB, bC, B, C, D, S, T, U, bD, bE int32
	var V, E, bF, an, F, G, bG, bH, W, bI, i, X, bJ, bK, Y, bL int32
	var bM, Z, bN, bO, bP, H int32
	var cP int64
	_, _, _ = bY, b2, cO
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cP = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	ap = 0
	bS = m.G1
	bT = Fn2959(m, l3, l1+l2<<2, b+64, b+56, ap, aa, bS+63243)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bT < ap {
		goto K
	}
	if c != 0 {
		goto L
	}
	ar = b + 64
M:
	as = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 63243
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, as+84514, b+48)
	a = m.M
K:
	if c == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	bP = m.G1
	Fn2863(m, bP+63221, 258, bP+2139)
	a = m.M
	H = 0
d:
	m.G0 = b + 80
	return H
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		H = i
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		H = i
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		H = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	H = i
	goto d
e:
	bI = m.G1
	Fn2863(m, bI+63221, W, bI+2139)
	a = m.M
	i = 0
	goto a
q:
	W = 261
	goto e
j:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		i = F
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		i = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	goto a
f:
	bF = m.G1
	Fn2863(m, bF+63221, V, bF+2139)
	a = m.M
	an = 0
	if E == an {
		i = an
		goto a
	}
	F = an
	G = E
	goto j
r:
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		V = T
		E = U
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		V = T
		E = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	V = T
	E = U
	goto f
g:
	if B == 0 {
		V = C
		E = D
		goto f
	}
	S = B
	T = C
	U = D
	goto r
s:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		B = O
		C = Q
		D = R
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		B = O
		C = Q
		D = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = O
	C = Q
	D = R
	goto g
t:
	bA = 0
	O = bA
	P = e
	Q = 264
	R = bA
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N + 63243
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 24961
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+94797, b+16)
	a = m.M
	goto b
N:
	av = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[20])))
	ac = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[21])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ac, b4)
	a = m.M
	if x == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		j = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	j = x
u:
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[22])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aA == 0 {
		goto P
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	e = ca
Q:
	y = 261
	if e != 0 {
		goto R
	}
	ad = 0
	s = ad
	l = j
	t = ad
	u = y
	v = ad
c:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if t == 0 {
		B = s
		C = u
		D = v
		goto g
	}
	O = s
	P = t
	Q = u
	R = v
	goto s
o:
	if l2 != 0 {
		goto p
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 63243
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, ab+84514, b)
	a = m.M
	goto b
L:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq != 0 {
		goto N
	}
	ar = b + 64 | 4
	goto M
O:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto S
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, ax, b6)
	a = m.M
	if b7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ay = Fn2866(m, ac)
	a = m.M
	if ay == 0 {
		goto q
	}
	j = ay
	goto u
P:
	cb = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	e = cb
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ae, cd)
	a = m.M
	if z == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		f = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	f = z
x:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G21
	if ch == ci {
		goto U
	}
	k = e
	aL = b + 64 | 4
	g = 0
	aM = -2147483648
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ah = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	n = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	if n == 0 {
		goto W
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
X:
	I = m.Env.PyObject_Vectorcall(m, k, aL, aM, n)
	a = m.M
	if g == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if I != 0 {
		goto Y
	}
	K = 261
l:
	bv = m.G1
	Fn2863(m, bv+63221, K, bv+2139)
	a = m.M
	i = 0
	goto a
T:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto Z
	}
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aF, cf)
	a = m.M
	if cg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aG = Fn2866(m, ae)
	a = m.M
	if aG == 0 {
		goto t
	}
	f = aG
	goto x
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
ab:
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
	k = af
	aL = b + 64
	g = ag
	aM = 1
	goto V
ac:
	s = w
	l = p
	t = q
	u = 270
	v = o
	goto c
W:
	L = 0
	if g != 0 {
		goto ad
	}
	s = 0
	l = f
	t = k
	u = y
	v = L
	goto c
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	cl = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[27])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aZ == 0 {
		goto ae
	}
	cn = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	d = cn
af:
	if d != 0 {
		goto ag
	}
	W = 267
	goto e
ae:
	co = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	d = co
	goto af
ag:
	cp = m.G12
	if d == cp {
		goto D
	}
	cq = m.G11
	if d == cq {
		goto D
	}
	cr = m.G5
	if d != cr {
		goto ah
	}
D:
	cs = m.G12
	a1 = base.B2i32(d == cs)
ai:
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
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a1 == 0 {
		goto aj
	}
	cu = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[27])))
	if J == 0 {
		goto ak
	}
	cv = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	ai = cv
al:
	if ai != 0 {
		i = ai
		goto a
	}
	W = 268
	goto e
am:
	am = 267
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		K = am
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		K = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = am
	goto l
ah:
	a0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a0 < 0 {
		goto am
	}
	a1 = a0
	goto ai
aj:
	cx = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[28])))
	if J == 0 {
		goto an
	}
	cy = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	o = cy
ao:
	if o != 0 {
		goto ap
	}
	W = 269
	goto e
ak:
	cw = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	ai = cw
	goto al
an:
	cz = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	o = cz
	goto ao
ap:
	a6 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[29])))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, aj, cB)
	a = m.M
	if A == 0 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		h = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 + 1
	h = A
F:
	cF = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[30])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bb == 0 {
		goto ar
	}
	cH = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	p = cH
as:
	if p != 0 {
		goto at
	}
	S = h
	T = 270
	U = o
	goto r
m:
	bs = m.G1
	Fn2863(m, bs+63221, 270, bs+2139)
	a = m.M
	F = 0
	G = o
	goto j
aq:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto au
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a8, cD)
	a = m.M
	if cE == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a9 = Fn2866(m, aj)
	a = m.M
	if a9 == 0 {
		goto m
	}
	h = a9
	goto F
ar:
	cI = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	p = cI
	goto as
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G21
	if cJ == cK {
		goto av
	}
	w = h
	bg = b + 64 | 4
	q = 0
	bh = -2147483648
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[31])))
	if r == 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bi + 1
ax:
	bj = m.Env.PyObject_Vectorcall(m, w, bg, bh, r)
	a = m.M
	if q == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bj != 0 {
		F = bj
		G = o
		goto j
	}
	goto m
av:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd + 1
az:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	w = ak
	bg = b + 64
	q = al
	bh = 1
	goto aw
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(bw <= 1073741823) {
		s = 0
		l = f
		t = k
		u = y
		v = L
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		s = 0
		l = f
		t = k
		u = y
		v = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = 0
	l = f
	t = k
	u = y
	v = L
	goto c
}
func Fn3451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 95378
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, x+94797, b)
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
	Fn3473(m, aE+74372, 142, aE+2666)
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
	Fn3473(m, bv+74372, d, bv+2666)
	a = m.M
	p = 0
	goto j
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G21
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
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[38])))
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
	b8 = m.G15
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
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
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
	b1 = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < as {
		goto T
	}
	b2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b2))) = as + 1
T:
	at = m.G12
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
	bJ = Fn3578(m, l3, l1+l2<<2, b+64, b+96, l2, N, bI+74495)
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
	bQ = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < al {
		goto ab
	}
	bR = m.G12
	*(*int32)(unsafe.Add(a, uint32(bR))) = al + 1
ab:
	am = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, t+94797, b+32)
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
	aG = Fn3476(m, W)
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
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[41])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[42])))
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
	ci = m.G12
	if e == ci {
		goto E
	}
	cj = m.G11
	if e == cj {
		goto E
	}
	ck = m.G5
	if e != ck {
		goto an
	}
E:
	cl = m.G12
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[43])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[45])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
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
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 95378
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+94797, b)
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
	Fn3473(m, aF+71670, 256, aF+2666)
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
	Fn3473(m, bu+71670, f, bu+2666)
	a = m.M
	o = 0
	goto j
o:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cb = m.G21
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
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[50])))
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
	b7 = m.G15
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
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[51])))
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
	b0 = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto V
	}
	b1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
V:
	au = m.G12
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
	bI = Fn3578(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bH+74495)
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
	bP = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < am {
		goto ad
	}
	bQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am + 1
ad:
	an = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 95378
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, w+94797, b+32)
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
	aH = Fn3476(m, Y)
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
	bd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[41])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[50])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[42])))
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
	ci = m.G12
	if d == ci {
		goto E
	}
	cj = m.G11
	if d == cj {
		goto E
	}
	ck = m.G5
	if d != ck {
		goto ao
	}
E:
	cl = m.G12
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[43])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[46])))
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
func Fn3739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ck = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	b2 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto M
	}
	aS = o + 7248
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 4 {
		goto O
	}
	aT = 7
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, o+94797, b)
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
	Fn3629(m, bK+70283, 226, bK+4345)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24961
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, F+94797, b+32)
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
	m.Env.PyErr_SetString(m, b8, b6+45664)
	a = m.M
b:
	bh = m.G1
	Fn3629(m, bh+70283, 320, bh+4345)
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
	bN = Fn3734(m, l3, l1+l2<<2, b+64, b+96, l2, O, bM+74495)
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
	v = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[56])))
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
	z = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[56])))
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
	aS = o + 7675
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
	A = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[57])))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[58])))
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
	h = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[59])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[60])))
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
func Fn6492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	cw = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 64882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+94797, b)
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
	Fn6298(m, bD+64857, 750, bD+1266)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 64882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24961
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, G+94797, b+32)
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
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[63])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[64])))
	if e == aw {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G34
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
	U = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[65])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[65])))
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
	bM = Fn6398(m, l3, ah, b+56, P, b+72, l2, z, bL+64882, P)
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
	bH = Fn6398(m, l3, ah, b+56, L, b+72, l2, z, bG+64882, L)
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
	Fn6298(m, bo+64857, h, bo+1266)
	a = m.M
	t = f
	ae = 0
	af = g
	goto r
N:
	V = 0
	aD = 756
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[64])))
	aE = Fn6436(m, b4, e)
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
	Fn6298(m, aA+64857, 753, aA+1266)
	a = m.M
	D = e
	w = 0
	goto P
M:
	bY = m.G33
	if ax == bY {
		cx = *(*float64)(unsafe.Add(a, uint32(e)+8))
		T = base.F64_eq(cx, float64(0))
		goto q
	}
	ay = 0
	bZ = m.Env.PyObject_RichCompare(m, e, aw, int32(2))
	a = m.M
	az = Fn6417(m, bZ)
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
	aF = Fn6467(m, e, j)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[66])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[67])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[68])))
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
	n = Fn6452(m, l, r, 1)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[68])))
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
	cj = m.G12
	if c == cj {
		goto B
	}
	ck = m.G11
	if c == ck {
		goto B
	}
	cl = m.G5
	if c != cl {
		goto am
	}
B:
	cm = m.G12
	bb = base.B2i32(c == cm)
an:
	if bb != 0 {
		goto ao
	}
	X = 761
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[69])))
	o = Fn6279(m, co)
	a = m.M
	if o == 0 {
		f = c
		g = d
		h = X
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G21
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	v = Fn6282(m, u, bg, bh, 0)
	a = m.M
	Fn6265(m, aa)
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
	Fn6335(m, v, ab, ab, ab)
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
func Fn6532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 7319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 24961
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+94797, b)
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
	Fn6298(m, bU+7292, 1346, bU+1266)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 7319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+94797, b+32)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[72])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[74])))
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
	P = 1349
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
	Fn6298(m, bJ+7292, g, bJ+1266)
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
	b3 = Fn6398(m, l3, aq, b+80, ab, b+64, l2, H, b2+7319, ab)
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
	bY = Fn6398(m, l3, aq, b+80, Y, b+64, l2, H, bX+7319, Y)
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
	g = 1349
	goto a
M:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aa
	}
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aE = Fn6301(m, af)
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
	cj = m.G21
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
	c = Fn6282(m, B, aN, aO, aP)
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
	ck = m.G12
	if c == ck {
		goto v
	}
	cl = m.G11
	if c == cl {
		goto v
	}
	cm = m.G5
	if c != cm {
		goto ad
	}
v:
	cn = m.G12
	aV = base.B2i32(c == cn)
ae:
	if aV == 0 {
		goto af
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[75])))
	d = Fn6279(m, cp)
	a = m.M
	if d != 0 {
		goto ag
	}
	f = c
	g = 1351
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
	g = 1350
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
	w = 1352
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
	aW = 1351
	aj = 0
	J = m.Env.PyObject_Repr(m, aB)
	a = m.M
	if J == aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[76])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G20
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn6400(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[77])))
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
	w = 1352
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
	t = Fn6282(m, k, b+80|4, -2147483648, a0)
	a = m.M
	if t == 0 {
		u = e
		v = a0
		w = 1352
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[76])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G20
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn6400(m, K, cz)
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
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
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
	C = Fn6401(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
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
	cI = m.G21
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
	E = Fn6282(m, D, bl, bk, 0)
	a = m.M
	Fn6265(m, an)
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
	bq = 1351
	if E == 0 {
		f = c
		g = bq
		goto a
	}
	ao = 0
	Fn6335(m, E, ao, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = c
		g = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = 1351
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
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cx = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6964
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	as = p + 7248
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
	au = p + 24961
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, p+94797, b)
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
	Fn6578(m, ax+6944, 394, ax+2443)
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
	Fn6578(m, bw+6944, bv, bw+2443)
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
	Fn6578(m, bp+6944, e, bp+2443)
	a = m.M
	ac = d
	goto j
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G21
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
	f = Fn6570(m, t, aH, aI)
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
	Fn6578(m, aC+6944, 396, aC+2443)
	a = m.M
	j = F
	goto b
V:
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[85])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[86])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[83])))
	k = Fn6562(m, bU, F, F)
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[84])))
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
	bK = Fn6669(m, l3, l1+l2<<2, b+64, b+56, l2, N, bJ+6964)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 6964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+94797, b+32)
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
	as = p + 7675
	goto M
N:
	at = 1
	goto O
P:
	au = p + 95378
	goto Q
W:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	b3 = m.G15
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
	aB = Fn6571(m, T)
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
	b8 = m.G12
	if f == b8 {
		goto A
	}
	b9 = m.G11
	if f == b9 {
		goto A
	}
	ca = m.G5
	if f != ca {
		goto aj
	}
A:
	cb = m.G12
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[91])))
	h = Fn6568(m, cd)
	a = m.M
	if h == 0 {
		d = W
		e = u
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cf = m.G21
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	w = Fn6570(m, v, aW, aX)
	a = m.M
	Fn6552(m, Z)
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
	Fn6609(m, w, a0, a0)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[87])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[93])))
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
	Fn6578(m, bo+6944, 403, bo+2443)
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[94])))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ct = m.G20
	if cs == ct {
		i = I
		goto H
	}
	be = Fn6687(m, I, cr)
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
	cu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = Fn6688(m, b+64, 3, cw+169, bg<<25>>31+int32(uint32(bg)>>2)&7)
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
func Fn7211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7019(m, l0)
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
	Fn7208(m)
	a = m.M
	Fn7008(m, bN+66375, f, bN+4278)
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
	cn = m.G30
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
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[98])))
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
	cu = m.G12
	if e == cu {
		goto u
	}
	cv = m.G11
	if e == cv {
		goto u
	}
	cw = m.G5
	if e != cw {
		goto Q
	}
u:
	cx = m.G12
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
	cy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[100])))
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
	cA = m.G12
	if F == cA {
		goto y
	}
	cB = m.G11
	if F == cB {
		goto y
	}
	cC = m.G5
	if F != cC {
		goto U
	}
y:
	cD = m.G12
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
	cE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[102])))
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
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.Env.PyErr_SetString(m, bT, bR+32934)
	a = m.M
	f = an
	goto a
aa:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == 0 {
		goto ab
	}
	bX = m.G20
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[103])))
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
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[104])))
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[105])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[105])))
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
	ch = m.G30
	if aJ == ch {
		goto al
	}
	ci = m.G31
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
	bZ = m.G20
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
	cG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[107])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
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
	cM = m.G21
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
	bA = Fn7000(m, s, Q, P, bz)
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
	cp = m.G25
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn7031(m, aV, cq)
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
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bt, cJ)
	a = m.M
	if cK == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bu = Fn7015(m, ai)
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
func Fn7282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57900
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	az = l + 7248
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
	aB = l + 24961
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+94797, b)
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
	Fn7008(m, aG+57862, 599, aG+4278)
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
	Fn7008(m, bE+57862, e, bE+4278)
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
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[112])))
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
	co = m.G21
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
	bb = Fn7000(m, s, a8, a9, ba)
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
	Fn7008(m, aV+57862, 600, aV+4278)
	a = m.M
	k = 0
	goto b
n:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G21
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
	c = Fn7000(m, q, aO, aN, aP)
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
	ce = m.G12
	if f == ce {
		goto z
	}
	cf = m.G11
	if f == cf {
		goto z
	}
	cg = m.G5
	if f != cg {
		goto X
	}
z:
	ch = m.G12
	aW = base.B2i32(f == ch)
	goto v
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Z
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aH, ca)
	a = m.M
	if cb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn7015(m, T)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[107])))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[111])))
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
	bO = Fn7196(m, l3, l1+l2<<2, b+80, L, b+96, l2, H, bN+57900, L)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 57900
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 95378
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, v+94797, b+48)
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
	az = l + 7675
	goto M
N:
	aA = 1
	goto O
P:
	aB = l + 95378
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
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[113])))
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
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto au
	}
	e = 601
	goto a
D:
	a0 = Fn7015(m, W)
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
	ct = m.G12
	if d == ct {
		goto G
	}
	cu = m.G11
	if d == cu {
		goto G
	}
	cv = m.G5
	if d != cv {
		goto ax
	}
G:
	cw = m.G12
	bm = base.B2i32(d == cw)
ay:
	if bm == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G34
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
	br = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 51033
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bw+55760, b+32)
	a = m.M
aF:
	e = 603
	goto a
aE:
	cG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[115])))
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
func Fn7442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bx, b, by, O, P, X, bz, Y, bA, r, C, bB, bC, bD, D int32
	var Z, c, aa, E, ab, bE, bF, bG, F, bH, bI, bJ, ac, ad, bK, ae int32
	var bL, af, bM, bN, p, ag, G, ah, d, ai, bO, bP, bQ, aj, bR, bS int32
	var ak, al, am, an, bT, bU, bV, ao, ap, aq, ar, bW, bX, bY, bZ, H int32
	var e, b0, v, b1, as, Q, b2, b3, b4, b5, at, au, i, b6, b7, b8 int32
	var b9, ca, R, av, aw, ax, ay, S, az, cb, T, cc, w, aA, aB, cd int32
	var ce, cf, aC, h, cg, aD, ch, aE, ci, cj, j, I, aF, ck, cl, U int32
	var V, aG, aH, aI, aJ, x, t, aK, aL, cm, cn, aM, aN, aO, aP, aQ int32
	var aR, aS, s, f, aT, y, co, cp, k, aU, aV, aW, cq, aX, cr, aY int32
	var cs, ct, g, J, aZ, cu, a0, cv, a1, cw, cx, a2, cy, cz, cA, cB int32
	var a3, a4, u, a5, a6, K, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, l, n, o, bm, bn, bo, z, L, A, bp, bq int32
	var br, bs, bt, q, N, bu, bv, bw, B int32
	var cC int64
	_, _, _, _, _ = bD, bG, bJ, bQ, bV
	W = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	by = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	if l3 == W {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 44640
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 95378
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, F+94797, b+48)
	a = m.M
c:
	bw = m.G1
	Fn7375(m, bw+44598, 129, bw+1612)
	a = m.M
	B = 0
e:
	m.G0 = b + 128
	return B
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		B = q
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		B = q
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		B = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = q
	goto e
a:
	bt = m.G1
	Fn7375(m, bt+44598, 130, bt+1612)
	a = m.M
	q = 0
	goto d
N:
	bK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[117])))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if af == 0 {
		goto O
	}
	bM = m.T0[af].(func(*base.Module, int32, int32) int32)(m, E, ae)
	a = m.M
	p = bM
P:
	if p == 0 {
		goto a
	}
	ag = m.Env.PySequence_Contains(m, p, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto n
	}
	ah = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	d = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ag != 1 {
		goto R
	}
	if d != 0 {
		goto S
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 51033
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, ai+55760, b+16)
	a = m.M
	goto a
T:
	if r == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if E != 0 {
		goto N
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 51033
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ab+55760, b)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	c = D
	goto h
m:
	bz = m.G1
	Y = 0
	bA = Fn7421(m, l3, l1+l2<<2, b+112, b+108, l2, O, bz+44640, Y)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA < Y {
		goto T
	}
	if l2 != 0 {
		c = r
		goto h
	}
	if r != 0 {
		c = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C + 44640
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C + 95378
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+94797, b+80)
	a = m.M
	goto c
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto m
O:
	bN = m.Env.PyObject_GetAttr(m, E, ae)
	a = m.M
	p = bN
	goto P
o:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if z == 0 {
		q = A
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		q = A
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		q = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto d
q:
	z = bn
	L = bo
	A = 0
	goto o
b:
	bm = m.G1
	Fn7375(m, bm+44598, o, bm+1612)
	a = m.M
	bn = l
	bo = n
	goto q
i:
	l = 0
	n = e
	o = 132
	goto b
f:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bl = m.G1
	Fn7375(m, bl+44598, 133, bl+1612)
	a = m.M
	bn = 0
	bo = f
	goto q
s:
	l = 0
	n = bh
	o = bi
	goto b
t:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bh = be
	bi = bg
	goto s
W:
	bb = 0
	if I <= 1073741823 {
		goto X
	}
	l = bb
	n = e
	o = 132
	goto b
u:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aT + 1
Y:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	k = m.Env.PyObject_VectorcallMethod(m, cp, b+112, int32(-2147483647), y)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aW = 133
	if k == 0 {
		l = y
		n = f
		o = aW
		goto b
	}
	cq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[119])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aY == 0 {
		goto Z
	}
	cs = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	g = cs
aa:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto ab
	}
	if 1073741823 < J {
		goto w
	}
	aZ = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[120])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)+64))
	if a1 == 0 {
		goto ac
	}
	cw = m.G1
	cx = m.Env.Py_EnterRecursiveCall(m, cw+12646)
	a = m.M
	if cx != 0 {
		goto f
	}
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, g, a0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		u = a2
		goto x
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto f
	}
	cz = m.G1
	cA = m.G14
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+45831)
	a = m.M
	goto f
j:
	az = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cb, T, cc)
	a = m.M
	if w == 0 {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		h = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
	h = w
y:
	cg = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[123])))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aE == 0 {
		goto ae
	}
	ci = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, aD)
	a = m.M
	j = ci
af:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto W
	}
	if 1073741823 < I {
		goto z
	}
	aF = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G21
	if ck == cl {
		goto ag
	}
	x = j
	t = 0
	aK = b + 116
	aL = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	aM = Fn7372(m, x, aK, aL)
	a = m.M
	if t == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if aM == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	s = S
	f = aM
	goto u
C:
	if ay != 0 {
		S = c
		goto j
	}
	s = c
	f = e
	goto u
g:
	au = 131
	i = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if i == 0 {
		bh = e
		bi = au
		goto s
	}
	b6 = m.G12
	if i == b6 {
		goto D
	}
	b7 = m.G11
	if i == b7 {
		goto D
	}
	b8 = m.G5
	if i != b8 {
		goto ai
	}
D:
	b9 = m.G12
	R = base.B2i32(i == b9)
aj:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto E
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	ax = 0
	if R < ax {
		l = ax
		n = e
		o = au
		goto b
	}
	ay = R
	goto C
Q:
	if 1073741823 < G {
		goto a
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
F:
	b0 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[125])))
	b1 = m.G5
	if v != b1 {
		goto ak
	}
	as = m.G5
	if c == as {
		S = as
		goto j
	}
	goto g
R:
	if d != 0 {
		goto al
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 51033
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, an+55760, b+32)
	a = m.M
	goto a
S:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, bS, b+112, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto G
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if ak == 0 {
		goto a
	}
	e = ak
	goto F
al:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aq == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto H
	}
	bW = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	H = bW
I:
	if H == 0 {
		goto a
	}
	e = H
	goto F
H:
	if ap == 0 {
		goto an
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bX != 0 {
		bY = Fn7443(m, d, c)
		a = m.M
		H = bY
		goto I
	}
an:
	bZ = Fn7444(m, d, c)
	a = m.M
	H = bZ
	goto I
ak:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G33
	if Q == b2 {
		goto g
	}
	b3 = m.G34
	if Q != b3 {
		goto ao
	}
	if c != v {
		goto g
	}
ap:
	S = c
	goto j
aq:
	b5 = m.Env.PyUnicode_Equal(m, c, v)
	a = m.M
	ay = base.B2i32(b5 != 0)
	goto C
ao:
	b4 = m.G20
	if Q != b4 {
		goto g
	}
	if c != v {
		goto aq
	}
	goto ap
ai:
	ca = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	R = ca
	goto aj
ad:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ar
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aB, ce)
	a = m.M
	if cf == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aC = Fn7377(m, T)
	a = m.M
	if aC == 0 {
		goto i
	}
	h = aC
	goto y
ae:
	cj = m.Env.PyObject_GetAttr(m, h, aD)
	a = m.M
	j = cj
	goto af
ag:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
as:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
at:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto J
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	x = U
	t = V
	aK = b + 112
	aL = 3
	goto ah
Z:
	ct = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	g = ct
	goto aa
ab:
	if 1073741823 < J {
		l = y
		n = f
		o = aW
		goto b
	}
	a9 = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	ba = 133
	if a9 == 0 {
		be = f
		bf = k
		bg = ba
		goto t
	}
	l = y
	n = f
	o = ba
	goto b
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto au
	}
	l = u
	n = f
	o = 134
	goto b
ac:
	a3 = 0
	a4 = m.Env.PyObject_Call(m, g, a0, a3)
	a = m.M
	if a4 == a3 {
		goto f
	}
	u = a4
	goto x
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = u
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = f
	z = u
	L = f
	A = K
	goto o
X:
	bc = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	bd = 132
	if bc != 0 {
		l = bb
		n = e
		o = bd
		goto b
	}
	be = e
	bf = h
	bg = bd
	goto t
}
func Fn9542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bM, b, ag, O, P, ah, Q, ai, R, aj, bN, bO, ak, bP, al int32
	var bQ, am, A, bR, S, bS, B, an, T, U, ao, V, ap, bT, aq, bU int32
	var ar, p, bV, as, at, bW, bX, bY, g, au, bZ, b0, b1, W, b2, q int32
	var av, aw, b3, b4, b5, ax, c, b6, b7, C, h, ay, az, aA, aB, b8 int32
	var aC, X, b9, aD, i, r, s, aE, aF, aG, d, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, ca, cb, n, aP, Y, aQ, aR, aS, aT, cc, aU, cd, Z int32
	var ce, t, aV, aW, cf, cg, ch, aX, e, aY, ci, aa, cj, u, aZ, a0 int32
	var ck, cl, cm, a1, j, cn, co, ab, ac, a2, a3, a4, a5, o, k, a6 int32
	var a7, cp, l, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, ad, D, v, bm, bn, bo, bp, bq, E, w, ae, br, bs, bt, bu int32
	var af, bv, x, y, bw, bx, f, F, by, bz, G, bA, bB, H, bC, bD int32
	var bE, I, cq, cr, cs, J, bF, bG, K, bH, bI, L, bJ, bK, bL, z int32
	var ct, cu int64
	_, _, _ = bV, bY, cs
	N = 0
	bM = m.G0
	b = bM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	if l3 == N {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59698
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	bV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	as = p + 7248
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto R
	}
	at = 3
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, p+94797, b)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bL = m.G1
	Fn9497(m, bL+59676, 50, bL+4169)
	a = m.M
	z = 0
c:
	m.G0 = b + 96
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 59698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24961
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, I+94797, b+32)
	a = m.M
	goto f
a:
	au = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b1, W, b2)
	a = m.M
	if q == 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		c = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
	c = q
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G21
	if b6 != b7 {
		goto U
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = az + 1
W:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[131])))
	if aC == 0 {
		goto X
	}
	i = aC
	r = C
	s = h
	aE = b + 80
	aF = 1
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
Z:
	d = m.Env.PyObject_Vectorcall(m, r, aE, aF, i)
	a = m.M
	if s == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
aa:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	n = m.Env.PyObject_VectorcallMethod(m, cb, b+80, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto j
	}
	Y = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		aR = Y
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ
ab:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if n == 0 {
		goto d
	}
	aT = 0
	cc = m.Env.PyObject_SetItem(m, n, b0, bZ)
	a = m.M
	if aT <= cc {
		goto ac
	}
	af = 62
z:
	bv = m.G1
	Fn9497(m, bv+59676, af, bv+4169)
	a = m.M
	x = n
	y = aT
A:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		f = y
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		f = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = y
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		z = f
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		z = f
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		z = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = f
	goto c
q:
	switch l2 + -2 {
	case 0:
		T = N
		goto B
	case 1:
		goto ad
	default:
		goto O
	}
r:
	bN = m.G1
	bO = Fn9536(m, l3, l1+l2<<2, b+80, b+64, l2, O, bN+59698)
	a = m.M
	if bO < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		A = ak
		goto ae
	}
	bP = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < al {
		goto af
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al + 1
af:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	A = am
ae:
	if 1 < uint32(l2) {
		g = A
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bR == 0 {
		bE = l2
		goto u
	}
	S = l2 + 1
	if S == 2 {
		g = A
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bS == 0 {
		bE = S
		goto u
	}
	g = A
	goto a
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto s
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto t
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	if T != 0 {
		g = T
		goto a
	}
	bT = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aq {
		goto al
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aq + 1
al:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	g = ar
	goto a
ad:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	T = B
	goto B
P:
	as = p + 7675
	goto Q
R:
	at = 2
	goto S
m:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bt = m.G1
	Fn9497(m, bt+59676, ae, bt+4169)
	a = m.M
	bu = 0
	if E != 0 {
		x = E
		y = bu
		goto A
	}
	f = bu
	goto e
D:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if v == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bq = 63
	if ad == 0 {
		af = bq
		goto z
	}
	E = n
	w = ad
	ae = bq
	goto m
F:
	bl = 0
	ad = bl
	D = e
	v = bl
	goto D
d:
	bk = m.G1
	Fn9497(m, bk+59676, 61, bk+4169)
	a = m.M
	f = 0
	goto e
T:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto an
	}
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aw, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ax = Fn9494(m, W)
	a = m.M
	if ax == 0 {
		goto d
	}
	c = ax
	goto v
ao:
	E = 0
	w = c
	ae = 61
	goto m
o:
	af = 63
	goto z
X:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	E = 0
	w = C
	ae = 61
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	b9 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[131])))
	if aD == X {
		goto ao
	}
	i = aD
	r = c
	s = X
	aE = b + 84
	aF = -2147483648
	goto Y
ac:
	aU = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[129])))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cd, Z, ce)
	a = m.M
	if t == 0 {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		e = t
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
	e = t
H:
	aY = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[129])))
	aa = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[134])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ci, aa, cj)
	a = m.M
	if u == 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		j = u
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	j = u
I:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = m.G21
	if cn == co {
		goto ar
	}
	o = e
	k = 0
	a6 = -2147483646
	a7 = b + 80 | 4
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cp = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[131])))
	if l == 0 {
		ad = j
		D = o
		v = k
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a8 + 1
at:
	a9 = m.Env.PyObject_Vectorcall(m, o, a7, a6, l)
	a = m.M
	if k == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if a9 == 0 {
		goto o
	}
	x = n
	y = a9
	goto A
ap:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto au
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aW, cg)
	a = m.M
	if ch == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aX = Fn9494(m, Z)
	a = m.M
	if aX == 0 {
		goto o
	}
	e = aX
	goto H
aq:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto av
	}
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a0, cl)
	a = m.M
	if cm == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a1 = Fn9494(m, aa)
	a = m.M
	if a1 == 0 {
		goto F
	}
	j = a1
	goto I
ar:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	o = ab
	k = ac
	a6 = 3
	a7 = b + 80
	goto as
}
func Fn10033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bG, b, bH, T, U, af, bI, ag, bJ, n, I, bK, bL, bM, J int32
	var ah, c, bN, ai, bO, aj, bP, K, bQ, bR, bS, ak, al, bT, f, bU int32
	var bV, bW, bX, am, an, ao, ap, bY, aq, bZ, ar, b0, b1, V, as, b2 int32
	var W, b3, D, at, au, b4, b5, b6, av, g, b7, b8, b9, ca, aw, ax int32
	var ay, az, aA, cb, X, cc, E, aB, aC, cd, ce, cf, aD, cg, aE, ch int32
	var aF, ci, cj, Y, j, ck, aG, cl, aH, cm, cn, e, aI, L, aJ, aK int32
	var co, aL, cp, aM, cq, cr, h, Z, cs, aN, ct, aO, cu, cv, k, aa int32
	var aP, cw, aQ, cx, aR, cy, cz, l, cA, aS, cB, aT, cC, cD, o, cE int32
	var cF, ab, ac, aU, aV, aW, aX, aY, x, i, aZ, cG, p, a0, q, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, cH, bf, cI int32
	var bg, cJ, cK, bh, bi, bj, cL, bk, cM, bl, cN, cO, ad, bm, bn, r int32
	var y, z, A, B, C, bo, bp, N, O, P, Q, R, bq, br, s, t int32
	var u, v, bs, bt, bu, bv, bw, bx, F, G, by, bz, bA, bB, d, bC int32
	var w, S, bD, bE, bF, H int32
	var cP int64
	_, _ = bM, bS
	ae = 0
	bG = m.G0
	b = bG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bH = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == ae {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 37623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 95378
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+94797, b)
	a = m.M
b:
	bF = m.G1
	Fn9972(m, bF+37582, 291, bF+3962)
	a = m.M
	H = 0
c:
	m.G0 = b + 96
	return H
o:
	if f != 0 {
		goto K
	}
	d = 293
a:
	bC = m.G1
	Fn9972(m, bC+37582, d, bC+3962)
	a = m.M
	w = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = w
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		H = w
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = w
	goto c
L:
	bT = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bT
	goto o
M:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	bN = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[136])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aj == 0 {
		goto L
	}
	bP = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bP
	goto o
m:
	if l2 != 1 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	c = J
	goto f
n:
	bI = m.G1
	ag = 0
	bJ = Fn10018(m, l3, l1+l2<<2, b+64, b+60, l2, T, bI+37623, ag)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bJ < ag {
		goto M
	}
	if l2 != 0 {
		c = n
		goto f
	}
	if n != 0 {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 37623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 95378
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+94797, b+32)
	a = m.M
	goto b
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto n
K:
	bU = m.G12
	if f == bU {
		goto p
	}
	bV = m.G11
	if f == bV {
		goto p
	}
	bW = m.G5
	if f != bW {
		goto P
	}
p:
	bX = m.G12
	an = base.B2i32(f == bX)
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if an == 0 {
		goto R
	}
	bY = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[136])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ar == 0 {
		goto S
	}
	b0 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	V = b0
T:
	if V != 0 {
		w = V
		goto e
	}
	d = 294
	goto a
r:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	d = bB
	goto a
g:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		d = G
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		d = G
		goto a
	}
	bA = F
	bB = G
	goto r
P:
	am = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= am {
		an = am
		goto Q
	}
	F = f
	G = 293
	goto g
R:
	as = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[138])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b2, W, b3)
	a = m.M
	if D == 0 {
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		g = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = at + 1
	g = D
s:
	b7 = m.G12
	if g == b7 {
		goto t
	}
	b8 = m.G11
	if g == b8 {
		goto t
	}
	b9 = m.G5
	if g != b9 {
		goto V
	}
t:
	ca = m.G12
	ax = base.B2i32(g == ca)
W:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if ax == 0 {
		goto X
	}
	aA = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[137])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[138])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cb, X, cc)
	a = m.M
	if E == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		j = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aB + 1
	j = E
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[140])))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto Z
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, aG)
	a = m.M
	e = cm
aa:
	aI = 297
	if e != 0 {
		goto ab
	}
	L = 0
	r = j
	y = L
	z = L
	A = L
	B = aI
	C = L
d:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if z == 0 {
		s = y
		t = A
		u = B
		v = C
		goto h
	}
	N = y
	O = z
	P = A
	Q = B
	R = C
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bq {
		s = N
		t = P
		u = Q
		v = R
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = br
	if br != 0 {
		s = N
		t = P
		u = Q
		v = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	s = N
	t = P
	u = Q
	v = R
h:
	if t == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if s == 0 {
		d = u
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		d = u
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		d = u
		goto a
	}
	bA = s
	bB = u
	goto r
S:
	b1 = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	V = b1
	goto T
U:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, au, b5)
	a = m.M
	if b6 != 0 {
		goto ad
	}
	d = 296
	goto a
x:
	av = Fn9974(m, W)
	a = m.M
	if av != 0 {
		g = av
		goto s
	}
	d = 296
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto W
	}
	F = g
	G = 296
	goto g
X:
	cg = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[139])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aF == 0 {
		goto ae
	}
	ci = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	Y = ci
af:
	if Y != 0 {
		w = Y
		goto e
	}
	d = 304
	goto a
Y:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto y
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aC, ce)
	a = m.M
	if cf != 0 {
		goto ag
	}
	d = 297
	goto a
y:
	aD = Fn9974(m, X)
	a = m.M
	if aD != 0 {
		j = aD
		goto v
	}
	d = 297
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ae:
	cj = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	Y = cj
	goto af
Z:
	cn = m.Env.PyObject_GetAttr(m, j, aG)
	a = m.M
	e = cn
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	co = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[141])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aM == 0 {
		goto ah
	}
	cq = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cq
ai:
	if h != 0 {
		goto aj
	}
	Z = 0
	N = Z
	O = e
	P = Z
	Q = 298
	R = Z
	goto ac
ah:
	cr = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = cr
	goto ai
aj:
	cs = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[142])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aO == 0 {
		goto ak
	}
	cu = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cu
al:
	aa = 0
	if k != 0 {
		goto am
	}
	aP = 0
	r = h
	y = aa
	z = e
	A = aP
	B = 299
	C = aP
	goto d
ak:
	cv = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cv
	goto al
am:
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[143])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto an
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	l = cy
ao:
	if l != 0 {
		goto ap
	}
	r = h
	y = aa
	z = e
	A = k
	B = 300
	C = 0
	goto d
an:
	cz = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	l = cz
	goto ao
ap:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[144])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto aq
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	o = cC
ar:
	if o != 0 {
		goto as
	}
	r = h
	y = aa
	z = e
	A = k
	B = 301
	C = l
	goto d
aq:
	cD = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	o = cD
	goto ar
as:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G21
	if cE == cF {
		goto at
	}
	aY = b + 64 | 4
	x = e
	i = 0
	aZ = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cG = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[145])))
	if p == 0 {
		goto av
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a0 + 1
aw:
	q = m.Env.PyObject_Vectorcall(m, x, aY, aZ, p)
	a = m.M
	if i == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if q != 0 {
		goto ax
	}
	d = 297
	goto a
at:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + 1
az:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aY = b + 64
	x = ab
	i = ac
	aZ = 2
	goto au
av:
	if i == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	r = h
	y = o
	z = x
	A = k
	B = aI
	C = l
	goto d
ax:
	cH = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[136])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if bg == 0 {
		goto aA
	}
	cJ = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, q)
	a = m.M
	bh = cJ
aB:
	if 0 <= bh {
		goto aC
	}
	F = q
	G = 297
	goto g
aA:
	cK = m.Env.PyObject_SetAttr(m, c, bf, q)
	a = m.M
	bh = cK
	goto aB
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	cL = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[136])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bl == 0 {
		goto aD
	}
	cN = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	ad = cN
aE:
	if ad != 0 {
		w = ad
		goto e
	}
	d = 303
	goto a
aD:
	cO = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	ad = cO
	goto aE
}
func Fn10041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bZ, b, an, b0, U, b1, v, ao, b2, ap, aq, b3, b4, b5, V, b6 int32
	var w, W, ar, b7, b8, as, b9, X, ca, x, at, au, cb, cc, cd, av int32
	var j, aw, ce, Y, cf, y, ax, ay, cg, ch, ci, az, k, aA, aB, aC int32
	var aD, aE, aF, cj, aG, ck, Z, cl, z, aH, aI, cm, cn, co, aJ, cp int32
	var aa, cq, A, aK, aL, cr, cs, ct, aM, f, aN, cu, ab, cv, B, aO int32
	var aP, cw, cx, cy, aQ, o, cz, cA, ac, ad, aR, aS, aT, aU, C, aV int32
	var p, aW, cB, cC, e, aX, aY, aZ, a0, a1, a2, a3, cD, ae, cE, D int32
	var a4, a5, cF, cG, cH, a6, g, cI, cJ, O, E, a7, a8, a9, ba, cK int32
	var cL, bb, cM, af, cN, bc, F, l, G, bd, be, bf, P, bg, bh, bi int32
	var bj, bk, bl, bm, bn, h, bo, cO, ag, cP, H, bp, bq, cQ, cR, cS int32
	var br, i, bs, cT, ah, cU, I, bt, bu, cV, cW, cX, bv, q, cY, cZ int32
	var ai, aj, bw, bx, by, bz, J, bA, r, bB, c0, c1, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, Q, ak, al, am, bK, bL, R, S, T, bM, bN, bO int32
	var K, s, t, u, bP, bQ, bR, bS, bT, bU, bV, c, d, bW, L, N int32
	var bX, bY, n int32
	bZ = m.G0
	b = bZ - 16
	m.G0 = b
	an = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b0, U, b1)
	a = m.M
	if v == 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao < 1073741824 {
		goto R
	}
	b2 = m.G5
	if v == b2 {
		goto d
	}
	h = 0
c:
	bo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137])))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[147])))
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ag, cP)
	a = m.M
	if H == 0 {
		goto S
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		i = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	i = H
j:
	bs = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[137])))
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[138])))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ah, cU)
	a = m.M
	if I == 0 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		q = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bt + 1
	q = I
k:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G21
	if cY == cZ {
		goto U
	}
	J = i
	bA = b + 8
	r = 0
	bB = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	bC = Fn9965(m, J, bA, bB)
	a = m.M
	if r == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if bC != 0 {
		L = h
		N = bC
		goto W
	}
	c = h
	d = 474
a:
	bW = m.G1
	Fn9972(m, bW+38557, d, bW+3962)
	a = m.M
	L = c
	N = 0
W:
	if L == 0 {
		n = N
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		n = N
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		n = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = N
b:
	m.G0 = b + 16
	return n
n:
	c = 0
	d = 464
	goto a
o:
	c = 0
	d = 465
	goto a
p:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	c = bU
	d = bV
	goto a
f:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if s == 0 {
		c = t
		d = u
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		c = t
		d = u
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		c = t
		d = u
		goto a
	}
	bT = s
	bU = t
	bV = u
	goto p
r:
	bO = 0
	K = j
	s = bO
	t = bO
	u = 465
	goto f
s:
	c = 0
	d = 466
	goto a
g:
	c = 0
	d = 468
	goto a
t:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		c = S
		d = T
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		c = S
		d = T
		goto a
	}
	bT = R
	bU = S
	bV = T
	goto p
u:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if ak == 0 {
		c = al
		d = am
		goto a
	}
	R = ak
	S = al
	T = am
	goto t
w:
	bJ = 0
	Q = f
	ak = bJ
	al = bJ
	am = 469
	goto u
X:
	R = g
	S = e
	T = 471
	goto t
Y:
	Q = E
	ak = O
	al = e
	am = 471
	goto u
d:
	as = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[146])))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b9, X, ca)
	a = m.M
	if x == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		j = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	j = x
x:
	aw = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[149])))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, Y, cf)
	a = m.M
	if y == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	k = y
y:
	aA = 0
	aB = m.Env.PySequence_Contains(m, k, j)
	a = m.M
	if aA <= aB {
		goto ab
	}
	K = j
	s = k
	t = aA
	u = 465
	goto f
z:
	if 1073741823 < W {
		goto A
	}
	ar = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b7 = m.G5
	if w == b7 {
		goto d
	}
	h = 0
	goto c
Q:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ac
	}
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aq, b4)
	a = m.M
	if b5 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	V = Fn9974(m, U)
	a = m.M
	if V == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	w = V
	W = b6
	goto z
R:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	w = v
	W = ap
	goto z
A:
	b8 = m.G5
	if w == b8 {
		goto d
	}
	h = 0
	goto c
Z:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, au, cc)
	a = m.M
	if cd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn9974(m, X)
	a = m.M
	if av == 0 {
		goto o
	}
	j = av
	goto x
aa:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ae
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, ay, ch)
	a = m.M
	if ci == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	az = Fn9974(m, Y)
	a = m.M
	if az == 0 {
		goto r
	}
	k = az
	goto y
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cj = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[137])))
	if aB != 0 {
		goto af
	}
	ck = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[150])))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aG, Z, cl)
	a = m.M
	if z == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		n = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aH + 1
	n = z
	goto b
af:
	cp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[151])))
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cq)
	a = m.M
	if A == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		f = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	f = A
D:
	aN = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[137])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[146])))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ab, cv)
	a = m.M
	if B == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		o = B
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	o = B
E:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G21
	if cz == cA {
		goto aj
	}
	C = f
	aV = b + 8
	p = 0
	aW = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cC
	e = Fn9965(m, C, aV, aW)
	a = m.M
	if p == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto g
	}
	a3 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[137])))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[153])))
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ae, cE)
	a = m.M
	if D == 0 {
		goto al
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		g = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	g = D
H:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = m.G21
	if cI != cJ {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cK = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	cL = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[154])))
	if bb == 0 {
		goto Y
	}
	F = E
	l = bb
	G = O
	bd = b + 4
	be = 2
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bf + 1
aq:
	P = m.Env.PyObject_Vectorcall(m, G, bd, be, l)
	a = m.M
	if F == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if P != 0 {
		goto ar
	}
	c = e
	d = 471
	goto a
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aI, cn)
	a = m.M
	if co == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn9974(m, Z)
	a = m.M
	if aJ == 0 {
		goto s
	}
	n = aJ
	goto b
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto at
	}
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aL, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aM = Fn9974(m, aa)
	a = m.M
	if aM == 0 {
		goto g
	}
	f = aM
	goto D
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aP, cx)
	a = m.M
	if cy == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn9974(m, ab)
	a = m.M
	if aQ == 0 {
		goto w
	}
	o = aQ
	goto E
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
av:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	C = ac
	aV = b + 4
	p = ad
	aW = 3
	goto ak
al:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto M
	}
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, a5, cG)
	a = m.M
	if cH != 0 {
		goto ax
	}
	c = e
	d = 471
	goto a
M:
	a6 = Fn9974(m, ae)
	a = m.M
	if a6 != 0 {
		g = a6
		goto H
	}
	c = e
	d = 471
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
am:
	cM = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cN = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[154])))
	if bc == af {
		goto X
	}
	F = af
	l = bc
	G = g
	bd = b + 8
	be = -2147483647
	goto ap
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		h = e
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = e
	goto c
S:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto N
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bq, cR)
	a = m.M
	if cS != 0 {
		goto ay
	}
	c = h
	d = 474
	goto a
N:
	br = Fn9974(m, ag)
	a = m.M
	if br != 0 {
		i = br
		goto j
	}
	c = h
	d = 474
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	K = i
	s = 0
	t = h
	u = 474
	goto f
T:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto az
	}
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bu, cW)
	a = m.M
	if cX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bv = Fn9974(m, ah)
	a = m.M
	if bv == 0 {
		goto O
	}
	q = bv
	goto k
U:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
aB:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = ai
	bA = b + 4
	r = aj
	bB = 3
	goto V
}
func Fn10175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b1, b, an, b2, U, b3, v, ao, b4, ap, aq, b5, b6, b7, V, b8 int32
	var w, W, ar, b9, ca, as, cb, X, cc, x, at, au, cd, ce, cf, av int32
	var j, aw, cg, Y, ch, y, ax, ay, ci, cj, ck, az, k, aA, aB, aC int32
	var aD, aE, aF, cl, aG, cm, Z, cn, z, aH, aI, co, cp, cq, aJ, cr int32
	var aa, cs, A, aK, aL, ct, cu, cv, aM, f, aN, cw, ab, cx, B, aO int32
	var aP, cy, cz, cA, aQ, o, cB, cC, ac, ad, aR, aS, aT, aU, C, aV int32
	var p, aW, cD, cE, aX, e, aY, aZ, a0, a1, a2, a3, a4, cF, ae, cG int32
	var D, a5, a6, cH, cI, cJ, a7, g, cK, cL, O, E, a8, a9, ba, bb int32
	var cM, cN, bc, cO, af, cP, bd, F, l, G, be, bf, bg, P, bh, bi int32
	var bj, bk, bl, bm, bn, bo, h, bp, cQ, ag, cR, H, bq, br, cS, cT int32
	var cU, bs, i, bt, cV, ah, cW, I, bu, bv, cX, cY, cZ, bw, q, c0 int32
	var c1, ai, aj, bx, by, bz, bA, J, bB, r, bC, c2, c3, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, Q, ak, al, am, bM, bN, R, S, T, bO int32
	var bP, bQ, K, s, t, u, bR, bS, bT, bU, bV, bW, bX, c, d, bY int32
	var L, N, bZ, b0, n int32
	b1 = m.G0
	b = b1 - 16
	m.G0 = b
	an = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[155])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[156])))
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, U, b3)
	a = m.M
	if v == 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao < 1073741824 {
		goto R
	}
	b4 = m.G5
	if v == b4 {
		goto d
	}
	h = 0
c:
	bp = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[155])))
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[158])))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ag, cR)
	a = m.M
	if H == 0 {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		i = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bq + 1
	i = H
j:
	bt = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[155])))
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[156])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ah, cW)
	a = m.M
	if I == 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		q = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
	q = I
k:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G21
	if c0 == c1 {
		goto U
	}
	J = i
	bB = b + 8
	r = 0
	bC = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	bD = 0
	bE = Fn10068(m, J, bB, bC, bD)
	a = m.M
	if r == bD {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if bE != 0 {
		L = h
		N = bE
		goto W
	}
	c = h
	d = 1038
a:
	bY = m.G1
	Fn10076(m, bY+38337, d, bY+4010)
	a = m.M
	L = c
	N = 0
W:
	if L == 0 {
		n = N
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		n = N
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		n = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = N
b:
	m.G0 = b + 16
	return n
n:
	c = 0
	d = 1028
	goto a
o:
	c = 0
	d = 1029
	goto a
p:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	c = bW
	d = bX
	goto a
f:
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if s == 0 {
		c = t
		d = u
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		c = t
		d = u
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		c = t
		d = u
		goto a
	}
	bV = s
	bW = t
	bX = u
	goto p
r:
	bQ = 0
	K = j
	s = bQ
	t = bQ
	u = 1029
	goto f
s:
	c = 0
	d = 1030
	goto a
g:
	c = 0
	d = 1032
	goto a
t:
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		c = S
		d = T
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		c = S
		d = T
		goto a
	}
	bV = R
	bW = S
	bX = T
	goto p
u:
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto v
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if ak == 0 {
		c = al
		d = am
		goto a
	}
	R = ak
	S = al
	T = am
	goto t
w:
	bL = 0
	Q = f
	ak = bL
	al = bL
	am = 1033
	goto u
X:
	R = g
	S = e
	T = 1035
	goto t
Y:
	Q = E
	ak = O
	al = e
	am = 1035
	goto u
d:
	as = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[157])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cb, X, cc)
	a = m.M
	if x == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		j = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	j = x
x:
	aw = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[155])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[160])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, Y, ch)
	a = m.M
	if y == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	k = y
y:
	aA = 0
	aB = m.Env.PySequence_Contains(m, k, j)
	a = m.M
	if aA <= aB {
		goto ab
	}
	K = j
	s = k
	t = aA
	u = 1029
	goto f
z:
	if 1073741823 < W {
		goto A
	}
	ar = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b9 = m.G5
	if w == b9 {
		goto d
	}
	h = 0
	goto c
Q:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ac
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aq, b6)
	a = m.M
	if b7 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	V = Fn10078(m, U)
	a = m.M
	if V == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	w = V
	W = b8
	goto z
R:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	w = v
	W = ap
	goto z
A:
	ca = m.G5
	if w == ca {
		goto d
	}
	h = 0
	goto c
Z:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, au, ce)
	a = m.M
	if cf == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn10078(m, X)
	a = m.M
	if av == 0 {
		goto o
	}
	j = av
	goto x
aa:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ae
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, ay, cj)
	a = m.M
	if ck == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	az = Fn10078(m, Y)
	a = m.M
	if az == 0 {
		goto r
	}
	k = az
	goto y
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cl = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[155])))
	if aB != 0 {
		goto af
	}
	cm = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[161])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aG, Z, cn)
	a = m.M
	if z == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		n = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aH + 1
	n = z
	goto b
af:
	cr = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[162])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cs)
	a = m.M
	if A == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		f = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	f = A
D:
	aN = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[155])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[157])))
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ab, cx)
	a = m.M
	if B == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		o = B
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	o = B
E:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = m.G21
	if cB == cC {
		goto aj
	}
	C = f
	aV = b + 8
	p = 0
	aW = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	aX = 0
	e = Fn10068(m, C, aV, aW, aX)
	a = m.M
	if p == aX {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto g
	}
	a4 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[155])))
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[164])))
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ae, cG)
	a = m.M
	if D == 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		g = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	g = D
H:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G21
	if cK != cL {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a9 + 1
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cM = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	cN = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[165])))
	if bc == 0 {
		goto Y
	}
	F = E
	l = bc
	G = O
	be = b + 4
	bf = 2
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bg + 1
aq:
	P = m.Env.PyObject_Vectorcall(m, G, be, bf, l)
	a = m.M
	if F == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if P != 0 {
		goto ar
	}
	c = e
	d = 1035
	goto a
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aI, cp)
	a = m.M
	if cq == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn10078(m, Z)
	a = m.M
	if aJ == 0 {
		goto s
	}
	n = aJ
	goto b
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto at
	}
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aL, cu)
	a = m.M
	if cv == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aM = Fn10078(m, aa)
	a = m.M
	if aM == 0 {
		goto g
	}
	f = aM
	goto D
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aP, cz)
	a = m.M
	if cA == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn10078(m, ab)
	a = m.M
	if aQ == 0 {
		goto w
	}
	o = aQ
	goto E
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
av:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	C = ac
	aV = b + 4
	p = ad
	aW = 3
	goto ak
al:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto M
	}
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a6, cI)
	a = m.M
	if cJ != 0 {
		goto ax
	}
	c = e
	d = 1035
	goto a
M:
	a7 = Fn10078(m, ae)
	a = m.M
	if a7 != 0 {
		g = a7
		goto H
	}
	c = e
	d = 1035
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
am:
	cO = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cP = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[165])))
	if bd == af {
		goto X
	}
	F = af
	l = bd
	G = g
	be = b + 8
	bf = -2147483647
	goto ap
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		h = e
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = e
	goto c
S:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto N
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, br, cT)
	a = m.M
	if cU != 0 {
		goto ay
	}
	c = h
	d = 1038
	goto a
N:
	bs = Fn10078(m, ag)
	a = m.M
	if bs != 0 {
		i = bs
		goto j
	}
	c = h
	d = 1038
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	K = i
	s = 0
	t = h
	u = 1038
	goto f
T:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto az
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bv, cY)
	a = m.M
	if cZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bw = Fn10078(m, ah)
	a = m.M
	if bw == 0 {
		goto O
	}
	q = bw
	goto k
U:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx + 1
aA:
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = by + 1
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = ai
	bB = b + 4
	r = aj
	bC = 3
	goto V
}
func Fn10284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bF, b, bG, P, Q, ad, bH, bI, o, E, bJ, bK, bL, F, ae int32
	var c, bM, af, ag, ah, G, bN, bO, bP, ai, aj, ak, bQ, R, bR, u int32
	var al, am, bS, bT, bU, an, l, ao, H, ap, bV, bW, p, bX, S, q int32
	var bY, aq, T, ar, U, as, bZ, n, f, g, at, I, au, b0, av, aw int32
	var v, b1, b2, ax, ay, az, aA, V, aB, r, aC, b3, w, b4, b5, b6 int32
	var b7, b8, h, aD, aE, b9, ca, W, cb, cc, cd, x, aF, aG, aH, aI int32
	var ce, cf, X, aJ, i, aK, aL, cg, ch, ci, cj, aM, aN, aO, aP, aQ int32
	var ck, cl, aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, J, a1, a2 int32
	var a3, a4, a5, a6, y, z, A, a7, cm, a8, cn, co, cp, cq, cr, K int32
	var a9, ba, bb, bc, cs, Y, ct, B, bd, be, cu, cv, cw, bf, j, cx int32
	var bg, cy, bh, cz, cA, k, L, bi, cB, cC, Z, aa, bj, bk, bl, bm int32
	var C, bn, t, bo, cD, cE, bp, N, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, ab, bz, d, bA, e, O, bB, bC, bD, D int32
	var cF, bE int64
	_, _, _, _ = bL, bP, b1, cf
	ac = 0
	bF = m.G0
	b = bF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bG = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == ac {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 95378
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+94797, b)
	a = m.M
c:
	bD = m.G1
	Fn10200(m, bD+366, 42, bD+1213)
	a = m.M
	D = 0
e:
	m.G0 = b + 64
	return D
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		D = e
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = e
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = e
	goto e
I:
	ak = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[168])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if u == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		l = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	l = u
q:
	ao = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao == -1 {
		goto K
	}
	if 1073741823 < H {
		goto r
	}
	ap = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW&16 != 0 {
		goto d
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bX
L:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto M
	}
	bY = m.G5
	if q != bY {
		goto N
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aq != 0 {
		S = aq
		goto L
	}
	T = 0
	n = T
	f = T
	g = T
O:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[169])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[170])))
	if au < 1 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b0 != 16 {
		goto s
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[170]))) = aw
	v = *(*int32)(unsafe.Add(a, uint32(av+924772+aw<<2)+1304))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	b1 = m.Env.PyObject_Init(m, v, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	r = v
P:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
Q:
	b3 = m.G2
	w = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	h = Fn10287(m, b4, b3+5606, b5, r, b6, b7, b8)
	a = m.M
	if h == 0 {
		x = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(ca)
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if b9 == W {
		goto R
	}
	cb = m.G1
	cc = m.G24
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+49784)
	a = m.M
	y = h
	z = 53
	A = W
f:
	Fn10178(m, y)
	a = m.M
	Fn10178(m, A)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if a7 != 0 {
		goto S
	}
	a8 = 0
T:
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.G46
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn10235(m, a8, cq, co)
	a = m.M
	if cr == 0 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = a9
	if K == a9 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	Fn10288(m, p, f, n, g)
	a = m.M
d:
	bc = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[176])))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cs, Y, ct)
	a = m.M
	if B == 0 {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		j = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
	j = B
u:
	cx = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[177])))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bh == 0 {
		goto W
	}
	cz = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, j, bg)
	a = m.M
	k = cz
X:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto Y
	}
	if 1073741823 < L {
		goto v
	}
	bi = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cC = m.G21
	if cB == cC {
		goto Z
	}
	C = k
	bn = b + 60
	t = 0
	bo = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	bp = 0
	N = Fn10190(m, C, bn, bo, bp)
	a = m.M
	if t == bp {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if N != 0 {
		goto ab
	}
	d = 58
a:
	bA = m.G1
	Fn10200(m, bA+366, d, bA+1213)
	a = m.M
	e = 0
	goto b
ac:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	bM = m.G5
	if c != bM {
		goto I
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto b
o:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	c = F
	goto j
p:
	bH = m.G1
	bI = Fn10285(m, l3, l1+l2<<2, b+56, b+52, l2, P, bH+409)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto ac
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 95378
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, E+94797, b+32)
	a = m.M
	goto c
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto p
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU != 0 {
		goto af
	}
	d = 51
	goto a
x:
	an = Fn10203(m, R)
	a = m.M
	if an != 0 {
		l = an
		goto q
	}
	d = 51
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Fn10288(m, p, f, n, g)
	a = m.M
	d = z
	goto a
R:
	ce = m.G5
	cf = Fn10218(m, h, ce, b+56)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(X)
	aJ = 53
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == X {
		y = h
		z = aJ
		A = X
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cg = m.G12
	if i == cg {
		goto z
	}
	ch = m.G11
	if i == ch {
		goto z
	}
	ci = m.G5
	if i != ci {
		goto ag
	}
z:
	cj = m.G12
	aO = base.B2i32(i == cj)
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aO == 0 {
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G48
	if ck != cl {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		s = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	s = c
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	if J == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		e = s
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
g:
	aF = 53
	aG = m.G1
	Fn10200(m, aG+28827, aF, aG+1213)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	y = 0
	z = aF
	A = 0
	goto f
K:
	V = 51
	if 1073741823 < H {
		d = V
		goto a
	}
	aB = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = V
	goto a
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ak:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	bZ = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	n = q
	f = U
	g = bZ
	goto O
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+152))
	ax = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if ax != 0 {
		r = ax
		goto P
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		x = ay
		goto g
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	x = aA
	goto g
ag:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM <= aN {
		aO = aN
		goto ah
	}
	y = aM
	z = aJ
	A = i
	goto f
ai:
	if f == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if g == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
aj:
	aS = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	if aS != 0 {
		s = aS
		goto B
	}
	aT = 0
	y = aT
	z = 54
	A = aT
	goto f
S:
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cm
	goto T
V:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto D
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, be, cv)
	a = m.M
	if cw != 0 {
		goto am
	}
	d = 58
	goto a
D:
	bf = Fn10203(m, Y)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
	d = 58
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
W:
	cA = m.Env.PyObject_GetAttr(m, j, bg)
	a = m.M
	k = cA
	goto X
Y:
	ab = 58
	if 1073741823 < L {
		d = ab
		goto a
	}
	bz = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = ab
	goto a
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	C = Z
	bn = b + 56
	t = aa
	bo = 2
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		e = bw
		goto b
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	e = by
	goto b
}
func Fn10295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bF, b, bG, P, Q, ad, bH, bI, o, E, bJ, bK, bL, F, ae int32
	var c, bM, af, ag, ah, G, bN, bO, bP, ai, aj, ak, bQ, R, bR, u int32
	var al, am, bS, bT, bU, an, l, ao, H, ap, p, bV, S, q, bW, aq int32
	var T, ar, U, as, bX, n, f, g, at, I, au, bY, av, aw, v, bZ int32
	var b0, ax, ay, az, aA, V, aB, r, aC, b1, w, b2, b3, b4, b5, b6 int32
	var h, aD, aE, b7, b8, W, b9, ca, cb, x, aF, aG, aH, aI, cc, cd int32
	var X, aJ, i, aK, aL, ce, cf, cg, ch, aM, aN, aO, aP, aQ, ci, cj int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, J, a1, a2, a3, a4 int32
	var a5, a6, y, z, A, a7, ck, a8, cl, cm, cn, co, cp, K, a9, ba int32
	var bb, bc, cq, Y, cr, B, bd, be, cs, ct, cu, bf, j, cv, bg, cw int32
	var bh, cx, cy, k, L, bi, cz, cA, Z, aa, bj, bk, bl, bm, bn, C int32
	var t, bo, cB, cC, bp, N, bq, br, bs, bt, bu, bv, bw, bx, by, ab int32
	var bz, d, bA, e, O, bB, bC, bD, D int32
	var cD, bE int64
	_, _, _, _ = bL, bP, bZ, cd
	ac = 0
	bF = m.G0
	b = bF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bG = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == ac {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 95378
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+94797, b)
	a = m.M
c:
	bD = m.G1
	Fn10200(m, bD+439, 62, bD+1213)
	a = m.M
	D = 0
e:
	m.G0 = b + 64
	return D
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		D = e
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = e
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = e
	goto e
I:
	ak = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[168])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if u == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		l = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	l = u
q:
	ao = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao == -1 {
		goto K
	}
	if 1073741823 < H {
		goto r
	}
	ap = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto d
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bV
L:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto M
	}
	bW = m.G5
	if q != bW {
		goto N
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aq != 0 {
		S = aq
		goto L
	}
	T = 0
	n = T
	f = T
	g = T
O:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[181])))
	if au < 1 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bY != 16 {
		goto s
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[181]))) = aw
	v = *(*int32)(unsafe.Add(a, uint32(av+924772+aw<<2)+1340))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	bZ = m.Env.PyObject_Init(m, v, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	r = v
P:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
Q:
	b1 = m.G2
	w = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	h = Fn10287(m, b2, b1+5607, b3, r, b4, b5, b6)
	a = m.M
	if h == 0 {
		x = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(b8)
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if b7 == W {
		goto R
	}
	b9 = m.G1
	ca = m.G24
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+49784)
	a = m.M
	y = h
	z = 73
	A = W
f:
	Fn10178(m, y)
	a = m.M
	Fn10178(m, A)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if a7 != 0 {
		goto S
	}
	a8 = 0
T:
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.G46
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = Fn10235(m, a8, co, cm)
	a = m.M
	if cp == 0 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = a9
	if K == a9 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	Fn10288(m, p, f, n, g)
	a = m.M
d:
	bc = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[176])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if B == 0 {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		j = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
	j = B
u:
	cv = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[177])))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bh == 0 {
		goto W
	}
	cx = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, j, bg)
	a = m.M
	k = cx
X:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto Y
	}
	if 1073741823 < L {
		goto v
	}
	bi = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = m.G21
	if cz == cA {
		goto Z
	}
	bn = b + 60
	C = k
	t = 0
	bo = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	bp = 0
	N = Fn10190(m, C, bn, bo, bp)
	a = m.M
	if t == bp {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if N != 0 {
		goto ab
	}
	d = 78
a:
	bA = m.G1
	Fn10200(m, bA+439, d, bA+1213)
	a = m.M
	e = 0
	goto b
ac:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	bM = m.G5
	if c != bM {
		goto I
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto b
o:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	c = F
	goto j
p:
	bH = m.G1
	bI = Fn10285(m, l3, l1+l2<<2, b+56, b+52, l2, P, bH+482)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto ac
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 95378
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, E+94797, b+32)
	a = m.M
	goto c
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto p
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU != 0 {
		goto af
	}
	d = 71
	goto a
x:
	an = Fn10203(m, R)
	a = m.M
	if an != 0 {
		l = an
		goto q
	}
	d = 71
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Fn10288(m, p, f, n, g)
	a = m.M
	d = z
	goto a
R:
	cc = m.G5
	cd = Fn10218(m, h, cc, b+56)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(X)
	aJ = 73
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == X {
		y = h
		z = aJ
		A = X
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	ce = m.G12
	if i == ce {
		goto z
	}
	cf = m.G11
	if i == cf {
		goto z
	}
	cg = m.G5
	if i != cg {
		goto ag
	}
z:
	ch = m.G12
	aO = base.B2i32(i == ch)
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aO == 0 {
		goto ai
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G31
	if ci != cj {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		s = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	s = c
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	if J == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		e = s
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
g:
	aF = 73
	aG = m.G1
	Fn10200(m, aG+28908, aF, aG+1213)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	y = 0
	z = aF
	A = 0
	goto f
K:
	V = 71
	if 1073741823 < H {
		d = V
		goto a
	}
	aB = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = V
	goto a
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ak:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	bX = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	n = q
	f = U
	g = bX
	goto O
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+152))
	ax = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if ax != 0 {
		r = ax
		goto P
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		x = ay
		goto g
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	x = aA
	goto g
ag:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM <= aN {
		aO = aN
		goto ah
	}
	y = aM
	z = aJ
	A = i
	goto f
ai:
	if f == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if g == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
aj:
	aS = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if aS != 0 {
		s = aS
		goto B
	}
	aT = 0
	y = aT
	z = 74
	A = aT
	goto f
S:
	ck = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = ck
	goto T
V:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto D
	}
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, be, ct)
	a = m.M
	if cu != 0 {
		goto am
	}
	d = 78
	goto a
D:
	bf = Fn10203(m, Y)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
	d = 78
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
W:
	cy = m.Env.PyObject_GetAttr(m, j, bg)
	a = m.M
	k = cy
	goto X
Y:
	ab = 78
	if 1073741823 < L {
		d = ab
		goto a
	}
	bz = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = ab
	goto a
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bn = b + 56
	C = Z
	t = aa
	bo = 2
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		e = bw
		goto b
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	e = by
	goto b
}
func Fn10796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, d, bz, Y, g, l, q, Z, r, aa, s, ab, t, ac, u int32
	var ad, v, ae, w, af, x, ag, y, ah, bA, bB, z, ai, A, B, C int32
	var aj, ak, D, E, al, bC, am, an, bD, bE, F, ao, G, ap, bF, aq int32
	var bG, bH, bI, bJ, ar, bK, bL, bM, H, as, bN, bO, at, bP, bQ, bR int32
	var bS, au, bT, bU, bV, bW, av, bX, bY, bZ, b0, aw, b1, b2, b3, b4 int32
	var ax, b5, b6, b7, b8, ay, b9, ca, az, I, aA, J, cb, aB, aC, K int32
	var e, f, cc, cd, ce, cf, aD, c, L, aE, aF, N, aG, aH, aI, O int32
	var aJ, aK, aL, aM, P, aN, aO, aP, aQ, aR, Q, aS, aT, aU, aV, aW int32
	var aX, R, aY, aZ, a0, a1, a2, a3, a4, S, a5, a6, a7, a8, a9, ba int32
	var bb, bc, T, bd, U, be, cg, bf, ch, ci, V, bg, cj, bh, ck, cl int32
	var cm, bi, cn, co, cp, bj, cq, cr, cs, bk, ct, cu, cv, bl, cw, cx int32
	var cy, bm, cz, cA, h, cB, bn, bo, cC, cD, cE, cF, bp, cG, W, n int32
	var bq, br, cH, bs, i, o, cI, cJ, cK, j, X, p, bt, bu, bv, bw int32
	var bx int32
	var k, cL, cM, cN, cO, cP int64
	_, _, _ = cB, cE, cK
	by = m.G0
	b = by - 160
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	d = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	cL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto f
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < g {
		j = g
		goto b
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	bn = h + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto B
	}
	bo = 9
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, h+94797, b)
	a = m.M
	j = 0
b:
	X = j
D:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+X)))
	if p == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bv = X + 4
	if bv != 40 {
		X = bv
		goto D
	}
	bw = m.G1
	Fn10677(m, bw+44121, 278, bw+4210)
	a = m.M
	bx = 0
E:
	m.G0 = b + 160
	return bx
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, o+94797, b+32)
	a = m.M
	j = g
	goto b
F:
	i = e + 2
	goto a
G:
	i = e + 3
	goto a
c:
	cF = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bp {
		goto H
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bp + 1
H:
	W = 0
I:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+W)))
	if n == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	cH = m.G5
	bs = W + 4
	if bs != 40 {
		W = bs
		goto I
	}
	bx = cH
	goto E
f:
	c = 1
	switch l2 + -2 {
	case 0:
		a6 = c
		a7 = c
		a8 = c
		a9 = c
		ba = c
		bb = c
		bc = c
		goto p
	case 1:
		aZ = c
		a0 = c
		a1 = c
		a2 = c
		a3 = c
		a4 = c
		goto q
	case 2:
		aT = c
		aU = c
		aV = c
		aW = c
		aX = c
		goto r
	case 3:
		aO = c
		aP = c
		aQ = c
		aR = c
		goto s
	case 4:
		aK = c
		aL = c
		aM = c
		goto t
	case 5:
		aH = c
		aI = c
		goto u
	case 6:
		aF = c
		goto v
	case 7:
		goto J
	default:
		goto y
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if bB&4 == 0 {
		goto K
	}
	z = l2 << 2
	ai = l1 + z
	A = b + 64 + z
	B = 0
L:
	C = B << 2
	aj = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	if ak == 0 {
		goto M
	}
	D = A + 4
	E = b + 112 + z
	al = ak
N:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if bC == aj {
		goto O
	}
	am = 4
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if an != 0 {
		D = D + am
		E = E + am
		al = an
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bD = m.G1
	bE = Fn10780(m, aj, b+64, A, b+156, bD+44148)
	a = m.M
	switch bE + 1 {
	case 0:
		j = g
		goto b
	default:
	case 2:
		goto P
	}
w:
	aq = B + 1
	if aq != l {
		B = aq
		goto L
	}
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bI != 0 {
		goto R
	}
	bJ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ar {
		goto S
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ar + 1
S:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
R:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM != 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
T:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bN != 0 {
		goto V
	}
	bO = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < at {
		goto W
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = at + 1
W:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
V:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bR != 0 {
		goto X
	}
	bS = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < au {
		goto Y
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = au + 1
Y:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
X:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV != 0 {
		goto Z
	}
	bW = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto aa
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
aa:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		goto ab
	}
	b0 = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aw {
		goto ac
	}
	b1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b1))) = aw + 1
ac:
	b2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b3 != 0 {
		goto ad
	}
	b4 = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ax {
		goto ae
	}
	b5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b5))) = ax + 1
ae:
	b6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b7 != 0 {
		goto af
	}
	b8 = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ay {
		goto ag
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ay + 1
ag:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
af:
	if 1 < l2 {
		goto c
	}
	az = (2 - l2) & 3
	if az == 0 {
		K = l2
		goto ah
	}
	I = l2
	aA = az
	J = b + 112 + l2<<2
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if cb == 0 {
		i = I
		goto a
	}
	aB = I + 1
	aC = aA + -1
	if aC != 0 {
		I = aB
		aA = aC
		J = J + 4
		goto ai
	}
	K = aB
ah:
	if uint32(l2+1) < 3 {
		goto c
	}
	e = K
	f = b + 112 + K<<2
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc == 0 {
		i = e
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cd != 0 {
		goto ak
	}
	i = e + 1
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	goto h
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	goto k
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	goto n
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	goto o
K:
	bG = m.G1
	bH = Fn10782(m, l3, b+64, b+112, l2, l, bG+44148, 1)
	a = m.M
	if bH < 0 {
		j = g
		goto b
	}
	goto Q
P:
	G = *(*int32)(unsafe.Add(a, uint32(ai+C)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
au:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+bF<<2))) = G
	goto w
O:
	F = *(*int32)(unsafe.Add(a, uint32(ai+C)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
av:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto w
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ce == 0 {
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cf == 0 {
		goto G
	}
	aD = e + 4
	if aD != 2 {
		e = aD
		f = f + 16
		goto aj
	}
	goto c
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	if a9 == 0 {
		goto ay
	}
	cg = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < bf {
		goto az
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = bf + 1
az:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
ay:
	if bb == 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
aA:
	if ba == 0 {
		goto aC
	}
	cj = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < bh {
		goto aD
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = bh + 1
aD:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aC:
	if a6 == 0 {
		goto aE
	}
	cm = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < bi {
		goto aF
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = bi + 1
aF:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
aE:
	if a7 == 0 {
		goto aG
	}
	cp = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < bj {
		goto aH
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = bj + 1
aH:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cr
aG:
	if a8 == 0 {
		goto aI
	}
	cs = m.G12
	bk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < bk {
		goto aJ
	}
	ct = m.G12
	*(*int32)(unsafe.Add(a, uint32(ct))) = bk + 1
aJ:
	cu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
aI:
	if bc == 0 {
		goto aK
	}
	cv = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < bl {
		goto aL
	}
	cw = m.G12
	*(*int32)(unsafe.Add(a, uint32(cw))) = bl + 1
aL:
	cx = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cx
aK:
	cy = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < bm {
		goto aM
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = bm + 1
aM:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	a6 = aZ
	a7 = a2
	a8 = a0
	a9 = 0
	ba = a1
	bb = a3
	bc = a4
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	aZ = aW
	a0 = aT
	a1 = aX
	a2 = aV
	a3 = 0
	a4 = aU
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aT = aP
	aU = aO
	aV = aQ
	aW = aR
	aX = 0
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	aO = aK
	aP = aL
	aQ = aM
	aR = 0
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	aK = aH
	aL = aI
	aM = 0
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	aH = aF
	aI = 0
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	aF = 0
	goto v
z:
	bn = h + 7675
	goto A
B:
	bo = 2
	goto C
}
func Fn11163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b1, b, s, b2, al, e, n, am, b3, b4, b5, b6, an, b7, b8 int32
	var b9, ao, ca, cb, ap, cc, aq, ar, as, at, t, au, av, cd, ce, Q int32
	var R, aw, ax, cf, F, G, z, S, T, o, ay, az, cg, H, ch, aA int32
	var aB, I, ci, aC, aD, aE, cj, ck, cl, c, aF, cm, d, J, cn, co int32
	var cp, aG, cq, aH, aI, cr, cs, ct, cu, aJ, aK, cv, aL, aM, cw, aN int32
	var cx, aO, cy, aP, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, U, cJ int32
	var aQ, cK, aR, aS, aT, cL, aU, aV, cM, aW, cN, aX, aY, cO, cP, aZ int32
	var cQ, a0, a1, u, A, cR, cS, a2, a3, cT, a4, cU, a5, cV, a6, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, k, a7, a8, w, v, a9 int32
	var ba, c7, V, c8, c9, bb, bc, f, bd, be, bf, bg, K, bh, bi, L int32
	var bj, bk, da, B, W, db, g, dc, h, dd, de, df, dg, bl, dh, bm int32
	var X, bn, Y, Z, bo, bp, aa, bq, di, C, br, ab, ac, bs, dj, bt int32
	var ad, x, dk, dl, dm, N, ae, bu, af, bv, dn, bw, ag, bx, do, by int32
	var D, ah, dp, ai, dq, i, bz, bA, dr, bB, j, bC, l, bD, bE, bF int32
	var bG, E, bH, bI, bJ, bK, p, q, r, bL, bM, bN, bO, bP, bQ, bR int32
	var ds, dt, y, bS, bT, du, dv, bU, bV, bW, bX, O, bY int32
	var dw, dx, bZ, aj, dy, b0, ak, dz float64
	_, _, _, _ = b5, b9, cH, c4
	P = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b2 != 0 {
		bY = P
		goto P
	}
	if l2 == 0 {
		goto d
	}
	al = 0
	e = m.Env.PyList_New(m, al)
	a = m.M
	if e == al {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if n != 0 {
		goto Q
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 85806
	b3 = m.G37
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, am+9457, b+16)
	a = m.M
	f = 0
a:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if da == 0 {
		goto R
	}
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if W != 0 {
		goto S
	}
	g = 0
T:
	dc = m.G25
	h = *(*int32)(unsafe.Add(a, uint32(dc)))
	if g == h {
		i = W
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto r
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if df&64 == 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if -1 < bl {
		goto D
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if dh&64 == 0 {
		goto D
	}
	bm = 1
	if g == h {
		C = bm
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if X == 0 {
		goto V
	}
	bn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 1 <= bn {
		goto W
	}
	br = 0
X:
	ai = br
E:
	if ai == 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)+88))
	i = dq
U:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = bz
	if i != 0 {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	p = bz
	q = bB
	r = dr
f:
	if r == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR + 42710
	ds = m.G6
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	y = m.Env.PyObject_CallFunction(m, dt, bR+24961, b)
	a = m.M
	if y != 0 {
		goto Z
	}
	if i == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT == 0 {
		bW = i
		goto F
	}
c:
	bX = m.G1
	Fn11033(m, bX+31976, 379, bX+2830)
	a = m.M
R:
	O = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11046(m, l0)
	a = m.M
	bY = O
P:
	m.G0 = b + 96
	return bY
Q:
	b6 = m.G5
	if n == b6 {
		an = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 18391
		b7 = m.G4
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, an+95018, b+32)
		a = m.M
		f = 0
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = m.G9
	cb = m.G1
	if ao == ca {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[191])))
	cc = m.G32
	if ao != cc {
		goto ab
	}
aa:
	aq = m.Env.PyDict_Size(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		z = n
		S = 1
		T = aq
		goto G
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + as
	z = n
	S = as
	T = aq
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	if z != 0 {
		o = z
		ay = S
		az = T
		goto k
	}
	f = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = Fn11154(m, o, az, b+88, b+84, b+80, ay)
	a = m.M
	switch cg + 1 {
	case 0:
		f = o
		goto a
	case 1:
		goto ac
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ch
	if H == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ci
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if I == aC {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[192])))
	c = m.Env.PyNumber_Add(m, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	if c == 0 {
		f = o
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G33
	d = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aF != cm {
		goto ad
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G33
	if J != cn {
		goto ae
	}
	dw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(dw, dx))
	a = m.M
	k = co
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		f = o
		goto a
	}
	v = k
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c7 <= V {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c8+V<<2))) = v
	goto k
J:
	o = t
	ay = at
	az = 0
	goto k
ab:
	if ap == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	at = 0
	t = m.Env.PyObject_VectorcallMethod(m, ap, b+92, int32(-2147483647), at)
	a = m.M
	if t != 0 {
		goto ah
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	f = au
	goto a
l:
	z = F
	S = 0
	T = G
	goto G
ag:
	cf = m.Env.PyObject_GetIter(m, n)
	a = m.M
	F = cf
	G = 0
	goto l
ah:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cd = m.G31
	if av == cd {
		goto J
	}
	ce = m.G30
	if av == ce {
		goto J
	}
	Q = m.Env.PyObject_GetIter(m, t)
	a = m.M
	R = 0
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		F = Q
		G = R
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		F = Q
		G = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	F = Q
	G = R
	goto l
ai:
	f = o
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	v = w
	goto H
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		O = e
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		O = e
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	O = e
	goto v
aj:
	c6 = m.Env.PyLong_FromSsize_t(m, aU+aR)
	a = m.M
	k = c6
	goto b
ak:
	c5 = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	k = c5
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	f = o
	goto a
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if a2 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto n
	}
	cT = m.G38
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cT != a4 {
		k = a4
		goto b
	}
	cU = m.G38
	a5 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a5 {
		goto n
	}
	cV = m.G38
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = a6
	if a6 != 0 {
		goto n
	}
	cW = m.G38
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 92
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+95158, b+64)
	a = m.M
	goto m
z:
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, dz))
	a = m.M
	k = cS
	goto b
al:
	b0 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b0, float64(-1)) != 0 {
		ak = b0
		goto z
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto m
	}
	ak = float64(-1)
	goto z
am:
	ak = base.F64_convert_i32_s(a0)
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = u
	goto H
ad:
	cI = m.G34
	if aF != cI {
		goto ak
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G34
	if U != cJ {
		goto an
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aQ) {
		goto ao
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = cK * (1 - aQ&3)
	if aR != 0 {
		goto ap
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aS {
		w = d
		goto g
	}
	u = d
	A = aS
	goto h
ae:
	cp = m.G34
	if J != cp {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aG) {
		goto ar
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = cq * (1 - aG&3)
	if aH != 0 {
		goto as
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		w = c
		goto g
	}
	u = c
	A = aI
	goto h
aq:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if ct&1 == 0 {
		goto A
	}
	cu = m.G33
	aJ = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	if aJ == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto A
	}
	cv = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = cv
	goto b
B:
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = m.Env.PyFloat_FromDouble(m, base.F64_add(aj, dy))
	a = m.M
	k = cs
	goto b
ar:
	bZ = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bZ, float64(-1)) != 0 {
		aj = bZ
		goto B
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr != 0 {
		goto m
	}
	aj = float64(-1)
	goto B
as:
	aj = base.F64_convert_i32_s(aH)
	goto B
A:
	aL = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if aL == 0 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto o
	}
	cw = m.G38
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cw != aN {
		k = aN
		goto b
	}
	cx = m.G38
	aO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aO {
		goto o
	}
	cy = m.G38
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP
	if aP != 0 {
		goto o
	}
	cz = m.G38
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+95158, b+48)
	a = m.M
	goto m
an:
	cP = m.G33
	if U != cP {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aZ) {
		goto al
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = cQ * (1 - aZ&3)
	if a0 != 0 {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
		w = d
		goto g
	}
	u = d
	A = a1
	goto h
K:
	cN = m.G34
	aX = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	if aX == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto y
	}
	cO = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = cO
	goto b
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cM&1 == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		w = c
		goto g
	}
	u = c
	A = aW
	goto h
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aT) {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = cL * (1 - aT&3)
	if aU != 0 {
		goto aj
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV < 1073741824 {
		u = c
		A = aV
		goto h
	}
	w = c
	goto g
af:
	c9 = m.Env.PyList_Append(m, e, v)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if c9 == 0 {
		goto k
	}
	goto ai
S:
	db = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = db
	goto T
r:
	dp = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	ai = dp
	goto E
D:
	if bl&67108864 == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= ab {
		goto at
	}
	ah = 0
M:
	ai = ah
	goto E
e:
	br = C
	goto X
V:
	aa = g
au:
	if aa == 0 {
		goto av
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if bq != h {
		aa = bq
		goto au
	}
	C = bm
	goto e
W:
	Y = X + 16
	Z = bn + -1
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	bp = base.B2i32(bo == h)
	if bo == h {
		C = bp
		goto e
	}
	if Z != 0 {
		Y = Y + 4
		Z = Z + -1
		goto aw
	}
	C = bp
	goto e
av:
	di = m.G18
	C = base.B2i32(h == di)
	goto e
at:
	ac = h + 16
	bs = ab
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if g == dj {
		goto ay
	}
	bt = bs + -1
	if bt != 0 {
		ac = ac + 4
		bs = bt
		goto ax
	}
	ad = 0
az:
	x = *(*int32)(unsafe.Add(a, uint32(h+16+ad<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	if -1 < dl {
		goto i
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if dm&64 == 0 {
		goto i
	}
	N = 1
	if g == x {
		D = N
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if ae == 0 {
		goto aA
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bu < 1 {
		goto i
	}
	af = ae + 16
	bv = bu
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if dn == x {
		D = N
		goto j
	}
	bw = bv + -1
	if bw == 0 {
		goto i
	}
	af = af + 4
	bv = bw
	goto aB
ay:
	ah = 1
	goto M
j:
	ah = D
	goto M
aC:
	D = 0
	goto j
i:
	by = ad + 1
	if by != ab {
		ad = by
		goto az
	}
	goto aC
aA:
	ag = g
aD:
	if ag == 0 {
		goto aE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bx != x {
		ag = bx
		goto aD
	}
	D = N
	goto j
aE:
	do = m.G18
	if x == do {
		D = N
		goto j
	}
	goto i
Y:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bC + 1
aF:
	l = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if l == 0 {
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
N:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bE + 1
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aH:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = i
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if l == 0 {
		p = j
		q = 0
		r = E
		goto f
	}
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		p = j
		q = l
		r = E
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		p = j
		q = l
		r = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = j
	q = l
	r = E
	goto f
O:
	if l != 0 {
		goto aI
	}
	p = j
	q = 0
	r = E
	goto f
F:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto c
Z:
	m.Env.PyException_SetCause(m, y, i)
	a = m.M
	du = m.G6
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetObject(m, dv, y)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto c
	}
	bW = y
	goto F
}
func Fn11999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b6, b, b7, as, at, aO, au, b8, b9, o, X, ca, cb, cc, Y int32
	var aP, d, cd, aQ, ce, aR, cf, Z, cg, ch, ci, aS, aT, cj, f, ck int32
	var cl, cm, cn, aU, aV, aW, aX, aY, co, aZ, cp, a0, cq, cr, k, cs int32
	var a1, ct, a2, cu, cv, aa, w, x, l, cw, a3, cx, a4, cy, cz, p int32
	var av, a5, a6, a7, a8, ab, ac, a9, cA, cB, v, cC, cD, c, y, z int32
	var ba, bb, bc, cE, bd, cF, be, cG, cH, g, A, B, cI, bf, cJ, bg int32
	var cK, cL, h, cM, bh, cN, bi, cO, cP, e, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ad, bj, bk, aw, cY, ae, bl, bm, bn, bo, i, cZ, c0, C int32
	var D, bp, bq, ax, ay, br, bs, af, n, q, ag, ah, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, c1, bE, c2, bF, c3, c4, ai, aj, ak int32
	var az, aA, aB, aC, aD, bG, al, am, an, ao, bH, bI, bJ, bK, bL, bM int32
	var E, F, G, H, I, J, K, aE, ap, aF, aG, aH, aI, aJ, aK, bN int32
	var bO, L, N, O, P, Q, R, S, bP, bQ, T, r, s, aq, t, u int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aL, U, V, b0, b1, aM, b2 int32
	var j, ar, b3, b4, b5, W int32
	var c5 int64
	_, _ = cc, ci
	aN = 0
	b6 = m.G0
	b = b6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	b7 = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	if l3 == aN {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 83668
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 95378
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Z+94797, b)
	a = m.M
a:
	b5 = m.G1
	Fn11778(m, b5+83513, 337, b5+2537)
	a = m.M
	W = 0
e:
	m.G0 = b + 80
	return W
u:
	if f != 0 {
		goto M
	}
	aM = 338
v:
	b2 = m.G1
	Fn11778(m, b2+83513, aM, b2+2537)
	a = m.M
	j = 0
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		W = j
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b3 {
		W = j
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b4
	if b4 != 0 {
		W = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	W = j
	goto e
N:
	cj = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	f = cj
	goto u
O:
	if o == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
h:
	cd = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[194])))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aR == 0 {
		goto N
	}
	cf = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	f = cf
	goto u
s:
	if l2 != 1 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	d = Y
	goto h
t:
	au = 0
	b8 = m.G1
	b9 = Fn11892(m, l3, l1+l2<<2, b+64, au, b+60, l2, as, b8+83668, au)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b9 < au {
		goto O
	}
	if l2 != 0 {
		d = o
		goto h
	}
	if o != 0 {
		d = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 83668
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 95378
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, X+94797, b+32)
	a = m.M
	goto a
K:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aO {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aO + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto t
M:
	ck = m.G12
	if f == ck {
		goto w
	}
	cl = m.G11
	if f == cl {
		goto w
	}
	cm = m.G5
	if f != cm {
		goto R
	}
w:
	cn = m.G12
	aW = base.B2i32(f == cn)
S:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if aW != 0 {
		goto T
	}
	co = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[197])))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if a0 == 0 {
		goto U
	}
	cq = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	k = cq
V:
	if k != 0 {
		goto W
	}
	aM = 339
	goto v
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		j = U
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b1
	if b1 != 0 {
		j = U
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	j = U
	goto b
f:
	if r == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bZ = m.G1
	Fn11778(m, bZ+83513, aq, bZ+2537)
	a = m.M
	aL = 0
	if T == aL {
		j = aL
		goto b
	}
	U = aL
	V = T
	goto i
n:
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		T = N
		r = O
		s = P
		aq = Q
		t = R
		u = S
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		T = N
		r = O
		s = P
		aq = Q
		t = R
		u = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	T = N
	r = O
	s = P
	aq = Q
	t = R
	u = S
	goto f
y:
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	if aE == 0 {
		T = aF
		r = aG
		s = aH
		aq = aI
		t = aJ
		u = aK
		goto f
	}
	L = aE
	N = aF
	O = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	goto n
c:
	aE = E
	ap = F
	aF = G
	aG = H
	aH = I
	aI = J
	aJ = 0
	aK = K
	goto y
A:
	bM = 0
	E = bH
	F = bI
	G = bJ
	H = bM
	I = bK
	J = bL
	K = bM
	goto c
g:
	bH = al
	bI = am
	bJ = an
	bK = 0
	bL = ao
	goto A
R:
	aU = 0
	aV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aU <= aV {
		aW = aV
		goto S
	}
	al = 0
	am = f
	an = aU
	ao = 338
	goto g
o:
	bG = 0
	E = az
	F = aA
	G = aB
	H = aC
	I = bG
	J = aD
	K = bG
	goto c
T:
	a9 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[196])))
	v = Fn11768(m, cB, b+64)
	a = m.M
	if v != 0 {
		goto X
	}
	aM = 341
	goto v
U:
	cr = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	k = cr
	goto V
W:
	cs = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[198])))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a2 == 0 {
		goto Y
	}
	cu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	aa = cu
Z:
	w = 339
	x = 0
	if aa != 0 {
		goto aa
	}
	al = 0
	am = k
	an = x
	ao = w
	goto g
Y:
	cv = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	aa = cv
	goto Z
aa:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		al = aa
		am = k
		an = x
		ao = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	cw = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[199])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a4 == 0 {
		goto ab
	}
	cy = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	p = cy
ac:
	if p != 0 {
		goto ad
	}
	az = 0
	aA = k
	aB = x
	aC = l
	aD = w
	goto o
ab:
	cz = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	p = cz
	goto ac
ad:
	av = m.Env.PyNumber_Add(m, l, p)
	a = m.M
	if av == 0 {
		az = p
		aA = k
		aB = x
		aC = l
		aD = w
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	ab = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ab == 0 {
		ac = 0
		aE = ac
		ap = k
		aF = x
		aG = ac
		aH = ac
		aI = w
		aJ = av
		aK = ac
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = k
	j = ab
	goto b
X:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[195])))
	c = Fn11769(m, v, cD)
	a = m.M
	if c == 0 {
		y = 0
		L = v
		N = y
		O = y
		P = y
		Q = 341
		R = y
		S = y
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	cE = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[197])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if be == 0 {
		goto af
	}
	cG = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, bd)
	a = m.M
	g = cG
ag:
	A = 342
	B = 0
	if g != 0 {
		goto ah
	}
	al = B
	am = c
	an = c
	ao = A
	goto g
af:
	cH = m.Env.PyObject_GetAttr(m, d, bd)
	a = m.M
	g = cH
	goto ag
ah:
	cI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[198])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bg == 0 {
		goto ai
	}
	cK = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	h = cK
aj:
	if h != 0 {
		goto ak
	}
	az = B
	aA = c
	aB = c
	aC = g
	aD = A
	goto o
ai:
	cL = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	h = cL
	goto aj
ak:
	cM = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[194])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bi == 0 {
		goto al
	}
	cO = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	e = cO
am:
	if e != 0 {
		goto an
	}
	E = B
	F = c
	G = c
	H = g
	I = 0
	J = A
	K = h
	goto c
al:
	cP = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	e = cP
	goto am
an:
	cQ = m.G5
	if e == cQ {
		cR = m.G1
		cS = m.G10
		cT = *(*int32)(unsafe.Add(a, uint32(cS)))
		m.Env.PyErr_SetString(m, cT, cR+55662)
		a = m.M
		cU = m.G5
		E = B
		F = c
		G = c
		H = g
		I = cU
		J = A
		K = h
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G9
	if cV != cW {
		goto ao
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX != 1 {
		goto ap
	}
	i = e
d:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = m.G21
	if cZ == c0 {
		goto aq
	}
	af = b + 68
	n = 0
	q = c
	ag = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ah = m.Env.PyObject_VectorcallDict(m, q, af, ag, i)
	a = m.M
	if n == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if ah != 0 {
		goto ar
	}
	bD = m.G1
	Fn11778(m, bD+83513, 342, bD+2537)
	a = m.M
	U = 0
	V = c
	goto i
I:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = bo
	goto d
as:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		i = ae
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		i = ae
		goto d
	}
	bo = ae
	goto I
J:
	E = bl
	F = c
	G = c
	H = g
	I = e
	J = A
	K = h
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	cY = m.G9
	ae = Fn11805(m, cY, b+68, -2147483647, aw)
	a = m.M
	if ae != 0 {
		goto as
	}
	bl = aw
	goto J
ap:
	ad = m.Env.PyDict_Copy(m, e)
	a = m.M
	if ad == 0 {
		bl = B
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		i = ad
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk == 0 {
		bo = ad
		goto I
	}
	i = ad
	goto d
aq:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bp + 1
at:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
au:
	ax = 3
	ay = b + 64
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		af = ay
		n = D
		q = C
		ag = ax
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		af = ay
		n = D
		q = C
		ag = ax
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = ay
	n = D
	q = C
	ag = ax
	goto q
ar:
	c1 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[199])))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bF == 0 {
		goto av
	}
	c3 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, d, bE)
	a = m.M
	ai = c3
aw:
	if ai != 0 {
		goto ax
	}
	aj = 0
	L = ah
	N = c
	O = aj
	P = aj
	Q = 342
	R = aj
	S = aj
	goto n
av:
	c4 = m.Env.PyObject_GetAttr(m, d, bE)
	a = m.M
	ai = c4
	goto aw
ax:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak == 0 {
		bH = ah
		bI = ai
		bJ = c
		bK = 0
		bL = 342
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = ah
	U = ak
	V = c
	goto i
}
