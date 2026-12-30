//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p96"
	"unsafe"
)

func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 19660
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aX = B + 6745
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
	cL = m.Env.PyErr_Format(m, cK, B+124861, b)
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
	Fn435(m, cy+19640, 210, cy+2336)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 19660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 27635
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, aj+124861, b+32)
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
	Fn435(m, ci+19640, ch, ci+2336)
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
	cB = Fn540(m, l3, l1+l2<<2, b+64, b+80, l2, ao, cA+19660)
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
	aX = B + 7219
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
	e = Fn556(m, s, 1, a6)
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
	Fn435(m, b9+19640, y, b9+2336)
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
	Fn435(m, bV+19640, aD, bV+2336)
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
	g = Fn556(m, t, bq, bq)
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
	dh = Fn473(m, bL, dg)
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
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1007(m, l0)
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
	Fn1108(m)
	a = m.M
	Fn996(m, cX+25524, y, cX+4083)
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
	L = Fn986(m, K, bD, bE)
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
	m.Env.PyErr_SetString(m, c3, c1+36591)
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
	de = Fn1018(m, a4, dd)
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
	b0 = Fn1107(m, C, dI)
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
	bu = Fn999(m, aw)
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
	by = Fn999(m, ax)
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
	W = Fn986(m, N, bO, bN)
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
	s = Fn986(m, Q, cg, ch)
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
	Y = Fn986(m, S, ct, cs)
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
	b7 = Fn999(m, aD)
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
	cb = Fn999(m, aE)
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
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	db = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 14369
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+124861, b)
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
	Fn3457(m, b8+14352, 264, b8+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 14369
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, Q+124861, b+32)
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
	p = Fn3648(m, z, A)
	a = m.M
	if p != 0 {
		goto aa
	}
	d = c
	e = 267
a:
	bP = m.G1
	Fn3457(m, bP+14352, e, bP+4472)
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
	ci = Fn3584(m, l3, at, b+64, af, b+96, l2, F, ch+14369, af)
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
	cd = Fn3584(m, l3, at, b+64, aa, b+96, l2, F, cc+14369, aa)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[16])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[16])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[17])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[18])))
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
	I = Fn3648(m, p, B)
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
	bw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[16])))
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
	by = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[17])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[18])))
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
	C = Fn3601(m, c, al, al)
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[19])))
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
	i = Fn3601(m, u, am, am)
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
	an = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[20])))
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bo {
		bp = an
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bo + 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[20])))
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
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b5, b, b6, V, W, ak, X, b7, b8, o, G, b9, ca, cb, H int32
	var al, h, am, an, Y, cc, cd, k, ao, ce, cf, i, ap, aq, ar, as int32
	var Z, cg, at, au, p, ch, av, aw, I, ci, cj, ck, ax, ay, cl, cm int32
	var az, aA, d, cn, aB, aC, q, aD, aE, aF, J, co, aG, r, cp, K int32
	var aa, aH, aI, aJ, aK, C, w, aL, aM, ab, c, aN, aO, aP, aQ, aR int32
	var aS, aT, D, cq, ac, s, cr, aU, ad, aV, ae, aW, cs, L, e, f int32
	var aX, aY, ct, cu, N, aZ, a0, a1, a2, O, a3, a4, a5, a6, a7, a8 int32
	var a9, cv, ba, cw, bb, cx, bc, x, y, z, A, cy, bd, cz, cA, cB int32
	var be, cC, cD, cE, cF, g, bf, bg, bh, bi, cG, cH, cI, cJ, cK, af int32
	var bj, bk, cL, ag, bl, P, bm, bn, bo, bp, E, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, Q, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, cM, cN, bL, cO, cP, cQ, cR, B, bM, bN, bO, bP, cS, cT, ah int32
	var bQ, bR, t, u, j, R, bS, bT, bU, bV, S, bW, bX, T, bY, bZ int32
	var b0, ai, l, n, b1, b2, v, U, b3, b4, F int32
	var cU int64
	_, _ = cb, ck
	aj = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	b6 = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	if l3 == aj {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 23285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 125320
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, I+124861, b)
	a = m.M
b:
	aA = m.G1
	Fn3457(m, aA+23272, 972, aA+4472)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		F = v
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		F = v
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		F = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	F = v
	goto e
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		v = n
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		v = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = n
	goto f
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	b0 = m.G1
	Fn3457(m, b0+23272, 976, b0+4472)
	a = m.M
	ai = 0
	if u == ai {
		v = ai
		goto f
	}
	l = u
	n = ai
	goto c
a:
	u = 0
	j = t
	goto d
k:
	cn = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[22])))
	q = m.Env.X_PyType_Lookup(m, aB, aC)
	a = m.M
	if q == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+136))
	if aE != 0 {
		goto U
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aG = aD
	r = q
W:
	cp = m.G12
	if aG == cp {
		goto X
	}
	C = r
	w = 0
	aL = b + 60
	aM = -2147483648
Y:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	c = Fn3468(m, C, aL, aM, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if w == ab {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	if c == aR {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ac = cq
Z:
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	if s == 0 {
		goto aa
	}
	cr = m.G5
	if s != cr {
		goto ab
	}
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aU != 0 {
		ac = aU
		goto Z
	}
	ad = 0
	L = ad
	e = ad
	f = ad
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
ad:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	if N == a1 {
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = L
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if O == a3 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[24])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if bb != 0 {
		goto af
	}
	cx = m.Env.PyObject_Call(m, d, ba, int32(0))
	a = m.M
	B = cx
F:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto G
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if B != 0 {
		goto ag
	}
	u = c
	j = 0
	goto d
ah:
	az = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, p, i, at)
	a = m.M
	if az != 0 {
		d = az
		goto k
	}
	t = 0
	goto a
ai:
	cl = m.G4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetObject(m, cm, au)
	a = m.M
	t = 0
	goto a
aj:
	if o == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Y = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	k = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == 0 {
		t = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
al:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28])))
	i = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483647), k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto H
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto I
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if i == Z {
		t = Z
		goto a
	}
	cg = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[29])))
	p = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if p == 0 {
		goto ai
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ch)+136))
	if av != 0 {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
	d = p
	goto k
A:
	if l2 != 1 {
		goto S
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	h = H
	goto q
B:
	X = 0
	b7 = m.G1
	b8 = Fn3584(m, l3, l1+l2<<2, b+56, X, b+52, l2, V, b7+23285, X)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b8 < X {
		goto aj
	}
	if l2 != 0 {
		h = o
		goto q
	}
	if o != 0 {
		h = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 23285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 125320
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, G+124861, b+32)
	a = m.M
	goto b
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto B
m:
	ah = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		t = ah
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		t = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = ah
	goto a
T:
	cS = m.G4
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetObject(m, cT, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
U:
	J = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, q, i, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = co
	r = J
	goto W
X:
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto J
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	C = K
	w = aa
	aL = b + 56
	aM = 1
	goto Y
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
aq:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
ar:
	cs = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	L = s
	e = ae
	f = cs
	goto ac
af:
	cM = m.G1
	cN = m.Env.Py_EnterRecursiveCall(m, cM+12782)
	a = m.M
	if cN != 0 {
		goto K
	}
	bL = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bL != 0 {
		B = bL
		goto F
	}
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO != 0 {
		goto K
	}
	cP = m.G1
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+51519)
	a = m.M
K:
	B = 0
	goto F
ae:
	bc = m.G1
	Fn3457(m, bc+23272, 977, bc+4472)
	a = m.M
	Fn3458(m, D, b+68, b+76, b+72)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if A == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if bd != 0 {
		goto as
	}
	cz = m.Env.PyObject_Call(m, d, A, int32(0))
	a = m.M
	g = cz
L:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	cG = m.G18
	if g == cG {
		goto O
	}
	cH = m.G17
	if g == cH {
		goto O
	}
	cI = m.G5
	if g != cI {
		goto at
	}
O:
	cJ = m.G18
	af = base.B2i32(g == cJ)
au:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if af < 0 {
		goto r
	}
	if af != 0 {
		goto av
	}
	cL = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3496(m, cL, x, y, z)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
r:
	bl = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = L
	if P == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	E = 0
	if f == E {
		u = c
		j = E
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		u = c
		j = E
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		u = c
		j = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = c
	j = E
	goto d
av:
	if x == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	if y == bu {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	if z == bx {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	if Q == bB {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		l = c
		n = bI
		goto c
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	l = c
	n = bK
	goto c
as:
	cA = m.G1
	cB = m.Env.Py_EnterRecursiveCall(m, cA+12782)
	a = m.M
	if cB != 0 {
		goto Q
	}
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, d, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be != 0 {
		g = be
		goto L
	}
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC != 0 {
		goto Q
	}
	cD = m.G1
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetString(m, cF, cD+51519)
	a = m.M
Q:
	g = 0
	goto L
at:
	cK = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	af = cK
	goto au
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		l = c
		n = N
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		l = c
		n = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = c
	n = N
	goto c
}
func Fn4371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b7, b, b8, W, X, aq, b9, ca, q, N, cb, cc, cd, O, ar int32
	var c, as, ce, Y, cf, A, at, P, cg, ch, ci, au, av, aw, cj, ck int32
	var cl, ax, i, ay, az, cm, cn, aA, B, aB, aC, co, cp, Z, aa, aD int32
	var aE, aF, aG, aH, C, v, aI, cq, cr, d, aJ, aK, aL, aM, aN, aO int32
	var aP, cs, ct, aQ, cu, ab, aR, aS, ac, cv, cw, cx, cy, aT, aU, aV int32
	var aW, cz, cA, cB, ad, aX, ae, aY, D, aZ, a0, h, a1, a2, cC, a3 int32
	var E, cD, cE, af, Q, a4, a5, a6, a7, a8, a9, ba, bb, cF, bc, cG int32
	var cH, cI, bd, be, e, bf, cJ, ag, cK, F, bg, bh, cL, cM, cN, bi int32
	var r, bj, bk, bl, G, cO, cP, f, R, cQ, cR, j, cS, ah, cT, bm int32
	var cU, cV, cW, cX, w, S, bn, cY, cZ, ai, aj, bo, bp, bq, br, H int32
	var bs, ak, bt, I, bu, bv, bw, bx, al, by, bz, bA, c0, c1, J, bB int32
	var bC, bD, am, c2, c3, bE, c4, c5, an, c6, c7, bF, c8, bG, c9, da int32
	var db, dc, g, bH, bI, dd, de, bJ, T, bK, df, dg, dh, di, U, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, s, t, u, bT, bU, k, bV, n, o int32
	var p, bW, bX, bY, bZ, b0, x, K, b1, ao, y, z, b2, b3, l, V int32
	var b4, b5, b6, L int32
	var dj int64
	_, _, _, _, _ = cd, ci, cy, cB, cI
	ap = 0
	b7 = m.G0
	b = b7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	b8 = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	if l3 == ap {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 67222
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 125320
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, P+124861, b+48)
	a = m.M
b:
	b6 = m.G1
	Fn4121(m, b6+67204, 1495, b6+3506)
	a = m.M
	L = 0
i:
	m.G0 = b + 128
	return L
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		L = l
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		L = l
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		L = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = l
	goto i
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		l = z
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		l = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = z
	goto c
e:
	b1 = m.G1
	Fn4121(m, b1+67204, K, b1+3506)
	a = m.M
	ao = 0
	if x == ao {
		l = ao
		goto c
	}
	y = x
	z = ao
	goto j
q:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	x = bZ
	K = b0
	goto e
d:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		x = o
		K = p
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		x = o
		K = p
		goto e
	}
	bY = n
	bZ = o
	b0 = p
	goto q
a:
	bV = m.G1
	Fn4121(m, bV+67204, k, bV+3506)
	a = m.M
	y = e
	z = 0
	goto j
f:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		x = t
		K = u
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		x = t
		K = u
		goto e
	}
	bY = s
	bZ = t
	b0 = u
	goto q
g:
	bf = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[36])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if F == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		r = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
	r = F
r:
	bj = Fn4342(m, e, r)
	a = m.M
	if 0 <= bj {
		goto U
	}
	n = r
	o = e
	p = 1497
	goto d
V:
	be = m.G1
	Fn4121(m, be+67204, 1496, be+3506)
	a = m.M
	l = 0
	goto c
h:
	bd = m.G1
	Fn4121(m, bd+67204, 1496, bd+3506)
	a = m.M
	l = 0
	goto c
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
W:
	az = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aA = 0
	B = m.Env.PyObject_VectorcallMethod(m, cn, b+112, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		af = aA
		Q = i
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = m.G12
	if co == cp {
		goto X
	}
	aH = b + 116
	C = i
	v = 0
	aI = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	d = Fn4130(m, C, aH, aI)
	a = m.M
	if v == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if d == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G13
	if aP == cs {
		goto Z
	}
	ct = m.G14
	if aP != ct {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ != 1 {
		ac = aQ
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR <= 1073741823 {
		ae = ab
		aY = aR
		goto x
	}
	D = ab
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = D
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 == 0 {
		a8 = d
		a9 = D
		goto z
	}
	e = D
	goto g
ab:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aw, ck)
	a = m.M
	if cl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn4134(m, Y)
	a = m.M
	if ax == 0 {
		goto h
	}
	i = ax
	goto l
ad:
	if q == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	as = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[31])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32])))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ce, Y, cf)
	a = m.M
	if A == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	i = A
	goto l
o:
	if l2 != 1 {
		goto S
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	c = O
	goto n
p:
	b9 = m.G1
	ca = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, W, b9+67222)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca < 0 {
		goto ad
	}
	if l2 != 0 {
		c = q
		goto n
	}
	if q != 0 {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 67222
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 125320
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, N+124861, b+80)
	a = m.M
	goto b
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	goto p
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cF = Fn4263(m)
	a = m.M
	if cF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 27635
	cG = m.G9
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, bc+53039, b+32)
	a = m.M
	goto h
z:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	e = a9
	goto g
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		e = E
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		e = E
		goto g
	}
	a8 = h
	a9 = E
	goto z
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if af == 0 {
		goto V
	}
	s = af
	t = 0
	u = 1496
	goto f
X:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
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
	aH = b + 112
	C = Z
	v = aa
	aI = 3
	goto Y
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	E = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		goto ag
	}
	cD = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cE = Fn4268(m, cD, 1)
	a = m.M
	if 0 <= cE {
		goto ah
	}
	af = h
	Q = E
	goto t
E:
	n = d
	o = 0
	p = 1496
	goto d
aa:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ak
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
	D = ae
	goto y
al:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		D = ad
		goto y
	}
	ae = ad
	aY = aX
	goto x
w:
	if ac < 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cv = m.G1
	cw = m.G9
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, cv+124945, b)
	a = m.M
	goto E
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == 1 {
		goto al
	}
	ac = aS
	goto w
am:
	aT = 0
	aU = 1496
	if ac < aT {
		n = d
		o = aT
		p = aU
		goto d
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 27635
	cz = m.G9
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, aW+53039, b+16)
	a = m.M
	n = d
	o = aV
	p = aU
	goto d
T:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto F
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bh, cM)
	a = m.M
	if cN != 0 {
		goto an
	}
	k = 1497
	goto a
F:
	bi = Fn4134(m, ag)
	a = m.M
	if bi != 0 {
		r = bi
		goto r
	}
	k = 1497
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
U:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bj == 0 {
		goto ao
	}
	G = 1498
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[37])))
	f = Fn4118(m, cP)
	a = m.M
	if f == 0 {
		k = G
		goto a
	}
	R = 1499
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[36])))
	j = Fn4118(m, cR)
	a = m.M
	if j == 0 {
		s = f
		t = e
		u = R
		goto f
	}
	cS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[38])))
	cT = m.G5
	if ah == cT {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	cV = m.G27
	if bm == cV {
		goto H
	}
	if cU&268435456 == 0 {
		goto H
	}
ap:
	cW = m.Env.PyNumber_Remainder(m, ah, j)
	a = m.M
	w = cW
aq:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ar
	}
	if 1073741823 < S {
		goto I
	}
	bn = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = m.G12
	if cY == cZ {
		goto as
	}
	H = f
	bs = b + 116
	ak = 0
	bt = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	I = Fn4130(m, H, bs, bt)
	a = m.M
	Fn4106(m, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if I == 0 {
		k = G
		goto a
	}
	al = 0
	Fn4169(m, I, al, al, al)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		k = G
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		k = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = G
	goto a
ar:
	if 1073741823 < S {
		s = f
		t = e
		u = R
		goto f
	}
	bS = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		s = f
		t = e
		u = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = f
	t = e
	u = R
	goto f
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c1, b+112, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bD = 1500
	if J == 0 {
		k = bD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	am = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c3
	bE = b + 112 | 4
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[41])))
	c5 = m.G27
	an = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c4 != an {
		goto av
	}
	bF = 24
aw:
	c8 = m.G27
	bG = *(*int32)(unsafe.Add(a, uint32(c8+bF)))
	if bG == 0 {
		goto M
	}
	c9 = m.G27
	da = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c9, bE, -2147483645, 0)
	a = m.M
	g = da
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if g == 0 {
		k = bD
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G14
	if dd != de {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ <= T {
		goto O
	}
	if T <= bJ>>1 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(df+T<<2))) = g
k:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		y = e
		z = bP
		goto j
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	y = e
	z = bR
	goto j
H:
	cX = m.Env.PyUnicode_Format(m, ah, j)
	a = m.M
	w = cX
	goto aq
as:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aB:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	H = ai
	bs = b + 112
	ak = aj
	bt = 2
	goto at
M:
	db = m.G27
	dc = m.Env.PyObject_VectorcallDict(m, db, bE, int32(-2147483645), int32(0))
	a = m.M
	g = dc
	goto ax
av:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if c6&8 == 0 {
		goto M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bF = c7
	goto aw
ay:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	U = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483646), int32(0))
	a = m.M
	if U != 0 {
		goto aC
	}
	n = g
	o = e
	p = 1500
	goto d
O:
	dg = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= dg {
		goto k
	}
	n = g
	o = e
	p = 1500
	goto d
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
}
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b7, b, b8, W, X, aq, b9, ca, q, N, cb, cc, cd, O, ar int32
	var c, as, ce, Y, cf, A, at, P, cg, ch, ci, au, av, aw, cj, ck int32
	var cl, ax, i, ay, az, cm, cn, aA, B, aB, aC, co, cp, Z, aa, aD int32
	var aE, aF, aG, aH, C, v, aI, cq, cr, d, aJ, aK, aL, aM, aN, aO int32
	var aP, cs, ct, aQ, cu, ab, aR, aS, ac, cv, cw, cx, cy, aT, aU, aV int32
	var aW, cz, cA, cB, ad, aX, ae, aY, D, aZ, a0, h, a1, a2, cC, a3 int32
	var E, cD, cE, af, Q, a4, a5, a6, a7, a8, a9, ba, bb, cF, bc, cG int32
	var cH, cI, bd, be, e, bf, cJ, ag, cK, F, bg, bh, cL, cM, cN, bi int32
	var r, bj, bk, bl, G, cO, cP, f, R, cQ, cR, j, cS, ah, cT, bm int32
	var cU, cV, cW, cX, w, S, bn, cY, cZ, ai, aj, bo, bp, bq, br, H int32
	var bs, ak, bt, I, bu, bv, bw, bx, al, by, bz, bA, c0, c1, J, bB int32
	var bC, bD, am, c2, c3, bE, c4, c5, an, c6, c7, bF, c8, bG, c9, da int32
	var db, dc, g, bH, bI, dd, de, bJ, T, bK, df, dg, dh, di, U, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, s, t, u, bT, bU, k, bV, n, o int32
	var p, bW, bX, bY, bZ, b0, x, K, b1, ao, y, z, b2, b3, l, V int32
	var b4, b5, b6, L int32
	var dj int64
	_, _, _, _, _ = cd, ci, cy, cB, cI
	ap = 0
	b7 = m.G0
	b = b7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	b8 = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	if l3 == ap {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 110751
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 125320
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, P+124861, b+48)
	a = m.M
b:
	b6 = m.G1
	Fn4121(m, b6+110733, 1503, b6+3506)
	a = m.M
	L = 0
i:
	m.G0 = b + 128
	return L
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		L = l
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		L = l
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		L = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = l
	goto i
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		l = z
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		l = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = z
	goto c
e:
	b1 = m.G1
	Fn4121(m, b1+110733, K, b1+3506)
	a = m.M
	ao = 0
	if x == ao {
		l = ao
		goto c
	}
	y = x
	z = ao
	goto j
q:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	x = bZ
	K = b0
	goto e
d:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		x = o
		K = p
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		x = o
		K = p
		goto e
	}
	bY = n
	bZ = o
	b0 = p
	goto q
a:
	bV = m.G1
	Fn4121(m, bV+110733, k, bV+3506)
	a = m.M
	y = e
	z = 0
	goto j
f:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		x = t
		K = u
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		x = t
		K = u
		goto e
	}
	bY = s
	bZ = t
	b0 = u
	goto q
g:
	bf = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[36])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if F == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		r = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
	r = F
r:
	bj = Fn4342(m, e, r)
	a = m.M
	if 0 <= bj {
		goto U
	}
	n = r
	o = e
	p = 1505
	goto d
V:
	be = m.G1
	Fn4121(m, be+110733, 1504, be+3506)
	a = m.M
	l = 0
	goto c
h:
	bd = m.G1
	Fn4121(m, bd+110733, 1504, bd+3506)
	a = m.M
	l = 0
	goto c
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
W:
	az = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aA = 0
	B = m.Env.PyObject_VectorcallMethod(m, cn, b+112, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		af = aA
		Q = i
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = m.G12
	if co == cp {
		goto X
	}
	aH = b + 116
	C = i
	v = 0
	aI = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	d = Fn4130(m, C, aH, aI)
	a = m.M
	if v == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if d == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G13
	if aP == cs {
		goto Z
	}
	ct = m.G14
	if aP != ct {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ != 1 {
		ac = aQ
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR <= 1073741823 {
		ae = ab
		aY = aR
		goto x
	}
	D = ab
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = D
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 == 0 {
		a8 = d
		a9 = D
		goto z
	}
	e = D
	goto g
ab:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aw, ck)
	a = m.M
	if cl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn4134(m, Y)
	a = m.M
	if ax == 0 {
		goto h
	}
	i = ax
	goto l
ad:
	if q == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	as = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[31])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32])))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ce, Y, cf)
	a = m.M
	if A == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	i = A
	goto l
o:
	if l2 != 1 {
		goto S
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	c = O
	goto n
p:
	b9 = m.G1
	ca = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, W, b9+110751)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca < 0 {
		goto ad
	}
	if l2 != 0 {
		c = q
		goto n
	}
	if q != 0 {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 110751
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 125320
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, N+124861, b+80)
	a = m.M
	goto b
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	goto p
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cF = Fn4263(m)
	a = m.M
	if cF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 27635
	cG = m.G9
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, bc+53039, b+32)
	a = m.M
	goto h
z:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	e = a9
	goto g
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		e = E
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		e = E
		goto g
	}
	a8 = h
	a9 = E
	goto z
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if af == 0 {
		goto V
	}
	s = af
	t = 0
	u = 1504
	goto f
X:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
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
	aH = b + 112
	C = Z
	v = aa
	aI = 3
	goto Y
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	E = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		goto ag
	}
	cD = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cE = Fn4268(m, cD, 1)
	a = m.M
	if 0 <= cE {
		goto ah
	}
	af = h
	Q = E
	goto t
E:
	n = d
	o = 0
	p = 1504
	goto d
aa:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ak
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
	D = ae
	goto y
al:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		D = ad
		goto y
	}
	ae = ad
	aY = aX
	goto x
w:
	if ac < 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cv = m.G1
	cw = m.G9
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, cv+124945, b)
	a = m.M
	goto E
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == 1 {
		goto al
	}
	ac = aS
	goto w
am:
	aT = 0
	aU = 1504
	if ac < aT {
		n = d
		o = aT
		p = aU
		goto d
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 27635
	cz = m.G9
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, aW+53039, b+16)
	a = m.M
	n = d
	o = aV
	p = aU
	goto d
T:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto F
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bh, cM)
	a = m.M
	if cN != 0 {
		goto an
	}
	k = 1505
	goto a
F:
	bi = Fn4134(m, ag)
	a = m.M
	if bi != 0 {
		r = bi
		goto r
	}
	k = 1505
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
U:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bj == 0 {
		goto ao
	}
	G = 1506
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[37])))
	f = Fn4118(m, cP)
	a = m.M
	if f == 0 {
		k = G
		goto a
	}
	R = 1507
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[36])))
	j = Fn4118(m, cR)
	a = m.M
	if j == 0 {
		s = f
		t = e
		u = R
		goto f
	}
	cS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[45])))
	cT = m.G5
	if ah == cT {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	cV = m.G27
	if bm == cV {
		goto H
	}
	if cU&268435456 == 0 {
		goto H
	}
ap:
	cW = m.Env.PyNumber_Remainder(m, ah, j)
	a = m.M
	w = cW
aq:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ar
	}
	if 1073741823 < S {
		goto I
	}
	bn = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = m.G12
	if cY == cZ {
		goto as
	}
	H = f
	bs = b + 116
	ak = 0
	bt = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	I = Fn4130(m, H, bs, bt)
	a = m.M
	Fn4106(m, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if I == 0 {
		k = G
		goto a
	}
	al = 0
	Fn4169(m, I, al, al, al)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		k = G
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		k = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = G
	goto a
ar:
	if 1073741823 < S {
		s = f
		t = e
		u = R
		goto f
	}
	bS = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		s = f
		t = e
		u = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = f
	t = e
	u = R
	goto f
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c1, b+112, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bD = 1508
	if J == 0 {
		k = bD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	am = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c3
	bE = b + 112 | 4
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[41])))
	c5 = m.G27
	an = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c4 != an {
		goto av
	}
	bF = 24
aw:
	c8 = m.G27
	bG = *(*int32)(unsafe.Add(a, uint32(c8+bF)))
	if bG == 0 {
		goto M
	}
	c9 = m.G27
	da = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c9, bE, -2147483645, 0)
	a = m.M
	g = da
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if g == 0 {
		k = bD
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G14
	if dd != de {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ <= T {
		goto O
	}
	if T <= bJ>>1 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(df+T<<2))) = g
k:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		y = e
		z = bP
		goto j
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	y = e
	z = bR
	goto j
H:
	cX = m.Env.PyUnicode_Format(m, ah, j)
	a = m.M
	w = cX
	goto aq
as:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aB:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	H = ai
	bs = b + 112
	ak = aj
	bt = 2
	goto at
M:
	db = m.G27
	dc = m.Env.PyObject_VectorcallDict(m, db, bE, int32(-2147483645), int32(0))
	a = m.M
	g = dc
	goto ax
av:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if c6&8 == 0 {
		goto M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bF = c7
	goto aw
ay:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	U = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483646), int32(0))
	a = m.M
	if U != 0 {
		goto aC
	}
	n = g
	o = e
	p = 1508
	goto d
O:
	dg = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= dg {
		goto k
	}
	n = g
	o = e
	p = 1508
	goto d
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	du = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 78443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 125320
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, N+124861, b)
	a = m.M
b:
	bQ = m.G1
	Fn4809(m, bQ+78412, 56, bQ+1970)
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
	z = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[48])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[47])))
	if aC == ci {
		goto T
	}
	ck = m.G35
	if aC != ck {
		goto U
	}
T:
	cl = Fn4851(m, c, aD)
	a = m.M
	h = cl
V:
	if h == 0 {
		d = U
		e = ax
		goto a
	}
	cn = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[49])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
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
	Fn4809(m, bM+78412, e, bM+1970)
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
	au = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	if at == bY {
		goto ae
	}
	b0 = m.G35
	if at != b0 {
		goto ac
	}
ae:
	b1 = Fn4851(m, c, au)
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
	bU = Fn4850(m, l3, l1+l2<<2, b+56, b+52, l2, S, bT+78443)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 78443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 125320
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, K+124861, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[47])))
	if aT == cF {
		goto am
	}
	cH = m.G35
	if aT != cH {
		goto an
	}
am:
	cI = Fn4851(m, c, aU)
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
	D = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[52])))
	if E == 0 {
		goto az
	}
	c0 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[53])))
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
	br = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[54])))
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
	bB = Fn4830(m, I, by, bz)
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
	ad = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[55])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[56])))
	if a7 == de {
		goto aL
	}
	dg = m.G35
	if a7 != dg {
		goto aM
	}
aL:
	dh = Fn4851(m, c, a8)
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
	bf = Fn4830(m, H, bd, be)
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
	a3 = Fn4811(m, ac)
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
	a6 = Fn4811(m, ad)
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
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, cO, b, cP, ay, az, a0, cQ, cR, x, aj, cS, cT, cU, ak, a1 int32
	var k, i, a2, al, cV, cW, cX, a3, a4, a5, a6, a7, cY, cZ, c0, a8 int32
	var a9, c1, c2, c3, aA, Q, c4, c5, c6, c7, d, am, R, ba, c, bb int32
	var c8, c9, bc, bd, be, an, da, bf, e, aB, ao, aC, y, g, db, dc int32
	var bg, dd, aD, bh, aE, bi, bj, aF, aG, bk, bl, de, df, dg, bm, bn int32
	var bo, bp, bq, dh, aH, di, S, br, bs, dj, dk, dl, bt, bu, l, dm int32
	var dn, aI, aJ, bv, bw, bx, by, bz, G, T, bA, aK, bB, bC, bD, bE int32
	var z, do, p, bF, bG, bH, bI, bJ, h, dp, dq, bK, bL, bM, dr, aL int32
	var ap, bN, bO, j, bP, bQ, bR, ds, aM, dt, U, bS, bT, du, dv, dw int32
	var bU, f, bV, dx, aN, dy, V, bW, bX, dz, dA, dB, bY, n, dC, dD int32
	var aO, aP, bZ, b0, b1, b2, W, b3, H, b4, X, b5, b6, b7, b8, dE int32
	var dF, aQ, aR, b9, ca, cb, cc, I, Y, cd, ce, A, cf, cg, ch, ci int32
	var cj, ck, cl, dG, aS, dH, aT, cm, cn, aq, aU, co, q, r, s, aV int32
	var aW, cp, cq, cr, aX, cs, ct, cu, cv, cw, ar, as, at, au, av, cx int32
	var B, J, K, L, N, O, P, cy, cz, Z, aa, ab, ac, ad, ae, cA int32
	var cB, af, C, aw, ag, D, cC, cD, cE, cF, cG, aY, t, u, v, cH int32
	var cI, E, F, cJ, cK, o, w, ax, cL, cM, cN, ah, ai int32
	var dI int64
	_, _ = cU, cX
	aZ = 0
	cO = m.G0
	b = cO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	cP = m.G1
	dI = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	if l3 == aZ {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto a
	}
	if ay == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 24423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 125320
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, al+124861, b)
	a = m.M
a:
	cN = m.G1
	Fn5020(m, cN+24392, 326, cN+1555)
	a = m.M
	ah = b
	ai = 0
e:
	m.G0 = ah + 64
	return ai
b:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if ax == 0 {
		ah = o
		ai = w
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cL {
		ah = o
		ai = w
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cM
	if cM != 0 {
		ah = o
		ai = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ah = o
	ai = w
	goto e
W:
	a5 = 0
	a6 = 327
	a7 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[58])))
	cZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[59])))
	c0 = m.Env.PyDict_SetItem(m, i, cY, cZ)
	a = m.M
	if c0 < a5 {
		cv = a5
		goto z
	}
	a8 = 0
	a9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[60])))
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[61])))
	c3 = m.Env.PyDict_SetItem(m, i, c1, c2)
	a = m.M
	if c3 < a8 {
		cv = a8
		goto z
	}
	aA = 0
	Q = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[62])))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[63])))
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[64])))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	d = Fn5018(m, Q+842416, aA, c4, aA, c5, c6, c7)
	a = m.M
	if d != 0 {
		goto X
	}
	am = 0
	B = i
	J = am
	K = aA
	L = a6
	N = am
	O = am
	P = am
f:
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if N == 0 {
		af = J
		C = K
		aw = L
		ag = O
		D = P
		goto j
	}
	Z = J
	aa = K
	ab = L
	ac = N
	ad = O
	ae = P
B:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		af = Z
		C = aa
		aw = ab
		ag = ad
		D = ae
		goto j
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		af = Z
		C = aa
		aw = ab
		ag = ad
		D = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	af = Z
	C = aa
	aw = ab
	ag = ad
	D = ae
j:
	if D == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	cG = m.G1
	Fn5020(m, cG+24392, aw, cG+1555)
	a = m.M
	aY = 0
	if ag == aY {
		E = af
		F = aY
		goto m
	}
	t = af
	u = aY
	v = ag
c:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		E = t
		F = u
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		E = t
		F = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = t
	F = u
m:
	if E == 0 {
		o = b
		w = F
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cJ {
		o = b
		w = F
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cK
	if cK != 0 {
		o = b
		w = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = b
	w = F
	goto b
Y:
	if x == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
n:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto W
	}
	a2 = m.G1
	Fn5020(m, a2+24392, 327, a2+1555)
	a = m.M
	o = b
	w = 0
	goto b
x:
	if l2 != 1 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	k = ak
	goto n
y:
	cQ = m.G1
	cR = Fn5123(m, l3, l1+l2<<2, b+56, b+52, l2, ay, cQ+24423)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cR < 0 {
		goto Y
	}
	if l2 != 0 {
		k = x
		goto n
	}
	if x != 0 {
		k = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 24423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 125320
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, aj+124861, b+32)
	a = m.M
	goto a
U:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	goto y
g:
	cx = 0
	B = ar
	J = as
	K = cx
	L = at
	N = au
	O = av
	P = cx
	goto f
z:
	cw = 0
	ar = i
	as = cw
	at = a6
	au = cw
	av = cv
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	if R == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ba = 0
	c = m.Env.PyList_New(m, ba)
	a = m.M
	if c != 0 {
		goto ab
	}
	cs = 350
	ct = 0
ac:
	cu = m.G1
	Fn5020(m, cu+24392, cs, cu+1555)
	a = m.M
	t = ct
	u = ba
	v = d
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = m.G14
	if bb == c8 {
		goto ad
	}
	c9 = m.G13
	if bb != c9 {
		goto ae
	}
ad:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		e = k
		aB = bc
		ao = bc
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
	be = 0
	e = k
	aB = be
	ao = be
C:
	aC = b + 60
	y = aB
	g = 0
af:
	if ao != 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if db != dc {
		goto ah
	}
	if bg <= y {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dd+y<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bh < 1073741824 {
		bj = bh
		aF = aD
		goto D
	}
	aG = aD
E:
	bO = y + 1
	j = aG
ai:
	if g == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bR = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[64])))
	aM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[66])))
	dt = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aM, dt)
	a = m.M
	if U == 0 {
		goto aj
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		f = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bS + 1
	f = U
F:
	bV = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[64])))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[67])))
	dy = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aN, dy)
	a = m.M
	if V == 0 {
		goto ak
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		n = V
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
	n = V
G:
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = m.G12
	if dC == dD {
		goto al
	}
	W = n
	b3 = -2147483647
	H = 0
	b4 = aC
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	X = Fn5014(m, W, b4, b3)
	a = m.M
	if H == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if X != 0 {
		goto an
	}
	q = f
	r = 0
	s = j
d:
	aV = 350
	aW = 0
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		B = e
		J = aW
		K = q
		L = aV
		N = c
		O = d
		P = r
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		B = e
		J = aW
		K = q
		L = aV
		N = c
		O = d
		P = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	B = e
	J = aW
	K = q
	L = aV
	N = c
	O = d
	P = r
	goto f
i:
	aX = 0
	Z = aX
	aa = aX
	ab = 350
	ac = c
	ad = d
	ae = aX
	goto B
I:
	ar = cr
	as = 0
	at = 350
	au = c
	av = d
	goto g
ae:
	an = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if an == 0 {
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(da)+112))
	if bf == 0 {
		cr = an
		goto I
	}
	e = an
	aB = -1
	ao = bf
	goto C
r:
	co = 0
	q = co
	r = co
	s = aU
	goto d
s:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dn = m.G12
	if dm == dn {
		goto ao
	}
	bz = -2147483647
	G = 0
	T = l
	bA = aC
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aK = Fn5014(m, T, bA, bz)
	a = m.M
	if G == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if aK == 0 {
		goto i
	}
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		cr = aK
		goto I
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(do))) = aK
	p = m.Env.PyNumber_Add(m, c, z)
	a = m.M
	if p != 0 {
		goto aq
	}
	bF = 0
	Z = bF
	aa = z
	ab = 350
	ac = c
	ad = d
	ae = bF
	goto B
ar:
	bu = 0
	if g == bu {
		goto as
	}
	aU = g
	goto r
h:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if g == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bq = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[64])))
	aH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[66])))
	di = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dh, aH, di)
	a = m.M
	if S == 0 {
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		l = S
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = br + 1
	l = S
	goto s
ag:
	bk = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		bO = y
		j = bk
		goto ai
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = Fn5044(m, bl, df)
	a = m.M
	if dg == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bj + 1
	aG = aF
	goto E
ah:
	if bg <= y {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+16+y<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		aG = aE
		goto E
	}
	bj = bi
	aF = aE
	goto D
at:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto au
	}
	dj = m.G22
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bs, dk)
	a = m.M
	if dl == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bt = Fn5023(m, aH)
	a = m.M
	if bt == 0 {
		goto i
	}
	l = bt
	goto s
as:
	ar = e
	as = bu
	at = 350
	au = c
	av = d
	goto g
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bv {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bv + 1
av:
	bw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bw + 1
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bz = 2
	G = aJ
	T = aI
	bA = b + 56
	goto ap
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	h = Fn5141(m, p)
	a = m.M
	if h == 0 {
		cs = 351
		ct = p
		goto ac
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dq = m.G13
	if dp != dq {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if bK <= 1073741823 {
		goto ay
	}
	t = p
	u = h
	v = d
	goto c
O:
	if 1073741823 < aL {
		t = p
		u = ap
		v = d
		goto c
	}
	bN = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		t = p
		u = ap
		v = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = p
	u = ap
	v = d
	goto c
ax:
	bM = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if bM != 0 {
		goto az
	}
	ar = h
	as = p
	at = 351
	au = 0
	av = d
	goto g
ay:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	aL = bL
	ap = h
	goto O
az:
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = dr
	ap = bM
	goto O
aj:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aA
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bT, dv)
	a = m.M
	if dw == 0 {
		aU = j
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bU = Fn5023(m, aM)
	a = m.M
	if bU == 0 {
		aU = j
		goto r
	}
	f = bU
	goto F
ak:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto P
	}
	dz = m.G22
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bX, dA)
	a = m.M
	if dB != 0 {
		goto aB
	}
	q = f
	r = 0
	s = j
	goto d
P:
	bY = Fn5023(m, aN)
	a = m.M
	if bY != 0 {
		n = bY
		goto G
	}
	q = f
	r = 0
	s = j
	goto d
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
al:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bZ + 1
aC:
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0 + 1
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	W = aO
	b3 = 2
	H = aP
	b4 = b + 56
	goto am
an:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G12
	if dE == dF {
		goto aE
	}
	I = 0
	Y = f
	cd = -2147483647
	ce = aC
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	A = Fn5014(m, Y, ce, cd)
	a = m.M
	if I == 0 {
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	cl = 0
	if A != 0 {
		goto aG
	}
	q = cl
	r = 0
	s = j
	goto d
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b9 + 1
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ca {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ca + 1
aI:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	I = aR
	Y = aQ
	cd = 2
	ce = b + 56
	goto aF
aG:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dG <= aS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dH+aS<<2))) = A
	aq = 0
w:
	if aq == 0 {
		y = bO
		g = j
		goto af
	}
	q = cl
	r = A
	s = j
	goto d
aJ:
	aT = m.Env.PyList_Append(m, c, A)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		aq = aT
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		aq = aT
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = aT
	goto w
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dz = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 61677
	cT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	a0 = v + 6745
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
	a2 = v + 27635
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, v+124861, b)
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
	Fn5020(m, a7+61646, 838, a7+1555)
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
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[64])))
	at = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[70])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	au = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[72])))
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
	de = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[64])))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[73])))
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
	f = Fn5014(m, C, bx, bw)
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
	Fn5020(m, cp+61646, J, cp+1555)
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
	cE = Fn5123(m, l3, l1+l2<<2, b+80, b+64, l2, ah, cD+61677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 61677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 125320
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, P+124861, b+32)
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
	a0 = v + 7219
	goto X
Y:
	a1 = 1
	goto Z
aa:
	a2 = v + 125320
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
	bc = Fn5023(m, at)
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
	bn = Fn5023(m, au)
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
	br = Fn5023(m, av)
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[60])))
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
	t = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[74])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[64])))
	aA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[76])))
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
	b0 = Fn5023(m, aA)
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
func Fn5392(m *base.Module) int32 {
	a := m.M
	var ag, b, D, d, r, ah, ai, aj, ak, al, E, t, am, an, ao, ap int32
	var F, u, aq, ar, as, at, G, v, au, av, aw, ax, H, w, ay, az int32
	var aA, aB, I, s, aC, aD, aE, aF, aG, J, g, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, K, j, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, L, n, a4, a5, a6, a7, a8, a9, ba, N, k, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, O, o, bk, bl, bm, bn, bo, bp int32
	var bq, P, p, br, A, bs, bt, bu, bv, bw, Q, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, R, b8, b9, ca, cb, cc, S, f, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, T, h, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, U, e, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, V int32
	var i, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, W int32
	var x, df, dg, dh, di, X, y, dj, dk, dl, dm, Y, q, dn, do, dp int32
	var dq, dr, ds, Z, l, dt, du, dv, dw, dx, dy, dz, aa, ab, ac, B int32
	var ad, C, ae, af, z int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW int64
	ag = m.G0
	b = ag - 352
	m.G0 = b
	D = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		z = D
		goto b
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	dA = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	E = Fn5411(m, b+168, b+176, aj, ak, al, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83]))) = E
	if E == 0 {
		goto a
	}
	t = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = am
	dB = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	an = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	F = Fn5411(m, b+160, b+176, an, ao, ap, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))) = F
	if F == 0 {
		goto a
	}
	u = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	dC = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	G = Fn5411(m, b+152, b+176, ar, as, at, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	dD = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	H = Fn5411(m, b+144, b+176, av, aw, ax, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94]))) = H
	if H == 0 {
		goto a
	}
	w = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ay
	dE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	I = Fn5411(m, b+136, b+176, az, aA, aB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98]))) = I
	if I == 0 {
		goto a
	}
	s = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	dF = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	J = Fn5411(m, b+128, b+176, aE, aF, aG, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aR
	dG = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	K = Fn5411(m, b+120, b+176, aS, aT, aU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119]))) = K
	if K == 0 {
		goto a
	}
	j = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	dH = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	L = Fn5411(m, b+112, b+176, a1, a2, a3, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128]))) = L
	if L == 0 {
		goto a
	}
	n = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a7
	dI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	N = Fn5411(m, b+104, b+176, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bg
	dJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	O = Fn5411(m, b+96, b+176, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bn
	dK = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	P = Fn5411(m, b+88, b+176, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149]))) = P
	if P == 0 {
		goto a
	}
	p = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = br
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bt
	dL = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	Q = Fn5411(m, b+80, b+176, bu, bv, bw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))) = Q
	if Q == 0 {
		goto a
	}
	c = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bR
	dM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dM
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b7
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	dN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	S = Fn5411(m, b+72, b+176, cc, cb, ca, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = S
	if S == 0 {
		goto a
	}
	f = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cp
	dO = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	T = Fn5411(m, b+64, b+176, cq, cr, cs, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cD
	dP = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	U = Fn5411(m, b+56, b+176, cE, cF, cG, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	V = Fn5411(m, b+48, b+176, cY, cZ, c0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = V
	if V == 0 {
		goto a
	}
	i = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = db
	dR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	W = Fn5411(m, b+40, b+176, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	dS = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	dh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	di = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	X = Fn5411(m, b+32, b+176, dg, dh, di, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[228]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	dT = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dT
	dk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	Y = Fn5411(m, b+24, b+176, dk, dl, dm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[232]))) = Y
	if Y == 0 {
		goto a
	}
	q = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dp
	dU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dU
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	Z = Fn5411(m, b+16, b+176, dq, dr, ds, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239]))) = Z
	if Z == 0 {
		goto a
	}
	l = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dt
	dV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dV
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dw
	dW = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	dz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	aa = Fn5411(m, b+8, b+176, dx, dy, dz, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		z = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	B = 0
	if ac == B {
		af = B
		goto c
	}
	z = B
b:
	m.G0 = b + 352
	return z
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		z = D
		goto b
	}
	C = -1
	ae = ad + C
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		z = C
		goto b
	}
	af = C
	goto c
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, d, b, bK, bL, am, bM, bN, bO, r, an, ao, bP, bQ, e, ap int32
	var aq, ar, bR, bS, as, at, au, H, bT, av, bU, I, J, K, V, aw int32
	var ax, ay, az, aA, aB, bV, bW, A, s, h, t, i, bX, bY, aC, bZ int32
	var W, aD, X, aE, Y, aF, Z, aG, aH, b0, b1, b2, u, aI, aJ, aK int32
	var aL, aM, aa, c, ab, g, aN, b3, b4, aO, aP, L, aQ, b5, aR, ac int32
	var aS, aT, B, b6, b7, b8, b9, aU, aV, ca, cb, cc, N, aW, ad, aX int32
	var aY, ae, aZ, C, D, a0, a1, f, a2, a3, cd, af, j, E, ce, cf int32
	var a4, a5, a6, a7, a8, F, G, O, a9, ba, P, bb, bc, cg, ch, ag int32
	var bd, ci, be, Q, bf, bg, R, ah, bh, cj, bi, ai, bj, ck, bk, S int32
	var bl, bm, bn, bo, bp, bq, br, cl, bs, bt, cm, cn, co, k, l, aj int32
	var ak, bu, bv, n, o, p, bw, bx, by, bz, v, w, x, y, z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, q, al, cp, bI, T, U int32
	_, _, _ = b9, cc, co
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bK {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		U = 0
	}
h:
	m.G0 = d + 48
	return U
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6899(m, l0)
	a = m.M
	U = T
	goto h
a:
	al = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == al {
		T = al
		goto d
	}
	bI = m.G1
	Fn7001(m)
	a = m.M
	Fn6885(m, bI+98198, q, bI+2570)
	a = m.M
	T = al
	goto d
i:
	if w == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		q = v
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		q = v
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		q = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = v
	goto a
q:
	v = bw
	w = bx
	x = by
	y = bz
	z = 0
	goto i
b:
	bw = n
	bx = o
	by = p
	bz = 0
	goto q
c:
	aj = 77
	ak = 0
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		n = aj
		o = l
		p = ak
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		n = aj
		o = l
		p = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = aj
	o = l
	p = ak
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G13
	if aN == b3 {
		goto J
	}
	b4 = m.G14
	if aN != b4 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		B = aO
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = b5
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aS <= 1073741823 {
		aY = L
		ae = ac
		aZ = aS
		goto t
	}
	C = L
	D = ac
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		F = C
		G = D
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a6 = c
		a7 = C
		a8 = D
		goto v
	}
	F = C
	G = D
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if P == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = m.G5
	if cg != ch {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		be = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = ci
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	U = be
	goto h
f:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		T = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	T = aM
	goto d
O:
	aG = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aG != 0 {
		aa = A
		c = aG
		ab = s
		g = h
		goto r
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		u = h
		goto f
	}
	b0 = m.G25
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn6911(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto P
	}
	n = 77
	o = h
	p = 0
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G14
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bX != bY {
		goto Q
	}
	if aC <= t {
		u = i
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bZ+t<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD < 1073741824 {
		Y = W
		aF = aD
		goto y
	}
	Z = W
z:
	aa = t + 1
	c = Z
	ab = 0
	g = i
	goto r
g:
	if s != 0 {
		goto O
	}
	t = A
	i = h
	goto x
A:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = bW
	s = bV
	h = aB
	goto g
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if l2 != 0 {
		aB = az
		goto A
	}
	n = 81
	o = az
	p = aA
	goto b
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if l2 != 0 {
		aB = ax
		goto A
	}
	n = 79
	o = ax
	p = ay
	goto b
G:
	bL = m.G5
	if l2 == bL {
		goto R
	}
	am = 75
	if l2 == 0 {
		q = am
		goto a
	}
	bM = m.G1
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+36591)
	a = m.M
	q = am
	goto a
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
S:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ao
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	e = m.Env.PyObject_VectorcallMethod(m, bQ, d+40, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if e == 0 {
		q = 77
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G14
	if ar == bR {
		goto T
	}
	bS = m.G13
	if ar != bS {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	t = 0
	i = e
	goto x
C:
	if 1073741823 < V {
		A = I
		s = J
		h = K
		goto g
	}
	aw = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		A = I
		s = J
		h = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = I
	s = J
	h = K
	goto g
U:
	H = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if H != 0 {
		goto W
	}
	k = e
	l = 0
	goto c
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	I = au
	J = au
	K = e
	V = at
	goto C
W:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av == 0 {
		k = e
		l = H
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	I = -1
	J = av
	K = H
	V = bU
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	Z = Y
	goto z
Q:
	if aC <= t {
		u = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+t<<2+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		Z = X
		goto z
	}
	Y = X
	aF = aE
	goto y
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = h
	goto f
D:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bq = 77
	br = 0
	cl = Fn7000(m)
	a = m.M
	if cl != 0 {
		bw = bq
		bx = g
		by = j
		bz = br
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bs = m.G1
	if j != 0 {
		goto X
	}
	bt = 27635
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bs + bt
	cm = m.G9
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bs+53039, d+32)
	a = m.M
	v = bq
	w = g
	x = j
	y = br
	z = 0
	goto i
v:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	F = a7
	G = a8
	goto e
K:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		k = c
		l = g
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	j = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j != 0 {
		goto Z
	}
	bn = 0
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	C = aY
	D = ae
	goto u
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		C = N
		D = ad
		goto u
	}
	aY = N
	ae = ad
	aZ = aX
	goto t
s:
	if B < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	b6 = m.G1
	b7 = m.G9
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+124945, d)
	a = m.M
	k = c
	l = g
	goto c
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	B = aT
	goto s
ac:
	if B < 0 {
		k = c
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	aU = m.G1
	if B != 0 {
		goto ad
	}
	aV = 27635
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU + aV
	ca = m.G9
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aU+53039, d+16)
	a = m.M
	k = c
	l = g
	goto c
ad:
	aV = 125320
	goto ae
Z:
	E = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		bn = 1
		goto D
	}
	ce = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = Fn6999(m, ce)
	a = m.M
	if !(0 <= cf) {
		v = 77
		w = g
		x = j
		y = E
		z = f
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		F = j
		G = E
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		F = j
		G = E
		goto e
	}
	a6 = f
	a7 = j
	a8 = E
	goto v
M:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R == 0 {
		n = 81
		o = g
		p = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		bi = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = cj
af:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bi
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		bk = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = ck
ag:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	U = R
	goto h
X:
	bt = 125320
	goto Y
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ai, bF, H, aj, T, ak, U, al, bG, bH, V, am, W, an int32
	var I, bI, bJ, bK, bL, bM, ao, X, Y, ap, bN, aq, ar, Z, r, s int32
	var bO, bP, bQ, bR, as, h, c, at, bS, bT, au, bU, bV, bW, e, bX int32
	var y, bY, bZ, aa, b0, b1, b2, av, j, b3, b4, b5, b6, b7, ab, aw int32
	var ax, b8, z, ay, az, aA, b9, ca, aB, cb, aC, cc, cd, d, ce, aD int32
	var cf, aE, cg, ch, k, ci, aF, cj, aG, ck, cl, g, aH, aI, aJ, cm int32
	var cn, aK, t, aL, ac, aM, aN, aO, co, ad, cp, aP, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, J, cB, aQ, cC, aR, cD, cE, f, cF int32
	var A, cG, cH, ae, cI, cJ, cK, aS, l, cL, cM, cN, cO, cP, af, aT int32
	var aU, cQ, B, aV, aW, aX, aY, cR, cS, aZ, cT, cU, cV, u, cW, cX int32
	var a0, a1, a2, a3, a4, a5, i, a6, cY, cZ, c0, a7, C, K, a8, c1 int32
	var c2, D, a9, ba, bb, c3, bc, c4, bd, c5, be, c6, bf, c7, bg, bh int32
	var bi, c8, n, o, bj, ag, bk, L, bl, bm, bn, N, E, v, ah, bo int32
	var bp, bq, br, w, x, bs, bt, q, bu, p, O, bv, bw, P, bx, by int32
	var F, Q, c9, da, db, R, bz, bA, S, bB, bC, bD, G int32
	var dc int64
	_, _ = bK, db
	bE = m.G0
	b = bE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	dc = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	if l3 == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto t
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto u
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 82298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 27635
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, I+124861, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	bD = m.G1
	Fn7104(m, bD+82097, 103, bD+3592)
	a = m.M
	G = 0
g:
	m.G0 = b + 96
	return G
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 82298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Q+124861, b+32)
	a = m.M
	goto e
Q:
	F = r + 2
	goto c
R:
	F = r + 3
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G16
	bT = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[250])))
	if at == bS {
		goto S
	}
	bU = m.G35
	if at != bU {
		goto T
	}
S:
	bV = Fn7157(m, c, au)
	a = m.M
	e = bV
U:
	if e != 0 {
		goto V
	}
	q = 115
b:
	bu = m.G1
	Fn7104(m, bu+82097, q, bu+3592)
	a = m.M
	p = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		G = p
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		G = p
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		G = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = p
	goto g
v:
	ao = (2 - l2) & 3
	if ao == 0 {
		Z = l2
		goto W
	}
	X = l2
	Y = b + 64 + l2<<2
	ap = ao
X:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bN == 0 {
		F = X
		goto c
	}
	aq = X + 1
	ar = ap + -1
	if ar != 0 {
		X = aq
		Y = Y + 4
		ap = ar
		goto X
	}
	Z = aq
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = Z
	s = b + 64 + Z<<2
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO == 0 {
		F = r
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bP != 0 {
		goto Z
	}
	F = r + 1
	goto c
N:
	bL = m.G1
	bM = Fn7149(m, l3, aj, b+80, b+64, l2, H, bL+82298)
	a = m.M
	if bM < 0 {
		goto e
	}
	goto v
t:
	if l2 != 2 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto h
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bG = m.G1
	bH = Fn7149(m, l3, aj, b+80, b+64, l2, H, bG+82298)
	a = m.M
	if bH < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto u
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bQ == 0 {
		goto Q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bR == 0 {
		goto R
	}
	as = r + 4
	if as != 2 {
		r = as
		s = s + 16
		goto Y
	}
	goto h
T:
	bW = m.Env.PyObject_GetItem(m, c, au)
	a = m.M
	e = bW
	goto U
V:
	bX = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[251])))
	bY = m.G5
	if y != bY {
		goto ae
	}
	bZ = m.G5
	if e != bZ {
		goto i
	}
	z = 1
j:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G35
	ca = m.G16
	aB = base.B2i32(aA == ca) | base.B2i32(aA == b9)
	if z == 0 {
		goto af
	}
	cb = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[252])))
	if aB == 0 {
		goto ag
	}
	cc = Fn7157(m, c, aC)
	a = m.M
	d = cc
ah:
	if d != 0 {
		goto ai
	}
	q = 116
	goto b
k:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		q = x
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		q = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	goto b
aj:
	b8 = m.Env.PyUnicode_Equal(m, e, y)
	a = m.M
	z = base.B2i32(b8 != 0)
	goto j
i:
	av = 115
	j = m.Env.PyObject_RichCompare(m, e, y, int32(2))
	a = m.M
	if j == 0 {
		w = e
		x = av
		goto k
	}
	b3 = m.G18
	if j == b3 {
		goto x
	}
	b4 = m.G17
	if j == b4 {
		goto x
	}
	b5 = m.G5
	if j != b5 {
		goto ak
	}
x:
	b6 = m.G18
	ab = base.B2i32(j == b6)
al:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if 0 <= ab {
		z = ab
		goto j
	}
	w = e
	x = av
	goto k
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G10
	if aa == b0 {
		goto i
	}
	b1 = m.G26
	if aa != b1 {
		goto am
	}
	if e != y {
		goto i
	}
	z = 1
	goto j
am:
	b2 = m.G27
	if aa != b2 {
		goto i
	}
	if e != y {
		goto aj
	}
	z = 1
	goto j
ak:
	b7 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = b7
	goto al
p:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if v == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	p = ah
	goto d
A:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	bn = m.G1
	Fn7104(m, bn+82097, bk, bn+3592)
	a = m.M
	N = 0
	if ag == N {
		p = N
		goto d
	}
	E = ag
	v = N
	ah = N
	goto p
a:
	bj = m.G1
	Fn7104(m, bj+82097, n, bj+3592)
	a = m.M
	E = d
	v = o
	ah = 0
	goto p
r:
	a6 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = Fn7158(m, b+80, c0+100, a7<<25>>31+int32(uint32(a7)>>2)&7)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if C == 0 {
		goto an
	}
	if 1073741823 < K {
		goto C
	}
	a8 = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	c1 = m.G66
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	D = Fn7103(m, c2, b+76, -2147483647)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bb = 119
	c3 = m.G5
	if D == 0 {
		n = bb
		o = c3
		goto a
	}
	Fn7159(m, D)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	c4 = m.G5
	if 1073741823 < bc {
		n = bb
		o = c4
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	c5 = m.G5
	be = 119
	if bd == 0 {
		bh = be
		bi = D
		goto E
	}
	n = be
	o = c5
	goto a
F:
	E = d
	v = t
	ah = t
	goto p
af:
	cC = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[250])))
	if aB == 0 {
		goto ao
	}
	cD = Fn7157(m, c, aR)
	a = m.M
	f = cD
ap:
	if f != 0 {
		goto aq
	}
	q = 124
	goto b
ag:
	cd = m.Env.PyObject_GetItem(m, c, aC)
	a = m.M
	d = cd
	goto ah
ai:
	ce = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[255])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aE == 0 {
		goto ar
	}
	cg = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, aD)
	a = m.M
	k = cg
as:
	if k != 0 {
		goto at
	}
	n = 117
	o = 0
	goto a
ar:
	ch = m.Env.PyObject_GetAttr(m, h, aD)
	a = m.M
	k = ch
	goto as
at:
	ci = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[256])))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aG == 0 {
		goto au
	}
	ck = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, k, aF)
	a = m.M
	g = ck
av:
	if g != 0 {
		goto aw
	}
	ag = d
	bk = 117
	L = k
	goto A
au:
	cl = m.Env.PyObject_GetAttr(m, k, aF)
	a = m.M
	g = cl
	goto av
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto G
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aK = 0
	t = m.Env.PyObject_VectorcallMethod(m, cn, b+80, int32(-2147483646), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto s
	}
	ac = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		aN = ac
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM
ay:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		n = 117
		o = aK
		goto a
	}
	co = m.G5
	if t != co {
		goto az
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G27
	if ad != cp {
		goto aA
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		i = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
	i = d
	goto r
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	goto F
aA:
	cq = m.G26
	if ad != cq {
		goto aB
	}
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = ct
H:
	cB = m.G5
	if J != 0 {
		i = J
		goto r
	}
	n = 120
	o = cB
	goto a
aB:
	cu = m.G10
	if ad == cu {
		cv = m.G10
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		J = cx
		goto H
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[258])))
	cA = m.Env.PyObject_Format(m, d, cz)
	a = m.M
	J = cA
	goto H
ao:
	cE = m.Env.PyObject_GetItem(m, c, aR)
	a = m.M
	f = cE
	goto ap
aq:
	cF = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[259])))
	cG = m.G5
	if A != cG {
		goto aC
	}
	cH = m.G5
	if f != cH {
		goto l
	}
	B = 1
m:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if B == 0 {
		goto aD
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aX + 1
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G16
	cS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[260])))
	if aY == cR {
		goto aF
	}
	cT = m.G35
	if aY != cT {
		goto aG
	}
aF:
	cU = Fn7157(m, c, aZ)
	a = m.M
	u = cU
aH:
	if u != 0 {
		goto aI
	}
	ag = 0
	bk = 125
	L = h
	goto A
aJ:
	cQ = m.Env.PyUnicode_Equal(m, f, A)
	a = m.M
	B = base.B2i32(cQ != 0)
	goto m
l:
	aS = 124
	l = m.Env.PyObject_RichCompare(m, f, A, int32(2))
	a = m.M
	if l == 0 {
		w = f
		x = aS
		goto k
	}
	cL = m.G18
	if l == cL {
		goto J
	}
	cM = m.G17
	if l == cM {
		goto J
	}
	cN = m.G5
	if l != cN {
		goto aK
	}
J:
	cO = m.G18
	af = base.B2i32(l == cO)
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto K
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if af < 0 {
		w = f
		x = aS
		goto k
	}
	B = af
	goto m
aC:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = m.G10
	if ae == cI {
		goto l
	}
	cJ = m.G26
	if ae != cJ {
		goto aM
	}
	if f != A {
		goto l
	}
	B = 1
	goto m
aM:
	cK = m.G27
	if ae != cK {
		goto l
	}
	if f != A {
		goto aJ
	}
	B = 1
	goto m
aK:
	cP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	af = cP
	goto aL
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		p = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
	p = c
	goto d
aG:
	cV = m.Env.PyObject_GetItem(m, c, aZ)
	a = m.M
	u = cV
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	a0 = m.Env.PyObject_VectorcallMethod(m, cX, b+80, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto L
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto M
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if a0 != 0 {
		p = a0
		goto d
	}
	q = 125
	goto b
E:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c8 = m.G5
	n = bh
	o = c8
	goto a
an:
	c6 = m.G5
	if !(K <= 1073741823) {
		n = 120
		o = c6
		goto a
	}
	bf = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	c7 = m.G5
	bg = 120
	if bf != 0 {
		n = bg
		o = c7
		goto a
	}
	bh = bg
	bi = i
	goto E
}
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, aO, cQ, X, aP, am, aQ, an, aR, ao, cR, cS, ap, aS, aq int32
	var aT, Y, cT, cU, cV, ar, cW, cX, aU, as, at, aV, cY, aW, aX, au int32
	var F, G, cZ, c0, c1, c2, aY, aZ, c3, c4, c5, av, c6, K, a0, a1 int32
	var c7, c8, c9, a2, i, a3, da, aw, db, L, a4, a5, dc, dd, de, a6 int32
	var n, df, dg, ax, ay, a7, a8, a9, ba, bb, v, bc, o, dh, w, bd int32
	var g, be, bf, bg, bh, bi, bj, bk, bl, bm, di, dj, bn, bo, bp, bq int32
	var Z, br, dk, bs, dl, aa, az, ab, ac, bt, ad, c, N, bu, x, e int32
	var f, dm, dn, bv, do, aA, bw, aB, bx, aC, by, aD, bz, bA, dp, dq int32
	var dr, bB, bC, bD, bE, bF, bG, bH, d, bI, ds, dt, bJ, bK, ae, bL int32
	var du, bM, aE, bN, bO, O, dv, dw, dx, dy, bP, bQ, dz, dA, dB, af int32
	var bR, aF, bS, bT, aG, bU, P, Q, bV, bW, h, bX, bY, dC, aH, p int32
	var R, dD, dE, bZ, b0, b1, b2, b3, j, k, b4, b5, b6, b7, dF, b8 int32
	var dG, b9, dH, ca, dI, dJ, y, cb, cc, cd, ce, cf, ag, cg, ch, ci int32
	var cj, ck, cl, dK, cm, cn, dL, dM, dN, q, z, A, B, co, cp, cq int32
	var aI, aJ, aK, cr, r, s, C, t, u, cs, ct, cu, cv, cw, cx, S int32
	var T, cy, cz, cA, cB, aL, aM, aN, H, I, J, cC, cD, D, l, E int32
	var cE, cF, ah, cG, cH, ai, cI, cJ, U, aj, dO, dP, dQ, ak, cK, cL int32
	var al, cM, cN, cO, V, W int32
	var dR int64
	_, _, _, _, _ = cV, dy, dB, dN, dQ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dR = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto e
	}
	if X == 0 {
		goto w
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto x
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 52343
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 27635
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Y+124861, b+48)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cO = m.G1
	Fn7353(m, cO+52317, 358, cO+2057)
	a = m.M
	V = 0
	W = b
g:
	m.G0 = W + 128
	return V
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 52343
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 27635
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+124861, b+80)
	a = m.M
	goto e
aa:
	U = F + 2
	goto b
ab:
	U = F + 3
	goto b
h:
	aZ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[264])))
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[265])))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c5, av, c6)
	a = m.M
	if K == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		i = K
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	i = K
y:
	a3 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[264])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[266])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, da, aw, db)
	a = m.M
	if L == 0 {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		n = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a4 + 1
	n = L
z:
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G12
	if df == dg {
		goto ae
	}
	bb = b + 112 | 4
	v = i
	bc = -2147483646
	o = 0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dh = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[267])))
	if w == 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
ah:
	g = m.Env.PyObject_Vectorcall(m, v, bb, bc, w)
	a = m.M
	if o == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if g == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = m.G14
	if bm == di {
		goto ai
	}
	dj = m.G13
	if bm != dj {
		goto aj
	}
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn <= 1073741823 {
		goto ak
	}
	ad = 0
	c = g
	N = 0
n:
	bu = 0
	x = ad
	e = bu
	f = bu
al:
	if N != 0 {
		goto am
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G14
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dm != dn {
		goto an
	}
	if bv <= x {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(do+x<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bw < 1073741824 {
		aC = aA
		by = bw
		goto D
	}
	aD = aA
E:
	bH = x + 1
	d = aD
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = m.G13
	if bI == ds {
		goto ap
	}
	dt = m.G14
	if bI != dt {
		goto aq
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ != 2 {
		O = bJ
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		bM = bK
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL + 1
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = du
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bN <= 1073741823 {
		bT = ae
		aG = aE
		bU = bN
		goto G
	}
	P = ae
	Q = aE
H:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		j = P
		k = Q
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = P
		b2 = d
		b3 = Q
		goto I
	}
	j = P
	k = Q
j:
	if e == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if j == k {
		x = bH
		e = j
		f = k
		goto al
	}
	dF = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < b8 {
		goto as
	}
	dG = m.G17
	*(*int32)(unsafe.Add(a, uint32(dG))) = b8 + 1
as:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = m.G17
	if 1073741823 < b9 {
		H = j
		I = dH
		J = k
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	dI = m.G17
	if ca != 0 {
		H = j
		I = dI
		J = k
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dJ = m.G17
	H = j
	I = dJ
	J = k
q:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		D = I
		l = b
		E = J
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		D = I
		l = b
		E = J
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	D = I
	l = b
	E = J
r:
	if E == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if ah == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if ai == 0 {
		V = D
		W = l
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		V = D
		W = l
		goto g
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		V = D
		W = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	V = D
	W = l
	goto g
J:
	aU = (2 - l2) & 3
	if aU == 0 {
		au = l2
		goto at
	}
	as = l2
	at = b + 104 + l2<<2
	aV = aU
au:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if cY == 0 {
		U = as
		goto b
	}
	aW = as + 1
	aX = aV + -1
	if aX != 0 {
		as = aW
		at = at + 4
		aV = aX
		goto au
	}
	au = aW
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	F = au
	G = b + 104 + au<<2
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if cZ == 0 {
		U = F
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c0 != 0 {
		goto aw
	}
	U = F + 1
	goto b
X:
	ar = 0
	cW = m.G1
	cX = Fn7404(m, l3, aP, b+112, ar, b+104, l2, X, cW+52343, ar)
	a = m.M
	if cX < ar {
		goto e
	}
	goto J
w:
	if l2 != 2 {
		goto Z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto h
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = 0
	cR = m.G1
	cS = Fn7404(m, l3, aP, b+112, ao, b+104, l2, X, cR+52343, ao)
	a = m.M
	if cS < ao {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
Y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	goto x
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c1 == 0 {
		goto aa
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c2 == 0 {
		goto ab
	}
	aY = F + 4
	if aY != 2 {
		F = aY
		G = G + 16
		goto av
	}
	goto h
K:
	if aL == 0 {
		D = aM
		l = b
		E = aN
		goto r
	}
	H = aL
	I = aM
	J = aN
	goto q
L:
	cB = m.G1
	Fn7353(m, cB+52317, 367, cB+2057)
	a = m.M
	aL = cz
	aM = 0
	aN = cA
	goto K
m:
	cy = 0
	cz = cy
	cA = cy
	goto L
ac:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aB
	}
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, a1, c8)
	a = m.M
	if c9 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a2 = Fn7355(m, av)
	a = m.M
	if a2 == 0 {
		goto m
	}
	i = a2
	goto y
c:
	cz = S
	cA = T
	goto L
d:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if s == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if r == 0 {
		S = t
		T = u
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		S = t
		T = u
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		S = t
		T = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	S = t
	T = u
	goto c
v:
	cr = 0
	r = cr
	s = cr
	C = aI
	t = aJ
	u = aK
	goto d
N:
	cq = 0
	aI = i
	aJ = cq
	aK = cq
	goto v
ad:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aC
	}
	dc = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a6 = Fn7355(m, aw)
	a = m.M
	if a6 == 0 {
		goto N
	}
	n = a6
	goto z
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto O
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bb = b + 112
	v = ax
	bc = 3
	o = ay
	goto af
a:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if z == 0 {
		S = A
		T = B
		goto c
	}
	aI = z
	aJ = A
	aK = B
	goto v
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cl = 0
	dK = Fn7431(m)
	a = m.M
	if dK != 0 {
		r = p
		s = cl
		C = c
		t = e
		u = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	cm = m.G1
	if p != 0 {
		goto aF
	}
	cn = 27635
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm + cn
	dL = m.G9
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, cm+53039, b+32)
	a = m.M
	r = p
	s = cl
	C = c
	t = e
	u = f
	goto d
S:
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	r = cc
	s = ce
	C = cf
	t = cb
	u = cd
	goto d
ag:
	y = 0
	if o == y {
		r = y
		s = n
		C = v
		t = y
		u = y
		goto d
	}
	cb = y
	cc = y
	cd = y
	ce = n
	cf = v
	ag = o
	goto S
U:
	if 1073741823 < az {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	bt = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = aa
	c = ab
	N = ac
	goto n
aj:
	bq = 0
	Z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if Z != 0 {
		goto aH
	}
	br = 0
	q = g
	z = br
	A = bq
	B = br
	goto a
ak:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = 0
	aa = bp
	az = bo
	ab = g
	ac = bp
	goto U
aH:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if bs == 0 {
		q = g
		z = Z
		A = bq
		B = 0
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = -1
	az = dl
	ab = Z
	ac = bs
	goto U
i:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto V
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	bD = m.G18
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		bG = bD
		goto aI
	}
	bF = m.G18
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	bG = bF
aI:
	aL = e
	aM = bG
	aN = f
	goto K
am:
	bz = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bz != 0 {
		bH = x
		d = bz
		goto ao
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto i
	}
	dp = m.G25
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = Fn7424(m, bA, dq)
	a = m.M
	if dr == 0 {
		aI = c
		aJ = e
		aK = f
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(aC))) = by + 1
	aD = aC
	goto E
an:
	if bv <= x {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bx {
		aD = aB
		goto E
	}
	aC = aB
	by = bx
	goto D
I:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b1
	k = b3
	goto j
aq:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	p = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto aJ
	}
	ci = 0
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU + 1
	P = bT
	Q = aG
	goto H
aK:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bR + 1
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bS {
		P = af
		Q = aF
		goto H
	}
	bT = af
	aG = aF
	bU = bS
	goto G
F:
	if O < 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dv = m.G1
	dw = m.G9
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+124945, b)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO == 2 {
		goto aK
	}
	O = bO
	goto F
aM:
	if O < 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bP = m.G1
	if O == 1 {
		goto aN
	}
	bQ = 27635
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP + bQ
	dz = m.G9
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bP+53039, b+16)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
aN:
	bQ = 125320
	goto aO
aJ:
	R = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		ci = 1
		goto Q
	}
	dD = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dE = Fn7434(m, dD)
	a = m.M
	if !(0 <= dE) {
		cb = e
		cc = p
		cd = f
		ce = R
		cf = c
		ag = h
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		j = p
		k = R
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		j = p
		k = R
		goto j
	}
	b1 = p
	b2 = h
	b3 = R
	goto I
aF:
	cn = 125320
	goto aG
}
func Fn8369(m *base.Module, l0 int32) int32 {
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
func Fn8395(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, N, O, ch, P, Q, c, R, S, ci, T, U, d, V, W, cj int32
	var X, Y, e, Z, aa, ck, ab, ac, f, ad, ae, cl, af, ag, g, ah int32
	var ai, cm, aj, ak, h, al, am, cn, an, ao, i, ap, aq, co, ar, as int32
	var j, at, au, cp, av, aw, k, ax, ay, cq, az, aA, l, aB, aC, cr int32
	var aD, aE, n, aF, aG, cs, aH, aI, o, aJ, aK, ct, aL, aM, p, aN int32
	var aO, cu, aP, aQ, q, aR, aS, cv, aT, aU, r, aV, aW, cw, aX, aY int32
	var s, aZ, a0, cx, a1, a2, t, a3, a4, cy, a5, a6, u, a7, a8, cz int32
	var a9, ba, v, bb, bc, cA, bd, be, w, bf, bg, cB, bh, bi, x, bj int32
	var bk, cC, bl, bm, y, bn, bo, cD, bp, bq, z, br, bs, cE, bt, bu int32
	var A, bv, bw, cF, bx, by, B, bz, bA, cG, bB, bC, C, bD, bE, cH int32
	var bF, bG, D, bH, bI, cI, bJ, bK, E, bL, bM, cJ, bN, bO, F, bP int32
	var bQ, cK, bR, bS, G, bT, bU, cL, bV, bW, H, bX, bY, cM, bZ, b0 int32
	var I, b1, b2, cN, b3, b4, J, b5, b6, cO, b7, b8, K, b9, ca, cP int32
	var cb, cc, L, cd, ce, cQ, cf, cg int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		ch = m.G5
		*(*int32)(unsafe.Add(a, uint32(ch))) = O + 1
	}
	if b == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		ci = m.G5
		*(*int32)(unsafe.Add(a, uint32(ci))) = S + 1
	}
	if c == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		cj = m.G5
		*(*int32)(unsafe.Add(a, uint32(cj))) = W + 1
	}
	if d == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		ck = m.G5
		*(*int32)(unsafe.Add(a, uint32(ck))) = aa + 1
	}
	if e == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		cl = m.G5
		*(*int32)(unsafe.Add(a, uint32(cl))) = ae + 1
	}
	if f == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = ai + 1
	}
	if g == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = am + 1
	}
	if h == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = aq + 1
	}
	if i == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = au + 1
	}
	if j == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = ay + 1
	}
	if k == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = aC + 1
	}
	if l == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
	}
	if n == 0 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aH {
		} else {
			aI = aH + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aI
			if aI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = aK + 1
	}
	if o == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aM
			if aM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = aO + 1
	}
	if p == 0 {
	} else {
		aP = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aP {
		} else {
			aQ = aP + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aQ
			if aQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = aS + 1
	}
	if q == 0 {
	} else {
		aT = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aT {
		} else {
			aU = aT + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aU
			if aU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = aW + 1
	}
	if r == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aX {
		} else {
			aY = aX + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aY
			if aY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = a0 + 1
	}
	if s == 0 {
	} else {
		a1 = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < a1 {
		} else {
			a2 = a1 + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = a2
			if a2 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = a4 + 1
	}
	if t == 0 {
	} else {
		a5 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a5 {
		} else {
			a6 = a5 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a6
			if a6 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
	} else {
		cz = m.G5
		*(*int32)(unsafe.Add(a, uint32(cz))) = a8 + 1
	}
	if u == 0 {
	} else {
		a9 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a9 {
		} else {
			ba = a9 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = ba
			if ba != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
	} else {
		cA = m.G5
		*(*int32)(unsafe.Add(a, uint32(cA))) = bc + 1
	}
	if v == 0 {
	} else {
		bd = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < bd {
		} else {
			be = bd + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = be
			if be != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
	} else {
		cB = m.G5
		*(*int32)(unsafe.Add(a, uint32(cB))) = bg + 1
	}
	if w == 0 {
	} else {
		bh = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < bh {
		} else {
			bi = bh + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bi
			if bi != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
	} else {
		cC = m.G5
		*(*int32)(unsafe.Add(a, uint32(cC))) = bk + 1
	}
	if x == 0 {
	} else {
		bl = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bl {
		} else {
			bm = bl + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bm
			if bm != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
	} else {
		cD = m.G5
		*(*int32)(unsafe.Add(a, uint32(cD))) = bo + 1
	}
	if y == 0 {
	} else {
		bp = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bp {
		} else {
			bq = bp + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bq
			if bq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
	} else {
		cE = m.G5
		*(*int32)(unsafe.Add(a, uint32(cE))) = bs + 1
	}
	if z == 0 {
	} else {
		bt = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bt {
		} else {
			bu = bt + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bu
			if bu != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
	} else {
		cF = m.G5
		*(*int32)(unsafe.Add(a, uint32(cF))) = bw + 1
	}
	if A == 0 {
	} else {
		bx = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bx {
		} else {
			by = bx + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = by
			if by != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
	} else {
		cG = m.G5
		*(*int32)(unsafe.Add(a, uint32(cG))) = bA + 1
	}
	if B == 0 {
	} else {
		bB = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < bB {
		} else {
			bC = bB + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bC
			if bC != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
	} else {
		cH = m.G5
		*(*int32)(unsafe.Add(a, uint32(cH))) = bE + 1
	}
	if C == 0 {
	} else {
		bF = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bF {
		} else {
			bG = bF + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bG
			if bG != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
	} else {
		cI = m.G5
		*(*int32)(unsafe.Add(a, uint32(cI))) = bI + 1
	}
	if D == 0 {
	} else {
		bJ = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bJ {
		} else {
			bK = bJ + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bK
			if bK != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
	} else {
		cJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(cJ))) = bM + 1
	}
	if E == 0 {
	} else {
		bN = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bN {
		} else {
			bO = bN + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bO
			if bO != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
	} else {
		cK = m.G5
		*(*int32)(unsafe.Add(a, uint32(cK))) = bQ + 1
	}
	if F == 0 {
	} else {
		bR = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bR {
		} else {
			bS = bR + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bS
			if bS != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
	} else {
		cL = m.G5
		*(*int32)(unsafe.Add(a, uint32(cL))) = bU + 1
	}
	if G == 0 {
	} else {
		bV = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bV {
		} else {
			bW = bV + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bW
			if bW != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
	} else {
		cM = m.G5
		*(*int32)(unsafe.Add(a, uint32(cM))) = bY + 1
	}
	if H == 0 {
	} else {
		bZ = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < bZ {
		} else {
			b0 = bZ + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = b0
			if b0 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
	} else {
		cN = m.G5
		*(*int32)(unsafe.Add(a, uint32(cN))) = b2 + 1
	}
	if I == 0 {
	} else {
		b3 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b3 {
		} else {
			b4 = b3 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b4
			if b4 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
	} else {
		cO = m.G5
		*(*int32)(unsafe.Add(a, uint32(cO))) = b6 + 1
	}
	if J == 0 {
	} else {
		b7 = *(*int32)(unsafe.Add(a, uint32(J)))
		if 1073741823 < b7 {
		} else {
			b8 = b7 + -1
			*(*int32)(unsafe.Add(a, uint32(J))) = b8
			if b8 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, J)
				a = m.M
			}
		}
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
	} else {
		cP = m.G5
		*(*int32)(unsafe.Add(a, uint32(cP))) = ca + 1
	}
	if K == 0 {
	} else {
		cb = *(*int32)(unsafe.Add(a, uint32(K)))
		if 1073741823 < cb {
		} else {
			cc = cb + -1
			*(*int32)(unsafe.Add(a, uint32(K))) = cc
			if cc != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, K)
				a = m.M
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
	} else {
		cQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(cQ))) = ce + 1
	}
	if L == 0 {
	} else {
		cf = *(*int32)(unsafe.Add(a, uint32(L)))
		if 1073741823 < cf {
		} else {
			cg = cf + -1
			*(*int32)(unsafe.Add(a, uint32(L))) = cg
			if cg != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, L)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b9, b, av, I, ad, ae, aw, af, ax, ag, ay, ca, cb, az, J int32
	var aA, ah, aB, K, aC, ai, cc, L, cd, ce, cf, N, aD, aE, O, aF int32
	var aG, P, aH, aj, ak, al, aI, Q, aJ, am, R, aK, f, e, an, cg int32
	var aL, ch, ci, r, cj, aM, aN, aO, ck, cl, cm, S, aP, aQ, T, aR int32
	var aS, aT, ao, ap, aU, aV, aW, aX, aY, s, aZ, v, k, a0, a1, a2 int32
	var a3, aq, a4, cn, ar, co, w, a5, a6, cp, cq, cr, a7, g, cs, a8 int32
	var ct, a9, cu, cv, j, U, ba, cw, cx, as, at, bb, bc, bd, be, x int32
	var bf, t, bg, h, bh, bi, bj, bk, u, cy, cz, cA, cB, bl, bm, au int32
	var bn, bo, bp, bq, br, bs, cC, cD, cE, V, bt, bu, c, bv, cF, cG int32
	var bw, d, bx, by, cH, bz, cI, bA, cJ, cK, i, cL, bB, cM, bC, cN int32
	var cO, bD, cP, cQ, cR, cS, bE, l, bF, bG, cT, cU, cV, cW, bH, bI int32
	var cX, cY, cZ, c0, bJ, bK, bL, c1, c2, W, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, y, z, A, B, bU, bV, X, Y, Z, n, o, p, q, bW int32
	var C, D, E, F, bX, bY, bZ, b0, b1, b2, aa, b3, b4, ab, b5, b6 int32
	var ac, b7, b8, G int32
	var c3, c4 int64
	_, _, _, _ = cf, cj, cm, cE
	H = 0
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	av = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == H {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 72843
	cj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	aM = r + 6745
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 1 {
		goto W
	}
	aN = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if l2 < 1 {
		goto Y
	}
	aO = r + 27635
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, r+124861, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	aT = m.G1
	Fn8765(m, aT+72788, 561, aT+3787)
	a = m.M
	G = 0
d:
	m.G0 = b + 112
	return G
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	k = Fn8758(m, v, aZ, aY)
	a = m.M
	if s == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if k != 0 {
		goto aa
	}
	aq = 0
	n = aq
	o = aq
	p = 566
	q = aq
a:
	bW = m.G1
	Fn8765(m, bW+72788, p, bW+3787)
	a = m.M
	C = 0
	D = n
	E = o
	F = q
ab:
	if E == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac == 0 {
		G = C
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		G = C
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		G = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = C
	goto d
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aY = 3
	s = ap
	aZ = b + 80
	v = ao
	goto x
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
af:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G12
	if ch == ci {
		goto ac
	}
	aY = -2147483646
	s = 0
	aZ = b + 84
	v = e
	goto x
t:
	switch l2 + -1 {
	case 0:
		aj = 0
		ak = H
		goto A
	case 1:
		aG = H
		goto B
	case 2:
		goto ag
	default:
		goto T
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
u:
	ca = m.G1
	cb = Fn8903(m, l3, l1+l2<<2, b+80, b+96, l2, ad, ca+72843)
	a = m.M
	if cb < 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az != 0 {
		ah = az
		goto ah
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	ah = J
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB != 0 {
		ai = aB
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	ai = K
aj:
	if l2 != 0 {
		f = ah
		e = ai
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cc != 0 {
		f = ah
		e = ai
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 72843
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 125320
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+124861, b+48)
	a = m.M
	goto g
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	goto u
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto v
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	goto w
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if aj != 0 {
		am = aj
		goto ap
	}
	Q = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	am = Q
ap:
	if ak != 0 {
		f = am
		e = ak
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	f = am
	e = R
	goto e
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	aj = P
	ak = aG
	goto A
ag:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	aG = O
	goto B
U:
	aM = r + 7219
	goto V
W:
	aN = 1
	goto X
Y:
	aO = r + 125320
	goto Z
aa:
	a4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[270])))
	ar = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[271])))
	co = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ar, co)
	a = m.M
	if w == 0 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		g = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
	g = w
C:
	cs = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[272])))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a9 == 0 {
		goto av
	}
	cu = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	j = cu
aw:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto ax
	}
	if 1073741823 < U {
		goto D
	}
	ba = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = m.G12
	if cw == cx {
		goto ay
	}
	x = j
	bf = b + 84
	t = 0
	bg = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	h = Fn8758(m, x, bf, bg)
	a = m.M
	if t == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	u = 0
	if h != 0 {
		goto aA
	}
	Y = u
	Z = 567
q:
	n = Y
	o = k
	p = Z
	q = 0
	goto a
f:
	Y = 0
	Z = X
	goto q
F:
	X = 567
	goto f
au:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aB
	}
	cp = m.G22
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, a6, cq)
	a = m.M
	if cr == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a7 = Fn8768(m, ar)
	a = m.M
	if a7 == 0 {
		goto F
	}
	g = a7
	goto C
av:
	cv = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	j = cv
	goto aw
r:
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	if bU <= 1073741823 {
		goto aC
	}
	n = u
	o = y
	p = z
	q = B
	goto a
G:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if bo != 0 {
		goto aD
	}
	c = k
s:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bw = 0
	d = m.Env.PyObject_VectorcallMethod(m, cG, b+80, int32(-2147483646), bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if d != 0 {
		goto aF
	}
	n = 0
	o = c
	p = 569
	q = bw
	goto a
ax:
	au = 567
	if 1073741823 < U {
		X = au
		goto f
	}
	bn = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		X = au
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = au
	goto f
ay:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bb + 1
aG:
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bc {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bc + 1
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	x = as
	bf = b + 80
	t = at
	bg = 2
	goto az
aA:
	cy = m.G18
	if h == cy {
		goto K
	}
	cz = m.G17
	if h == cz {
		goto K
	}
	cA = m.G5
	if h != cA {
		goto aI
	}
K:
	cB = m.G18
	bo = base.B2i32(h == cB)
	goto G
aI:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bl <= bm {
		bo = bm
		goto G
	}
	y = k
	z = 567
	A = h
	B = bl
	goto r
aD:
	br = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if br == 0 {
		bs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + 22559
		cC = m.G11
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, bs+62705, b+32)
		a = m.M
		Y = u
		Z = 568
		goto q
	}
	V = Fn8950(m, br, an, k)
	a = m.M
	if V == 0 {
		Y = u
		Z = 568
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		c = V
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		c = V
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = V
	goto s
aF:
	cH = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[274])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bA == 0 {
		goto aJ
	}
	cJ = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	i = cJ
aK:
	if i != 0 {
		goto aL
	}
	bS = 0
	bT = 570
aM:
	n = bS
	o = c
	p = bT
	q = d
	goto a
aJ:
	cK = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	i = cK
	goto aK
aL:
	cL = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[275])))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bC == 0 {
		goto aN
	}
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+12782)
	a = m.M
	if cO != 0 {
		goto L
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, i, bB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		l = bD
		goto M
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto L
	}
	cQ = m.G1
	cR = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+51519)
	a = m.M
L:
	y = c
	z = 570
	A = i
	B = d
	goto r
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto N
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	cT = m.G18
	if l == cT {
		goto O
	}
	cU = m.G17
	if l == cU {
		goto O
	}
	cV = m.G5
	if l != cV {
		goto aO
	}
O:
	cW = m.G18
	bI = base.B2i32(l == cW)
aP:
	if bI == 0 {
		goto b
	}
	cX = m.G18
	if c == cX {
		goto P
	}
	cY = m.G17
	if c == cY {
		goto P
	}
	cZ = m.G5
	if c != cZ {
		goto aQ
	}
P:
	c0 = m.G18
	bK = base.B2i32(c == c0)
aR:
	if bK == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	W = m.Env.PyObject_VectorcallMethod(m, c2, b+80, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if W != 0 {
		goto aT
	}
	bR = 572
aU:
	bS = l
	bT = bR
	goto aM
aN:
	bE = m.Env.PyObject_Call(m, i, bB, int32(0))
	a = m.M
	if bE != 0 {
		l = bE
		goto M
	}
	y = c
	z = 570
	A = i
	B = d
	goto r
R:
	bR = 571
	goto aU
aO:
	bH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bH < 0 {
		goto R
	}
	bI = bH
	goto aP
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aV:
	C = d
	D = l
	E = c
	F = d
	goto ab
aQ:
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bJ < 0 {
		goto R
	}
	bK = bJ
	goto aR
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto b
aC:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bV
	if bV != 0 {
		n = u
		o = y
		p = z
		q = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = u
	o = y
	p = z
	q = B
	goto a
}
func Fn9415(m *base.Module, l0 int32) int32 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[277])))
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
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[277]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[278]))) = E
	O = 0
	if E != 0 {
		goto B
	}
	b = O
	c = 1
a:
	dC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[277])))
	if bO == 0 {
		goto C
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[278])))
	if b^1|base.B2i32(dE == 0) != 0 {
		N = bO
		goto D
	}
	ah = m.G1
	Fn9424(m, ah+44510, c, ah+2880)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[277])))
	if bP == 0 {
		goto c
	}
	N = bP
D:
	dF = m.G1
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[277]))) = 0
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[277])))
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
	m.Env.PyErr_SetString(m, bX, bV+121985)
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
	ao = m.Env.PyImport_AddModuleRef(m, an+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[279]))) = ao
	if ao == 0 {
		b = O
		c = 1
		goto a
	}
	ap = m.G1
	aq = m.Env.PyImport_AddModuleRef(m, ap+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[280]))) = aq
	if aq == 0 {
		b = O
		c = 1
		goto a
	}
	ar = 0
	P = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[277])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279])))
	b0 = m.Env.PyObject_SetAttrString(m, bY, P+95811, bZ)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 44515
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R + 54375
	at = d + 48
	b2 = m.Env.PyOS_snprintf(m, at, int32(200), R+72655, d+as)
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
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[281]))) = aw
	if aw == 0 {
		b = av
		c = 1
		goto a
	}
	ax = 0
	ay = m.G1
	az = m.Env.PyBytes_FromStringAndSize(m, ay+125320, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[282]))) = az
	if az == 0 {
		b = ax
		c = 1
		goto a
	}
	T = 0
	aA = m.G1
	aB = m.Env.PyUnicode_FromStringAndSize(m, aA+125320, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[283]))) = aB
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
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+658944+F))))
	aD = b5 & 63
	aE = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aC+659168+V, aD, aE)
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
	aI = m.Env.PyBytes_FromStringAndSize(m, aH+659168+aF, int32(207))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[284]))) = aI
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+1042500+Y)))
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
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[285]))) = aK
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
	aN = Fn9416(m, 0, aM+907760, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[286]))) = aN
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[286])))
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
	*(*int32)(unsafe.Add(a, uint32(b7+1042500+F+76))) = H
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[287])))
	if ci == 0 {
		goto P
	}
	Z = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[277])))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[288])))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[289])))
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
	co = m.Env.PyDict_GetItemString(m, aa, cn+44515)
	a = m.M
	if co != 0 {
		goto Q
	}
	aR = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[277])))
	cq = m.Env.PyDict_SetItemString(m, aa, aR+44515, cp)
	a = m.M
	if cq < 0 {
		goto d
	}
Q:
	q = m.G1
	aS = m.G16
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290]))) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291]))) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292]))) = q + 1042788
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293]))) = q + 1042736
	cr = Fn9417(m)
	a = m.M
	if cr < 0 {
		goto d
	}
	cs = Fn9418(m)
	a = m.M
	if cs < 0 {
		goto d
	}
	l = 1
	ct = Fn9419(m)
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
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[294])))
	J = 0
	r = Fn9420(m, cv, J, J, J, J)
	a = m.M
	if r == 0 {
		b = l
		c = 3
		goto a
	}
	aT = 0
	aU = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[278])))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[294])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[295])))
	s = Fn9420(m, cA, A, A, A, A)
	a = m.M
	if s == 0 {
		b = l
		c = 4
		goto a
	}
	aX = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[278])))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[295])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cE
	ab = 0
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[297])))
	n = Fn9420(m, cF, d+48, 1, ab, ab)
	a = m.M
	if n == 0 {
		b = 1
		c = 5
		goto a
	}
	a1 = 5
	cG = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[296])))
	t = Fn9421(m, n, a2)
	a = m.M
	if t == 0 {
		e = n
		f = a1
		g = ab
		goto b
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[278])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cK
	ac = 0
	cL = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[299])))
	o = Fn9420(m, cL, d+48, 1, ac, ac)
	a = m.M
	if o == 0 {
		b = 1
		c = 6
		goto a
	}
	a8 = 6
	cM = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[298])))
	u = Fn9421(m, o, a9)
	a = m.M
	if u == 0 {
		e = o
		f = a8
		g = ac
		goto b
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[278])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cR
	ae = 0
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[302])))
	h = Fn9420(m, cS, d+48, 2, ae, ae)
	a = m.M
	if h == 0 {
		b = 1
		c = 7
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[301])))
	K = 7
	bg = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[300])))
	v = Fn9421(m, h, bg)
	a = m.M
	if v == 0 {
		e = h
		f = K
		g = ae
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[278])))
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
	w = Fn9421(m, h, bf)
	a = m.M
	if w == 0 {
		e = h
		f = K
		g = 0
		goto b
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[278])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[300])))
	i = Fn9422(m, c0)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[304])))
	bs = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[305])))
	p = Fn9420(m, c6, d+48, bs, c7, bs)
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
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[278])))
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[306])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[307])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[303])))
	x = Fn9421(m, p, bu)
	a = m.M
	if x == 0 {
		e = p
		f = bt
		g = 0
		goto b
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[278])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[278])))
	dh = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[308])))
	di = m.G5
	dj = m.Env.PyDict_SetItem(m, dg, dh, di)
	a = m.M
	if !(0 <= dj) {
		b = 1
		c = 16
		goto a
	}
	bA = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[278])))
	dl = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[309])))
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
	do = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[310])))
	dp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[311])))
	dq = m.Env.PyDict_SetItem(m, j, do, dp)
	a = m.M
	if !(0 <= dq) {
		e = j
		f = bB
		g = 0
		goto b
	}
	L = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[312])))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[313])))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[278])))
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[314])))
	k = Fn9423(m, dr, ds, dt, du)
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
	dw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[278])))
	dx = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[312])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[278])))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[315])))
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
	m.Env.PyErr_SetString(m, dJ, dH+44510)
	a = m.M
	goto c
E:
	bS = 0
	goto F
}
func Fn10422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, ao, cd, J, ap, U, aq, V, ar, ce, cf, W, as, X, at int32
	var K, cg, ch, ci, cj, ck, au, Y, Z, av, cl, aw, ax, aa, r, s int32
	var cm, cn, co, cp, ay, c, az, f, cq, aA, aB, cr, ab, cs, y, aC int32
	var aD, ct, cu, cv, aE, cw, aF, cx, ac, cy, z, aG, aH, cz, cA, cB int32
	var aI, cC, ad, cD, A, aJ, aK, cE, cF, cG, aL, l, aM, aN, aO, cH int32
	var aP, cI, aQ, cJ, cK, k, cL, aR, cM, aS, cN, cO, aT, aU, aV, cP int32
	var aW, cQ, aX, cR, cS, B, aY, L, cT, cU, h, cV, cW, N, n, aZ int32
	var a0, a1, a2, a3, cX, a4, ae, a5, cY, a6, o, C, a7, a8, a9, ba int32
	var D, bb, bc, bd, be, af, bf, bg, bh, bi, bj, bk, O, bl, bm, bn int32
	var i, cZ, c0, ag, ah, bo, bp, bq, br, bs, E, t, bt, p, bu, bv int32
	var bw, bx, c1, by, c2, bz, c3, c4, bA, bB, bC, j, c5, c6, ai, aj int32
	var bD, bE, bF, bG, bH, F, u, bI, q, bJ, bK, bL, bM, c7, bN, c8 int32
	var bO, c9, da, bP, v, w, bQ, bR, bS, bT, ak, al, g, db, bU, dc int32
	var bV, dd, de, bW, bX, bY, bZ, am, an, d, e, b0, x, G, b1, b2 int32
	var P, b3, b4, Q, b5, b6, H, R, df, dg, dh, S, b7, b8, T, b9 int32
	var ca, cb, I int32
	var di int64
	_, _ = ci, dh
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	di = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto o
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto p
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, K+124861, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	cb = m.G1
	Fn10282(m, cb+90482, 66, cb+2765)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27635
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, R+124861, b+32)
	a = m.M
	goto d
N:
	H = r + 2
	goto c
O:
	H = r + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
P:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	if aA&100663296 == 0 {
		goto Q
	}
	aB = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[318])))
	ab = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[319])))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ab, cs)
	a = m.M
	if y == 0 {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		j = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aC + 1
	j = y
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c6 = m.G12
	if c5 == c6 {
		goto S
	}
	bH = b + 60
	F = j
	u = 0
	bI = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	q = Fn10275(m, F, bH, bI)
	a = m.M
	if u == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if q != 0 {
		goto U
	}
	d = c
	e = 70
a:
	b0 = m.G1
	Fn10282(m, b0+90482, e, b0+2765)
	a = m.M
	x = 0
	G = d
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		I = x
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		I = x
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		I = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = x
	goto f
u:
	au = (2 - l2) & 3
	if au == 0 {
		aa = l2
		goto V
	}
	Y = l2
	Z = b + 72 + l2<<2
	av = au
W:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cl == 0 {
		H = Y
		goto c
	}
	aw = Y + 1
	ax = av + -1
	if ax != 0 {
		Y = aw
		Z = Z + 4
		av = ax
		goto W
	}
	aa = aw
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = aa
	s = b + 72 + aa<<2
X:
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if cm == 0 {
		H = r
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cn != 0 {
		goto Y
	}
	H = r + 1
	goto c
K:
	cj = m.G1
	ck = Fn10416(m, l3, ap, b+56, b+72, l2, J, cj+94045)
	a = m.M
	if ck < 0 {
		goto d
	}
	goto u
o:
	if l2 != 2 {
		goto M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto g
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	ce = m.G1
	cf = Fn10416(m, l3, ap, b+56, b+72, l2, J, ce+94045)
	a = m.M
	if cf < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto p
Y:
	co = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if co == 0 {
		goto N
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cp == 0 {
		goto O
	}
	ay = r + 4
	if ay != 2 {
		r = ay
		s = s + 16
		goto X
	}
	goto g
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	d = c
	e = an
	goto a
b:
	db = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[320])))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bV == 0 {
		goto ad
	}
	dd = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, f, bU, g)
	a = m.M
	bW = dd
ae:
	if 0 <= bW {
		goto af
	}
	d = g
	e = 80
	goto a
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	g = al
	goto b
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		g = c
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		g = c
		goto b
	}
	ak = q
	al = c
	goto m
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		d = c
		e = w
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR == 0 {
		am = v
		an = w
		goto l
	}
	d = c
	e = w
	goto a
Q:
	cw = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[318])))
	if aA&268435456 == 0 {
		goto ah
	}
	cx = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[321])))
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aF, ac, cy)
	a = m.M
	if z == 0 {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		i = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aG + 1
	i = z
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = m.G12
	if cZ == c0 {
		goto aj
	}
	bs = b + 60
	E = i
	t = 0
	bt = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	p = Fn10275(m, E, bs, bt)
	a = m.M
	if t == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if p != 0 {
		goto al
	}
	d = c
	e = 72
	goto a
R:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto x
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aD, cu)
	a = m.M
	if cv != 0 {
		goto am
	}
	d = c
	e = 70
	goto a
x:
	aE = Fn10285(m, ab)
	a = m.M
	if aE != 0 {
		j = aE
		goto q
	}
	d = c
	e = 70
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ah:
	cC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[322])))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aF, ad, cD)
	a = m.M
	if A == 0 {
		goto an
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		l = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ + 1
	l = A
y:
	aM = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	if aM != -1 {
		goto ao
	}
	v = l
	w = 73
	goto h
ai:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	cz = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aH, cA)
	a = m.M
	if cB != 0 {
		goto ap
	}
	d = c
	e = 72
	goto a
z:
	aI = Fn10285(m, ac)
	a = m.M
	if aI != 0 {
		i = aI
		goto v
	}
	d = c
	e = 72
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
an:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto A
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aK, cF)
	a = m.M
	if cG != 0 {
		goto aq
	}
	d = c
	e = 73
	goto a
A:
	aL = Fn10285(m, ad)
	a = m.M
	if aL != 0 {
		l = aL
		goto y
	}
	d = c
	e = 73
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if aM == 0 {
		goto ar
	}
	cH = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[323])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aQ == 0 {
		goto as
	}
	cJ = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	k = cJ
at:
	if k != 0 {
		goto au
	}
	d = c
	e = 74
	goto a
C:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		d = c
		e = L
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	bn = 77
	if bm != 0 {
		d = c
		e = bn
		goto a
	}
	am = O
	an = bn
	goto l
av:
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
	O = N
	goto C
aw:
	bi = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		g = B
		goto b
	}
	ak = c
	al = B
	goto m
ar:
	L = 77
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[324])))
	h = Fn10268(m, cU)
	a = m.M
	if h == 0 {
		d = c
		e = L
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = m.G12
	if cV != cW {
		goto ax
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	a3 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[326])))
	if a4 == 0 {
		goto av
	}
	o = a4
	C = N
	a7 = n
	a8 = b + 56
	a9 = 1
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + 1
aB:
	D = m.Env.PyObject_Vectorcall(m, C, a8, a9, o)
	a = m.M
	Fn10248(m, a7)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if D == 0 {
		d = c
		e = L
		goto a
	}
	af = 0
	Fn10320(m, D, af, af, af)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		d = c
		e = L
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	bh = 77
	if bg == 0 {
		am = D
		an = bh
		goto l
	}
	d = c
	e = bh
	goto a
as:
	cK = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	k = cK
	goto at
au:
	cL = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[323])))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aS == 0 {
		goto aC
	}
	cN = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, f, aR, k)
	a = m.M
	aT = cN
aD:
	if 0 <= aT {
		goto aE
	}
	v = k
	w = 74
	goto h
aC:
	cO = m.Env.PyObject_SetAttr(m, f, aR, k)
	a = m.M
	aT = cO
	goto aD
aE:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	cP = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[320])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aX == 0 {
		goto aF
	}
	cR = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	B = cR
aG:
	if B != 0 {
		goto aH
	}
	d = c
	e = 75
	goto a
aF:
	cS = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	B = cS
	goto aG
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY <= 1073741823 {
		goto aw
	}
	g = B
	goto b
ax:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	a5 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[326])))
	if a6 == ae {
		O = h
		goto C
	}
	o = a6
	C = h
	a7 = ae
	a8 = b + 60
	a9 = -2147483648
	goto aA
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bo + 1
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bs = b + 56
	E = ag
	t = ah
	bt = 2
	goto ak
al:
	c1 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[323])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c2)+76))
	if bz == 0 {
		goto aK
	}
	c3 = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, f, by, p)
	a = m.M
	bA = c3
aL:
	if 0 <= bA {
		goto aM
	}
	v = p
	w = 72
	goto h
aK:
	c4 = m.Env.PyObject_SetAttr(m, f, by, p)
	a = m.M
	bA = c4
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		g = c
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC == 0 {
		ak = p
		al = c
		goto m
	}
	g = c
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bE + 1
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bH = b + 56
	F = ai
	u = aj
	bI = 2
	goto T
U:
	c7 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[323])))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bO == 0 {
		goto aP
	}
	c9 = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, f, bN, q)
	a = m.M
	bP = c9
aQ:
	if 0 <= bP {
		goto ag
	}
	v = q
	w = 70
	goto h
aP:
	da = m.Env.PyObject_SetAttr(m, f, bN, q)
	a = m.M
	bP = da
	goto aQ
ad:
	de = m.Env.PyObject_SetAttr(m, f, bU, g)
	a = m.M
	bW = de
	goto ae
af:
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		x = bX
		G = g
		goto s
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	x = bZ
	G = g
	goto s
}
