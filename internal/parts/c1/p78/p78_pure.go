//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p77"
	"unsafe"
)

func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56706
	b1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	ar = o + 7248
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
	at = o + 24961
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+94797, b)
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
	Fn481(m, aw+56694, 268, aw+2093)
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
	Fn481(m, bA+56694, e, bA+2093)
	a = m.M
	B = 0
	C = d
	goto p
r:
	b5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[9])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[10])))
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
	Fn481(m, az+56694, 275, az+2093)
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[2])))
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
	bX = m.G12
	if j == bX {
		goto A
	}
	bY = m.G11
	if j == bY {
		goto A
	}
	bZ = m.G5
	if j != bZ {
		goto ag
	}
A:
	b0 = m.G12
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
	bM = Fn569(m, l3, l1+l2<<2, b+64, b+56, l2, O, bL+56706)
	a = m.M
	if bM < 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae != 0 {
		R = ae
		goto aj
	}
	bN = m.G11
	af = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < af {
		goto ak
	}
	bO = m.G11
	*(*int32)(unsafe.Add(a, uint32(bO))) = af + 1
ak:
	ag = m.G11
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 56706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 95378
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+94797, b+32)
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
	bT = m.G11
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto ao
	}
	bU = m.G11
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
ao:
	am = m.G11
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
	ar = o + 7675
	goto O
P:
	as = 1
	goto Q
R:
	at = o + 95378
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
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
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
	cM = m.G21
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
	bl = Fn479(m, A, bj, bk)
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
	W = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[11])))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		n = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a1 + 1
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[11])))
	n = cx
	goto c
t:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	aX = 278
	ct = m.G24
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	x = Fn479(m, cu, b+68, -2147483647)
	a = m.M
	if x == V {
		d = V
		e = aX
		goto a
	}
	y = 0
	Fn514(m, x, y, y, y)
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
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aH, ch)
	a = m.M
	if ci == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aI = Fn484(m, U)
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
	aS = Fn589(m, f, l)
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
	X = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[13])))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		n = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[13])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[5])))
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
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bd, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	be = Fn484(m, Y)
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
func Fn1075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cR = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 67562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+94797, b)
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
	Fn969(m, bx+67524, 60, bx+4316)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 67562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, T+94797, b+32)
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
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	bO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[17])))
	bP = m.Env.PyDict_SetItem(m, e, bN, bO)
	a = m.M
	if bP < 0 {
		goto s
	}
	au = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[18])))
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[19])))
	bS = m.Env.PyDict_SetItem(m, e, bQ, bR)
	a = m.M
	if bS < 0 {
		goto s
	}
	bT = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[20])))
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
	Fn969(m, bl+67524, h, bl+4316)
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
	bG = Fn1066(m, l3, aj, b+64, b+56, l2, C, bF+67562)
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
	bB = Fn1066(m, l3, aj, b+64, b+56, l2, C, bA+67562)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[21])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[22])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[23])))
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
	ct = m.G12
	if l == ct {
		goto A
	}
	cu = m.G11
	if l == cu {
		goto A
	}
	cv = m.G5
	if l != cv {
		goto ai
	}
A:
	cw = m.G12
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
	Fn969(m, aR+67524, 61, aR+4316)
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
	Fn969(m, aQ+67524, 61, aQ+4316)
	a = m.M
	goto C
S:
	bW = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = bW
	goto T
U:
	bX = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[24])))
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
	E = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[25])))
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
	b3 = m.G12
	if i == b3 {
		goto F
	}
	b4 = m.G11
	if i == b4 {
		goto F
	}
	b5 = m.G5
	if i != b5 {
		goto aq
	}
F:
	b6 = m.G12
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
	b0 = m.G33
	if ad == b0 {
		goto k
	}
	b1 = m.G34
	if ad != b1 {
		goto as
	}
	if f != v {
		goto k
	}
	w = 1
	goto l
as:
	b2 = m.G20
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
	p = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[23])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[26])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[27])))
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
	cp = m.G33
	if af == cp {
		goto j
	}
	cq = m.G34
	if af != cq {
		goto aD
	}
	if d != p {
		goto j
	}
	G = p
	goto i
aD:
	cr = m.G20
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[28])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[29])))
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
func Fn1767(m *base.Module) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	H = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[43]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47]))) = P
	if P == 0 {
		goto a
	}
	j = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	Q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57]))) = T
	if T == 0 {
		goto a
	}
	d = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	U = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[64]))) = X
	if X == 0 {
		goto a
	}
	p = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	Z = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = Z
	if Z == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[71]))) = ab
	if ab == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78]))) = ag
	if ag == 0 {
		goto a
	}
	h = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	ah = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[82]))) = aj
	if aj == 0 {
		goto a
	}
	r = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	ak = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	al = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85]))) = al
	if al == 0 {
		goto a
	}
	c = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	am = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	an = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = an
	if an == 0 {
		goto a
	}
	A = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	c7 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[101]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[106]))) = ar
	if ar == 0 {
		goto a
	}
	i = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	as = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[111]))) = au
	if au == 0 {
		goto a
	}
	B = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113]))) = av
	if av == 0 {
		goto a
	}
	aw = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	ax = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[115]))) = ax
	if ax == 0 {
		goto a
	}
	ay = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	az = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	aA = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))) = aA
	if aA == 0 {
		goto a
	}
	cG = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	aB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[119]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[120])))
	aE = m.G5
	aF = m.Env.PySlice_New(m, cI, aE, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[121]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[123]))) = aH
	if aH == 0 {
		goto a
	}
	aI = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[124])))
	aJ = m.G5
	aK = m.Env.PySlice_New(m, cK, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[125]))) = aK
	if aK == 0 {
		goto a
	}
	C = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	aL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127]))) = aN
	if aN == 0 {
		goto a
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	aO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	aP = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[129]))) = aP
	if aP == 0 {
		goto a
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[132]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	aU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134]))) = aU
	if aU == 0 {
		goto a
	}
	E = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	aV = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135]))) = aV
	if aV == 0 {
		goto a
	}
	t = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	aW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139]))) = aW
	if aW == 0 {
		goto a
	}
	o = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = aX
	if aX == 0 {
		goto a
	}
	c4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	aY = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	aZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[142]))) = aZ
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
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b4, b, b5, Z, aa, aq, b6, b7, r, Q, b8, b9, ca, R, ar int32
	var S, as, cb, ab, cc, G, at, T, cd, ce, cf, au, av, aw, cg, ch int32
	var ci, ax, g, cj, ck, ac, ad, ay, az, aA, aB, A, H, aC, aD, aE int32
	var s, aF, aG, aH, aI, aJ, cl, ae, cm, I, aK, aL, cn, co, cp, aM int32
	var e, cq, aN, cr, aO, cs, ct, h, U, aP, cu, cv, af, ag, aQ, aR int32
	var aS, aT, J, B, aU, aV, aW, d, aX, aY, aZ, a0, C, cw, a1, cx int32
	var a2, cy, cz, c, a3, cA, ah, cB, K, a4, a5, cC, cD, cE, a6, a7 int32
	var a8, a9, L, ba, i, cF, bb, cG, bc, cH, cI, f, bd, be, cJ, bf int32
	var cK, bg, cL, cM, D, V, bh, bi, bj, bk, bl, bm, bn, k, cN, cO int32
	var cP, bo, bp, bq, br, E, bs, bt, bu, cQ, ai, cR, N, bv, bw, cS int32
	var cT, cU, bx, j, cV, cW, aj, ak, by, bz, bA, bB, bC, O, F, bD int32
	var bE, bF, bG, bH, bI, bJ, W, X, bK, bL, al, am, an, ao, t, u int32
	var v, bM, bN, bO, l, n, o, p, bP, bQ, bR, bS, w, x, y, z int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, q, Y, b1, b2, b3, P int32
	var cX int64
	_, _ = ca, cf
	ap = 0
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	b5 = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == ap {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 42348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 95378
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, T+94797, b)
	a = m.M
c:
	b3 = m.G1
	Fn1806(m, b3+42321, 307, b3+2056)
	a = m.M
	P = 0
e:
	m.G0 = b + 80
	return P
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		P = q
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		P = q
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		P = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = q
	goto e
f:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if w == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if z == 0 {
		q = y
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		q = y
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		q = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = y
	goto d
t:
	w = bQ
	x = bR
	y = 0
	z = bS
	goto f
a:
	bP = m.G1
	Fn1806(m, bP+42321, p, bP+2056)
	a = m.M
	bQ = l
	bR = n
	bS = o
	goto t
u:
	bO = 0
	l = bO
	n = bO
	o = bN
	p = 309
	goto a
v:
	bN = 0
	goto u
b:
	bM = m.G1
	Fn1806(m, bM+42321, v, bM+2056)
	a = m.M
	bQ = t
	bR = u
	bS = 0
	goto t
i:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	t = al
	u = am
	v = ao
	goto b
j:
	cF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[146])))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bc == 0 {
		goto O
	}
	cH = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, bb)
	a = m.M
	f = cH
P:
	if f != 0 {
		goto Q
	}
	W = i
	X = 312
R:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		t = d
		u = c
		v = X
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		t = d
		u = c
		v = X
		goto b
	}
	al = d
	am = c
	an = W
	ao = X
	goto i
k:
	ba = m.G1
	Fn1806(m, ba+42321, 308, ba+2056)
	a = m.M
	q = 0
	goto d
l:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G21
	if cj == ck {
		goto S
	}
	A = 0
	H = g
	aC = b + 68
	aD = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aE = 0
	s = Fn1802(m, H, aC, aD, aE)
	a = m.M
	if A == aE {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if s == 0 {
		goto k
	}
	aJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[144])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[147])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ae, cm)
	a = m.M
	if I == 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		e = I
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	e = I
x:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[148])))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto V
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	h = cs
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto X
	}
	if 1073741823 < U {
		goto y
	}
	aP = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = m.G21
	if cu == cv {
		goto Y
	}
	J = h
	B = 0
	aU = b + 68
	aV = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aW = 0
	d = Fn1802(m, J, aU, aV, aW)
	a = m.M
	if B == aW {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	C = 0
	if d == C {
		bN = C
		goto u
	}
	cw = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[149])))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a2 == 0 {
		goto aa
	}
	cy = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, s, a1)
	a = m.M
	c = cy
ab:
	if c != 0 {
		goto ac
	}
	l = d
	n = 0
	o = C
	p = 310
	goto a
ad:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ae
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aw, ch)
	a = m.M
	if ci == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ax = Fn1813(m, ab)
	a = m.M
	if ax == 0 {
		goto k
	}
	g = ax
	goto l
af:
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	as = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ab, cc)
	a = m.M
	if G == 0 {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		g = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
	g = G
	goto l
q:
	if l2 != 1 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = R
	goto o
r:
	b6 = m.G1
	b7 = Fn2072(m, l3, l1+l2<<2, b+64, b+60, l2, Z, b6+42348)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 < 0 {
		goto af
	}
	if l2 != 0 {
		S = r
		goto o
	}
	if r != 0 {
		S = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 42348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 95378
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, Q+94797, b+32)
	a = m.M
	goto c
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto r
S:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	A = ad
	H = ac
	aC = b + 64
	aD = 2
	goto T
U:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ak
	}
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aL, co)
	a = m.M
	if cp == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aM = Fn1813(m, ae)
	a = m.M
	if aM == 0 {
		goto v
	}
	e = aM
	goto x
V:
	ct = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	h = ct
	goto W
X:
	if U <= 1073741823 {
		goto al
	}
	a7 = 0
	t = a7
	u = a7
	v = 309
	goto b
Y:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
an:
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
	J = af
	B = ag
	aU = b + 64
	aV = 2
	goto Z
aa:
	cz = m.Env.PyObject_GetAttr(m, s, a1)
	a = m.M
	c = cz
	goto ab
ac:
	a3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ah, cB)
	a = m.M
	if K == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		i = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a4 + 1
	i = K
	goto j
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto C
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a5, cD)
	a = m.M
	if cE != 0 {
		goto ap
	}
	l = d
	n = c
	o = C
	p = 312
	goto a
C:
	a6 = Fn1813(m, ah)
	a = m.M
	if a6 != 0 {
		i = a6
		goto j
	}
	l = d
	n = c
	o = C
	p = 312
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
al:
	a8 = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	a9 = 309
	L = 0
	if a8 == L {
		al = L
		am = L
		an = e
		ao = a9
		goto i
	}
	t = L
	u = L
	v = a9
	goto b
O:
	cI = m.Env.PyObject_GetAttr(m, i, bb)
	a = m.M
	f = cI
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cJ = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[150])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bg == 0 {
		goto aq
	}
	cL = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	D = cL
ar:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if D == 0 {
		goto as
	}
	if 1073741823 < V {
		goto E
	}
	bh = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if c != D {
		goto at
	}
	bk = 0
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		w = d
		x = c
		y = bl
		z = bk
		goto f
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	w = d
	x = c
	y = bn
	z = bk
	goto f
aq:
	cM = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	D = cM
	goto ar
G:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bu = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[144])))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[151])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if N == 0 {
		goto au
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		j = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bv + 1
	j = N
I:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = m.G21
	if cV == cW {
		goto av
	}
	bC = b + 68
	O = j
	F = 0
	bD = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bE = 0
	bF = Fn1802(m, O, bC, bD, bE)
	a = m.M
	if F == bE {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if bF != 0 {
		w = d
		x = c
		y = bF
		z = E
		goto f
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
as:
	if V <= 1073741823 {
		goto ax
	}
	t = d
	u = c
	v = 312
	goto b
at:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = d
		n = c
		o = C
		p = 315
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[152])))
	cP = m.Env.PyObject_GetOptionalAttr(m, d, cO, b+64)
	a = m.M
	if cP != 0 {
		goto ay
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
az:
	E = k
	goto G
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		E = bp
		goto G
	}
	W = k
	X = 315
	goto R
ax:
	bq = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	br = 312
	if bq != 0 {
		t = d
		u = c
		v = br
		goto b
	}
	al = d
	am = c
	an = f
	ao = br
	goto i
au:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto K
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bw, cT)
	a = m.M
	if cU != 0 {
		goto aA
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
K:
	bx = Fn1813(m, ai)
	a = m.M
	if bx != 0 {
		j = bx
		goto I
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
av:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = by + 1
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bz + 1
aC:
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
	bC = b + 64
	O = aj
	F = ak
	bD = 3
	goto aw
}
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, H, b, I, p, q, t, J, K, d, f, L, N, O, g, u int32
	var c, P, v, Q, w, R, h, S, T, U, x, y, V, i, j, W int32
	var z, X, A, Y, Z, k, B, l, r, C, D, n, o, E, F, G int32
	var e int32
	var aa int64
	_, _ = O, U
	s = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	I = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == s {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 40652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 95378
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+94797, b)
	a = m.M
a:
	G = m.G1
	Fn4859(m, G+40633, 377, G+1878)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	j = 0
	if i == j {
		r = j
		goto g
	}
	W = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[155])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if A == 0 {
		goto j
	}
	Y = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = Y
k:
	B = 0
	if k == B {
		r = B
		goto g
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto l
	}
	r = k
g:
	Fn4830(m, i)
	a = m.M
	Fn4830(m, r)
	a = m.M
	C = m.G1
	Fn4859(m, C+40633, 382, C+1878)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		e = j
		goto b
	}
	n = j
	o = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		e = n
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto b
n:
	V = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	i = V
	goto f
o:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if w == 0 {
		goto n
	}
	R = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	i = R
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = g
	goto c
e:
	J = m.G1
	K = Fn4959(m, l3, l1+l2<<2, b+64, b+76, l2, p, J+40652)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 40652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 95378
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+94797, b+32)
	a = m.M
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i
	n = l
	o = c
	goto m
j:
	Z = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = Z
	goto k
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4999(m, bO+75073, l3)
	a = m.M
m:
	ac = m.G1
	Fn4859(m, ac+75054, 599, ac+1878)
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
	Fn4859(m, bG+75054, g, bG+1878)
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
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[158])))
	if aU == ch {
		goto N
	}
	cj = m.G32
	if aU != cj {
		goto O
	}
N:
	ck = Fn5019(m, b, aV)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[159])))
	if aZ == cn {
		goto R
	}
	cp = m.G32
	if aZ != cp {
		goto S
	}
R:
	cq = Fn5019(m, b, a0)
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[160])))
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
	Fn4859(m, aQ+75054, 602, aQ+1878)
	a = m.M
	w = 0
	goto b
h:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G21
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
	d = Fn4845(m, y, aj, ak)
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
	bZ = m.G12
	if d == bZ {
		goto w
	}
	b0 = m.G11
	if d == b0 {
		goto w
	}
	b1 = m.G5
	if d != b1 {
		goto Y
	}
w:
	b2 = m.G12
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[161])))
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
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, ad, bV)
	a = m.M
	if bW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ae = Fn4855(m, K)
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
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[156])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 75073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, F+94797, c)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[156])))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[162])))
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
	cc = m.G21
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
	b = Fn4845(m, A, aG, aH)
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
	cd = m.G12
	if b == cd {
		goto D
	}
	ce = m.G11
	if b == ce {
		goto D
	}
	cf = m.G5
	if b != cf {
		goto ao
	}
D:
	cg = m.G12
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
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aA, b9)
	a = m.M
	if ca == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aB = Fn4855(m, Q)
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[163])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cy = m.G20
	if cx == cy {
		h = G
		goto as
	}
	a8 = Fn4995(m, G, cw)
	a = m.M
	if a8 == 0 {
		f = b
		g = a7
		goto a
	}
	h = a8
as:
	cz = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[164])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[163])))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = m.G20
	if cF == cG {
		l = H
		goto aw
	}
	bd = Fn4995(m, H, cE)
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
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[166])))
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
	B = Fn4996(m, c+32, 4, cJ+cK+45, bi<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bi)>>(uint(bl)%32))&bm|(bh<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bh)>>(uint(bl)%32))&bm))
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
	cL = m.G24
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	C = Fn4845(m, cM, c+28, -2147483647)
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
	Fn4891(m, C, bu, bu)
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
func Fn5662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	c3 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[168])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 13976
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, D+94797, b)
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
	Fn5477(m, b9+13971, 214, b9+3391)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 13976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 24961
	c0 = m.G10
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, O+94797, b+32)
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
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[169])))
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[170])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[171])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[172])))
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
	Fn5477(m, b0+13971, n, b0+3391)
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
	ci = Fn5627(m, l3, av, b+64, b+56, l2, C, ch+13976)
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
	cd = Fn5627(m, l3, av, b+64, b+56, l2, C, cc+13976)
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
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[169])))
	ad = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[170])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[173])))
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
	cH = m.G21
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
	r = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[174])))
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
	ag = m.G12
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
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aJ, cs)
	a = m.M
	if ct != 0 {
		goto as
	}
	n = 217
	goto c
G:
	aK = Fn5484(m, Y)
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
	cK = m.G67
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = m.G24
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
	ar = m.G11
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
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aQ, cA)
	a = m.M
	if cB == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	aR = Fn5484(m, ad)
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
	cP = m.G18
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
	cQ = m.G18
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
	cR = m.G18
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
func Fn6443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bJ, c, bK, N, O, aa, P, bL, bM, r, C, bN, bO, bP, D int32
	var ab, e, bQ, ac, bR, ad, bS, E, bT, bU, bV, ae, af, bW, j, ag int32
	var ah, ai, aj, bX, bY, F, b, ak, Q, al, am, an, bZ, ao, b0, ap int32
	var b1, b2, i, b3, aq, ar, b4, b5, b6, as, b7, at, b8, y, au, av int32
	var b9, ca, cb, cc, aw, ax, cd, ay, ce, az, cf, cg, k, aA, aB, aC int32
	var ch, ci, n, aD, R, aE, aF, aG, cj, ck, cl, cm, aH, aI, aJ, aK int32
	var aL, S, aM, cn, co, cp, cq, aN, aO, aP, aQ, T, cr, cs, v, aR int32
	var aS, aT, ct, cu, aU, aV, aW, U, aX, cv, aY, cw, aZ, cx, cy, l int32
	var a0, a1, a2, cz, cA, d, a3, V, a4, a5, a6, cB, cC, cD, cE, a7 int32
	var a8, a9, ba, cF, cG, w, bb, bc, cH, cI, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, W, cJ, cK, x, bo, bp, bq, cL, cM, br, s int32
	var z, A, bs, bt, bu, bv, X, bw, Y, G, H, bx, by, bz, bA, f int32
	var g, h, bB, o, p, q, I, J, K, bC, bD, t, u, bE, bF, L int32
	var bG, bH, bI, B int32
	var cN int64
	var cO float64
	_, _ = bP, bV
	Z = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	bK = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cN
	if l3 == Z {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 54270
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 95378
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+94797, c)
	a = m.M
b:
	bI = m.G1
	Fn6298(m, bI+54245, 420, bI+1266)
	a = m.M
	B = 0
e:
	m.G0 = c + 64
	return B
q:
	ag = 421
	if j != 0 {
		goto J
	}
	ah = 0
	f = ah
	g = ah
	h = ag
a:
	bB = m.G1
	Fn6298(m, bB+54245, h, bB+1266)
	a = m.M
	o = f
	p = g
	q = 0
c:
	if o == 0 {
		t = p
		u = q
		goto h
	}
	I = o
	J = p
	K = q
K:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		t = J
		u = K
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		t = J
		u = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = J
	u = K
h:
	if t == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if L == 0 {
		B = u
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		B = u
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		B = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = u
	goto e
L:
	bW = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	j = bW
	goto q
M:
	if r == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	bQ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[176])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ad == 0 {
		goto L
	}
	bS = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	j = bS
	goto q
o:
	if l2 != 1 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	e = D
	goto j
p:
	P = 0
	bL = m.G1
	bM = Fn6398(m, l3, l1+l2<<2, c+56, P, c+52, l2, N, bL+54270, P)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < P {
		goto M
	}
	if l2 != 0 {
		e = r
		goto j
	}
	if r != 0 {
		e = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 54270
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 95378
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+94797, c+32)
	a = m.M
	goto b
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	goto p
J:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
P:
	aj = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	F = 0
	b = m.Env.PyObject_VectorcallMethod(m, bY, c+56, int32(-2147483646), F)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto k
	}
	Q = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		am = Q
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto k
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if b == 0 {
		f = 0
		g = F
		h = ag
		goto a
	}
	bZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[179])))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ap == 0 {
		goto R
	}
	b1 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	i = b1
S:
	if i != 0 {
		goto T
	}
	f = b
	g = F
	h = 422
	goto a
R:
	b2 = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	i = b2
	goto S
T:
	b3 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[180])))
	if i != aq {
		goto U
	}
	y = 1
f:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if y == 0 {
		goto V
	}
	b9 = m.G12
	if b == b9 {
		goto s
	}
	ca = m.G11
	if b == ca {
		goto s
	}
	cb = m.G5
	if b != cb {
		goto W
	}
s:
	cc = m.G12
	bm = base.B2i32(b == cc)
X:
	if bm == 0 {
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
Y:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, cK, c+56, int32(-2147483647), W)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if x != 0 {
		goto Z
	}
	f = b
	g = W
	h = 425
	goto a
t:
	bx = 0
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		o = b
		p = bx
		q = by
		goto c
	}
	bA = m.G11
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	o = b
	p = bx
	q = bA
	goto c
g:
	I = b
	J = 0
	K = H
	goto K
l:
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
	H = G
	goto g
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if br != 1 {
		goto t
	}
	X = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= bw {
		H = X
		goto g
	}
	Y = bw
	G = X
	goto l
d:
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	f = b
	g = A
	h = z
	goto a
U:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G34
	if ar != b4 {
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b5&-6 != 8 {
		y = 0
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.B2i32(b8 == 11)
	goto f
ab:
	b6 = m.G33
	if ar == b6 {
		cO = *(*float64)(unsafe.Add(a, uint32(i)+8))
		y = base.F64_eq(cO, float64(11))
		goto f
	}
	as = 0
	b7 = m.Env.PyObject_RichCompare(m, i, aq, int32(2))
	a = m.M
	at = Fn6417(m, b7)
	a = m.M
	if as <= at {
		y = at
		goto f
	}
	s = i
	z = 422
	A = as
	goto d
V:
	cd = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[176])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if az == 0 {
		goto ac
	}
	cf = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	k = cf
ad:
	aA = 433
	if k == 0 {
		f = b
		g = F
		h = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
ae:
	aC = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	n = m.Env.PyObject_VectorcallMethod(m, ci, c+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	R = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		aF = R
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE
af:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n != 0 {
		goto ag
	}
	f = b
	g = 0
	h = aA
	goto a
W:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aw <= ax {
		bm = ax
		goto X
	}
	f = b
	g = aw
	h = 425
	goto a
ac:
	cg = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	k = cg
	goto ad
ag:
	cj = m.G12
	if n == cj {
		goto x
	}
	ck = m.G11
	if n == ck {
		goto x
	}
	cl = m.G5
	if n != cl {
		goto ah
	}
x:
	cm = m.G12
	aJ = base.B2i32(n == cm)
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if aJ == 0 {
		goto aj
	}
	S = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if aM < 1073741824 {
		Y = aM
		G = S
		goto l
	}
	H = S
	goto g
ah:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aH <= aI {
		aJ = aI
		goto ai
	}
	s = n
	z = 433
	A = aH
	goto d
aj:
	cn = m.G12
	if b == cn {
		goto z
	}
	co = m.G11
	if b == co {
		goto z
	}
	cp = m.G5
	if b != cp {
		goto ak
	}
z:
	cq = m.G12
	aP = base.B2i32(b == cq)
al:
	if aP == 0 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 1
am:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, cs, c+56, int32(-2147483647), T)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if v != 0 {
		goto an
	}
	f = b
	g = T
	h = 438
	goto a
ak:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aN <= aO {
		aP = aO
		goto al
	}
	f = b
	g = aN
	h = 438
	goto a
A:
	cv = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[176])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aZ == 0 {
		goto ao
	}
	cx = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	l = cx
ap:
	a0 = 442
	if l != 0 {
		goto aq
	}
	f = b
	g = 0
	h = a0
	goto a
an:
	aT = 0
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[182])))
	aU = m.Env.PySequence_Contains(m, v, cu)
	a = m.M
	if !(aT <= aU) {
		s = v
		z = 438
		A = aT
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if aU != 1 {
		goto A
	}
	U = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if aX < 1073741824 {
		Y = aX
		G = U
		goto l
	}
	H = U
	goto g
ao:
	cy = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	l = cy
	goto ap
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
ar:
	a2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	d = m.Env.PyObject_VectorcallMethod(m, cA, c+56, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto n
	}
	V = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		a5 = V
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4
as:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if d == 0 {
		f = b
		g = 0
		h = a0
		goto a
	}
	cB = m.G12
	if d == cB {
		goto D
	}
	cC = m.G11
	if d == cC {
		goto D
	}
	cD = m.G5
	if d != cD {
		goto at
	}
D:
	cE = m.G12
	a8 = base.B2i32(d == cE)
au:
	if a8 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
av:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	w = m.Env.PyObject_VectorcallMethod(m, cG, c+56, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if w != 0 {
		goto aw
	}
	f = b
	g = d
	h = 443
	goto a
at:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto au
	}
	f = b
	g = d
	h = 443
	goto a
E:
	bj = m.G12
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		o = b
		p = d
		q = bj
		goto c
	}
	bl = m.G12
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	o = b
	p = d
	q = bl
	goto c
aw:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[182])))
	bd = m.Env.PySequence_Contains(m, w, cI)
	a = m.M
	if !(0 <= bd) {
		s = w
		z = 443
		A = d
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if bd != 1 {
		goto E
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		o = b
		p = d
		q = bg
		goto c
	}
	bi = m.G11
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	o = b
	p = d
	q = bi
	goto c
Z:
	bq = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[184])))
	br = m.Env.PySequence_Contains(m, x, cM)
	a = m.M
	if bq <= br {
		goto aa
	}
	s = x
	z = 425
	A = bq
	goto d
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cC = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24961
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, J+94797, b)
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
	Fn6578(m, bx+79082, 319, bx+2443)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 24961
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, S+94797, b+32)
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
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[187])))
	ac = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[188])))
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
	L = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[189])))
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
	bG = Fn6669(m, l3, ag, b+64, b+56, l2, I, bF+79267)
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
	bB = Fn6669(m, l3, ag, b+64, b+56, l2, I, bA+79267)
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
	Fn6578(m, bo+79082, g, bo+2443)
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
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	g = 320
	goto a
r:
	at = Fn6571(m, ac)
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
	aH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[190])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[191])))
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
	bY = m.G12
	if d == bY {
		goto B
	}
	bZ = m.G11
	if d == bZ {
		goto B
	}
	b0 = m.G5
	if d != b0 {
		goto aj
	}
B:
	b1 = m.G12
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
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[190])))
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
	e = Fn6698(m, l, u)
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
	ca = m.G12
	if e == ca {
		goto E
	}
	cb = m.G11
	if e == cb {
		goto E
	}
	cc = m.G5
	if e != cc {
		goto an
	}
E:
	cd = m.G12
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
	aT = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[192])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[192])))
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
	f = Fn6698(m, n, w)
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
	cm = m.G12
	if f == cm {
		goto I
	}
	cn = m.G11
	if f == cn {
		goto I
	}
	co = m.G5
	if f != co {
		goto aw
	}
I:
	cp = m.G12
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[193])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[193])))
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
	p = Fn6698(m, o, y)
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
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b7, b, ap, E, aq, X, ar, Y, as, Z, at, b8, b9, aa, au int32
	var ab, av, ac, aw, F, ca, cb, cc, cd, ce, ax, ay, ad, ae, cf, af int32
	var ag, p, q, cg, ch, ci, cj, az, aA, ah, aB, d, ck, ai, cl, r int32
	var aC, aD, cm, cn, co, aE, i, aF, aG, aH, cp, aI, cq, cr, cs, aJ int32
	var aK, G, aL, ct, aM, cu, aN, aO, aP, s, aQ, cv, cw, aR, c, aS int32
	var aT, aU, cx, cy, aV, aW, H, aX, cz, aY, aj, aZ, a0, t, cA, cB int32
	var cC, cD, a1, a2, a3, cE, cF, cG, I, a4, ak, a5, al, a6, a7, u int32
	var v, a8, a9, e, ba, bb, cH, am, f, w, cI, cJ, bc, bd, be, bf int32
	var bg, g, h, bh, cK, cL, J, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var K, L, br, bs, bt, bu, bv, bw, bx, cM, by, bz, cN, cO, cP, an int32
	var x, y, bA, bB, bC, bD, N, bE, bF, bG, bH, j, k, bI, bJ, bK int32
	var bL, bM, O, P, bN, bO, l, n, o, bP, z, A, B, bQ, bR, bS int32
	var bT, Q, bU, bV, R, bW, bX, S, bY, bZ, C, T, cQ, cR, cS, U int32
	var b0, b1, V, b2, b3, W, b4, b5, b6, D int32
	var cT, cU int64
	_, _, _, _, _ = cc, cD, cG, cP, cS
	ao = 0
	b7 = m.G0
	b = b7 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ap = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	if l3 == ao {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto r
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 24961
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+94797, b+48)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	b6 = m.G1
	Fn6578(m, b6+79575, 523, b6+2443)
	a = m.M
	D = 0
e:
	m.G0 = b + 144
	return D
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T + 24961
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+94797, b+80)
	a = m.M
	goto c
Q:
	C = q + 2
	goto b
R:
	C = q + 3
	goto b
S:
	C = l2 + ae
	goto b
f:
	aA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[187])))
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[188])))
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ai, cl)
	a = m.M
	if r == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		i = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
	i = r
u:
	aF = m.Env.PyObject_IsInstance(m, ah, i)
	a = m.M
	if aF != -1 {
		goto U
	}
	j = i
	k = 525
g:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		O = k
		P = bI
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		l = k
		n = bI
		o = 0
		goto a
	}
	bL = j
	bM = k
V:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	O = bM
	P = 0
l:
	l = O
	n = P
	o = 0
a:
	bP = m.G1
	Fn6578(m, bP+79575, l, bP+2443)
	a = m.M
	z = 0
	A = n
	B = o
W:
	if B == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		D = z
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		D = z
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		D = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = z
	goto e
v:
	ax = 3
	ay = l2 & ax
	if ay == ax {
		ag = l2
		goto X
	}
	ad = b + 112 + l2<<2
	ae = 0
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cf == 0 {
		goto S
	}
	af = ae + 1
	if ay^af != 3 {
		ad = ad + 4
		ae = af
		goto Y
	}
	ag = l2 + af
X:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 112 + ag<<2
	q = ag
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if cg == 0 {
		C = q
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ch != 0 {
		goto aa
	}
	C = q + 1
	goto b
N:
	cd = m.G1
	ce = Fn6669(m, l3, aq, b+128, b+112, l2, E, cd+79599)
	a = m.M
	if ce < 0 {
		goto c
	}
	goto v
r:
	if l2 != 3 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	goto f
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	b8 = m.G1
	b9 = Fn6669(m, l3, aq, b+128, b+112, l2, E, b8+79599)
	a = m.M
	if b9 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto s
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto t
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ci == 0 {
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cj == 0 {
		goto R
	}
	az = q + 4
	if az != 3 {
		p = p + 16
		q = az
		goto Z
	}
	goto f
w:
	bO = 0
	l = 525
	n = bO
	o = bO
	goto a
T:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ah
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aD, cn)
	a = m.M
	if co == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aE = Fn6571(m, ai)
	a = m.M
	if aE == 0 {
		goto w
	}
	i = aE
	goto u
x:
	l = 529
	n = bN
	o = 0
	goto a
U:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aF == 0 {
		goto ai
	}
	cp = m.G9
	aI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aI {
		goto aj
	}
	cq = m.G9
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[196])))
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = 0
	G = m.Env.PyObject_VectorcallMethod(m, cs, b+128, int32(-2147483644), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto z
	}
	ct = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = aM
	if aM != 0 {
		goto z
	}
	cu = m.G9
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	if G != 0 {
		goto ak
	}
	l = 527
	n = aK
	o = 0
	goto a
A:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if y == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	N = 0
	bE = 529
	if x == N {
		O = bE
		P = N
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		O = bE
		P = N
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	bH = 529
	if bG != 0 {
		l = bH
		n = N
		o = 0
		goto a
	}
	bL = x
	bM = bH
	goto V
C:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cM = Fn6689(m)
	a = m.M
	if cM != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	by = m.G1
	if f != 0 {
		goto am
	}
	bz = 24961
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + bz
	cN = m.G24
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, by+48057, b+32)
	a = m.M
al:
	an = 0
	if f == an {
		bN = an
		goto x
	}
	x = 0
	y = an
	goto A
h:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		bu = br
		goto ao
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	bu = bt
ao:
	z = bu
	A = L
	B = K
	goto W
E:
	K = bq
	L = bp
	goto h
F:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	bp = bn
	bq = bo
	goto E
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aR = 0
	c = m.Env.PyObject_VectorcallMethod(m, cw, b+128, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if c == 0 {
		bN = aR
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G31
	if aU == cx {
		goto aq
	}
	cy = m.G30
	if aU != cy {
		goto ar
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != 2 {
		t = aV
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		aY = aW
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cz
as:
	aj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aZ <= 1073741823 {
		al = aj
		a6 = H
		a7 = aZ
		goto I
	}
	u = aj
	v = H
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		g = u
		h = v
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		be = c
		bf = u
		bg = v
		goto K
	}
	g = u
	h = v
i:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	J = m.Env.PyObject_VectorcallMethod(m, cL, b+128, int32(-2147483644), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if J != 0 {
		goto au
	}
	l = 530
	n = g
	o = h
	goto a
ak:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		K = aN
		L = aN
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	s = 0
	if aP == s {
		bm = G
		bn = s
		bo = s
		goto F
	}
	K = s
	L = s
	goto h
K:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	g = bf
	h = bg
	goto i
ar:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto av
	}
	j = c
	k = 529
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
	u = al
	v = a6
	goto J
aw:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= a5 {
		u = ak
		v = I
		goto J
	}
	al = ak
	a6 = I
	a7 = a5
	goto I
H:
	if t < 3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cA = m.G1
	cB = m.G24
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+94881, b)
	a = m.M
	j = c
	k = 529
	goto g
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 2 {
		goto aw
	}
	t = a0
	goto H
ay:
	a1 = 529
	if t < 0 {
		j = c
		k = a1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	a2 = m.G1
	if t == 1 {
		goto az
	}
	a3 = 24961
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	cE = m.G24
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, a2+48057, b+16)
	a = m.M
	j = c
	k = a1
	goto g
az:
	a3 = 95378
	goto aA
av:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cH)+112))
	f = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if f == 0 {
		bv = 0
		goto C
	}
	w = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		bv = 1
		goto C
	}
	cI = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cJ = Fn6684(m, cI, 2)
	a = m.M
	if !(0 <= cJ) {
		x = e
		y = w
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		g = w
		h = f
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		g = w
		h = f
		goto i
	}
	be = e
	bf = w
	bg = f
	goto K
au:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		bp = g
		bq = h
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		K = h
		L = g
		goto h
	}
	bm = J
	bn = g
	bo = h
	goto F
am:
	bz = 95378
	goto an
}
func Fn8010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bR, b, ak, R, S, al, T, am, U, an, bS, bT, ao, bU, z int32
	var ap, V, aq, bV, A, ar, W, bW, B, bX, bY, bZ, C, as, at, D int32
	var au, av, E, aw, X, Y, Z, ax, b0, F, ay, aa, b1, G, az, H int32
	var I, aA, b2, b3, ab, b4, q, aB, l, b5, aC, aD, aE, b6, b7, b8 int32
	var J, aF, aG, K, aH, aI, aJ, aK, b9, ca, cb, aL, e, cc, aM, cd int32
	var aN, ce, cf, c, aO, aP, aQ, cg, ac, ch, r, aR, aS, ci, cj, ck int32
	var aT, f, cl, aU, cm, aV, cn, co, g, aW, aX, cp, cq, ad, ae, aY int32
	var aZ, a0, a1, a2, s, n, a3, i, a4, a5, a6, a7, a8, cr, af, cs int32
	var t, a9, ba, ct, cu, cv, bb, h, cw, bc, cx, bd, cy, cz, o, be int32
	var bf, cA, cB, ag, ah, bg, bh, bi, bj, u, bk, p, bl, d, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, cC, cD, L, bv, bw, bx, by, bz, bA int32
	var bB, ai, N, aj, bC, bD, v, w, bE, bF, bG, bH, j, bI, bJ, bK int32
	var k, O, bL, bM, P, bN, bO, Q, bP, bQ, x int32
	var cE, cF int64
	_, _, _ = bZ, b5, b8
	y = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	if l3 == y {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10865
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Q
	}
	aC = l + 7248
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 1 {
		goto S
	}
	aD = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if l2 < 1 {
		goto U
	}
	aE = l + 24961
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+94797, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	aJ = m.G1
	Fn7941(m, aJ+10829, 97, aJ+1111)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		x = k
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		x = k
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		x = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = k
	goto d
b:
	if j == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bK = m.G1
	Fn7941(m, bK+10829, 98, bK+1111)
	a = m.M
	k = 0
	goto a
v:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if v == 0 {
		j = w
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		j = w
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		j = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = w
	goto b
x:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if c == 0 {
		j = aj
		goto b
	}
	v = 0
	w = aj
	goto v
l:
	N = ai
	aj = 0
	goto x
z:
	v = bB
	w = 0
	goto v
m:
	bB = 0
	goto z
n:
	bA = m.G1
	Fn7941(m, bA+10829, 98, bA+1111)
	a = m.M
	k = 0
	goto a
o:
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[205])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aN == 0 {
		goto W
	}
	ce = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	c = ce
X:
	if c == 0 {
		ai = e
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aQ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[203])))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[204])))
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ac, ch)
	a = m.M
	if r == 0 {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		f = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
	f = r
B:
	cl = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[206])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aV == 0 {
		goto Z
	}
	cn = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, f, aU)
	a = m.M
	g = cn
aa:
	if g == 0 {
		bB = f
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G21
	if cp == cq {
		goto ab
	}
	a2 = b + 68
	s = g
	n = 0
	a3 = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = Fn7938(m, s, a2, a3)
	a = m.M
	if n == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if i == 0 {
		goto m
	}
	a8 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[203])))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[204])))
	cs = *(*int32)(unsafe.Add(a, uint32(af)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cr, af, cs)
	a = m.M
	if t == 0 {
		goto ad
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		h = t
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	h = t
E:
	cw = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[207])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if bd == 0 {
		goto ae
	}
	cy = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, h, bc)
	a = m.M
	o = cy
af:
	if o == 0 {
		N = i
		aj = h
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G21
	if cA == cB {
		goto ag
	}
	u = c
	bk = b + 68
	p = 0
	bl = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d = Fn7938(m, u, bk, bl)
	a = m.M
	if p == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if d == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	L = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if L != 0 {
		goto aj
	}
	bx = m.G1
	Fn7941(m, bx+10829, 99, bx+1111)
	a = m.M
aj:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		k = L
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		k = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = L
	goto a
ak:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto al
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aK, ca)
	a = m.M
	if cb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aL = Fn7947(m, ab)
	a = m.M
	if aL == 0 {
		goto n
	}
	e = aL
	goto o
e:
	aA = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[203])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[204])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ab, b4)
	a = m.M
	if q == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
	e = q
	goto o
r:
	switch l2 + -1 {
	case 0:
		X = y
		Y = 0
		goto K
	case 1:
		av = y
		goto L
	case 2:
		goto am
	default:
		goto P
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
s:
	bS = m.G1
	bT = Fn7981(m, l3, l1+l2<<2, b+64, b+80, l2, R, bS+10865)
	a = m.M
	if bT < 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao != 0 {
		V = ao
		goto an
	}
	bU = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[201])))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ap + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	V = z
an:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		W = aq
		goto ap
	}
	bV = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[202])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	W = A
ap:
	if l2 != 0 {
		H = W
		I = V
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW != 0 {
		H = W
		I = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 10865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+94797, b+32)
	a = m.M
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto t
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto u
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Y != 0 {
		aa = Y
		goto av
	}
	b0 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[201])))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	aa = F
av:
	if X != 0 {
		H = X
		I = aa
		goto e
	}
	b1 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[202])))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = G
	I = aa
	goto e
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	X = av
	Y = E
	goto K
am:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	av = D
	goto L
Q:
	aC = l + 7675
	goto R
S:
	aD = 1
	goto T
U:
	aE = l + 95378
	goto V
W:
	cf = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	c = cf
	goto X
Y:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aA
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aS, cj)
	a = m.M
	if ck == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aT = Fn7947(m, ac)
	a = m.M
	if aT == 0 {
		goto m
	}
	f = aT
	goto B
Z:
	co = m.Env.PyObject_GetAttr(m, f, aU)
	a = m.M
	g = co
	goto aa
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
aB:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
aC:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto M
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	a2 = b + 64
	s = ad
	n = ae
	a3 = 2
	goto ac
ad:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aD
	}
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ba, cu)
	a = m.M
	if cv == 0 {
		ai = i
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bb = Fn7947(m, af)
	a = m.M
	if bb == 0 {
		ai = i
		goto l
	}
	h = bb
	goto E
ae:
	cz = m.Env.PyObject_GetAttr(m, h, bc)
	a = m.M
	o = cz
	goto af
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bg + 1
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	u = ag
	bk = b + 64
	p = ah
	bl = 3
	goto ah
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, ah, bT, I, ai, W, aj, X, ak, bU, bV, Y, al, Z, am int32
	var J, bW, bX, bY, bZ, b0, an, aa, ab, ao, b1, ap, aq, ac, q, r int32
	var b2, b3, b4, b5, ar, b6, as, d, c, b7, at, b8, b9, n, au, av int32
	var aw, ax, ay, az, aA, ca, cb, aB, ad, aC, cc, cd, aD, ce, aE, cf int32
	var aF, cg, ch, o, aG, aH, aI, aJ, aK, ci, cj, aL, K, aM, aN, aO int32
	var aP, aQ, ck, cl, aR, aS, aT, aU, e, aV, cm, ae, cn, w, aW, aX int32
	var co, cp, cq, aY, i, aZ, cr, cs, a0, x, a1, a2, ct, cu, af, ag int32
	var a3, a4, a5, a6, a7, y, s, a8, j, a9, ba, bb, bc, bd, be, l int32
	var bf, bg, cv, bh, cw, bi, cx, cy, p, bj, cz, bk, bl, bm, bn, t int32
	var u, cA, bo, cB, bp, cC, cD, k, bq, br, bs, bt, cE, cF, cG, cH int32
	var L, bu, bv, bw, bx, by, bz, z, A, v, B, C, bA, bB, N, O int32
	var P, Q, bC, bD, f, g, h, bE, D, E, F, bF, bG, bH, bI, R int32
	var bJ, bK, S, bL, bM, G, T, cI, cJ, cK, U, bN, bO, V, bP, bQ int32
	var bR, H int32
	var cL int64
	_, _ = bY, cK
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	cL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	if l3 == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 47603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24961
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, J+94797, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	bR = m.G1
	Fn8063(m, bR+47553, 1628, bR+1558)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 47603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, T+94797, b+32)
	a = m.M
	goto d
L:
	G = q + 2
	goto b
M:
	G = q + 3
	goto b
g:
	b6 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[211])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if at == 0 {
		goto N
	}
	b8 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = b8
O:
	if n != 0 {
		goto P
	}
	au = 0
	f = au
	g = au
	h = 1637
a:
	bE = m.G1
	Fn8063(m, bE+47553, h, bE+1558)
	a = m.M
	D = f
	E = g
	F = 0
Q:
	if D == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		H = F
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		H = F
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		H = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = F
	goto f
r:
	an = (2 - l2) & 3
	if an == 0 {
		ac = l2
		goto R
	}
	aa = l2
	ab = b + 72 + l2<<2
	ao = an
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b1 == 0 {
		G = aa
		goto b
	}
	ap = aa + 1
	aq = ao + -1
	if aq != 0 {
		aa = ap
		ab = ab + 4
		ao = aq
		goto S
	}
	ac = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ac
	r = b + 72 + ac<<2
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 == 0 {
		G = q
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b3 != 0 {
		goto U
	}
	G = q + 1
	goto b
I:
	bZ = m.G1
	b0 = Fn8248(m, l3, ai, b+56, b+72, l2, I, bZ+47603)
	a = m.M
	if b0 < 0 {
		goto d
	}
	goto r
p:
	if l2 != 2 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bU = m.G1
	bV = Fn8248(m, l3, ai, b+56, b+72, l2, I, bU+47603)
	a = m.M
	if bV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto q
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b4 == 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b5 == 0 {
		goto M
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto T
	}
	goto g
N:
	b9 = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = b9
	goto O
P:
	av = 0
	aw = m.Env.PySequence_Contains(m, n, d)
	a = m.M
	if av <= aw {
		goto Z
	}
	ax = 0
	z = ax
	A = ax
	v = n
	B = av
	C = 1637
m:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if B == 0 {
		f = z
		g = A
		h = C
		goto a
	}
	N = z
	O = A
	P = B
	Q = C
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		f = N
		g = O
		h = Q
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		f = N
		g = O
		h = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = N
	g = O
	h = Q
	goto a
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aA = 0
	if aw != 0 {
		t = aA
		u = aA
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+87)))
	if cb&1 == 0 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
ac:
	ad = 0
	aC = 1640
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[212])))
	aD = Fn8341(m, cd, d)
	a = m.M
	if aD < ad {
		f = d
		g = ad
		h = aC
		goto a
	}
	if aD == 0 {
		goto u
	}
	ce = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[213])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aF == 0 {
		goto ad
	}
	cg = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	o = cg
ae:
	if o == 0 {
		f = d
		g = ad
		h = aC
		goto a
	}
	aG = 0
	aH = Fn8294(m, d, o)
	a = m.M
	if aG <= aH {
		goto af
	}
	z = d
	A = 0
	v = o
	B = aG
	C = 1640
	goto m
n:
	f = e
	g = 0
	h = 1644
	goto a
v:
	z = by
	A = bw
	v = bx
	B = 0
	C = bz
	goto m
h:
	cA = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[211])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bp == 0 {
		goto ag
	}
	cC = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	k = cC
ah:
	if k != 0 {
		goto ai
	}
	f = u
	g = t
	h = 1646
	goto a
c:
	aV = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[214])))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[215])))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ae, cn)
	a = m.M
	if w == 0 {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		i = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + 1
	i = w
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a0 = 0
	x = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483646), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if x != 0 {
		goto al
	}
	N = e
	O = a0
	P = i
	Q = 1644
	goto aa
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aR = 0
	aS = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483646), aR)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if aS != 0 {
		e = aS
		goto c
	}
	f = 0
	g = aR
	h = 1643
	goto a
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aL = 0
	K = m.Env.PyObject_VectorcallMethod(m, cj, b+56, int32(-2147483646), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if K != 0 {
		goto ao
	}
	f = d
	g = aL
	h = 1641
	goto a
ad:
	ch = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	o = ch
	goto ae
af:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aH != 0 {
		e = d
		goto c
	}
	goto u
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		e = d
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		e = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = d
	goto c
aj:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ap
	}
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aX, cp)
	a = m.M
	if cq == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn8070(m, ae)
	a = m.M
	if aY == 0 {
		goto n
	}
	i = aY
	goto w
al:
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cu = m.G21
	if ct == cu {
		goto aq
	}
	a7 = b + 60
	y = i
	s = 0
	a8 = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	j = Fn8056(m, y, a7, a8)
	a = m.M
	if s == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j == 0 {
		goto n
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto as
	}
	f = e
	g = j
	h = 1645
	goto a
aq:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a3 + 1
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a7 = b + 56
	y = af
	s = ag
	a8 = 2
	goto ar
as:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + 1
av:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	cv = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[211])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bi == 0 {
		goto ax
	}
	cx = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	p = cx
ay:
	bj = 1645
	if p == 0 {
		bw = j
		bx = l
		by = e
		bz = bj
		goto v
	}
	cz = m.Env.PyObject_SetItem(m, p, d, l)
	a = m.M
	if 0 <= cz {
		goto az
	}
	z = e
	A = j
	v = l
	B = p
	C = bj
	goto m
ax:
	cy = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	p = cy
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		t = j
		u = e
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		t = j
		u = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = j
	u = e
	goto h
ag:
	cD = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	k = cD
	goto ah
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto F
	}
	cE = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	L = cE
G:
	if L != 0 {
		goto aA
	}
	bw = t
	bx = k
	by = u
	bz = 1646
	goto v
F:
	if br == 0 {
		goto aB
	}
	cF = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cF != 0 {
		cG = Fn8423(m, k, d)
		a = m.M
		L = cG
		goto G
	}
aB:
	cH = Fn8424(m, k, d)
	a = m.M
	L = cH
	goto G
aA:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	D = u
	E = t
	F = L
	goto Q
}
func Fn8987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b0, b, ai, b1, N, b2, s, aj, ak, b3, b4, b5, al, c, am, b6 int32
	var O, b7, t, an, ao, b8, b9, ca, ap, l, cb, cc, P, Q, aq, ar int32
	var as, at, u, n, au, av, cd, ce, G, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, cf, R, cg, v, aF, aG, ch, ci, cj, aH, S, aI, aJ, e int32
	var ck, aK, cl, aL, cm, cn, aM, co, cp, cq, cr, aN, aO, d, aP, aQ int32
	var aR, cs, T, ct, w, aS, aT, cu, cv, cw, aU, f, cx, cy, U, V int32
	var aV, aW, aX, aY, x, o, aZ, a0, y, a1, a2, a3, a4, a5, W, cz int32
	var a6, H, X, cA, cB, cC, a7, a8, cD, cE, z, a9, ba, bb, bc, bd int32
	var cF, Y, cG, A, be, bf, cH, cI, cJ, bg, g, cK, cL, Z, aa, bh int32
	var bi, bj, bk, B, p, bl, bm, cM, cN, k, bn, bo, bp, bq, br, bs int32
	var bt, cO, ab, cP, C, bu, bv, cQ, cR, cS, bw, h, cT, cU, ac, ad int32
	var bx, by, bz, bA, D, q, bB, bC, E, bD, bE, bF, bG, bH, ae, cV int32
	var bI, I, af, cW, cX, cY, bJ, bK, cZ, c0, F, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, i, j, bT, J, K, bU, bV, ag, bW, bX, r, bY, ah int32
	var bZ, L int32
	b0 = m.G0
	b = b0 - 16
	m.G0 = b
	ai = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[219])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[220])))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b1, N, b2)
	a = m.M
	if s == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		c = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	c = s
k:
	am = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[219])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[221])))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b6, O, b7)
	a = m.M
	if t == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	l = t
l:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G21
	if cb == cc {
		goto P
	}
	u = c
	n = 0
	au = b + 4
	av = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	G = Fn8842(m, u, au, av)
	a = m.M
	if n == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if G == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	aE = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[219])))
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[223])))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cf, R, cg)
	a = m.M
	if v == 0 {
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		e = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aF + 1
	e = v
p:
	ck = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[224])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	if aL == 0 {
		goto S
	}
	cm = m.G1
	cn = m.Env.Py_EnterRecursiveCall(m, cm+12646)
	a = m.M
	if cn != 0 {
		goto e
	}
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		d = aM
		goto q
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co != 0 {
		goto e
	}
	cp = m.G1
	cq = m.G14
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+45831)
	a = m.M
e:
	ag = 337
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		r = ag
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		r = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = ag
b:
	bY = m.G1
	Fn8838(m, bY+7562, r, bY+3178)
	a = m.M
T:
	L = 0
f:
	m.G0 = b + 16
	return L
g:
	bZ = m.G1
	Fn8838(m, bZ+7562, ah, bZ+3178)
	a = m.M
	goto T
d:
	ah = 335
	goto g
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto U
	}
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, ak, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	al = Fn8858(m, N)
	a = m.M
	if al == 0 {
		goto d
	}
	c = al
	goto k
r:
	S = 335
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		r = S
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		r = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = S
	goto b
O:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto V
	}
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, ao, b9)
	a = m.M
	if ca == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ap = Fn8858(m, O)
	a = m.M
	if ap == 0 {
		goto r
	}
	l = ap
	goto l
P:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
W:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
X:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	u = P
	n = Q
	au = b
	av = 3
	goto Q
R:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto t
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aG, ci)
	a = m.M
	if cj != 0 {
		goto Y
	}
	ah = 337
	goto g
t:
	aH = Fn8858(m, R)
	a = m.M
	if aH != 0 {
		e = aH
		goto p
	}
	ah = 337
	goto g
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
q:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aR = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[219])))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[225])))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cs, T, ct)
	a = m.M
	if w == 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		f = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
	f = w
v:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G21
	if cx == cy {
		goto aa
	}
	x = f
	o = 0
	aZ = b + 4
	a0 = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = Fn8842(m, x, aZ, a0)
	a = m.M
	if o == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	a5 = 338
	if y == 0 {
		i = a5
		j = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	a6 = b | 4
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[227])))
	X = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
	if X != cA {
		goto ac
	}
	a7 = 24
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(H+a7)))
	if a8 == 0 {
		goto x
	}
	cD = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a6, -2147483645, 0)
	a = m.M
	z = cD
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if z == 0 {
		i = a5
		j = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bd = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[219])))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[229])))
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cF, Y, cG)
	a = m.M
	if A == 0 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		g = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	g = A
A:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G21
	if cK == cL {
		goto ag
	}
	B = g
	p = 0
	bl = b + 4
	bm = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	k = Fn8842(m, B, bl, bm)
	a = m.M
	if p == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if k != 0 {
		goto ai
	}
	i = 340
	j = d
a:
	bT = m.G1
	Fn8838(m, bT+7562, i, bT+3178)
	a = m.M
	J = 0
	K = j
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		L = J
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		L = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = J
	goto f
S:
	aN = 0
	aO = m.Env.PyObject_Call(m, e, aK, aN)
	a = m.M
	if aO == aN {
		goto e
	}
	d = aO
	goto q
Z:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aT, cv)
	a = m.M
	if cw == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn8858(m, T)
	a = m.M
	if aU != 0 {
		f = aU
		goto v
	}
al:
	i = 338
	j = d
	goto a
aa:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
am:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	x = U
	o = V
	aZ = b
	a0 = 2
	goto ab
x:
	cE = m.Env.PyObject_VectorcallDict(m, H, a6, int32(-2147483645), int32(0))
	a = m.M
	z = cE
	goto ae
ac:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if cB&8 == 0 {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)+28))
	a7 = cC
	goto ad
af:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto D
	}
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bf, cI)
	a = m.M
	if cJ != 0 {
		goto ao
	}
	i = 340
	j = d
	goto a
D:
	bg = Fn8858(m, Y)
	a = m.M
	if bg != 0 {
		g = bg
		goto A
	}
	i = 340
	j = d
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	B = Z
	p = aa
	bl = b
	bm = 2
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bt = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[219])))
	ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[231])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ab, cP)
	a = m.M
	if C == 0 {
		goto ar
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		h = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
	h = C
G:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G21
	if cT == cU {
		goto as
	}
	D = h
	q = 0
	bB = b + 4
	bC = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	E = Fn8842(m, D, bB, bC)
	a = m.M
	if q == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bH = 341
	if E != 0 {
		goto au
	}
	i = bH
	j = k
	goto a
I:
	i = 341
	j = k
	goto a
ar:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto av
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bv, cR)
	a = m.M
	if cS == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bw = Fn8858(m, ab)
	a = m.M
	if bw == 0 {
		goto I
	}
	h = bw
	goto G
as:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aw:
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	D = ac
	q = ad
	bB = b
	bC = 2
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	ae = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	bI = b | 4
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[227])))
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[228])))
	if af != cW {
		goto ay
	}
	bJ = 24
az:
	bK = *(*int32)(unsafe.Add(a, uint32(I+bJ)))
	if bK == 0 {
		goto K
	}
	cZ = m.T0[bK].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, bI, -2147483645, 0)
	a = m.M
	F = cZ
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if F != 0 {
		goto aB
	}
	i = bH
	j = k
	goto a
K:
	c0 = m.Env.PyObject_VectorcallDict(m, I, bI, int32(-2147483645), int32(0))
	a = m.M
	F = c0
	goto aA
ay:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cX&8 == 0 {
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)+28))
	bJ = cY
	goto az
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		bS = bP
		goto aC
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	bS = bR
aC:
	J = bS
	K = k
	goto aj
}
func Fn9014(m *base.Module) int32 {
	a := m.M
	var am, b, F, c, A, an, ao, ap, aq, ar, G, v, as, at, au, av int32
	var aw, ax, H, q, ay, az, aA, aB, aC, aD, aE, I, h, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, J, i, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, K, d, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, L, l, be, bf, bg, bh, bi, bj, bk, bl, N, e int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, O, j, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, P, n, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, Q, o, bQ, bR, bS, bT, bU, bV, bW, bX, R, f, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, S, r, cb, cc, cd int32
	var ce, cf, cg, ch, T, g, ci, cj, U, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, V, w, ct, cu, cv, cw, cx, cy, W, x, cz, cA, cB, cC int32
	var cD, cE, X, y, cF, cG, cH, cI, cJ, cK, Y, z, cL, cM, cN, cO int32
	var cP, cQ, Z, s, cR, cS, cT, cU, cV, cW, cX, aa, p, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, ab, t, c6, c7, c8, c9, da, db, dc, ac, ad int32
	var C, dd, de, df, dg, ae, u, dh, di, dj, dk, dl, dm, dn, af, k int32
	var do, dp, dq, dr, ds, dt, du, dv, ag, ah, ai, D, aj, E, ak, al int32
	var B int32
	var dw int64
	am = m.G0
	b = am - 144
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		B = F
		goto b
	}
	A = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	G = Fn9036(m, b+92, b+96, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[241])))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242])))
	H = Fn9036(m, b+88, b+96, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[243]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248])))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	I = Fn9036(m, b+84, b+96, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	J = Fn9036(m, b+80, b+96, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	K = Fn9036(m, b+76, b+96, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	L = Fn9036(m, b+72, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[234])))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	N = Fn9036(m, b+68, b+96, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281]))) = N
	if N == 0 {
		goto a
	}
	e = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	O = Fn9036(m, b+64, b+96, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	P = Fn9036(m, b+60, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[297])))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	Q = Fn9036(m, b+56, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[304])))
	R = Fn9036(m, b+52, b+96, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[305]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	S = Fn9036(m, b+48, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[234])))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[315])))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[316])))
	T = Fn9036(m, b+44, b+96, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[317]))) = T
	if T == 0 {
		goto a
	}
	g = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	V = Fn9036(m, b+40, b+96, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[274])))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[329])))
	W = Fn9036(m, b+36, b+96, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[330]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[279])))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[332])))
	X = Fn9036(m, b+32, b+96, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[333]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[234])))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[293])))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[335])))
	Y = Fn9036(m, b+28, b+96, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[336]))) = Y
	if Y == 0 {
		goto a
	}
	z = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[234])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[297])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[338])))
	Z = Fn9036(m, b+24, b+96, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[339]))) = Z
	if Z == 0 {
		goto a
	}
	s = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[262])))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[341])))
	aa = Fn9036(m, b+20, b+96, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[342]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[347])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[348])))
	ab = Fn9036(m, b+16, b+96, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[349]))) = ab
	if ab == 0 {
		goto a
	}
	t = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[352])))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[353])))
	ac = Fn9036(m, b+12, b+96, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[354]))) = ac
	if ac == 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	C = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[234])))
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[356])))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[357])))
	ae = Fn9036(m, b+8, b+96, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[358]))) = ae
	if ae == ad {
		goto a
	}
	u = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[363])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[364])))
	af = Fn9036(m, b+4, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[365]))) = af
	if af == 0 {
		goto a
	}
	k = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dq
	dw = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dw
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[370])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[371])))
	ag = Fn9036(m, b, b+96, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[372]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		B = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = 0
	if ai == D {
		al = D
		goto c
	}
	B = D
b:
	m.G0 = b + 144
	return B
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		B = F
		goto b
	}
	E = -1
	ak = aj + E
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		B = E
		goto b
	}
	al = E
	goto c
}
func Fn9553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bz, b, bA, L, N, ab, bB, bC, p, D, bD, bE, bF, E, ac int32
	var e, O, ad, P, bG, bH, F, bI, bJ, bK, ae, af, ag, q, bL, bM int32
	var l, ah, ai, aj, bN, ak, bO, bP, bQ, bR, i, al, am, bS, bT, d int32
	var f, an, ao, ap, aq, ar, bU, Q, bV, x, as, at, au, R, av, aw int32
	var bW, bX, bY, G, ax, ay, az, aA, bZ, b0, b1, aB, b2, b3, b4, aC int32
	var n, b5, aD, b6, aE, b7, b8, g, aF, aG, aH, aI, b9, ca, y, aJ int32
	var aK, cb, cc, S, T, aL, aM, aN, aO, z, aP, t, aQ, c, aR, aS int32
	var aT, aU, aV, aW, cd, ce, cf, cg, aX, aY, r, aZ, a0, ch, U, ci int32
	var A, a1, a2, cj, ck, cl, a3, a4, a5, a6, a7, a8, u, a9, ba, H int32
	var V, cm, cn, co, bb, bc, cp, cq, v, bd, be, cr, cs, o, bf, bg int32
	var B, bh, bi, bj, bk, I, W, bl, bm, bn, X, J, bo, Y, bp, bq int32
	var br, Z, j, k, h, bs, bt, w, s, bu, bv, K, bw, bx, by, C int32
	var ct int64
	_, _, _, _ = bF, bK, bR, b1
	aa = 0
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	bA = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if l3 == aa {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 52325
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 95378
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+94797, b+32)
	a = m.M
c:
	by = m.G1
	Fn9497(m, by+52303, 110, by+4169)
	a = m.M
	C = 0
e:
	m.G0 = b + 112
	return C
f:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		C = s
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		C = s
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		C = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = s
	goto e
a:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	w = j
	s = k
	goto f
o:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	br = m.G1
	Fn9497(m, br+52303, bo, br+4169)
	a = m.M
	Z = 0
	if Y == Z {
		w = X
		s = Z
		goto f
	}
	j = X
	k = Z
	h = Y
	goto a
g:
	bn = m.G1
	Fn9497(m, bn+52303, 111, bn+4169)
	a = m.M
	w = e
	s = 0
	goto f
h:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[374])))
	l = m.Env.PyUnicode_Split(m, q, bM, int32(-1))
	a = m.M
	if l != 0 {
		goto N
	}
	I = q
	W = 0
O:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if W == 0 {
		goto g
	}
	X = e
	J = W
	bo = 111
	Y = 0
	goto o
P:
	ag = m.Env.PyObject_Str(m, e)
	a = m.M
	if ag == 0 {
		goto g
	}
	q = ag
	goto h
Q:
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		P = O
		goto R
	}
	ad = O + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	P = ad
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G20
	if bG != bH {
		goto P
	}
	if 1073741823 < P {
		q = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	q = e
	goto h
k:
	if l2 != 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	e = E
	goto i
l:
	bB = m.G1
	bC = Fn9536(m, l3, l1+l2<<2, b+96, b+92, l2, L, bB+52325)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bC < 0 {
		goto Q
	}
	if l2 != 0 {
		e = p
		goto i
	}
	if p != 0 {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 52325
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 95378
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+94797, b+64)
	a = m.M
	goto c
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto l
N:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bN = m.G30
	if aj == bN {
		goto U
	}
	ak = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 7334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, ak+24732, b+16)
	a = m.M
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bk = m.G1
	Fn9497(m, bk+52303, 111, bk+4169)
	a = m.M
	w = e
	s = 0
	goto f
U:
	i = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if i == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	d = m.T0[bT].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if d == 0 {
		goto W
	}
	f = m.Env.PySequence_List(m, i)
	a = m.M
	if f == 0 {
		I = d
		W = i
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[375])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[376])))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Q, bV)
	a = m.M
	if x == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		n = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
	n = x
w:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[377])))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Y
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, n, aD)
	a = m.M
	g = b7
Z:
	if g != 0 {
		goto aa
	}
	X = d
	J = n
	bo = 113
	Y = f
	goto o
x:
	j = d
	k = 0
	h = f
	goto a
b:
	bh = m.G1
	Fn9497(m, bh+52303, 113, bh+4169)
	a = m.M
	goto x
X:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ab
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aC = Fn9494(m, Q)
	a = m.M
	if aC == 0 {
		goto b
	}
	n = aC
	goto w
W:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if av == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto d
	}
	bW = m.G25
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn9550(m, aw, bX)
	a = m.M
	if bY == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(R)+88))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = ax
	if G == ax {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 24961
	bZ = m.G24
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, aA+48057, b)
	a = m.M
	goto g
Y:
	b8 = m.Env.PyObject_GetAttr(m, n, aD)
	a = m.M
	g = b8
	goto Z
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
ac:
	aI = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	y = m.Env.PyObject_VectorcallMethod(m, ca, b+96, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if y == 0 {
		goto ad
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = m.G21
	if cb == cc {
		goto ae
	}
	z = g
	aP = b + 100
	t = 0
	aQ = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	c = Fn9492(m, z, aP, aQ)
	a = m.M
	if t == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if c == 0 {
		goto b
	}
	cd = m.G12
	if c == cd {
		goto D
	}
	ce = m.G11
	if c == ce {
		goto D
	}
	cf = m.G5
	if c != cf {
		goto ag
	}
D:
	cg = m.G12
	aY = base.B2i32(c == cg)
ah:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY == 0 {
		goto ai
	}
	if 1073741823 < r {
		goto E
	}
	aZ = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a0 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[375])))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[380])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ch, U, ci)
	a = m.M
	if A == 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		u = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	u = A
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a9 = b + 100
	ba = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[381])))
	V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[382])))
	if V != cm {
		goto ak
	}
	bb = 24
al:
	bc = *(*int32)(unsafe.Add(a, uint32(H+bb)))
	if bc == 0 {
		goto G
	}
	cp = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a9, -2147483646, 0)
	a = m.M
	v = cp
am:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	o = Fn9492(m, cs, b+100, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if o == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		j = d
		k = o
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	if B == 1073741823 {
		j = d
		k = o
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		j = d
		k = o
		h = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = d
	k = o
	h = f
	goto a
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a8 = m.G1
	Fn9497(m, a8+52303, 113, a8+4169)
	a = m.M
	goto x
ae:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
an:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto K
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	z = S
	aP = b + 96
	t = T
	aQ = 2
	goto af
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ag:
	aX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aX < 0 {
		goto ap
	}
	aY = aX
	goto ah
ai:
	if 1073741823 < r {
		j = d
		k = c
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		j = d
		k = c
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		j = d
		k = c
		h = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = d
	k = c
	h = f
	goto a
aj:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aq
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a2, ck)
	a = m.M
	if cl == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a3 = Fn9494(m, U)
	a = m.M
	if a3 != 0 {
		u = a3
		goto F
	}
	goto b
G:
	cq = m.Env.PyObject_VectorcallDict(m, H, a9, int32(-2147483646), int32(0))
	a = m.M
	v = cq
	goto am
ak:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if cn&8 == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)+28))
	bb = co
	goto al
}
func Fn10042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, ao, bU, J, ap, W, aq, X, ar, bV, as, bW, Y, at, Z int32
	var au, K, bX, bY, bZ, b0, av, b1, aw, aa, ab, ax, b2, ay, az, ac int32
	var p, q, b3, b4, b5, b6, aA, aB, L, y, ad, aC, b7, aD, aE, z int32
	var b8, b9, aF, aG, aH, aI, aJ, i, aK, e, ae, af, aL, ag, aM, aN int32
	var ca, cb, cc, A, cd, ce, cf, cg, k, B, aO, ch, ah, ci, C, aP int32
	var aQ, cj, ck, cl, aR, d, cm, aS, cn, aT, co, cp, f, N, aU, cq int32
	var cr, ai, aj, aV, aW, aX, aY, aZ, D, r, a0, c, a1, a2, a3, a4 int32
	var cs, ct, cu, cv, a5, a6, a7, a8, cw, cx, cy, cz, a9, ba, bb, cA int32
	var ak, cB, E, bc, bd, cC, cD, cE, be, g, cF, bf, cG, bg, cH, cI int32
	var h, O, P, F, al, bh, bi, bj, bk, bl, bm, cJ, cK, am, an, bn int32
	var bo, bp, bq, s, G, br, bs, cL, cM, Q, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, t, u, bC, bD, v, w, x, bE, bF, l, n, bG, bH int32
	var o, j, bI, bJ, R, bK, bL, S, bM, bN, H, T, cN, cO, cP, U int32
	var bO, bP, V, bQ, bR, bS, I int32
	var cQ int64
	_, _, _ = bZ, b8, cP
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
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
	ap = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 38487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24961
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+94797, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bS = m.G1
	Fn9972(m, bS+38458, 477, bS+3962)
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
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 38487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+94797, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[386])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[387])))
	if aC < 1 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 12 {
		goto s
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[387]))) = aE
	z = *(*int32)(unsafe.Add(a, uint32(aD+921940+aE<<2)+1092))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	b8 = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ae = 478
	af = i
t:
	aL = m.G1
	Fn9972(m, aL+38458, ae, aL+3962)
	a = m.M
	o = af
	j = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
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
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		I = j
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	aw = (2 - l2) & 3
	if aw == 0 {
		ac = l2
		goto T
	}
	aa = l2
	ab = b + 72 + l2<<2
	ax = aw
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b2 == 0 {
		H = aa
		goto b
	}
	ay = aa + 1
	az = ax + -1
	if az != 0 {
		aa = ay
		ab = ab + 4
		ax = az
		goto U
	}
	ac = ay
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ac
	q = b + 72 + ac<<2
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b3 == 0 {
		H = p
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b4 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	b0 = m.G1
	av = 0
	b1 = Fn10018(m, l3, ap, b+56, b+72, l2, J, b0+38487, av)
	a = m.M
	if b1 < av {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bV = m.G1
	as = 0
	bW = Fn10018(m, l3, ap, b+56, b+72, l2, J, bV+38487, as)
	a = m.M
	if bW < as {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b5 == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b6 == 0 {
		goto P
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto V
	}
	goto g
S:
	ag = 0
	aM = 478
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[388])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[389])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if ag <= cc {
		goto ab
	}
	O = ag
	P = 0
	F = e
	al = aM
w:
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bj = m.G1
	Fn9972(m, bj+38458, al, bj+3962)
	a = m.M
	bk = 0
	if P != 0 {
		v = O
		w = P
		x = bk
		goto i
	}
	l = O
	n = bk
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		o = i
		j = n
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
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
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		i = aF
		goto Q
	}
	aG = 477
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		ae = aG
		af = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	ae = aG
	af = aJ
	goto t
i:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		l = v
		n = x
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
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
	v = bD
	w = k
	x = 0
	goto i
a:
	bC = m.G1
	Fn9972(m, bC+38458, u, bC+3962)
	a = m.M
	bD = t
	goto y
m:
	t = 0
	u = 482
	goto a
c:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		v = c
		w = k
		x = bz
		goto i
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	v = c
	w = k
	x = bB
	goto i
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G21
	if cJ == cK {
		goto ad
	}
	s = 0
	G = h
	br = b + 60
	bs = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	Q = Fn9965(m, G, br, bs)
	a = m.M
	if s == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 485
	goto a
ab:
	A = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[391])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[392])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[393])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[394])))
	k = Fn9970(m, A+785604, cd, i, ce, cf, cg)
	a = m.M
	if k == 0 {
		O = ag
		P = 0
		F = e
		al = aM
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
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[393])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[395])))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ah, ci)
	a = m.M
	if C == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	d = C
B:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[396])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto ah
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	f = co
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aU = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G21
	if cq == cr {
		goto ak
	}
	aZ = b + 60
	D = f
	r = 0
	a0 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	c = Fn9965(m, D, aZ, a0)
	a = m.M
	if r == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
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
	if c == 0 {
		goto m
	}
	cs = m.G12
	if y == cs {
		goto E
	}
	ct = m.G11
	if y == ct {
		goto E
	}
	cu = m.G5
	if y != cu {
		goto am
	}
E:
	cv = m.G12
	a8 = base.B2i32(y == cv)
an:
	if a8 == 0 {
		goto c
	}
	cw = m.G12
	if c == cw {
		goto F
	}
	cx = m.G11
	if c == cx {
		goto F
	}
	cy = m.G5
	if c != cy {
		goto ao
	}
F:
	cz = m.G12
	ba = base.B2i32(c == cz)
ap:
	if ba != 0 {
		goto c
	}
	bb = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[393])))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[397])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if E == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	g = E
G:
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[398])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bg == 0 {
		goto ar
	}
	cH = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	h = cH
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	al = 485
	goto w
ag:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto at
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aR = Fn9974(m, ah)
	a = m.M
	if aR == 0 {
		goto m
	}
	d = aR
	goto B
ah:
	cp = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	f = cp
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a7 = m.G1
	Fn9972(m, a7+38458, 482, a7+3962)
	a = m.M
	bD = 0
	goto y
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	aZ = b + 56
	D = ai
	r = aj
	a0 = 2
	goto al
am:
	a5 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a5 {
		a8 = a5
		goto an
	}
	t = c
	u = 484
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a9 {
		ba = a9
		goto ap
	}
	t = c
	u = 484
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto J
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bd, cD)
	a = m.M
	if cE != 0 {
		goto aw
	}
	t = c
	u = 485
	goto a
J:
	be = Fn9974(m, ak)
	a = m.M
	if be != 0 {
		g = be
		goto G
	}
	t = c
	u = 485
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cI = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	h = cI
	goto as
ad:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = an
	G = am
	br = b + 56
	bs = 2
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn10138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, J, bN, K, L, ad, N, ae, O, af, P, ag, bO, ah, bP int32
	var ai, bQ, aj, bR, ak, s, al, bS, am, bT, an, t, bU, Q, bV, R int32
	var u, ao, ap, v, aq, S, T, U, ar, V, as, bW, at, bX, au, W int32
	var bY, av, bZ, aw, o, b0, ax, ay, b1, b2, b3, j, k, g, b4, b5 int32
	var b6, c, az, aA, aB, aC, w, X, b7, b8, b9, aD, aE, ca, cb, e int32
	var aF, aG, aH, aI, aJ, cc, cd, x, aK, Y, aL, aM, aN, aO, aP, ce int32
	var aQ, cf, aR, cg, ch, aS, ci, aT, cj, aU, ck, cl, aV, cm, aW, cn int32
	var aX, co, cp, aY, h, cq, aZ, cr, a0, cs, ct, a1, a2, a3, a4, cu int32
	var Z, cv, p, a5, a6, cw, cx, cy, a7, f, cz, cA, aa, ab, a8, a9 int32
	var ba, bb, bc, q, bd, l, ac, i, be, bf, bg, bh, cB, bi, cC, bj int32
	var cD, cE, bk, bl, bm, bn, bo, bp, y, z, bq, br, d, bs, n, A int32
	var bt, bu, B, bv, bw, C, bx, by, D, bz, bA, bB, E, cF, cG, cH int32
	var F, bC, bD, G, bE, bF, H, bG, bH, I, bI, bJ, bK, r int32
	var bL, cI, cJ int64
	_, _, _ = b0, b3, cH
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	J = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 4:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ax = o + 7248
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 2 {
		goto J
	}
	ay = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, o+94797, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bK = m.G1
	Fn10076(m, bK+71443, 198, bK+4010)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, E+94797, b+32)
	a = m.M
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto L
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+45664)
	a = m.M
	d = 204
a:
	bs = m.G1
	Fn10076(m, bs+71443, d, bs+4010)
	a = m.M
	n = 0
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		r = n
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		r = n
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		r = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = n
	goto d
n:
	R = 0
	switch l2 + -2 {
	case 0:
		S = R
		T = R
		goto u
	case 1:
		ap = R
		goto v
	case 2:
		goto M
	default:
		goto G
	}
o:
	bO = m.G1
	ah = 0
	bP = Fn10125(m, l3, l1+l2<<2, b+64, b+96, l2, K, bO+74495, ah)
	a = m.M
	if bP < ah {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 0 {
		s = ai
		goto N
	}
	bQ = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aj {
		goto O
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aj + 1
O:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	s = ak
N:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		t = al
		goto P
	}
	bS = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < am {
		goto Q
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = am + 1
Q:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	t = an
P:
	if 1 < uint32(l2) {
		j = t
		k = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto s
	}
	Q = l2 + 1
	if Q == 2 {
		j = t
		k = s
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bV == 0 {
		bB = Q
		goto s
	}
	j = t
	k = s
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto q
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto r
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto X
	}
	bW = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < at {
		goto Y
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	W = au
X:
	if S != 0 {
		j = S
		k = W
		goto b
	}
	bY = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < av {
		goto Z
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = av + 1
Z:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	j = aw
	k = W
	goto b
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	S = ap
	T = v
	goto u
M:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	ap = u
	goto v
H:
	ax = o + 7675
	goto I
J:
	ay = 2
	goto K
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aB = b + 68
	aC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[402])))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[403])))
	if X != b7 {
		goto ad
	}
	aD = 24
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(w+aD)))
	if aE == 0 {
		goto w
	}
	ca = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, aB, -2147483646, 0)
	a = m.M
	e = ca
af:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aH = 204
	if e == 0 {
		d = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
ag:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, cd, b+64, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	Y = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		aM = Y
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL
ah:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if x == 0 {
		d = aH
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ce = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[405])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aR == 0 {
		goto ai
	}
	cg = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, aA)
	a = m.M
	aS = cg
aj:
	if 0 <= aS {
		goto ak
	}
	d = 205
	goto a
w:
	cb = m.Env.PyObject_VectorcallDict(m, w, aB, int32(-2147483646), int32(0))
	a = m.M
	e = cb
	goto af
ad:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if b8&8 == 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aD = b9
	goto ae
ai:
	ch = m.Env.PyObject_SetAttr(m, c, aQ, aA)
	a = m.M
	aS = ch
	goto aj
ak:
	ci = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[406])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aU == 0 {
		goto al
	}
	ck = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, k)
	a = m.M
	aV = ck
am:
	if 0 <= aV {
		goto an
	}
	d = 206
	goto a
al:
	cl = m.Env.PyObject_SetAttr(m, c, aT, k)
	a = m.M
	aV = cl
	goto am
an:
	cm = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[407])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aX == 0 {
		goto ao
	}
	co = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, j)
	a = m.M
	aY = co
ap:
	if 0 <= aY {
		goto aq
	}
	d = 207
	goto a
ao:
	cp = m.Env.PyObject_SetAttr(m, c, aW, j)
	a = m.M
	aY = cp
	goto ap
aq:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = 208
		goto a
	}
	cq = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[408])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if a0 == 0 {
		goto ar
	}
	cs = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, h)
	a = m.M
	a1 = cs
as:
	if 0 <= a1 {
		goto at
	}
	y = h
	z = 208
au:
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		d = z
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
ar:
	ct = m.Env.PyObject_SetAttr(m, c, aZ, h)
	a = m.M
	a1 = ct
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	a4 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[409])))
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[410])))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cu, Z, cv)
	a = m.M
	if p == 0 {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		f = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
	f = p
A:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G21
	if cz == cA {
		goto aw
	}
	bc = b + 68
	q = f
	bd = -2147483648
	l = 0
ax:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn10068(m, q, bc, bd, ac)
	a = m.M
	if l == ac {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if i != 0 {
		goto ay
	}
	d = 209
	goto a
av:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto C
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, a6, cx)
	a = m.M
	if cy != 0 {
		goto az
	}
	d = 209
	goto a
C:
	a7 = Fn10078(m, Z)
	a = m.M
	if a7 != 0 {
		f = a7
		goto A
	}
	d = 209
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aw:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8 + 1
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9 + 1
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bc = b + 64
	q = aa
	bd = 1
	l = ab
	goto ax
ay:
	cB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[411])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+76))
	if bj == 0 {
		goto aC
	}
	cD = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, i)
	a = m.M
	bk = cD
aD:
	if 0 <= bk {
		goto aE
	}
	y = i
	z = 209
	goto au
aC:
	cE = m.Env.PyObject_SetAttr(m, c, bi, i)
	a = m.M
	bk = cE
	goto aD
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = bn
		goto t
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = bp
	goto t
}
func Fn10155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, L, bN, N, O, af, P, ag, Q, ah, R, ai, bO, aj, bP int32
	var ak, bQ, al, bR, am, u, an, bS, ao, bT, ap, v, bU, S, bV, T int32
	var w, aq, ar, x, as, U, V, W, at, X, au, bW, av, bX, aw, Y int32
	var bY, ax, bZ, ay, o, b0, az, aA, b1, b2, b3, p, q, g, b4, b5 int32
	var b6, e, aB, b7, aC, aD, y, Z, b8, b9, ca, aE, aF, cb, cc, c int32
	var aG, aH, k, aI, cd, h, aJ, ce, cf, z, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, cg, aa, ch, r, aT, aU, ci, cj, ck, aV, aW, ab, aX int32
	var aY, aZ, f, cl, cm, ac, ad, a0, a1, a2, a3, a4, s, a5, l, ae int32
	var i, a6, a7, a8, a9, cn, ba, co, bb, cp, cq, bc, bd, be, j, cr int32
	var bf, cs, bg, ct, cu, bh, bi, bj, cv, bk, cw, bl, cx, cy, cz, cA int32
	var bm, bn, bo, bp, A, B, bq, br, d, bs, n, C, bt, bu, D, bv int32
	var bw, E, bx, by, F, bz, bA, bB, G, cB, cC, cD, H, bC, bD, I int32
	var bE, bF, J, bG, bH, K, bI, bJ, bK, t int32
	var bL, cE, cF int64
	_, _, _ = b0, b3, cD
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	L = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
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
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	az = o + 7248
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 2 {
		goto L
	}
	aA = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, o+94797, b)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bK = m.G1
	Fn10076(m, bK+71390, 565, bK+4010)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24961
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, G+94797, b+32)
	a = m.M
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto N
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+45664)
	a = m.M
	d = 571
a:
	bs = m.G1
	Fn10076(m, bs+71390, d, bs+4010)
	a = m.M
	n = 0
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		t = n
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		t = n
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = n
	goto d
m:
	T = 0
	switch l2 + -2 {
	case 0:
		U = T
		V = T
		goto t
	case 1:
		ar = T
		goto u
	case 2:
		goto O
	default:
		goto I
	}
n:
	bO = m.G1
	aj = 0
	bP = Fn10125(m, l3, l1+l2<<2, b+64, b+96, l2, N, bO+74495, aj)
	a = m.M
	if bP < aj {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		u = ak
		goto P
	}
	bQ = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < al {
		goto Q
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = al + 1
Q:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	u = am
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		v = an
		goto R
	}
	bS = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ao {
		goto S
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	v = ap
R:
	if 1 < uint32(l2) {
		p = v
		q = u
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto r
	}
	S = l2 + 1
	if S == 2 {
		p = v
		q = u
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bV == 0 {
		bB = S
		goto r
	}
	p = v
	q = u
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto n
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto q
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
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
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	Y = aw
Z:
	if U != 0 {
		p = U
		q = Y
		goto b
	}
	bY = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ax {
		goto ab
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ax + 1
ab:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	p = ay
	q = Y
	goto b
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	U = ar
	V = x
	goto t
O:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ar = w
	goto u
J:
	az = o + 7675
	goto K
L:
	aA = 2
	goto M
N:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = b + 68
	aD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[402])))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[403])))
	if Z != b8 {
		goto af
	}
	aE = 24
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(y+aE)))
	if aF == 0 {
		goto v
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aC, -2147483646, 0)
	a = m.M
	c = cb
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	k = 571
	if c == 0 {
		d = k
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cd = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[412])))
	if h == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ + 1
ak:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[404])))
	z = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), h)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if z == 0 {
		d = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[409])))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[410])))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aa, ch)
	a = m.M
	if r == 0 {
		goto al
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		f = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
	f = r
B:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = m.G21
	if cl == cm {
		goto am
	}
	a4 = b + 68
	s = f
	a5 = -2147483648
	l = 0
an:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn10068(m, s, a4, a5, ae)
	a = m.M
	if l == ae {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if i != 0 {
		goto ao
	}
	d = 572
	goto a
v:
	cc = m.Env.PyObject_VectorcallDict(m, y, aC, int32(-2147483646), int32(0))
	a = m.M
	c = cc
	goto ah
af:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if b9&8 == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aE = ca
	goto ag
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		d = k
		goto a
	}
	ab = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		aY = ab
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		d = k
		goto a
	}
	aY = aX
ap:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto a
al:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto D
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aU, cj)
	a = m.M
	if ck != 0 {
		goto aq
	}
	d = 572
	goto a
D:
	aV = Fn10078(m, aa)
	a = m.M
	if aV != 0 {
		f = aV
		goto B
	}
	d = 572
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
am:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
as:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a4 = b + 64
	s = ac
	a5 = 1
	l = ad
	goto an
ao:
	cn = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[413])))
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if bb == 0 {
		goto at
	}
	cp = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, e, ba, i)
	a = m.M
	bc = cp
au:
	if 0 <= bc {
		goto av
	}
	A = i
	B = 572
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		d = B
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = B
	goto a
at:
	cq = m.Env.PyObject_SetAttr(m, e, ba, i)
	a = m.M
	bc = cq
	goto au
av:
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
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		d = 573
		goto a
	}
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[414])))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if bg == 0 {
		goto ax
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, e, bf, j)
	a = m.M
	bh = ct
ay:
	if 0 <= bh {
		goto az
	}
	A = j
	B = 573
	goto aw
ax:
	cu = m.Env.PyObject_SetAttr(m, e, bf, j)
	a = m.M
	bh = cu
	goto ay
az:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cv = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[415])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bl == 0 {
		goto aA
	}
	cx = m.G5
	cy = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, e, bk, cx)
	a = m.M
	bm = cy
aB:
	if 0 <= bm {
		goto aC
	}
	d = 574
	goto a
aA:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, e, bk, cz)
	a = m.M
	bm = cA
	goto aB
aC:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = bn
		goto s
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = bp
	goto s
}
func Fn10653(m *base.Module) int32 {
	a := m.M
	var ak, b, E, c, o, al, am, an, ao, ap, aq, ar, as, F, d, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var G, H, B, aK, aL, aM, aN, I, h, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, J, s, aY, aZ, a0, a1, a2, a3, K, t, a4, a5, a6 int32
	var a7, a8, L, u, a9, ba, bb, bc, bd, N, q, be, bf, bg, bh, bi int32
	var bj, bk, O, v, bl, bm, bn, bo, bp, P, w, bq, br, bs, bt, bu int32
	var Q, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, R, j, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, S, k, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, T, g, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, U, f, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, V, l, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, W, x, cD, cE, cF, cG, cH, X, r, cI, cJ, cK, cL, cM int32
	var cN, cO, Y, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, Z, n, c6, c7, c8, c9, da, db, dc, dd, de int32
	var aa, p, df, dg, ab, dh, di, dj, dk, dl, ac, y, dm, dn, do, dp int32
	var dq, ad, z, dr, ds, dt, du, dv, ae, af, ag, C, ah, D, ai, aj int32
	var A int32
	ak = m.G0
	b = ak - 160
	m.G0 = b
	E = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = E
		goto b
	}
	o = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[421])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[422])))
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[423])))
	F = Fn10678(m, b+92, b+96, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[424]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[421])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[422])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[437])))
	G = Fn10678(m, b+88, b+96, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[438]))) = G
	if G == 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	B = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[421])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[440])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[441])))
	I = Fn10678(m, b+84, b+96, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[442]))) = I
	if I == H {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[421])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[446])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[447])))
	J = Fn10678(m, b+80, b+96, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[448]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[421])))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[450])))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[451])))
	K = Fn10678(m, b+76, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[452]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[421])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[426])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[454])))
	L = Fn10678(m, b+72, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[455]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[421])))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[428])))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[457])))
	N = Fn10678(m, b+68, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[458]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[421])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[450])))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[460])))
	O = Fn10678(m, b+64, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[461]))) = O
	if O == 0 {
		goto a
	}
	v = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[421])))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[428])))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[463])))
	P = Fn10678(m, b+60, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[464]))) = P
	if P == 0 {
		goto a
	}
	w = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[421])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[466])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[467])))
	Q = Fn10678(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[468]))) = Q
	if Q == 0 {
		goto a
	}
	i = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[421])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[473])))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[474])))
	R = Fn10678(m, b+52, b+96, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[475]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[421])))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[473])))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[477])))
	S = Fn10678(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[478]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[421])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[473])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[480])))
	T = Fn10678(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[481]))) = T
	if T == 0 {
		goto a
	}
	g = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[421])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[483])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[484])))
	U = Fn10678(m, b+40, b+96, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[485]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[421])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[422])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[487])))
	V = Fn10678(m, b+36, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[488]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[421])))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[450])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[490])))
	W = Fn10678(m, b+32, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[491]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[421])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[493])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[494])))
	X = Fn10678(m, b+28, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[495]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[421])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[483])))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[497])))
	Y = Fn10678(m, b+24, b+96, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[498]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[483])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[502])))
	Z = Fn10678(m, b+20, b+96, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[503]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[421])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[473])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[506])))
	aa = Fn10678(m, b+16, b+96, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[507]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[421])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[511])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[512])))
	ac = Fn10678(m, b+12, b+96, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[513]))) = ac
	if ac == 0 {
		goto a
	}
	y = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[421])))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[515])))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[516])))
	ad = Fn10678(m, b+8, b+96, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[517]))) = ad
	if ad == 0 {
		goto a
	}
	z = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[421])))
	du = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[519])))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[520])))
	ae = Fn10678(m, b+4, b+96, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[521]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		A = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = 0
	if ag == C {
		aj = C
		goto c
	}
	A = C
b:
	m.G0 = b + 160
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		A = E
		goto b
	}
	D = -1
	ai = ah + D
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = D
		goto b
	}
	aj = D
	goto c
}
func Fn10797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, ba, b, c, Y, i, n, Z, o, aa, p, ab, q, ac, r, ad int32
	var s, ae, t, af, u, ag, v, ah, w, ai, bb, bc, x, aj, y, z int32
	var A, ak, al, am, B, C, bd, an, ao, be, bf, D, ap, E, aq, bg int32
	var ar, bh, bi, bj, bk, as, bl, bm, bn, F, at, bo, bp, au, bq, br int32
	var bs, bt, av, bu, bv, bw, bx, aw, by, bz, bA, bB, ax, bC, bD, bE int32
	var bF, ay, bG, bH, bI, bJ, az, bK, bL, bM, bN, aA, bO, bP, aB, G int32
	var aC, H, bQ, aD, aE, I, d, e, bR, bS, bT, bU, aF, J, aG, K int32
	var aH, L, aI, N, aJ, O, aK, P, aL, Q, aM, R, aN, S, aO, T int32
	var aP, bV, bW, aQ, bX, bY, bZ, U, aR, b0, b1, aS, b2, b3, b4, b5 int32
	var aT, b6, b7, b8, b9, aU, ca, cb, cc, cd, aV, ce, cf, cg, ch, aW int32
	var ci, cj, ck, cl, aX, cm, cn, co, cp, aY, cq, cr, f, cs, aZ, a0 int32
	var ct, cu, cv, cw, a1, cx, V, j, a2, a3, cy, a4, g, k, cz, cA int32
	var cB, W, l, a5, a6, a7, a8, a9 int32
	var h, cC, cD, cE, cF, cG, cH int64
	_, _, _ = cs, cv, cB
	X = 0
	ba = m.G0
	b = ba - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	c = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[522])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == X {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
		goto p
	case 10:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 44467
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	cs = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	aZ = f + 7248
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 2 {
		goto D
	}
	a0 = 10
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, f+94797, b)
	a = m.M
c:
	W = 0
F:
	l = *(*int32)(unsafe.Add(a, uint32(b+112+W)))
	if l == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	a7 = W + 4
	if a7 != 44 {
		W = a7
		goto F
	}
	a8 = m.G1
	Fn10677(m, a8+44440, 349, a8+4210)
	a = m.M
	a9 = 0
G:
	m.G0 = b + 160
	return a9
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, k+94797, b+32)
	a = m.M
	goto c
H:
	g = e + 2
	goto a
I:
	g = e + 3
	goto a
b:
	cw = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a1 {
		goto J
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = a1 + 1
J:
	V = 0
K:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+V)))
	if j == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	cy = m.G5
	a4 = V + 4
	if a4 != 44 {
		V = a4
		goto K
	}
	a9 = cy
	goto G
f:
	switch l2 + -2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto L
	default:
		goto A
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto M
	}
	x = l2 << 2
	aj = l1 + x
	y = b + 64 + x
	z = 0
N:
	A = z << 2
	ak = *(*int32)(unsafe.Add(a, uint32(l3+16+A)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto O
	}
	am = al
	B = b + 112 + x
	C = y + 4
P:
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if bd == ak {
		goto Q
	}
	an = 4
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if ao != 0 {
		am = ao
		B = B + an
		C = C + an
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	be = m.G1
	bf = Fn10780(m, ak, b+64, y, b+156, be+44467)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto R
	}
y:
	ar = z + 1
	if ar != i {
		z = ar
		goto N
	}
S:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj != 0 {
		goto T
	}
	bk = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < as {
		goto U
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = as + 1
U:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bn != 0 {
		goto V
	}
	F = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
V:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bo != 0 {
		goto X
	}
	bp = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < au {
		goto Y
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = au + 1
Y:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
X:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bs != 0 {
		goto Z
	}
	bt = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < av {
		goto aa
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = av + 1
aa:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bw != 0 {
		goto ab
	}
	bx = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aw {
		goto ac
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aw + 1
ac:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA != 0 {
		goto ad
	}
	bB = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ax {
		goto ae
	}
	bC = m.G12
	*(*int32)(unsafe.Add(a, uint32(bC))) = ax + 1
ae:
	bD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bE != 0 {
		goto af
	}
	bF = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ay {
		goto ag
	}
	bG = m.G12
	*(*int32)(unsafe.Add(a, uint32(bG))) = ay + 1
ag:
	bH = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
af:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bI != 0 {
		goto ah
	}
	bJ = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < az {
		goto ai
	}
	bK = m.G12
	*(*int32)(unsafe.Add(a, uint32(bK))) = az + 1
ai:
	bL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bM != 0 {
		goto aj
	}
	bN = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aA {
		goto ak
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aA + 1
ak:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
aj:
	if 1 < l2 {
		goto b
	}
	aB = (2 - l2) & 3
	if aB == 0 {
		I = l2
		goto al
	}
	G = b + 112 + l2<<2
	aC = aB
	H = l2
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if bQ == 0 {
		g = H
		goto a
	}
	aD = H + 1
	aE = aC + -1
	if aE != 0 {
		G = G + 4
		aC = aE
		H = aD
		goto am
	}
	I = aD
al:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 112 + I<<2
	e = I
an:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR == 0 {
		g = e
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bS != 0 {
		goto ao
	}
	g = e + 1
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	goto i
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	goto k
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	goto l
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	goto n
p:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	goto o
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	goto p
M:
	bh = m.G1
	bi = Fn10782(m, l3, b+64, b+112, l2, i, bh+44467, 1)
	a = m.M
	if bi < 0 {
		goto c
	}
	goto S
R:
	E = *(*int32)(unsafe.Add(a, uint32(aj+A)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+bg<<2))) = E
	goto y
Q:
	D = *(*int32)(unsafe.Add(a, uint32(aj+A)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto y
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bT == 0 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bU == 0 {
		goto I
	}
	aF = e + 4
	if aF != 2 {
		d = d + 16
		e = aF
		goto an
	}
	goto b
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bV != 0 {
		goto aD
	}
	bW = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aQ {
		goto aE
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aQ + 1
aE:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ != 0 {
		goto aF
	}
	U = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b0 != 0 {
		goto aH
	}
	b1 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aS {
		goto aI
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aS + 1
aI:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 != 0 {
		goto aJ
	}
	b5 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aT {
		goto aK
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT + 1
aK:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b8 != 0 {
		goto aL
	}
	b9 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aU {
		goto aM
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aU + 1
aM:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cb
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cc != 0 {
		goto aN
	}
	cd = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aV {
		goto aO
	}
	ce = m.G12
	*(*int32)(unsafe.Add(a, uint32(ce))) = aV + 1
aO:
	cf = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cg != 0 {
		goto aP
	}
	ch = m.G12
	aW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aW {
		goto aQ
	}
	ci = m.G12
	*(*int32)(unsafe.Add(a, uint32(ci))) = aW + 1
aQ:
	cj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
aP:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		goto aR
	}
	cl = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aX {
		goto aS
	}
	cm = m.G12
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX + 1
aS:
	cn = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
aR:
	co = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if co != 0 {
		goto b
	}
	cp = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aY {
		goto aT
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aY + 1
aT:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto b
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	goto u
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	goto w
L:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	goto x
B:
	aZ = f + 7675
	goto C
D:
	a0 = 2
	goto E
}
func Fn10814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cf, b, aA, cg, ae, ch, z, aB, ci, aC, aD, cj, ck, cl, af, cm int32
	var A, ag, aE, cn, co, aF, cp, ah, cq, B, aG, aH, cr, cs, ct, aI int32
	var k, aJ, cu, ai, cv, C, aK, aL, cw, cx, cy, aM, g, cz, aN, cA int32
	var aO, cB, cC, l, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cD, aY, cE int32
	var aj, cF, D, aZ, a0, cG, cH, cI, a1, cJ, ak, cK, E, a2, a3, cL int32
	var cM, cN, a4, e, a5, cO, al, cP, F, a6, a7, cQ, cR, cS, a8, u int32
	var cT, cU, am, an, a9, ba, bb, bc, G, bd, v, be, cV, cW, i, bf int32
	var bg, bh, bi, bj, bk, bl, cX, ao, cY, H, bm, bn, cZ, c0, c1, bo int32
	var h, c2, c3, ap, aq, bp, bq, br, bs, n, bt, bu, w, c4, c5, o int32
	var bv, T, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, j, bH, c6 int32
	var ar, c7, I, bI, bJ, c8, c9, da, bK, f, bL, db, as, dc, J, bM int32
	var bN, dd, de, df, bO, x, dg, dh, at, au, bP, bQ, bR, bS, K, bT int32
	var y, bU, di, dj, bV, bW, bX, bY, bZ, b0, b1, b2, av, b3, aw, ax int32
	var ay, U, V, W, X, Y, az, b4, b5, L, N, O, P, Q, Z, aa int32
	var ab, ac, ad, b6, b7, p, q, r, s, b8, b9, ca, cb, c, d, cc int32
	var R, S, cd, ce, t int32
	cf = m.G0
	b = cf - 16
	m.G0 = b
	aA = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[528])))
	ae = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[529])))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ae, ch)
	a = m.M
	if z == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB < 1073741824 {
		goto S
	}
	ci = m.G5
	if z == ci {
		goto f
	}
	j = 0
c:
	bH = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[528])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[531])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c6, ar, c7)
	a = m.M
	if I == 0 {
		goto T
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		f = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + 1
	f = I
m:
	bL = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[528])))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[529])))
	dc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, db, as, dc)
	a = m.M
	if J == 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		x = J
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bM + 1
	x = J
n:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = m.G21
	if dg == dh {
		goto V
	}
	K = f
	bT = b + 8
	y = 0
	bU = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	bV = Fn10663(m, K, bT, bU)
	a = m.M
	if y == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if bV != 0 {
		R = j
		S = bV
		goto X
	}
q:
	c = j
	d = 607
a:
	cc = m.G1
	Fn10677(m, cc+38749, d, cc+4210)
	a = m.M
	R = c
	S = 0
X:
	if R == 0 {
		t = S
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		t = S
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	t = S
b:
	m.G0 = b + 16
	return t
r:
	c = 0
	d = 598
	goto a
s:
	c = 0
	d = 601
	goto a
d:
	if q == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if s == 0 {
		c = p
		d = r
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		c = p
		d = r
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		c = p
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = p
	d = r
	goto a
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		p = aa
		q = ab
		r = ac
		s = ad
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		p = aa
		q = ab
		r = ac
		s = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	p = aa
	q = ab
	r = ac
	s = ad
	goto d
e:
	if L == 0 {
		p = N
		q = O
		r = P
		s = Q
		goto d
	}
	Z = L
	aa = N
	ab = O
	ac = P
	ad = Q
	goto t
u:
	az = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		L = V
		N = W
		O = X
		P = Y
		Q = az
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		L = V
		N = W
		O = X
		P = Y
		Q = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = V
	N = W
	O = X
	P = Y
	Q = az
	goto e
i:
	U = k
	V = aw
	W = 0
	X = ax
	Y = ay
	goto u
v:
	b3 = 0
	aw = b3
	ax = b3
	ay = 601
	goto i
w:
	c = 0
	d = 602
	goto a
j:
	c = 0
	d = 604
	goto a
x:
	av = 0
	Z = e
	aa = av
	ab = av
	ac = 604
	ad = av
	goto t
f:
	aF = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[528])))
	ah = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[530])))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ah, cq)
	a = m.M
	if B == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		k = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aG + 1
	k = B
y:
	aJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[528])))
	ai = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[533])))
	cv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ai, cv)
	a = m.M
	if C == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		g = C
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aK + 1
	g = C
z:
	cz = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[534])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aO == 0 {
		goto aa
	}
	cB = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	l = cB
ab:
	aP = 601
	if l != 0 {
		goto ac
	}
	aw = g
	ax = 0
	ay = aP
	goto i
A:
	if 1073741823 < ag {
		goto B
	}
	aE = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	cn = m.G5
	if A == cn {
		goto f
	}
	j = 0
	goto c
R:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ad
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aD, ck)
	a = m.M
	if cl == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	af = Fn10680(m, ae)
	a = m.M
	if af == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	A = af
	ag = cm
	goto A
S:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	A = z
	ag = aC
	goto A
B:
	co = m.G5
	if A == co {
		goto f
	}
	j = 0
	goto c
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ae
	}
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aH, cs)
	a = m.M
	if ct == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aI = Fn10680(m, ah)
	a = m.M
	if aI == 0 {
		goto s
	}
	k = aI
	goto y
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto af
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aL, cx)
	a = m.M
	if cy == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aM = Fn10680(m, ai)
	a = m.M
	if aM == 0 {
		goto v
	}
	g = aM
	goto z
aa:
	cC = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	l = cC
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aS = 0
	aT = m.Env.PySequence_Contains(m, l, k)
	a = m.M
	if aT < aS {
		aw = aS
		ax = l
		ay = aP
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	cD = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[528])))
	if aT != 0 {
		goto ag
	}
	cE = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[535])))
	cF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, aY, aj, cF)
	a = m.M
	if D == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		t = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ + 1
	t = D
	goto b
ag:
	cJ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[536])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, aY, ak, cK)
	a = m.M
	if E == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		e = E
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
	e = E
F:
	a5 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[528])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[530])))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cO, al, cP)
	a = m.M
	if F == 0 {
		goto aj
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		u = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a6 + 1
	u = F
G:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G21
	if cT == cU {
		goto ak
	}
	G = e
	bd = -2147483646
	v = 0
	be = b + 8
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	i = Fn10663(m, G, be, bd)
	a = m.M
	if v == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if i == 0 {
		goto j
	}
	bl = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[528])))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[511])))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ao, cY)
	a = m.M
	if H == 0 {
		goto am
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		h = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
	h = H
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c3 = m.G21
	if c2 == c3 {
		goto an
	}
	n = 0
	bt = b + 8
	bu = -2147483647
	w = h
ao:
	c4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c5 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[537])))
	if o == 0 {
		bD = n
		bE = w
		goto ap
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
aq:
	T = m.Env.PyObject_Vectorcall(m, w, bt, bu, o)
	a = m.M
	if n == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if T != 0 {
		goto ar
	}
	bC = 0
	bD = bC
	bE = bC
ap:
	L = bD
	N = i
	O = 0
	P = 605
	Q = bE
	goto e
ah:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto as
	}
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, a0, cH)
	a = m.M
	if cI == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a1 = Fn10680(m, aj)
	a = m.M
	if a1 == 0 {
		goto w
	}
	t = a1
	goto b
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, a3, cM)
	a = m.M
	if cN == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn10680(m, ak)
	a = m.M
	if a4 == 0 {
		goto j
	}
	e = a4
	goto F
aj:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, a7, cR)
	a = m.M
	if cS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn10680(m, al)
	a = m.M
	if a8 == 0 {
		goto x
	}
	u = a8
	goto G
ak:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ba + 1
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	G = am
	bd = 3
	v = an
	be = b + 4
	goto al
am:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto N
	}
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bn, c0)
	a = m.M
	if c1 != 0 {
		goto ax
	}
	c = i
	d = 605
	goto a
N:
	bo = Fn10680(m, ao)
	a = m.M
	if bo != 0 {
		h = bo
		goto J
	}
	c = i
	d = 605
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
an:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bp + 1
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq + 1
az:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	n = aq
	bt = b + 4
	bu = 2
	w = ap
	goto ao
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		j = i
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = i
	goto c
P:
	b2 = 0
	U = f
	V = b2
	W = j
	X = b2
	Y = 607
	goto u
T:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aA
	}
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bJ, c9)
	a = m.M
	if da == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bK = Fn10680(m, ar)
	a = m.M
	if bK == 0 {
		goto q
	}
	f = bK
	goto m
U:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aB
	}
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bN, de)
	a = m.M
	if df == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bO = Fn10680(m, as)
	a = m.M
	if bO == 0 {
		goto P
	}
	x = bO
	goto n
V:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bP + 1
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ + 1
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	K = at
	bT = b + 4
	y = au
	bU = 3
	goto W
}
