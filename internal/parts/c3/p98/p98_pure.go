//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p97"
	"unsafe"
)

func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68608
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+102398, b)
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
	Fn2729(m, bL+68582, 2250, bL+2572)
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
	dh = m.G28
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
	cv = Fn2834(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+68608, ak)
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
	br = j + 5666
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2729(m, ca+68582, 2291, ca+2572)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2745(m, av)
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
func Fn2906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68697
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+102398, b)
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
	Fn2729(m, bL+68671, 2318, bL+2572)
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
	dh = m.G28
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
	cv = Fn2834(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+68697, ak)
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
	br = j + 5666
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2729(m, ca+68671, 2358, ca+2572)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2745(m, av)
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
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69528
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+102398, b)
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
	Fn2729(m, bL+69502, 2385, bL+2572)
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
	dh = m.G28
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
	cv = Fn2834(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+69528, ak)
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
	br = j + 5666
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2729(m, ca+69502, 2425, ca+2572)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2745(m, av)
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
func Fn2982(m *base.Module, l0 int32) int32 {
	a := m.M
	var bP, f, bQ, ax, bR, bS, bT, ay, az, B, C, aA, aB, aC, aD, aE int32
	var aF, R, bU, bV, bW, bX, S, aG, T, aH, bY, aI, U, bZ, V, b0 int32
	var aJ, W, aK, aL, X, aM, aN, Y, D, Z, aa, aO, b1, aP, aQ, E int32
	var b2, F, b3, aR, g, h, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, ab, cD, cE, cF, cG, ac, cH int32
	var cI, aS, cJ, cK, aT, aU, ad, cL, cM, cN, cO, ae, cP, cQ, cR, cS int32
	var n, aV, cT, cU, cV, G, aW, aX, aY, aZ, o, d, b, cW, cX, cY int32
	var cZ, c0, w, x, c1, H, a0, c2, I, af, y, ag, ah, ai, c3, c4 int32
	var c5, c6, c7, a1, a2, aj, a3, c8, J, a4, j, ak, p, a5, i, a6 int32
	var a7, al, a8, a9, ba, bb, bc, bd, c9, da, be, bf, bg, u, c, v int32
	var K, bh, bi, bj, bk, bl, bm, db, q, L, bn, bo, dc, k, bp, dd int32
	var N, am, z, an, ao, ap, de, bq, br, A, aq, df, ar, bs, bt, bu int32
	var r, dg, dh, bv, as, at, di, l, O, au, P, bw, bx, av, s, by int32
	var bz, bA, bB, bC, dj, dk, bD, dl, bE, bF, e, dm, dn, bG, t, do int32
	var bH, bI, bJ, bK, bL, dp, Q, dq, bM, bN, dr, ds, bO, aw int32
	var dt, du, dv, dw, dx int64
	_, _, _ = bY, da, do
	bP = m.G0
	f = bP - 240
	m.G0 = f
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[11])))
	if ax == 0 {
		goto u
	}
	if ax != l0 {
		goto v
	}
	aw = 0
m:
	m.G0 = f + 240
	return aw
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ay {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay + 1
w:
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11]))) = l0
	B = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[12]))) = B
	C = 0
	if B == C {
		o = C
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
x:
	aB = m.G1
	aC = m.Env.PyImport_AddModuleRef(m, aB+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[13]))) = aC
	if aC == 0 {
		o = C
		goto e
	}
	aD = m.G1
	aE = m.Env.PyImport_AddModuleRef(m, aD+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14]))) = aE
	if aE == 0 {
		o = C
		goto e
	}
	aF = 0
	R = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	bW = m.Env.PyObject_SetAttrString(m, bU, R+82552, bV)
	a = m.M
	if bW < aF {
		o = aF
		goto e
	}
	bX = m.G7
	S = *(*int32)(unsafe.Add(a, uint32(bX)))
	if S&-65536 == 51314688 {
		goto y
	}
	aG = 16
	*(*int32)(unsafe.Add(a, uint32(f+aG))) = int32(uint32(S) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+20))) = int32(uint32(S)>>(uint(aG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f))) = 64424509443
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T + 39774
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T + 45249
	aH = f + 32
	bY = m.Env.PyOS_snprintf(m, aH, int32(200), T+66868, f)
	a = m.M
	aI = 1
	U = 0
	bZ = m.Env.PyErr_WarnEx(m, U, aH, aI)
	a = m.M
	if bZ < U {
		d = U
		b = aI
		goto a
	}
y:
	V = 0
	b0 = m.G1
	aJ = m.Env.PyTuple_New(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[15]))) = aJ
	if aJ == V {
		o = V
		goto e
	}
	W = 0
	aK = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, aK+102944, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[16]))) = aL
	if aL == W {
		o = W
		goto e
	}
	X = 0
	aM = m.G1
	aN = m.Env.PyUnicode_FromStringAndSize(m, aM+102944, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17]))) = aN
	if aN == X {
		d = X
		b = 1
		goto a
	}
	Y = 0
	D = Y
	Z = Y
	aa = Y
z:
	aO = m.G1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+290128+D))))
	aP = b1 & 31
	aQ = 0
	E = m.Env.PyUnicode_DecodeUTF8(m, aO+290176+Z, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	if E == aQ {
		F = E
		goto n
	}
	if uint32(aa) < 2 {
		F = E
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, f+32)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	F = b2
n:
	if F == 0 {
		goto A
	}
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b3+888948+D+24))) = F
	aR = aa + 1
	if aR != 11 {
		D = D + 4
		Z = Z + aP
		aa = aR
		goto z
	}
	g = 1
	h = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[18])))
	b6 = m.Env.PyObject_Hash(m, b5)
	a = m.M
	if b6 == -1 {
		d = h
		b = g
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[19])))
	b9 = m.Env.PyObject_Hash(m, b8)
	a = m.M
	if b9 == -1 {
		d = h
		b = g
		goto a
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[20])))
	cc = m.Env.PyObject_Hash(m, cb)
	a = m.M
	if cc == -1 {
		d = h
		b = g
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[21])))
	cf = m.Env.PyObject_Hash(m, ce)
	a = m.M
	if cf == -1 {
		d = h
		b = g
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[22])))
	ci = m.Env.PyObject_Hash(m, ch)
	a = m.M
	if ci == -1 {
		d = h
		b = g
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[23])))
	cl = m.Env.PyObject_Hash(m, ck)
	a = m.M
	if cl == -1 {
		d = h
		b = g
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[24])))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		d = h
		b = g
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[25])))
	cr = m.Env.PyObject_Hash(m, cq)
	a = m.M
	if cr == -1 {
		d = h
		b = g
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[26])))
	cu = m.Env.PyObject_Hash(m, ct)
	a = m.M
	if cu == -1 {
		d = h
		b = g
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[27])))
	cx = m.Env.PyObject_Hash(m, cw)
	a = m.M
	if cx == -1 {
		d = h
		b = g
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[28])))
	cA = m.Env.PyObject_Hash(m, cz)
	a = m.M
	if cA == -1 {
		d = h
		b = g
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[29])))
	if cC == 0 {
		goto B
	}
	ab = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[11])))
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	cG = m.Env.PyObject_SetAttr(m, cD, cE, cF)
	a = m.M
	if cG < 0 {
		goto f
	}
B:
	ac = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ac == 0 {
		goto f
	}
	cH = m.G1
	cI = m.Env.PyDict_GetItemString(m, ac, cH+39774)
	a = m.M
	if cI != 0 {
		goto C
	}
	aS = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	cK = m.Env.PyDict_SetItemString(m, ac, aS+39774, cJ)
	a = m.M
	if cK < 0 {
		goto f
	}
C:
	aT = 4
	aU = 1
	ad = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[26])))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18])))
	cO = m.Env.PyDict_SetItem(m, cL, cM, cN)
	a = m.M
	if cO < 0 {
		d = aU
		b = aT
		goto a
	}
	ae = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18])))
	cS = m.Env.PyDict_SetItem(m, cP, cQ, cR)
	a = m.M
	if cS < 0 {
		d = aU
		b = aT
		goto a
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		goto f
	}
	aV = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
	cU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
	cV = m.Env.PyDict_SetItem(m, cT, cU, n)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if cV < 0 {
		goto D
	}
	if 1073741823 < G {
		goto c
	}
	aW = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[11])))
	if ds != 0 {
		goto E
	}
	bO = -1
F:
	aw = bO
	goto m
v:
	bR = m.G1
	bS = m.G6
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.Env.PyErr_SetString(m, bT, bR+99914)
	a = m.M
	aw = -1
	goto m
a:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[11])))
	if cX == 0 {
		goto G
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[12])))
	if d^1|base.B2i32(cZ == 0) != 0 {
		goto d
	}
	c0 = m.G1
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[30])))
	if x == 0 {
		goto g
	}
	c1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[31])))
	if H < 1 {
		goto o
	}
	a0 = H + -1
	c2 = *(*int32)(unsafe.Add(a, uint32(x+a0<<3)+4))
	if c2 < b {
		goto g
	}
	if H == 1 {
		goto o
	}
	I = 0
	af = a0
H:
	y = int32(uint32(af-I)>>1) + I
	ag = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+4))
	if b < ag {
		ah = I
		ai = y
		goto I
	}
	if b <= ag {
		aj = y
		goto J
	}
	ah = y + 1
	ai = af
I:
	if ah < ai {
		I = ah
		af = ai
		goto H
	}
	a1 = y
	a2 = ag
K:
	aj = a1 + base.B2i32(a2 < b)
J:
	if H <= aj {
		goto g
	}
	a3 = x + aj<<3
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if c8 != b {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		e = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
	e = J
b:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[12])))
	bG = 0
	t = m.Env.PyFrame_New(m, w, e, dn, bG)
	a = m.M
	if t == bG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b
	do = m.Env.PyTraceBack_Here(m, t)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if t == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto d
	}
	bL = t
M:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
d:
	dp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[11])))
	if Q == 0 {
		goto c
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[11]))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
A:
	d = 0
	b = 1
	goto a
e:
	d = o
	b = 1
	goto a
f:
	o = 1
	goto e
D:
	aX = 1
	if 1073741823 < G {
		d = aX
		b = aX
		goto a
	}
	aY = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	aZ = 1
	if aY != 0 {
		d = aZ
		b = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = ak
	if j == ak {
		goto N
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
O:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
q:
	a7 = m.G1
	al = m.Env.PyCode_NewEmpty(m, a7+2024, a7+39769, b)
	a = m.M
	if al != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if i == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd == 0 {
		bL = i
		goto M
	}
	goto d
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a1 = 0
	a2 = c7
	goto K
G:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		goto c
	}
	c4 = m.G1
	c5 = m.G3
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+39769)
	a = m.M
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = j
	if K == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	db = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[30])))
	if q != 0 {
		goto Q
	}
	L = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if L == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[30]))) = L
	*(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[31]))) = 274877906945
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
	e = c
	goto b
N:
	be = 0
	bf = m.G1
	bg = m.Env.PyCode_NewEmpty(m, bf+2024, bf+39769, b)
	a = m.M
	if bg == be {
		goto d
	}
	u = be
	c = bg
	v = ak
	goto h
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if c9 == i {
		u = i
		c = al
		v = p
		goto h
	}
	da = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	u = i
	c = al
	v = p
	goto h
Q:
	dc = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[31])))
	if k < 1 {
		goto t
	}
	bp = k + -1
	dd = *(*int32)(unsafe.Add(a, uint32(q+bp<<3)+4))
	if dd < b {
		r = k
		goto l
	}
	if k == 1 {
		goto t
	}
	N = 0
	am = bp
R:
	z = int32(uint32(am-N)>>1) + N
	an = *(*int32)(unsafe.Add(a, uint32(q+z<<3)+4))
	if b < an {
		ao = N
		ap = z
		goto S
	}
	if b <= an {
		A = z
		goto T
	}
	ao = z + 1
	ap = am
S:
	if ao < ap {
		N = ao
		am = ap
		goto R
	}
	bq = z
	br = an
U:
	A = bq + base.B2i32(br < b)
T:
	if k <= A {
		r = A
		goto l
	}
	aq = q + A<<3
	df = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if df != b {
		r = A
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
V:
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bt {
		e = c
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu
	if bu != 0 {
		e = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = c
	goto b
l:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	if k != dh {
		l = k
		O = q
		goto W
	}
	bv = k + 64
	as = m.Env.PyMem_Realloc(m, q, bv<<3)
	a = m.M
	if as == 0 {
		e = c
		goto b
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32]))) = bv
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30]))) = as
	di = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	l = di
	O = as
W:
	if l <= r {
		bD = l
		goto X
	}
	au = (l - r) & 3
	if au == 0 {
		av = l
		goto Y
	}
	P = l<<3 + O + -8
	bw = au
Z:
	dt = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P+8))) = dt
	bx = bw + -1
	if bx != 0 {
		P = P + -8
		bw = bx
		goto Z
	}
	av = l - au
Y:
	if 4294967292 < uint32(r-l) {
		goto aa
	}
	s = av<<3 + O + -32
	by = av
ab:
	bz = s + 24
	du = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(s+32))) = du
	bA = s + 16
	dv = *(*int64)(unsafe.Add(a, uint32(bA)))
	bB = s + 8
	dw = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = dw
	*(*int64)(unsafe.Add(a, uint32(bz))) = dv
	dx = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = dx
	bC = by + -4
	if r < bC {
		s = s + -32
		by = bC
		goto ab
	}
aa:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[31])))
	bD = dk
X:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[31]))) = bD + 1
	bE = O + r<<3
	*(*int32)(unsafe.Add(a, uint32(bE))) = c
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = b
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
	e = c
	goto b
t:
	de = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = 0
	br = de
	goto U
E:
	bO = 0
	goto F
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 46873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, E+102398, b)
	a = m.M
b:
	bM = m.G1
	Fn3449(m, bM+46861, 107, bM+2393)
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
	Fn3449(m, bJ+46861, 109, bJ+2393)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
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
	bQ = Fn3504(m, l3, l1+l2<<2, b+56, b+52, l2, R, bP+46873)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 46873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+102398, b+32)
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
	ai = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[35])))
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
	an = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[36])))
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
	b5 = m.G28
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
	z = Fn3463(m, y, aw, ax)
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[38])))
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
	ct = m.Env.Py_EnterRecursiveCall(m, cs+10679)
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
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+42561)
	a = m.M
I:
	x = 0
	goto F
aj:
	a0 = m.G1
	Fn3449(m, a0+46861, 110, a0+2393)
	a = m.M
	Fn3450(m, A, b+76, b+72, b+68)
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
	cm = m.G23
	if g == cm {
		goto M
	}
	cn = m.G24
	if g == cn {
		goto M
	}
	co = m.G5
	if g != co {
		goto aq
	}
M:
	cp = m.G23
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
	Fn3502(m, cr, u, v, j)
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
	ch = m.Env.Py_EnterRecursiveCall(m, cg+10679)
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
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+42561)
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
func Fn3997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cM = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I + 32049
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I + 102944
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, I+102398, b+144)
	a = m.M
a:
	au = m.G1
	Fn3936(m, au+32006, 15, au+2554)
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
	Fn3936(m, bB+32006, 16, bB+2554)
	a = m.M
	f = 0
	goto b
f:
	D = 0
	goto v
g:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G28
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
	ac = Fn3935(m, k, K, J)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 46047
	bX = m.G18
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aE+55644, b)
	a = m.M
L:
	v = 17
	w = 0
c:
	bs = m.G1
	Fn3936(m, bs+32006, v, bs+2554)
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
	Fn3936(m, at+32006, 16, at+2554)
	a = m.M
	f = o
	goto b
N:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto O
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ar, bT)
	a = m.M
	if bU == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	as = Fn3943(m, Z)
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[40])))
	Y = b + 204
	x = Fn3935(m, bM, Y, -2147483647)
	a = m.M
	if x == o {
		goto M
	}
	an = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	Z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[42])))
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
	bH = Fn3991(m, l3, l1+l2<<2, b+200, b+196, l2, W, bG+32049)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F + 32049
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = F + 102944
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+102398, b+176)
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
	aH = Fn3998(m, L, c)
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
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetString(m, b3, b1+59857)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + 48261
	b5 = m.G18
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aJ+55644, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 46047
	ca = m.G18
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aM+55644, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO + 38302
	ci = m.G18
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, aO+55644, b+96)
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
	Fn4000(m, r, b+220, b+216, b+212)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto ae
	}
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9 + 46047
	cy = m.G18
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, a9+55644, b+64)
	a = m.M
B:
	Fn4001(m, r, t, aj, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn3919(m, cJ)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bp
	cK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn3919(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	cL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn3919(m, cL)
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 66496
		ce = m.G4
		cf = *(*int32)(unsafe.Add(a, uint32(ce)))
		cg = m.Env.PyErr_Format(m, cf, aN+102649, b+48)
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
	cn = m.G28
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
	q = Fn3935(m, B, aV, aU)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + 46047
	co = m.G18
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a0+55644, b+112)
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
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1 + 62614
		cs = m.G4
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		cu = m.Env.PyErr_Format(m, ct, a1+102649, b+128)
		a = m.M
		goto D
	}
	cv = m.Env.PySet_Discard(m, P, c)
	a = m.M
	if -1 < cv {
		goto am
	}
	cw = Fn3999(m, P, c)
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 62614
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, ba+102649, b+80)
		a = m.M
		goto B
	}
	cF = m.Env.PySet_Discard(m, Q, c)
	a = m.M
	if -1 < cF {
		goto aq
	}
	cG = Fn3999(m, Q, c)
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
func Fn5421(m *base.Module, l0 int32) int32 {
	a := m.M
	var bP, f, bQ, ax, bR, bS, bT, ay, az, B, C, aA, aB, aC, aD, aE int32
	var aF, R, bU, bV, bW, bX, S, aG, T, aH, bY, aI, U, bZ, V, b0 int32
	var aJ, W, aK, aL, X, aM, aN, Y, D, Z, aa, aO, b1, aP, aQ, E int32
	var b2, F, b3, aR, g, h, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, ab, cD, cE, cF, cG, ac, cH int32
	var cI, aS, cJ, cK, aT, aU, ad, cL, cM, cN, cO, ae, cP, cQ, cR, cS int32
	var n, aV, cT, cU, cV, G, aW, aX, aY, aZ, o, d, b, cW, cX, cY int32
	var cZ, c0, w, x, c1, H, a0, c2, I, af, y, ag, ah, ai, c3, c4 int32
	var c5, c6, c7, a1, a2, aj, a3, c8, J, a4, j, ak, p, a5, i, a6 int32
	var a7, al, a8, a9, ba, bb, bc, bd, c9, da, be, bf, bg, u, c, v int32
	var K, bh, bi, bj, bk, bl, bm, db, q, L, bn, bo, dc, k, bp, dd int32
	var N, am, z, an, ao, ap, de, bq, br, A, aq, df, ar, bs, bt, bu int32
	var r, dg, dh, bv, as, at, di, l, O, au, P, bw, bx, av, s, by int32
	var bz, bA, bB, bC, dj, dk, bD, dl, bE, bF, e, dm, dn, bG, t, do int32
	var bH, bI, bJ, bK, bL, dp, Q, dq, bM, bN, dr, ds, bO, aw int32
	var dt, du, dv, dw, dx int64
	_, _, _ = bY, da, do
	bP = m.G0
	f = bP - 240
	m.G0 = f
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	if ax == 0 {
		goto u
	}
	if ax != l0 {
		goto v
	}
	aw = 0
m:
	m.G0 = f + 240
	return aw
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ay {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay + 1
w:
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[43]))) = l0
	B = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44]))) = B
	C = 0
	if B == C {
		o = C
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
x:
	aB = m.G1
	aC = m.Env.PyImport_AddModuleRef(m, aB+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45]))) = aC
	if aC == 0 {
		o = C
		goto e
	}
	aD = m.G1
	aE = m.Env.PyImport_AddModuleRef(m, aD+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[46]))) = aE
	if aE == 0 {
		o = C
		goto e
	}
	aF = 0
	R = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[43])))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	bW = m.Env.PyObject_SetAttrString(m, bU, R+82552, bV)
	a = m.M
	if bW < aF {
		o = aF
		goto e
	}
	bX = m.G7
	S = *(*int32)(unsafe.Add(a, uint32(bX)))
	if S&-65536 == 51314688 {
		goto y
	}
	aG = 16
	*(*int32)(unsafe.Add(a, uint32(f+aG))) = int32(uint32(S) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+20))) = int32(uint32(S)>>(uint(aG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f))) = 64424509443
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T + 39805
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T + 45249
	aH = f + 32
	bY = m.Env.PyOS_snprintf(m, aH, int32(200), T+66868, f)
	a = m.M
	aI = 1
	U = 0
	bZ = m.Env.PyErr_WarnEx(m, U, aH, aI)
	a = m.M
	if bZ < U {
		d = U
		b = aI
		goto a
	}
y:
	V = 0
	b0 = m.G1
	aJ = m.Env.PyTuple_New(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[47]))) = aJ
	if aJ == V {
		o = V
		goto e
	}
	W = 0
	aK = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, aK+102944, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[48]))) = aL
	if aL == W {
		o = W
		goto e
	}
	X = 0
	aM = m.G1
	aN = m.Env.PyUnicode_FromStringAndSize(m, aM+102944, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[49]))) = aN
	if aN == X {
		d = X
		b = 1
		goto a
	}
	Y = 0
	D = Y
	Z = Y
	aa = Y
z:
	aO = m.G1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+421024+D))))
	aP = b1 & 31
	aQ = 0
	E = m.Env.PyUnicode_DecodeUTF8(m, aO+421072+Z, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	if E == aQ {
		F = E
		goto n
	}
	if uint32(aa) < 2 {
		F = E
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, f+32)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	F = b2
n:
	if F == 0 {
		goto A
	}
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b3+910948+D+24))) = F
	aR = aa + 1
	if aR != 11 {
		D = D + 4
		Z = Z + aP
		aa = aR
		goto z
	}
	g = 1
	h = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[50])))
	b6 = m.Env.PyObject_Hash(m, b5)
	a = m.M
	if b6 == -1 {
		d = h
		b = g
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[51])))
	b9 = m.Env.PyObject_Hash(m, b8)
	a = m.M
	if b9 == -1 {
		d = h
		b = g
		goto a
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[52])))
	cc = m.Env.PyObject_Hash(m, cb)
	a = m.M
	if cc == -1 {
		d = h
		b = g
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[53])))
	cf = m.Env.PyObject_Hash(m, ce)
	a = m.M
	if cf == -1 {
		d = h
		b = g
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[54])))
	ci = m.Env.PyObject_Hash(m, ch)
	a = m.M
	if ci == -1 {
		d = h
		b = g
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[55])))
	cl = m.Env.PyObject_Hash(m, ck)
	a = m.M
	if cl == -1 {
		d = h
		b = g
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[56])))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		d = h
		b = g
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[57])))
	cr = m.Env.PyObject_Hash(m, cq)
	a = m.M
	if cr == -1 {
		d = h
		b = g
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[58])))
	cu = m.Env.PyObject_Hash(m, ct)
	a = m.M
	if cu == -1 {
		d = h
		b = g
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[59])))
	cx = m.Env.PyObject_Hash(m, cw)
	a = m.M
	if cx == -1 {
		d = h
		b = g
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[60])))
	cA = m.Env.PyObject_Hash(m, cz)
	a = m.M
	if cA == -1 {
		d = h
		b = g
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[61])))
	if cC == 0 {
		goto B
	}
	ab = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55])))
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	cG = m.Env.PyObject_SetAttr(m, cD, cE, cF)
	a = m.M
	if cG < 0 {
		goto f
	}
B:
	ac = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ac == 0 {
		goto f
	}
	cH = m.G1
	cI = m.Env.PyDict_GetItemString(m, ac, cH+39805)
	a = m.M
	if cI != 0 {
		goto C
	}
	aS = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[43])))
	cK = m.Env.PyDict_SetItemString(m, ac, aS+39805, cJ)
	a = m.M
	if cK < 0 {
		goto f
	}
C:
	aT = 4
	aU = 1
	ad = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[50])))
	cO = m.Env.PyDict_SetItem(m, cL, cM, cN)
	a = m.M
	if cO < 0 {
		d = aU
		b = aT
		goto a
	}
	ae = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	cS = m.Env.PyDict_SetItem(m, cP, cQ, cR)
	a = m.M
	if cS < 0 {
		d = aU
		b = aT
		goto a
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		goto f
	}
	aV = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[44])))
	cU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[57])))
	cV = m.Env.PyDict_SetItem(m, cT, cU, n)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if cV < 0 {
		goto D
	}
	if 1073741823 < G {
		goto c
	}
	aW = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[43])))
	if ds != 0 {
		goto E
	}
	bO = -1
F:
	aw = bO
	goto m
v:
	bR = m.G1
	bS = m.G6
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.Env.PyErr_SetString(m, bT, bR+99914)
	a = m.M
	aw = -1
	goto m
a:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[43])))
	if cX == 0 {
		goto G
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[44])))
	if d^1|base.B2i32(cZ == 0) != 0 {
		goto d
	}
	c0 = m.G1
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[62])))
	if x == 0 {
		goto g
	}
	c1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[63])))
	if H < 1 {
		goto o
	}
	a0 = H + -1
	c2 = *(*int32)(unsafe.Add(a, uint32(x+a0<<3)+4))
	if c2 < b {
		goto g
	}
	if H == 1 {
		goto o
	}
	I = 0
	af = a0
H:
	y = int32(uint32(af-I)>>1) + I
	ag = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+4))
	if b < ag {
		ah = I
		ai = y
		goto I
	}
	if b <= ag {
		aj = y
		goto J
	}
	ah = y + 1
	ai = af
I:
	if ah < ai {
		I = ah
		af = ai
		goto H
	}
	a1 = y
	a2 = ag
K:
	aj = a1 + base.B2i32(a2 < b)
J:
	if H <= aj {
		goto g
	}
	a3 = x + aj<<3
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if c8 != b {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		e = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
	e = J
b:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[44])))
	bG = 0
	t = m.Env.PyFrame_New(m, w, e, dn, bG)
	a = m.M
	if t == bG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b
	do = m.Env.PyTraceBack_Here(m, t)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if t == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto d
	}
	bL = t
M:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
d:
	dp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[43])))
	if Q == 0 {
		goto c
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[43]))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
A:
	d = 0
	b = 1
	goto a
e:
	d = o
	b = 1
	goto a
f:
	o = 1
	goto e
D:
	aX = 1
	if 1073741823 < G {
		d = aX
		b = aX
		goto a
	}
	aY = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	aZ = 1
	if aY != 0 {
		d = aZ
		b = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = ak
	if j == ak {
		goto N
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
O:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
q:
	a7 = m.G1
	al = m.Env.PyCode_NewEmpty(m, a7+2060, a7+39800, b)
	a = m.M
	if al != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if i == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd == 0 {
		bL = i
		goto M
	}
	goto d
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a1 = 0
	a2 = c7
	goto K
G:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		goto c
	}
	c4 = m.G1
	c5 = m.G3
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+39800)
	a = m.M
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = j
	if K == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	db = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[62])))
	if q != 0 {
		goto Q
	}
	L = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if L == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[62]))) = L
	*(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[63]))) = 274877906945
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
	e = c
	goto b
N:
	be = 0
	bf = m.G1
	bg = m.Env.PyCode_NewEmpty(m, bf+2060, bf+39800, b)
	a = m.M
	if bg == be {
		goto d
	}
	u = be
	c = bg
	v = ak
	goto h
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if c9 == i {
		u = i
		c = al
		v = p
		goto h
	}
	da = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	u = i
	c = al
	v = p
	goto h
Q:
	dc = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[63])))
	if k < 1 {
		goto t
	}
	bp = k + -1
	dd = *(*int32)(unsafe.Add(a, uint32(q+bp<<3)+4))
	if dd < b {
		r = k
		goto l
	}
	if k == 1 {
		goto t
	}
	N = 0
	am = bp
R:
	z = int32(uint32(am-N)>>1) + N
	an = *(*int32)(unsafe.Add(a, uint32(q+z<<3)+4))
	if b < an {
		ao = N
		ap = z
		goto S
	}
	if b <= an {
		A = z
		goto T
	}
	ao = z + 1
	ap = am
S:
	if ao < ap {
		N = ao
		am = ap
		goto R
	}
	bq = z
	br = an
U:
	A = bq + base.B2i32(br < b)
T:
	if k <= A {
		r = A
		goto l
	}
	aq = q + A<<3
	df = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if df != b {
		r = A
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
V:
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bt {
		e = c
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu
	if bu != 0 {
		e = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = c
	goto b
l:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[64])))
	if k != dh {
		l = k
		O = q
		goto W
	}
	bv = k + 64
	as = m.Env.PyMem_Realloc(m, q, bv<<3)
	a = m.M
	if as == 0 {
		e = c
		goto b
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[64]))) = bv
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[62]))) = as
	di = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	l = di
	O = as
W:
	if l <= r {
		bD = l
		goto X
	}
	au = (l - r) & 3
	if au == 0 {
		av = l
		goto Y
	}
	P = l<<3 + O + -8
	bw = au
Z:
	dt = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P+8))) = dt
	bx = bw + -1
	if bx != 0 {
		P = P + -8
		bw = bx
		goto Z
	}
	av = l - au
Y:
	if 4294967292 < uint32(r-l) {
		goto aa
	}
	s = av<<3 + O + -32
	by = av
ab:
	bz = s + 24
	du = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(s+32))) = du
	bA = s + 16
	dv = *(*int64)(unsafe.Add(a, uint32(bA)))
	bB = s + 8
	dw = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = dw
	*(*int64)(unsafe.Add(a, uint32(bz))) = dv
	dx = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = dx
	bC = by + -4
	if r < bC {
		s = s + -32
		by = bC
		goto ab
	}
aa:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[63])))
	bD = dk
X:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[63]))) = bD + 1
	bE = O + r<<3
	*(*int32)(unsafe.Add(a, uint32(bE))) = c
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = b
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
	e = c
	goto b
t:
	de = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = 0
	br = de
	goto U
E:
	bO = 0
	goto F
}
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	df = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 21592
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, O+102398, b)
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
	Fn5790(m, cf+73886, 250, cf+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 21592
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Y+102398, b+32)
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
	cw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
	ak = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[68])))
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
	cC = m.G28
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
	cD = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	cE = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[69])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[70])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[71])))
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
	Fn5790(m, b4+73886, o, b4+1713)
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
	co = Fn5908(m, l3, az, b+64, ag, b+56, l2, N, cn+78734, ag)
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
	cj = Fn5908(m, l3, az, b+64, ad, b+56, l2, N, ci+78734, ad)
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
	cy = m.G17
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aL, cz)
	a = m.M
	if cA == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aM = Fn5793(m, ak)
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
	cF = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	cG = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[69])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[72])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if a8 == 0 {
		goto an
	}
	cM = m.G23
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
	cO = m.G23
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
	cQ = m.G12
	if ba == cQ {
		goto aq
	}
	cR = m.G29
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
	cU = m.G12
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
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
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[74])))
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
	cW = m.G30
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn5825(m, bm, cX)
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
	bL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[74])))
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
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6172(m, l0)
	a = m.M
	goto m
a:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dd == 0 {
		goto f
	}
	bL = m.G1
	Fn6281(m)
	a = m.M
	Fn6151(m, bL+51939, c, bL+1275)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[75])))
	R = m.Env.PyObject_VectorcallMethod(m, c3, b+20, int32(-2147483647), br)
	a = m.M
	Fn6137(m, Q)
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
	Fn6137(m, cS)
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[76])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[77])))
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
	cB = m.G28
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
	aT = Fn6158(m, H, aS, aR)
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
	cr = m.G30
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.G40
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
	cv = Fn6193(m, G, aI)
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
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+56199)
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
	an = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[78])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[79])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[79])))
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
	av = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[80])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[80])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[81])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[81])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[82])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[83])))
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
	cn = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aF, co)
	a = m.M
	if cp != 0 {
		goto aj
	}
	c = 124
	goto a
x:
	aG = Fn6162(m, Z)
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
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[84])))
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
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+21455, b)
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
	cX = m.G30
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.G40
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
	c1 = Fn6193(m, J, bj)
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
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+21390, b+16)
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
	ba = Fn6280(m, l0, I, b+28)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[85])))
	p = Fn6147(m, c5)
	a = m.M
	if p == 0 {
		c = 130
		goto a
	}
	c6 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[86])))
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
	db = m.G28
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
	bC = Fn6158(m, K, bA, bB)
	a = m.M
	Fn6137(m, al)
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
	Fn6137(m, dc)
	a = m.M
	goto f
}
func Fn6671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6573(m, l0)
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
	Fn6676(m)
	a = m.M
	Fn6563(m, bw+92072, c, bw+1239)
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
	n = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[88])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[89])))
	C = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483644), n)
	a = m.M
	Fn6547(m, B)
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
	Fn6583(m, l0+16)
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
	cd = m.G28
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
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[90])))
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
	b2 = m.G9
	b3 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
	if aq == b2 {
		goto Y
	}
	b4 = m.G33
	if aq != b4 {
		goto Z
	}
Y:
	b5 = Fn6673(m, K, ar)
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
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+56199)
	a = m.M
	c = Y
	goto a
ac:
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bG = m.G9
	bH = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[87])))
	if Z == bG {
		goto ad
	}
	bI = m.G33
	if Z != bI {
		goto ae
	}
ad:
	bJ = Fn6673(m, G, aa)
	a = m.M
	e = bJ
af:
	D = 78
	if e == 0 {
		c = D
		goto a
	}
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[92])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[93])))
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
	aj = Fn6674(m, l0, t, b+28)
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
	bS = m.G23
	if g == bS {
		goto w
	}
	bT = m.G24
	if g == bT {
		goto w
	}
	bU = m.G5
	if g != bU {
		goto aj
	}
w:
	bV = m.G23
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
	bO = m.G22
	if H == bO {
		goto h
	}
	bP = m.G25
	if H != bP {
		goto al
	}
	if e != r {
		goto h
	}
	s = 0
	goto i
al:
	bQ = m.G11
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
	b7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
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
	b9 = m.G17
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, au, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	c = 83
	goto a
y:
	av = Fn6604(m, N)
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
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[90])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[97])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[98])))
	aS = Fn6675(m, cm, cn)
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
	cq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[99])))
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
	l = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[88])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[100])))
	y = m.Env.PyObject_VectorcallMethod(m, cu, b, int32(-2147483647), l)
	a = m.M
	Fn6547(m, x)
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
	cx = m.G28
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
	A = Fn6561(m, z, a4, a5)
	a = m.M
	Fn6547(m, T)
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
	a9 = Fn6674(m, l0, A, b+28)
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
	bl = Fn6674(m, l0, C, b+28)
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
	Fn6583(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
}
func Fn8371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8126(m, l0)
	a = m.M
	goto g
a:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if db == 0 {
		goto d
	}
	b7 = m.G1
	Fn8322(m)
	a = m.M
	Fn8113(m, b7+59561, c, b7+2298)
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
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
n:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto b
j:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = m.G28
	if cZ == c0 {
		goto Q
	}
	y = f
	q = 0
	bu = b | 4
	bv = -2147483647
R:
	ag = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[102])))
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
	bj = Fn8321(m, l0, I, b+28)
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
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[106])))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[107])))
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
	Fn8148(m, G, a8, a8)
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
	cn = m.G9
	co = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[108])))
	if au == cn {
		goto aa
	}
	cp = m.G33
	if au != cp {
		goto ab
	}
aa:
	cq = Fn8354(m, T, av)
	a = m.M
	g = cq
ac:
	if g == 0 {
		c = ao
		goto a
	}
	cs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[101])))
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
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+56199)
	a = m.M
	c = al
	goto a
ag:
	cf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[101])))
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
	cj = m.G23
	if e == cj {
		goto x
	}
	ck = m.G24
	if e == ck {
		goto x
	}
	cl = m.G5
	if e != cl {
		goto aj
	}
x:
	cm = m.G23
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
	aG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[101])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[109])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[110])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[102])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[111])))
	j = Fn8110(m, cK)
	a = m.M
	if j == 0 {
		c = N
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cM = m.G28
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
	cO = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	o = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[105])))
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
	Fn8074(m, O)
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
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bd, cS)
	a = m.M
	if cT != 0 {
		goto at
	}
	c = 300
	goto a
G:
	be = Fn8120(m, ac)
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
	c6 = m.G28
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
	L = Fn8111(m, K, bM, bL, bN)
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
	bT = Fn8321(m, l0, L, b+28)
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
func Fn8438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	cg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto R
	}
	aR = r + 4913
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 3 {
		goto T
	}
	aS = 6
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, r+102398, b)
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
	Fn8113(m, bW+49057, 762, bW+2298)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21592
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, H+102398, b+32)
	a = m.M
	goto g
a:
	aT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[106])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[116])))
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
	cs = m.G28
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
	i = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[117])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[118])))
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
	cz = m.G12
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
	b0 = Fn8310(m, l3, l1+l2<<2, b+64, W, b+96, l2, P, bZ+49125, W)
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
	b5 = m.G23
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto al
	}
	b6 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
al:
	aB = m.G23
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
	ce = m.G23
	aP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aP {
		goto aA
	}
	cf = m.G23
	*(*int32)(unsafe.Add(a, uint32(cf))) = aP + 1
aA:
	aQ = m.G23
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
	aR = r + 5666
	goto S
T:
	aS = 3
	goto U
K:
	t = 0
	goto G
ac:
	bq = m.G1
	Fn8113(m, bq+49057, 777, bq+2298)
	a = m.M
	goto K
L:
	bp = m.G1
	Fn8113(m, bp+49057, 770, bp+2298)
	a = m.M
	h = 0
	goto f
V:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aE
	}
	co = m.G17
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aV, cp)
	a = m.M
	if cq == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	aW = Fn8120(m, ai)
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
	Fn8113(m, bo+49057, 770, bo+2298)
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
	Fn8113(m, bj+49057, 777, bj+2298)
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[119])))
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
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	cY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21592
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, y+102398, b)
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
	Fn8718(m, bM+73533, 33, bM+1043)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21592
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, H+102398, b+32)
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
	m.Env.PyErr_SetString(m, b4, b2+42410)
	a = m.M
	c = 34
a:
	bu = m.G1
	Fn8718(m, bu+73533, c, bu+1043)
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
	bW = Fn8909(m, l3, ae, b+64, b+96, l2, x, bV+78734)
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
	bR = Fn8909(m, l3, ae, b+64, b+96, l2, x, bQ+78734)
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
	A = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[123])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[124])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[125])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[126])))
	if cd == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ce = m.G9
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[127])))
	if aL == ce {
		goto ag
	}
	cg = m.G33
	if aL != cg {
		goto ah
	}
ag:
	ch = Fn8918(m, z, aM)
	a = m.M
	k = ch
ai:
	if k == 0 {
		goto x
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[128])))
	aN = Fn8919(m, k, ck)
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
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[129])))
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
	cl = m.G44
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aQ = 0
	Fn8755(m, cm, aQ, aQ)
	a = m.M
	goto x
ak:
	cq = m.Env.PyObject_SetAttr(m, d, aR, aw)
	a = m.M
	aT = cq
	goto al
am:
	cr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[130])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[131])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[132])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[133])))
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
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aZ, cy)
	a = m.M
	if cz != 0 {
		goto au
	}
	c = 38
	goto a
B:
	a0 = Fn8721(m, ab)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[134])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[131])))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[132])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[133])))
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
	cK = m.G17
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bc, cL)
	a = m.M
	if cM != 0 {
		goto aD
	}
	c = 39
	goto a
F:
	bd = Fn8721(m, ac)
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
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[135])))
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
func Fn9218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dr = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 56557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 102944
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, O+102398, b)
	a = m.M
c:
	aG = m.G1
	Fn9135(m, aG+56547, 299, aG+2760)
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
	Fn9135(m, cd+56547, x, cd+2760)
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
	Fn9135(m, cb+56547, J, cb+2760)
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
	Fn9135(m, bY+56547, o, bY+2760)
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[138])))
	de = *(*int32)(unsafe.Add(a, uint32(T)+4))
	df = m.G11
	if de == df {
		f = T
		goto aa
	}
	bH = Fn9220(m, T, dd)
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[138])))
	di = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dj = m.G11
	if di == dj {
		n = V
		goto ab
	}
	bI = Fn9220(m, V, dh)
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
	dk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[140])))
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
	G = Fn9129(m, b+64, 4, dm+dn+56, bL<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bL)>>(uint(bO)%32))&bP|(bK<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bK)>>(uint(bO)%32))&bP))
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
	do = m.G35
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	H = Fn9127(m, dp, b+60, -2147483647)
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
	Fn9208(m, H, 0)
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
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[141])))
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[142])))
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
	c2 = m.G28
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
	k = Fn9127(m, D, bi, bj)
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
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[141])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[143])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[137])))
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
	cw = m.G23
	if g == cw {
		goto H
	}
	cx = m.G24
	if g == cx {
		goto H
	}
	cy = m.G5
	if g != cy {
		goto ak
	}
H:
	cz = m.G23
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
	cs = m.G22
	if aj == cs {
		goto i
	}
	ct = m.G25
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
	y = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[137])))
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
	cj = Fn9191(m, l3, l1+l2<<2, b+64, b+52, l2, ah, ci+56557)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 56557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 102944
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, L+102398, b+32)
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
	cu = m.G11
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
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aN, cE)
	a = m.M
	if cF == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aO = Fn9137(m, al)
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
	cK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[141])))
	am = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[143])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[144])))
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
	a4 = Fn9219(m, l, q)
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
	cM = m.G17
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aX, cN)
	a = m.M
	if cO == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aY = Fn9137(m, am)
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
	an = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[145])))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		e = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[145])))
	e = cV
	goto a
ac:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto O
	}
	cY = m.G17
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bc, cZ)
	a = m.M
	if c0 != 0 {
		goto ax
	}
	x = 302
	goto d
O:
	bd = Fn9137(m, ao)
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
		c5 = Fn9145(m, k, B)
		a = m.M
		c = c5
		goto R
	}
aB:
	c6 = Fn9146(m, k, B)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[141])))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146])))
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
	c9 = m.G17
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, by, da)
	a = m.M
	if db != 0 {
		goto aD
	}
	o = 303
	goto b
U:
	bz = Fn9137(m, ar)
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
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cE = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 5980
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+102398, b)
	a = m.M
b:
	bO = m.G1
	Fn9710(m, bO+5962, 807, bO+2355)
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
	Fn9710(m, bI+5962, 814, bI+2355)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[148])))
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
	bS = Fn9802(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bR+5980, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5980
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, C+102398, b+32)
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
	ai = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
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
	an = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[150])))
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
	b7 = m.G28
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
	A = Fn9722(m, z, aw, ax)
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[151])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[152])))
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
	cv = m.Env.Py_EnterRecursiveCall(m, cu+10679)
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
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+42561)
	a = m.M
J:
	x = 0
	goto G
ak:
	a1 = m.G1
	Fn9710(m, a1+5962, 815, a1+2355)
	a = m.M
	Fn9711(m, H, b+76, b+72, b+68)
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
	co = m.G23
	if g == co {
		goto N
	}
	cp = m.G24
	if g == cp {
		goto N
	}
	cq = m.G5
	if g != cq {
		goto as
	}
N:
	cr = m.G23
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
	Fn9800(m, ct, u, v, j)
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
	cj = m.Env.Py_EnterRecursiveCall(m, ci+10679)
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
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+42561)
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
func Fn9915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bS, b, ag, ah, f, bT, S, T, ai, aj, ak, bU, al, bV, g int32
	var am, an, ao, ap, aq, ar, as, at, au, av, C, aw, D, bW, bX, bY int32
	var h, U, bZ, ax, b0, ay, b1, b2, d, b3, az, aA, o, b4, aB, aC int32
	var aD, c, b5, aE, aF, p, aG, aH, aI, E, b6, q, aJ, b7, F, V int32
	var aK, aL, aM, aN, x, u, aO, aP, aQ, y, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, z, b8, W, r, b9, a0, X, a1, Y, a2, ca, G, s int32
	var t, cb, a3, cc, a4, cd, ce, e, cf, a5, cg, a6, ch, ci, i, a7 int32
	var a8, cj, a9, ck, cl, ba, cm, cn, co, cp, bb, Z, aa, H, bc, bd int32
	var be, I, ab, bf, bg, bh, bi, bj, bk, cq, bl, cr, bm, cs, ct, cu int32
	var bn, cv, cw, cx, cy, v, bo, bp, bq, br, cz, cA, ac, bs, bt, cB int32
	var cC, J, cD, bu, ad, ae, w, A, j, bv, bw, bx, by, cE, cF, cG int32
	var cH, cI, af, bz, bA, cJ, K, L, bB, bC, bD, k, N, bE, bF, l int32
	var O, bG, bH, bI, bJ, bK, n, P, bL, bM, bN, bO, Q, cK, cL, cM int32
	var bP, bQ, bR, B int32
	var cN int64
	_, _ = bY, cM
	R = 0
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	ag = 1
	if ag < l2 {
		goto K
	}
	ah = ag
L:
	f = m.Env.PyTuple_FromArray(m, l1+4, ah+-1)
	a = m.M
	if f == 0 {
		B = R
		goto c
	}
	bT = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto r
	}
	if l2 == 0 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
M:
	aj = 1
	if l2 < aj {
		goto O
	}
	ak = aj
P:
	bU = m.G1
	al = 0
	bV = Fn9802(m, l3, l1+l2<<2, b+56, 0, b+52, ak, S, bU+3893, al)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bV < al {
		goto Q
	}
	if 0 < l2 {
		h = g
		goto f
	}
	am = (1 - l2) & 7
	if am == 0 {
		ar = l2
		goto R
	}
	an = l2
	ao = am
S:
	if g == 0 {
		goto s
	}
	ap = an + 1
	aq = ao + -1
	if aq != 0 {
		an = ap
		ao = aq
		goto S
	}
	ar = ap
R:
	if uint32(l2+6) < 7 {
		h = g
		goto f
	}
	as = ar + -1
T:
	if g == 0 {
		goto s
	}
	at = as + 8
	if at != 0 {
		as = at
		goto T
	}
	h = g
f:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bZ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[153])))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ay == U {
		goto U
	}
	b1 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, h, ax)
	a = m.M
	d = b1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto W
	}
	l = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bK = m.G1
	Fn9710(m, bK+3864, 892, bK+2355)
	a = m.M
	n = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		B = n
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		B = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	B = n
c:
	m.G0 = b + 80
	return B
K:
	ah = l2
	goto L
a:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bR = m.G1
	Fn9710(m, bR+3864, 887, bR+2355)
	a = m.M
	B = R
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 3893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 102944
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Q+102398, b+32)
	a = m.M
	goto a
r:
	if l2 < 1 {
		goto X
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	h = C
	goto f
O:
	ak = l2
	goto P
Q:
	if g == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 3893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 102944
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, D+102398, b)
	a = m.M
	goto a
U:
	b2 = m.Env.PyObject_GetAttr(m, h, ax)
	a = m.M
	d = b2
	goto V
W:
	b3 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
	o = m.Env.X_PyType_Lookup(m, az, aA)
	a = m.M
	if o == 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b4)+136))
	if aB != 0 {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		c = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
	c = o
u:
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[150])))
	p = m.Env.X_PyType_Lookup(m, aE, aF)
	a = m.M
	if p == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+136))
	if aH != 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = p
	aJ = aG
ae:
	b7 = m.G28
	if aJ == b7 {
		goto af
	}
	x = q
	u = 0
	aO = b + 60
	aP = -2147483648
ag:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	y = Fn9722(m, x, aO, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if u == aQ {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	if y == aV {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	W = b8
ah:
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	if r == 0 {
		goto ai
	}
	b9 = m.G5
	if r != b9 {
		goto aj
	}
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a0 != 0 {
		W = a0
		goto ah
	}
	X = 0
	G = X
	s = X
	t = X
ak:
	cb = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[154])))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if a4 == 0 {
		goto al
	}
	cd = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, h, a3)
	a = m.M
	e = cd
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e != 0 {
		goto an
	}
	J = 0
l:
	Fn9694(m, J)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9694(m, cD)
	a = m.M
	bu = m.G1
	Fn9710(m, bu+3864, 893, bu+2355)
	a = m.M
	Fn9711(m, z, b+76, b+72, b+68)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	A = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if A == 0 {
		L = w
		goto m
	}
	j = Fn9723(m, c, A, 0)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if j == 0 {
		L = w
		goto m
	}
	cE = m.G23
	if j == cE {
		goto A
	}
	cF = m.G24
	if j == cF {
		goto A
	}
	cG = m.G5
	if j != cG {
		goto ao
	}
A:
	cH = m.G23
	af = base.B2i32(j == cH)
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if af < 0 {
		L = w
		goto m
	}
	if af != 0 {
		goto aq
	}
	cJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, cJ, ad, ae, w)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = K
m:
	Fn9712(m, z, s, G, t)
	a = m.M
	k = L
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		l = k
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		l = k
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = k
	goto d
n:
	k = 0
	goto e
Z:
	cB = m.G4
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetObject(m, cC, aA)
	a = m.M
	goto n
aa:
	aD = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, o, d, az)
	a = m.M
	if aD == 0 {
		goto n
	}
	c = aD
	goto u
k:
	ac = 0
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		k = ac
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		k = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = ac
	goto e
ab:
	cz = m.G4
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetObject(m, cA, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto k
ac:
	E = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, p, d, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	if E == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = E
	aJ = b6
	goto ae
af:
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 1
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	x = F
	u = V
	aO = b + 56
	aP = 1
	goto ag
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
at:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
au:
	ca = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	G = r
	s = Y
	t = ca
	goto ak
al:
	ce = m.Env.PyObject_GetAttr(m, h, a3)
	a = m.M
	e = ce
	goto am
an:
	cf = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[155])))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if a6 == 0 {
		goto av
	}
	ch = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	i = ch
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i == 0 {
		J = e
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cj)+64))
	if a9 == 0 {
		goto ax
	}
	ck = m.G1
	cl = m.Env.Py_EnterRecursiveCall(m, ck+10679)
	a = m.M
	if cl != 0 {
		goto E
	}
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, i, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ba != 0 {
		H = ba
		goto F
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm != 0 {
		goto E
	}
	cn = m.G1
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+42561)
	a = m.M
E:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	J = bb
	goto l
av:
	ci = m.Env.PyObject_GetAttr(m, e, a5)
	a = m.M
	i = ci
	goto aw
F:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	be = *(*int32)(unsafe.Add(a, uint32(z)+92))
	I = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = G
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	if I == ab {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	cq = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[152])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cr)+64))
	if bm != 0 {
		goto ay
	}
	cs = m.Env.PyObject_Call(m, c, bl, int32(0))
	a = m.M
	v = cs
H:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if v == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		n = H
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		n = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = H
	goto b
ax:
	Z = 0
	aa = m.Env.PyObject_Call(m, i, f, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	if aa == Z {
		J = Z
		goto l
	}
	H = aa
	goto F
ay:
	ct = m.G1
	cu = m.Env.Py_EnterRecursiveCall(m, ct+10679)
	a = m.M
	if cu != 0 {
		goto J
	}
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bn != 0 {
		v = bn
		goto H
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto J
	}
	cw = m.G1
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+42561)
	a = m.M
J:
	v = 0
	goto H
aq:
	Fn9694(m, ad)
	a = m.M
	Fn9694(m, ae)
	a = m.M
	Fn9694(m, w)
	a = m.M
	Fn9712(m, z, s, G, t)
	a = m.M
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		n = bB
		goto b
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	n = bD
	goto b
ao:
	cI = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	af = cI
	goto ap
}
func Fn10220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c5 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[156])))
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
	b6 = Fn10180(m, l3, l1+l2<<2, b+32, b+24|4, av, aa, b5+65606)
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
	N = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[157])))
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
	A = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[158])))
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
	co = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	af = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[160])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[161])))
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
	Fn10078(m, bY+65574, d, bY+1982)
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
	Fn10078(m, aE+65574, 595, aE+1982)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 65606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 102944
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, P+102398, b)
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
	O = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[157])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[162])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[159])))
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[163])))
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
	cz = m.G28
	if cy == cz {
		goto ah
	}
	s = i
	n = 0
	aV = b + 32 | 4
	aW = -2147483647
ai:
	cA = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	cB = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[164])))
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
	cj = m.G23
	if h == cj {
		goto B
	}
	ck = m.G24
	if h == ck {
		goto B
	}
	cl = m.G5
	if h != cl {
		goto al
	}
B:
	cm = m.G23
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
	cf = m.G22
	if ad == cf {
		goto c
	}
	cg = m.G25
	if ad != cg {
		goto an
	}
	if l == A {
		goto i
	}
	goto c
an:
	ch = m.G11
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
	cq = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aL, cr)
	a = m.M
	if cs != 0 {
		goto ao
	}
	d = 599
	goto a
D:
	aM = Fn10081(m, af)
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
	cv = m.G17
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aP, cw)
	a = m.M
	if cx != 0 {
		goto ap
	}
	d = 604
	goto a
E:
	aQ = Fn10081(m, ag)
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
	cG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[159])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[165])))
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
	cM = m.G28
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
	F = Fn10073(m, E, bk, bl)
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
	cI = m.G17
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
	bf = Fn10081(m, aj)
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
	cO = m.G28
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
	g = Fn10073(m, G, bu, bv)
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
	cP = m.G23
	if g == cP {
		goto O
	}
	cQ = m.G24
	if g == cQ {
		goto O
	}
	cR = m.G5
	if g != cR {
		goto aE
	}
O:
	cS = m.G23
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
	bK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[166])))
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
	c2 = m.G12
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
func Fn10828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dS = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 56513
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 102944
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, V+102398, c)
	a = m.M
b:
	cs = m.G1
	Fn10645(m, cs+56503, 370, cs+2510)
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
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[169])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[170])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[171])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[170])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[172])))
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
	c0 = m.G25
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[173])))
	t = Fn10758(m, e, c7, 28)
	a = m.M
	if t == 0 {
		bU = i
		bV = O
		bW = e
		goto y
	}
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[174])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[175])))
	F = Fn10758(m, y, dd, 12)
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
	Fn10620(m, p)
	a = m.M
	Fn10620(m, o)
	a = m.M
	Fn10620(m, q)
	a = m.M
	cj = m.G1
	Fn10645(m, cj+56503, r, cj+2510)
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
	aD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[168])))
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
	cw = Fn10745(m, l3, l1+l2<<2, c+64, c+76, l2, ai, cv+56513)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T + 56513
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T + 102944
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, T+102398, c+32)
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
	cI = m.G25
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
	cK = m.G22
	if aJ == cK {
		dT = *(*float64)(unsafe.Add(a, uint32(h)+8))
		N = base.F64_eq(dT, float64(6))
		goto f
	}
	aK = 0
	cL = m.Env.PyObject_RichCompare(m, h, aI, int32(2))
	a = m.M
	aL = Fn10743(m, cL)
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
	dy = m.G25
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
	bz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[170])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[171])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[176])))
	u = Fn10758(m, d, dL, 48)
	a = m.M
	if u == 0 {
		bU = n
		bV = Q
		bW = d
		goto y
	}
	dM = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[174])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[168])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[177])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[170])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[178])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[179])))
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
	G = Fn10759(m, t, F, ao)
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
	Y = Fn10759(m, G, i, ba)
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
	di = m.G25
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
	dk = m.G22
	if bg == dk {
		dU = *(*float64)(unsafe.Add(a, uint32(j)+8))
		P = base.F64_eq(dU, float64(7))
		goto h
	}
	bh = 0
	dl = m.Env.PyObject_RichCompare(m, j, bf, int32(2))
	a = m.M
	bi = Fn10743(m, dl)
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[172])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[179])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[180])))
	H = Fn10758(m, C, dR, 32)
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
	I = Fn10759(m, u, H, as)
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
	ad = Fn10759(m, I, n, bN)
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
func Fn11217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ah, b, ai, t, u, F, v, aj, ak, f, l, al, am, an, n int32
	var G, i, ao, H, ap, I, aq, o, ar, as, at, J, K, au, d, L int32
	var N, av, aw, O, c, P, w, Q, R, S, ax, ay, az, aA, T, x int32
	var aB, aC, y, z, U, e, aD, V, aE, aF, W, aG, X, aH, aI, g int32
	var j, aJ, Y, Z, aa, p, A, B, ab, C, D, q, r, ac, ad, h int32
	var s, ae, af, ag, k int32
	var aK int64
	_, _ = an, at
	E = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	ai = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == E {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8036
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+102398, b)
	a = m.M
a:
	ag = m.G1
	Fn10991(m, ag+8019, 515, ag+2375)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
j:
	L = 518
	if d != 0 {
		goto q
	}
	A = 0
	B = L
k:
	ab = m.G1
	Fn10991(m, ab+8019, B, ab+2375)
	a = m.M
	C = A
	D = 0
r:
	if C == 0 {
		h = D
		goto c
	}
	q = C
	r = D
s:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		h = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		k = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		k = h
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = h
	goto b
t:
	au = m.Env.PyObject_GetAttr(m, i, H)
	a = m.M
	d = au
	goto j
u:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ao = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[182])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if I == 0 {
		goto t
	}
	aq = m.T0[I].(func(*base.Module, int32, int32) int32)(m, i, H)
	a = m.M
	d = aq
	goto j
h:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	i = n
	goto d
i:
	v = 0
	aj = m.G1
	ak = Fn11118(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, aj+8036, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < v {
		goto u
	}
	if l2 != 0 {
		i = f
		goto d
	}
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b+32)
	a = m.M
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
q:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	c = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto e
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		R = w
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto e
	}
	R = Q
y:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if c == 0 {
		A = O
		B = L
		goto k
	}
	ax = m.G23
	if c == ax {
		goto l
	}
	ay = m.G24
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G23
	x = base.B2i32(c == aA)
A:
	aB = m.G24
	aC = m.G23
	if x != 0 {
		goto B
	}
	y = aB
C:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		e = z
		goto D
	}
	U = z + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	e = U
D:
	if x == 0 {
		goto E
	}
	if 1073741823 < e {
		goto m
	}
	aD = m.G23
	V = e + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = V
	if V != 0 {
		goto m
	}
	aE = m.G23
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[184])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if X == 0 {
		goto F
	}
	aH = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	g = aH
G:
	if g == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j <= 1073741823 {
		goto H
	}
f:
	q = c
	r = g
	goto s
n:
	A = c
	B = 519
	goto k
z:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto n
	}
	x = T
	goto A
B:
	y = aC
	goto C
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	if j == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
E:
	aJ = m.G24
	if 1073741823 < e {
		p = aJ
		goto g
	}
	Y = m.G24
	*(*int32)(unsafe.Add(a, uint32(Y))) = e + 1
	if e == 1073741823 {
		p = Y
		goto g
	}
	Z = m.G24
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	if e != 0 {
		p = Z
		goto g
	}
	aa = m.G24
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	p = aa
g:
	C = c
	D = p
	goto r
F:
	aI = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	g = aI
	goto G
}
func Fn11787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	cT = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 64546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21592
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+102398, b)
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
	Fn11657(m, bB+64527, 389, bB+2701)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 64546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21592
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, G+102398, b+32)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[187])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[188])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[189])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[190])))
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
	Fn11657(m, bs+64527, 390, bs+2701)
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
	bK = Fn11740(m, l3, aj, b+56, P, b+72, l2, z, bJ+64546, P)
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
	bF = Fn11740(m, l3, aj, b+56, L, b+72, l2, z, bE+64546, L)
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
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, av, bT)
	a = m.M
	if bU == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aw = Fn11664(m, V)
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
	cP = m.G24
	o = cP
	goto n
p:
	cO = m.G23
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[192])))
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
	b6 = m.G28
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
	d = Fn11651(m, r, aM, aN)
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
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[190])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[192])))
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
	cd = m.G22
	if s != cd {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G22
	if a3 != ce {
		goto an
	}
	cU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cf = m.G23
	if base.F64_ne(cV, cU) != 0 {
		goto b
	}
	e = cf
	goto a
ao:
	ct = m.G11
	if s != ct {
		goto ap
	}
	cu = m.G23
	if d == c {
		e = cu
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G11
	if cv != cw {
		goto c
	}
	cx = m.G24
	cy = m.G23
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
	cs = m.G24
	e = cs
	goto a
am:
	cj = m.G25
	if s != cj {
		goto ao
	}
	ck = m.G23
	if d == c {
		e = ck
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G25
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
	cm = m.G23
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
	cg = m.G25
	if a3 != cg {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = m.G23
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
	cp = m.G22
	if a5 != cp {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ag) {
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = m.G23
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
	cA = m.G10
	if s != cA {
		goto aA
	}
	cB = m.G23
	if d == c {
		e = cB
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G10
	if be != cC {
		goto aB
	}
	cD = Fn11788(m, d, c)
	a = m.M
	e = cD
	goto a
aq:
	bd = cy
	goto ar
aA:
	cG = m.G26
	if s != cG {
		goto c
	}
	cH = m.G23
	if d == c {
		e = cH
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G26
	if bf != cI {
		goto aC
	}
	cJ = Fn11790(m, d, c)
	a = m.M
	e = cJ
	goto a
aB:
	cE = m.G26
	if be != cE {
		goto c
	}
	cF = Fn11789(m, d, c)
	a = m.M
	e = cF
	goto a
aC:
	cK = m.G10
	if bf != cK {
		goto c
	}
	cL = Fn11791(m, d, c)
	a = m.M
	e = cL
	goto a
}
