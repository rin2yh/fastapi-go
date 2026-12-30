//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p95"
	"unsafe"
)

func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, cz, b, aL, ao, ap, aM, aq, aN, ar, aO, cA, cB, aP, cC, aQ int32
	var cD, aR, K, cE, as, cF, L, aS, at, au, aT, av, aU, cG, aV, cH int32
	var aW, B, cI, aX, aY, cJ, cK, cL, l, i, N, z, aZ, cM, cN, C int32
	var a0, a1, a2, a3, cO, a4, cP, a5, cQ, cR, s, a6, e, a7, a8, a9 int32
	var ba, D, cS, cT, f, bb, bc, bd, be, bf, bg, cU, cV, cW, bh, bi int32
	var bj, bk, cX, aw, O, bl, c, cY, cZ, c0, c1, bm, bn, c2, bo, c3 int32
	var bp, c4, c5, t, bq, g, br, bs, bt, E, c6, c7, h, bu, bv, bw int32
	var bx, by, bz, bA, c8, c9, bB, bC, bD, P, da, bE, db, Q, R, ax int32
	var S, bF, T, d, F, n, j, dc, dd, bG, de, ay, bH, az, bI, aA int32
	var bJ, aB, bK, bL, df, dg, dh, bM, bN, U, k, bO, bP, aC, bQ, bR int32
	var V, bS, di, dj, G, bT, bU, aD, bV, W, aE, aF, aG, bW, bX, X int32
	var o, u, v, w, x, bY, bZ, Y, Z, aa, ab, b0, b1, ac, ad, ae int32
	var b2, b3, b4, b5, b6, b7, b8, p, y, q, b9, ca, aH, dk, aI, cb int32
	var cc, aJ, cd, aK, A, ce, cf, cg, ch, ci, af, r, H, cj, ck, ag int32
	var cl, cm, ah, cn, co, ai, cp, cq, cr, aj, dl, dm, dn, ak, cs, ct int32
	var al, cu, cv, am, cw, cx, cy, I, J int32
	var do, dp int64
	_, _, _ = cI, cL, dn
	an = 0
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	if l3 == an {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto h
	}
	if ao == 0 {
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
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 19569
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aX = B + 6718
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto ab
	}
	aY = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, B+124398, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cv
	if cv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto j
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cx
	if cx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	cy = m.G1
	Fn433(m, cy+19549, 210, cy+2336)
	a = m.M
	I = b
	J = 0
e:
	m.G0 = I + 96
	return J
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 19569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 27538
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, aj+124398, b+32)
	a = m.M
	goto h
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	if N == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 2
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	C = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if C != 0 {
		goto ad
	}
	cg = i
	ch = 221
ae:
	ci = m.G1
	Fn433(m, ci+19549, ch, ci+2336)
	a = m.M
	af = cg
	r = b
	H = 0
af:
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if ag == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if ah == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if ai == 0 {
		I = r
		J = H
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cp {
		I = r
		J = H
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	if cq != 0 {
		I = r
		J = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	I = r
	J = H
	goto e
r:
	switch l2 + -2 {
	case 0:
		at = an
		goto z
	case 1:
		goto ag
	default:
		goto Y
	}
s:
	cA = m.G1
	cB = Fn537(m, l3, l1+l2<<2, b+64, b+80, l2, ao, cA+19569)
	a = m.M
	if cB < 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		K = aP
		goto ah
	}
	cC = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aQ {
		goto ai
	}
	cD = m.G18
	*(*int32)(unsafe.Add(a, uint32(cD))) = aQ + 1
ai:
	aR = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	K = aR
ah:
	if 1 < uint32(l2) {
		l = K
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cE == 0 {
		cr = l2
		goto v
	}
	as = l2 + 1
	if as == 2 {
		l = K
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+80+as<<2)))
	if cF == 0 {
		cr = as
		goto v
	}
	l = K
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aO + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	goto s
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	goto t
X:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto u
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if at != 0 {
		l = at
		goto b
	}
	cG = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aV {
		goto ao
	}
	cH = m.G18
	*(*int32)(unsafe.Add(a, uint32(cH))) = aV + 1
ao:
	aW = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	l = aW
	goto b
ag:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	at = L
	goto z
Z:
	aX = B + 7192
	goto aa
ab:
	aY = 2
	goto ac
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cO = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[3])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a5 == 0 {
		goto aq
	}
	cQ = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, z, a4)
	a = m.M
	s = cQ
ar:
	if s == 0 {
		goto B
	}
	a6 = 0
	e = Fn553(m, s, 1, a6)
	a = m.M
	if e != 0 {
		goto as
	}
	ac = 0
	ad = s
	ae = 222
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		p = ac
		y = ae
		q = a6
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	b4 = 0
	if b3 != 0 {
		p = ac
		y = ae
		q = b4
		goto a
	}
	b5 = ac
	b6 = ad
	b7 = ae
	b8 = b4
au:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	p = b5
	y = b7
	q = b8
a:
	b9 = m.G1
	Fn433(m, b9+19549, y, b9+2336)
	a = m.M
	if p == 0 {
		goto av
	}
	ca = q
	aH = p
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = dk
	cb = ca
	cc = 0
	aJ = aH
ax:
	if 1073741823 < aI {
		goto C
	}
	cd = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cd
	if cd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	aK = cc
	A = cb
D:
	if A == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	af = C
	r = b
	H = aK
	goto af
aq:
	cR = m.Env.PyObject_GetAttr(m, z, a4)
	a = m.M
	s = cR
	goto ar
B:
	cg = C
	ch = 222
	goto ae
av:
	aK = 0
	A = q
	goto D
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
ay:
	ba = 0
	D = m.Env.PyList_New(m, ba)
	a = m.M
	if D != 0 {
		goto az
	}
	o = e
	u = ba
	v = 0
	w = e
	x = 222
c:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if w == 0 {
		p = v
		y = x
		q = u
		goto a
	}
	Y = u
	Z = v
	aa = w
	ab = x
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b0 <= 1073741823 {
		goto aB
	}
	p = Z
	y = ab
	q = Y
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if f == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cV = m.G14
	if cU != cV {
		goto J
	}
	cW = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if cW == 0 {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto aC
	}
	c = f
n:
	cY = m.G18
	if l == cY {
		goto K
	}
	cZ = m.G17
	if l == cZ {
		goto K
	}
	c0 = m.G5
	if l != c0 {
		goto aD
	}
K:
	c1 = m.G18
	bn = base.B2i32(l == c1)
aE:
	if bn != 0 {
		G = 0
		goto f
	}
	c2 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[3])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bp == 0 {
		goto aF
	}
	c4 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, z, bo)
	a = m.M
	t = c4
aG:
	if t != 0 {
		goto aH
	}
	aD = 224
L:
	bV = m.G1
	Fn433(m, bV+19549, aD, bV+2336)
	a = m.M
	ca = 0
	aH = c
	goto aw
M:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	X = 0
	if aE == X {
		p = aF
		y = aG
		q = X
		goto a
	}
	o = aE
	u = X
	v = aF
	w = X
	x = aG
	goto c
O:
	if 1073741823 < aw {
		c = O
		goto n
	}
	bl = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		c = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = O
	goto n
J:
	bj = m.Env.PySequence_List(m, f)
	a = m.M
	if bj != 0 {
		goto aI
	}
	bk = 0
	W = f
	aE = bk
	aF = bk
	aG = 222
	goto M
aC:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	aw = bi
	O = f
	goto O
aI:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cX
	O = bj
	goto O
aD:
	bm = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto aE
	}
	aD = 223
	goto L
f:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT <= 1073741823 {
		goto aJ
	}
	aK = c
	A = G
	goto D
aF:
	c5 = m.Env.PyObject_GetAttr(m, z, bo)
	a = m.M
	t = c5
	goto aG
aH:
	bq = 0
	g = Fn553(m, t, bq, bq)
	a = m.M
	if g == 0 {
		ac = c
		ad = t
		ae = 224
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt + 1
aK:
	E = m.Env.PyList_New(m, int32(0))
	a = m.M
	if E == 0 {
		W = g
		aE = g
		aF = c
		aG = 224
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	h = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483645), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto Q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto R
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if h == 0 {
		aD = 224
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G14
	if bA == c8 {
		goto aL
	}
	c9 = m.G13
	if bA != c9 {
		goto aM
	}
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if bB <= 1073741823 {
		goto aN
	}
	T = 0
	d = h
	F = 0
o:
	n = T
	j = 0
p:
	if F != 0 {
		goto aO
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G14
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc != dd {
		goto aP
	}
	if bG <= n {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(de+n<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bH < 1073741824 {
		aA = ay
		bJ = bH
		goto T
	}
	aB = ay
U:
	U = n + 1
	k = aB
aQ:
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
	aC = 0
	bQ = m.Env.PySequence_Contains(m, c, k)
	a = m.M
	if aC <= bQ {
		goto aR
	}
	o = d
	u = k
	v = c
	w = aC
	x = 225
	goto c
V:
	if 1073741823 < ax {
		T = Q
		d = R
		F = S
		goto o
	}
	bF = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		T = Q
		d = R
		F = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	T = Q
	d = R
	F = S
	goto o
aM:
	P = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if P != 0 {
		goto aS
	}
	Y = 0
	Z = c
	aa = h
	ab = 224
	goto aA
aN:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	bD = 0
	Q = bD
	R = h
	ax = bC
	S = bD
	goto V
aS:
	da = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(da)+112))
	if bE == 0 {
		o = P
		u = 0
		v = c
		w = h
		x = 224
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = -1
	R = P
	ax = db
	S = bE
	goto V
aT:
	o = d
	u = k
	v = c
	w = aC
	x = 226
	goto c
g:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		G = j
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		G = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	G = j
	goto f
aO:
	bK = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bK != 0 {
		U = n
		k = bK
		goto aQ
	}
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto g
	}
	df = m.G25
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn471(m, bL, dg)
	a = m.M
	if dh != 0 {
		goto aU
	}
	o = d
	u = j
	v = c
	w = 0
	x = 224
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
	aB = aA
	goto U
aP:
	if bG <= n {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bI {
		aB = az
		goto U
	}
	aA = az
	bJ = bI
	goto T
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aR:
	if bQ != 0 {
		n = U
		j = k
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bR <= V {
		goto W
	}
	if V <= bR>>1 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(di+V<<2))) = k
	n = U
	j = k
	goto p
W:
	dj = m.Env.PyList_Append(m, c, k)
	a = m.M
	if dj != -1 {
		n = U
		j = k
		goto p
	}
	goto aT
aJ:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	aI = bU
	cb = G
	cc = c
	aJ = c
	goto ax
aB:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		p = Z
		y = ab
		q = Y
		goto a
	}
	b5 = Z
	b6 = aa
	b7 = ab
	b8 = Y
	goto au
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cY, b, c, cZ, c0, aP, c1, c2, c3, F, aQ, c4, c5, aR, aS, T int32
	var c6, aT, U, aU, ap, c7, c8, aV, aq, d, G, aW, aX, aY, e, c9 int32
	var da, aZ, db, ar, a0, as, a1, a2, at, au, a3, a4, dc, dd, de, av int32
	var a5, a6, a7, a8, a9, q, ba, V, bb, bc, H, df, dg, dh, di, bd int32
	var be, bf, z, bg, bh, dj, dk, g, bi, bj, r, bk, dl, dm, dn, do int32
	var bl, bm, bn, bo, bp, bq, br, dp, aw, dq, I, bs, bt, dr, ds, dt int32
	var bu, h, bv, du, ax, dv, J, bw, bx, dw, dx, dy, by, i, dz, dA int32
	var ay, az, bz, bA, bB, bC, K, bD, A, bE, dB, L, bF, bG, bH, bI int32
	var dC, dD, aA, aB, bJ, bK, bL, bM, bN, bO, B, N, dE, bP, dF, dG int32
	var W, bQ, bR, bS, bT, bU, bV, bW, bX, aC, dH, bY, C, bZ, dI, b0 int32
	var b1, b2, b3, b4, dJ, aD, dK, O, b5, b6, dL, dM, dN, b7, f, b8 int32
	var dO, aE, dP, P, b9, ca, dQ, dR, dS, cb, j, dT, dU, aF, aG, cc int32
	var cd, ce, cf, Q, cg, ch, D, dV, s, ci, cj, ck, cl, X, cm, dW int32
	var cn, R, dX, dY, aH, aI, co, cp, cq, cr, cs, E, S, ct, dZ, cu int32
	var d0, d1, Y, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aJ, cG int32
	var d2, cH, Z, cI, cJ, cK, aK, aL, aM, cL, aa, ab, cM, k, l, n int32
	var o, p, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, cN, cO int32
	var t, u, v, w, x, cP, cQ, cR, cS, cT, cU, cV, cW, y, aN, d3 int32
	var cX, ao, aO int32
	cY = m.G0
	b = cY - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cZ {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		aO = 0
	}
u:
	m.G0 = b + 32
	return aO
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1003(m, l0)
	a = m.M
	aO = ao
	goto u
b:
	aN = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d3 == aN {
		ao = aN
		goto d
	}
	cX = m.G1
	Fn1103(m)
	a = m.M
	Fn992(m, cX+25433, y, cX+4056)
	a = m.M
	ao = aN
	goto d
e:
	if t == 0 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cP {
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	if cQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if w == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		y = u
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		y = u
		goto b
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		y = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = u
	goto b
v:
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		t = ai
		u = aj
		v = al
		w = am
		x = an
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		t = ai
		u = aj
		v = al
		w = am
		x = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	t = ai
	u = aj
	v = al
	w = am
	x = an
	goto e
k:
	if ae == 0 {
		t = ac
		u = ad
		v = af
		w = ag
		x = ah
		goto e
	}
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = ag
	an = ah
	goto v
a:
	ac = 0
	ad = k
	ae = l
	af = n
	ag = o
	ah = p
	goto k
l:
	aW = 4
	aX = b + aW
	aY = b | aW
	e = aq
c:
	if G != 0 {
		goto Z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = m.G14
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c9 != da {
		goto aa
	}
	if aZ <= e {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(db+e<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if a0 < 1073741824 {
		a2 = a0
		at = ar
		goto w
	}
	au = ar
x:
	q = e + 1
	ba = au
ab:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	if V == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = m.G18
	if H == df {
		goto y
	}
	dg = m.G17
	if H == dg {
		goto y
	}
	dh = m.G5
	if H != dh {
		goto ac
	}
y:
	di = m.G18
	bf = base.B2i32(H == di)
ad:
	if bf == 0 {
		e = q
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
ae:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	g = m.Env.PyObject_VectorcallMethod(m, dk, b, int32(-2147483647), bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	r = 0
	bk = 59
	if g == r {
		aa = bk
		ab = r
		goto g
	}
	dl = m.G18
	if g == dl {
		goto A
	}
	dm = m.G17
	if g == dm {
		goto A
	}
	dn = m.G5
	if g != dn {
		goto af
	}
A:
	do = m.G18
	bo = base.B2i32(g == do)
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if bo != 0 {
		goto ah
	}
	br = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6])))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[7])))
	dq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aw, dq)
	a = m.M
	if I == 0 {
		goto ai
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		h = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bs + 1
	h = I
C:
	bv = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[6])))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[8])))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, du, ax, dv)
	a = m.M
	if J == 0 {
		goto aj
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		i = J
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bw + 1
	i = J
D:
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G12
	if dz == dA {
		goto ak
	}
	K = i
	bD = aX
	A = 0
	bE = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	L = Fn982(m, K, bD, bE)
	a = m.M
	if A == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if L != 0 {
		goto am
	}
	aL = 0
F:
	k = 64
	l = d
	n = 0
	o = h
	p = aL
	goto a
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	if l2 == ap {
		goto an
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = c8
	d = aU
	G = c7
	goto l
X:
	c0 = m.G5
	if l2 == c0 {
		goto ao
	}
	aP = 51
	if l2 == 0 {
		y = aP
		goto b
	}
	c1 = m.G1
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+36494)
	a = m.M
	y = aP
	goto b
ao:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c4 = m.G14
	if aQ == c4 {
		goto ap
	}
	c5 = m.G13
	if aQ != c5 {
		goto aq
	}
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		aS = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
	aS = 0
ar:
	aq = 0
	d = F
	G = aS
	goto l
aq:
	T = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if T == 0 {
		y = 56
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	if aT != 0 {
		aq = -1
		d = T
		G = aT
		goto l
	}
	U = 0
	ai = U
	aj = 56
	ak = T
	al = U
	am = U
	an = U
	goto v
an:
	aV = 0
	k = 76
	l = aU
	n = aV
	o = aV
	p = ap
	goto a
g:
	cM = 0
	k = aa
	l = d
	n = cM
	o = cM
	p = ab
	goto a
o:
	cL = 0
	k = 60
	l = d
	n = cL
	o = cL
	p = aM
	goto a
p:
	aK = 0
	k = 68
	l = d
	n = aK
	o = aK
	p = aK
	goto a
G:
	k = 72
	l = d
	n = 0
	o = cK
	p = f
	goto a
H:
	cK = 0
	goto G
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cG {
		cH = aJ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cG + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cH = d2
at:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		goto q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aO = cH
	goto u
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto I
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		ao = a7
		goto d
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	ao = a9
	goto d
Z:
	a3 = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a3 != 0 {
		q = e
		ba = a3
		goto ab
	}
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto f
	}
	dc = m.G25
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = Fn1014(m, a4, dd)
	a = m.M
	if de != 0 {
		goto au
	}
	av = 0
	k = 56
	l = d
	n = av
	o = av
	p = av
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
	au = at
	goto x
aa:
	if aZ <= e {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+16+e<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		au = as
		goto x
	}
	a2 = a1
	at = as
	goto w
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ac:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if bd <= be {
		bf = be
		goto ad
	}
	aa = 57
	ab = bd
	goto g
af:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bl <= bm {
		bo = bm
		goto ag
	}
	bn = 0
	ac = g
	ad = bk
	ae = d
	af = bn
	ag = bl
	ah = bn
	goto k
J:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	e = q
	goto c
ah:
	aC = 67
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = m.Env.PyObject_Size(m, dH)
	a = m.M
	if bY == -1 {
		aa = aC
		ab = r
		goto g
	}
	C = m.Env.PyLong_FromSsize_t(m, bY)
	a = m.M
	if C == 0 {
		aa = aC
		ab = r
		goto g
	}
	bZ = 0
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = Fn1102(m, C, dI)
	a = m.M
	if bZ <= b0 {
		goto av
	}
	b1 = 0
	ac = C
	ad = aC
	ae = d
	af = b1
	ag = b1
	ah = bZ
	goto k
ai:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aw
	}
	dr = m.G22
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bt, ds)
	a = m.M
	if dt == 0 {
		aM = r
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bu = Fn995(m, aw)
	a = m.M
	if bu == 0 {
		aM = r
		goto o
	}
	h = bu
	goto C
aj:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ax
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bx, dx)
	a = m.M
	if dy == 0 {
		aL = r
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	by = Fn995(m, ax)
	a = m.M
	if by == 0 {
		aL = r
		goto F
	}
	i = by
	goto D
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bz + 1
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bA {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA + 1
az:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	K = ay
	bD = b
	A = az
	bE = 2
	goto al
am:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dD = m.G12
	if dC == dD {
		goto aA
	}
	bN = -2147483644
	bO = aY
	B = 0
	N = h
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	bP = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	W = Fn982(m, N, bO, bN)
	a = m.M
	if B == 0 {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if W != 0 {
		goto aC
	}
	aM = 0
	goto o
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + 1
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bN = 5
	bO = b
	B = aB
	N = aA
	goto aB
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		e = q
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		e = q
		goto c
	}
	cF = W
	goto J
av:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if b0 == 0 {
		goto as
	}
	b4 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6])))
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[7])))
	dK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aD, dK)
	a = m.M
	if O == 0 {
		goto aF
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		f = O
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b5 + 1
	f = O
P:
	b8 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[6])))
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[8])))
	dP = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aE, dP)
	a = m.M
	if P == 0 {
		goto aG
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		j = P
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b9 + 1
	j = P
Q:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = m.G12
	if dT == dU {
		goto aH
	}
	Q = j
	cg = aX
	ch = -2147483647
	D = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	s = Fn982(m, Q, cg, ch)
	a = m.M
	if D == 0 {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto s
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	if cj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	X = 0
	if s == X {
		cK = X
		goto G
	}
	cm = 73
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cn = m.Env.PyObject_Size(m, dW)
	a = m.M
	if cn == -1 {
		k = cm
		l = d
		n = s
		o = X
		p = f
		goto a
	}
	R = m.Env.PyLong_FromSsize_t(m, cn)
	a = m.M
	if R == 0 {
		k = cm
		l = d
		n = s
		o = X
		p = f
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = m.G12
	if dX == dY {
		goto aJ
	}
	cs = -2147483643
	E = 0
	S = f
	ct = aY
aK:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	cu = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	Y = Fn982(m, S, ct, cs)
	a = m.M
	if E == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	cz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	if Y == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		e = q
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		e = q
		goto c
	}
	cF = Y
	goto J
aF:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aL
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, b6, dM)
	a = m.M
	if dN == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	b7 = Fn995(m, aD)
	a = m.M
	if b7 == 0 {
		goto p
	}
	f = b7
	goto P
aG:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aM
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, ca, dR)
	a = m.M
	if dS == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	cb = Fn995(m, aE)
	a = m.M
	if cb == 0 {
		goto H
	}
	j = cb
	goto Q
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cc + 1
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cd + 1
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	Q = aF
	cg = b
	ch = 2
	D = aG
	goto aI
aJ:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
aP:
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp + 1
aQ:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cs = 6
	E = aI
	S = aH
	ct = b
	goto aK
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, cq, b, T, z, U, aB, V, aC, W, aD, X, aE, Y, aF, cr int32
	var cs, Z, aG, aa, ab, ac, aH, aI, aJ, ad, ae, ct, aK, aL, cu, cv int32
	var af, aM, ag, aN, cw, aO, cx, cy, aP, cz, aQ, cA, aR, A, aS, cB int32
	var aT, cC, aU, B, aV, cD, aW, cE, aX, C, aY, ah, ai, aZ, cF, a0 int32
	var a1, aj, h, i, cG, cH, cI, cJ, a2, ak, D, a3, a4, E, a5, a6 int32
	var a7, F, a8, al, am, an, ao, a9, ap, ba, cK, bb, cL, bc, aq, cM int32
	var bd, cN, be, ar, cO, bf, cP, bg, j, k, l, bh, bi, cQ, as, cR int32
	var r, bj, s, cS, bk, bl, cT, cU, cV, bm, cW, cX, cY, bn, c, cZ int32
	var c0, c1, c2, c3, bo, at, au, bp, bq, c4, br, c5, av, c6, t, bs int32
	var bt, c7, c8, c9, bu, da, aw, db, u, bv, bw, dc, dd, de, bx, by int32
	var bz, f, df, dg, ax, ay, bA, bB, bC, bD, bE, v, n, bF, bG, bH int32
	var bI, bJ, bK, e, dh, bL, di, bM, dj, dk, g, G, bN, dl, dm, az int32
	var aA, bO, bP, bQ, bR, bS, w, o, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, d, b3, p, H, b4, b5, I, b6, b7, J, b8, b9, K, ca int32
	var cb, L, cc, cd, x, N, dn, do, dp, O, ce, cf, P, cg, ch, Q int32
	var ci, cj, R, ck, cl, S, cm, cn, co, y int32
	var cp, dq, dr, ds int64
	_, _, _ = cS, cV, dp
	q = 0
	cq = m.G0
	b = cq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	T = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	if l3 == q {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 44620
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	cS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	bk = s + 6718
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	if l2 < 2 {
		goto T
	}
	bl = 5
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, s+124398, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	co = m.G1
	Fn2087(m, co+44453, 248, co+4378)
	a = m.M
	y = 0
f:
	m.G0 = b + 128
	return y
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 44620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27538
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, N+124398, b+32)
	a = m.M
	goto d
V:
	x = i + 2
	goto b
W:
	x = i + 3
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		y = p
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		y = p
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		y = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = p
	goto f
a:
	b3 = m.G1
	Fn2087(m, b3+44453, d, b3+4378)
	a = m.M
	p = 0
	goto k
p:
	cZ = m.G18
	if c == cZ {
		goto z
	}
	c0 = m.G17
	if c == c0 {
		goto z
	}
	c1 = m.G5
	if c != c1 {
		goto X
	}
z:
	c2 = m.G18
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = c3
	bp = base.B2i32(c == c2)
Y:
	if 1073741823 < au {
		goto A
	}
	bq = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	c4 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[16])))
	if bp == 0 {
		goto Z
	}
	c5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[17])))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, br, av, c6)
	a = m.M
	if t == 0 {
		goto aa
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		e = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
	e = t
B:
	dh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[18])))
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bM == 0 {
		goto ab
	}
	dj = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = dj
ac:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto ad
	}
	if 1073741823 < G {
		goto C
	}
	bN = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dm = m.G12
	if dl == dm {
		goto ae
	}
	bS = b + 64 | 4
	w = g
	o = 0
	bT = -2147483644
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bU = Fn2073(m, w, bS, bT)
	a = m.M
	if o == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if bU != 0 {
		p = bU
		goto k
	}
	d = 257
	goto a
ag:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto E
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bm, cX)
	a = m.M
	if cY != 0 {
		goto ah
	}
	d = 256
	goto a
c:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[16])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[17])))
	cR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, as, cR)
	a = m.M
	if r == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		c = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 1
	c = r
	goto p
t:
	ak = 0
	switch l2 + -2 {
	case 0:
		al = q
		am = ak
		an = ak
		goto F
	case 1:
		a6 = ak
		a7 = q
		goto G
	case 2:
		a4 = q
		goto H
	case 3:
		goto ai
	default:
		goto Q
	}
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+87)))
	if cs&4 == 0 {
		goto aj
	}
	Z = l2 << 2
	aG = l1 + Z
	aa = b + 64 + Z
	ab = 0
ak:
	ac = ab << 2
	aH = *(*int32)(unsafe.Add(a, uint32(l3+16+ac)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aI == 0 {
		goto al
	}
	aJ = aI
	ad = aa + 4
	ae = b + 96 + Z
am:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ct == aH {
		goto an
	}
	aK = 4
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aL != 0 {
		aJ = aL
		ad = ad + aK
		ae = ae + aK
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cu = m.G1
	cv = Fn2190(m, aH, b+64, aa, b+124, cu+44620)
	a = m.M
	switch cv + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ao
	}
I:
	aO = ab + 1
	if aO != z {
		ab = aO
		goto ak
	}
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		A = aP
		goto aq
	}
	cz = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aQ {
		goto ar
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aQ + 1
ar:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	A = aR
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aS != 0 {
		B = aS
		goto as
	}
	cB = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aT {
		goto at
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aT + 1
at:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	B = aU
as:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV != 0 {
		C = aV
		goto au
	}
	cD = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aW {
		goto av
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	C = aX
au:
	if 1 < l2 {
		j = C
		k = A
		l = B
		goto c
	}
	aY = (2 - l2) & 3
	if aY == 0 {
		aj = l2
		goto aw
	}
	ah = b + 96 + l2<<2
	ai = l2
	aZ = aY
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cF == 0 {
		x = ai
		goto b
	}
	a0 = ai + 1
	a1 = aZ + -1
	if a1 != 0 {
		ah = ah + 4
		ai = a0
		aZ = a1
		goto ax
	}
	aj = a0
aw:
	if uint32(l2+1) < 3 {
		j = C
		k = A
		l = B
		goto c
	}
	h = b + 96 + aj<<2
	i = aj
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if cG == 0 {
		x = i
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if cH != 0 {
		goto az
	}
	x = i + 1
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto w
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto x
P:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto y
aj:
	cx = m.G1
	cy = Fn2192(m, l3, b+64, b+96, l2, z, cx+44620, 1)
	a = m.M
	if cy < 0 {
		goto d
	}
	goto ap
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(aG+ac)))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+cw<<2))) = ag
	goto I
an:
	af = *(*int32)(unsafe.Add(a, uint32(aG+ac)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	goto I
az:
	cI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if cI == 0 {
		goto V
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cJ == 0 {
		goto W
	}
	a2 = i + 4
	if a2 != 2 {
		h = h + 16
		i = a2
		goto ay
	}
	j = C
	k = A
	l = B
	goto c
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	if am != 0 {
		aq = am
		goto aJ
	}
	cK = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bb {
		goto aK
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = bb + 1
aK:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	aq = bc
aJ:
	if an != 0 {
		ar = an
		goto aL
	}
	cM = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bd {
		goto aM
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bd + 1
aM:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	ar = be
aL:
	if al != 0 {
		j = al
		k = aq
		l = ar
		goto c
	}
	cO = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < bf {
		goto aN
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = bf + 1
aN:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	j = bg
	k = aq
	l = ar
	goto c
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	al = a7
	am = F
	an = a6
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	a6 = E
	a7 = a4
	goto G
ai:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	a4 = D
	goto H
R:
	bk = s + 7192
	goto S
T:
	bl = 2
	goto U
E:
	bn = Fn2090(m, as)
	a = m.M
	if bn != 0 {
		c = bn
		goto p
	}
	d = 256
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
J:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	d = b2
	goto a
r:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = m.G12
	if df == dg {
		goto aR
	}
	bE = b + 64 | 4
	v = f
	n = 0
	bF = -2147483644
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bG = Fn2073(m, v, bE, bF)
	a = m.M
	if n == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if bG != 0 {
		p = bG
		goto k
	}
	d = 263
	goto a
aT:
	if at <= 1073741823 {
		goto aU
	}
	d = 256
	goto a
X:
	bo = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo < 0 {
		goto aT
	}
	au = at
	bp = bo
	goto Y
Z:
	da = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[19])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, aw, db)
	a = m.M
	if u == 0 {
		goto aV
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		f = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
	f = u
	goto r
aa:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto L
	}
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bt, c8)
	a = m.M
	if c9 != 0 {
		goto aW
	}
	d = 257
	goto a
L:
	bu = Fn2090(m, av)
	a = m.M
	if bu != 0 {
		e = bu
		goto B
	}
	d = 257
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aV:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto M
	}
	dc = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bw, dd)
	a = m.M
	if de != 0 {
		goto aX
	}
	d = 263
	goto a
M:
	bx = Fn2090(m, aw)
	a = m.M
	if bx != 0 {
		f = bx
		goto r
	}
	d = 263
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aU:
	by = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	bz = 256
	if by == 0 {
		b1 = c
		b2 = bz
		goto J
	}
	d = bz
	goto a
aR:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA + 1
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB + 1
aZ:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bE = b + 64
	v = ax
	n = ay
	bF = 5
	goto aS
ab:
	dk = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = dk
	goto ac
ad:
	if G <= 1073741823 {
		goto a0
	}
	d = 257
	goto a
ae:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bO + 1
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bS = b + 64
	w = az
	o = aA
	bT = 5
	goto af
a0:
	bZ = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b0 = 257
	if bZ != 0 {
		d = b0
		goto a
	}
	b1 = e
	b2 = b0
	goto J
}
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, V, cb, F, at, W, au, X, av, Y, aw, Z, ax, aa, cc int32
	var cd, ab, ay, ac, az, ad, aA, ae, aB, G, ce, cf, cg, af, ch, ci int32
	var aC, aD, ag, aE, ah, cj, aF, aG, ai, x, y, ck, cl, cm, cn, aH int32
	var aI, z, c, aJ, A, o, co, cp, cq, cr, aK, aL, cs, ct, cu, cv int32
	var aM, aN, p, cw, aO, cx, aP, cy, cz, q, aQ, H, cA, aR, cB, aS int32
	var cC, cD, g, aT, aU, aV, cE, cF, aj, B, aW, ak, aX, aY, aZ, I int32
	var a0, a1, a2, a3, cG, cH, cI, cJ, a4, a5, cK, a6, cL, a7, cM, cN int32
	var f, a8, al, C, cO, cP, u, a9, ba, bb, bc, bd, be, bf, am, i int32
	var J, bg, cQ, cR, cS, cT, bh, bi, bj, bk, bl, bm, bn, v, cU, an int32
	var bo, cV, cW, bp, cX, bq, br, bs, bt, bu, bv, r, cY, bw, cZ, bx int32
	var c0, c1, j, ao, c2, by, c3, bz, c4, c5, h, K, bA, bB, c6, c7 int32
	var bC, bD, ap, bE, bF, bG, bH, bI, k, l, s, n, bJ, bK, bL, bM int32
	var bN, bO, aq, ar, as, d, e, bP, w, t, bQ, bR, L, bS, bT, N int32
	var bU, bV, O, bW, bX, P, bY, bZ, D, Q, c8, c9, da, R, b0, b1 int32
	var S, b2, b3, T, b4, b5, U, b6, b7, b8, E int32
	var b9, db, dc int64
	_, _ = cg, da
	ca = m.G0
	b = ca - 112
	m.G0 = b
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	V = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	db = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dc
	if l3 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto t
	}
	at = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 14278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27538
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+124398, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	b8 = m.G1
	Fn3445(m, b8+14261, 264, b8+4445)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 14278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, Q+124398, b+32)
	a = m.M
	goto d
R:
	D = y + 2
	goto c
S:
	D = y + 3
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
T:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	co = m.G18
	if z == co {
		goto x
	}
	cp = m.G17
	if z == cp {
		goto x
	}
	cq = m.G5
	if z != cq {
		goto U
	}
x:
	cr = m.G18
	aL = base.B2i32(z == cr)
V:
	if aL != 0 {
		goto W
	}
	cs = m.G18
	if A == cs {
		goto y
	}
	ct = m.G17
	if A == ct {
		goto y
	}
	cu = m.G5
	if A != cu {
		goto X
	}
y:
	cv = m.G18
	aN = base.B2i32(A == cv)
Y:
	if aN == 0 {
		goto Z
	}
W:
	p = Fn3635(m, z, A)
	a = m.M
	if p != 0 {
		goto aa
	}
	d = c
	e = 267
a:
	bP = m.G1
	Fn3445(m, bP+14261, e, bP+4445)
	a = m.M
	w = d
	t = 0
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		E = t
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		E = t
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		E = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = t
	goto f
A:
	aC = 0
	aD = (aC - l2) & 3
	if aD == aC {
		ai = l2
		goto ab
	}
	ag = b + 96 + l2<<2
	aE = aD
	ah = l2
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cj == 0 {
		D = ah
		goto c
	}
	aF = ah + 1
	aG = aE + -1
	if aG != 0 {
		ag = ag + 4
		aE = aG
		ah = aF
		goto ac
	}
	ai = aF
ab:
	if uint32(l2+-1) < 3 {
		goto g
	}
	x = b + 96 + ai<<2
	y = ai
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if ck == 0 {
		D = y
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cl != 0 {
		goto ae
	}
	D = y + 1
	goto c
O:
	af = 0
	ch = m.G1
	ci = Fn3571(m, l3, at, b+64, af, b+96, l2, F, ch+14278, af)
	a = m.M
	if ci < af {
		goto d
	}
	goto A
t:
	if l2 != 4 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	goto g
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = 0
	cc = m.G1
	cd = Fn3571(m, l3, at, b+64, aa, b+96, l2, F, cc+14278, aa)
	a = m.M
	if cd < aa {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto A
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	goto v
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto w
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cm == 0 {
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cn == 0 {
		goto S
	}
	aH = 4
	aI = y + aH
	if aI != aH {
		x = x + 16
		y = aI
		goto ad
	}
	goto g
U:
	aK = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= aK {
		aL = aK
		goto V
	}
	d = c
	e = 266
	goto a
o:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ar
	e = as
	goto a
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto B
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if l == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if k == 0 {
		d = c
		e = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		d = c
		e = n
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		d = c
		e = n
		goto a
	}
	aq = k
	ar = c
	as = n
	goto o
Z:
	cG = m.G18
	if c == cG {
		goto C
	}
	cH = m.G17
	if c == cH {
		goto C
	}
	cI = m.G5
	if c != cI {
		goto an
	}
C:
	cJ = m.G18
	a5 = base.B2i32(c == cJ)
ao:
	if a5 == 0 {
		r = c
		goto q
	}
	cK = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[23])))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if a7 == 0 {
		goto ap
	}
	cM = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, o, a6)
	a = m.M
	f = cM
aq:
	if f != 0 {
		goto ar
	}
	d = c
	e = 268
	goto a
X:
	aM = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= aM {
		aN = aM
		goto Y
	}
	d = c
	e = 266
	goto a
aa:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[23])))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aP == 0 {
		goto as
	}
	cy = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	q = cy
at:
	aQ = 0
	H = 267
	if q != 0 {
		goto au
	}
	k = 0
	l = aQ
	s = p
	n = H
	goto b
as:
	cz = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	q = cz
	goto at
au:
	cA = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[24])))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aS == 0 {
		goto av
	}
	cC = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, q, aR)
	a = m.M
	g = cC
aw:
	if g == 0 {
		k = q
		l = aQ
		s = p
		n = H
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aj = 0
	B = m.Env.PyObject_VectorcallMethod(m, cF, b+64, int32(-2147483646), aj)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto r
	}
	ak = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		aY = ak
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX
ay:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if B != 0 {
		goto az
	}
	k = aj
	l = 0
	s = p
	n = H
	goto b
av:
	cD = m.Env.PyObject_GetAttr(m, q, aR)
	a = m.M
	g = cD
	goto aw
az:
	I = Fn3635(m, p, B)
	a = m.M
	if I == 0 {
		k = aj
		l = B
		s = p
		n = H
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		w = c
		t = I
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		w = c
		t = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = c
	t = I
	goto h
an:
	a4 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto ao
	}
	d = c
	e = 268
	goto a
q:
	cY = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[23])))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bx == 0 {
		goto aA
	}
	c0 = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, o, bw)
	a = m.M
	j = c0
aB:
	ao = 270
	if j == 0 {
		d = r
		e = ao
		goto a
	}
	c2 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[24])))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bz == 0 {
		goto aC
	}
	c4 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, j, by)
	a = m.M
	h = c4
aD:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto aE
	}
	if 1073741823 < K {
		goto F
	}
	bA = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bC = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto s
	}
	ap = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		bF = ap
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE
aG:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if bC == 0 {
		d = r
		e = ao
		goto a
	}
	w = r
	t = bC
	goto h
ap:
	cN = m.Env.PyObject_GetAttr(m, o, a6)
	a = m.M
	f = cN
	goto aq
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aH:
	al = 0
	C = Fn3588(m, c, al, al)
	a = m.M
	if C == 0 {
		k = al
		l = f
		s = f
		n = 268
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	u = m.Env.PyObject_VectorcallMethod(m, cP, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bf = 268
	if u == 0 {
		d = c
		e = bf
		goto a
	}
	am = 0
	i = Fn3588(m, u, am, am)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if i == am {
		goto aI
	}
	if 1073741823 < J {
		goto J
	}
	bg = J + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	cQ = m.G18
	if i == cQ {
		goto K
	}
	cR = m.G17
	if i == cR {
		goto K
	}
	cS = m.G5
	if i != cS {
		goto aJ
	}
K:
	cT = m.G18
	bl = base.B2i32(i == cT)
aK:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if bl == 0 {
		r = c
		goto q
	}
	v = m.Env.PyList_New(m, int32(1))
	a = m.M
	if v != 0 {
		goto aL
	}
	d = c
	e = 269
	goto a
aI:
	if 1073741823 < J {
		d = c
		e = bf
		goto a
	}
	bj = J + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	bk = 268
	if bj != 0 {
		d = c
		e = bk
		goto a
	}
	aq = u
	ar = c
	as = bk
	goto o
aJ:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bh <= bi {
		bl = bi
		goto aK
	}
	k = bh
	l = 0
	s = i
	n = 268
	goto b
aL:
	cU = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[27])))
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bo {
		bp = an
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bo + 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[27])))
	bp = cW
aM:
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bp
	bq = m.Env.PyNumber_Add(m, v, c)
	a = m.M
	if bq == 0 {
		br = 0
		k = br
		l = br
		s = v
		n = 269
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	r = bq
	goto q
aA:
	c1 = m.Env.PyObject_GetAttr(m, o, bw)
	a = m.M
	j = c1
	goto aB
aC:
	c5 = m.Env.PyObject_GetAttr(m, j, by)
	a = m.M
	h = c5
	goto aD
aE:
	if 1073741823 < K {
		d = r
		e = ao
		goto a
	}
	bH = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	bI = 270
	if bH == 0 {
		aq = j
		ar = r
		as = bI
		goto o
	}
	d = r
	e = bI
	goto a
}
func Fn4048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, b, aF, ct, O, aG, ag, aH, ah, aI, ai, cu, cv, aj, aJ, ak int32
	var aK, P, cw, cx, cy, al, cz, cA, aL, am, an, aM, cB, aN, aO, ao int32
	var p, q, cC, cD, cE, cF, aP, cG, aQ, ap, g, cH, aR, cI, cJ, i int32
	var aS, cK, aT, cL, aU, cM, cN, c, aV, aW, aX, cO, cP, B, C, aY int32
	var aZ, aq, ar, a0, a1, Q, k, n, R, a2, r, a3, a4, a5, a6, as int32
	var h, a7, a8, cQ, cR, cS, cT, a9, ba, bb, bc, bd, cU, at, be, S int32
	var cV, cW, cX, bf, s, cY, cZ, D, bg, bh, au, c0, c1, E, bi, bj int32
	var bk, av, bl, bm, bn, bo, bp, c2, aw, c3, F, bq, br, c4, c5, c6 int32
	var bs, j, c7, c8, ax, ay, bt, bu, bv, bw, bx, t, G, by, bz, d int32
	var bA, bB, bC, bD, bE, bF, c9, da, H, I, bG, bH, az, aA, bI, bJ int32
	var l, o, T, U, bK, u, bL, bM, bN, bO, bP, J, bQ, bR, db, dc int32
	var v, bS, bT, bU, bV, V, bW, bX, bY, bZ, b0, dd, de, b1, b2, b3 int32
	var W, X, Y, b4, b5, K, w, x, y, b6, b7, b8, b9, aB, aC, aD int32
	var e, f, ca, Z, cb, cc, cd, ce, aa, z, aE, cf, cg, ch, ci, A int32
	var ab, cj, ck, ac, cl, cm, L, ad, df, dg, dh, ae, cn, co, af, cp int32
	var cq, cr, N int32
	var di int64
	_, _ = cy, dh
	cs = m.G0
	b = cs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aF = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	di = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	if l3 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto p
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto q
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 63995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27538
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, P+124398, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	cr = m.G1
	Fn3922(m, cr+63967, 152, cr+2454)
	a = m.M
	N = 0
e:
	m.G0 = b + 80
	return N
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 63995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 27538
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ad+124398, b+32)
	a = m.M
	goto c
U:
	L = p + 2
	goto b
V:
	L = p + 3
	goto b
f:
	cG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[30])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aR == 0 {
		goto W
	}
	cI = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	i = cI
X:
	if i != 0 {
		goto Y
	}
	aS = m.G1
	Fn3922(m, aS+63967, 154, aS+2454)
	a = m.M
	A = 0
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		N = A
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		N = A
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		N = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	N = A
	goto e
s:
	aL = (2 - l2) & 3
	if aL == 0 {
		ao = l2
		goto Z
	}
	am = l2
	an = b + 72 + l2<<2
	aM = aL
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if cB == 0 {
		L = am
		goto b
	}
	aN = am + 1
	aO = aM + -1
	if aO != 0 {
		am = aN
		an = an + 4
		aM = aO
		goto aa
	}
	ao = aN
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ao
	q = b + 72 + ao<<2
ab:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if cC == 0 {
		L = p
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cD != 0 {
		goto ac
	}
	L = p + 1
	goto b
R:
	al = 0
	cz = m.G1
	cA = Fn4005(m, l3, aG, b+56, al, b+72, l2, O, cz+63995, al)
	a = m.M
	if cA < al {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = 0
	cu = m.G1
	cv = Fn4005(m, l3, aG, b+56, ai, b+72, l2, O, cu+63995, ai)
	a = m.M
	if cv < ai {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
S:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto q
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cE == 0 {
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cF == 0 {
		goto V
	}
	aP = p + 4
	if aP != 2 {
		p = aP
		q = q + 16
		goto ab
	}
	goto f
W:
	cJ = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	i = cJ
	goto X
Y:
	cK = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[31])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aU == 0 {
		goto ah
	}
	cM = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	c = cM
ai:
	if c != 0 {
		goto aj
	}
	Z = i
	cb = 154
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	ce = m.G1
	Fn3922(m, ce+63967, cb, ce+2454)
	a = m.M
	aa = 0
	if c == aa {
		A = aa
		goto r
	}
	z = aa
	aE = aa
u:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if z == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = aE
	goto r
ah:
	cN = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	c = cN
	goto ai
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
al:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G12
	if cO == cP {
		goto am
	}
	Q = b + 60
	k = 0
	n = c
	R = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	a2 = 0
	r = Fn3921(m, n, Q, R, a2)
	a = m.M
	if k == a2 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if r != 0 {
		goto an
	}
	e = 0
	f = 155
a:
	ca = m.G1
	Fn3922(m, ca+63967, f, ca+2454)
	a = m.M
	z = e
	aE = 0
	goto u
am:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
ap:
	aq = 2
	ar = b + 56
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		Q = ar
		k = C
		n = B
		R = aq
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		Q = ar
		k = C
		n = B
		R = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = ar
	k = C
	n = B
	R = aq
	goto j
an:
	as = 0
	h = Fn4037(m, r, as, as)
	a = m.M
	if h != 0 {
		goto aq
	}
	K = r
	w = 0
	x = as
	y = 155
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	if x == 0 {
		e = w
		f = y
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		e = w
		f = y
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		e = w
		f = y
		goto a
	}
	aB = w
	aC = x
	aD = y
A:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	e = aB
	f = aD
	goto a
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cQ = m.G18
	if h == cQ {
		goto C
	}
	cR = m.G17
	if h == cR {
		goto C
	}
	cS = m.G5
	if h != cS {
		goto ar
	}
C:
	cT = m.G18
	bb = base.B2i32(h == cT)
as:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if bb == 0 {
		goto at
	}
	cU = m.G1
	at = 0
	be = 156
	S = m.Env.PyObject_Repr(m, ap)
	a = m.M
	if S == at {
		e = at
		f = be
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[32])))
	cW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cX = m.G27
	if cW == cX {
		s = S
		goto au
	}
	bf = Fn4049(m, S, cV)
	a = m.M
	if bf == 0 {
		e = at
		f = be
		goto a
	}
	s = bf
au:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[33])))
	D = m.Env.PyUnicode_Concat(m, cZ, s)
	a = m.M
	if D != 0 {
		goto av
	}
	Z = s
	cb = 156
	goto ak
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		e = W
		f = Y
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 == 0 {
		aB = W
		aC = X
		aD = Y
		goto A
	}
	e = W
	f = Y
	goto a
ar:
	a9 = 0
	ba = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a9 <= ba {
		bb = ba
		goto as
	}
	W = a9
	X = h
	Y = 155
	goto E
at:
	bp = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[34])))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[35])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aw, c3)
	a = m.M
	if F == 0 {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		j = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
	j = F
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G12
	if c7 == c8 {
		goto ax
	}
	bx = b + 60
	t = 0
	G = j
	by = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	bz = 0
	d = Fn3921(m, G, bx, by, bz)
	a = m.M
	if t == bz {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if d == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
az:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G12
	if c9 == da {
		goto aB
	}
	l = 0
	o = c
	T = b + 60
	U = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bK = 0
	u = Fn3921(m, o, T, U, bK)
	a = m.M
	if l == bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bP = 158
	if u != 0 {
		goto aC
	}
	K = d
	w = d
	x = 0
	y = bP
	goto y
av:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c0 = m.G9
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	E = Fn3921(m, c1, b+60, -2147483647, au)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bk = 156
	if E == 0 {
		e = au
		f = bk
		goto a
	}
	av = 0
	Fn3955(m, E, av, av)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		e = av
		f = bk
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	bn = 0
	bo = 156
	if bm != 0 {
		e = bn
		f = bo
		goto a
	}
	aB = bn
	aC = E
	aD = bo
	goto A
m:
	e = 0
	f = 157
	goto a
aw:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aD
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, br, c5)
	a = m.M
	if c6 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bs = Fn3929(m, aw)
	a = m.M
	if bs == 0 {
		goto m
	}
	j = bs
	goto F
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bx = b + 56
	t = ay
	G = ax
	by = 2
	goto ay
aB:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bH + 1
aH:
	az = 2
	aA = b + 56
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		l = I
		o = H
		T = aA
		U = az
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		l = I
		o = H
		T = aA
		U = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = I
	o = H
	T = aA
	U = az
	goto n
aC:
	J = Fn4037(m, u, 1, 0)
	a = m.M
	if J == 0 {
		K = d
		w = d
		x = u
		y = bP
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	v = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if v == 0 {
		e = d
		f = 158
		goto a
	}
	V = Fn4032(m, v, ap)
	a = m.M
	if V == 0 {
		W = d
		X = v
		Y = 158
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	b1 = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if b1 != 0 {
		z = V
		aE = b1
		goto u
	}
	e = V
	f = 159
	goto a
}
func Fn4841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bR, b, bS, S, T, ar, bT, bU, u, K, bV, bW, bX, L, as int32
	var c, at, bY, bZ, au, b0, b1, N, b2, b3, b4, av, aw, b5, g, ax int32
	var U, b6, z, b7, b8, V, b9, ca, cb, n, cc, cd, ce, cf, cg, W int32
	var ay, az, ch, A, aA, aB, aC, ci, cj, aD, ck, cl, cm, h, cn, B int32
	var co, cp, X, cq, cr, cs, aE, o, ct, cu, cv, cw, cx, Y, aF, aG int32
	var aH, cy, C, aI, aJ, aK, aL, cz, cA, aM, f, aN, aO, aP, v, cB int32
	var cC, cD, aQ, cE, Z, aR, aS, aT, cF, cG, aU, cH, cI, cJ, i, cK int32
	var cL, D, cM, cN, aa, cO, cP, cQ, cR, aV, p, cS, cT, cU, cV, cW int32
	var ab, aW, aX, cX, cY, E, aY, aZ, cZ, a0, c0, ac, c1, F, a1, a2 int32
	var c2, c3, c4, c5, c6, a3, c7, ad, c8, G, a4, a5, c9, da, db, dc int32
	var dd, a6, j, a7, de, df, a8, dg, dh, di, w, dj, dk, ae, af, a9 int32
	var ba, bb, bc, bd, H, x, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var dl, bo, bp, bq, k, dm, br, dn, bs, do, dp, q, O, bt, dq, dr int32
	var ag, ah, bu, bv, bw, bx, I, by, y, bz, bA, bB, bC, bD, bE, bF int32
	var bG, ds, bH, bI, bJ, r, s, t, bK, bL, ai, aj, ak, d, e, bM int32
	var al, am, an, P, dt, Q, ao, ap, bN, l, R, bO, bP, bQ, J int32
	var du int64
	_, _ = bX, b4
	aq = 0
	bR = m.G0
	b = bR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	bS = m.G1
	du = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	if l3 == aq {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 78198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 124857
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, N+124398, b)
	a = m.M
b:
	bQ = m.G1
	Fn4792(m, bQ+78167, 56, bQ+1970)
	a = m.M
	J = 0
e:
	m.G0 = b + 64
	return J
s:
	ax = 70
	U = 0
	if g == U {
		d = U
		e = ax
		goto a
	}
	b6 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[40])))
	b7 = m.G5
	if z != b7 {
		goto R
	}
	b8 = m.G5
	if g != b8 {
		goto f
	}
	A = 1
g:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if A != 0 {
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G16
	cj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[39])))
	if aC == ci {
		goto T
	}
	ck = m.G35
	if aC != ck {
		goto U
	}
T:
	cl = Fn4834(m, c, aD)
	a = m.M
	h = cl
V:
	if h == 0 {
		d = U
		e = ax
		goto a
	}
	cn = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[41])))
	co = m.G5
	if B != co {
		goto W
	}
	cp = m.G5
	if h != cp {
		goto h
	}
	C = 1
i:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if C == 0 {
		goto X
	}
S:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
Y:
	aL = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aM = 0
	f = m.Env.PyObject_VectorcallMethod(m, cA, b+56, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if f != 0 {
		goto Z
	}
	d = aM
	e = 71
a:
	bM = m.G1
	Fn4792(m, bM+78167, e, bM+1970)
	a = m.M
	al = 0
	am = d
aa:
	if am == 0 {
		l = al
		goto c
	}
	an = al
	P = am
w:
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = an
	ao = dt
	ap = P
ab:
	if 1073741823 < ao {
		l = Q
		goto c
	}
	bN = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		l = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	l = Q
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		J = l
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		J = l
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		J = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	J = l
	goto e
ac:
	b5 = m.Env.PyObject_GetItem(m, c, au)
	a = m.M
	g = b5
	goto s
ad:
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
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G16
	bZ = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[39])))
	if at == bY {
		goto ae
	}
	b0 = m.G35
	if at != b0 {
		goto ac
	}
ae:
	b1 = Fn4834(m, c, au)
	a = m.M
	g = b1
	goto s
q:
	if l2 != 1 {
		goto Q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	c = L
	goto l
r:
	bT = m.G1
	bU = Fn4833(m, l3, l1+l2<<2, b+56, b+52, l2, S, bT+78198)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bU < 0 {
		goto ad
	}
	if l2 != 0 {
		c = u
		goto l
	}
	if u != 0 {
		c = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 78198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 124857
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, K+124398, b+32)
	a = m.M
	goto b
P:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto r
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = aj
	e = ak
	goto a
d:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		d = s
		e = t
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		d = s
		e = t
		goto a
	}
	ai = r
	aj = s
	ak = t
	goto m
ah:
	ch = m.Env.PyUnicode_Equal(m, g, z)
	a = m.M
	A = base.B2i32(ch != 0)
	goto g
f:
	n = m.Env.PyObject_RichCompare(m, g, z, int32(2))
	a = m.M
	if n != 0 {
		goto ai
	}
	r = g
	s = 0
	t = 70
	goto d
R:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = m.G10
	if V == b9 {
		goto f
	}
	ca = m.G26
	if V != ca {
		goto aj
	}
	if g != z {
		goto f
	}
	A = 1
	goto g
aj:
	cb = m.G27
	if V != cb {
		goto f
	}
	if g != z {
		goto ah
	}
	A = 1
	goto g
ai:
	cc = m.G18
	if n == cc {
		goto x
	}
	cd = m.G17
	if n == cd {
		goto x
	}
	ce = m.G5
	if n != ce {
		goto ak
	}
x:
	cf = m.G18
	W = base.B2i32(n == cf)
al:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if 0 <= W {
		A = W
		goto g
	}
	r = g
	s = 0
	t = 70
	goto d
ak:
	cg = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	W = cg
	goto al
n:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G16
	cG = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[39])))
	if aT == cF {
		goto am
	}
	cH = m.G35
	if aT != cH {
		goto an
	}
am:
	cI = Fn4834(m, c, aU)
	a = m.M
	i = cI
ao:
	cK = m.G5
	if i != 0 {
		goto ap
	}
	d = cK
	e = 73
	goto a
X:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS <= 1073741823 {
		goto aq
	}
	l = c
	goto c
U:
	cm = m.Env.PyObject_GetItem(m, c, aD)
	a = m.M
	h = cm
	goto V
ar:
	cy = m.Env.PyUnicode_Equal(m, h, B)
	a = m.M
	C = base.B2i32(cy != 0)
	goto i
h:
	aE = 70
	o = m.Env.PyObject_RichCompare(m, h, B, int32(2))
	a = m.M
	if o != 0 {
		goto as
	}
	r = h
	s = 0
	t = aE
	goto d
W:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cq = m.G10
	if X == cq {
		goto h
	}
	cr = m.G26
	if X != cr {
		goto at
	}
	if h != B {
		goto h
	}
	C = 1
	goto i
at:
	cs = m.G27
	if X != cs {
		goto h
	}
	if h != B {
		goto ar
	}
	C = 1
	goto i
as:
	ct = m.G18
	if o == ct {
		goto z
	}
	cu = m.G17
	if o == cu {
		goto z
	}
	cv = m.G5
	if o != cv {
		goto au
	}
z:
	cw = m.G18
	Y = base.B2i32(o == cw)
av:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aH = 0
	if Y < aH {
		r = h
		s = aH
		t = aE
		goto d
	}
	C = Y
	goto i
au:
	cx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	Y = cx
	goto av
Z:
	aP = 1073741824
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v < aP {
		goto aw
	}
	cB = m.G5
	if f != cB {
		al = f
		am = f
		goto aa
	}
	goto n
aw:
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	if v == 1073741823 {
		aQ = aP
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		aQ = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	cC = m.G5
	if f == cC {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = cD
ax:
	if 1073741823 < Z {
		l = f
		goto c
	}
	aR = Z + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	Q = f
	ao = aR
	ap = f
	goto ab
B:
	cE = m.G5
	if f == cE {
		goto n
	}
	Z = aQ
	goto ax
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	goto c
an:
	cJ = m.Env.PyObject_GetItem(m, c, aU)
	a = m.M
	i = cJ
	goto ao
ap:
	cL = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[40])))
	cM = m.G5
	if D != cM {
		goto ay
	}
	cN = m.G5
	if i != cN {
		goto j
	}
	E = 1
k:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	cZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[44])))
	if E == 0 {
		goto az
	}
	c0 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[45])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, a0, ac, c1)
	a = m.M
	if F == 0 {
		goto aA
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		k = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
	k = F
D:
	dm = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[46])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bs == 0 {
		goto aB
	}
	do = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	q = do
aC:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if q == 0 {
		goto aD
	}
	if 1073741823 < O {
		goto E
	}
	bt = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	dq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dr = m.G12
	if dq == dr {
		goto aE
	}
	I = q
	by = b + 60
	y = 0
	bz = -2147483648
aF:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bB = Fn4813(m, I, by, bz)
	a = m.M
	if y == bA {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	bG = m.G5
	if bB != 0 {
		an = bB
		P = bG
		goto w
	}
	d = bG
	e = 74
	goto a
aG:
	cY = m.Env.PyUnicode_Equal(m, i, D)
	a = m.M
	E = base.B2i32(cY != 0)
	goto k
j:
	cR = m.G5
	aV = 73
	p = m.Env.PyObject_RichCompare(m, i, D, int32(2))
	a = m.M
	if p == 0 {
		r = i
		s = cR
		t = aV
		goto d
	}
	cS = m.G18
	if p == cS {
		goto G
	}
	cT = m.G17
	if p == cT {
		goto G
	}
	cU = m.G5
	if p != cU {
		goto aH
	}
G:
	cV = m.G18
	ab = base.B2i32(p == cV)
aI:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cX = m.G5
	if ab < 0 {
		r = i
		s = cX
		t = aV
		goto d
	}
	E = ab
	goto k
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cO = m.G10
	if aa == cO {
		goto j
	}
	cP = m.G26
	if aa != cP {
		goto aJ
	}
	if i != D {
		goto j
	}
	E = 1
	goto k
aJ:
	cQ = m.G27
	if aa != cQ {
		goto j
	}
	if i != D {
		goto aG
	}
	E = 1
	goto k
aH:
	cW = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	ab = cW
	goto aI
az:
	c7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[47])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, a0, ad, c8)
	a = m.M
	if G == 0 {
		goto aK
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		j = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	j = G
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G16
	df = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[48])))
	if a7 == de {
		goto aL
	}
	dg = m.G35
	if a7 != dg {
		goto aM
	}
aL:
	dh = Fn4834(m, c, a8)
	a = m.M
	w = dh
aN:
	if w == 0 {
		goto aO
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G12
	if dj == dk {
		goto aP
	}
	bd = b + 60
	H = j
	x = 0
	be = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	bf = Fn4813(m, H, bd, be)
	a = m.M
	if x == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	bm = m.G5
	if bf != 0 {
		an = bf
		P = bm
		goto w
	}
	d = bm
	e = 75
	goto a
aA:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto L
	}
	c2 = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.G5
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a2, c3)
	a = m.M
	if c5 != 0 {
		goto aR
	}
	d = c4
	e = 74
	goto a
L:
	c6 = m.G5
	a3 = Fn4794(m, ac)
	a = m.M
	if a3 != 0 {
		k = a3
		goto D
	}
	d = c6
	e = 74
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aK:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto M
	}
	c9 = m.G22
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.G5
	dc = m.Env.PyErr_GivenExceptionMatches(m, a5, da)
	a = m.M
	if dc != 0 {
		goto aS
	}
	d = db
	e = 75
	goto a
M:
	dd = m.G5
	a6 = Fn4794(m, ad)
	a = m.M
	if a6 != 0 {
		j = a6
		goto I
	}
	d = dd
	e = 75
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aM:
	di = m.Env.PyObject_GetItem(m, c, a8)
	a = m.M
	w = di
	goto aN
aO:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	dl = m.G5
	if bn <= 1073741823 {
		goto aT
	}
	d = dl
	e = 75
	goto a
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a9 + 1
aU:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ba {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba + 1
aV:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bd = b + 56
	H = ae
	x = af
	be = 2
	goto aQ
aT:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	bp = 75
	bq = m.G5
	if bo == 0 {
		ai = j
		aj = bq
		ak = bp
		goto m
	}
	d = bq
	e = bp
	goto a
aB:
	dp = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	q = dp
	goto aC
aD:
	ds = m.G5
	if O <= 1073741823 {
		goto aW
	}
	d = ds
	e = 74
	goto a
aE:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bv {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv + 1
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	I = ag
	by = b + 56
	y = ah
	bz = 1
	goto aF
aW:
	bH = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	bI = 74
	bJ = m.G5
	if bH != 0 {
		d = bJ
		e = bI
		goto a
	}
	ai = k
	aj = bJ
	ak = bI
	goto m
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, cC, b, aF, ah, ai, aG, aj, aH, ak, aI, cD, cE, aJ, cF, aK int32
	var cG, aL, al, aM, cH, aN, cI, aO, am, cJ, P, cK, cL, cM, Q, aP int32
	var aQ, R, aR, aS, S, aT, an, ao, ap, aU, cN, aV, cO, aW, aq, cP int32
	var aX, cQ, aY, T, U, c, ar, aZ, as, cR, cS, v, cT, a0, a1, a2 int32
	var cU, cV, cW, V, a3, a4, W, a5, a6, a7, a8, a9, cX, at, cY, z int32
	var ba, bb, cZ, c0, c1, bc, s, bd, X, be, c2, c3, c4, c5, c6, bf int32
	var c7, c8, w, bg, bh, bi, bj, e, n, bk, c9, au, da, A, bl, bm int32
	var db, dc, dd, bn, d, bo, de, av, df, B, bp, bq, dg, dh, di, br int32
	var q, dj, dk, aw, ax, bs, bt, bu, bv, x, C, bw, bx, f, by, bz int32
	var bA, bB, bC, bD, g, bE, dl, dm, dn, do, dp, ay, az, bF, bG, bH int32
	var bI, bJ, r, bK, o, dq, t, bL, h, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, dr, aA, ds, D, bY, bZ, dt, du, dv, b0, y int32
	var b1, dw, dx, b2, b3, b4, b5, b6, b7, b8, E, Y, F, b9, ca, cb int32
	var aB, i, j, p, k, l, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, Z, aa, ab, ac, cn, co, G, H, I, J, cp, aC, cq, K, L int32
	var cr, cs, ct, cu, dy, aD, aE, ad, cv, u, ae, cw, cx, af, cy, cz int32
	var ag, cA, cB, N int32
	var dz, dA int64
	_, _, _ = cM, cT, cW
	O = 0
	cC = m.G0
	b = cC - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	if l3 == O {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto g
	}
	if ah == 0 {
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
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 61432
	cT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	a0 = v + 6718
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto Y
	}
	a1 = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto aa
	}
	a2 = v + 27538
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, v+124398, b)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	a7 = m.G1
	Fn5002(m, a7+61401, 838, a7+1555)
	a = m.M
	N = 0
c:
	m.G0 = b + 112
	return N
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		goto j
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	if cx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		N = u
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		N = u
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		N = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = u
	goto c
z:
	if 1073741823 < aD {
		u = ad
		goto d
	}
	cv = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv
	if cv != 0 {
		u = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	u = ad
	goto d
ac:
	a9 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[51])))
	at = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[52])))
	cY = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cX, at, cY)
	a = m.M
	if z == 0 {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		s = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ba + 1
	s = z
A:
	bd = m.Env.PyObject_IsInstance(m, c, s)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if bd == -1 {
		goto ae
	}
	if 1073741823 < X {
		goto B
	}
	be = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if bd != 0 {
		e = c
		n = 0
		goto l
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[53])))
	c5 = m.Env.PyObject_GetOptionalAttr(m, c3, c4, b+80)
	a = m.M
	if c5 != 0 {
		goto af
	}
	c6 = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bf {
		goto ag
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = bf + 1
ag:
	c8 = m.G5
	e = c
	n = c8
l:
	bk = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
	au = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[54])))
	da = *(*int32)(unsafe.Add(a, uint32(au)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, au, da)
	a = m.M
	if A == 0 {
		goto ah
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		d = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	d = A
C:
	bo = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[51])))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[55])))
	df = *(*int32)(unsafe.Add(a, uint32(av)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, de, av, df)
	a = m.M
	if B == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		q = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bp + 1
	q = B
D:
	dj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = m.G12
	if dj == dk {
		goto aj
	}
	x = 0
	C = q
	bw = -2147483647
	bx = b + 84
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	f = Fn4996(m, C, bx, bw)
	a = m.M
	if x == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if f == 0 {
		goto n
	}
	bC = 865
	bD = 0
	g = m.Env.PySet_New(m, bD)
	a = m.M
	if g != 0 {
		goto al
	}
	i = bD
	j = 0
	p = d
	k = bC
	l = f
a:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if l == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if j == 0 {
		Z = i
		aa = e
		ab = n
		ac = k
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		Z = i
		aa = e
		ab = n
		ac = k
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		G = e
		H = i
		I = n
		J = k
		goto e
	}
	ci = i
	cj = e
	ck = j
	cl = n
	cm = k
am:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	Z = ci
	aa = cj
	ab = cl
	ac = cm
p:
	G = aa
	H = Z
	I = ab
	J = ac
e:
	cp = m.G1
	Fn5002(m, cp+61401, J, cp+1555)
	a = m.M
	aC = G
	cq = 0
	K = H
	L = I
an:
	if L == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	if K == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = dy
	aE = aC
	ad = cq
	goto z
ao:
	a8 = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	aD = a8
	aE = c
	ad = c
	goto z
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		as = ar
		goto ap
	}
	aZ = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	as = aZ
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if -1 < cS {
		goto ac
	}
	if as <= 1073741823 {
		goto ao
	}
	u = c
	goto d
v:
	switch l2 + -1 {
	case 0:
		an = O
		ao = 0
		goto G
	case 1:
		aS = O
		goto H
	case 2:
		goto aq
	default:
		goto V
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
w:
	cD = m.G1
	cE = Fn5104(m, l3, l1+l2<<2, b+80, b+64, l2, ah, cD+61432)
	a = m.M
	if cE < 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ != 0 {
		al = aJ
		goto ar
	}
	cF = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aK {
		goto as
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aK + 1
as:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	al = aL
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		am = aM
		goto at
	}
	cH = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aN {
		goto au
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aN + 1
au:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	am = aO
at:
	if l2 != 0 {
		T = am
		U = al
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cJ != 0 {
		T = am
		U = al
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 61432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 124857
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, P+124398, b+32)
	a = m.M
	goto g
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto x
U:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto y
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	if ao != 0 {
		aq = ao
		goto az
	}
	cN = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aV {
		goto aA
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aV + 1
aA:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aq = aW
az:
	if an != 0 {
		T = an
		U = aq
		goto f
	}
	cP = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aX {
		goto aB
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aX + 1
aB:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	T = aY
	U = aq
	goto f
H:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	an = aS
	ao = S
	goto G
aq:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	aS = R
	goto H
W:
	a0 = v + 7192
	goto X
Y:
	a1 = 1
	goto Z
aa:
	a2 = v + 124857
	goto ab
I:
	co = 0
	G = c
	H = co
	I = co
	J = cn
	goto e
s:
	cn = 858
	goto I
ad:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aE
	}
	cZ = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bb, c0)
	a = m.M
	if c1 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bc = Fn5005(m, at)
	a = m.M
	if bc == 0 {
		goto s
	}
	s = bc
	goto A
t:
	G = e
	H = 0
	I = n
	J = 863
	goto e
n:
	aB = 0
	i = aB
	j = aB
	p = d
	k = 864
	l = aB
	goto a
J:
	cb = 0
	i = h
	j = cb
	p = h
	k = 869
	l = cb
	goto a
aF:
	Y = 863
	F = 0
	if o == F {
		i = F
		j = g
		p = r
		k = Y
		l = f
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		i = F
		j = g
		p = r
		k = Y
		l = f
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		i = F
		j = g
		p = r
		k = Y
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = F
	j = g
	p = r
	k = Y
	l = f
	goto a
ae:
	if 1073741823 < X {
		goto s
	}
	b7 = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	b8 = 858
	E = 0
	if b7 == E {
		ci = E
		cj = c
		ck = s
		cl = E
		cm = b8
		goto am
	}
	G = c
	H = E
	I = E
	J = b8
	goto e
af:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		cn = 859
		goto I
	}
	bg = m.G5
	if w == bg {
		e = c
		n = bg
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	e = w
	n = w
	goto l
ah:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bm, dc)
	a = m.M
	if dd == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn5005(m, au)
	a = m.M
	if bn == 0 {
		goto t
	}
	d = bn
	goto C
ai:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aI
	}
	dg = m.G22
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bq, dh)
	a = m.M
	if di == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	br = Fn5005(m, av)
	a = m.M
	if br == 0 {
		goto n
	}
	q = br
	goto D
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bt {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt + 1
aK:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	x = ax
	C = aw
	bw = 2
	bx = b + 80
	goto ak
al:
	bE = 0
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[56])))
	dn = m.Env.PySet_Add(m, g, dm)
	a = m.M
	if dn < bE {
		i = bE
		j = g
		p = d
		k = bC
		l = f
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dp = m.G12
	if do == dp {
		goto aL
	}
	bJ = b + 80 | 4
	r = d
	bK = -2147483647
	o = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	dq = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[57])))
	if t == 0 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bL + 1
aN:
	h = m.Env.PyObject_Vectorcall(m, r, bJ, bK, t)
	a = m.M
	if o == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if h == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
aO:
	bX = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[51])))
	aA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[58])))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aA, ds)
	a = m.M
	if D == 0 {
		goto aP
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		y = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bY + 1
	y = D
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	b1 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	b2 = m.Env.PyObject_VectorcallMethod(m, dx, b+80, int32(-2147483645), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if b2 == 0 {
		goto aQ
	}
	aC = e
	cq = b2
	K = h
	L = n
	goto an
aL:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
aR:
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG + 1
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto T
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	bJ = b + 80
	r = ay
	bK = 2
	o = az
	goto aM
aP:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aT
	}
	dt = m.G22
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bZ, du)
	a = m.M
	if dv == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	b0 = Fn5005(m, aA)
	a = m.M
	if b0 == 0 {
		goto J
	}
	y = b0
	goto Q
aQ:
	Z = h
	aa = e
	ab = n
	ac = 869
	goto p
}
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, cf, b, ac, ad, cg, ch, ci, av, cj, aw, ck, ax, ae, ay, cl int32
	var az, cm, aA, p, af, K, q, ag, aB, cn, co, cp, cq, cr, w, aC int32
	var aD, ah, cs, ct, cu, cv, cw, cx, cy, cz, cA, aE, L, cB, cC, cD int32
	var aF, cE, cF, cG, cH, aG, aH, cI, ai, cJ, x, aI, aJ, cK, cL, cM int32
	var aK, aL, aM, cN, N, cO, g, aN, aO, cP, cQ, cR, aP, aQ, aR, cS int32
	var cT, cU, aS, h, cV, cW, aj, ak, aT, aU, aV, aW, r, aX, y, aY int32
	var cX, cY, d, aZ, a0, a1, a2, a3, cZ, c0, z, A, a4, a5, al, am int32
	var a6, a7, n, k, O, P, a8, a9, ba, bb, bc, bd, i, c1, c2, an int32
	var ao, be, bf, bg, bh, s, bi, B, bj, c3, c4, c, bk, bl, bm, bn int32
	var c5, bo, c6, c7, Q, c8, c9, C, bp, bq, br, bs, da, db, D, E int32
	var bt, bu, ap, aq, bv, bw, o, l, R, S, bx, by, bz, bA, bB, t int32
	var u, bC, F, G, bD, bE, bF, dc, ar, dd, H, bG, bH, de, df, dg int32
	var bI, j, dh, di, as, at, bJ, bK, bL, bM, v, I, bN, bO, bP, bQ int32
	var bR, bS, bT, e, bU, f, T, bV, bW, U, bX, bY, V, bZ, b0, W int32
	var b1, b2, X, b3, b4, Y, b5, b6, Z, b7, b8, aa, b9, ca, ab, cb int32
	var cc, cd, J int32
	var ce, dj, dk, dl int64
	_, _, _ = cr, cv, cD
	au = 0
	cf = m.G0
	b = cf - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	ac = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	if l3 == au {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	cg = m.G1
	ch = Fn5500(m, l3, l1+l2<<2, b+64, b+96, 0, ad, cg+58453)
	a = m.M
	if -1 < ch {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+96))
	w = ci
Q:
	if w == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b9 {
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca
	if ca != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	cd = m.G1
	Fn5391(m, cd+58426, 887, cd+2478)
	a = m.M
	J = 0
e:
	m.G0 = b + 128
	return J
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		J = f
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		J = f
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		J = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = f
	goto e
a:
	bU = m.G1
	Fn5391(m, bU+58426, e, bU+2478)
	a = m.M
	f = 0
	goto b
R:
	bF = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[64])))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[65])))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ar, dd)
	a = m.M
	if H == 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		j = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bG + 1
	j = H
x:
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	di = m.G12
	if dh == di {
		goto T
	}
	v = 0
	I = j
	bN = b + 68
	bO = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bP = Fn5388(m, I, bN, bO)
	a = m.M
	if v == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if bP != 0 {
		f = bP
		goto b
	}
	e = 897
	goto a
z:
	if aF == 0 {
		goto V
	}
	cE = m.G18
	if q == cE {
		goto A
	}
	cF = m.G17
	if q == cF {
		goto A
	}
	cG = m.G5
	if q != cG {
		goto W
	}
A:
	cH = m.G18
	aL = base.B2i32(q == cH)
X:
	aM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[64])))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[66])))
	cO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, cN, N, cO)
	a = m.M
	if aL == 0 {
		goto Y
	}
	if g == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		i = g
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
	i = g
B:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = m.G12
	if c1 == c2 {
		goto aa
	}
	s = 0
	bi = b + 68
	B = i
	bj = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	c = Fn5388(m, B, bi, bj)
	a = m.M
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
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if c != 0 {
		goto ac
	}
	e = 900
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 58453
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 27538
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, L+124398, b+16)
	a = m.M
	goto c
ad:
	cw = m.G5
	if K == cw {
		goto R
	}
	cx = m.G18
	if p == cx {
		goto D
	}
	cy = m.G17
	if p == cy {
		goto D
	}
	cz = m.G5
	if p != cz {
		goto ae
	}
D:
	cA = m.G18
	aF = base.B2i32(p == cA)
	goto z
v:
	if l2 != 0 {
		goto w
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 58453
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, ah+109593, b)
	a = m.M
	goto c
P:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		ae = av
		goto af
	}
	cj = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aw {
		goto ag
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = aw + 1
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	ae = ax
af:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		p = ay
		goto ah
	}
	cl = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < az {
		goto ai
	}
	cm = m.G17
	*(*int32)(unsafe.Add(a, uint32(cm))) = az + 1
ai:
	aA = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	p = aA
ah:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != 0 {
		goto aj
	}
	ag = b + 64
E:
	aB = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 58453
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, aB+109593, b+48)
	a = m.M
	w = af
	goto Q
aj:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		ag = b + 64 | 4
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q != 0 {
		goto ad
	}
	ag = b + 64 | 8
	goto E
ae:
	aE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto z
	}
	e = 898
	goto a
V:
	aH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64])))
	ai = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[68])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ai, cJ)
	a = m.M
	if x == 0 {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		f = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	f = x
	goto b
W:
	aG = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aG {
		aL = aG
		goto X
	}
	e = 899
	goto a
ak:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto al
	}
	cK = m.G22
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aJ, cL)
	a = m.M
	if cM == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aK = Fn5394(m, ai)
	a = m.M
	if aK != 0 {
		f = aK
		goto b
	}
am:
	e = 910
	goto a
p:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		f = G
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		f = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = G
	goto b
d:
	bC = m.G1
	Fn5391(m, bC+58426, u, bC+2478)
	a = m.M
	F = t
	G = 0
	goto p
Y:
	if g == 0 {
		goto an
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		h = g
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
	h = g
F:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = m.G12
	if cV == cW {
		goto ao
	}
	r = 0
	aX = b + 68
	y = h
	aY = -2147483646
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	d = Fn5388(m, y, aX, aY)
	a = m.M
	if r == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if d != 0 {
		goto aq
	}
	e = 907
	goto a
Z:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto H
	}
	cP = m.G22
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aO, cQ)
	a = m.M
	if cR != 0 {
		goto ar
	}
	e = 900
	goto a
H:
	aP = Fn5394(m, N)
	a = m.M
	if aP != 0 {
		i = aP
		goto B
	}
	e = 900
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
an:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cS = m.G22
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aR, cT)
	a = m.M
	if cU != 0 {
		goto as
	}
	e = 907
	goto a
I:
	aS = Fn5394(m, N)
	a = m.M
	if aS != 0 {
		h = aS
		goto F
	}
	e = 907
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ao:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
at:
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	r = ak
	aX = b + 64
	y = aj
	aY = 3
	goto ap
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G12
	if cZ == c0 {
		goto aw
	}
	n = d
	k = 0
	O = b + 68
	P = -2147483648
r:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	a9 = Fn5388(m, n, O, P)
	a = m.M
	if k == a8 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if a9 != 0 {
		F = d
		G = a9
		goto p
	}
	t = d
	u = 908
	goto d
aw:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
ay:
	al = 1
	am = b + 64
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		n = z
		k = A
		O = am
		P = al
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		n = z
		k = A
		O = am
		P = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = z
	k = A
	O = am
	P = al
	goto r
aa:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = be + 1
az:
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bf + 1
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	s = ao
	bi = b + 64
	B = an
	bj = 3
	goto ab
ac:
	c5 = m.G5
	if ae != c5 {
		goto aB
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	Q = 902
	c8 = m.G9
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	C = Fn5388(m, c9, b+68, -2147483647)
	a = m.M
	if C == bo {
		t = c
		u = Q
		goto d
	}
	bp = 0
	Fn5424(m, C, bp, bp)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		t = c
		u = Q
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		t = c
		u = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = c
	u = Q
	goto d
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aC:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = m.G12
	if da == db {
		goto aD
	}
	o = c
	l = 0
	R = b + 68
	S = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bx = Fn5388(m, o, R, S)
	a = m.M
	if l == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if bx != 0 {
		F = c
		G = bx
		goto p
	}
	t = c
	u = 905
	goto d
aD:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bt + 1
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
aF:
	ap = 2
	aq = b + 64
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		o = D
		l = E
		R = aq
		S = ap
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		o = D
		l = E
		R = aq
		S = ap
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = D
	l = E
	R = aq
	S = ap
	goto t
S:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto N
	}
	de = m.G22
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bH, df)
	a = m.M
	if dg != 0 {
		goto aG
	}
	e = 897
	goto a
N:
	bI = Fn5394(m, ar)
	a = m.M
	if bI != 0 {
		j = bI
		goto x
	}
	e = 897
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
T:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bJ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bJ + 1
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bK + 1
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	v = at
	I = as
	bN = b + 64
	bO = 2
	goto U
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b8, b, aj, Q, R, ak, S, al, T, am, U, b9, ca, an, cb int32
	var ao, cc, ap, C, cd, V, ce, D, aq, W, X, ar, Y, as, cf, at int32
	var cg, au, x, ch, av, aw, ci, cj, ck, r, cl, d, y, cm, ax, cn int32
	var ay, co, cp, s, az, aA, cq, cr, E, cs, aB, ct, cu, g, aC, aD int32
	var cv, cw, cx, aE, aF, Z, aG, aH, aI, cy, aJ, cz, cA, t, aa, aK int32
	var cB, cC, z, aL, aM, ab, aN, aO, aP, aQ, cD, ac, cE, A, aR, aS int32
	var cF, cG, cH, aT, l, cI, aU, cJ, aV, cK, cL, i, aW, aX, cM, aY int32
	var cN, aZ, cO, cP, j, cQ, cR, ad, ae, a0, a1, a2, a3, n, k, a4 int32
	var a5, cS, cT, a6, cU, p, a7, F, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, cV, bi, cW, bj, cX, cY, u, bk, bl, cZ, c0, bm, c1, bn int32
	var c2, c3, h, bo, bp, c4, c5, bq, br, af, bs, bt, bu, c6, bv, c7 int32
	var bw, c8, c9, e, ag, da, bx, db, by, dc, dd, f, bz, bA, bB, bC int32
	var de, df, dg, dh, v, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var q, w, bO, bP, G, bQ, bR, bS, ah, ai, c, bT, o, H, bU, bV int32
	var I, bW, bX, J, bY, bZ, b0, K, di, dj, dk, L, b1, b2, N, b3 int32
	var b4, O, b5, b6, b7, B int32
	var dl, dm int64
	_, _, _ = ch, ck, dk
	P = 0
	b8 = m.G0
	b = b8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dm
	if l3 == P {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto g
	}
	if Q == 0 {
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
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	av = x + 6718
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 2 {
		goto R
	}
	aw = 3
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, x+124398, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	b7 = m.G1
	Fn6524(m, b7+94197, 726, b7+2958)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27538
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, K+124398, b+32)
	a = m.M
	goto g
b:
	cl = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cl != y {
		goto T
	}
	cm = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[79])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if ay == 0 {
		goto U
	}
	co = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = co
V:
	if s != 0 {
		goto W
	}
	c = 728
a:
	bT = m.G1
	Fn6524(m, bT+94197, c, bT+2958)
	a = m.M
	o = 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		B = o
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		B = o
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		B = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	B = o
	goto e
p:
	switch l2 + -2 {
	case 0:
		W = P
		goto u
	case 1:
		goto X
	default:
		goto O
	}
q:
	U = 0
	b9 = m.G1
	ca = Fn6625(m, l3, l1+l2<<2, b+80, U, b+64, l2, Q, b9+94352, U)
	a = m.M
	if ca < U {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an != 0 {
		C = an
		goto Y
	}
	cb = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ao {
		goto Z
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	C = ap
Y:
	if 1 < uint32(l2) {
		r = C
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cd == 0 {
		b0 = l2
		goto t
	}
	V = l2 + 1
	if V == 2 {
		r = C
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+64+V<<2)))
	if ce == 0 {
		b0 = V
		goto t
	}
	r = C
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	goto q
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto r
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto s
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	if W != 0 {
		r = W
		goto b
	}
	cf = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < at {
		goto af
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = at + 1
af:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	r = au
	goto b
X:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	W = D
	goto u
P:
	av = x + 7192
	goto Q
R:
	aw = 2
	goto S
l:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ai
	goto a
T:
	aQ = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[73])))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[74])))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ac, cE)
	a = m.M
	if A == 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		l = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR + 1
	l = A
v:
	cI = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[75])))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aV == 0 {
		goto ai
	}
	cK = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l, aU)
	a = m.M
	i = cK
aj:
	if i != 0 {
		goto ak
	}
	q = l
	w = 0
f:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if w != 0 {
		G = w
		goto x
	}
	c = 732
	goto a
U:
	cp = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = cp
	goto V
W:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if s == cq {
		goto al
	}
	cs = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[79])))
	if E == 0 {
		goto am
	}
	ct = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	g = ct
an:
	aC = 729
	if g == 0 {
		c = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aE = m.Env.PyObject_VectorcallMethod(m, cx, b+80, int32(-2147483645), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto m
	}
	Z = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		aH = Z
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG
ap:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if aE == 0 {
		c = aC
		goto a
	}
	o = aE
	goto c
al:
	cy = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[81])))
	if E == 0 {
		goto aq
	}
	cz = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	t = cz
ar:
	aa = 730
	if t == 0 {
		c = aa
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	cB = m.G4
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	z = Fn6515(m, cC, b+84, -2147483647, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if z == 0 {
		c = aa
		goto a
	}
	ab = 0
	Fn6557(m, z, ab, ab, ab)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		c = aa
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	aP = 730
	if aO == 0 {
		ah = z
		ai = aP
		goto l
	}
	c = aP
	goto a
am:
	cu = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	g = cu
	goto an
aq:
	cA = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	t = cA
	goto ar
ah:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto A
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aS, cG)
	a = m.M
	if cH != 0 {
		goto as
	}
	c = 732
	goto a
A:
	aT = Fn6527(m, ac)
	a = m.M
	if aT != 0 {
		l = aT
		goto v
	}
	c = 732
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	cL = m.Env.PyObject_GetAttr(m, l, aU)
	a = m.M
	i = cL
	goto aj
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if bQ <= 1073741823 {
		goto at
	}
	c = 732
	goto a
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cM = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[76])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aZ == 0 {
		goto au
	}
	cO = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	j = cO
av:
	if j == 0 {
		G = i
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cR = m.G12
	if cQ == cR {
		goto aw
	}
	n = i
	k = 0
	a4 = b + 80 | 4
	a5 = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cS = m.G65
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
	a6 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cU
	p = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[78])))
	if p == 0 {
		goto ay
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 + 1
az:
	F = m.Env.PyObject_Vectorcall(m, n, a4, a5, p)
	a = m.M
	if k == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if F != 0 {
		goto aA
	}
	c = 732
	goto a
au:
	cP = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	j = cP
	goto av
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 1
aC:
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
	n = ad
	k = ae
	a4 = b + 80
	a5 = 3
	goto ax
ay:
	if k == 0 {
		q = j
		w = n
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		q = j
		w = n
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		q = j
		w = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = j
	w = n
	goto f
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	cV = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[79])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bj == 0 {
		goto aD
	}
	cX = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	u = cX
aE:
	if u != 0 {
		goto aF
	}
	c = 734
	goto a
aD:
	cY = m.Env.PyObject_GetAttr(m, d, bi)
	a = m.M
	u = cY
	goto aE
aF:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cZ = m.G5
	if u == cZ {
		goto aG
	}
	c0 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[79])))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bn == 0 {
		goto aH
	}
	c2 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, d, bm)
	a = m.M
	h = c2
aI:
	bo = 735
	if h == 0 {
		c = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bq = m.Env.PyObject_VectorcallMethod(m, c5, b+80, int32(-2147483645), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto o
	}
	af = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		bt = af
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs
aK:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if bq == 0 {
		c = bo
		goto a
	}
	o = bq
	goto c
aG:
	c6 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[82])))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bw == 0 {
		goto aL
	}
	c8 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, y, bv)
	a = m.M
	e = c8
aM:
	ag = 736
	if e == 0 {
		c = ag
		goto a
	}
	da = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[81])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if by == 0 {
		goto aN
	}
	dc = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, bx)
	a = m.M
	f = dc
aO:
	if f == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC == 0 {
		goto J
	}
	de = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	v = de
K:
	if v == 0 {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		o = v
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		o = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = v
	goto c
aH:
	c3 = m.Env.PyObject_GetAttr(m, d, bm)
	a = m.M
	h = c3
	goto aI
aL:
	c9 = m.Env.PyObject_GetAttr(m, y, bv)
	a = m.M
	e = c9
	goto aM
aN:
	dd = m.Env.PyObject_GetAttr(m, d, bx)
	a = m.M
	f = dd
	goto aO
I:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		c = ag
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		c = ag
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	bL = 736
	if bK == 0 {
		ah = f
		ai = bL
		goto l
	}
	c = bL
	goto a
J:
	if bA == 0 {
		goto aP
	}
	df = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if df != 0 {
		dg = Fn6660(m, e, f)
		a = m.M
		v = dg
		goto K
	}
aP:
	dh = Fn6661(m, e, f)
	a = m.M
	v = dh
	goto K
at:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	bS = 732
	if bR != 0 {
		c = bS
		goto a
	}
	ah = G
	ai = bS
	goto l
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c7, c, b, c8, c9, a0, da, db, dc, s, a1, a2, dd, de, t, a3 int32
	var a4, df, dg, a5, a6, a7, Q, a8, a9, dh, az, ba, di, dj, bb, R int32
	var bc, bd, u, be, bf, dk, dl, e, bg, bh, bi, dm, dn, bj, bk, bl int32
	var S, aA, do, bm, bn, bo, bp, aB, dp, T, U, aC, V, bq, br, aD int32
	var dq, dr, bs, bt, ds, dt, du, aE, bu, dv, dw, bv, W, bw, bx, by int32
	var bz, dx, dy, dz, aF, bA, dA, dB, bB, X, bC, bD, bE, aG, dC, dD int32
	var dE, aH, bF, dF, dG, bG, Y, bH, bI, bJ, bK, bL, C, i, v, w int32
	var j, dH, dI, bM, dJ, aI, bN, aJ, bO, aK, bP, aL, bQ, bR, dK, dL int32
	var dM, x, bS, bT, dN, aM, bU, dO, dP, bV, Z, bW, bX, aN, d, l int32
	var aO, bY, dQ, dR, bZ, b0, aa, b1, dS, b2, aP, b3, b4, D, dT, dU int32
	var dV, dW, aQ, b5, b6, b7, dX, dY, dZ, ab, b8, aR, b9, ca, aS, cb int32
	var E, F, cc, cd, aT, f, ce, cf, d0, aU, n, G, cg, d1, d2, ch int32
	var ci, cj, ck, cl, H, I, ac, cm, cn, ad, co, cp, cq, d3, d4, d5 int32
	var cr, cs, ct, cu, aV, cv, aW, cw, d6, k, d7, d8, aX, aY, cx, cy int32
	var cz, cA, cB, J, y, cC, d9, cD, cE, cF, cG, cH, ae, cI, cJ, z int32
	var A, B, cK, cL, cM, cN, ea, cO, cP, eb, ec, ed, cQ, cR, cS, cT int32
	var cU, af, ag, cV, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var cW, cX, K, L, N, O, P, at, au, av, aw, ax, cY, cZ, o, p int32
	var q, r, c0, c1, c2, c3, c4, c5, g, aZ, ee, c6, ay, h int32
	_, _, _ = dW, dZ, ed
	c7 = m.G0
	c = c7 - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c8 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	default:
		h = 0
	}
b:
	m.G0 = c + 48
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6875(m, l0)
	a = m.M
	h = ay
	goto b
a:
	aZ = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ee == aZ {
		ay = aZ
		goto d
	}
	c6 = m.G1
	Fn6976(m)
	a = m.M
	Fn6861(m, c6+85960, g, c6+2570)
	a = m.M
	ay = aZ
	goto d
e:
	if r == 0 {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if p == 0 {
		g = o
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		g = o
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
	goto a
x:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	o = au
	p = av
	q = aw
	r = ax
	goto e
f:
	if K == 0 {
		o = L
		p = N
		q = O
		r = P
		goto e
	}
	at = K
	au = L
	av = N
	aw = O
	ax = P
	goto x
y:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = an
	L = ao
	N = aq
	O = ar
	P = as
	goto f
m:
	if aj == 0 {
		K = ah
		L = ai
		N = ak
		O = al
		P = am
		goto f
	}
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	goto y
g:
	cV = 0
	ah = d
	ai = af
	aj = l
	ak = ag
	al = cV
	am = cV
	goto m
z:
	ah = 0
	ai = cQ
	aj = cR
	ak = cS
	al = cT
	am = cU
	goto m
A:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ea = Fn6975(m)
	a = m.M
	if ea != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cL
	cO = m.G1
	if n != 0 {
		goto af
	}
	cP = 27538
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cO + cP
	eb = m.G9
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, cO+52812, c+32)
	a = m.M
ae:
	cQ = aT
	cR = l
	cS = 0
	cT = 0
	cU = n
	goto z
c:
	cK = 0
	cQ = z
	cR = A
	cS = B
	cT = cK
	cU = cK
	goto z
C:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		k = aW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = d6
ah:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d8 = m.G12
	if d7 == d8 {
		goto ai
	}
	cB = c + 44
	J = k
	y = 0
	cC = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d9
	cD = Fn6867(m, J, cB, cC)
	a = m.M
	if y == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	if cD != 0 {
		goto ak
	}
	z = 69
	A = aV
	B = 0
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn6886(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	h = cr
	goto b
E:
	z = 68
	A = cs
	B = ct
	goto c
F:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G13
	if bY == dQ {
		goto am
	}
	dR = m.G14
	if bY != dR {
		goto an
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bZ != 2 {
		D = bZ
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		b2 = b0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = dS
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b3 <= 1073741823 {
		ca = b3
		aS = aP
		cb = aa
		goto H
	}
	E = aP
	F = aa
I:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		H = E
		I = F
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd == 0 {
		cj = d
		ck = E
		cl = F
		goto J
	}
	H = E
	I = F
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	if ac == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	if ad == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = m.G5
	if cq == d3 {
		cu = aN
		aV = l
		cv = aO
		goto C
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[85])))
	cr = m.Env.PyNumber_Add(m, cq, d5)
	a = m.M
	if cr != 0 {
		goto al
	}
	cs = l
	ct = 0
	goto E
i:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	dN = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[86])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		bV = aM
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[86])))
	bV = dP
ap:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	h = bV
	goto b
aq:
	bQ = m.T0[v].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bQ != 0 {
		aN = C
		d = bQ
		l = i
		aO = v
		goto F
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		x = i
		goto i
	}
	dK = m.G25
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = Fn6887(m, bR, dL)
	a = m.M
	if dM != 0 {
		goto ar
	}
	z = 66
	A = i
	B = 0
	goto c
L:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dI = m.G14
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dH != dI {
		goto as
	}
	if bM <= w {
		x = j
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dJ+w<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bN < 1073741824 {
		aK = aI
		bP = bN
		goto M
	}
	aL = aI
N:
	aN = w + 1
	d = aL
	l = j
	aO = 0
	goto F
j:
	if v != 0 {
		goto aq
	}
	w = C
	j = i
	goto L
ad:
	if l2 != 0 {
		goto at
	}
	g = 73
	goto a
ac:
	if l2 != 0 {
		goto au
	}
	g = 72
	goto a
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	if l2 == aG {
		goto av
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = dD
	i = bE
	v = dC
	goto j
aa:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bz
	if l2 != 0 {
		goto aw
	}
	z = 70
	A = by
	B = bz
	goto c
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if l2 != 0 {
		goto ax
	}
	z = 69
	A = bs
	B = bt
	goto c
Y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if l2 == aD {
		cs = br
		ct = aD
		goto E
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cu = dr
	aV = br
	cv = dq
	goto C
O:
	if 1073741823 < aC {
		C = T
		i = U
		v = V
		goto j
	}
	bq = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		C = T
		i = U
		v = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = T
	i = U
	v = V
	goto j
ay:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	T = -1
	U = S
	aC = dp
	V = bm
	goto O
P:
	aB = 0
	an = bn
	ao = bo
	ap = bp
	aq = aB
	ar = aB
	as = aB
	goto y
X:
	if l2 != 0 {
		goto az
	}
	g = 65
	goto a
W:
	if l2 != 0 {
		goto aA
	}
	g = 64
	goto a
V:
	c9 = m.G5
	if l2 == c9 {
		goto aB
	}
	a0 = 62
	if l2 == 0 {
		g = a0
		goto a
	}
	da = m.G1
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetString(m, dc, da+36494)
	a = m.M
	g = a0
	goto a
aB:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
aC:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	t = m.Env.PyObject_VectorcallMethod(m, de, c+40, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto Q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if t == 0 {
		g = 64
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[84])))
	a5 = m.Env.PyNumber_Add(m, t, dg)
	a = m.M
	if a5 == 0 {
		bn = 0
		bo = 64
		bp = t
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto R
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	h = a5
	goto b
aA:
	dh = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[87])))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		bb = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[87])))
	bb = dj
aD:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	h = bb
	goto b
az:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = be + 1
aE:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	e = m.Env.PyObject_VectorcallMethod(m, dl, c+40, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto S
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if e == 0 {
		g = 66
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G14
	if bi == dm {
		goto aF
	}
	dn = m.G13
	if bi != dn {
		goto aG
	}
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj <= 1073741823 {
		goto aH
	}
	w = 0
	j = e
	goto L
aG:
	S = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if S != 0 {
		goto aI
	}
	aA = 0
	at = e
	au = 66
	av = aA
	aw = aA
	ax = aA
	goto x
aH:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	bl = 0
	T = bl
	U = e
	aC = bk
	V = bl
	goto O
aI:
	do = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(do)+112))
	if bm != 0 {
		goto ay
	}
	bn = e
	bo = 66
	bp = S
	goto P
ax:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	du = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[89])))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		bv = aE
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[89])))
	bv = dw
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dt
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	h = bv
	goto b
aw:
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[90])))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bA {
		bB = aF
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + 1
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[90])))
	bB = dB
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dy
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	h = bB
	goto b
av:
	z = 71
	A = bE
	B = aG
	goto c
au:
	dE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[91])))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bF {
		bG = aH
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[91])))
	bG = dG
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	h = bG
	goto b
at:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		ay = bJ
		goto d
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	ay = bL
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
	aL = aK
	goto N
as:
	if bM <= w {
		x = j
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+w<<2+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bO {
		aL = aJ
		goto N
	}
	aK = aJ
	bP = bO
	goto M
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = i
	goto i
J:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	H = ck
	I = cl
	goto h
an:
	aT = 66
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aM
	}
	af = aT
	ag = 0
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
	E = aS
	F = cb
	goto I
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8 + 1
aO:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= b9 {
		E = aR
		F = ab
		goto I
	}
	ca = b9
	aS = aR
	cb = ab
	goto H
G:
	if D < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	dT = m.G1
	dU = m.G9
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+124482, c)
	a = m.M
	af = 66
	ag = 0
	goto g
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 == 2 {
		goto aN
	}
	D = b4
	goto G
aP:
	aQ = 0
	b5 = 66
	if D < aQ {
		af = b5
		ag = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	b6 = m.G1
	if D != 0 {
		goto aQ
	}
	b7 = 27538
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b6 + b7
	dX = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, b6+52812, c+16)
	a = m.M
	af = b5
	ag = aQ
	goto g
aQ:
	b7 = 124857
	goto aR
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	n = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		cL = 0
		goto A
	}
	G = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G == 0 {
		cL = 1
		goto A
	}
	cg = 0
	d1 = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d2 = Fn6974(m, d1)
	a = m.M
	if d2 < cg {
		ah = cg
		ai = aT
		aj = l
		ak = f
		al = G
		am = n
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		H = G
		I = n
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		H = G
		I = n
		goto h
	}
	cj = f
	ck = G
	cl = n
	goto J
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cx + 1
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cy {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cy + 1
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cB = c + 40
	J = aX
	y = aY
	cC = 2
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	h = cD
	goto b
af:
	cP = 124857
	goto ag
}
func Fn7312(m *base.Module) int32 {
	a := m.M
	var aB, b, P, c, D, aC, aD, aE, aF, aG, Q, E, aH, aI, aJ, aK int32
	var aL, R, r, aM, aN, aO, aP, aQ, aR, S, s, aS, aT, aU, aV, aW int32
	var aX, T, t, aY, aZ, a0, a1, a2, a3, U, F, a4, a5, a6, a7, a8 int32
	var V, f, a9, ba, bb, bc, bd, be, bf, bg, W, h, bh, bi, bj, bk int32
	var bl, bm, bn, bo, X, g, bp, bq, br, bs, bt, bu, bv, bw, Y, j int32
	var bx, by, bz, bA, bB, bC, bD, Z, u, bE, bF, bG, bH, bI, bJ, aa int32
	var v, bK, bL, bM, bN, bO, bP, ab, k, bQ, bR, bS, bT, bU, bV, bW int32
	var ac, d, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ad, e, b8 int32
	var b9, ca, cb, L, cc, cd, ce, cf, cg, ae, w, ch, ci, cj, ck, cl int32
	var cm, af, x, cn, co, cp, cq, cr, cs, ag, G, ct, cu, cv, cw, cx int32
	var ah, H, cy, cz, cA, cB, cC, ai, y, cD, cE, cF, cG, cH, cI, aj int32
	var l, cJ, cK, cL, cM, cN, cO, cP, ak, I, cQ, cR, cS, cT, cU, al int32
	var n, cV, cW, cX, cY, cZ, c0, c1, am, J, c2, c3, c4, c5, an, i int32
	var c6, c7, c8, c9, da, db, dc, dd, ao, z, de, df, dg, dh, di, dj int32
	var ap, A, dk, dl, dm, dn, do, dp, aq, B, dq, dr, ds, dt, du, dv int32
	var ar, C, dw, dx, dy, dz, dA, dB, as, o, dC, dD, dE, dF, dG, dH int32
	var dI, at, p, dJ, dK, dL, dM, dN, dO, dP, au, q, dQ, dR, dS, dT int32
	var dU, dV, dW, av, aw, ax, N, ay, O, az, aA, K int32
	var dX, dY, dZ, d0, d1 int64
	aB = m.G0
	b = aB - 176
	m.G0 = b
	P = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = P
		goto b
	}
	D = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	Q = Fn7329(m, b+124, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97]))) = Q
	if Q == 0 {
		goto a
	}
	E = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	R = Fn7329(m, b+120, b+128, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	S = Fn7329(m, b+116, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108]))) = S
	if S == 0 {
		goto a
	}
	s = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	T = Fn7329(m, b+112, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94])))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	U = Fn7329(m, b+108, b+128, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118]))) = U
	if U == 0 {
		goto a
	}
	F = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	V = Fn7329(m, b+104, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	dX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	W = Fn7329(m, b+100, b+128, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = W
	if W == 0 {
		goto a
	}
	h = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	X = Fn7329(m, b+96, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136]))) = X
	if X == 0 {
		goto a
	}
	g = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	dY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	Y = Fn7329(m, b+92, b+128, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	Z = Fn7329(m, b+88, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151]))) = Z
	if Z == 0 {
		goto a
	}
	u = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	aa = Fn7329(m, b+84, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))) = aa
	if aa == 0 {
		goto a
	}
	v = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	ab = Fn7329(m, b+80, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160]))) = ab
	if ab == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	ac = Fn7329(m, b+76, b+128, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	dZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dZ
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	ad = Fn7329(m, b+72, b+128, b6, b5, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = ad
	if ad == 0 {
		goto a
	}
	e = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	ae = Fn7329(m, b+68, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = ae
	if ae == 0 {
		goto a
	}
	w = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	af = Fn7329(m, b+64, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188]))) = af
	if af == 0 {
		goto a
	}
	x = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	ag = Fn7329(m, b+60, b+128, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192]))) = ag
	if ag == 0 {
		goto a
	}
	G = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[194])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[195])))
	ah = Fn7329(m, b+56, b+128, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[196]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[198])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	ai = Fn7329(m, b+52, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200]))) = ai
	if ai == 0 {
		goto a
	}
	y = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	aj = Fn7329(m, b+48, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206]))) = aj
	if aj == 0 {
		goto a
	}
	l = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	ak = Fn7329(m, b+44, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209]))) = ak
	if ak == 0 {
		goto a
	}
	I = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	cU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	al = Fn7329(m, b+40, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[212]))) = al
	if al == 0 {
		goto a
	}
	n = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	am = Fn7329(m, b+36, b+128, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218]))) = am
	if am == 0 {
		goto a
	}
	J = m.G1
	d1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d1
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[221])))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[222])))
	an = Fn7329(m, b+32, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[223]))) = an
	if an == 0 {
		goto a
	}
	i = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	ao = Fn7329(m, b+28, b+128, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231]))) = ao
	if ao == 0 {
		goto a
	}
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[235])))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[236])))
	ap = Fn7329(m, b+24, b+128, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[237]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	aq = Fn7329(m, b+20, b+128, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[244])))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245])))
	ar = Fn7329(m, b+16, b+128, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[246]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	dB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[249])))
	as = Fn7329(m, b+12, b+128, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[250]))) = as
	if as == 0 {
		goto a
	}
	o = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	at = Fn7329(m, b+8, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254]))) = at
	if at == 0 {
		goto a
	}
	p = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[256])))
	au = Fn7329(m, b+4, b+128, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259])))
	av = Fn7329(m, b, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260]))) = av
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		K = 0
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	N = 0
	if ax == N {
		aA = N
		goto c
	}
	K = N
b:
	m.G0 = b + 176
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aA
	goto b
a:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		K = P
		goto b
	}
	O = -1
	az = ay + O
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		K = O
		goto b
	}
	aA = O
	goto c
}
func Fn7411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, b, aP, cq, aQ, al, am, aR, an, cr, cs, aS, P, aT, ao, ct int32
	var Q, cu, cv, cw, R, aU, aV, ap, aW, S, aX, s, G, aq, e, aY int32
	var T, cx, cy, cz, U, aZ, a0, a1, g, a2, cA, cB, a3, a4, V, cC int32
	var a5, ar, a6, f, as, at, a7, r, q, k, cD, cE, a8, cF, au, a9 int32
	var av, ba, aw, bb, ax, bc, bd, cG, cH, cI, be, bf, bg, bh, x, c int32
	var bi, bj, bk, cJ, cK, H, I, bl, bm, ay, az, bn, bo, v, W, y int32
	var X, d, bp, bq, br, bs, bt, bu, u, bv, bw, Y, bx, cL, cM, cN int32
	var Z, cO, aa, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aA, z, by, bz int32
	var bA, cY, cZ, c0, ab, bB, bC, bD, ac, aB, c1, c2, c3, bE, bF, c4 int32
	var c5, c6, h, A, c7, c8, bG, bH, bI, bJ, c9, J, aC, bK, bL, E int32
	var da, l, bM, bN, F, db, bO, aD, bP, dc, bQ, aE, bR, bS, dd, de int32
	var df, dg, K, aF, bT, bU, dh, bV, bW, bX, L, aG, bY, bZ, ad, di int32
	var b0, b1, dj, dk, dl, ae, dm, dn, b2, b3, do, N, aH, b4, b5, t int32
	var b6, b7, af, b8, dp, dq, n, o, j, p, i, b9, ca, cb, cc, aI int32
	var aJ, aK, cd, dr, aL, aM, aN, aO, ce, ag, ah, ai, cf, cg, B, C int32
	var D, ch, ci, cj, ck, w, aj, cl, cm, ak, cn, co, O int32
	var ds int64
	_, _ = cw, cz
	cp = m.G0
	b = cp - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	ds = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 7139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 124857
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, T+124398, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	a1 = m.G1
	Fn7328(m, a1+7113, 149, a1+2057)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		O = w
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		O = w
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		O = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = w
	goto g
S:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto T
	}
	aI = aq
	aJ = 159
	aK = 0
C:
	cd = m.G1
	Fn7328(m, cd+7113, aJ, cd+2057)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = aI
	aM = dr
	aN = 0
	aO = aK
U:
	if 1073741823 < aM {
		goto D
	}
	ce = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if g == 0 {
		B = aL
		C = aN
		D = aO
		goto n
	}
	ag = aL
	ah = aN
	ai = aO
V:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		B = ag
		C = ah
		D = ai
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		B = ag
		C = ah
		D = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = ag
	C = ah
	D = ai
n:
	if B == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		w = C
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		w = C
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		w = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = C
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = 0
	e = m.Env.PyList_New(m, aq)
	a = m.M
	if e != 0 {
		goto S
	}
	aY = m.G1
	Fn7328(m, aY+7113, 158, aY+2057)
	a = m.M
	w = 0
	goto e
A:
	if l2 != 1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	s = S
	goto p
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
B:
	an = 0
	cr = m.G1
	cs = Fn7379(m, l3, l1+l2<<2, b+80, an, b+64, l2, al, cr+7139, an)
	a = m.M
	if cs < an {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS != 0 {
		ao = aS
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ao = P
Y:
	if l2 != 0 {
		s = ao
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		s = ao
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 7139
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 124857
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, Q+124398, b+32)
	a = m.M
	goto k
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto B
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = m.G14
	if a2 == cA {
		goto ab
	}
	cB = m.G13
	if a2 != cB {
		goto ac
	}
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		a4 = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = 0
ad:
	a6 = 0
	f = G
	as = a4
ae:
	at = b + 84
	a7 = 0
	r = a6
	q = a7
	k = a7
d:
	if as != 0 {
		goto af
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G14
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cD != cE {
		goto ag
	}
	if a8 <= r {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cF+r<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a9 < 1073741824 {
		aw = au
		bb = a9
		goto E
	}
	ax = au
F:
	x = r + 1
	c = ax
ah:
	if q == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bk + 1
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cK = m.G12
	if cJ == cK {
		goto aj
	}
	v = 0
	W = -2147483647
	y = s
	X = at
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d = Fn7321(m, y, X, W)
	a = m.M
	if v == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if d != 0 {
		goto ak
	}
	n = c
	o = k
	j = f
	p = 161
	i = 0
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto H
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aI = n
	aJ = p
	aK = o
	goto C
ac:
	V = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if V == 0 {
		aI = aq
		aJ = 160
		aK = 0
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	if a5 != 0 {
		a6 = -1
		f = V
		as = a5
		goto ae
	}
	ar = 0
	n = ar
	o = ar
	j = V
	p = 160
	i = ar
	goto a
I:
	n = c
	o = d
	j = f
	p = 164
	i = u
	goto a
h:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto al
	}
	ag = q
	ah = e
	ai = k
	goto V
af:
	bc = m.T0[as].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bc != 0 {
		x = r
		c = bc
		goto ah
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cG = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = Fn7399(m, bd, cH)
	a = m.M
	if cI != 0 {
		goto am
	}
	n = q
	o = k
	j = f
	p = 160
	i = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
	ax = aw
	goto F
ag:
	if a8 <= r {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+16+r<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		ax = av
		goto F
	}
	aw = av
	bb = ba
	goto E
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
al:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	aL = q
	aM = bh
	aN = e
	aO = k
	goto U
aj:
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
an:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
ao:
	ay = 2
	az = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = I
	W = ay
	y = H
	X = az
	goto r
ak:
	if k == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	u = 0
	bv = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(u <= bv) {
		n = c
		o = d
		j = f
		p = 162
		i = u
		goto a
	}
	if bv != 0 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bw <= Y {
		goto K
	}
	if Y <= bw>>1 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y + 1
	cL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cL+Y<<2))) = d
ar:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 <= af {
		goto L
	}
	if af <= b7>>1 {
		goto L
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dp+af<<2))) = c
	r = x
	q = c
	k = d
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cN = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[263])))
	if Z == 0 {
		goto at
	}
	cO = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[264])))
	switch aa + -128 {
	case 0:
		goto au
	case 1:
		aA = aa
		goto v
	case 2:
		goto av
	default:
	}
	if aa != 8 {
		aA = aa
		goto v
	}
	cP = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	h = cP
c:
	A = 166
	if h == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+87)))
	if c8&1 == 0 {
		goto aw
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = int32(uint32(bG) >> 3)
	switch bH {
	case 0:
		l = bH
		goto w
	case 1:
		goto ax
	default:
	}
	c9 = m.Env.PyLong_AsSsize_t(m, h)
	a = m.M
	E = c9
i:
	if E != -1 {
		l = E
		goto w
	}
ay:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		l = -1
		goto w
	}
	n = c
	o = d
	j = f
	p = A
	i = h
	goto a
K:
	cM = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cM != -1 {
		goto ar
	}
	n = c
	o = d
	j = f
	p = 163
	i = u
	goto a
M:
	n = c
	o = d
	j = f
	p = 166
	i = u
	goto a
au:
	c6 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, g, b+76, 1)
	a = m.M
	h = c6
	goto c
x:
	bD = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[266])))
	if aB != c1 {
		goto az
	}
	bE = 24
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(ac+bE)))
	if bF == 0 {
		goto N
	}
	c4 = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, at, -2147483646, 0)
	a = m.M
	h = c4
	goto c
v:
	if aA&1 == 0 {
		goto x
	}
	z = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if z == 0 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[263])))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[264]))))
	if cY&2 == 0 {
		goto aC
	}
	cZ = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, g, z, 0)
	a = m.M
	ab = cZ
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		h = ab
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		h = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = ab
	goto c
at:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[265])))
	if cS != 0 {
		goto x
	}
	cT = Fn7412(m)
	a = m.M
	if cT < 0 {
		goto M
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[263])))
	if cV == 0 {
		goto x
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[264])))
	aA = cX
	goto v
av:
	cQ = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+76, 1, 0)
	a = m.M
	h = cQ
	goto c
aC:
	c0 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	ab = c0
	goto aD
N:
	c5 = m.Env.PyObject_VectorcallDict(m, ac, at, int32(-2147483646), int32(0))
	a = m.M
	h = c5
	goto c
az:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+85)))
	if c2&8 == 0 {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	bE = c3
	goto aA
w:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G14
	if F != db {
		goto aE
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < l {
		aD = l
		goto aF
	}
	aD = bO + l
aF:
	if uint32(bO) <= uint32(aD) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = dc + aD<<2
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		r = x
		q = c
		k = d
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bS
	if bS != 0 {
		r = x
		q = c
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	r = x
	q = c
	k = d
	goto d
aw:
	J = m.Env.PyNumber_Index(m, h)
	a = m.M
	if J == 0 {
		goto ay
	}
	aC = Fn7375(m, J)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		E = aC
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		E = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	E = aC
	goto i
ax:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bG&2 != 0 {
		goto aH
	}
	bJ = bI
aI:
	E = bJ
	goto i
aH:
	bJ = 0 - bI
	goto aI
b:
	b6 = 0
	if b6 <= t {
		r = x
		q = c
		k = d
		goto d
	}
	n = c
	o = d
	j = f
	p = A
	i = b6
	goto a
j:
	N = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if N == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aH = m.Env.PyObject_SetItem(m, e, N, c)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		t = aH
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		t = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	t = aH
	goto b
aE:
	dd = m.G16
	if F != dd {
		goto aJ
	}
	de = m.G16
	df = *(*int32)(unsafe.Add(a, uint32(de)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	K = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if K == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aF = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, e, K, c)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		t = aF
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		t = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = aF
	goto b
aJ:
	dh = *(*int32)(unsafe.Add(a, uint32(F)+84))
	bV = dh & 96
	if bV == 32 {
		goto y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if bW == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if bX == 0 {
		goto y
	}
	L = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if L == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aG = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, e, L, c)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		t = aG
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		t = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = aG
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ad == 0 {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if di == 0 {
		goto P
	}
	if -1 < l {
		ae = l
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b0 == 0 {
		ae = l
		goto z
	}
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b1 < 0 {
		goto aK
	}
	ae = b1 + l
z:
	dm = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, e, ae, c)
	a = m.M
	t = dn
	goto b
P:
	if bV != 32 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if b2 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b3 == 0 {
		goto j
	}
	do = Fn7413(m, e, b3, l, c)
	a = m.M
	t = do
	goto b
aK:
	dj = m.G34
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_ExceptionMatches(m, dk)
	a = m.M
	if dl == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ae = l
	goto z
L:
	dq = m.Env.PyList_Append(m, e, c)
	a = m.M
	if dq != -1 {
		r = x
		q = c
		k = d
		goto d
	}
	goto I
	goto I
}
func Fn7450(m *base.Module) int32 {
	a := m.M
	var aE, b, O, c, P, K, aF, aG, aH, aI, Q, v, aJ, aK, aL, aM int32
	var aN, R, h, aO, aP, S, aQ, aR, aS, aT, aU, aV, T, i, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, U, n, a4, a5, a6, a7, a8, a9, V, d int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, W, w, bn int32
	var bo, bp, bq, br, X, x, bs, bt, bu, bv, bw, Y, y, bx, by, bz int32
	var bA, bB, Z, z, bC, bD, bE, bF, bG, aa, A, bH, bI, bJ, bK, bL int32
	var ab, B, bM, bN, bO, bP, bQ, ac, C, bR, bS, bT, bU, bV, ad, D int32
	var bW, bX, bY, bZ, b0, ae, E, b1, b2, b3, b4, b5, af, F, b6, b7 int32
	var b8, b9, ca, ag, G, cb, cc, cd, ce, cf, ah, H, cg, ch, ci, cj int32
	var ck, ai, o, cl, cm, cn, co, cp, cq, aj, p, cr, cs, ct, cu, cv int32
	var cw, ak, q, cx, cy, cz, cA, cB, cC, al, r, cD, cE, cF, cG, cH int32
	var cI, am, s, cJ, cK, cL, cM, cN, cO, an, t, cP, cQ, cR, cS, cT int32
	var cU, ao, u, cV, cW, cX, cY, cZ, c0, ap, k, c1, c2, c3, c4, c5 int32
	var c6, c7, aq, e, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var ar, j, dk, dl, dm, dn, do, dp, dq, as, f, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, at, l, dB, dC, dD, dE, dF, dG, au, g, dH int32
	var dI, dJ, av, dK, dL, aw, dM, dN, dO, dP, ax, I, dQ, dR, dS, dT int32
	var dU, ay, az, aA, L, aB, N, aC, aD, J int32
	var dV, dW, dX int64
	aE = m.G0
	b = aE - 176
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		J = O
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[268])))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[269])))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[270])))
	Q = Fn7463(m, b+124, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[271]))) = Q
	if Q == P {
		goto a
	}
	v = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[268])))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[274])))
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[275])))
	R = Fn7463(m, b+120, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[276]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	T = Fn7463(m, b+116, b+128, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284]))) = T
	if T == 0 {
		goto a
	}
	i = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	U = Fn7463(m, b+112, b+128, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[297])))
	V = Fn7463(m, b+108, b+128, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	W = Fn7463(m, b+104, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310]))) = W
	if W == 0 {
		goto a
	}
	w = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[268])))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[312])))
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[313])))
	X = Fn7463(m, b+100, b+128, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[314]))) = X
	if X == 0 {
		goto a
	}
	x = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268])))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[316])))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[317])))
	Y = Fn7463(m, b+96, b+128, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[318]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[268])))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[321])))
	Z = Fn7463(m, b+92, b+128, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[322]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[325])))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[326])))
	aa = Fn7463(m, b+88, b+128, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[327]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[268])))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329])))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[330])))
	ab = Fn7463(m, b+84, b+128, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[331]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[333])))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[330])))
	ac = Fn7463(m, b+80, b+128, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[334]))) = ac
	if ac == 0 {
		goto a
	}
	C = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[268])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[336])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337])))
	ad = Fn7463(m, b+76, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[338]))) = ad
	if ad == 0 {
		goto a
	}
	D = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[268])))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[340])))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[337])))
	ae = Fn7463(m, b+72, b+128, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[341]))) = ae
	if ae == 0 {
		goto a
	}
	E = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[343])))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[344])))
	af = Fn7463(m, b+68, b+128, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[345]))) = af
	if af == 0 {
		goto a
	}
	F = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[268])))
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[347])))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[344])))
	ag = Fn7463(m, b+64, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[348]))) = ag
	if ag == 0 {
		goto a
	}
	G = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[268])))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[351])))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[352])))
	ah = Fn7463(m, b+60, b+128, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[353]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268])))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[355])))
	ck = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[356])))
	ai = Fn7463(m, b+56, b+128, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[357]))) = ai
	if ai == 0 {
		goto a
	}
	o = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[360])))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[361])))
	aj = Fn7463(m, b+52, b+128, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[362]))) = aj
	if aj == 0 {
		goto a
	}
	p = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[365])))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[366])))
	ak = Fn7463(m, b+48, b+128, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[367]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[370])))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[371])))
	al = Fn7463(m, b+44, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[372]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[268])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[375])))
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[376])))
	am = Fn7463(m, b+40, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[377]))) = am
	if am == 0 {
		goto a
	}
	s = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[268])))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[380])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[381])))
	an = Fn7463(m, b+36, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[382]))) = an
	if an == 0 {
		goto a
	}
	t = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[268])))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[385])))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[386])))
	ao = Fn7463(m, b+32, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[387]))) = ao
	if ao == 0 {
		goto a
	}
	u = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[268])))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[390])))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[391])))
	ap = Fn7463(m, b+28, b+128, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[392]))) = ap
	if ap == 0 {
		goto a
	}
	k = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[397])))
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[398])))
	aq = Fn7463(m, b+24, b+128, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[399]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	db = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	ar = Fn7463(m, b+20, b+128, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[409]))) = ar
	if ar == 0 {
		goto a
	}
	j = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	dV = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(dV, int64(32))
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[414])))
	dq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[415])))
	as = Fn7463(m, b+16, b+128, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[416]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	dW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dW
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[420])))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[421])))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	at = Fn7463(m, b+12, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[423]))) = at
	if at == 0 {
		goto a
	}
	l = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	dX = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[427])))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[428])))
	au = Fn7463(m, b+8, b+128, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[429]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dJ
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[434])))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[435])))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dP
	ax = Fn7463(m, b+4, b+128, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[437]))) = ax
	if ax == 0 {
		goto a
	}
	I = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[268])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[439])))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[440])))
	ay = Fn7463(m, b, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[441]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		J = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	L = 0
	if aA == L {
		aD = L
		goto c
	}
	J = L
b:
	m.G0 = b + 176
	return J
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		J = O
		goto b
	}
	N = -1
	aC = aB + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		J = N
		goto b
	}
	aD = N
	goto c
}
func Fn8341(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, O, P, cm, Q, R, c, S, T, cn, U, V, d, W, X, co int32
	var Y, Z, e, aa, ab, cp, ac, ad, f, ae, af, cq, ag, ah, g, ai int32
	var aj, cr, ak, al, h, am, an, cs, ao, ap, i, aq, ar, ct, as, at int32
	var j, au, av, cu, aw, ax, k, ay, az, cv, aA, aB, l, aC, aD, cw int32
	var aE, aF, n, aG, aH, cx, aI, aJ, o, aK, aL, cy, aM, aN, p, aO int32
	var aP, cz, aQ, aR, q, aS, aT, cA, aU, aV, r, aW, aX, cB, aY, aZ int32
	var s, a0, a1, cC, a2, a3, t, a4, a5, cD, a6, a7, u, a8, a9, cE int32
	var ba, bb, v, bc, bd, cF, be, bf, w, bg, bh, cG, bi, bj, x, bk int32
	var bl, cH, bm, bn, y, bo, bp, cI, bq, br, z, bs, bt, cJ, bu, bv int32
	var A, bw, bx, cK, by, bz, B, bA, bB, cL, bC, bD, C, bE, bF, cM int32
	var bG, bH, D, bI, bJ, cN, bK, bL, E, bM, bN, cO, bO, bP, F, bQ int32
	var bR, cP, bS, bT, G, bU, bV, cQ, bW, bX, H, bY, bZ, cR, b0, b1 int32
	var I, b2, b3, cS, b4, b5, J, b6, b7, cT, b8, b9, K, ca, cb, cU int32
	var cc, cd, L, ce, cf, cV, cg, ch, N, ci, cj, cW, ck, cl int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = P + 1
	}
	if b == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = T + 1
	}
	if c == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = X + 1
	}
	if d == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = ab + 1
	}
	if e == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = af + 1
	}
	if f == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = aj + 1
	}
	if g == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = an + 1
	}
	if h == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = ar + 1
	}
	if i == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = av + 1
	}
	if j == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = az + 1
	}
	if k == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = aD + 1
	}
	if l == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = aH + 1
	}
	if n == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = aL + 1
	}
	if o == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		cz = m.G5
		*(*int32)(unsafe.Add(a, uint32(cz))) = aP + 1
	}
	if p == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		cA = m.G5
		*(*int32)(unsafe.Add(a, uint32(cA))) = aT + 1
	}
	if q == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		cB = m.G5
		*(*int32)(unsafe.Add(a, uint32(cB))) = aX + 1
	}
	if r == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		cC = m.G5
		*(*int32)(unsafe.Add(a, uint32(cC))) = a1 + 1
	}
	if s == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
	} else {
		cD = m.G5
		*(*int32)(unsafe.Add(a, uint32(cD))) = a5 + 1
	}
	if t == 0 {
	} else {
		a6 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a6 {
		} else {
			a7 = a6 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a7
			if a7 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
	} else {
		cE = m.G5
		*(*int32)(unsafe.Add(a, uint32(cE))) = a9 + 1
	}
	if u == 0 {
	} else {
		ba = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < ba {
		} else {
			bb = ba + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = bb
			if bb != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
	} else {
		cF = m.G5
		*(*int32)(unsafe.Add(a, uint32(cF))) = bd + 1
	}
	if v == 0 {
	} else {
		be = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < be {
		} else {
			bf = be + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = bf
			if bf != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
	} else {
		cG = m.G5
		*(*int32)(unsafe.Add(a, uint32(cG))) = bh + 1
	}
	if w == 0 {
	} else {
		bi = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < bi {
		} else {
			bj = bi + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bj
			if bj != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
	} else {
		cH = m.G5
		*(*int32)(unsafe.Add(a, uint32(cH))) = bl + 1
	}
	if x == 0 {
	} else {
		bm = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bm {
		} else {
			bn = bm + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bn
			if bn != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
	} else {
		cI = m.G5
		*(*int32)(unsafe.Add(a, uint32(cI))) = bp + 1
	}
	if y == 0 {
	} else {
		bq = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bq {
		} else {
			br = bq + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = br
			if br != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
	} else {
		cJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(cJ))) = bt + 1
	}
	if z == 0 {
	} else {
		bu = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bu {
		} else {
			bv = bu + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bv
			if bv != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
	} else {
		cK = m.G5
		*(*int32)(unsafe.Add(a, uint32(cK))) = bx + 1
	}
	if A == 0 {
	} else {
		by = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < by {
		} else {
			bz = by + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bz
			if bz != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
	} else {
		cL = m.G5
		*(*int32)(unsafe.Add(a, uint32(cL))) = bB + 1
	}
	if B == 0 {
	} else {
		bC = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < bC {
		} else {
			bD = bC + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bD
			if bD != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
	} else {
		cM = m.G5
		*(*int32)(unsafe.Add(a, uint32(cM))) = bF + 1
	}
	if C == 0 {
	} else {
		bG = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bG {
		} else {
			bH = bG + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bH
			if bH != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
	} else {
		cN = m.G5
		*(*int32)(unsafe.Add(a, uint32(cN))) = bJ + 1
	}
	if D == 0 {
	} else {
		bK = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bK {
		} else {
			bL = bK + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bL
			if bL != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
	} else {
		cO = m.G5
		*(*int32)(unsafe.Add(a, uint32(cO))) = bN + 1
	}
	if E == 0 {
	} else {
		bO = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bO {
		} else {
			bP = bO + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bP
			if bP != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
	} else {
		cP = m.G5
		*(*int32)(unsafe.Add(a, uint32(cP))) = bR + 1
	}
	if F == 0 {
	} else {
		bS = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bS {
		} else {
			bT = bS + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bT
			if bT != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
	} else {
		cQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(cQ))) = bV + 1
	}
	if G == 0 {
	} else {
		bW = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bW {
		} else {
			bX = bW + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bX
			if bX != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
	} else {
		cR = m.G5
		*(*int32)(unsafe.Add(a, uint32(cR))) = bZ + 1
	}
	if H == 0 {
	} else {
		b0 = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < b0 {
		} else {
			b1 = b0 + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = b1
			if b1 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
	} else {
		cS = m.G5
		*(*int32)(unsafe.Add(a, uint32(cS))) = b3 + 1
	}
	if I == 0 {
	} else {
		b4 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b4 {
		} else {
			b5 = b4 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b5
			if b5 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
	} else {
		cT = m.G5
		*(*int32)(unsafe.Add(a, uint32(cT))) = b7 + 1
	}
	if J == 0 {
	} else {
		b8 = *(*int32)(unsafe.Add(a, uint32(J)))
		if 1073741823 < b8 {
		} else {
			b9 = b8 + -1
			*(*int32)(unsafe.Add(a, uint32(J))) = b9
			if b9 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, J)
				a = m.M
			}
		}
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
	} else {
		cU = m.G5
		*(*int32)(unsafe.Add(a, uint32(cU))) = cb + 1
	}
	if K == 0 {
	} else {
		cc = *(*int32)(unsafe.Add(a, uint32(K)))
		if 1073741823 < cc {
		} else {
			cd = cc + -1
			*(*int32)(unsafe.Add(a, uint32(K))) = cd
			if cd != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, K)
				a = m.M
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
	} else {
		cV = m.G5
		*(*int32)(unsafe.Add(a, uint32(cV))) = cf + 1
	}
	if L == 0 {
	} else {
		cg = *(*int32)(unsafe.Add(a, uint32(L)))
		if 1073741823 < cg {
		} else {
			ch = cg + -1
			*(*int32)(unsafe.Add(a, uint32(L))) = ch
			if ch != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, L)
				a = m.M
			}
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
	} else {
		cW = m.G5
		*(*int32)(unsafe.Add(a, uint32(cW))) = cj + 1
	}
	if N == 0 {
	} else {
		ck = *(*int32)(unsafe.Add(a, uint32(N)))
		if 1073741823 < ck {
		} else {
			cl = ck + -1
			*(*int32)(unsafe.Add(a, uint32(N))) = cl
			if cl != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, N)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bP, b, bQ, L, N, ad, bR, bS, o, G, bT, bU, bV, H, ae int32
	var f, af, ag, bW, bX, c, ah, ai, aj, I, bY, bZ, b0, ak, al, O int32
	var am, an, b1, b2, b3, b4, ao, b5, P, ap, aq, ar, b6, b7, as, b8 int32
	var b9, ca, e, cb, w, cc, cd, Q, ce, cf, cg, at, k, ch, ci, cj int32
	var ck, cl, R, au, av, cm, x, aw, ax, ay, az, cn, co, h, aA, aB int32
	var cp, cq, cr, cs, aC, aD, aE, aF, aG, ct, S, cu, y, aH, aI, cv int32
	var cw, cx, aJ, aK, cy, T, cz, z, aL, aM, cA, cB, cC, aN, i, cD int32
	var aO, cE, aP, cF, cG, l, J, aQ, cH, cI, U, V, aR, aS, aT, aU int32
	var aV, A, s, aW, j, aX, aY, aZ, a0, cJ, cK, cL, cM, a1, W, a2 int32
	var a3, a4, a5, a6, cN, X, cO, B, a7, a8, cP, cQ, cR, a9, ba, bb int32
	var bc, g, bd, cS, cT, be, cU, cV, cW, t, cX, cY, Y, Z, bf, bg int32
	var bh, bi, bj, C, u, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var n, cZ, c0, aa, ab, bv, bw, bx, by, bz, D, v, bA, c1, c2, bB int32
	var bC, bD, bE, bF, d, bG, p, E, bH, bI, bJ, q, bK, bL, r, K int32
	var bM, bN, bO, F int32
	var c3 int64
	_, _ = bV, b0
	ac = 0
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bQ = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	if l3 == ac {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 58392
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 124857
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, I+124398, b)
	a = m.M
b:
	bO = m.G1
	Fn8736(m, bO+58371, 3250, bO+3760)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		F = r
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		F = r
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		F = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	F = r
	goto d
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		an = O
		goto V
	}
	am = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = am
V:
	b1 = m.G18
	if c == b1 {
		goto q
	}
	b2 = m.G17
	if c == b2 {
		goto q
	}
	b3 = m.G5
	if c != b3 {
		goto W
	}
q:
	b4 = m.G18
	P = an
	ap = base.B2i32(c != b4)
X:
	if 1073741823 < P {
		goto r
	}
	aq = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ap != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G16
	b7 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[450])))
	if ar == b6 {
		goto Y
	}
	b8 = m.G35
	if ar != b8 {
		goto Z
	}
Y:
	b9 = Fn8894(m, c, as)
	a = m.M
	e = b9
aa:
	if e != 0 {
		goto ab
	}
	d = 3257
a:
	bG = m.G1
	Fn8736(m, bG+58371, d, bG+3760)
	a = m.M
s:
	q = 0
f:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		r = q
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = q
	goto e
ac:
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
ad:
	ag = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if c != 0 {
		goto U
	}
	aj = m.G1
	Fn8736(m, aj+58371, 3256, aj+3760)
	a = m.M
	r = 0
	goto e
o:
	if l2 != 1 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	f = H
	goto j
p:
	bR = m.G1
	bS = Fn8873(m, l3, l1+l2<<2, b+64, b+60, l2, L, bR+58392)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bS < 0 {
		goto ac
	}
	if l2 != 0 {
		f = o
		goto j
	}
	if o != 0 {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 58392
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 124857
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, G+124398, b+32)
	a = m.M
	goto b
S:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto p
c:
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bJ = m.G1
	Fn8736(m, bJ+58371, E, bJ+3760)
	a = m.M
	goto s
W:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(0 <= ao) {
		p = c
		E = 3256
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = b5
	ap = base.B2i32(ao == 0)
	goto X
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c0 = m.G12
	if cZ == c0 {
		goto ag
	}
	bz = b + 68
	D = n
	v = 0
	bA = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	bB = Fn8729(m, D, bz, bA)
	a = m.M
	if v == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if bB != 0 {
		q = bB
		goto f
	}
	d = 3260
	goto a
i:
	aK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[445])))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[446])))
	cz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, T, cz)
	a = m.M
	if z == 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		i = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aL + 1
	i = z
w:
	cD = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[447])))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aP == 0 {
		goto aj
	}
	cF = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	l = cF
ak:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto al
	}
	if 1073741823 < J {
		goto x
	}
	aQ = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cI = m.G12
	if cH == cI {
		goto am
	}
	aV = b + 68
	A = l
	s = 0
	aW = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	j = Fn8729(m, A, aV, aW)
	a = m.M
	if s == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if j != 0 {
		goto ao
	}
	d = 3261
	goto a
Z:
	ca = m.Env.PyObject_GetItem(m, c, as)
	a = m.M
	e = ca
	goto aa
ab:
	cb = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[452])))
	cc = m.G5
	if w != cc {
		goto ap
	}
	cd = m.G5
	if e != cd {
		goto g
	}
	x = 1
h:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
aq:
	az = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if h != 0 {
		goto ar
	}
	d = 3258
	goto a
as:
	cm = m.Env.PyUnicode_Equal(m, e, w)
	a = m.M
	x = base.B2i32(cm != 0)
	goto h
g:
	at = 3257
	k = m.Env.PyObject_RichCompare(m, e, w, int32(2))
	a = m.M
	if k == 0 {
		p = e
		E = at
		goto c
	}
	ch = m.G18
	if k == ch {
		goto B
	}
	ci = m.G17
	if k == ci {
		goto B
	}
	cj = m.G5
	if k != cj {
		goto at
	}
B:
	ck = m.G18
	R = base.B2i32(k == ck)
au:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if R < 0 {
		p = e
		E = at
		goto c
	}
	x = R
	goto h
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = m.G10
	if Q == ce {
		goto g
	}
	cf = m.G26
	if Q != cf {
		goto av
	}
	if e != w {
		goto g
	}
	x = 1
	goto h
av:
	cg = m.G27
	if Q != cg {
		goto g
	}
	if e != w {
		goto as
	}
	x = 1
	goto h
at:
	cl = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	R = cl
	goto au
ar:
	cp = m.G18
	if h == cp {
		goto D
	}
	cq = m.G17
	if h == cq {
		goto D
	}
	cr = m.G5
	if h != cr {
		goto aw
	}
D:
	cs = m.G18
	aD = base.B2i32(h == cs)
ax:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto E
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aD != 0 {
		goto i
	}
	aG = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[445])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[454])))
	cu = *(*int32)(unsafe.Add(a, uint32(S)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, S, cu)
	a = m.M
	if y == 0 {
		goto ay
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		n = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
	n = y
	goto k
aw:
	aC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto ax
	}
	p = h
	E = 3258
	goto c
ay:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto F
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aI, cw)
	a = m.M
	if cx != 0 {
		goto az
	}
	d = 3260
	goto a
F:
	aJ = Fn8739(m, S)
	a = m.M
	if aJ != 0 {
		n = aJ
		goto k
	}
	d = 3260
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ai:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto G
	}
	cA = m.G22
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aM, cB)
	a = m.M
	if cC != 0 {
		goto aA
	}
	d = 3261
	goto a
G:
	aN = Fn8739(m, T)
	a = m.M
	if aN != 0 {
		i = aN
		goto w
	}
	d = 3261
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aj:
	cG = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	l = cG
	goto ak
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if a3 == 0 {
		goto aB
	}
	a6 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[445])))
	X = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[448])))
	cO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cN, X, cO)
	a = m.M
	if B == 0 {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		g = B
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	g = B
J:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = m.G16
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[449])))
	if bd == cS {
		goto aD
	}
	cU = m.G35
	if bd != cU {
		goto aE
	}
aD:
	cV = Fn8894(m, f, be)
	a = m.M
	t = cV
aF:
	if t == 0 {
		goto aG
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = m.G12
	if cX == cY {
		goto aH
	}
	bj = b + 68
	C = g
	u = 0
	bk = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bl = Fn8729(m, C, bj, bk)
	a = m.M
	if u == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	if bl != 0 {
		q = bl
		goto f
	}
	d = 3262
	goto a
al:
	W = 3261
	if 1073741823 < J {
		d = W
		goto a
	}
	a2 = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = W
	goto a
am:
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aR + 1
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto M
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	aV = b + 64
	A = U
	s = V
	aW = 2
	goto an
ao:
	cJ = m.G18
	if j == cJ {
		goto N
	}
	cK = m.G17
	if j == cK {
		goto N
	}
	cL = m.G5
	if j != cL {
		goto aL
	}
N:
	cM = m.G18
	a3 = base.B2i32(j == cM)
	goto H
aL:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a1 {
		a3 = a1
		goto H
	}
	p = j
	E = 3261
	goto c
aB:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		q = ba
		goto f
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	q = bc
	goto f
aC:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto O
	}
	cP = m.G22
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a8, cQ)
	a = m.M
	if cR != 0 {
		goto aM
	}
	d = 3262
	goto a
O:
	a9 = Fn8739(m, X)
	a = m.M
	if a9 != 0 {
		g = a9
		goto J
	}
	d = 3262
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	cW = m.Env.PyObject_GetItem(m, f, be)
	a = m.M
	t = cW
	goto aF
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bu = m.G1
	Fn8736(m, bu+58371, 3262, bu+3760)
	a = m.M
	goto s
aH:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
aN:
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bg {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg + 1
aO:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bj = b + 64
	C = Y
	u = Z
	bk = 2
	goto aI
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	bz = b + 64
	D = aa
	v = ab
	bA = 3
	goto ah
}
func Fn9385(m *base.Module, l0 int32) int32 {
	a := m.M
	var bT, d, bU, aj, bV, bW, bX, ak, al, E, O, am, an, ao, ap, aq int32
	var ar, P, bY, bZ, b0, b1, Q, as, R, at, b2, au, S, b3, av, b4 int32
	var aw, ax, ay, az, T, aA, aB, U, F, V, W, aC, b5, aD, aE, G int32
	var b6, H, b7, aF, aG, aH, aI, I, X, Y, b8, b9, ca, aJ, cb, aK int32
	var cc, aL, z, aM, aN, aO, aP, cd, ce, aQ, cf, cg, ch, ci, Z, cj int32
	var ck, cl, cm, aa, cn, co, aR, cp, cq, q, aS, cr, cs, l, ct, cu int32
	var cv, J, r, aT, aU, cw, cx, cy, aV, aW, A, cz, cA, s, aX, cB int32
	var cC, cD, aY, aZ, a0, cE, ab, cF, n, a1, cG, a2, t, cH, cI, cJ int32
	var a3, a4, a5, a6, a7, cK, ac, cL, o, a8, cM, a9, u, cN, cO, cP int32
	var ba, bb, bc, bd, ad, cQ, cR, ae, cS, h, be, bf, K, bg, v, cT int32
	var cU, cV, bh, bi, w, cW, cX, cY, bj, bk, bl, bm, cZ, c0, i, c1 int32
	var c2, c3, c4, bn, bo, bp, bq, br, af, c5, c6, bs, c7, p, bt, c8 int32
	var bu, x, c9, da, db, bv, bw, bx, by, ag, dc, dd, de, df, bz, dg int32
	var dh, di, dj, bA, dk, dl, dm, dn, j, bB, bC, do, dp, dq, L, dr int32
	var ds, dt, du, k, dv, B, bD, dw, dx, dy, bE, bF, y, bG, dz, dA int32
	var dB, bH, bI, e, f, g, bJ, bK, C, D, bL, bM, bN, b, c, dC int32
	var bO, dD, dE, ah, bP, N, dF, bQ, bR, dG, dH, dI, dJ, dK, dL, bS int32
	var ai int32
	_, _ = b2, dv
	bT = m.G0
	d = bT - 256
	m.G0 = d
	bU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[455])))
	if aj == 0 {
		goto y
	}
	if aj != l0 {
		goto z
	}
	ai = 0
g:
	m.G0 = d + 256
	return ai
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
A:
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[455]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[456]))) = E
	O = 0
	if E != 0 {
		goto B
	}
	b = O
	c = 1
a:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[455])))
	if bO == 0 {
		goto C
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[456])))
	if b^1|base.B2i32(dE == 0) != 0 {
		N = bO
		goto D
	}
	ah = m.G1
	Fn9394(m, ah+44305, c, ah+2880)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[455])))
	if bP == 0 {
		goto c
	}
	N = bP
D:
	dF = m.G1
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[455]))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[455])))
	if dL != 0 {
		goto E
	}
	bS = -1
F:
	ai = bS
	goto g
z:
	bV = m.G1
	bW = m.G6
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+121599)
	a = m.M
	ai = -1
	goto g
B:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
G:
	an = m.G1
	ao = m.Env.PyImport_AddModuleRef(m, an+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[457]))) = ao
	if ao == 0 {
		b = O
		c = 1
		goto a
	}
	ap = m.G1
	aq = m.Env.PyImport_AddModuleRef(m, ap+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[458]))) = aq
	if aq == 0 {
		b = O
		c = 1
		goto a
	}
	ar = 0
	P = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[455])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[457])))
	b0 = m.Env.PyObject_SetAttrString(m, bY, P+95542, bZ)
	a = m.M
	if !(ar <= b0) {
		b = ar
		c = 1
		goto a
	}
	b1 = m.G7
	Q = *(*int32)(unsafe.Add(a, uint32(b1)))
	if Q&-65536 == 51314688 {
		goto H
	}
	as = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(Q) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(Q)>>(uint(as)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 44310
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R + 54148
	at = d + 48
	b2 = m.Env.PyOS_snprintf(m, at, int32(200), R+72410, d+as)
	a = m.M
	au = 1
	S = 0
	b3 = m.Env.PyErr_WarnEx(m, S, at, au)
	a = m.M
	if b3 < S {
		b = S
		c = au
		goto a
	}
H:
	av = 0
	b4 = m.G1
	aw = m.Env.PyTuple_New(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[459]))) = aw
	if aw == 0 {
		b = av
		c = 1
		goto a
	}
	ax = 0
	ay = m.G1
	az = m.Env.PyBytes_FromStringAndSize(m, ay+124857, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[460]))) = az
	if az == 0 {
		b = ax
		c = 1
		goto a
	}
	T = 0
	aA = m.G1
	aB = m.Env.PyUnicode_FromStringAndSize(m, aA+124857, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[461]))) = aB
	if aB == T {
		b = T
		c = 1
		goto a
	}
	U = 0
	F = U
	V = U
	W = U
I:
	aC = m.G1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+658480+F))))
	aD = b5 & 63
	aE = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aC+658704+V, aD, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	if G == aE {
		H = G
		goto h
	}
	if uint32(W) < 9 {
		H = G
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	H = b6
h:
	if H != 0 {
		goto J
	}
	b = 0
	c = 1
	goto a
K:
	aH = m.G1
	aI = m.Env.PyBytes_FromStringAndSize(m, aH+658704+aF, int32(207))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[462]))) = aI
	I = 0
	X = 1
	if aI == I {
		b = I
		c = X
		goto a
	}
	Y = 76
L:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+1037860+Y)))
	ca = m.Env.PyObject_Hash(m, b9)
	a = m.M
	if ca == -1 {
		b = I
		c = X
		goto a
	}
	aJ = Y + 4
	if aJ != 304 {
		Y = aJ
		goto L
	}
	cb = m.G1
	aK = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[463]))) = aK
	if aK == 0 {
		b = I
		c = X
		goto a
	}
	cc = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	aL = 1
	z = m.Env.PyTuple_Pack(m, aL, d)
	a = m.M
	if z == 0 {
		goto M
	}
	aM = m.G1
	aN = Fn9386(m, 0, aM+904288, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[464]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		aQ = aN
		goto N
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[464])))
	aQ = ce
N:
	if aQ != 0 {
		goto i
	}
M:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto i
	}
	b = 1
	c = aL
	goto a
J:
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b7+1037860+F+76))) = H
	aF = V + aD
	aG = W + 1
	if aG != 56 {
		F = F + 4
		V = aF
		W = aG
		goto I
	}
	goto K
i:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg != 0 {
		goto d
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[465])))
	if ci == 0 {
		goto P
	}
	Z = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[455])))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[466])))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[467])))
	cm = m.Env.PyObject_SetAttr(m, cj, ck, cl)
	a = m.M
	if cm < 0 {
		goto d
	}
P:
	aa = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aa == 0 {
		goto d
	}
	cn = m.G1
	co = m.Env.PyDict_GetItemString(m, aa, cn+44310)
	a = m.M
	if co != 0 {
		goto Q
	}
	aR = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[455])))
	cq = m.Env.PyDict_SetItemString(m, aa, aR+44310, cp)
	a = m.M
	if cq < 0 {
		goto d
	}
Q:
	q = m.G1
	aS = m.G16
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[468]))) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[469]))) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[470]))) = q + 1038148
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[471]))) = q + 1038096
	cr = Fn9387(m)
	a = m.M
	if cr < 0 {
		goto d
	}
	cs = Fn9388(m)
	a = m.M
	if cs < 0 {
		goto d
	}
	l = 1
	ct = Fn9389(m)
	a = m.M
	if 0 <= ct {
		goto R
	}
	b = l
	c = 1
	goto a
d:
	bN = 1
	b = bN
	c = bN
	goto a
R:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[472])))
	J = 0
	r = Fn9390(m, cv, J, J, J, J)
	a = m.M
	if r == 0 {
		b = l
		c = 3
		goto a
	}
	aT = 0
	aU = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[456])))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[472])))
	cy = m.Env.PyDict_SetItem(m, cw, cx, r)
	a = m.M
	if aT <= cy {
		goto S
	}
	e = r
	f = 3
	g = aT
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if g == 0 {
		b = l
		c = f
		goto a
	}
	C = f
	D = g
k:
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		b = l
		c = C
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		b = l
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	b = l
	c = C
	goto a
S:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	A = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[473])))
	s = Fn9390(m, cA, A, A, A, A)
	a = m.M
	if s == 0 {
		b = l
		c = 4
		goto a
	}
	aX = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[456])))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[473])))
	cD = m.Env.PyDict_SetItem(m, cB, cC, s)
	a = m.M
	if !(0 <= cD) {
		e = s
		f = 4
		g = A
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a0 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cE
	ab = 0
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[475])))
	n = Fn9390(m, cF, d+48, 1, ab, ab)
	a = m.M
	if n == 0 {
		b = 1
		c = 5
		goto a
	}
	a1 = 5
	cG = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[474])))
	t = Fn9391(m, n, a2)
	a = m.M
	if t == 0 {
		e = n
		f = a1
		g = ab
		goto b
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[456])))
	cJ = m.Env.PyDict_SetItem(m, cI, a2, t)
	a = m.M
	if !(0 <= cJ) {
		e = n
		f = a1
		g = t
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	a7 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cK
	ac = 0
	cL = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[477])))
	o = Fn9390(m, cL, d+48, 1, ac, ac)
	a = m.M
	if o == 0 {
		b = 1
		c = 6
		goto a
	}
	a8 = 6
	cM = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[476])))
	u = Fn9391(m, o, a9)
	a = m.M
	if u == 0 {
		e = o
		f = a8
		g = ac
		goto b
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[456])))
	cP = m.Env.PyDict_SetItem(m, cO, a9, u)
	a = m.M
	if !(0 <= cP) {
		e = o
		f = a8
		g = u
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ad = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cR
	ae = 0
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[480])))
	h = Fn9390(m, cS, d+48, 2, ae, ae)
	a = m.M
	if h == 0 {
		b = 1
		c = 7
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[479])))
	K = 7
	bg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[478])))
	v = Fn9391(m, h, bg)
	a = m.M
	if v == 0 {
		e = h
		f = K
		g = ae
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[456])))
	cV = m.Env.PyDict_SetItem(m, cU, bg, v)
	a = m.M
	if !(0 <= cV) {
		e = h
		f = K
		g = v
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = Fn9391(m, h, bf)
	a = m.M
	if w == 0 {
		e = h
		f = K
		g = 0
		goto b
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[456])))
	cY = m.Env.PyDict_SetItem(m, cX, bf, w)
	a = m.M
	if cY < 0 {
		e = h
		f = K
		g = w
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[478])))
	i = Fn9392(m, c0)
	a = m.M
	if i == 0 {
		b = 1
		c = 9
		goto a
	}
	c1 = m.G18
	if i == c1 {
		goto u
	}
	c2 = m.G17
	if i == c2 {
		goto u
	}
	c3 = m.G5
	if i != c3 {
		goto T
	}
u:
	c4 = m.G18
	bp = base.B2i32(i == c4)
U:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if bp == 0 {
		goto e
	}
	af = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[482])))
	bs = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[483])))
	p = Fn9390(m, c6, d+48, bs, c7, bs)
	a = m.M
	if p != 0 {
		goto V
	}
	b = 1
	c = 10
	goto a
T:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bn <= bo {
		bp = bo
		goto U
	}
	e = i
	f = 9
	g = bn
	goto b
e:
	ag = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[456])))
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[484])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[485])))
	df = m.Env.PyDict_SetItem(m, dc, dd, de)
	a = m.M
	if 0 <= df {
		goto W
	}
	b = 1
	c = 13
	goto a
V:
	bt = 10
	c8 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[481])))
	x = Fn9391(m, p, bu)
	a = m.M
	if x == 0 {
		e = p
		f = bt
		g = 0
		goto b
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[456])))
	db = m.Env.PyDict_SetItem(m, da, bu, x)
	a = m.M
	if db < 0 {
		e = p
		f = bt
		g = x
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
W:
	bz = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[456])))
	dh = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[486])))
	di = m.G5
	dj = m.Env.PyDict_SetItem(m, dg, dh, di)
	a = m.M
	if !(0 <= dj) {
		b = 1
		c = 16
		goto a
	}
	bA = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[456])))
	dl = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[487])))
	dm = m.G17
	dn = m.Env.PyDict_SetItem(m, dk, dl, dm)
	a = m.M
	if !(0 <= dn) {
		b = 1
		c = 19
		goto a
	}
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		b = 1
		c = 22
		goto a
	}
	bB = 22
	bC = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[488])))
	dp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[489])))
	dq = m.Env.PyDict_SetItem(m, j, do, dp)
	a = m.M
	if !(0 <= dq) {
		e = j
		f = bB
		g = 0
		goto b
	}
	L = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[490])))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[491])))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[456])))
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[492])))
	k = Fn9393(m, dr, ds, dt, du)
	a = m.M
	if k == 0 {
		e = j
		f = bB
		g = 0
		goto b
	}
	dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = j
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	if B == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	bD = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[456])))
	dx = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[490])))
	dy = m.Env.PyDict_SetItem(m, dw, dx, k)
	a = m.M
	if !(0 <= dy) {
		C = 22
		D = k
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bG = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[456])))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[493])))
	dB = m.Env.PyDict_SetItem(m, dz, dA, y)
	a = m.M
	if !(0 <= dB) {
		C = 1
		D = y
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
C:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG != 0 {
		goto c
	}
	dH = m.G1
	dI = m.G3
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+44305)
	a = m.M
	goto c
E:
	bS = 0
	goto F
}
func Fn11445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, X, b, Y, w, x, D, y, Z, aa, d, o, ab, ac, ad, p int32
	var E, c, F, ae, z, af, f, G, q, ag, ah, ai, H, I, J, aj int32
	var ak, al, K, e, am, L, an, N, ao, ap, g, A, O, aq, P, ar int32
	var Q, as, at, r, h, s, R, t, i, j, k, l, S, B, T, u int32
	var v, U, V, W, n int32
	var au int64
	_, _ = ad, ai
	C = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	Y = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == C {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 105804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, q+124398, b)
	a = m.M
a:
	W = m.G1
	Fn11354(m, W+105627, 129, W+1743)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		n = u
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		n = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = u
	goto c
b:
	Fn11336(m, j)
	a = m.M
	Fn11336(m, i)
	a = m.M
	Fn11336(m, k)
	a = m.M
	Fn11336(m, l)
	a = m.M
	S = m.G1
	Fn11354(m, S+105627, 130, S+1743)
	a = m.M
	B = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == B {
		n = B
		goto c
	}
	u = B
	v = T
	goto h
i:
	t = 0
	i = t
	j = t
	k = t
	l = t
	goto b
d:
	am = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[497])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if N == 0 {
		goto l
	}
	ao = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	g = ao
m:
	A = 0
	if g != 0 {
		goto n
	}
	O = 0
	i = O
	j = e
	k = O
	l = A
	goto b
o:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto p
	}
	aj = m.G22
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, J, ak)
	a = m.M
	if al == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p:
	K = Fn11357(m, z)
	a = m.M
	if K == 0 {
		goto i
	}
	e = K
	goto d
q:
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[495])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[496])))
	af = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ae, z, af)
	a = m.M
	if f == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	e = f
	goto d
f:
	if l2 != 1 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
g:
	y = 0
	Z = m.G1
	aa = Fn11437(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, Z+105804, y)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < y {
		goto q
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 105804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, o+124398, b+32)
	a = m.M
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
l:
	ap = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	g = ap
	goto m
n:
	aq = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[498])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if Q == 0 {
		goto t
	}
	as = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	r = as
u:
	if r != 0 {
		goto v
	}
	i = g
	j = e
	k = 0
	l = A
	goto b
t:
	at = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	r = at
	goto u
v:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		i = g
		j = e
		k = r
		l = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s == 0 {
		R = 0
		i = R
		j = e
		k = R
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	u = s
	v = c
	goto h
}
func Fn11726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b7, d, b8, ai, aj, aG, ak, b9, ca, t, Q, cb, cc, cd, R int32
	var aH, c, ce, aI, cf, aJ, cg, S, ch, ci, cj, aK, aL, ck, T, aM int32
	var n, aN, cl, al, aO, cm, cn, aP, aQ, am, co, cp, an, aR, aS, u int32
	var cq, ao, aT, cr, cs, aU, ct, aV, cu, aW, cv, cw, U, H, cx, ap int32
	var aX, cy, cz, aY, b, aq, cA, aZ, cB, a0, cC, cD, f, cE, cF, cG int32
	var cH, a1, a2, a3, a4, a5, cI, a6, cJ, a7, cK, cL, C, a8, a9, cM int32
	var cN, V, cO, ba, cP, cQ, l, cR, bb, cS, bc, cT, cU, e, W, bd int32
	var be, bf, ar, cV, bg, bh, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, X, c7, Y, as, bi, k, bj, c8, c9, da, bk, at, bl, bm, g int32
	var db, au, bn, dc, dd, bo, bp, Z, bq, de, df, dg, br, dh, di, aa int32
	var h, dj, av, bs, dk, dl, bt, bu, ab, bv, dm, dn, bw, bx, by, bz int32
	var bA, do, bB, dp, bC, dq, dr, i, ds, dt, du, dv, bD, bE, bF, bG int32
	var dw, bH, dx, bI, dy, dz, ac, j, dA, aw, bJ, dB, dC, bK, bL, ad int32
	var bM, dD, dE, o, p, q, r, ae, ax, ay, az, aA, bN, bO, aB, bP int32
	var bQ, bR, bS, D, bT, bU, bV, I, J, K, L, N, bW, bX, v, w int32
	var x, y, bY, bZ, E, F, G, z, A, B, b0, b1, O, af, b2, aC int32
	var dF, aD, ag, aE, b3, s, ah, b4, b5, b6, P int32
	var dG int64
	_, _ = cd, cj
	aF = 0
	b7 = m.G0
	d = b7 - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aF
	b8 = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dG
	if l3 == aF {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 96454
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S + 124857
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, S+124398, d)
	a = m.M
b:
	b6 = m.G1
	Fn11507(m, b6+96424, 1190, b6+2541)
	a = m.M
	P = 0
e:
	m.G0 = d + 80
	return P
p:
	if T != 0 {
		goto N
	}
	aM = m.G1
	Fn11507(m, aM+96424, 1191, aM+2541)
	a = m.M
O:
	s = 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ah == 0 {
		P = s
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b4 {
		P = s
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5
	if b5 != 0 {
		P = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	P = s
	goto e
P:
	ck = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	T = ck
	goto p
Q:
	if t == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	ce = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[500])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aJ == 0 {
		goto P
	}
	cg = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	T = cg
	goto p
n:
	if l2 != 1 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = R
	c = R
	goto j
o:
	ak = 0
	b9 = m.G1
	ca = Fn11625(m, l3, l1+l2<<2, d+64, ak, d+60, l2, ai, b9+96454, ak)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ca < ak {
		goto Q
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q + 96454
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Q + 124857
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, Q+124398, d+32)
	a = m.M
	goto b
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
S:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	goto o
q:
	if 1073741823 < aD {
		s = ag
		goto f
	}
	b3 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3
	if b3 != 0 {
		s = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	s = ag
	goto f
r:
	dF = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = dF
	ag = 0
	aE = aC
	goto q
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto T
	}
	aN = 0
	o = T
	p = aN
	q = aN
	r = 1191
a:
	ae = o
	ax = p
	ay = q
	az = 0
	aA = r
U:
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	aB = 0
	if ay == aB {
		v = aB
		w = ax
		x = az
		y = aA
		goto k
	}
	I = aB
	J = ax
	K = ay
	L = az
	N = aA
t:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		v = I
		w = J
		x = L
		y = N
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		v = I
		w = J
		x = L
		y = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
	w = J
	x = L
	y = N
k:
	if x == 0 {
		E = v
		F = w
		G = y
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		E = v
		F = w
		G = y
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		E = v
		F = w
		G = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	E = v
	F = w
	G = y
g:
	if E == 0 {
		O = F
		af = G
		goto l
	}
	z = E
	A = F
	B = G
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		O = A
		af = B
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		O = A
		af = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	O = A
	af = B
l:
	b2 = m.G1
	Fn11507(m, b2+96424, af, b2+2541)
	a = m.M
	if O != 0 {
		aC = O
		goto r
	}
	goto O
u:
	bV = 0
	I = bV
	J = bV
	K = n
	L = bU
	N = 1191
	goto t
c:
	bT = m.G1
	Fn11507(m, bT+96424, D, bT+2541)
	a = m.M
	aC = b
	goto r
i:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if bR <= 1073741823 {
		goto V
	}
	s = b
	goto f
v:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
T:
	cl = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[500])))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		aP = al
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[500])))
	aP = cn
W:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
X:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = am
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	an = m.Env.PyObject_VectorcallMethod(m, cp, d+64, int32(-2147483647), am)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if an == 0 {
		bU = am
		goto u
	}
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		o = an
		p = 0
		q = n
		r = 1191
		goto a
	}
	cq = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[502])))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		aU = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[502])))
	aU = cs
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aU
	ct = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[503])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aW == 0 {
		goto Z
	}
	cv = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	U = cv
aa:
	if U == 0 {
		bU = u
		goto u
	}
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto ab
	}
	ae = U
	ax = 0
	ay = n
	az = u
	aA = 1191
	goto U
Z:
	cw = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	U = cw
	goto aa
ab:
	cx = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[503])))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		aY = ap
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[503])))
	aY = cz
ac:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aY
	b = m.Env.PyList_New(m, int32(3))
	a = m.M
	if b == 0 {
		I = H
		J = 0
		K = n
		L = u
		N = 1191
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	cA = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[503])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a0 == 0 {
		goto ad
	}
	cC = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	f = cC
ae:
	if f != 0 {
		goto af
	}
	D = 1193
	goto c
ad:
	cD = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	f = cD
	goto ae
af:
	cE = m.G18
	if f == cE {
		goto x
	}
	cF = m.G17
	if f == cF {
		goto x
	}
	cG = m.G5
	if f != cG {
		goto ag
	}
x:
	cH = m.G18
	a3 = base.B2i32(f == cH)
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if a3 != 0 {
		goto d
	}
	cI = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[504])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a7 == 0 {
		goto ai
	}
	cK = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	C = cK
aj:
	if C != 0 {
		goto ak
	}
	D = 1194
	goto c
ag:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ah
	}
	o = f
	p = b
	q = a1
	r = 1193
	goto a
d:
	do = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[505])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bC == 0 {
		goto al
	}
	dq = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	i = dq
am:
	if i != 0 {
		goto an
	}
	D = 1199
	goto c
ai:
	cL = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	C = cL
	goto aj
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if C == cM {
		goto ao
	}
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[504])))
	if V == 0 {
		goto ap
	}
	cP = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	l = cP
aq:
	if l != 0 {
		goto ar
	}
	D = 1195
	goto c
A:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto d
B:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto d
	}
	bA = g
	goto A
ao:
	dg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[506])))
	if V == 0 {
		goto as
	}
	dh = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	aa = dh
at:
	if aa != 0 {
		goto au
	}
	D = 1197
	goto c
ap:
	cQ = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	l = cQ
	goto aq
ar:
	cR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[507])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bc == 0 {
		goto av
	}
	cT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, bb)
	a = m.M
	e = cT
aw:
	W = 0
	bd = 1195
	if e == W {
		o = l
		p = b
		q = W
		r = bd
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G27
	if ar != cV {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto ay
	}
	k = e
m:
	bj = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = Fn11688(m, d+64, 3, da+11, bk<<25>>31+int32(uint32(bk)>>2)&7)
	a = m.M
	if at == 0 {
		o = k
		p = b
		q = W
		r = bd
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g != 0 {
		goto az
	}
	z = at
	A = b
	B = 1195
	goto h
av:
	cU = m.Env.PyObject_GetAttr(m, l, bb)
	a = m.M
	e = cU
	goto aw
E:
	if 1073741823 < as {
		k = Y
		goto m
	}
	bi = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		k = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = Y
	goto m
ax:
	cW = m.G26
	if ar != cW {
		goto aA
	}
	cX = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = cZ
F:
	if X != 0 {
		goto aB
	}
	z = e
	A = b
	B = 1195
	goto h
ay:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	Y = e
	as = bh
	goto E
aA:
	c0 = m.G10
	if ar == c0 {
		c1 = m.G10
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = c3
		goto F
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[510])))
	c6 = m.Env.PyObject_Format(m, e, c5)
	a = m.M
	X = c6
	goto F
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	as = c7
	goto E
az:
	db = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[504])))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		bo = au
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[504])))
	bo = dd
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp <= Z {
		goto G
	}
	if Z <= bp>>1 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z + 1
	de = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(de+Z<<2))) = g
	goto B
G:
	df = m.Env.PyList_Append(m, b, g)
	a = m.M
	if df != -1 {
		goto B
	}
	o = g
	p = b
	q = W
	r = 1195
	goto a
as:
	di = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	aa = di
	goto at
au:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		o = aa
		p = b
		q = 0
		r = 1197
		goto a
	}
	dj = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[506])))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		bt = av
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[506])))
	bt = dl
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bu <= ab {
		goto H
	}
	if ab <= bu>>1 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dm+ab<<2))) = h
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx == 0 {
		bA = h
		goto A
	}
	goto d
H:
	dn = m.Env.PyList_Append(m, b, h)
	a = m.M
	if dn != -1 {
		goto aG
	}
	z = h
	A = b
	B = 1197
	goto h
al:
	dr = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	i = dr
	goto am
an:
	ds = m.G18
	if i == ds {
		goto I
	}
	dt = m.G17
	if i == dt {
		goto I
	}
	du = m.G5
	if i != du {
		goto aH
	}
I:
	dv = m.G18
	bE = base.B2i32(i == dv)
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if bE == 0 {
		goto i
	}
	dw = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[511])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bI == 0 {
		goto aJ
	}
	dy = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	ac = dy
aK:
	if ac != 0 {
		goto aL
	}
	D = 1200
	goto c
aH:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto aI
	}
	E = i
	F = b
	G = 1199
	goto g
aJ:
	dz = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	ac = dz
	goto aK
aL:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		z = ac
		A = b
		B = 1200
		goto h
	}
	dA = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[511])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		bK = aw
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[511])))
	bK = dC
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL <= ad {
		goto K
	}
	if ad <= bL>>1 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dD+ad<<2))) = j
	goto v
K:
	dE = m.Env.PyList_Append(m, b, j)
	a = m.M
	if dE != -1 {
		goto v
	}
	o = j
	p = b
	q = 0
	r = 1200
	goto a
V:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	aD = bS
	ag = b
	aE = b
	goto q
}
