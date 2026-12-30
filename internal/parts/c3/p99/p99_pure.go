//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p98"
	"unsafe"
)

func Fn2824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, ct, b, h, ah, ai, ay, aj, az, ak, cu, cv, g, cw, aA, cx int32
	var aB, o, aC, cy, aD, cz, aE, p, aF, cA, aG, cB, aH, q, aI, cC int32
	var aJ, cD, aK, r, aL, cE, aM, cF, aN, s, aO, cG, aP, cH, aQ, t int32
	var aR, cI, aS, cJ, aT, u, aU, cK, aV, cL, aW, v, aX, cM, aY, cN int32
	var w, aZ, a0, i, a1, cO, al, cP, a2, cQ, a3, a4, cR, a5, cS, a6 int32
	var x, y, a7, cT, a8, cU, a9, z, ba, cV, bb, cW, bc, A, bd, cX int32
	var be, cY, bf, B, bg, cZ, bh, c0, bi, C, bj, c1, bk, c2, bl, D int32
	var bm, c3, bn, c4, bo, E, bp, c5, bq, c6, j, c7, br, bs, c8, c9 int32
	var da, bt, bu, F, bv, bw, G, bx, by, H, bz, bA, I, bB, bC, J int32
	var bD, bE, K, bF, bG, L, bH, bI, N, bJ, bK, bL, O, P, Q, R int32
	var S, T, U, V, bM, am, an, ao, ap, aq, ar, as, at, au, bN, db int32
	var av, dc, k, bO, bP, dd, de, df, bQ, d, dg, dh, aw, ax, bR, bS int32
	var bT, bU, c, e, bV, bW, bX, di, f, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, l, W, cb, cc, X, cd, ce, Y, cf, cg int32
	var Z, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co, ad, cp, cq, ae int32
	var cr, cs, n int32
	var af, dj, dk, dl, dm, dn int64
	_, _ = c7, da
	ag = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	h = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	if l3 == ag {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah <= -1 {
		goto b
	}
	if ah == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 70270
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 5130
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+104287, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bL = m.G1
	Fn2648(m, bL+70244, 2187, bL+2613)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
m:
	bN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, db, av, dc)
	a = m.M
	if k == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		d = k
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	d = k
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G21
	if dg == dh {
		goto O
	}
	c = 0
	e = d
	bV = b + 80 | 4
	bW = -2147483648
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	f = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	if f == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
R:
	bZ = m.Env.PyObject_Vectorcall(m, e, bV, bW, f)
	a = m.M
	if c == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto C
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bZ == 0 {
		goto a
	}
	l = bZ
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Z == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		n = l
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		n = l
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = l
	goto c
d:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	am = O
	an = P
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	at = V
	au = bM
	goto m
T:
	if g == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
x:
	switch l2 {
	case 0:
		goto U
	case 1:
		a0 = ag
		goto D
	case 2:
		goto V
	default:
		goto I
	}
y:
	ak = 0
	cu = m.G1
	cv = Fn2754(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+70270, ak)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cv < ak {
		goto T
	}
	if g != 0 {
		o = g
		goto W
	}
	cw = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aA {
		goto X
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	o = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		p = aC
		goto Y
	}
	cy = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aD {
		goto Z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	p = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aF != 0 {
		q = aF
		goto aa
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto ab
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
ab:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	q = aH
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI != 0 {
		r = aI
		goto ac
	}
	cC = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aJ {
		goto ad
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aJ + 1
ad:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	r = aK
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != 0 {
		s = aL
		goto ae
	}
	cE = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aM {
		goto af
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aM + 1
af:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	s = aN
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		t = aO
		goto ag
	}
	cG = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto ah
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
ah:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	t = aQ
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		u = aR
		goto ai
	}
	cI = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aS {
		goto aj
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aS + 1
aj:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	u = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU != 0 {
		v = aU
		goto ak
	}
	cK = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aV {
		goto al
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV + 1
al:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	v = aW
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		am = q
		an = o
		ao = p
		ap = r
		aq = s
		ar = t
		as = u
		at = v
		au = aX
		goto m
	}
	cM = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aY {
		O = q
		P = o
		Q = p
		R = r
		S = s
		T = t
		U = u
		V = v
		goto d
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aY + 1
	O = q
	P = o
	Q = p
	R = r
	S = s
	T = t
	U = u
	V = v
	goto d
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	goto y
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	goto z
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a7 != 0 {
		z = a7
		goto ao
	}
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a8 + 1
ap:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	z = a9
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba != 0 {
		A = ba
		goto aq
	}
	cV = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bb {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bb + 1
ar:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	A = bc
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != 0 {
		B = bd
		goto as
	}
	cX = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < be {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = be + 1
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	B = bf
as:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg != 0 {
		C = bg
		goto au
	}
	cZ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bh {
		goto av
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = bh + 1
av:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	C = bi
au:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bj != 0 {
		D = bj
		goto aw
	}
	c1 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bk {
		goto ax
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bk + 1
ax:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	D = bl
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		E = bm
		goto ay
	}
	c3 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bn {
		goto az
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bn + 1
az:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	E = bo
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		am = z
		an = x
		ao = y
		ap = A
		aq = B
		ar = C
		as = D
		at = E
		au = bp
		goto m
	}
	c5 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bq {
		O = z
		P = x
		Q = y
		R = A
		S = B
		T = C
		U = D
		V = E
		goto d
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bq + 1
	O = z
	P = x
	Q = y
	R = A
	S = B
	T = C
	U = D
	V = E
	goto d
F:
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aA
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aA:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	x = a4
	y = a6
	goto E
U:
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aB
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aB:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = a3
	goto F
D:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		al = a0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = cO
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if al == 0 {
		a4 = i
		goto F
	}
	x = i
	y = al
	goto E
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	a0 = w
	goto D
J:
	br = j + 5883
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2648(m, ca+70244, 2223, ca+2613)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2664(m, av)
	a = m.M
	if bQ == 0 {
		goto a
	}
	d = bQ
	goto A
O:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	c = ax
	e = aw
	bV = b + 80
	bW = 1
	goto P
Q:
	if c == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, ct, b, h, ah, ai, ay, aj, az, ak, cu, cv, g, cw, aA, cx int32
	var aB, o, aC, cy, aD, cz, aE, p, aF, cA, aG, cB, aH, q, aI, cC int32
	var aJ, cD, aK, r, aL, cE, aM, cF, aN, s, aO, cG, aP, cH, aQ, t int32
	var aR, cI, aS, cJ, aT, u, aU, cK, aV, cL, aW, v, aX, cM, aY, cN int32
	var w, aZ, a0, i, a1, cO, al, cP, a2, cQ, a3, a4, cR, a5, cS, a6 int32
	var x, y, a7, cT, a8, cU, a9, z, ba, cV, bb, cW, bc, A, bd, cX int32
	var be, cY, bf, B, bg, cZ, bh, c0, bi, C, bj, c1, bk, c2, bl, D int32
	var bm, c3, bn, c4, bo, E, bp, c5, bq, c6, j, c7, br, bs, c8, c9 int32
	var da, bt, bu, F, bv, bw, G, bx, by, H, bz, bA, I, bB, bC, J int32
	var bD, bE, K, bF, bG, L, bH, bI, N, bJ, bK, bL, O, P, Q, R int32
	var S, T, U, V, bM, am, an, ao, ap, aq, ar, as, at, au, bN, db int32
	var av, dc, k, bO, bP, dd, de, df, bQ, d, dg, dh, aw, ax, bR, bS int32
	var bT, bU, c, e, bV, bW, bX, di, f, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, l, W, cb, cc, X, cd, ce, Y, cf, cg int32
	var Z, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co, ad, cp, cq, ae int32
	var cr, cs, n int32
	var af, dj, dk, dl, dm, dn int64
	_, _ = c7, da
	ag = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	h = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	if l3 == ag {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah <= -1 {
		goto b
	}
	if ah == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 70091
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 5130
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+104287, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bL = m.G1
	Fn2648(m, bL+70065, 2250, bL+2613)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
m:
	bN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, db, av, dc)
	a = m.M
	if k == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		d = k
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	d = k
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G21
	if dg == dh {
		goto O
	}
	c = 0
	e = d
	bV = b + 80 | 4
	bW = -2147483648
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	f = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	if f == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
R:
	bZ = m.Env.PyObject_Vectorcall(m, e, bV, bW, f)
	a = m.M
	if c == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto C
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bZ == 0 {
		goto a
	}
	l = bZ
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Z == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		n = l
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		n = l
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = l
	goto c
d:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	am = O
	an = P
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	at = V
	au = bM
	goto m
T:
	if g == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
x:
	switch l2 {
	case 0:
		goto U
	case 1:
		a0 = ag
		goto D
	case 2:
		goto V
	default:
		goto I
	}
y:
	ak = 0
	cu = m.G1
	cv = Fn2754(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+70091, ak)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cv < ak {
		goto T
	}
	if g != 0 {
		o = g
		goto W
	}
	cw = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aA {
		goto X
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	o = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		p = aC
		goto Y
	}
	cy = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aD {
		goto Z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	p = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aF != 0 {
		q = aF
		goto aa
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto ab
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
ab:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	q = aH
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI != 0 {
		r = aI
		goto ac
	}
	cC = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aJ {
		goto ad
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aJ + 1
ad:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	r = aK
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != 0 {
		s = aL
		goto ae
	}
	cE = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aM {
		goto af
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aM + 1
af:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	s = aN
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		t = aO
		goto ag
	}
	cG = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto ah
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
ah:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	t = aQ
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		u = aR
		goto ai
	}
	cI = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aS {
		goto aj
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aS + 1
aj:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	u = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU != 0 {
		v = aU
		goto ak
	}
	cK = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aV {
		goto al
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV + 1
al:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	v = aW
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		am = q
		an = o
		ao = p
		ap = r
		aq = s
		ar = t
		as = u
		at = v
		au = aX
		goto m
	}
	cM = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aY {
		O = q
		P = o
		Q = p
		R = r
		S = s
		T = t
		U = u
		V = v
		goto d
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aY + 1
	O = q
	P = o
	Q = p
	R = r
	S = s
	T = t
	U = u
	V = v
	goto d
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	goto y
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	goto z
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a7 != 0 {
		z = a7
		goto ao
	}
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a8 + 1
ap:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	z = a9
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba != 0 {
		A = ba
		goto aq
	}
	cV = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bb {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bb + 1
ar:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	A = bc
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != 0 {
		B = bd
		goto as
	}
	cX = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < be {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = be + 1
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	B = bf
as:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg != 0 {
		C = bg
		goto au
	}
	cZ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bh {
		goto av
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = bh + 1
av:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	C = bi
au:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bj != 0 {
		D = bj
		goto aw
	}
	c1 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bk {
		goto ax
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bk + 1
ax:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	D = bl
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		E = bm
		goto ay
	}
	c3 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bn {
		goto az
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bn + 1
az:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	E = bo
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		am = z
		an = x
		ao = y
		ap = A
		aq = B
		ar = C
		as = D
		at = E
		au = bp
		goto m
	}
	c5 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bq {
		O = z
		P = x
		Q = y
		R = A
		S = B
		T = C
		U = D
		V = E
		goto d
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bq + 1
	O = z
	P = x
	Q = y
	R = A
	S = B
	T = C
	U = D
	V = E
	goto d
F:
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aA
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aA:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	x = a4
	y = a6
	goto E
U:
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aB
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aB:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = a3
	goto F
D:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		al = a0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = cO
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if al == 0 {
		a4 = i
		goto F
	}
	x = i
	y = al
	goto E
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	a0 = w
	goto D
J:
	br = j + 5883
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2648(m, ca+70065, 2291, ca+2613)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2664(m, av)
	a = m.M
	if bQ == 0 {
		goto a
	}
	d = bQ
	goto A
O:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	c = ax
	e = aw
	bV = b + 80
	bW = 1
	goto P
Q:
	if c == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, ct, b, h, ah, ai, ay, aj, az, ak, cu, cv, g, cw, aA, cx int32
	var aB, o, aC, cy, aD, cz, aE, p, aF, cA, aG, cB, aH, q, aI, cC int32
	var aJ, cD, aK, r, aL, cE, aM, cF, aN, s, aO, cG, aP, cH, aQ, t int32
	var aR, cI, aS, cJ, aT, u, aU, cK, aV, cL, aW, v, aX, cM, aY, cN int32
	var w, aZ, a0, i, a1, cO, al, cP, a2, cQ, a3, a4, cR, a5, cS, a6 int32
	var x, y, a7, cT, a8, cU, a9, z, ba, cV, bb, cW, bc, A, bd, cX int32
	var be, cY, bf, B, bg, cZ, bh, c0, bi, C, bj, c1, bk, c2, bl, D int32
	var bm, c3, bn, c4, bo, E, bp, c5, bq, c6, j, c7, br, bs, c8, c9 int32
	var da, bt, bu, F, bv, bw, G, bx, by, H, bz, bA, I, bB, bC, J int32
	var bD, bE, K, bF, bG, L, bH, bI, N, bJ, bK, bL, O, P, Q, R int32
	var S, T, U, V, bM, am, an, ao, ap, aq, ar, as, at, au, bN, db int32
	var av, dc, k, bO, bP, dd, de, df, bQ, d, dg, dh, aw, ax, bR, bS int32
	var bT, bU, c, e, bV, bW, bX, di, f, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, l, W, cb, cc, X, cd, ce, Y, cf, cg int32
	var Z, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co, ad, cp, cq, ae int32
	var cr, cs, n int32
	var af, dj, dk, dl, dm, dn int64
	_, _ = c7, da
	ag = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	h = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	if l3 == ag {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah <= -1 {
		goto b
	}
	if ah == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 70180
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 5130
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+104287, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bL = m.G1
	Fn2648(m, bL+70154, 2318, bL+2613)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
m:
	bN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, db, av, dc)
	a = m.M
	if k == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		d = k
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	d = k
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G21
	if dg == dh {
		goto O
	}
	c = 0
	e = d
	bV = b + 80 | 4
	bW = -2147483648
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	f = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	if f == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
R:
	bZ = m.Env.PyObject_Vectorcall(m, e, bV, bW, f)
	a = m.M
	if c == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto C
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bZ == 0 {
		goto a
	}
	l = bZ
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Z == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		n = l
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		n = l
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = l
	goto c
d:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	am = O
	an = P
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	at = V
	au = bM
	goto m
T:
	if g == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
x:
	switch l2 {
	case 0:
		goto U
	case 1:
		a0 = ag
		goto D
	case 2:
		goto V
	default:
		goto I
	}
y:
	ak = 0
	cu = m.G1
	cv = Fn2754(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+70180, ak)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cv < ak {
		goto T
	}
	if g != 0 {
		o = g
		goto W
	}
	cw = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aA {
		goto X
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	o = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		p = aC
		goto Y
	}
	cy = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aD {
		goto Z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	p = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aF != 0 {
		q = aF
		goto aa
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto ab
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
ab:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	q = aH
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI != 0 {
		r = aI
		goto ac
	}
	cC = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aJ {
		goto ad
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aJ + 1
ad:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	r = aK
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != 0 {
		s = aL
		goto ae
	}
	cE = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aM {
		goto af
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aM + 1
af:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	s = aN
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		t = aO
		goto ag
	}
	cG = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto ah
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
ah:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	t = aQ
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		u = aR
		goto ai
	}
	cI = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aS {
		goto aj
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aS + 1
aj:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	u = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU != 0 {
		v = aU
		goto ak
	}
	cK = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aV {
		goto al
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV + 1
al:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	v = aW
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		am = q
		an = o
		ao = p
		ap = r
		aq = s
		ar = t
		as = u
		at = v
		au = aX
		goto m
	}
	cM = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aY {
		O = q
		P = o
		Q = p
		R = r
		S = s
		T = t
		U = u
		V = v
		goto d
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aY + 1
	O = q
	P = o
	Q = p
	R = r
	S = s
	T = t
	U = u
	V = v
	goto d
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	goto y
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	goto z
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a7 != 0 {
		z = a7
		goto ao
	}
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a8 + 1
ap:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	z = a9
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba != 0 {
		A = ba
		goto aq
	}
	cV = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bb {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bb + 1
ar:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	A = bc
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != 0 {
		B = bd
		goto as
	}
	cX = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < be {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = be + 1
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	B = bf
as:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg != 0 {
		C = bg
		goto au
	}
	cZ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bh {
		goto av
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = bh + 1
av:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	C = bi
au:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bj != 0 {
		D = bj
		goto aw
	}
	c1 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bk {
		goto ax
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bk + 1
ax:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	D = bl
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		E = bm
		goto ay
	}
	c3 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bn {
		goto az
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bn + 1
az:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	E = bo
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		am = z
		an = x
		ao = y
		ap = A
		aq = B
		ar = C
		as = D
		at = E
		au = bp
		goto m
	}
	c5 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bq {
		O = z
		P = x
		Q = y
		R = A
		S = B
		T = C
		U = D
		V = E
		goto d
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bq + 1
	O = z
	P = x
	Q = y
	R = A
	S = B
	T = C
	U = D
	V = E
	goto d
F:
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aA
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aA:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	x = a4
	y = a6
	goto E
U:
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aB
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aB:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = a3
	goto F
D:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		al = a0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = cO
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if al == 0 {
		a4 = i
		goto F
	}
	x = i
	y = al
	goto E
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	a0 = w
	goto D
J:
	br = j + 5883
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2648(m, ca+70154, 2358, ca+2613)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2664(m, av)
	a = m.M
	if bQ == 0 {
		goto a
	}
	d = bQ
	goto A
O:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	c = ax
	e = aw
	bV = b + 80
	bW = 1
	goto P
Q:
	if c == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, ct, b, h, ah, ai, ay, aj, az, ak, cu, cv, g, cw, aA, cx int32
	var aB, o, aC, cy, aD, cz, aE, p, aF, cA, aG, cB, aH, q, aI, cC int32
	var aJ, cD, aK, r, aL, cE, aM, cF, aN, s, aO, cG, aP, cH, aQ, t int32
	var aR, cI, aS, cJ, aT, u, aU, cK, aV, cL, aW, v, aX, cM, aY, cN int32
	var w, aZ, a0, i, a1, cO, al, cP, a2, cQ, a3, a4, cR, a5, cS, a6 int32
	var x, y, a7, cT, a8, cU, a9, z, ba, cV, bb, cW, bc, A, bd, cX int32
	var be, cY, bf, B, bg, cZ, bh, c0, bi, C, bj, c1, bk, c2, bl, D int32
	var bm, c3, bn, c4, bo, E, bp, c5, bq, c6, j, c7, br, bs, c8, c9 int32
	var da, bt, bu, F, bv, bw, G, bx, by, H, bz, bA, I, bB, bC, J int32
	var bD, bE, K, bF, bG, L, bH, bI, N, bJ, bK, bL, O, P, Q, R int32
	var S, T, U, V, bM, am, an, ao, ap, aq, ar, as, at, au, bN, db int32
	var av, dc, k, bO, bP, dd, de, df, bQ, d, dg, dh, aw, ax, bR, bS int32
	var bT, bU, c, e, bV, bW, bX, di, f, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, l, W, cb, cc, X, cd, ce, Y, cf, cg int32
	var Z, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co, ad, cp, cq, ae int32
	var cr, cs, n int32
	var af, dj, dk, dl, dm, dn int64
	_, _ = c7, da
	ag = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	h = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	if l3 == ag {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah <= -1 {
		goto b
	}
	if ah == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 71011
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 5130
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+104287, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bL = m.G1
	Fn2648(m, bL+70985, 2385, bL+2613)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
m:
	bN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, db, av, dc)
	a = m.M
	if k == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		d = k
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	d = k
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G21
	if dg == dh {
		goto O
	}
	c = 0
	e = d
	bV = b + 80 | 4
	bW = -2147483648
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	f = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	if f == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
R:
	bZ = m.Env.PyObject_Vectorcall(m, e, bV, bW, f)
	a = m.M
	if c == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto C
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bZ == 0 {
		goto a
	}
	l = bZ
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Z == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		n = l
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		n = l
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = l
	goto c
d:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	am = O
	an = P
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	at = V
	au = bM
	goto m
T:
	if g == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
x:
	switch l2 {
	case 0:
		goto U
	case 1:
		a0 = ag
		goto D
	case 2:
		goto V
	default:
		goto I
	}
y:
	ak = 0
	cu = m.G1
	cv = Fn2754(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+71011, ak)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cv < ak {
		goto T
	}
	if g != 0 {
		o = g
		goto W
	}
	cw = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aA {
		goto X
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	o = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		p = aC
		goto Y
	}
	cy = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aD {
		goto Z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	p = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aF != 0 {
		q = aF
		goto aa
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto ab
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
ab:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	q = aH
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI != 0 {
		r = aI
		goto ac
	}
	cC = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aJ {
		goto ad
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aJ + 1
ad:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	r = aK
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != 0 {
		s = aL
		goto ae
	}
	cE = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aM {
		goto af
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aM + 1
af:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	s = aN
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		t = aO
		goto ag
	}
	cG = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto ah
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
ah:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	t = aQ
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		u = aR
		goto ai
	}
	cI = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aS {
		goto aj
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aS + 1
aj:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	u = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU != 0 {
		v = aU
		goto ak
	}
	cK = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aV {
		goto al
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV + 1
al:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	v = aW
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		am = q
		an = o
		ao = p
		ap = r
		aq = s
		ar = t
		as = u
		at = v
		au = aX
		goto m
	}
	cM = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aY {
		O = q
		P = o
		Q = p
		R = r
		S = s
		T = t
		U = u
		V = v
		goto d
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aY + 1
	O = q
	P = o
	Q = p
	R = r
	S = s
	T = t
	U = u
	V = v
	goto d
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	goto y
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	goto z
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a7 != 0 {
		z = a7
		goto ao
	}
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a8 + 1
ap:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	z = a9
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba != 0 {
		A = ba
		goto aq
	}
	cV = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bb {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bb + 1
ar:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	A = bc
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != 0 {
		B = bd
		goto as
	}
	cX = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < be {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = be + 1
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	B = bf
as:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg != 0 {
		C = bg
		goto au
	}
	cZ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bh {
		goto av
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = bh + 1
av:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	C = bi
au:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bj != 0 {
		D = bj
		goto aw
	}
	c1 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bk {
		goto ax
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bk + 1
ax:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	D = bl
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		E = bm
		goto ay
	}
	c3 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bn {
		goto az
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bn + 1
az:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	E = bo
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		am = z
		an = x
		ao = y
		ap = A
		aq = B
		ar = C
		as = D
		at = E
		au = bp
		goto m
	}
	c5 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bq {
		O = z
		P = x
		Q = y
		R = A
		S = B
		T = C
		U = D
		V = E
		goto d
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bq + 1
	O = z
	P = x
	Q = y
	R = A
	S = B
	T = C
	U = D
	V = E
	goto d
F:
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aA
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aA:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	x = a4
	y = a6
	goto E
U:
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aB
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aB:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = a3
	goto F
D:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		al = a0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = cO
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if al == 0 {
		a4 = i
		goto F
	}
	x = i
	y = al
	goto E
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	a0 = w
	goto D
J:
	br = j + 5883
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2648(m, ca+70985, 2425, ca+2613)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2664(m, av)
	a = m.M
	if bQ == 0 {
		goto a
	}
	d = bQ
	goto A
O:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	c = ax
	e = aw
	bV = b + 80
	bW = 1
	goto P
Q:
	if c == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bN, b, bO, R, S, ab, bP, bQ, n, C, bR, bS, bT, D, ac int32
	var f, T, bU, ad, bV, ae, bW, E, bX, bY, bZ, af, ag, b0, i, b1 int32
	var ah, ai, o, b2, aj, ak, al, c, b3, am, an, p, ao, ap, aq, F int32
	var b4, q, ar, b5, G, U, as, at, au, av, y, t, aw, ax, ay, z int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, A, b6, V, r, b7, aI, W int32
	var aJ, X, aK, b8, H, d, e, aL, aM, b9, ca, I, aN, aO, aP, aQ int32
	var J, aR, aS, aT, aU, aV, aW, aX, cb, aY, cc, aZ, cd, a0, u, v int32
	var j, w, ce, a1, cf, cg, ch, a2, ci, cj, ck, cl, g, a3, a4, a5 int32
	var a6, cm, cn, co, cp, cq, Y, a7, a8, cr, K, s, a9, L, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, N, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, cs, ct, bw, cu, cv, cw, cx, x, bx, by, bz int32
	var bA, cy, cz, Z, bB, bC, cA, cB, h, O, bD, bE, l, P, bF, bG int32
	var bH, bI, bJ, k, Q, bK, bL, bM, B int32
	var cC int64
	_, _ = bT, bZ
	aa = 0
	bN = m.G0
	b = bN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bO = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == aa {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 48057
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104833
	bX = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, E+104287, b)
	a = m.M
b:
	bM = m.G1
	Fn3370(m, bM+48045, 107, bM+2398)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto R
	}
	l = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bJ = m.G1
	Fn3370(m, bJ+48045, 109, bJ+2398)
	a = m.M
	k = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		B = k
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		B = k
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		B = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = k
	goto d
S:
	b0 = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	i = b0
	goto z
T:
	if n == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	bU = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[13])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ae == T {
		goto S
	}
	bW = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	i = bW
	goto z
x:
	if l2 != 1 {
		goto Q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	f = D
	goto h
y:
	bP = m.G1
	bQ = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, R, bP+48057)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bQ < 0 {
		goto T
	}
	if l2 != 0 {
		f = n
		goto h
	}
	if n != 0 {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 48057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104833
	bR = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+104287, b+32)
	a = m.M
	goto b
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto y
R:
	b1 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[14])))
	o = m.Env.X_PyType_Lookup(m, ah, ai)
	a = m.M
	if o == 0 {
		goto W
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b2)+136))
	if aj != 0 {
		goto X
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		c = o
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	c = o
A:
	b3 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[15])))
	p = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if p == 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+136))
	if ap != 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = p
	ar = ao
ab:
	b5 = m.G21
	if ar == b5 {
		goto ac
	}
	y = q
	t = 0
	aw = b + 60
	ax = -2147483648
ad:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	z = Fn3384(m, y, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if t == ay {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	if z == aD {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	V = b6
ae:
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if r == 0 {
		goto af
	}
	b7 = m.G5
	if r != b7 {
		goto ag
	}
af:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aI != 0 {
		V = aI
		goto ae
	}
	W = 0
	H = W
	d = W
	e = W
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
ai:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	I = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	if I == aP {
		goto aj
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	J = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	if J == aR {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	cb = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[17])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+64))
	if aZ != 0 {
		goto ak
	}
	cd = m.Env.PyObject_Call(m, c, aY, int32(0))
	a = m.M
	x = cd
F:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if x == 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		k = I
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		k = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = I
	goto c
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		l = h
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		l = h
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = h
	goto e
n:
	h = 0
	goto a
W:
	cA = m.G4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetObject(m, cB, ai)
	a = m.M
	goto n
X:
	al = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, o, i, ah)
	a = m.M
	if al == 0 {
		goto n
	}
	c = al
	goto A
j:
	Z = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		h = Z
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		h = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = Z
	goto a
Y:
	cy = m.G4
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetObject(m, cz, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
Z:
	F = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, p, i, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	if F == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = F
	ar = b4
	goto ab
ac:
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto H
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	y = G
	t = U
	aw = b + 56
	ax = 1
	goto ad
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ + 1
an:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
ao:
	b8 = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	H = r
	d = X
	e = b8
	goto ah
ak:
	cs = m.G1
	ct = m.Env.Py_EnterRecursiveCall(m, cs+11065)
	a = m.M
	if ct != 0 {
		goto I
	}
	bw = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		x = bw
		goto F
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu != 0 {
		goto I
	}
	cv = m.G1
	cw = m.G19
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+43629)
	a = m.M
I:
	x = 0
	goto F
aj:
	a0 = m.G1
	Fn3370(m, a0+48045, 110, a0+2398)
	a = m.M
	Fn3371(m, A, b+76, b+72, b+68)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	w = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if w == 0 {
		s = j
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if a1 != 0 {
		goto ap
	}
	cf = m.Env.PyObject_Call(m, c, w, int32(0))
	a = m.M
	g = cf
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if g == 0 {
		s = j
		goto o
	}
	cm = m.G9
	if g == cm {
		goto M
	}
	cn = m.G10
	if g == cn {
		goto M
	}
	co = m.G5
	if g != co {
		goto aq
	}
M:
	cp = m.G9
	Y = base.B2i32(g == cp)
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto N
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if Y < 0 {
		s = j
		goto o
	}
	if Y != 0 {
		goto as
	}
	cr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3423(m, cr, u, v, j)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	s = K
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = H
	if L == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		h = s
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		h = s
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = s
	goto a
as:
	if u == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if v == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(A)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = H
	if N == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		k = bt
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	k = bv
	goto c
ap:
	cg = m.G1
	ch = m.Env.Py_EnterRecursiveCall(m, cg+11065)
	a = m.M
	if ch != 0 {
		goto O
	}
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, w, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		g = a2
		goto J
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci != 0 {
		goto O
	}
	cj = m.G1
	ck = m.G19
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+43629)
	a = m.M
O:
	g = 0
	goto J
aq:
	cq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	Y = cq
	goto ar
}
func Fn3919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bE, b, bF, W, X, al, bG, bH, j, F, bI, bJ, bK, G, am int32
	var H, o, g, bL, bM, Y, x, an, bN, Z, bO, y, ao, I, bP, bQ int32
	var bR, ap, aq, ar, bS, bT, bU, as, at, au, d, bV, bW, z, A, av int32
	var aw, aa, ab, ax, ay, h, k, J, K, az, ac, aA, aB, aC, aD, c int32
	var L, aE, bX, bY, bZ, b0, b1, b2, b3, aF, aG, aH, aI, b4, N, aJ int32
	var b5, b6, b7, aK, aL, b8, b9, ad, aM, ca, cb, cc, cd, aN, ce, cf int32
	var cg, ch, O, aO, ci, cj, ck, aP, cl, i, cm, cn, ae, af, aQ, aR int32
	var aS, aT, B, aU, aV, p, q, aW, aX, aY, aZ, P, a0, co, cp, cq int32
	var cr, a1, cs, ct, cu, cv, cw, a2, r, a3, e, ag, cx, a4, a5, ah int32
	var a6, C, a7, ai, a8, s, t, aj, Q, a9, cy, cz, cA, cB, ba, cC int32
	var cD, cE, cF, cG, bb, R, bc, bd, be, bf, bg, bh, u, S, T, cH int32
	var cI, U, bi, bj, bk, bl, bm, bn, bo, cJ, bp, cK, cL, bq, br, v int32
	var w, bs, l, n, bt, bu, bv, bw, D, bx, by, bz, bA, bB, f, V int32
	var bC, bD, E int32
	var cM int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bK, bR, bZ, b7, cc, cg, ck, cq, cu, cA, cE, cI
	ak = 0
	bE = m.G0
	b = bE - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ak
	bF = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	if l3 == ak {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto a
	}
	if W == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I + 32516
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I + 104833
	bP = m.G12
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, I+104287, b+144)
	a = m.M
a:
	au = m.G1
	Fn3858(m, au+32473, 15, au+2595)
	a = m.M
	E = 0
d:
	m.G0 = b + 224
	return E
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if V == 0 {
		E = f
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bC {
		E = f
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		E = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = f
	goto d
v:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if D == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	bB = m.G1
	Fn3858(m, bB+32473, 16, bB+2595)
	a = m.M
	f = 0
	goto b
f:
	D = 0
	goto v
g:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G21
	if bV == bW {
		goto J
	}
	h = 0
	k = d
	J = -2147483648
	K = Y
h:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	ac = Fn3857(m, k, K, J)
	a = m.M
	if h == az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if ac == 0 {
		goto f
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		D = ac
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != 0 {
		goto K
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 47231
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aE+57119, b)
	a = m.M
L:
	v = 17
	w = 0
c:
	bs = m.G1
	Fn3858(m, bs+32473, v, bs+2595)
	a = m.M
	l = 0
	n = w
j:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if n == 0 {
		f = l
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		f = l
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto b
M:
	at = m.G1
	Fn3858(m, at+32473, 16, at+2595)
	a = m.M
	f = o
	goto b
N:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto O
	}
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ar, bT)
	a = m.M
	if bU == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	as = Fn3865(m, Z)
	a = m.M
	if as != 0 {
		d = as
		goto g
	}
	goto f
P:
	if j == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
k:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[19])))
	Y = b + 204
	x = Fn3857(m, bM, Y, -2147483647)
	a = m.M
	if x == o {
		goto M
	}
	an = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	Z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bN, Z, bO)
	a = m.M
	if y == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		d = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
	d = y
	goto g
t:
	if l2 != 1 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = G
	H = G
	goto k
u:
	bG = m.G1
	bH = Fn3913(m, l3, l1+l2<<2, b+200, b+196, l2, W, bG+32516)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bH < 0 {
		goto P
	}
	if l2 != 0 {
		H = j
		goto k
	}
	if j != 0 {
		H = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F + 32516
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = F + 104833
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+104287, b+176)
	a = m.M
	goto a
H:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	goto u
J:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = av + 1
S:
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aw + 1
T:
	aa = 1
	ab = b + 200
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		h = A
		k = z
		J = aa
		K = ab
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		h = A
		k = z
		J = aa
		K = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = A
	k = z
	J = aa
	K = ab
	goto h
U:
	aF = m.Env.PySet_Contains(m, L, c)
	a = m.M
	if -1 < aF {
		aI = aF
		goto z
	}
	aG = 0
	aH = Fn3920(m, L, c)
	a = m.M
	if aG <= aH {
		aI = aH
		goto z
	}
	v = 17
	w = aG
	goto c
K:
	b0 = m.G5
	if L != b0 {
		goto U
	}
	b1 = m.G1
	b2 = m.G12
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetString(m, b3, b1+61332)
	a = m.M
	goto L
z:
	if aI != 1 {
		goto V
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if N != 0 {
		goto W
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + 49564
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aJ+57119, b+16)
	a = m.M
	v = 18
	w = 0
	goto c
V:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != 0 {
		goto X
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 47231
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aM+57119, b+32)
	a = m.M
A:
	v = 19
	w = 0
	goto c
W:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		l = N
		n = aK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	l = b9
	n = aK
	goto j
Y:
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if O != 0 {
		goto Z
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO + 39001
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, aO+57119, b+96)
	a = m.M
aa:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = ag
	if e == ag {
		goto ab
	}
	cx = m.G5
	if e != cx {
		goto ac
	}
ab:
	if e == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a8 = 0
	s = a8
	t = a8
	aj = ag
ad:
	Fn3922(m, r, b+220, b+216, b+212)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto ae
	}
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9 + 47231
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, a9+57119, b+64)
	a = m.M
B:
	Fn3923(m, r, t, aj, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn3841(m, cJ)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bp
	cK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn3841(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	cL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn3841(m, cL)
	a = m.M
	bq = 23
af:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	v = bq
	w = br
	goto c
X:
	cd = m.G5
	if ad == cd {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 67971
		ce = m.G4
		cf = *(*int32)(unsafe.Add(a, uint32(ce)))
		cg = m.Env.PyErr_Format(m, cf, aN+104538, b+48)
		a = m.M
		goto A
	}
	ch = m.Env.PySet_Add(m, ad, c)
	a = m.M
	if ch != -1 {
		goto Y
	}
	goto A
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		i = O
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = cl
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = m.G21
	if cm == cn {
		goto ah
	}
	B = i
	aU = -2147483647
	aV = Y
	p = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	q = Fn3857(m, B, aV, aU)
	a = m.M
	if p == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if q == 0 {
		goto aa
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P != 0 {
		goto aj
	}
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + 47231
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a0+57119, b+112)
	a = m.M
D:
	v = 23
	w = q
	goto c
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + 1
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR + 1
al:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	B = ae
	aU = 2
	aV = b + 200
	p = af
	goto ai
aj:
	cr = m.G5
	if P == cr {
		a1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1 + 64089
		cs = m.G4
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		cu = m.Env.PyErr_Format(m, ct, a1+104538, b+128)
		a = m.M
		goto D
	}
	cv = m.Env.PySet_Discard(m, P, c)
	a = m.M
	if -1 < cv {
		goto am
	}
	cw = Fn3921(m, P, c)
	a = m.M
	if cw == -1 {
		goto D
	}
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a2 + 1
an:
	l = q
	n = q
	goto j
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
ao:
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if C != 0 {
		goto ap
	}
	ai = 0
F:
	s = ai
	t = ah
	aj = e
	goto ad
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		ai = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
	ai = C
	goto F
ae:
	cB = m.G5
	if Q == cB {
		ba = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 64089
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, ba+104538, b+80)
		a = m.M
		goto B
	}
	cF = m.Env.PySet_Discard(m, Q, c)
	a = m.M
	if -1 < cF {
		goto aq
	}
	cG = Fn3921(m, Q, c)
	a = m.M
	if cG == -1 {
		goto B
	}
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(r)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aj
	if R == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+212))
	S = *(*int32)(unsafe.Add(a, uint32(b)+220))
	T = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if T == 0 {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cH == u {
		goto G
	}
	cI = m.Env.PyException_SetTraceback(m, T, u)
	a = m.M
G:
	U = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = T
	if U == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if S == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	bq = 21
	goto af
}
func Fn5781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, cu, b, c, cv, cw, aF, cx, cy, cz, cA, aG, ac, ad, ae, aH int32
	var aI, C, D, E, aJ, aK, aL, aM, aN, aO, aP, cB, af, q, cC, aQ int32
	var ag, aR, ah, aS, cD, i, j, k, aT, cE, ai, cF, F, aU, aV, cG int32
	var cH, cI, aj, r, cJ, aW, cK, aX, cL, cM, f, aY, aZ, a0, a1, cN int32
	var ak, cO, G, a2, a3, cP, cQ, cR, al, H, cS, cT, cU, s, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, O, be, bf, cV, t, am, an, ao int32
	var P, bg, bh, cW, bi, bj, bk, bl, cX, cY, bm, bn, bo, Q, bp, bq int32
	var u, v, w, x, g, h, R, br, bs, S, bt, bu, p, ap, bv, y int32
	var bw, z, bx, d, l, by, cZ, aq, c0, I, bz, bA, c1, c2, c3, bB int32
	var e, c4, c5, c6, c7, bC, c8, bD, ar, bE, as, at, bF, bG, au, bH int32
	var c9, J, bI, av, aw, bJ, da, bK, ax, A, db, dc, dd, T, ay, bL int32
	var az, bM, de, bN, aA, bO, df, bP, K, aB, dg, U, bQ, bR, dh, di int32
	var V, bS, bT, bU, bV, bW, bX, aC, bY, aD, bZ, b0, aE, b1, b2, b3 int32
	var W, b4, b5, b6, X, b7, b8, b9, ca, cb, cc, cd, ce, cf, dj, L int32
	var cg, Y, ch, ci, cj, ck, cl, cm, n, Z, cn, co, N, aa, cp, cq int32
	var ab, cr, cs, dk, ct, dl, B int32
	_ = di
	o = 0
	cu = m.G0
	b = cu - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cv {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		B = o
	}
c:
	m.G0 = b + 32
	return B
F:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = dl
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5634(m, l0)
	a = m.M
	goto F
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dk == 0 {
		goto j
	}
	Fn5763(m, 1)
	a = m.M
	ct = m.G1
	Fn5623(m, ct+43037, N, ct+752)
	a = m.M
	goto j
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == 0 {
		N = n
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		N = n
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		N = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	N = n
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p != 0 {
		goto Y
	}
	bv = 0
	d = bv
	l = bv
o:
	by = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[22])))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[23])))
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, aq, c0)
	a = m.M
	if I == 0 {
		goto Z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		e = I
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	e = I
G:
	if d == e {
		U = 1
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if -1 < c5 {
		goto q
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c6&64 == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < bC {
		goto H
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if c8&64 == 0 {
		goto H
	}
	bD = 1
	if d == e {
		J = bD
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ar == 0 {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if 1 <= bE {
		goto ab
	}
	bI = 0
ac:
	U = bI
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if p == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if dh == l {
		goto J
	}
	di = m.Env.PyException_SetTraceback(m, p, l)
	a = m.M
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = p
	if V == 0 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if d == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	if U != 0 {
		goto ad
	}
	L = 57
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = x
	if Y == 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if h == 0 {
		n = L
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		n = L
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		n = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = L
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = u
	g = v
	h = w
	goto e
K:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		x = i
		g = j
		h = k
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		x = i
		g = j
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = i
	g = j
	h = k
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cW = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[24])))
	if bi == 0 {
		goto af
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[24]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bj+923956+bk<<2+684)))
	m.Env.X_Py_NewReference(m, bl)
	a = m.M
	Q = bl
ag:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = t
	m.Env.PyObject_GC_Track(m, Q)
	a = m.M
	B = Q
	goto c
g:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	af = cB
ah:
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	if q == 0 {
		goto ai
	}
	cC = m.G5
	if q != cC {
		goto aj
	}
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aQ != 0 {
		af = aQ
		goto ah
	}
	ag = 0
	i = ag
	j = ag
	k = ag
ak:
	aT = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[22])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	cF = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cE, ai, cF)
	a = m.M
	if F == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aU + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	r = F
an:
	cJ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[26])))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aX == 0 {
		goto ao
	}
	cL = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, r, aW)
	a = m.M
	f = cL
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		u = i
		v = j
		w = k
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto L
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
aq:
	a1 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	ak = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[27])))
	cO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ak, cO)
	a = m.M
	if G == 0 {
		goto ar
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a2 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	H = G
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	s = m.Env.PyObject_VectorcallMethod(m, cU, b+4, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto N
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	if s == ba {
		u = i
		v = j
		w = k
		goto b
	}
	bb = Fn5759(m, l0, s, b+28)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto P
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if bb == 1 {
		goto au
	}
	if bb == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = i
	g = j
	h = k
	goto e
X:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ
	if l2 == aJ {
		u = C
		v = D
		w = E
		goto b
	}
	if D == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if E == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto g
W:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH
	if l2 == aH {
		u = ac
		v = ad
		w = ae
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aI {
		t = l2
		am = ac
		an = ad
		ao = ae
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI + 1
	t = l2
	am = ac
	an = ad
	ao = ae
	goto w
V:
	cw = m.G5
	if l2 == cw {
		goto aw
	}
	aF = 51
	if l2 == 0 {
		n = aF
		goto a
	}
	cx = m.G1
	cy = m.G12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+27105)
	a = m.M
	n = aF
	goto a
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = m.Env.PyObject_GetIter(m, cA)
	a = m.M
	if aG == 0 {
		N = 54
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto g
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
ax:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
ay:
	cD = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	i = q
	j = ah
	k = cD
	goto ak
al:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto Q
	}
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aV, cH)
	a = m.M
	if cI != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = i
	v = j
	w = k
	goto b
Q:
	aj = Fn5626(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if aj == 0 {
		u = i
		v = j
		w = k
		goto b
	}
	r = aj
	goto an
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
ao:
	cM = m.Env.PyObject_GetAttr(m, r, aW)
	a = m.M
	f = cM
	goto ap
ar:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto R
	}
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a3, cQ)
	a = m.M
	if cR != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto K
R:
	al = Fn5626(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	if al == 0 {
		goto K
	}
	H = al
	goto at
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
av:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = cV
	am = i
	an = j
	ao = k
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto F
af:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[29])))
	bm = m.Env.X_PyObject_GC_New(m, cY)
	a = m.M
	if bm != 0 {
		Q = bm
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		B = o
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		B = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = o
	goto c
Y:
	y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bw + 1
aB:
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if z == 0 {
		d = y
		l = 0
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		d = y
		l = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bx + 1
	d = y
	l = z
	goto o
Z:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aC
	}
	c1 = m.G16
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bA, c2)
	a = m.M
	if c3 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bB = Fn5626(m, aq)
	a = m.M
	if bB != 0 {
		e = bB
		goto G
	}
aD:
	L = 58
	goto ae
q:
	dg = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = dg
	goto p
H:
	if bC&67108864 == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= av {
		goto aE
	}
	aB = 0
S:
	U = aB
	goto p
f:
	bI = J
	goto ac
aa:
	au = d
aF:
	if au == 0 {
		goto aG
	}
	bH = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bH != e {
		au = bH
		goto aF
	}
	J = bD
	goto f
ab:
	as = ar + 16
	at = bE + -1
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	bG = base.B2i32(bF == e)
	if bF == e {
		J = bG
		goto f
	}
	if at != 0 {
		as = as + 4
		at = at + -1
		goto aH
	}
	J = bG
	goto f
aG:
	c9 = m.G18
	J = base.B2i32(e == c9)
	goto f
aE:
	aw = e + 16
	bJ = av
aI:
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if d == da {
		goto aJ
	}
	bK = bJ + -1
	if bK != 0 {
		aw = aw + 4
		bJ = bK
		goto aI
	}
	ax = 0
aK:
	A = *(*int32)(unsafe.Add(a, uint32(e+16+ax<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if -1 < dc {
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if dd&64 == 0 {
		goto h
	}
	T = 1
	if d == A {
		K = T
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ay == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if bL < 1 {
		goto h
	}
	az = ay + 16
	bM = bL
aM:
	de = *(*int32)(unsafe.Add(a, uint32(az)))
	if de == A {
		K = T
		goto i
	}
	bN = bM + -1
	if bN == 0 {
		goto h
	}
	az = az + 4
	bM = bN
	goto aM
aJ:
	aB = 1
	goto S
i:
	aB = K
	goto S
aN:
	K = 0
	goto i
h:
	bP = ax + 1
	if bP != av {
		ax = bP
		goto aK
	}
	goto aN
aL:
	aA = d
aO:
	if aA == 0 {
		goto aP
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	if bO != A {
		aA = bO
		goto aO
	}
	K = T
	goto i
aP:
	df = m.G18
	if A == df {
		K = T
		goto i
	}
	goto h
ad:
	bY = m.G1
	Fn5623(m, bY+43015, 57, bY+752)
	a = m.M
	Fn5762(m, l1, b+20, b+16, b+24)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
U:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == b3 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	X = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = x
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b7
	if X == b7 {
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto C
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto D
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		goto j
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = cf + 1
	goto j
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, b, ay, ch, N, az, ab, aA, ac, aB, ad, ci, cj, ae, aC, af int32
	var aD, O, ck, cl, cm, ag, cn, co, aE, ah, ai, aF, cp, aG, aH, aj int32
	var y, z, cq, cr, cs, ct, aI, A, P, cu, cv, aJ, cw, ak, cx, E int32
	var aK, aL, cy, cz, cA, aM, h, cB, cC, F, r, aN, aO, aP, aQ, cD int32
	var cE, aR, cF, al, cG, aS, G, H, s, aT, aU, aV, c, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, cH, a5, cI, cJ, a6, cK, a7, cL, a8, cM int32
	var cN, cO, cP, a9, d, ba, cQ, cR, bb, bc, bd, be, bf, Q, cS, bg int32
	var am, e, R, q, f, cT, cU, bh, cV, an, bi, ao, bj, ap, bk, aq int32
	var bl, bm, cW, cX, cY, bn, bo, bp, bq, cZ, br, c0, bs, c1, c2, bt int32
	var bu, ar, bv, bw, as, g, bx, by, bz, bA, c3, c4, t, bB, bC, c5 int32
	var at, c6, c7, bD, bE, I, J, au, bF, bG, bH, bI, bJ, bK, av, aw int32
	var ax, u, c8, bL, c9, bM, da, db, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var B, bV, bW, bX, i, j, k, l, n, bY, bZ, S, T, U, V, b0 int32
	var b1, v, w, x, b2, b3, o, p, b4, C, D, b5, b6, W, b7, b8 int32
	var X, b9, ca, K, Y, dc, dd, de, Z, cb, cc, aa, cd, ce, cf, L int32
	var df int64
	_, _ = cm, de
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	df = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	if l3 == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto s
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 21920
	ck = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, O+104287, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	cf = m.G1
	Fn5898(m, cf+75395, 250, cf+1745)
	a = m.M
	L = 0
g:
	m.G0 = b + 80
	return L
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 21920
	dc = m.G12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Y+104287, b+32)
	a = m.M
	goto e
P:
	K = y + 2
	goto c
Q:
	K = y + 3
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	if cv&16 == 0 {
		goto R
	}
	aJ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	ak = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[33])))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ak, cx)
	a = m.M
	if E == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		h = E
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aK + 1
	h = E
u:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G21
	if cB != cC {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aN + 1
U:
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
V:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	cD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	cE = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
	if aR == 0 {
		goto W
	}
	G = F
	H = r
	s = aR
	aT = b + 64
	aU = 2
X:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
Y:
	c = m.Env.PyObject_Vectorcall(m, G, aT, aU, s)
	a = m.M
	if H == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if c == 0 {
		goto m
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[36])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a5 == 0 {
		goto Z
	}
	cI = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, a3)
	a = m.M
	a6 = cI
aa:
	if 0 <= a6 {
		goto ab
	}
	o = 253
	p = c
a:
	b4 = m.G1
	Fn5898(m, b4+75395, o, b4+1745)
	a = m.M
	C = 0
	D = p
y:
	if D == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		L = C
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b9 {
		L = C
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ca
	if ca != 0 {
		L = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = C
	goto g
z:
	aE = (2 - l2) & 3
	if aE == 0 {
		aj = l2
		goto ac
	}
	ah = l2
	ai = b + 56 + l2<<2
	aF = aE
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cp == 0 {
		K = ah
		goto c
	}
	aG = ah + 1
	aH = aF + -1
	if aH != 0 {
		ah = aG
		ai = ai + 4
		aF = aH
		goto ad
	}
	aj = aG
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	y = aj
	z = b + 56 + aj<<2
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if cq == 0 {
		K = y
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cr != 0 {
		goto af
	}
	K = y + 1
	goto c
M:
	ag = 0
	cn = m.G1
	co = Fn6017(m, l3, az, b+64, ag, b+56, l2, N, cn+80351, ag)
	a = m.M
	if co < ag {
		goto e
	}
	goto z
s:
	if l2 != 2 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto h
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = 0
	ci = m.G1
	cj = Fn6017(m, l3, az, b+64, ad, b+56, l2, N, ci+80351, ad)
	a = m.M
	if cj < ad {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto t
af:
	cs = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cs == 0 {
		goto P
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ct == 0 {
		goto Q
	}
	aI = y + 4
	if aI != 2 {
		y = aI
		z = z + 16
		goto ae
	}
	goto h
m:
	o = 252
	p = 0
	goto a
i:
	if v == 0 {
		o = w
		p = x
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		o = w
		p = x
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		o = w
		p = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	p = x
	goto a
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		v = T
		w = U
		x = V
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		v = T
		w = U
		x = V
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	v = T
	w = U
	x = V
	goto i
b:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if j == 0 {
		v = k
		w = l
		x = n
		goto i
	}
	S = j
	T = k
	U = l
	V = n
	goto A
d:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		C = bV
		D = B
		goto y
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	C = bX
	D = B
	goto y
C:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	B = bU
	goto d
R:
	u = m.Env.PySequence_List(m, P)
	a = m.M
	if u != 0 {
		goto ak
	}
	o = 257
	p = 0
	goto a
S:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto al
	}
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aL, cz)
	a = m.M
	if cA == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aM = Fn5901(m, ak)
	a = m.M
	if aM == 0 {
		goto m
	}
	h = aM
	goto u
p:
	S = av
	T = 0
	U = aw
	V = ax
	goto A
W:
	bH = 252
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	av = F
	aw = bH
	ax = bI
	goto p
am:
	av = h
	aw = 252
	ax = 0
	goto p
T:
	cF = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	cG = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[34])))
	if aS == al {
		goto am
	}
	G = h
	H = al
	s = aS
	aT = b + 68
	aU = -2147483647
	goto X
Z:
	cJ = m.Env.PyObject_SetAttr(m, c, a4, a3)
	a = m.M
	a6 = cJ
	goto aa
ab:
	cK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[37])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if a8 == 0 {
		goto an
	}
	cM = m.G9
	cN = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, cM)
	a = m.M
	a9 = cN
ao:
	if 0 <= a9 {
		goto ap
	}
	o = 254
	p = c
	goto a
an:
	cO = m.G9
	cP = m.Env.PyObject_SetAttr(m, c, a7, cO)
	a = m.M
	a9 = cP
	goto ao
ap:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d == 0 {
		o = 255
		p = c
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G32
	if ba == cQ {
		goto aq
	}
	cR = m.G31
	if ba != cR {
		goto ar
	}
aq:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		am = bb
		e = c
		R = bb
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
	bd = 0
	am = bd
	e = c
	R = bd
E:
	q = am
	f = 0
F:
	if R != 0 {
		goto as
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G32
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cT != cU {
		goto at
	}
	if bh <= q {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cV+q<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if bi < 1073741824 {
		ap = an
		bk = bi
		goto G
	}
	aq = an
H:
	as = q + 1
	g = aq
au:
	if f == 0 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bz + 1
av:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483647), bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if t != 0 {
		goto aw
	}
	I = g
	J = 0
J:
	au = 255
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		i = d
		j = e
		k = J
		l = au
		n = c
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		i = d
		j = e
		k = J
		l = au
		n = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	i = d
	j = e
	k = J
	l = au
	n = c
	goto b
ar:
	be = 255
	bf = 0
	Q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if Q == 0 {
		i = d
		j = 0
		k = bf
		l = be
		n = c
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	if bg == 0 {
		i = d
		j = Q
		k = bf
		l = be
		n = c
		goto b
	}
	am = -1
	e = Q
	R = bg
	goto E
ax:
	I = g
	J = t
	goto J
ay:
	i = d
	j = e
	k = ar
	l = 255
	n = c
	goto b
az:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		B = c
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw == 0 {
		bT = d
		bU = c
		goto C
	}
	B = c
	goto d
aA:
	ar = 0
	if f == ar {
		goto ay
	}
	I = f
	J = ar
	goto J
j:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if f == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	cZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bs == 0 {
		goto aB
	}
	c1 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, A, br, d)
	a = m.M
	bt = c1
aC:
	bu = 0
	if bu <= bt {
		goto az
	}
	i = d
	j = bu
	k = 0
	l = 255
	n = c
	goto b
as:
	bl = m.T0[R].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bl != 0 {
		as = q
		g = bl
		goto au
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto j
	}
	cW = m.G23
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn5933(m, bm, cX)
	a = m.M
	if cY == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bk + 1
	aq = ap
	goto H
at:
	if bh <= q {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+16+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bj {
		aq = ao
		goto H
	}
	ap = ao
	bk = bj
	goto G
aB:
	c2 = m.Env.PyObject_SetAttr(m, A, br, d)
	a = m.M
	bt = c2
	goto aC
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(c5 <= at) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = at + 1
		c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(c6+at<<2))) = t
		q = as
		f = g
		goto F
	}
	c7 = m.Env.PyList_Append(m, d, t)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if c7 == 0 {
		q = as
		f = g
		goto F
	}
	goto ax
D:
	av = F
	aw = bH
	ax = bI
	goto p
ak:
	c8 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[39])))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bM == 0 {
		goto aD
	}
	da = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, A, bL, u)
	a = m.M
	bN = da
aE:
	bO = 0
	if bO <= bN {
		goto aF
	}
	bP = 0
	i = u
	j = bP
	k = bP
	l = 257
	n = bO
	goto b
aD:
	db = m.Env.PyObject_SetAttr(m, A, bL, u)
	a = m.M
	bN = db
	goto aE
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		B = 0
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	bS = 0
	if bR != 0 {
		B = bS
		goto d
	}
	bT = u
	bU = bS
	goto C
}
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, l, B, r, C, s, D, t, ag, ah, u, E, v int32
	var F, n, ai, aj, ak, w, al, am, G, x, y, H, an, I, J, z int32
	var f, g, ao, ap, aq, ar, K, as, L, d, h, at, N, au, av, c int32
	var O, P, Q, R, aw, ax, ay, az, i, S, T, U, e, V, W, X int32
	var Y, j, o, aA, aB, aC, p, Z, aa, q, ab, ac, ad, k int32
	var aD int64
	_, _ = ak, aC
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 91154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn5898(m, ad+90940, 262, ad+1745)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 91154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+104287, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto t
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = au
u:
	if c == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto k
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
l:
	if i == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = i
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		k = e
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if an == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao == 0 {
		j = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ap != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	w = 0
	al = m.G1
	am = Fn6017(m, l3, B, b+56, w, b+72, l2, l, al+91154, w)
	a = m.M
	if am < w {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ag = m.G1
	ah = Fn6017(m, l3, B, b+56, t, b+72, l2, l, ag+91154, t)
	a = m.M
	if ah < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ar == 0 {
		goto s
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
t:
	av = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = av
	goto u
j:
	Fn5873(m, c)
	a = m.M
	U = m.G1
	Fn5898(m, U+90940, 263, U+1745)
	a = m.M
	e = 0
	goto g
k:
	if P == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ax != 0 {
		ay = Fn5906(m, c, d)
		a = m.M
		i = ay
		goto l
	}
D:
	az = Fn5907(m, c, d)
	a = m.M
	i = az
	goto l
}
func Fn6388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, bN, b, d, bO, bP, am, bQ, bR, bS, f, bT, an, V, bU, ao int32
	var bV, bW, r, D, bX, bY, bZ, ap, aq, b0, ar, W, b1, as, b2, b3 int32
	var s, b4, b5, b6, at, au, b7, av, X, b8, aw, b9, ca, t, cb, cc int32
	var cd, ax, ay, ce, az, Y, cf, aA, cg, ch, u, ci, cj, ck, aB, aC int32
	var aD, cl, Z, cm, E, aE, aF, cn, co, cp, aG, q, F, aH, G, cq int32
	var aI, cr, cs, ct, cu, cv, aJ, h, cw, aK, cx, aL, cy, cz, n, L int32
	var aM, cA, cB, aa, ab, aN, aO, aP, aQ, H, aR, x, aS, cC, aT, aU int32
	var aV, aW, aX, cD, aY, ac, cE, aZ, cF, cG, o, a0, a1, a2, cH, cI int32
	var cJ, cK, cL, ad, a3, a4, ae, a5, af, ag, e, a6, N, O, a7, a8 int32
	var a9, cM, cN, cO, cP, cQ, y, I, ba, bb, bc, cR, P, bd, be, cS int32
	var z, bf, cT, cU, cV, A, bg, bh, bi, J, cW, bj, cX, cY, cZ, c0 int32
	var c1, bk, bl, ah, v, w, i, j, bm, bn, B, bo, bp, Q, bq, br int32
	var c2, c3, R, bs, bt, c4, c5, p, c6, bu, ai, c7, bv, c8, c9, C int32
	var da, db, aj, ak, bw, bx, by, bz, bA, al, K, bB, bC, bD, bE, bF int32
	var bG, dc, k, l, g, bH, bI, S, T, bJ, bK, c, dd, bL, de, bM int32
	_, _ = cL, cQ
	U = 0
	bN = m.G0
	b = bN - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bM = U
	}
H:
	m.G0 = b + 32
	return bM
m:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = de
	goto H
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6281(m, l0)
	a = m.M
	goto m
a:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dd == 0 {
		goto f
	}
	bL = m.G1
	Fn6391(m)
	a = m.M
	Fn6260(m, bL+53383, c, bL+1307)
	a = m.M
	goto f
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		c = T
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		c = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = T
	goto a
b:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if k == 0 {
		c = l
		goto a
	}
	S = k
	T = l
	goto n
e:
	m.Env.PyErr_Clear(m)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bq + 1
I:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[42])))
	R = m.Env.PyObject_VectorcallMethod(m, c3, b+20, int32(-2147483647), br)
	a = m.M
	Fn6246(m, Q)
	a = m.M
	if R != 0 {
		goto J
	}
	c = 128
	goto a
c:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		c = i
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	goto a
d:
	if w == 0 {
		c = v
		goto a
	}
	i = v
	j = w
	goto c
g:
	a6 = l2
	N = af
	O = ag
h:
	switch N {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	Fn6246(m, cS)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
M:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = m.Env.PyObject_VectorcallMethod(m, cV, b+20, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if A != 0 {
		goto N
	}
	v = 127
	w = e
	goto d
i:
	cw = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[44])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aL == 0 {
		goto O
	}
	cy = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, h, aK)
	a = m.M
	n = cy
P:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto Q
	}
	if 1073741823 < L {
		goto r
	}
	aM = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = m.G21
	if cA == cB {
		goto R
	}
	H = n
	aR = -2147483647
	x = 0
	aS = b + 24
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	aT = Fn6267(m, H, aS, aR)
	a = m.M
	if x == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if aT != 0 {
		goto T
	}
	c = 124
	goto a
G:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	if l2 != 0 {
		goto U
	}
	F = 126
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == 0 {
		v = F
		w = q
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if G == 0 {
		v = F
		w = q
		goto d
	}
	cq = m.G75
	aI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if G == aI {
		B = q
		goto e
	}
	cr = m.G23
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.G24
	if G == cs {
		v = F
		w = q
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if G == cu {
		v = F
		w = q
		goto d
	}
	cv = Fn6302(m, G, aI)
	a = m.M
	if cv == 0 {
		v = F
		w = q
		goto d
	}
	B = q
	goto e
F:
	bP = m.G5
	if l2 == bP {
		goto V
	}
	am = 117
	if l2 == 0 {
		c = am
		goto a
	}
	bQ = m.G1
	bR = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+57674)
	a = m.M
	c = am
	goto a
V:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = 119
		goto a
	}
	bT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[45])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ao == 0 {
		goto W
	}
	bV = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, V, an)
	a = m.M
	r = bV
X:
	D = 119
	if r != 0 {
		goto Y
	}
	k = 0
	l = D
	g = f
	goto b
W:
	bW = m.Env.PyObject_GetAttr(m, V, an)
	a = m.M
	r = bW
	goto X
Y:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[45])))
	bZ = m.Env.PyDict_SetItem(m, f, bY, r)
	a = m.M
	if bZ < 0 {
		k = r
		l = D
		g = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[46])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == 0 {
		goto Z
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, W, ar)
	a = m.M
	s = b2
aa:
	if s != 0 {
		goto ab
	}
	k = 0
	l = 120
	g = f
	goto b
Z:
	b3 = m.Env.PyObject_GetAttr(m, W, ar)
	a = m.M
	s = b3
	goto aa
ab:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[46])))
	b6 = m.Env.PyDict_SetItem(m, f, b5, s)
	a = m.M
	if b6 < 0 {
		k = s
		l = D
		g = f
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	b7 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[47])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aw == 0 {
		goto ac
	}
	b9 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, X, av)
	a = m.M
	t = b9
ad:
	if t != 0 {
		goto ae
	}
	k = 0
	l = 121
	g = f
	goto b
ac:
	ca = m.Env.PyObject_GetAttr(m, X, av)
	a = m.M
	t = ca
	goto ad
ae:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[47])))
	cd = m.Env.PyDict_SetItem(m, f, cc, t)
	a = m.M
	if cd < 0 {
		k = t
		l = D
		g = f
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	ce = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[48])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aA == 0 {
		goto af
	}
	cg = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, Y, az)
	a = m.M
	u = cg
ag:
	if u != 0 {
		goto ah
	}
	k = 0
	l = 122
	g = f
	goto b
af:
	ch = m.Env.PyObject_GetAttr(m, Y, az)
	a = m.M
	u = ch
	goto ag
ah:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[48])))
	ck = m.Env.PyDict_SetItem(m, f, cj, u)
	a = m.M
	if ck < 0 {
		k = u
		l = D
		g = f
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	aD = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[49])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[50])))
	cm = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cl, Z, cm)
	a = m.M
	if E == 0 {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		h = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
	h = E
	goto i
ai:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto x
	}
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aF, co)
	a = m.M
	if cp != 0 {
		goto aj
	}
	c = 124
	goto a
x:
	aG = Fn6271(m, Z)
	a = m.M
	if aG != 0 {
		h = aG
		goto i
	}
	c = 124
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + 1
ak:
	af = 2
	ag = U
	e = q
	goto g
O:
	cz = m.Env.PyObject_GetAttr(m, h, aK)
	a = m.M
	n = cz
	goto P
y:
	af = 1
	ag = o
	e = ad
	goto g
Q:
	ae = 124
	if 1073741823 < L {
		c = ae
		goto a
	}
	a5 = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		c = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = ae
	goto a
R:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	H = aa
	aR = 2
	x = ab
	aS = b + 20
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	cD = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[51])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aZ == 0 {
		goto an
	}
	cF = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, ac, aY)
	a = m.M
	o = cF
ao:
	if o != 0 {
		goto ap
	}
	c = 126
	goto a
an:
	cG = m.Env.PyObject_GetAttr(m, ac, aY)
	a = m.M
	o = cG
	goto ao
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+40))
	if a1 == 0 {
		goto aq
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 != 0 {
		goto ar
	}
aq:
	cH = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = m.G1
	cJ = m.G12
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+21777, b)
	a = m.M
as:
	k = 0
	l = 126
	g = o
	goto b
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto y
	}
	af = 0
	ag = o
	e = ad
	goto g
ar:
	ad = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ad != 0 {
		goto at
	}
	goto as
au:
	a6 = cR
	N = 2
	goto h
av:
	N = 0
	O = A
	goto h
k:
	N = 1
	O = ah
	goto h
N:
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		ah = A
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl == 0 {
		goto av
	}
	ah = A
	goto k
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bi == 0 {
		i = y
		j = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if J == 0 {
		i = y
		j = e
		goto c
	}
	cW = m.G75
	bj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if J == bj {
		B = e
		goto e
	}
	cX = m.G23
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.G24
	if J == cY {
		i = y
		j = e
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if J == c0 {
		i = y
		j = e
		goto c
	}
	c1 = Fn6302(m, J, bj)
	a = m.M
	if c1 != 0 {
		B = e
		goto e
	}
	i = y
	j = e
	goto c
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+40))
	if a8 == 0 {
		goto ax
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if a9 != 0 {
		goto ay
	}
ax:
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = m.G1
	cO = m.G12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+21712, b+16)
	a = m.M
	i = 126
	j = e
	goto c
K:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ah = O
	goto k
ay:
	y = 126
	I = m.T0[a9].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if I == 0 {
		i = y
		j = e
		goto c
	}
	ba = Fn6390(m, l0, I, b+28)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if ba == 1 {
		goto az
	}
	if ba != 0 {
		goto aw
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto au
az:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
J:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[52])))
	p = Fn6256(m, c5)
	a = m.M
	if p == 0 {
		c = 130
		goto a
	}
	c6 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[53])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bv == 0 {
		goto aA
	}
	c8 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, ai, bu)
	a = m.M
	C = c8
aB:
	if C != 0 {
		goto aC
	}
	S = p
	T = 130
	goto n
aA:
	c9 = m.Env.PyObject_GetAttr(m, ai, bu)
	a = m.M
	C = c9
	goto aB
aC:
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = m.G21
	if da == db {
		goto aD
	}
	bA = b + 24
	al = 0
	K = p
	bB = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	bC = Fn6267(m, K, bA, bB)
	a = m.M
	Fn6246(m, al)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto C
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if bC != 0 {
		goto aF
	}
	c = 130
	goto a
aD:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx + 1
aH:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bA = b + 20
	al = ak
	K = aj
	bB = 2
	goto aE
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC
	Fn6246(m, dc)
	a = m.M
	goto f
}
func Fn6717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, bF, i, g, bG, bH, S, an, bI, bJ, bK, bL, bM, p, ao, bN int32
	var bO, bP, bQ, T, bR, ap, aq, ar, bS, K, o, t, z, as, A, bT int32
	var at, bU, bV, bW, bX, au, av, aw, ax, ay, bY, bZ, b0, b1, b2, b3 int32
	var U, b, az, L, u, v, B, aA, aB, aC, b4, N, aD, aE, b5, V int32
	var aF, b6, b7, aG, b8, b9, aH, C, ca, aI, cb, cc, cd, ce, cf, h int32
	var O, W, cg, D, ch, ci, X, cj, ck, cl, n, cm, cn, co, cp, cq int32
	var cr, Y, aJ, aK, aL, E, aM, aN, Z, aO, cs, aP, ct, cu, cv, aa int32
	var aQ, cw, cx, aR, cy, cz, cA, q, r, ab, cB, cC, aS, aT, aU, s int32
	var ac, cD, aV, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, F int32
	var aW, w, cQ, cR, G, aX, aY, H, cS, cT, aZ, a0, cU, a1, ad, cV int32
	var a2, cW, cX, j, I, cY, a3, cZ, a4, c0, c1, ae, a5, c2, c3, c4 int32
	var c5, af, a6, a7, a8, a9, P, ba, bb, J, c6, c7, c8, c9, bc, bd int32
	var be, ag, bf, da, bg, db, dc, bh, ah, dd, bi, de, df, k, bj, x int32
	var dg, bk, dh, bl, di, dj, ai, bm, dk, dl, dm, dn, aj, bn, l, bo int32
	var bp, do, dp, dq, dr, bq, br, bs, bt, bu, bv, ds, y, bw, bx, Q int32
	var by, bz, bA, bB, bC, dt, ak, al, bD, c, d, e, f, du, bE, dv int32
	var R int32
	_, _ = bP, b3
	am = 0
	bF = m.G0
	i = bF - 32
	m.G0 = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = am
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bG {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	default:
		R = am
	}
g:
	m.G0 = i + 32
	return R
o:
	dv = *(*int32)(unsafe.Add(a, uint32(i)+28))
	R = dv
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6535(m, l0)
	a = m.M
	goto o
a:
	Fn6492(m, e)
	a = m.M
	Fn6492(m, f)
	a = m.M
	Fn6492(m, c)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		goto c
	}
	Fn6705(m, 1)
	a = m.M
	bE = m.G1
	Fn6522(m, bE+42186, d, bE+2465)
	a = m.M
	goto c
h:
	bD = 0
	c = ak
	d = al
	e = bD
	f = bD
	goto a
i:
	ak = 0
	al = 185
	goto h
b:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		goto c
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = bC + 1
	goto c
p:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto b
q:
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bz
	if bz != 0 {
		goto b
	}
	bA = Q
	goto p
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	if bx != 0 {
		goto b
	}
	bA = y
	goto p
j:
	az = l2
	L = U
k:
	switch L {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	dc = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[54])))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bi == 0 {
		goto P
	}
	de = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ah, bh)
	a = m.M
	k = de
Q:
	bj = 0
	x = 193
	if k != 0 {
		goto R
	}
	c = bj
	d = x
	e = b
	f = 0
	goto a
S:
	U = 2
	b = ax
	goto j
T:
	U = 0
	b = K
	goto j
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bZ
	b0 = m.G1
	b1 = m.G12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, b0+21777, i+16)
	a = m.M
	goto i
U:
	bY = Fn6559(m, A, at)
	a = m.M
	if bY != 0 {
		y = o
		goto d
	}
	c = t
	d = z
	e = o
	f = 0
	goto a
M:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ay
	if l2 != 0 {
		goto S
	}
	c = ay
	d = 192
	e = ax
	f = 0
	goto a
L:
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aw
	if l2 != 0 {
		Q = av
		goto q
	}
	c = aw
	d = 187
	e = av
	f = 0
	goto a
K:
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	if l2 != 0 {
		goto V
	}
	z = 185
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as != 0 {
		goto W
	}
	c = t
	d = z
	e = o
	f = 0
	goto a
J:
	bH = m.G5
	if l2 == bH {
		goto X
	}
	S = 0
	an = 184
	if l2 == S {
		ak = S
		al = an
		goto h
	}
	bI = m.G1
	bJ = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+27105)
	a = m.M
	ak = S
	al = an
	goto h
X:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	p = *(*int32)(unsafe.Add(a, uint32(bM)+24))
	if p == 0 {
		ao = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = ao + 42198
		bN = m.G13
		bO = *(*int32)(unsafe.Add(a, uint32(bN)))
		bP = m.Env.PyErr_Format(m, bO, ao+57119, i)
		a = m.M
		goto i
	}
	bQ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[55])))
	if T != bR {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		K = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	K = p
s:
	if K != 0 {
		goto T
	}
	goto i
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto r
	}
	bS = m.T0[ar].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	K = bS
	goto s
V:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = au + 1
Z:
	U = 1
	b = o
	goto j
W:
	A = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if A == 0 {
		c = t
		d = z
		e = o
		f = 0
		goto a
	}
	bT = m.G75
	at = *(*int32)(unsafe.Add(a, uint32(bT)))
	if A == at {
		y = o
		goto d
	}
	bU = m.G23
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.G24
	if A == bV {
		c = t
		d = z
		e = o
		f = 0
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if A != bX {
		goto U
	}
	c = t
	d = z
	e = o
	f = 0
	goto a
aa:
	L = 2
	goto k
ab:
	az = b4
	L = 1
	goto k
ac:
	L = 0
	goto k
ad:
	bv = 0
	ds = Fn6559(m, C, aI)
	a = m.M
	if ds == bv {
		c = u
		d = v
		e = b
		f = bv
		goto a
	}
	y = b
	goto d
t:
	O = 0
	W = 186
	if h != 0 {
		goto ae
	}
	c = 0
	d = W
	e = b
	f = O
	goto a
af:
	cf = m.Env.PyObject_GetItem(m, V, aG)
	a = m.M
	h = cf
	goto t
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH != 0 {
		goto ah
	}
	c = u
	d = v
	e = b
	f = 0
	goto a
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = az
	Fn6492(m, b5)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b6 = m.G11
	b7 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
	if aF == b6 {
		goto ai
	}
	b8 = m.G33
	if aF != b8 {
		goto af
	}
ai:
	b9 = Fn6704(m, V, aG)
	a = m.M
	h = b9
	goto t
N:
	u = 0
	v = 185
	B = Fn6729(m, b)
	a = m.M
	if B == 0 {
		c = u
		d = v
		e = b
		f = 0
		goto a
	}
	aA = Fn6702(m, l0, B, i+28)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if aA == 1 {
		goto aj
	}
	if aA != 0 {
		goto ag
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto ab
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
ah:
	C = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if C == 0 {
		c = u
		d = v
		e = b
		f = 0
		goto a
	}
	ca = m.G75
	aI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if C == aI {
		y = b
		goto d
	}
	cb = m.G23
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.G24
	if C == cc {
		c = u
		d = v
		e = b
		f = 0
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if C != ce {
		goto ad
	}
	c = u
	d = v
	e = b
	f = 0
	goto a
ae:
	cg = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[57])))
	ch = m.G5
	if D != ch {
		goto ak
	}
	ci = m.G5
	if h != ci {
		goto e
	}
	E = 1
f:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if E == 0 {
		goto al
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		aP = Z
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
	cs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = cs
am:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ct = Fn6730(m, aP)
	a = m.M
	R = ct
	goto g
al:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[58])))
	if cv == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cw = m.G11
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[56])))
	if aQ == cw {
		goto an
	}
	cy = m.G33
	if aQ != cy {
		goto ao
	}
an:
	cz = Fn6704(m, aa, aR)
	a = m.M
	q = cz
ap:
	r = 189
	if q != 0 {
		goto aq
	}
	c = 0
	d = r
	e = b
	f = O
	goto a
ar:
	c = aL
	d = W
	e = b
	f = h
	goto a
as:
	cn = m.G9
	if n == cn {
		goto x
	}
	co = m.G10
	if n == co {
		goto x
	}
	cp = m.G5
	if n != cp {
		goto at
	}
x:
	cq = m.G9
	Y = base.B2i32(n == cq)
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	aL = 0
	if Y < aL {
		goto ar
	}
	E = Y
	goto f
av:
	if h == D {
		E = 1
		goto f
	}
	cm = m.Env.PyUnicode_Equal(m, h, D)
	a = m.M
	E = base.B2i32(cm != 0)
	goto f
e:
	n = m.Env.PyObject_RichCompare(m, h, D, int32(2))
	a = m.M
	if n != 0 {
		goto as
	}
	c = 0
	d = W
	e = b
	f = h
	goto a
ak:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cj = m.G29
	if X == cj {
		goto e
	}
	ck = m.G28
	if X != ck {
		goto aw
	}
	if h == D {
		E = 1
		goto f
	}
	goto e
aw:
	cl = m.G27
	if X == cl {
		goto av
	}
	goto e
at:
	cr = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	Y = cr
	goto au
w:
	cU = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[54])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a2 == 0 {
		goto ax
	}
	cW = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, ad, a1)
	a = m.M
	j = cW
ay:
	I = 190
	if j != 0 {
		goto az
	}
	c = 0
	d = I
	e = b
	f = O
	goto a
ao:
	cA = m.Env.PyObject_GetItem(m, aa, aR)
	a = m.M
	q = cA
	goto ap
aq:
	ab = 0
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[59])))
	aS = Fn6715(m, q, cC)
	a = m.M
	if !(ab <= aS) {
		c = ab
		d = r
		e = b
		f = q
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if aS != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cD = m.G27
	if ac != cD {
		goto aA
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		w = s
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
	cE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = cE
m:
	if F != 0 {
		w = F
		goto A
	}
	aW = 0
	c = aW
	d = r
	e = b
	f = aW
	goto a
A:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[60])))
	G = m.Env.PyUnicode_Concat(m, cR, w)
	a = m.M
	if G == 0 {
		c = ab
		d = r
		e = b
		f = w
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	H = 0
	cS = m.G40
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	Fn6558(m, cT, G, H, H)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aZ <= 1073741823 {
		goto aB
	}
	c = H
	d = r
	e = b
	f = 0
	goto a
aA:
	cF = m.G28
	if ac == cF {
		cG = m.G28
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		F = cI
		goto m
	}
	cJ = m.G29
	if ac == cJ {
		cK = m.G29
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
		cM = m.T0[cL].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		F = cM
		goto m
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[61])))
	cP = m.Env.PyObject_Format(m, s, cO)
	a = m.M
	F = cP
	goto m
aB:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		c = H
		d = r
		e = b
		f = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = H
	d = r
	e = b
	f = 0
	goto a
ax:
	cX = m.Env.PyObject_GetAttr(m, ad, a1)
	a = m.M
	j = cX
	goto ay
az:
	cY = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[62])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cZ)+64))
	if a4 == 0 {
		goto aC
	}
	c0 = m.G1
	c1 = m.Env.Py_EnterRecursiveCall(m, c0+11065)
	a = m.M
	if c1 != 0 {
		c = j
		d = I
		e = b
		f = O
		goto a
	}
	ae = 0
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, j, a3, ae)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 != 0 {
		a7 = a5
		goto C
	}
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 != 0 {
		c = j
		d = I
		e = b
		f = ae
		goto a
	}
	c3 = m.G1
	c4 = m.G19
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+43629)
	a = m.M
	c = j
	d = I
	e = b
	f = ae
	goto a
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a7
	if P == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = m.G9
	if J == c6 {
		goto E
	}
	c7 = m.G10
	if J == c7 {
		goto E
	}
	c8 = m.G5
	if J != c8 {
		goto aD
	}
E:
	c9 = m.G9
	be = base.B2i32(J == c9)
aE:
	if be == 0 {
		goto aa
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bf {
		bg = ag
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bf + 1
	da = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = da
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	db = Fn6730(m, bg)
	a = m.M
	R = db
	goto g
aC:
	af = 0
	a6 = m.Env.PyObject_Call(m, j, a3, af)
	a = m.M
	if a6 == af {
		c = j
		d = I
		e = b
		f = af
		goto a
	}
	a7 = a6
	goto C
aG:
	c = bc
	d = 191
	e = b
	f = 0
	goto a
aD:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if bd < bc {
		goto aG
	}
	be = bd
	goto aE
P:
	df = m.Env.PyObject_GetAttr(m, ah, bh)
	a = m.M
	k = df
	goto Q
R:
	dg = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[63])))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dh)+64))
	if bl == 0 {
		goto aH
	}
	di = m.G1
	dj = m.Env.Py_EnterRecursiveCall(m, di+11065)
	a = m.M
	if dj != 0 {
		c = bj
		d = x
		e = b
		f = k
		goto a
	}
	ai = 0
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, k, bk, ai)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bm != 0 {
		l = bm
		goto F
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk != 0 {
		c = ai
		d = x
		e = b
		f = k
		goto a
	}
	dl = m.G1
	dm = m.G19
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetString(m, dn, dl+43629)
	a = m.M
	c = ai
	d = x
	e = b
	f = k
	goto a
F:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	do = m.G9
	if l == do {
		goto H
	}
	dp = m.G10
	if l == dp {
		goto H
	}
	dq = m.G5
	if l != dq {
		goto aI
	}
H:
	dr = m.G9
	bs = base.B2i32(l == dr)
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if bs != 0 {
		goto ac
	}
	Q = b
	goto q
aH:
	aj = 0
	bn = m.Env.PyObject_Call(m, k, bk, aj)
	a = m.M
	if bn == aj {
		c = aj
		d = x
		e = b
		f = k
		goto a
	}
	l = bn
	goto F
aK:
	c = l
	d = x
	e = b
	f = bq
	goto a
aI:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if br < bq {
		goto aK
	}
	bs = br
	goto aJ
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bA, b, d, bB, bC, Y, bD, bE, bF, G, Z, bG, bH, aa, bI int32
	var bJ, bK, e, D, bL, r, bM, bN, H, bO, bP, bQ, bR, g, bS, bT int32
	var bU, bV, bW, I, ab, ac, s, ad, ae, o, af, bX, bY, bZ, b0, b1 int32
	var t, ag, ah, ai, aj, ak, al, J, am, an, E, ao, ap, K, aq, b2 int32
	var b3, ar, b4, b5, b6, L, as, b7, N, b8, u, at, au, b9, ca, cb int32
	var av, aw, ax, f, cc, cd, F, j, ay, az, aA, aB, ce, cf, aC, O int32
	var cg, ch, aD, k, aE, v, w, aF, aG, h, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, ci, cj, P, aP, aQ, ck, cl, aR, cm, cn, aS, co, cp, cq int32
	var aT, x, aU, cr, cs, l, aV, ct, cu, y, aW, aX, Q, aY, aZ, cv int32
	var i, cw, cx, R, S, a0, a1, a2, a3, z, a4, a5, T, cy, cz, cA int32
	var A, a6, a7, a8, a9, ba, bb, U, bc, bd, be, bf, cB, B, bg, cC int32
	var cD, cE, cF, cG, n, bh, cH, cI, C, bi, bj, V, bk, bl, bm, bn int32
	var W, bo, bp, bq, br, cJ, bs, bt, p, q, bu, bv, c, cK, bw, bx int32
	var by, cL, cM, bz int32
	X = 0
	bA = m.G0
	b = bA - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		bz = X
	}
J:
	m.G0 = b + 32
	return bz
c:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = cM
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6930(m, l0)
	a = m.M
	goto c
d:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		goto b
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = by + 1
	goto b
a:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cK == 0 {
		goto b
	}
	bw = m.G1
	Fn7034(m)
	a = m.M
	Fn6920(m, bw+93909, c, bw+1271)
	a = m.M
	goto b
e:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		c = q
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
	goto a
K:
	p = f
	q = 83
	goto e
L:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	p = F
	q = 83
	goto e
f:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto b
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = br + 1
	goto b
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bg + 1
M:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cF
	cG = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[65])))
	if n == 0 {
		V = B
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
O:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[66])))
	C = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483644), n)
	a = m.M
	Fn6904(m, B)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if C != 0 {
		goto P
	}
	V = 0
N:
	bk = 91
	if V != 0 {
		p = V
		q = bk
		goto e
	}
	c = bk
	goto a
Q:
	Fn6940(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
g:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		goto b
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = bf + 1
	goto b
k:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G21
	if cc != cd {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ay + 1
S:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
T:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	ce = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	cf = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[67])))
	if aC == 0 {
		goto L
	}
	k = aC
	aE = b
	v = F
	w = j
	aF = 1
U:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
V:
	h = m.Env.PyObject_Vectorcall(m, v, aE, aF, k)
	a = m.M
	if w == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if h != 0 {
		goto W
	}
	c = 83
	goto a
s:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		c = D
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = D
	goto a
I:
	if l2 != 0 {
		goto f
	}
	c = 91
	goto a
H:
	if l2 != 0 {
		goto g
	}
	c = 88
	goto a
X:
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b2 = m.G11
	b3 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[68])))
	if aq == b2 {
		goto Y
	}
	b4 = m.G33
	if aq != b4 {
		goto Z
	}
Y:
	b5 = Fn7031(m, K, ar)
	a = m.M
	L = b5
aa:
	if L != 0 {
		goto ab
	}
	c = 82
	goto a
G:
	if l2 != 0 {
		goto d
	}
	c = 79
	goto a
F:
	bC = m.G5
	if l2 == bC {
		goto ac
	}
	Y = 77
	if l2 == 0 {
		c = Y
		goto a
	}
	bD = m.G1
	bE = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+57674)
	a = m.M
	c = Y
	goto a
ac:
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bG = m.G11
	bH = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[64])))
	if Z == bG {
		goto ad
	}
	bI = m.G33
	if Z != bI {
		goto ae
	}
ad:
	bJ = Fn7031(m, G, aa)
	a = m.M
	e = bJ
af:
	D = 78
	if e == 0 {
		c = D
		goto a
	}
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[69])))
	bM = m.G5
	if r != bM {
		goto ag
	}
	bN = m.G5
	if e != bN {
		goto h
	}
	s = 0
i:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if s == 0 {
		goto X
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	t = m.Env.PyObject_VectorcallMethod(m, b1, b, int32(-2147483644), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	ai = 79
	if t == 0 {
		c = ai
		goto a
	}
	aj = Fn7032(m, l0, t, b+28)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if aj == 1 {
		goto ai
	}
	if aj != 0 {
		c = ai
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
ae:
	bK = m.Env.PyObject_GetItem(m, G, aa)
	a = m.M
	e = bK
	goto af
h:
	g = m.Env.PyObject_RichCompare(m, e, r, int32(3))
	a = m.M
	if g == 0 {
		goto s
	}
	bS = m.G9
	if g == bS {
		goto w
	}
	bT = m.G10
	if g == bT {
		goto w
	}
	bU = m.G5
	if g != bU {
		goto aj
	}
w:
	bV = m.G9
	I = base.B2i32(g == bV)
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto x
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if I < 0 {
		goto s
	}
	s = I
	goto i
ag:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = m.G29
	if H == bO {
		goto h
	}
	bP = m.G28
	if H != bP {
		goto al
	}
	if e != r {
		goto h
	}
	s = 0
	goto i
al:
	bQ = m.G27
	if H != bQ {
		goto h
	}
	if e == r {
		s = 0
		goto i
	}
	bR = m.Env.PyUnicode_Equal(m, e, r)
	a = m.M
	s = base.B2i32(bR == 0)
	goto i
aj:
	bW = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	I = bW
	goto ak
ai:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
Z:
	b6 = m.Env.PyObject_GetItem(m, K, ar)
	a = m.M
	L = b6
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	as = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[71])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b7, N, b8)
	a = m.M
	if u == 0 {
		goto am
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		f = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	f = u
	goto k
am:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto y
	}
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, au, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	c = 83
	goto a
y:
	av = Fn6962(m, N)
	a = m.M
	if av != 0 {
		f = av
		goto k
	}
	c = 83
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	cg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[67])))
	if aD == O {
		goto K
	}
	k = aD
	aE = b + 4
	v = f
	w = O
	aF = -2147483648
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ao:
	aO = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	P = m.Env.PyObject_VectorcallMethod(m, cj, b, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if P == 0 {
		c = 84
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	ck = m.G5
	if P == ck {
		goto j
	}
	cl = m.G1
	aR = 86
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[75])))
	aS = Fn7033(m, cm, cn)
	a = m.M
	if aS < 0 {
		c = aR
		goto a
	}
	if aS == 0 {
		goto j
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[76])))
	aT = m.Env.PySequence_Contains(m, cp, cq)
	a = m.M
	if aT < 0 {
		c = aR
		goto a
	}
	if aT != 1 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[65])))
	if l == 0 {
		Q = x
		goto aq
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aV + 1
ar:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[77])))
	y = m.Env.PyObject_VectorcallMethod(m, cu, b, int32(-2147483647), l)
	a = m.M
	Fn6904(m, x)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if y != 0 {
		goto as
	}
	Q = 0
aq:
	aY = 87
	if Q != 0 {
		p = Q
		q = aY
		goto e
	}
	c = aY
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		i = y
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i = cv
at:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cx = m.G21
	if cw == cx {
		goto au
	}
	z = i
	a4 = b | 4
	a5 = -2147483645
	T = 0
av:
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	cy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	A = Fn6918(m, z, a4, a5)
	a = m.M
	Fn6904(m, T)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	a8 = 88
	if A == 0 {
		c = a8
		goto a
	}
	a9 = Fn7032(m, l0, A, b+28)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if a9 == 1 {
		goto Q
	}
	if a9 != 0 {
		c = a8
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto g
au:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a1 + 1
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	z = R
	a4 = b
	a5 = 4
	T = S
	goto av
P:
	bl = Fn7032(m, l0, C, b+28)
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
	if bl == 1 {
		goto ay
	}
	if bl != 0 {
		c = 91
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bo {
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	if bp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto f
ay:
	Fn6940(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b9, b, d, ca, cb, al, cc, cd, ce, cf, am, S, cg, an, ch int32
	var ci, e, ao, cj, ck, cl, cm, ap, aq, ar, as, at, T, au, cn, co int32
	var av, cp, cq, cr, g, cs, aw, U, ct, ax, cu, cv, l, ay, az, aA int32
	var aB, aC, aD, aE, aF, h, cw, aG, V, cx, aH, cy, cz, n, i, aI int32
	var aJ, aK, cA, cB, cC, s, aL, aM, aN, cD, cE, cF, aO, aP, cG, cH int32
	var cI, aQ, N, cJ, cK, j, cL, cM, W, X, aR, aS, aT, aU, aV, O int32
	var t, aW, cN, aX, cO, o, aY, G, aZ, a0, a1, a2, a3, a4, a5, Y int32
	var Z, aa, ab, u, p, v, w, a6, a7, a8, a9, ba, bb, cP, ac, cQ int32
	var H, bc, bd, cR, cS, cT, be, x, bf, cU, cV, cW, cX, cY, I, bg int32
	var bh, bi, bj, bk, bl, ad, bm, bn, P, bo, bp, f, cZ, c0, ae, af int32
	var bq, br, bs, bt, y, q, bu, bv, ag, c1, c2, c3, r, bw, J, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, c4, k, c5, c6, ah, ai, bH int32
	var bI, bJ, bK, z, K, bL, bM, c7, c8, c9, bN, L, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, aj, bW, bX, bY, bZ, b0, da, A, B, C, b1, b2 int32
	var Q, R, D, E, F, b3, b4, b5, b6, c, db, b7, dc, b8 int32
	ak = 0
	b9 = m.G0
	b = b9 - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ca {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
		b8 = ak
	}
O:
	m.G0 = b + 32
	return b8
g:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b8 = dc
	goto O
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8491(m, l0)
	a = m.M
	goto g
a:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if db == 0 {
		goto d
	}
	b7 = m.G1
	Fn8688(m)
	a = m.M
	Fn8478(m, b7+61036, c, b7+2303)
	a = m.M
	goto d
h:
	if F == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	if D == 0 {
		c = E
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		c = E
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		c = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = E
	goto a
e:
	D = 0
	E = Q
	F = R
	goto h
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		Q = B
		R = C
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		Q = B
		R = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	Q = B
	R = C
	goto e
b:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		goto d
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = b0 + 1
	goto d
P:
	Fn8501(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
n:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto b
j:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = m.G21
	if cZ == c0 {
		goto Q
	}
	y = f
	q = 0
	bu = b | 4
	bv = -2147483647
R:
	ag = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[82])))
	if r == 0 {
		bE = y
		bF = q
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw + 1
T:
	J = m.Env.PyObject_Vectorcall(m, y, bu, bv, r)
	a = m.M
	if q == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if J != 0 {
		goto U
	}
	bD = 0
	bE = bD
	bF = bD
S:
	D = bE
	E = 300
	F = bF
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
V:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	I = m.Env.PyObject_VectorcallMethod(m, cY, b, int32(-2147483644), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bi = 303
	if I == 0 {
		c = bi
		goto a
	}
	bj = Fn8687(m, l0, I, b+28)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if bj == 1 {
		goto W
	}
	if bj != 0 {
		c = bi
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn
	if bn == 0 {
		bY = ad
		goto n
	}
	goto b
X:
	bb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[83])))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[84])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if H == 0 {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		f = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bc + 1
	f = H
	goto j
Z:
	a8 = 0
	Fn8513(m, G, a8, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		c = N
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = N
	goto a
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if u != 0 {
		A = u
		B = v
		C = w
		goto f
	}
	Q = v
	R = w
	goto e
u:
	ab = 0
	if Y == ab {
		D = ab
		E = Z
		F = aa
		goto h
	}
	u = ab
	p = Y
	v = Z
	w = aa
	goto c
v:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if ar == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cn = m.G11
	co = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[85])))
	if au == cn {
		goto aa
	}
	cp = m.G33
	if au != cp {
		goto ab
	}
aa:
	cq = Fn8720(m, T, av)
	a = m.M
	g = cq
ac:
	if g == 0 {
		c = ao
		goto a
	}
	cs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[78])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if ax == 0 {
		goto ad
	}
	cu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, U, aw)
	a = m.M
	l = cu
ae:
	ay = 295
	if l != 0 {
		goto af
	}
	az = 0
	u = az
	p = g
	v = ay
	w = az
	goto c
N:
	if l2 != 0 {
		goto b
	}
	c = 303
	goto a
M:
	if l2 != 0 {
		goto b
	}
	c = 301
	goto a
L:
	cb = m.G5
	if l2 == cb {
		goto ag
	}
	al = 294
	if l2 == 0 {
		c = al
		goto a
	}
	cc = m.G1
	cd = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+57674)
	a = m.M
	c = al
	goto a
ag:
	cf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[78])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if an == 0 {
		goto ah
	}
	ch = m.T0[an].(func(*base.Module, int32, int32) int32)(m, S, am)
	a = m.M
	e = ch
ai:
	ao = 295
	if e == 0 {
		c = ao
		goto a
	}
	cj = m.G9
	if e == cj {
		goto x
	}
	ck = m.G10
	if e == ck {
		goto x
	}
	cl = m.G5
	if e != cl {
		goto aj
	}
x:
	cm = m.G9
	ar = base.B2i32(e == cm)
	goto v
ah:
	ci = m.Env.PyObject_GetAttr(m, S, am)
	a = m.M
	e = ci
	goto ai
aj:
	ap = 0
	aq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ap <= aq {
		ar = aq
		goto v
	}
	Y = e
	Z = 295
	aa = ap
	goto u
ab:
	cr = m.Env.PyObject_GetItem(m, T, av)
	a = m.M
	g = cr
	goto ac
ad:
	cv = m.Env.PyObject_GetAttr(m, U, aw)
	a = m.M
	l = cv
	goto ae
af:
	aA = 0
	aB = m.Env.PySequence_Contains(m, l, g)
	a = m.M
	if aB < aA {
		u = l
		p = g
		v = ay
		w = aA
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aB != 0 {
		goto q
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		c = 296
		goto a
	}
	cw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aH == 0 {
		goto ak
	}
	cy = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, V, aG)
	a = m.M
	n = cy
al:
	if n != 0 {
		goto am
	}
	A = h
	B = 296
	C = 0
	goto f
ak:
	cz = m.Env.PyObject_GetAttr(m, V, aG)
	a = m.M
	n = cz
	goto al
am:
	i = m.Env.PySequence_List(m, n)
	a = m.M
	if i == 0 {
		u = h
		p = n
		v = 296
		w = 0
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	aK = 296
	cA = m.Env.PyList_Sort(m, i)
	a = m.M
	if cA < 0 {
		A = h
		B = aK
		C = i
		goto f
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[86])))
	s = m.Env.PyUnicode_Join(m, cC, i)
	a = m.M
	if s == 0 {
		A = h
		B = aK
		C = i
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aN = 0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[87])))
	cF = m.Env.PyDict_SetItem(m, h, cE, s)
	a = m.M
	if !(aN <= cF) {
		u = h
		p = s
		v = 296
		w = aN
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[79])))
	aQ = m.Env.PySequence_Contains(m, cH, cI)
	a = m.M
	if !(0 <= aQ) {
		c = 297
		goto a
	}
	if aQ != 1 {
		goto X
	}
	N = 298
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[88])))
	j = Fn8475(m, cK)
	a = m.M
	if j == 0 {
		c = N
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cM = m.G21
	if cL == cM {
		goto an
	}
	aV = b + 4
	O = 0
	t = j
	aW = -2147483648
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	aX = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	o = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[82])))
	if o == 0 {
		a4 = O
		a5 = t
		goto ap
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aY + 1
aq:
	G = m.Env.PyObject_Vectorcall(m, t, aV, aW, o)
	a = m.M
	Fn8439(m, O)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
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
	if G != 0 {
		goto Z
	}
	a3 = 0
	a4 = a3
	a5 = a3
ap:
	Y = a4
	Z = 298
	aa = a5
	goto u
an:
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aS + 1
as:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aV = b
	O = X
	t = W
	aW = 1
	goto ao
Y:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto G
	}
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bd, cS)
	a = m.M
	if cT != 0 {
		goto at
	}
	c = 300
	goto a
G:
	be = Fn8485(m, ac)
	a = m.M
	if be != 0 {
		f = be
		goto j
	}
	c = 300
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
W:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto g
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bq {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + 1
au:
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
av:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	y = ae
	q = af
	bu = b
	bv = 2
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		k = J
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bG + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = c4
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c6 = m.G21
	if c5 == c6 {
		goto ax
	}
	z = 0
	K = k
	bL = -2147483645
	bM = b | 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	bN = 0
	L = Fn8476(m, K, bM, bL, bN)
	a = m.M
	if z == bN {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	bS = 301
	if L == 0 {
		c = bS
		goto a
	}
	bT = Fn8687(m, l0, L, b+28)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if bT == 1 {
		goto P
	}
	if bT != 0 {
		c = bS
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX
	if bX != 0 {
		goto b
	}
	bY = aj
	goto n
ax:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH + 1
az:
	bI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bI {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bI + 1
aA:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	z = ai
	K = ah
	bL = 4
	bM = b
	goto ay
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, v, bY, P, Q, an, R, ao, S, ap, T, aq, U, ar, V int32
	var as, W, bZ, b0, at, b1, au, b2, av, o, aw, b3, ax, b4, ay, p int32
	var az, b5, aA, b6, aB, q, b7, X, b8, Y, b9, j, w, aC, aD, x int32
	var aE, aF, aG, y, aH, Z, aa, ab, ac, aI, ad, aJ, ae, aK, ca, aL int32
	var cb, aM, af, cc, aN, cd, aO, ag, ce, aP, cf, aQ, r, cg, aR, aS int32
	var ch, ci, cj, k, l, n, aT, ck, cl, ah, cm, ai, cn, s, aU, aV int32
	var co, cp, cq, aW, e, cr, cs, aj, ak, aX, aY, aZ, a0, g, d, a1 int32
	var a2, ct, i, a3, f, a4, a5, a6, a7, a8, a9, cu, ba, cv, bb, cw int32
	var cx, c, cy, cz, bc, z, bd, cA, cB, cC, be, A, bf, bg, cD, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, t, bw int32
	var bx, h, B, by, bz, C, bA, bB, D, bC, bD, E, bE, bF, F, bG int32
	var bH, G, bI, bJ, al, H, cE, cF, cG, I, bK, bL, J, bM, bN, K int32
	var bO, bP, L, bQ, bR, N, bS, bT, O, bU, bV, bW, u int32
	var am, cH, cI, cJ int64
	_, _, _ = cg, cj, cG
	bX = m.G0
	b = bX - 128
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	v = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50428
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	cg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto R
	}
	aR = r + 5130
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 3 {
		goto T
	}
	aS = 6
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, r+104287, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	bW = m.G1
	Fn8478(m, bW+50360, 762, bW+2303)
	a = m.M
	u = 0
c:
	m.G0 = b + 128
	return u
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 50428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21920
	cE = m.G12
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, H+104287, b+32)
	a = m.M
	goto g
a:
	aT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[83])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[93])))
	cn = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ai, cn)
	a = m.M
	if s == 0 {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		e = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
	e = s
B:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = m.G21
	if cr == cs {
		goto W
	}
	g = e
	d = 0
	a1 = b + 64 | 4
	a2 = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ct = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[94])))
	if i == 0 {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
Z:
	f = m.Env.PyObject_Vectorcall(m, g, a1, a2, i)
	a = m.M
	if d == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if f == 0 {
		goto d
	}
	cu = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[95])))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if bb == 0 {
		goto aa
	}
	cw = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ah, ba)
	a = m.M
	c = cw
ab:
	if c == 0 {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G32
	if cy != cz {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc <= z {
		goto E
	}
	if z <= bc>>1 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z + 1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cA+z<<2))) = f
e:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		t = bt
		goto G
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	t = bv
G:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		h = t
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		h = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = t
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		u = h
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		u = h
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		u = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = h
	goto c
u:
	j = 0
	switch l2 + -3 {
	case 0:
		Z = j
		aa = j
		ab = j
		goto H
	case 1:
		aF = j
		aG = j
		goto I
	case 2:
		aD = j
		goto J
	case 3:
		goto af
	default:
		goto Q
	}
v:
	W = 0
	bZ = m.G1
	b0 = Fn8676(m, l3, l1+l2<<2, b+64, W, b+96, l2, P, bZ+50428, W)
	a = m.M
	if b0 < W {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at != 0 {
		o = at
		goto ag
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ah
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ah:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	o = av
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw != 0 {
		p = aw
		goto ai
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto aj
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
aj:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	p = ay
ai:
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if az != 0 {
		q = az
		goto ak
	}
	b5 = m.G9
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto al
	}
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
al:
	aB = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	q = aB
ak:
	if 2 < uint32(l2) {
		k = o
		l = p
		n = q
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b7 != 0 {
		goto am
	}
	al = l2
	goto m
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto z
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto A
am:
	X = l2 + 1
	if X == 3 {
		k = o
		l = p
		n = q
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b+96+X<<2)))
	if b8 == 0 {
		al = X
		goto m
	}
	Y = l2 + 2
	if Y == 3 {
		k = o
		l = p
		n = q
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if b9 == 0 {
		al = Y
		goto m
	}
	k = o
	l = p
	n = q
	goto a
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if Z != 0 {
		af = Z
		goto aw
	}
	ca = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aL {
		goto ax
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aL + 1
ax:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	af = aM
aw:
	if aa != 0 {
		ag = aa
		goto ay
	}
	cc = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aN {
		goto az
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aN + 1
az:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	ag = aO
ay:
	if ab != 0 {
		k = af
		l = ag
		n = ab
		goto a
	}
	ce = m.G9
	aP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aP {
		goto aA
	}
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(cf))) = aP + 1
aA:
	aQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	k = af
	l = ag
	n = aQ
	goto a
I:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Z = y
	aa = aF
	ab = aG
	goto H
J:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	aF = x
	aG = aD
	goto I
af:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aC + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	aD = w
	goto J
R:
	aR = r + 5883
	goto S
T:
	aS = 3
	goto U
K:
	t = 0
	goto G
ac:
	bq = m.G1
	Fn8478(m, bq+50360, 777, bq+2303)
	a = m.M
	goto K
L:
	bp = m.G1
	Fn8478(m, bp+50360, 770, bp+2303)
	a = m.M
	h = 0
	goto f
V:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aE
	}
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aV, cp)
	a = m.M
	if cq == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	aW = Fn8485(m, ai)
	a = m.M
	if aW == 0 {
		goto L
	}
	e = aW
	goto B
W:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY + 1
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	g = aj
	d = ak
	a1 = b + 64
	a2 = 2
	goto X
d:
	bo = m.G1
	Fn8478(m, bo+50360, 770, bo+2303)
	a = m.M
	h = 0
	goto f
Y:
	if d == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
aa:
	cx = m.Env.PyObject_GetAttr(m, ah, ba)
	a = m.M
	c = cx
	goto ab
N:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto O
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	bj = m.G1
	Fn8478(m, bj+50360, 777, bj+2303)
	a = m.M
	goto K
E:
	cD = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= cD {
		goto e
	}
	goto N
ad:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	be = 0
	A = m.Env.PyObject_VectorcallMethod(m, cC, b+64, int32(-2147483646), be)
	a = m.M
	if A == be {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
}
func Fn9285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, N, bP, x, ae, O, af, P, ag, Q, ah, R, ai, bQ, bR int32
	var S, aj, T, ak, U, al, V, am, y, bS, bT, bU, bV, bW, an, ao int32
	var W, ap, X, bX, aq, ar, Y, n, o, bY, bZ, b0, b1, as, at, j int32
	var b2, b3, b4, d, au, av, aw, z, ax, ay, A, Z, b5, b6, b7, az int32
	var aA, b8, b9, e, aB, aC, aD, aE, ca, cb, B, aF, aa, aG, aH, aI int32
	var aJ, aK, cc, cd, aL, ce, cf, aM, cg, ch, ci, k, cj, ck, aN, aO int32
	var aP, cl, cm, aQ, cn, aR, co, aS, cp, cq, aT, cr, aU, cs, aV, ct int32
	var cu, aW, aX, cv, ab, cw, p, aY, aZ, cx, cy, cz, a0, f, cA, a1 int32
	var cB, a2, cC, cD, h, a3, a4, cE, a5, cF, a6, cG, cH, a7, a8, a9 int32
	var ba, cI, ac, cJ, q, bb, bc, cK, cL, cM, bd, g, cN, be, cO, bf int32
	var cP, cQ, i, bg, bh, cR, bi, cS, bj, cT, cU, bk, bl, bm, bn, bo int32
	var bp, C, D, bq, br, r, s, bs, bt, c, bu, ad, bv, t, u, bw int32
	var bx, l, E, by, bz, F, bA, bB, G, bC, bD, v, H, cV, cW, cX int32
	var I, bE, bF, J, bG, bH, K, bI, bJ, L, bK, bL, bM, w int32
	var bN, cY, cZ int64
	_, _ = bU, cX
	bO = m.G0
	b = bO - 112
	m.G0 = b
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	N = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	cY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto n
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21920
	bS = m.G12
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, y+104287, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bM = m.G1
	Fn9085(m, bM+75042, 33, bM+1075)
	a = m.M
	w = 0
e:
	m.G0 = b + 112
	return w
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21920
	cV = m.G12
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, H+104287, b+32)
	a = m.M
	goto c
L:
	v = o + 2
	goto b
M:
	v = o + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto N
	}
	b2 = m.G1
	b3 = m.G6
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+43478)
	a = m.M
	c = 34
a:
	bu = m.G1
	Fn9085(m, bu+75042, c, bu+1075)
	a = m.M
	ad = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv == ad {
		l = ad
		goto j
	}
	t = bv
	u = ad
r:
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		l = u
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		l = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = u
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		w = l
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		w = l
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		w = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = l
	goto e
s:
	an = 0
	ao = (an - l2) & 3
	if ao == an {
		Y = l2
		goto O
	}
	W = b + 96 + l2<<2
	ap = ao
	X = l2
P:
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if bX == 0 {
		v = X
		goto b
	}
	aq = X + 1
	ar = ap + -1
	if ar != 0 {
		W = W + 4
		ap = ar
		X = aq
		goto P
	}
	Y = aq
O:
	if uint32(l2+-1) < 3 {
		goto f
	}
	n = b + 96 + Y<<2
	o = Y
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY == 0 {
		v = o
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bZ != 0 {
		goto R
	}
	v = o + 1
	goto b
I:
	bV = m.G1
	bW = Fn9277(m, l3, ae, b+64, b+96, l2, x, bV+80351)
	a = m.M
	if bW < 0 {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto f
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	bQ = m.G1
	bR = Fn9277(m, l3, ae, b+64, b+96, l2, x, bQ+80351)
	a = m.M
	if bR < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto p
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto q
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b0 == 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b1 == 0 {
		goto M
	}
	as = 4
	at = o + as
	if at != as {
		n = n + 16
		o = at
		goto Q
	}
	goto f
N:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ax = b + 68
	ay = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[100])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[101])))
	if Z != b5 {
		goto ab
	}
	az = 24
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(A+az)))
	if aA == 0 {
		goto t
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, ax, -2147483646, 0)
	a = m.M
	e = b8
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aD = 34
	if e == 0 {
		c = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto m
	}
	aa = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		aH = aa
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG
af:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if B == 0 {
		c = aD
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[103])))
	if cd == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ce = m.G11
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[104])))
	if aL == ce {
		goto ag
	}
	cg = m.G33
	if aL != cg {
		goto ah
	}
ag:
	ch = Fn9286(m, z, aM)
	a = m.M
	k = ch
ai:
	if k == 0 {
		goto x
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[105])))
	aN = Fn9287(m, k, ck)
	a = m.M
	if 0 <= aN {
		goto aj
	}
	r = k
	s = 35
y:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		c = s
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
t:
	b9 = m.Env.PyObject_VectorcallDict(m, A, ax, int32(-2147483646), int32(0))
	a = m.M
	e = b9
	goto ad
ab:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if b6&8 == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	az = b7
	goto ac
w:
	cn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[106])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if aS == 0 {
		goto ak
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, aR, aw)
	a = m.M
	aT = cp
al:
	if 0 <= aT {
		goto am
	}
	c = 36
	goto a
ah:
	ci = m.Env.PyObject_GetItem(m, z, aM)
	a = m.M
	k = ci
	goto ai
x:
	c = 35
	goto a
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aN != 0 {
		goto w
	}
	cl = m.G40
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aQ = 0
	Fn9122(m, cm, aQ, aQ)
	a = m.M
	goto x
ak:
	cq = m.Env.PyObject_SetAttr(m, d, aR, aw)
	a = m.M
	aT = cq
	goto al
am:
	cr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[107])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aV == 0 {
		goto an
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, d, aU, av)
	a = m.M
	aW = ct
ao:
	if 0 <= aW {
		goto ap
	}
	c = 37
	goto a
an:
	cu = m.Env.PyObject_SetAttr(m, d, aU, av)
	a = m.M
	aW = cu
	goto ao
ap:
	aX = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[108])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[109])))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ab, cw)
	a = m.M
	if p == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		f = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
	f = p
A:
	cA = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[110])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a2 == 0 {
		goto ar
	}
	cC = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	h = cC
as:
	if h != 0 {
		goto at
	}
	r = f
	s = 38
	goto y
aq:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto B
	}
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aZ, cy)
	a = m.M
	if cz != 0 {
		goto au
	}
	c = 38
	goto a
B:
	a0 = Fn9088(m, ab)
	a = m.M
	if a0 != 0 {
		f = a0
		goto A
	}
	c = 38
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ar:
	cD = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	h = cD
	goto as
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cE = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[111])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if a6 == 0 {
		goto av
	}
	cG = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d, a5, h)
	a = m.M
	a7 = cG
aw:
	if 0 <= a7 {
		goto ax
	}
	C = h
	D = 38
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		c = D
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
av:
	cH = m.Env.PyObject_SetAttr(m, d, a5, h)
	a = m.M
	a7 = cH
	goto aw
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	ba = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[108])))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[109])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ac, cJ)
	a = m.M
	if q == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		g = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
	g = q
E:
	cN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[110])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bf == 0 {
		goto aA
	}
	cP = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, g, be)
	a = m.M
	i = cP
aB:
	if i != 0 {
		goto aC
	}
	C = g
	D = 39
	goto ay
az:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto F
	}
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bc, cL)
	a = m.M
	if cM != 0 {
		goto aD
	}
	c = 39
	goto a
F:
	bd = Fn9088(m, ac)
	a = m.M
	if bd != 0 {
		g = bd
		goto E
	}
	c = 39
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aA:
	cQ = m.Env.PyObject_GetAttr(m, g, be)
	a = m.M
	i = cQ
	goto aB
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	cR = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[112])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if bj == 0 {
		goto aE
	}
	cT = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, d, bi, i)
	a = m.M
	bk = cT
aF:
	if 0 <= bk {
		goto aG
	}
	r = i
	s = 39
	goto y
aE:
	cU = m.Env.PyObject_SetAttr(m, d, bi, i)
	a = m.M
	bk = cU
	goto aF
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		t = d
		u = bn
		goto r
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	t = d
	u = bp
	goto r
}
func Fn9586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cg, b, ch, ah, ai, aB, ci, cj, p, L, ck, cl, cm, N, aC int32
	var d, cn, y, co, aD, O, cp, cq, cr, aE, aF, aj, cs, ct, cu, cv int32
	var aG, aH, g, cw, cx, cy, cz, cA, ak, aI, aJ, aK, P, aL, cB, al int32
	var cC, z, aM, aN, cD, cE, cF, aO, h, cG, aP, cH, aQ, cI, cJ, l int32
	var aR, aS, aT, aU, aV, cK, am, cL, A, aW, aX, cM, cN, cO, aY, i int32
	var cP, aZ, cQ, a0, cR, cS, q, a1, a2, a3, a4, a5, a6, a7, a8, cT int32
	var an, a9, cU, cV, B, ba, cW, ao, cX, C, bb, bc, cY, cZ, c0, bd int32
	var j, c1, c2, ap, aq, be, bf, bg, bh, v, bi, D, bj, bk, k, bl int32
	var bm, bn, bo, bp, bq, br, bs, c3, c4, c5, c6, c, bt, bu, bv, bw int32
	var c7, ar, c8, E, bx, by, c9, da, db, bz, r, bA, bB, Q, F, R int32
	var S, bC, bD, bE, bF, dc, bG, T, dd, de, df, bH, f, dg, as, U int32
	var V, dh, di, dj, bI, n, bJ, dk, dl, bK, dm, dn, bL, bM, bN, bO int32
	var bP, G, bQ, bR, bS, bT, do, dp, H, bU, bV, W, bW, bX, o, bY int32
	var bZ, b0, at, au, av, aw, b1, b2, b3, b4, I, X, Y, Z, aa, b5 int32
	var b6, ab, ac, ad, ae, b7, b8, s, t, u, b9, ca, w, J, cb, ax int32
	var dq, ay, af, az, cc, x, cd, e, ag, ce, cf, K int32
	var dr int64
	_, _ = cm, cr
	aA = 0
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	ch = m.G1
	dr = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == aA {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 58032
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	cp = m.G12
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, O+104287, b)
	a = m.M
c:
	aG = m.G1
	Fn9503(m, aG+58022, 299, aG+2801)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag == 0 {
		K = e
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		K = e
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cf
	if cf != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	K = e
	goto f
d:
	cd = m.G1
	Fn9503(m, cd+58022, x, cd+2801)
	a = m.M
	e = 0
	goto a
q:
	x = 300
	goto d
r:
	if 1073741823 < ay {
		e = af
		goto a
	}
	cc = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cc
	if cc != 0 {
		e = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = af
	goto a
s:
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = dq
	af = 0
	az = ax
	goto r
e:
	cb = m.G1
	Fn9503(m, cb+58022, J, cb+2801)
	a = m.M
	if w != 0 {
		ax = w
		goto s
	}
	e = 0
	goto a
g:
	if t == 0 {
		w = s
		J = u
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		w = s
		J = u
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		w = s
		J = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	w = s
	J = u
	goto e
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		s = ac
		t = ad
		u = ae
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		s = ac
		t = ad
		u = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	s = ac
	t = ad
	u = ae
	goto g
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if X == 0 {
		s = Y
		t = Z
		u = aa
		goto g
	}
	ab = X
	ac = Y
	ad = Z
	ae = aa
	goto t
v:
	I = l
	X = b2
	Y = 0
	Z = b3
	aa = b4
	goto j
w:
	b1 = 0
	b2 = b1
	b3 = b1
	b4 = 300
	goto v
k:
	I = at
	X = au
	Y = av
	Z = 0
	aa = aw
	goto j
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ <= 1073741823 {
		goto Y
	}
	e = c
	goto a
b:
	bY = m.G1
	Fn9503(m, bY+58022, o, bY+2801)
	a = m.M
	ax = c
	goto s
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if bB != 0 {
		goto X
	}
	dc = m.G1
	bG = 305
	T = m.Env.PyObject_Repr(m, B)
	a = m.M
	if T == 0 {
		o = bG
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[115])))
	de = *(*int32)(unsafe.Add(a, uint32(T)+4))
	df = m.G27
	if de == df {
		f = T
		goto aa
	}
	bH = Fn9588(m, T, dd)
	a = m.M
	if bH == 0 {
		o = bG
		goto b
	}
	f = bH
aa:
	dg = m.G1
	as = 305
	U = 0
	V = m.Env.PyObject_Repr(m, c)
	a = m.M
	if V == U {
		at = f
		au = U
		av = c
		aw = as
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[115])))
	di = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dj = m.G27
	if di == dj {
		n = V
		goto ab
	}
	bI = Fn9588(m, V, dh)
	a = m.M
	if bI == 0 {
		at = f
		au = U
		av = c
		aw = as
		goto k
	}
	n = bI
ab:
	bJ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	dm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bM = 25
	bN = 31
	bO = 2
	bP = 7
	G = Fn9497(m, b+64, 4, dm+dn+56, bL<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bL)>>(uint(bO)%32))&bP|(bK<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bK)>>(uint(bO)%32))&bP))
	a = m.M
	if G == 0 {
		I = f
		X = U
		Y = c
		Z = n
		aa = as
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	do = m.G22
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	H = Fn9495(m, dp, b+60, -2147483647)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	W = 304
	if H == 0 {
		o = W
		goto b
	}
	Fn9576(m, H, 0)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		o = W
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		o = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = W
	goto b
l:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if Q == 0 {
		w = R
		J = S
		goto e
	}
	at = Q
	au = 0
	av = R
	aw = S
	goto k
C:
	ba = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[118])))
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[119])))
	cX = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ao, cX)
	a = m.M
	if C == 0 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		j = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bb + 1
	j = C
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c2 = m.G21
	if c1 == c2 {
		goto ad
	}
	v = 0
	bi = b + 68
	D = j
	bj = -2147483648
ae:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	k = Fn9495(m, D, bi, bj)
	a = m.M
	if v == bk {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if k != 0 {
		goto af
	}
	x = 302
	goto d
h:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[118])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[120])))
	cC = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cB, al, cC)
	a = m.M
	if z == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		h = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	h = z
F:
	cG = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[114])))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aQ == 0 {
		goto ah
	}
	cI = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, h, aP)
	a = m.M
	l = cI
ai:
	aR = 300
	aS = 0
	if l != 0 {
		goto aj
	}
	Q = 0
	F = h
	R = aS
	S = aR
	goto l
G:
	if aK == 0 {
		B = d
		goto C
	}
	P = d
	goto h
i:
	aH = 300
	g = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if g == 0 {
		x = aH
		goto d
	}
	cw = m.G9
	if g == cw {
		goto H
	}
	cx = m.G10
	if g == cx {
		goto H
	}
	cy = m.G5
	if g != cy {
		goto ak
	}
H:
	cz = m.G9
	ak = base.B2i32(g == cz)
al:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto I
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if ak < 0 {
		x = aH
		goto d
	}
	aK = ak
	goto G
am:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G29
	if aj == cs {
		goto i
	}
	ct = m.G28
	if aj != ct {
		goto an
	}
	if d != y {
		goto i
	}
	P = d
	goto h
ao:
	if p == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
n:
	cn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[114])))
	co = m.G5
	if y != co {
		goto am
	}
	aD = m.G5
	if d == aD {
		P = aD
		goto h
	}
	goto i
o:
	if l2 != 1 {
		goto W
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	d = N
	goto n
p:
	ci = m.G1
	cj = Fn9559(m, l3, l1+l2<<2, b+64, b+52, l2, ah, ci+58032)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cj < 0 {
		goto ao
	}
	if l2 != 0 {
		d = p
		goto n
	}
	if p != 0 {
		d = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 58032
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	ck = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, L+104287, b+32)
	a = m.M
	goto c
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	goto p
an:
	cu = m.G27
	if aj != cu {
		goto i
	}
	if d == y {
		P = d
		goto h
	}
	cv = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	aK = base.B2i32(cv != 0)
	goto G
ak:
	cA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ak = cA
	goto al
ag:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ar
	}
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aN, cE)
	a = m.M
	if cF == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aO = Fn9505(m, al)
	a = m.M
	if aO == 0 {
		goto q
	}
	h = aO
	goto F
ah:
	cJ = m.Env.PyObject_GetAttr(m, h, aP)
	a = m.M
	l = cJ
	goto ai
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto J
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	aV = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[118])))
	am = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[120])))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cK, am, cL)
	a = m.M
	if A == 0 {
		goto as
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		i = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	i = A
K:
	cP = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[121])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a0 == 0 {
		goto at
	}
	cR = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, i, aZ)
	a = m.M
	q = cR
au:
	if q == 0 {
		Q = l
		F = i
		R = aS
		S = aR
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto L
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	a3 = 0
	a4 = Fn9587(m, l, q)
	a = m.M
	if a3 <= a4 {
		goto av
	}
	b2 = q
	b3 = a3
	b4 = 300
	goto v
as:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto aw
	}
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aX, cN)
	a = m.M
	if cO == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aY = Fn9505(m, am)
	a = m.M
	if aY == 0 {
		goto w
	}
	i = aY
	goto K
at:
	cS = m.Env.PyObject_GetAttr(m, i, aZ)
	a = m.M
	q = cS
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto M
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto N
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if a4 == 0 {
		B = P
		goto C
	}
	cT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[122])))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		e = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[122])))
	e = cV
	goto a
ac:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto O
	}
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bc, cZ)
	a = m.M
	if c0 != 0 {
		goto ax
	}
	x = 302
	goto d
O:
	bd = Fn9505(m, ao)
	a = m.M
	if bd != 0 {
		j = bd
		goto D
	}
	x = 302
	goto d
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = be + 1
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	v = aq
	bi = b + 64
	D = ap
	bj = 1
	goto ae
af:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+52))
	br = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	if br == 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if bs == 0 {
		goto Q
	}
	c3 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, B)
	a = m.M
	c = c3
R:
	if c != 0 {
		goto aA
	}
	bt = 0
	ab = k
	ac = bt
	ad = bt
	ae = 302
	goto t
Q:
	if bq == 0 {
		goto aB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if c4 != 0 {
		c5 = Fn9513(m, k, B)
		a = m.M
		c = c5
		goto R
	}
aB:
	c6 = Fn9514(m, k, B)
	a = m.M
	c = c6
	goto R
aA:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto S
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	bw = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[118])))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[123])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ar, c8)
	a = m.M
	if E == 0 {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		r = E
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	r = E
T:
	bA = 0
	bB = m.Env.PySequence_Contains(m, r, c)
	a = m.M
	if bA <= bB {
		goto Z
	}
	Q = bA
	F = r
	R = c
	S = 303
	goto l
aC:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto U
	}
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, by, da)
	a = m.M
	if db != 0 {
		goto aD
	}
	o = 303
	goto b
U:
	bz = Fn9505(m, ar)
	a = m.M
	if bz != 0 {
		r = bz
		goto T
	}
	o = 303
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
Y:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	ay = b0
	af = c
	az = c
	goto r
}
func Fn10275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bP, b, bQ, Q, R, ab, S, bR, bS, l, C, bT, bU, bV, D int32
	var ac, f, T, bW, ad, bX, ae, bY, E, bZ, b0, b1, af, ag, b2, i int32
	var b3, ah, ai, n, b4, aj, ak, al, c, b5, am, an, o, ao, ap, aq int32
	var F, b6, p, ar, b7, G, U, as, at, au, av, z, t, aw, ax, ay int32
	var A, az, aA, aB, aC, aD, aE, aF, aG, aH, H, b8, V, q, b9, aI int32
	var W, aJ, X, aK, ca, r, d, e, aL, aM, cb, cc, I, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, cd, aZ, ce, a0, cf, a1, u int32
	var v, j, w, cg, a2, ch, ci, cj, a3, ck, cl, cm, cn, g, a4, a5 int32
	var a6, a7, co, cp, cq, cr, cs, Y, a8, a9, ct, J, s, ba, K, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, L, bo, bp, bq int32
	var br, bs, bt, cu, cv, bu, cw, cx, cy, cz, x, bv, bw, bx, by, bz int32
	var cA, cB, Z, bA, bB, cC, cD, h, N, bC, bD, k, O, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, y, P, bM, bN, bO, B int32
	var cE int64
	_, _ = bV, b1
	aa = 0
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bQ = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cE
	if l3 == aa {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 6197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+104287, b)
	a = m.M
b:
	bO = m.G1
	Fn10080(m, bO+6179, 807, bO+2360)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto S
	}
	k = 0
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	bI = m.G1
	Fn10080(m, bI+6179, 814, bI+2360)
	a = m.M
	y = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		B = y
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		B = y
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		B = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = y
	goto d
T:
	b2 = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	i = b2
	goto y
U:
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	bW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[125])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if ae == T {
		goto T
	}
	bY = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	i = bY
	goto y
w:
	if l2 != 1 {
		goto R
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	f = D
	goto h
x:
	S = 0
	bR = m.G1
	bS = Fn10172(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bR+6197, S)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS < S {
		goto U
	}
	if l2 != 0 {
		f = l
		goto h
	}
	if l != 0 {
		f = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 6197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104833
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, C+104287, b+32)
	a = m.M
	goto b
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto x
c:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		y = bJ
		goto z
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	y = bL
	goto z
S:
	b3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[126])))
	n = m.Env.X_PyType_Lookup(m, ah, ai)
	a = m.M
	if n == 0 {
		goto X
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)+136))
	if aj != 0 {
		goto Y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		c = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	c = n
A:
	b5 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[127])))
	o = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if o == 0 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+136))
	if ap != 0 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = o
	ar = ao
ac:
	b7 = m.G21
	if ar == b7 {
		goto ad
	}
	z = p
	t = 0
	aw = b + 60
	ax = -2147483648
ae:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	A = Fn10092(m, z, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if t == ay {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	if A == aD {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	V = b8
af:
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	if q == 0 {
		goto ag
	}
	b9 = m.G5
	if q != b9 {
		goto ah
	}
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aI != 0 {
		V = aI
		goto af
	}
	W = 0
	r = W
	d = W
	e = W
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
aj:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	I = m.Env.PyObject_VectorcallMethod(m, cc, b+56, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	if I == aP {
		goto ak
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if e == aS {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if r == 0 {
		goto l
	}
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
	if d == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	cd = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[129])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if a0 != 0 {
		goto al
	}
	cf = m.Env.PyObject_Call(m, c, aZ, int32(0))
	a = m.M
	x = cf
G:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if x == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto c
	}
	bz = x
am:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto c
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		k = h
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		k = h
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		k = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	k = h
	goto e
n:
	h = 0
	goto a
X:
	cC = m.G4
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetObject(m, cD, ai)
	a = m.M
	goto n
Y:
	al = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, n, i, ah)
	a = m.M
	if al == 0 {
		goto n
	}
	c = al
	goto A
j:
	Z = 0
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		h = Z
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		h = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = Z
	goto a
Z:
	cA = m.G4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetObject(m, cB, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
aa:
	F = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, o, i, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	if F == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = F
	ar = b6
	goto ac
ad:
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
an:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto I
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	z = G
	t = U
	aw = b + 56
	ax = 1
	goto ae
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
ap:
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
aq:
	ca = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	d = ca
	e = X
	goto ai
al:
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+11065)
	a = m.M
	if cv != 0 {
		goto J
	}
	bu = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		x = bu
		goto G
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto J
	}
	cx = m.G1
	cy = m.G19
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+43629)
	a = m.M
J:
	x = 0
	goto G
ak:
	a1 = m.G1
	Fn10080(m, a1+6179, 815, a1+2360)
	a = m.M
	Fn10081(m, H, b+76, b+72, b+68)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	w = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if w == 0 {
		s = j
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if a2 != 0 {
		goto ar
	}
	ch = m.Env.PyObject_Call(m, c, w, int32(0))
	a = m.M
	g = ch
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if g == 0 {
		s = j
		goto o
	}
	co = m.G9
	if g == co {
		goto N
	}
	cp = m.G10
	if g == cp {
		goto N
	}
	cq = m.G5
	if g != cq {
		goto as
	}
N:
	cr = m.G9
	Y = base.B2i32(g == cr)
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if Y < 0 {
		s = j
		goto o
	}
	if Y != 0 {
		goto au
	}
	ct = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, ct, u, v, j)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	s = J
o:
	ba = *(*int32)(unsafe.Add(a, uint32(H)+92))
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = r
	if K == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if d == 0 {
		h = s
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		h = s
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = s
	goto a
au:
	if u == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if v == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bn = *(*int32)(unsafe.Add(a, uint32(H)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = r
	if L == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if d == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt == 0 {
		bz = d
		goto am
	}
	goto c
ar:
	ci = m.G1
	cj = m.Env.Py_EnterRecursiveCall(m, ci+11065)
	a = m.M
	if cj != 0 {
		goto P
	}
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, w, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a3 != 0 {
		g = a3
		goto K
	}
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck != 0 {
		goto P
	}
	cl = m.G1
	cm = m.G19
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+43629)
	a = m.M
P:
	g = 0
	goto K
as:
	cs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	Y = cs
	goto at
}
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, b4, aa, ab, au, av, b5, b6, aw, b7, N, ax, ac, ay, b8 int32
	var O, az, P, b9, ca, cb, Q, aA, aB, R, aC, aD, aE, z, l, cc int32
	var A, cd, f, ce, ad, cf, cg, ch, ci, aF, h, cj, ck, cl, cm, cn int32
	var ae, aG, aH, aI, aJ, co, af, cp, B, aK, aL, cq, cr, cs, aM, aN int32
	var ct, ag, cu, C, aO, aP, cv, cw, cx, aQ, i, cy, cz, ah, ai, aR int32
	var aS, aT, aU, s, n, aV, aW, cA, cB, o, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, j, cC, a8, cD, a9, cE, cF, e, ba, bb, bc int32
	var cG, aj, cH, D, bd, be, cI, cJ, cK, bf, k, cL, cM, ak, al, bg int32
	var bh, bi, bj, t, E, bk, bl, F, bm, bn, bo, bp, cN, cO, am, an int32
	var bq, br, bs, bt, bu, u, G, bv, g, bw, bx, by, bz, bA, bB, cP int32
	var cQ, cR, cS, bC, bD, ao, ap, aq, bE, bF, bG, bH, cT, bI, cU, bJ int32
	var cV, cW, v, cX, bK, cY, bL, cZ, c0, c, ar, bM, c1, c2, c3, bN int32
	var bO, bP, c4, S, as, bQ, H, T, at, U, bR, w, I, J, K, bS int32
	var bT, V, W, X, bU, bV, x, y, p, q, bW, bX, d, bY, r, Y int32
	var bZ, b0, Z, b1, b2, L int32
	var c5 int64
	_ = cb
	b3 = m.G0
	b = b3 - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	b4 = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	if l3 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa <= -1 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	if l2 != 1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	av = 0
	b5 = m.G1
	b6 = Fn10551(m, l3, l1+l2<<2, b+32, b+24|4, av, aa, b5+67081)
	a = m.M
	if b6 < av {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw != 0 {
		l = aw
		goto T
	}
	b7 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[131])))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		z = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
	z = N
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	l = z
T:
	cc = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[132])))
	cd = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != cd {
		goto U
	}
	ce = m.G5
	if l != ce {
		goto c
	}
i:
	aJ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[133])))
	af = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[134])))
	cp = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, co, af, cp)
	a = m.M
	if B == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		j = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aK + 1
	j = B
s:
	cC = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[135])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a9 == 0 {
		goto W
	}
	cE = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	e = cE
X:
	if e != 0 {
		goto Y
	}
	V = j
	W = 0
	X = 599
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		x = W
		y = X
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		x = W
		y = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	x = W
	y = X
d:
	if x == 0 {
		d = y
		goto a
	}
	p = x
	q = y
e:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		d = q
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = q
a:
	bY = m.G1
	Fn10448(m, bY+67049, d, bY+1987)
	a = m.M
	r = 0
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z == 0 {
		L = r
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		L = r
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b2
	if b2 != 0 {
		L = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = r
f:
	m.G0 = b + 48
	return L
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	aE = m.G1
	Fn10448(m, aE+67049, 595, aE+1987)
	a = m.M
	L = 0
	goto f
S:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 67081
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 104833
	b9 = m.G12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, P+104287, b)
	a = m.M
	goto b
q:
	if l2 != 1 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	b8 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[131])))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		z = O
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	z = O
	goto h
g:
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if I == 0 {
		x = J
		y = K
		goto d
	}
	V = I
	W = J
	X = K
	goto Z
u:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if bF == 0 {
		goto ab
	}
	cT = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[136])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bJ == 0 {
		goto ac
	}
	cV = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, f, bI)
	a = m.M
	v = cV
ad:
	if v != 0 {
		goto ae
	}
	d = 600
	goto a
w:
	bE = 0
	if ao == bE {
		x = ap
		y = aq
		goto d
	}
	w = ao
	I = bE
	J = ap
	K = aq
	goto g
af:
	aN = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[133])))
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[137])))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ag, cu)
	a = m.M
	if C == 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		i = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	i = C
x:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cz = m.G21
	if cy == cz {
		goto ah
	}
	s = i
	n = 0
	aV = b + 32 | 4
	aW = -2147483647
ai:
	cA = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	cB = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[138])))
	if o == 0 {
		a6 = s
		a7 = n
		goto aj
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
ak:
	aY = m.Env.PyObject_Vectorcall(m, s, aV, aW, o)
	a = m.M
	if n == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if aY != 0 {
		r = aY
		goto j
	}
	a5 = 0
	a6 = a5
	a7 = a5
aj:
	ao = a6
	ap = a7
	aq = 604
	goto w
A:
	if aI == 0 {
		goto af
	}
	goto i
c:
	aF = 598
	h = m.Env.PyObject_RichCompare(m, l, A, int32(2))
	a = m.M
	if h == 0 {
		d = aF
		goto a
	}
	cj = m.G9
	if h == cj {
		goto B
	}
	ck = m.G10
	if h == ck {
		goto B
	}
	cl = m.G5
	if h != cl {
		goto al
	}
B:
	cm = m.G9
	ae = base.B2i32(h == cm)
am:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if ae < 0 {
		d = aF
		goto a
	}
	aI = ae
	goto A
U:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cf = m.G29
	if ad == cf {
		goto c
	}
	cg = m.G28
	if ad != cg {
		goto an
	}
	if l == A {
		goto i
	}
	goto c
an:
	ch = m.G27
	if ad != ch {
		goto c
	}
	if l == A {
		goto i
	}
	ci = m.Env.PyUnicode_Equal(m, l, A)
	a = m.M
	aI = base.B2i32(ci != 0)
	goto A
al:
	cn = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ae = cn
	goto am
V:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto D
	}
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aL, cr)
	a = m.M
	if cs != 0 {
		goto ao
	}
	d = 599
	goto a
D:
	aM = Fn10451(m, af)
	a = m.M
	if aM != 0 {
		j = aM
		goto s
	}
	d = 599
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ag:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto E
	}
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aP, cw)
	a = m.M
	if cx != 0 {
		goto ap
	}
	d = 604
	goto a
E:
	aQ = Fn10451(m, ag)
	a = m.M
	if aQ != 0 {
		i = aQ
		goto x
	}
	d = 604
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	s = ah
	n = ai
	aV = b + 32
	aW = 2
	goto ai
W:
	cF = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	e = cF
	goto X
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bc = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[133])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[139])))
	cH = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cG, aj, cH)
	a = m.M
	if D == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		k = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd + 1
	k = D
H:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cM = m.G21
	if cL == cM {
		goto at
	}
	t = 0
	E = k
	bk = b + 36
	bl = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	F = Fn10443(m, E, bk, bl)
	a = m.M
	if t == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if F != 0 {
		goto av
	}
	p = e
	q = 599
	goto e
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto J
	}
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, be, cJ)
	a = m.M
	if cK != 0 {
		goto aw
	}
	p = e
	q = 599
	goto e
J:
	bf = Fn10451(m, aj)
	a = m.M
	if bf != 0 {
		k = bf
		goto H
	}
	p = e
	q = 599
	goto e
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
at:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bg + 1
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bh + 1
ay:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	t = al
	E = ak
	bk = b + 32
	bl = 2
	goto au
av:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G21
	if cN == cO {
		goto az
	}
	bu = b + 36
	u = 0
	G = e
	bv = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	g = Fn10443(m, G, bu, bv)
	a = m.M
	if u == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if g != 0 {
		goto aB
	}
	d = 599
	goto a
az:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bq + 1
aC:
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bu = b + 32
	u = an
	G = am
	bv = 2
	goto aA
aB:
	cP = m.G9
	if g == cP {
		goto O
	}
	cQ = m.G10
	if g == cQ {
		goto O
	}
	cR = m.G5
	if g != cR {
		goto aE
	}
O:
	cS = m.G9
	bF = base.B2i32(g == cS)
	goto u
aE:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bC <= bD {
		bF = bD
		goto u
	}
	ao = g
	ap = bC
	aq = 599
	goto w
ab:
	at = m.Env.PyList_New(m, int32(0))
	a = m.M
	if at != 0 {
		goto aF
	}
	d = 602
	goto a
ac:
	cW = m.Env.PyObject_GetAttr(m, f, bI)
	a = m.M
	v = cW
	goto ad
ae:
	cX = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[140])))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bL == 0 {
		goto aG
	}
	cZ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	c = cZ
aH:
	ar = 600
	bM = 0
	if c != 0 {
		goto aI
	}
	w = v
	I = 0
	J = bM
	K = ar
	goto g
aG:
	c0 = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	c = c0
	goto aH
aI:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G32
	if c1 != c2 {
		goto P
	}
	c3 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if c3 == 0 {
		goto P
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN <= 1073741823 {
		goto aJ
	}
	H = c
p:
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T == 0 {
		w = v
		I = H
		J = bM
		K = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = v
	r = T
	goto j
Q:
	if 1073741823 < as {
		H = S
		goto p
	}
	bQ = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		H = S
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = S
	goto p
P:
	bP = m.Env.PySequence_List(m, c)
	a = m.M
	if bP != 0 {
		goto aK
	}
	w = v
	I = 0
	J = c
	K = ar
	goto g
aJ:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	S = c
	as = bO
	goto Q
aK:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	S = bP
	as = c4
	goto Q
aF:
	U = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if U == 0 {
		p = at
		q = 602
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = f
	r = U
	goto j
}
func Fn11201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, ct, c, cu, ai, aj, aB, cv, cw, v, T, cx, cy, cz, U, aC int32
	var b, cA, aD, cB, aE, cC, V, cD, cE, cF, aF, aG, cG, h, aH, ak int32
	var cH, aI, aJ, cI, cJ, cK, aK, cL, aL, cM, N, aM, aN, cN, W, cO int32
	var aO, cP, cQ, w, aP, cR, cS, e, aQ, aR, cT, aS, cU, aT, cV, cW int32
	var x, al, cX, cY, f, aU, aV, cZ, c0, aW, aX, aY, aZ, a0, c1, c2 int32
	var c3, c4, am, c5, an, X, a1, i, O, c6, c7, t, c8, a2, c9, a3 int32
	var da, db, y, dc, dd, F, a4, a5, ao, G, a6, a7, a8, a9, ba, Y int32
	var bb, bc, de, bd, df, dg, j, be, dh, bf, bg, di, dj, dk, bh, dl int32
	var bi, dm, P, bj, bk, dn, Z, do, aa, dp, dq, z, bl, dr, ds, ab int32
	var bm, bn, dt, du, A, ap, dv, dw, g, bo, bp, bq, br, bs, dx, dy int32
	var bt, bu, bv, bw, bx, dz, dA, dB, dC, aq, dD, ar, ac, by, d, dE int32
	var bz, dF, bA, dG, dH, B, bB, dI, dJ, n, bC, bD, Q, dK, dL, u int32
	var dM, bE, dN, bF, dO, dP, C, bG, dQ, dR, H, bH, bI, as, I, bJ int32
	var bK, bL, bM, bN, ad, bO, bP, bQ, bR, bS, bT, at, au, av, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, R, ch, ae, af, ag, aw, ax, ay, az, ci, o int32
	var p, q, k, r, l, cj, J, K, L, ck, cl, D, E, cm, cn, co int32
	var cp, s, ah, cq, cr, cs, S int32
	var dS int64
	var dT, dU float64
	_, _ = cz, cF
	aA = 0
	ct = m.G0
	c = ct - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aA
	cu = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dS
	if l3 == aA {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 57988
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 104833
	cD = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, V+104287, c)
	a = m.M
b:
	cs = m.G1
	Fn11017(m, cs+57978, 370, cs+2551)
	a = m.M
	S = 0
e:
	m.G0 = c + 80
	return S
r:
	aH = 372
	ak = 0
	if h == ak {
		R = aH
		goto c
	}
	cH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[143])))
	if h != aI {
		goto T
	}
	N = 1
f:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if N == 0 {
		goto U
	}
	cO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[144])))
	if W == 0 {
		goto V
	}
	cP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	w = cP
W:
	aP = 374
	if w == 0 {
		R = aP
		goto c
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[145])))
	e = m.Env.PyNumber_Rshift(m, w, cS)
	a = m.M
	if e == 0 {
		bo = w
		bp = aP
		goto t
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
	cT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[144])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aT == 0 {
		goto X
	}
	cV = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	x = cV
Y:
	al = 375
	if x == 0 {
		b6 = al
		b7 = e
		goto v
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[146])))
	f = m.Env.PyNumber_Rshift(m, x, cY)
	a = m.M
	if f == 0 {
		b8 = x
		b9 = al
		ca = e
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = m.G28
	if cZ != c0 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aW&1 == 0 {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX <= 1073741823 {
		goto ab
	}
	i = f
i:
	O = 376
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[147])))
	t = Fn11131(m, e, c7, 28)
	a = m.M
	if t == 0 {
		bU = i
		bV = O
		bW = e
		goto y
	}
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[148])))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto ac
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, b, a2)
	a = m.M
	y = da
ad:
	if y == 0 {
		bX = t
		bY = i
		bZ = O
		b0 = e
		goto z
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[149])))
	F = Fn11131(m, y, dd, 12)
	a = m.M
	if F != 0 {
		goto ae
	}
	o = t
	p = y
	q = 0
	k = i
	r = O
	l = e
a:
	Fn10992(m, p)
	a = m.M
	Fn10992(m, o)
	a = m.M
	Fn10992(m, q)
	a = m.M
	cj = m.G1
	Fn11017(m, cj+57978, r, cj+2551)
	a = m.M
	if l == 0 {
		D = k
		E = ak
		goto j
	}
	J = k
	K = ak
	L = l
k:
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		D = J
		E = K
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		D = J
		E = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = J
	E = K
j:
	if D != 0 {
		goto af
	}
	s = E
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ah == 0 {
		S = s
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		S = s
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		S = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	S = s
	goto e
ag:
	cG = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	h = cG
	goto r
ah:
	if v == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
l:
	cA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[142])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aE == 0 {
		goto ag
	}
	cC = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	h = cC
	goto r
p:
	if l2 != 1 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	b = U
	goto l
q:
	cv = m.G1
	cw = Fn11118(m, l3, l1+l2<<2, c+64, c+76, l2, ai, cv+57988)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cw < 0 {
		goto ah
	}
	if l2 != 0 {
		b = v
		goto l
	}
	if v != 0 {
		b = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T + 57988
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T + 104833
	cx = m.G12
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, T+104287, c+32)
	a = m.M
	goto b
R:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aj
	goto q
A:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	s = co
	goto d
m:
	ci = 0
	o = aw
	p = ax
	q = ay
	k = ci
	r = az
	l = ci
	goto a
g:
	aw = ae
	ax = 0
	ay = af
	az = ag
	goto m
c:
	ch = 0
	ae = ch
	af = ch
	ag = R
	goto g
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = m.G28
	if aJ != cI {
		goto ak
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cJ&-6 != 8 {
		N = 0
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = base.B2i32(cM == 6)
	goto f
ak:
	cK = m.G29
	if aJ == cK {
		dT = *(*float64)(unsafe.Add(a, uint32(h)+8))
		N = base.F64_eq(dT, float64(6))
		goto f
	}
	aK = 0
	cL = m.Env.PyObject_RichCompare(m, h, aI, int32(2))
	a = m.M
	aL = Fn11116(m, cL)
	a = m.M
	if aK <= aL {
		N = aL
		goto f
	}
	aw = aK
	ax = h
	ay = 0
	az = aH
	goto m
B:
	o = cc
	p = cd
	q = ce
	k = 0
	r = cf
	l = cg
	goto a
w:
	cb = 0
	cc = b8
	cd = cb
	ce = cb
	cf = b9
	cg = ca
	goto B
v:
	b8 = 0
	b9 = b6
	ca = b7
	goto w
C:
	b5 = 0
	cc = b5
	cd = b2
	ce = b5
	cf = b3
	cg = b4
	goto B
z:
	b1 = 0
	o = bX
	p = b1
	q = b1
	k = bY
	r = bZ
	l = b0
	goto a
y:
	bX = 0
	bY = bU
	bZ = bV
	b0 = bW
	goto z
n:
	J = au
	K = at
	L = av
	goto k
D:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	at = bR
	au = bS
	av = bT
	goto n
al:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G28
	if dx != dy {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt&1 == 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if bu <= 1073741823 {
		goto ao
	}
	d = g
o:
	dE = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[144])))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bA == 0 {
		goto ap
	}
	dG = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, b, bz)
	a = m.M
	B = dG
aq:
	bB = 386
	if B == 0 {
		b6 = bB
		b7 = d
		goto v
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[145])))
	n = m.Env.PyNumber_Rshift(m, B, dJ)
	a = m.M
	if n == 0 {
		b2 = B
		b3 = bB
		b4 = d
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	Q = 387
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[150])))
	u = Fn11131(m, d, dL, 48)
	a = m.M
	if u == 0 {
		bU = n
		bV = Q
		bW = d
		goto y
	}
	dM = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[148])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bF == 0 {
		goto ar
	}
	dO = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, b, bE)
	a = m.M
	C = dO
as:
	if C != 0 {
		goto at
	}
	bG = 0
	o = bG
	p = bG
	q = u
	k = n
	r = Q
	l = d
	goto a
t:
	bq = 0
	aw = bq
	ax = bo
	ay = bq
	az = bp
	goto m
U:
	de = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[142])))
	if W == 0 {
		goto au
	}
	df = m.T0[W].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	j = df
av:
	be = 377
	if j == 0 {
		R = be
		goto c
	}
	dh = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[151])))
	if j != bf {
		goto aw
	}
	P = 1
h:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	dn = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[144])))
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if P == 0 {
		goto ax
	}
	if aa == 0 {
		goto ay
	}
	dp = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, b, Z)
	a = m.M
	z = dp
az:
	bl = 379
	if z == 0 {
		R = bl
		goto c
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[152])))
	ab = m.Env.PyNumber_Rshift(m, z, ds)
	a = m.M
	if ab != 0 {
		goto aA
	}
	ae = 0
	af = z
	ag = bl
	goto g
V:
	cQ = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	w = cQ
	goto W
X:
	cW = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	x = cW
	goto Y
H:
	if 1073741823 < an {
		i = X
		goto i
	}
	a1 = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		i = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = X
	goto i
I:
	if am == 0 {
		b2 = f
		b3 = al
		b4 = e
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	an = c5
	X = am
	goto H
Z:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[153])))
	c4 = m.Env.PyNumber_And(m, f, c3)
	a = m.M
	am = c4
	goto I
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aW&2 == 0 {
		a0 = aZ
		goto aB
	}
	a0 = 1073741824 - aZ
aB:
	c1 = m.Env.PyLong_FromLong(m, a0&4095)
	a = m.M
	am = c1
	goto I
ab:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	an = aY
	X = f
	goto H
ac:
	db = m.Env.PyObject_GetAttr(m, b, a2)
	a = m.M
	y = db
	goto ad
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	ao = 0
	G = Fn11132(m, t, F, ao)
	a = m.M
	if G == ao {
		o = t
		p = ao
		q = F
		k = i
		r = O
		l = e
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	ba = 0
	Y = Fn11132(m, G, i, ba)
	a = m.M
	if Y == 0 {
		o = ba
		p = G
		q = 0
		k = i
		r = O
		l = e
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		at = Y
		au = i
		av = e
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc == 0 {
		bQ = G
		bR = Y
		bS = i
		bT = e
		goto D
	}
	J = i
	K = Y
	L = e
	goto k
au:
	dg = m.Env.PyObject_GetAttr(m, b, bd)
	a = m.M
	j = dg
	goto av
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	di = m.G28
	if bg != di {
		goto aC
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dj&-6 != 8 {
		P = 0
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = base.B2i32(dm == 7)
	goto h
aC:
	dk = m.G29
	if bg == dk {
		dU = *(*float64)(unsafe.Add(a, uint32(j)+8))
		P = base.F64_eq(dU, float64(7))
		goto h
	}
	bh = 0
	dl = m.Env.PyObject_RichCompare(m, j, bf, int32(2))
	a = m.M
	bi = Fn11116(m, dl)
	a = m.M
	if bh <= bi {
		P = bi
		goto h
	}
	ae = bh
	af = j
	ag = be
	goto g
ax:
	if aa == 0 {
		goto aD
	}
	dt = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, b, Z)
	a = m.M
	A = dt
aE:
	ap = 385
	if A == 0 {
		R = ap
		goto c
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[146])))
	g = m.Env.PyNumber_Rshift(m, A, dw)
	a = m.M
	if g != 0 {
		goto al
	}
	bo = A
	bp = ap
	goto t
ay:
	dq = m.Env.PyObject_GetAttr(m, b, Z)
	a = m.M
	z = dq
	goto az
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		s = ab
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn == 0 {
		co = ab
		cp = z
		goto A
	}
	s = ab
	goto d
aD:
	du = m.Env.PyObject_GetAttr(m, b, Z)
	a = m.M
	A = du
	goto aE
M:
	if 1073741823 < ar {
		d = ac
		goto o
	}
	by = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		d = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = ac
	goto o
N:
	if aq != 0 {
		goto aF
	}
	ae = 0
	af = g
	ag = ap
	goto g
am:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[153])))
	dC = m.Env.PyNumber_And(m, g, dB)
	a = m.M
	aq = dC
	goto N
an:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bt&2 == 0 {
		bx = bw
		goto aG
	}
	bx = 1073741824 - bw
aG:
	dz = m.Env.PyLong_FromLong(m, bx&4095)
	a = m.M
	aq = dz
	goto N
ao:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	ar = bv
	ac = g
	goto M
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = dD
	ac = aq
	goto M
ap:
	dH = m.Env.PyObject_GetAttr(m, b, bz)
	a = m.M
	B = dH
	goto aq
ar:
	dP = m.Env.PyObject_GetAttr(m, b, bE)
	a = m.M
	C = dP
	goto as
at:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[154])))
	H = Fn11131(m, C, dR, 32)
	a = m.M
	if H == 0 {
		o = 0
		p = C
		q = u
		k = n
		r = Q
		l = d
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	as = 0
	I = Fn11132(m, u, H, as)
	a = m.M
	if I == as {
		o = H
		p = as
		q = u
		k = n
		r = Q
		l = d
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	bN = 0
	ad = Fn11132(m, I, n, bN)
	a = m.M
	if ad == 0 {
		o = 0
		p = I
		q = bN
		k = n
		r = Q
		l = d
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		at = ad
		au = n
		av = d
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		J = n
		K = ad
		L = d
		goto k
	}
	bQ = I
	bR = ad
	bS = n
	bT = d
	goto D
af:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(cm <= 1073741823) {
		s = E
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		s = E
		goto d
	}
	co = E
	cp = D
	goto A
}
func Fn12163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, ai, bD, z, aj, J, ak, K, al, L, bE, bF, N, am, O int32
	var an, A, bG, bH, bI, P, bJ, bK, ao, Q, R, ap, bL, aq, ar, S int32
	var k, l, bM, bN, bO, bP, as, at, T, U, bQ, V, bR, p, au, av int32
	var bS, bT, bU, aw, i, bV, ax, bW, ay, bX, bY, f, B, az, bZ, aA int32
	var b0, aB, b1, b2, g, aC, aD, b3, b4, q, aE, W, aF, aG, aH, b5 int32
	var b6, X, Y, aI, aJ, aK, aL, r, aM, n, aN, d, aO, aP, aQ, aR int32
	var aS, aT, b7, aU, b8, aV, b9, ca, h, aW, aX, cb, cc, aY, c, aZ int32
	var Z, a0, a1, a2, s, cd, a3, ce, cf, cg, aa, ch, ci, a4, cj, ck int32
	var a5, cl, C, ab, a6, a7, a8, a9, t, cm, ba, ac, ad, ae, cn, co int32
	var af, bb, cp, ag, cq, cr, bc, cs, ct, cu, cv, cw, cx, cy, cz, bd int32
	var cA, cB, be, cC, cD, cE, cF, cG, cH, bf, cI, cJ, cK, cL, bg, cM int32
	var cN, bh, ah, cO, cP, o, bi, e, bj, bk, bl, bm, D, bn, bo, u int32
	var bp, bq, br, bs, j, E, bt, bu, F, bv, bw, v, G, cQ, cR, cS int32
	var H, bx, by, I, bz, bA, bB, w int32
	var cT int64
	var cU, cV, x, y float64
	_, _ = bI, cS
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	cT = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	if l3 == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
		goto t
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto u
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 66021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21920
	bG = m.G12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+104287, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bB = m.G1
	Fn12032(m, bB+66002, 389, bB+2742)
	a = m.M
	w = 0
h:
	m.G0 = b + 80
	return w
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 66021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21920
	cQ = m.G12
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, G+104287, b+32)
	a = m.M
	goto f
H:
	v = k + 2
	goto e
I:
	v = k + 3
	goto e
i:
	at = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[157])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[158])))
	bR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, V, bR)
	a = m.M
	if p == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		i = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
	i = p
v:
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[159])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto K
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, i, ax)
	a = m.M
	f = bX
L:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto M
	}
	if 1073741823 < B {
		goto w
	}
	az = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bZ = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[160])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aB == 0 {
		goto N
	}
	b1 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, T, aA)
	a = m.M
	g = b1
O:
	if g != 0 {
		goto P
	}
	u = f
x:
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto d
	}
	br = u
Q:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
d:
	bs = m.G1
	Fn12032(m, bs+66002, 390, bs+2742)
	a = m.M
	j = 0
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		w = j
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		w = j
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		w = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = j
	goto h
y:
	ao = (2 - l2) & 3
	if ao == 0 {
		S = l2
		goto R
	}
	Q = l2
	R = b + 72 + l2<<2
	ap = ao
S:
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if bL == 0 {
		v = Q
		goto e
	}
	aq = Q + 1
	ar = ap + -1
	if ar != 0 {
		Q = aq
		R = R + 4
		ap = ar
		goto S
	}
	S = aq
R:
	if uint32(l2+1) < 3 {
		goto i
	}
	k = S
	l = b + 72 + S<<2
T:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if bM == 0 {
		v = k
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bN != 0 {
		goto U
	}
	v = k + 1
	goto e
E:
	P = 0
	bJ = m.G1
	bK = Fn12116(m, l3, aj, b+56, P, b+72, l2, z, bJ+66021, P)
	a = m.M
	if bK < P {
		goto f
	}
	goto y
t:
	if l2 != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto i
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = 0
	bE = m.G1
	bF = Fn12116(m, l3, aj, b+56, L, b+72, l2, z, bE+66021, L)
	a = m.M
	if bF < L {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto y
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto u
U:
	bO = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bO == 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bP == 0 {
		goto I
	}
	as = k + 4
	if as != 2 {
		k = as
		l = l + 16
		goto T
	}
	goto i
J:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto Z
	}
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, av, bT)
	a = m.M
	if bU == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aw = Fn12039(m, V)
	a = m.M
	if aw == 0 {
		goto d
	}
	i = aw
	goto v
K:
	bY = m.Env.PyObject_GetAttr(m, i, ax)
	a = m.M
	f = bY
	goto L
m:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if D == 0 {
		goto d
	}
	u = D
	goto x
a:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		j = e
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		j = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = e
	goto k
n:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bi + 1
	e = o
	goto a
o:
	cP = m.G10
	o = cP
	goto n
p:
	cO = m.G9
	if ah == 0 {
		o = cO
		goto n
	}
	goto o
c:
	bh = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if bh != 0 {
		e = bh
		goto a
	}
	D = c
	goto m
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = cM - cN
	goto p
M:
	if 1073741823 < B {
		goto d
	}
	bg = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto d
	}
	br = i
	goto Q
N:
	b2 = m.Env.PyObject_GetAttr(m, T, aA)
	a = m.M
	g = b2
	goto O
P:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aC + 1
ab:
	aD = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	q = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto q
	}
	W = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		aG = W
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF
ac:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if q == 0 {
		u = f
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = m.G21
	if b5 == b6 {
		goto ad
	}
	r = f
	aM = b + 60
	n = 0
	aN = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	d = Fn12026(m, r, aM, aN)
	a = m.M
	if n == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if d == 0 {
		goto d
	}
	b7 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[160])))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aV == 0 {
		goto af
	}
	b9 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, U, aU)
	a = m.M
	h = b9
ag:
	if h != 0 {
		goto ah
	}
	D = 0
	goto m
ad:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aI + 1
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	r = X
	aM = b + 56
	n = Y
	aN = 2
	goto ae
af:
	ca = m.Env.PyObject_GetAttr(m, U, aU)
	a = m.M
	h = ca
	goto ag
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW + 1
ak:
	aX = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aY = 0
	c = m.Env.PyObject_VectorcallMethod(m, cc, b+56, int32(-2147483646), aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto s
	}
	Z = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		a1 = Z
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0
al:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if c == 0 {
		D = aY
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G29
	if s != cd {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G29
	if a3 != ce {
		goto an
	}
	cU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cf = m.G9
	if base.F64_ne(cV, cU) != 0 {
		goto b
	}
	e = cf
	goto a
ao:
	ct = m.G27
	if s != ct {
		goto ap
	}
	cu = m.G9
	if d == c {
		e = cu
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G27
	if cv != cw {
		goto c
	}
	cx = m.G10
	cy = m.G9
	cz = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if cz != 0 {
		goto aq
	}
	bd = cx
ar:
	e = bd
	goto a
b:
	cs = m.G10
	e = cs
	goto a
am:
	cj = m.G28
	if s != cj {
		goto ao
	}
	ck = m.G9
	if d == c {
		e = ck
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G28
	if a5 != cl {
		goto as
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != ab {
		goto at
	}
	t = int32(uint32(C) >> 3)
au:
	cm = m.G9
	if t == 0 {
		o = cm
		goto n
	}
	if t == 1 {
		goto aa
	}
	ba = t<<2 + 8
	ac = t
	ad = d + ba
	ae = c + ba
av:
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	co = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = cn - co
	if uint32(ac) < 2 {
		ah = af
		goto p
	}
	bb = -4
	if af == 0 {
		ac = ac + -1
		ad = ad + bb
		ae = ae + bb
		goto av
	}
	ah = af
	goto p
an:
	cg = m.G28
	if a3 != cg {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = m.G9
	if base.F64_ne(x, base.F64_convert_i32_s(ch*(1-aa&3))) != 0 {
		goto b
	}
	e = ci
	goto a
aw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(x)<<1) {
		goto b
	}
	a4 = aa & 3
	if base.F64_ge(x, float64(0)) == 0 {
		goto ax
	}
	if 1 < uint32(a4) {
		goto b
	}
	if base.F64_lt(x, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ax:
	if a4 == 0 {
		goto b
	}
	if base.F64_gt(x, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
as:
	cp = m.G29
	if a5 != cp {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ag) {
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = m.G9
	if base.F64_ne(y, base.F64_convert_i32_s(cq*(1-ag&3))) != 0 {
		goto b
	}
	e = cr
	goto a
at:
	a6 = 3
	a7 = C & a6
	if a7 != ab&a6 {
		goto o
	}
	a8 = 3
	a9 = int32(uint32(C) >> (uint(a8) % 32))
	if base.B2i32(a9-int32(uint32(ab)>>(uint(a8)%32)) != 0)&base.B2i32(a7 != 1) != 0 {
		goto o
	}
	t = a9
	goto au
ay:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(y)<<1) {
		goto b
	}
	bc = ag & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto az
	}
	if 1 < uint32(bc) {
		goto b
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
az:
	if bc == 0 {
		goto b
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ap:
	cA = m.G35
	if s != cA {
		goto aA
	}
	cB = m.G9
	if d == c {
		e = cB
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G35
	if be != cC {
		goto aB
	}
	cD = Fn12164(m, d, c)
	a = m.M
	e = cD
	goto a
aq:
	bd = cy
	goto ar
aA:
	cG = m.G36
	if s != cG {
		goto c
	}
	cH = m.G9
	if d == c {
		e = cH
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G36
	if bf != cI {
		goto aC
	}
	cJ = Fn12166(m, d, c)
	a = m.M
	e = cJ
	goto a
aB:
	cE = m.G36
	if be != cE {
		goto c
	}
	cF = Fn12165(m, d, c)
	a = m.M
	e = cF
	goto a
aC:
	cK = m.G35
	if bf != cK {
		goto c
	}
	cL = Fn12167(m, d, c)
	a = m.M
	e = cL
	goto a
}
