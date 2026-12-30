//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p93"
	"unsafe"
)

func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 66983
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 4790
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
	da = m.Env.PyErr_Format(m, c9, j+99579, b)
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
	Fn2362(m, bL+66957, 2318, bL+2486)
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
	dh = m.G23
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
	cv = Fn2467(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+66983, ak)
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
	br = j + 5543
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2362(m, ca+66957, 2358, ca+2486)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G18
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2378(m, av)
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
func Fn2540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 67814
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 4790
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
	da = m.Env.PyErr_Format(m, c9, j+99579, b)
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
	Fn2362(m, bL+67788, 2385, bL+2486)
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
	dh = m.G23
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
	cv = Fn2467(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+67814, ak)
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
	br = j + 5543
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2362(m, ca+67788, 2425, ca+2486)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G18
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2378(m, av)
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
func Fn2604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bV, b, bW, aa, ab, au, ac, bX, bY, q, K, bZ, b0, b1, L int32
	var av, c, aw, b2, ad, b3, C, ax, N, b4, b5, b6, ay, az, aA, b7 int32
	var b8, b9, aB, o, ca, aC, cb, aD, cc, cd, p, ae, aE, aF, ce, cf int32
	var af, ag, aG, aH, aI, aJ, aK, s, D, aL, aM, d, aN, aO, aP, aQ int32
	var ah, cg, ai, ch, aR, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var O, ct, P, cu, cv, e, aj, cw, aS, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, Q, k, cI, aT, cJ, aU, cK, cL, f, aV, ak, cM int32
	var aW, aX, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, R, cY, S int32
	var al, aY, l, am, cZ, c0, c1, aZ, c2, c3, a0, a1, a2, a3, a4, E int32
	var a5, a6, a7, a8, a9, c4, c5, ba, c6, r, bb, c7, c8, T, bc, bd int32
	var be, bf, bg, bh, bi, bj, U, V, bk, bl, bm, n, bn, c9, da, db int32
	var bo, F, W, bp, an, dc, dd, G, bq, br, de, bs, X, bt, df, bu int32
	var bv, H, bw, dg, bx, by, I, bz, bA, bB, bC, Y, bD, bE, bF, bG int32
	var t, u, v, w, x, bH, bI, ao, ap, aq, ar, as, bJ, bK, g, h int32
	var i, j, bL, y, z, A, B, bM, bN, bO, bP, bQ, bR, Z, bS, bT int32
	var bU, J int32
	var dh int64
	_, _ = b1, b6
	at = 0
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bW = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	if l3 == at {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 81264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 100125
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, N+99579, b)
	a = m.M
b:
	bU = m.G1
	Fn2362(m, bU+81238, 5084, bU+2486)
	a = m.M
	J = 0
c:
	m.G0 = b + 112
	return J
d:
	if z == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	if B == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	if A == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		J = y
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bS {
		J = y
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bT
	if bT != 0 {
		J = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = y
	goto c
a:
	bL = m.G1
	Fn2362(m, bL+81238, j, bL+2486)
	a = m.M
	y = 0
	z = g
	A = h
	B = i
	goto d
n:
	bK = 0
	g = bK
	h = bJ
	i = bK
	j = 5085
	goto a
o:
	bJ = 0
	goto n
h:
	ca = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[12])))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aD == 0 {
		goto N
	}
	cc = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, o, aC)
	a = m.M
	p = cc
O:
	if p != 0 {
		goto P
	}
	ae = 0
	bB = ae
	bC = ae
	Y = o
	bD = ae
	bE = 5085
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	t = bB
	u = bC
	v = 0
	w = bD
	x = bE
q:
	if t == 0 {
		g = u
		h = v
		i = w
		j = x
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		g = u
		h = v
		i = w
		j = x
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		g = u
		h = v
		i = w
		j = x
		goto a
	}
	ao = t
	ap = u
	aq = v
	ar = w
	as = x
r:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	g = ap
	h = aq
	i = ar
	j = as
	goto a
R:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto S
	}
	b7 = m.G18
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aA, b8)
	a = m.M
	if b9 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aB = Fn2378(m, ad)
	a = m.M
	if aB == 0 {
		goto o
	}
	o = aB
	goto h
T:
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	aw = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[5])))
	ad = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[11])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ad, b3)
	a = m.M
	if C == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		o = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax + 1
	o = C
	goto h
l:
	if l2 != 1 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	c = L
	goto i
m:
	ac = 0
	bX = m.G1
	bY = Fn2467(m, l3, l1+l2<<2, b+80, ac, b+60, l2, aa, bX+81264, ac)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bY < ac {
		goto T
	}
	if l2 != 0 {
		c = q
		goto i
	}
	if q != 0 {
		c = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 81264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 100125
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, K+99579, b+32)
	a = m.M
	goto b
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto m
N:
	cd = m.Env.PyObject_GetAttr(m, o, aC)
	a = m.M
	p = cd
	goto O
P:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = m.G23
	if ce == cf {
		goto W
	}
	aK = b + 84
	s = 0
	D = p
	aL = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	aM = 0
	d = Fn2364(m, D, aK, aL, aM)
	a = m.M
	if s == aM {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ah = 0
	if d == ah {
		bJ = ah
		goto n
	}
	cg = m.G5
	if d != cg {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G14
	if ai != ch {
		goto Z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		n = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	n = c
u:
	bn = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = Fn2605(m, b+80, 3, db+42, bo<<25>>31+int32(uint32(bo)>>2)&7)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if F == 0 {
		goto aa
	}
	if 1073741823 < W {
		goto v
	}
	bp = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	dc = m.G4
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	G = Fn2364(m, dd, b+68, -2147483647, an)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	de = m.G5
	bs = 5087
	if G != 0 {
		goto ab
	}
	g = de
	h = 0
	i = an
	j = bs
	goto a
W:
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aK = b + 80
	s = ag
	D = af
	aL = 2
	goto X
y:
	g = bA
	h = ah
	i = 0
	j = 5087
	goto a
Y:
	P = 0
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[15])))
	e = Fn2356(m, cv, P, P)
	a = m.M
	if e != 0 {
		goto ae
	}
	g = d
	h = P
	i = 0
	j = 5089
	goto a
Z:
	ci = m.G12
	if ai != ci {
		goto af
	}
	cj = m.G12
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+44))
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = cl
z:
	ct = m.G5
	if O != 0 {
		n = O
		goto u
	}
	bA = ct
	goto y
af:
	cm = m.G34
	if ai == cm {
		cn = m.G34
		co = *(*int32)(unsafe.Add(a, uint32(cn)+44))
		cp = m.T0[co].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		O = cp
		goto z
	}
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[16])))
	cs = m.Env.PyObject_Format(m, c, cr)
	a = m.M
	O = cs
	goto z
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G14
	if aj != cw {
		goto ag
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		k = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	k = c
A:
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[17])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aU == 0 {
		goto ah
	}
	cK = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	f = cK
ai:
	aV = 0
	if f != 0 {
		goto aj
	}
	U = 0
	V = aV
B:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bm = 5091
	if U == 0 {
		goto ak
	}
	bB = V
	bC = d
	Y = U
	bD = e
	bE = bm
	goto Q
ag:
	cx = m.G12
	if aj != cx {
		goto al
	}
	cy = m.G12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+44))
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = cA
D:
	if Q != 0 {
		k = Q
		goto A
	}
	g = d
	h = P
	i = e
	j = 5091
	goto a
al:
	cB = m.G34
	if aj == cB {
		cC = m.G34
		cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
		cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cE
		goto D
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[16])))
	cH = m.Env.PyObject_Format(m, c, cG)
	a = m.M
	Q = cH
	goto D
ah:
	cL = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	f = cL
	goto ai
aj:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cM = m.G14
	if ak != cM {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW <= 1073741823 {
		goto an
	}
	l = f
k:
	am = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a1 = 25
	a2 = 31
	a3 = 2
	a4 = 7
	E = Fn2605(m, b+80, 5, c2+c3+33, a0<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(a0)>>(uint(a3)%32))&a4|(aZ<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(aZ)>>(uint(a3)%32))&a4))
	a = m.M
	if E != 0 {
		goto ao
	}
	U = 0
	V = l
	goto B
E:
	if 1073741823 < al {
		l = S
		goto k
	}
	aY = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		l = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = S
	goto k
am:
	cN = m.G12
	if ak != cN {
		goto ap
	}
	cO = m.G12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	R = cQ
F:
	if R == 0 {
		U = f
		V = aV
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	S = R
	al = cY
	goto E
an:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	S = f
	al = aX
	goto E
ap:
	cR = m.G34
	if ak == cR {
		cS = m.G34
		cT = *(*int32)(unsafe.Add(a, uint32(cS)+44))
		cU = m.T0[cT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		R = cU
		goto F
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[16])))
	cX = m.Env.PyObject_Format(m, f, cW)
	a = m.M
	R = cX
	goto F
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c4 = m.G48
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	ba = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c6
	r = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[22])))
	if r == 0 {
		bg = e
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
as:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[23])))
	T = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483645), r)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if T != 0 {
		goto at
	}
	bg = 0
ar:
	t = bg
	u = d
	v = E
	w = e
	x = 5092
	goto q
at:
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bj <= 1073741823) {
		y = d
		z = d
		A = E
		B = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
	y = d
	z = d
	A = E
	B = e
	goto d
ak:
	t = V
	u = d
	v = 0
	w = e
	x = bm
	goto q
aa:
	dg = m.G5
	if 1073741823 < W {
		bA = dg
		goto y
	}
	bx = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	by = m.G5
	I = 0
	bz = 5087
	if bx == I {
		ao = n
		ap = by
		aq = I
		ar = I
		as = bz
		goto r
	}
	g = by
	h = I
	i = I
	j = bz
	goto a
ab:
	X = 0
	Fn2411(m, G, X, X)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	df = m.G5
	if 1073741823 < bt {
		g = df
		h = X
		i = X
		j = bs
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	bv = m.G5
	H = 0
	bw = 5087
	if bu == H {
		ao = G
		ap = bv
		aq = H
		ar = H
		as = bw
		goto r
	}
	g = bv
	h = H
	i = H
	j = bw
	goto a
}
func Fn2615(m *base.Module, l0 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24]))) = l0
	B = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[25]))) = B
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
	aC = m.Env.PyImport_AddModuleRef(m, aB+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[26]))) = aC
	if aC == 0 {
		o = C
		goto e
	}
	aD = m.G1
	aE = m.Env.PyImport_AddModuleRef(m, aD+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[27]))) = aE
	if aE == 0 {
		o = C
		goto e
	}
	aF = 0
	R = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	bW = m.Env.PyObject_SetAttrString(m, bU, R+80526, bV)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T + 38527
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T + 43845
	aH = f + 32
	bY = m.Env.PyOS_snprintf(m, aH, int32(200), T+65154, f)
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
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[28]))) = aJ
	if aJ == V {
		o = V
		goto e
	}
	W = 0
	aK = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, aK+100125, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29]))) = aL
	if aL == W {
		o = W
		goto e
	}
	X = 0
	aM = m.G1
	aN = m.Env.PyUnicode_FromStringAndSize(m, aM+100125, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[30]))) = aN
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+270096+D))))
	aP = b1 & 31
	aQ = 0
	E = m.Env.PyUnicode_DecodeUTF8(m, aO+270144+Z, aP, aQ)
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
	*(*int32)(unsafe.Add(a, uint32(b3+859332+D+24))) = F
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[31])))
	b6 = m.Env.PyObject_Hash(m, b5)
	a = m.M
	if b6 == -1 {
		d = h
		b = g
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[32])))
	b9 = m.Env.PyObject_Hash(m, b8)
	a = m.M
	if b9 == -1 {
		d = h
		b = g
		goto a
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[33])))
	cc = m.Env.PyObject_Hash(m, cb)
	a = m.M
	if cc == -1 {
		d = h
		b = g
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[34])))
	cf = m.Env.PyObject_Hash(m, ce)
	a = m.M
	if cf == -1 {
		d = h
		b = g
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[35])))
	ci = m.Env.PyObject_Hash(m, ch)
	a = m.M
	if ci == -1 {
		d = h
		b = g
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[36])))
	cl = m.Env.PyObject_Hash(m, ck)
	a = m.M
	if cl == -1 {
		d = h
		b = g
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[37])))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		d = h
		b = g
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[38])))
	cr = m.Env.PyObject_Hash(m, cq)
	a = m.M
	if cr == -1 {
		d = h
		b = g
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[39])))
	cu = m.Env.PyObject_Hash(m, ct)
	a = m.M
	if cu == -1 {
		d = h
		b = g
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[40])))
	cx = m.Env.PyObject_Hash(m, cw)
	a = m.M
	if cx == -1 {
		d = h
		b = g
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[41])))
	cA = m.Env.PyObject_Hash(m, cz)
	a = m.M
	if cA == -1 {
		d = h
		b = g
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[42])))
	if cC == 0 {
		goto B
	}
	ab = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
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
	cI = m.Env.PyDict_GetItemString(m, ac, cH+38527)
	a = m.M
	if cI != 0 {
		goto C
	}
	aS = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[24])))
	cK = m.Env.PyDict_SetItemString(m, ac, aS+38527, cJ)
	a = m.M
	if cK < 0 {
		goto f
	}
C:
	aT = 4
	aU = 1
	ad = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[25])))
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39])))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	cO = m.Env.PyDict_SetItem(m, cL, cM, cN)
	a = m.M
	if cO < 0 {
		d = aU
		b = aT
		goto a
	}
	ae = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[25])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
	cU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[38])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[24])))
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
	m.Env.PyErr_SetString(m, bT, bR+97172)
	a = m.M
	aw = -1
	goto m
a:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[24])))
	if cX == 0 {
		goto G
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[25])))
	if d^1|base.B2i32(cZ == 0) != 0 {
		goto d
	}
	c0 = m.G1
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[43])))
	if x == 0 {
		goto g
	}
	c1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[44])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[25])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[24])))
	if Q == 0 {
		goto c
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[24]))) = 0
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
	al = m.Env.PyCode_NewEmpty(m, a7+1965, a7+38522, b)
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
	m.Env.PyErr_SetString(m, c6, c4+38522)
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
	q = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[43]))) = L
	*(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[44]))) = 274877906945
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
	bg = m.Env.PyCode_NewEmpty(m, bf+1965, bf+38522, b)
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
	k = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[44])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45]))) = bv
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[43]))) = as
	di = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[44])))
	bD = dk
X:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[44]))) = bD + 1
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
func Fn3076(m *base.Module) int32 {
	a := m.M
	var aw, b, L, c, h, ax, ay, az, aA, aB, aC, N, i, aD, aE, aF int32
	var aG, aH, aI, O, t, aJ, aK, aL, aM, aN, P, u, aO, aP, aQ, aR int32
	var aS, Q, v, aT, aU, aV, aW, aX, R, w, aY, aZ, a0, a1, a2, S int32
	var d, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, T, e, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, U, j, bn, bo, bp, bq, br, bs, V int32
	var x, bt, bu, bv, bw, bx, W, k, by, bz, bA, bB, bC, bD, X, l int32
	var bE, bF, bG, bH, bI, bJ, Y, y, bK, bL, bM, bN, bO, Z, n, bP int32
	var bQ, bR, bS, bT, bU, aa, z, bV, bW, bX, bY, bZ, ab, o, b0, b1 int32
	var b2, b3, b4, b5, ac, A, b6, b7, b8, b9, ca, ad, p, cb, cc, cd int32
	var ce, cf, cg, ae, B, ch, ci, cj, ck, cl, af, q, cm, cn, co, cp int32
	var cq, cr, ag, C, cs, ct, cu, cv, cw, ah, r, cx, cy, cz, cA, cB int32
	var cC, ai, D, cD, cE, cF, cG, cH, aj, E, cI, cJ, cK, cL, cM, ak int32
	var f, cN, cO, cP, cQ, cR, cS, cT, cU, al, g, cV, cW, cX, cY, cZ int32
	var c0, c1, am, s, c2, c3, c4, c5, c6, c7, an, F, c8, c9, da, db int32
	var dc, ao, G, dd, de, df, dg, dh, ap, H, di, dj, dk, dl, dm, aq int32
	var ar, as, J, at, K, au, av, I int32
	aw = m.G0
	b = aw - 160
	m.G0 = b
	L = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = L
		goto b
	}
	h = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	N = Fn3093(m, b+124, b+128, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	O = Fn3093(m, b+120, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57]))) = O
	if O == 0 {
		goto a
	}
	t = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	P = Fn3093(m, b+116, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	Q = Fn3093(m, b+112, b+128, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	R = Fn3093(m, b+108, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69]))) = R
	if R == 0 {
		goto a
	}
	w = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[71])))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	S = Fn3093(m, b+104, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	T = Fn3093(m, b+100, b+128, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	U = Fn3093(m, b+96, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	V = Fn3093(m, b+92, b+128, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	W = Fn3093(m, b+88, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	X = Fn3093(m, b+84, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = X
	if X == 0 {
		goto a
	}
	l = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	Y = Fn3093(m, b+80, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	Z = Fn3093(m, b+76, b+128, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	aa = Fn3093(m, b+72, b+128, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))) = aa
	if aa == 0 {
		goto a
	}
	z = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[113])))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	ab = Fn3093(m, b+68, b+128, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	ac = Fn3093(m, b+64, b+128, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118]))) = ac
	if ac == 0 {
		goto a
	}
	A = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	ad = Fn3093(m, b+60, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	ae = Fn3093(m, b+56, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123]))) = ae
	if ae == 0 {
		goto a
	}
	B = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	ck = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	af = Fn3093(m, b+52, b+128, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126]))) = af
	if af == 0 {
		goto a
	}
	q = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	ag = Fn3093(m, b+48, b+128, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128]))) = ag
	if ag == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	ah = Fn3093(m, b+44, b+128, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130]))) = ah
	if ah == 0 {
		goto a
	}
	r = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	ai = Fn3093(m, b+40, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132]))) = ai
	if ai == 0 {
		goto a
	}
	D = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	aj = Fn3093(m, b+36, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	cL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	cM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[137])))
	ak = Fn3093(m, b+32, b+128, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138]))) = ak
	if ak == 0 {
		goto a
	}
	f = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	al = Fn3093(m, b+28, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = al
	if al == 0 {
		goto a
	}
	g = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	am = Fn3093(m, b+24, b+128, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))) = am
	if am == 0 {
		goto a
	}
	s = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	an = Fn3093(m, b+20, b+128, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146]))) = an
	if an == 0 {
		goto a
	}
	F = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	ao = Fn3093(m, b+16, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[148]))) = ao
	if ao == 0 {
		goto a
	}
	G = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	dg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	dh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[150])))
	ap = Fn3093(m, b+12, b+128, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[151]))) = ap
	if ap == 0 {
		goto a
	}
	H = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	dl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	dm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
	aq = Fn3093(m, b+8, b+128, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[154]))) = aq
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		I = 0
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	J = 0
	if as == J {
		av = J
		goto c
	}
	I = J
b:
	m.G0 = b + 160
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = av
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		I = L
		goto b
	}
	K = -1
	au = at + K
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		I = K
		goto b
	}
	av = K
	goto c
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, am, bJ, F, an, U, ao, V, ap, bK, aq, bL, W, ar, X int32
	var as, G, bM, bN, bO, bP, at, bQ, au, Y, Z, av, bR, aw, ax, aa int32
	var n, o, bS, bT, bU, bV, ay, bW, az, e, bX, aA, aB, bY, bZ, H int32
	var b0, b1, v, ab, aC, aD, aE, b2, b3, p, ac, aF, aG, aH, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, aI, aJ, cc, q, d, cd, ce, cf, aK, ad int32
	var aL, aM, aN, aO, cg, ch, ci, cj, ck, cl, aP, ae, aQ, cm, w, cn int32
	var af, I, aR, c, co, aS, cp, aT, cq, ag, cr, x, aU, aV, cs, ct int32
	var cu, cv, cw, aW, f, cx, cy, ah, ai, aX, aY, aZ, a0, y, r, a1 int32
	var a2, z, a3, a4, a5, a6, cz, cA, cB, a7, s, a8, cC, a9, cD, ba int32
	var bb, bc, cE, cF, bd, aj, be, bf, bg, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, A, h, k, J, bh, K, L, bi, ak, bj, B, bk, bl, bm, N int32
	var t, C, bn, bo, bp, O, i, j, l, bq, br, bs, bt, u, bu, g int32
	var P, bv, bw, Q, bx, by, D, R, cO, cP, cQ, S, bz, bA, T, bB int32
	var bC, bD, E int32
	var cR, cS, cT, bE, bF, cU, cV, bG, al, bH int64
	var cW, cX float64
	_, _ = bO, cQ
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	cR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto r
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto s
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 13378
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 20997
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, G+99579, b)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	bD = m.G1
	Fn3334(m, bD+13358, 910, bD+2103)
	a = m.M
	E = 0
g:
	m.G0 = b + 80
	return E
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 13378
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 20997
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, R+99579, b+32)
	a = m.M
	goto e
K:
	D = n + 2
	goto a
L:
	D = n + 3
	goto a
h:
	bW = m.G1
	az = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[157])))
	aA = Fn3467(m, e, bX)
	a = m.M
	if az <= aA {
		goto M
	}
	u = 912
b:
	bu = m.G1
	Fn3334(m, bu+13358, u, bu+2103)
	a = m.M
	g = az
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		E = g
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		E = g
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		E = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = g
	goto g
t:
	au = (2 - l2) & 3
	if au == 0 {
		aa = l2
		goto N
	}
	Y = l2
	Z = b + 72 + l2<<2
	av = au
O:
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bR == 0 {
		D = Y
		goto a
	}
	aw = Y + 1
	ax = av + -1
	if ax != 0 {
		Y = aw
		Z = Z + 4
		av = ax
		goto O
	}
	aa = aw
N:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = aa
	o = b + 72 + aa<<2
P:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if bS == 0 {
		D = n
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bT != 0 {
		goto Q
	}
	D = n + 1
	goto a
H:
	bP = m.G1
	at = 0
	bQ = Fn3419(m, l3, an, b+56, b+72, l2, F, bP+13378, at)
	a = m.M
	if bQ < at {
		goto e
	}
	goto t
r:
	if l2 != 2 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto h
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bK = m.G1
	aq = 0
	bL = Fn3419(m, l3, an, b+56, b+72, l2, F, bK+13378, aq)
	a = m.M
	if bL < aq {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto s
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bU == 0 {
		goto K
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bV == 0 {
		goto L
	}
	ay = n + 4
	if ay != 2 {
		n = ay
		o = o + 16
		goto P
	}
	goto h
M:
	if aA == 0 {
		goto V
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	H = 913
	b0 = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	v = Fn3320(m, b1, b+60, -2147483647)
	a = m.M
	if v == aB {
		u = H
		goto b
	}
	ab = 0
	Fn3367(m, v, ab, ab, ab)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		u = H
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		u = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = H
	goto b
V:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G12
	b3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[159])))
	if aE != b2 {
		goto W
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ac&1 == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		d = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	d = p
u:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G12
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[160])))
	if cd != ce {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad&1 == 0 {
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL <= 1073741823 {
		goto aa
	}
	c = d
o:
	co = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aS {
		goto ab
	}
	cp = m.G12
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS + 1
ab:
	aT = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[161])))
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[162])))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ag, cr)
	a = m.M
	if x == 0 {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		f = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	f = x
v:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G23
	if cx == cy {
		goto ad
	}
	y = f
	r = 0
	a1 = b + 60
	a2 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	z = Fn3320(m, y, a1, a2)
	a = m.M
	if r == 0 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	cz = m.G12
	if z != 0 {
		goto af
	}
	N = 915
	t = cz
	C = c
q:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	bp = m.G1
	Fn3334(m, bp+13358, N, bp+2103)
	a = m.M
	O = 0
	if C == O {
		g = O
		goto c
	}
	i = O
	j = O
	l = C
i:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if j == 0 {
		g = i
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		g = i
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		g = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = i
	goto c
d:
	if q != 0 {
		d = q
		goto u
	}
	u = 914
	goto b
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aG != 0 {
		goto ah
	}
	aJ = aI
ai:
	cc = m.Env.PyLong_FromLong(m, aJ+7)
	a = m.M
	q = cc
	goto d
W:
	b9 = m.G34
	if aE != b9 {
		goto aj
	}
	cW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ca = m.Env.PyFloat_FromDouble(m, base.F64_add(cW, float64(7)))
	a = m.M
	q = ca
	goto d
X:
	aG = ac & 2
	aH = int32(uint32(ac) >> 3)
	if aH == 1 {
		goto ag
	}
	if aH != 2 {
		goto ak
	}
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bE = cS<<30 | cT
	if aG != 0 {
		goto al
	}
	bF = bE
am:
	b4 = m.Env.PyLong_FromLongLong(m, bF+7)
	a = m.M
	q = b4
	goto d
ak:
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, p)
	a = m.M
	q = b8
	goto d
al:
	bF = 0 - bE
	goto am
aj:
	cb = m.Env.PyNumber_Add(m, e, p)
	a = m.M
	q = cb
	goto d
ah:
	aJ = 0 - aI
	goto ai
z:
	if 1073741823 < af {
		c = I
		goto o
	}
	aR = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		c = I
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = I
	goto o
j:
	if w != 0 {
		goto an
	}
	N = 914
	t = d
	C = 0
	goto q
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aN != 0 {
		goto ap
	}
	ae = aP
aq:
	aQ = base.I32_div_s(ae, int32(8))
	cm = m.Env.PyLong_FromLong(m, aQ-base.B2i32(ae < aQ<<3))
	a = m.M
	w = cm
	goto j
Y:
	cl = m.Env.PyNumber_FloorDivide(m, d, aK)
	a = m.M
	w = cl
	goto j
Z:
	aN = ad & 2
	aO = int32(uint32(ad) >> 3)
	if aO == 1 {
		goto ao
	}
	if aO != 2 {
		goto ar
	}
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bG = cU<<30 | cV
	if aN != 0 {
		goto as
	}
	al = bG
at:
	bH = base.I64_div_s(al, int64(8))
	cg = m.Env.PyLong_FromLongLong(m, bH-base.I64_extend_i32_u(base.B2i32(al < bH<<3)))
	a = m.M
	w = cg
	goto j
aa:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	af = aM
	I = d
	goto z
ar:
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+116))
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	w = ck
	goto j
as:
	al = 0 - bG
	goto at
ap:
	ae = 0 - aP
	goto aq
an:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	af = cn
	I = w
	goto z
ac:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto A
	}
	cs = m.G18
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.G12
	cv = m.Env.PyErr_GivenExceptionMatches(m, aV, ct)
	a = m.M
	if cv != 0 {
		goto au
	}
	N = 915
	t = cu
	C = c
	goto q
A:
	cw = m.G12
	aW = Fn3337(m, ag)
	a = m.M
	if aW != 0 {
		f = aW
		goto v
	}
	N = 915
	t = cw
	C = c
	goto q
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	y = ah
	r = ai
	a1 = b + 56
	a2 = 2
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[163])))
	a7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	s = m.Env.PyObject_VectorcallMethod(m, cB, b+56, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		goto C
	}
	cC = m.G12
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = a9
	if a9 != 0 {
		goto C
	}
	cD = m.G12
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if s != 0 {
		goto ax
	}
	B = 915
k:
	bk = m.G1
	Fn3334(m, bk+13358, B, bk+2103)
	a = m.M
ay:
	i = 0
	j = s
	l = c
	goto i
az:
	if 1073741823 < L {
		goto E
	}
	bl = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bm = m.G1
	Fn3334(m, bm+13358, 916, bm+2103)
	a = m.M
	goto ay
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G12
	cF = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	if bc != cE {
		goto aA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj&1 == 0 {
		goto aB
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		h = c
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	h = c
F:
	k = Fn3461(m, h, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		goto aC
	}
	if 1073741823 < J {
		goto G
	}
	bh = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	K = m.Env.PyNumber_Rshift(m, s, k)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == 0 {
		goto az
	}
	if 1073741823 < L {
		i = K
		j = s
		l = c
		goto i
	}
	bi = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		i = K
		j = s
		l = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = K
	j = s
	l = c
	goto i
l:
	if A != 0 {
		h = A
		goto F
	}
	B = 916
	goto k
aA:
	cL = m.G34
	if bc != cL {
		goto aD
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cM = m.Env.PyFloat_FromDouble(m, base.F64_mul(cX, float64(8)))
	a = m.M
	A = cM
	goto l
aB:
	if aj&-8 != 8 {
		goto aE
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj&2 != 0 {
		goto aF
	}
	bg = bf
aG:
	cG = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bg)<<3)
	a = m.M
	A = cG
	goto l
aE:
	cH = m.G12
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cK = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	A = cK
	goto l
aF:
	bg = 0 - bf
	goto aG
aD:
	cN = m.Env.PyNumber_Multiply(m, c, bd)
	a = m.M
	A = cN
	goto l
aC:
	ak = 916
	if 1073741823 < J {
		B = ak
		goto k
	}
	bj = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		B = ak
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = ak
	goto k
}
func Fn5054(m *base.Module, l0 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[164]))) = l0
	B = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[165]))) = B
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
	aC = m.Env.PyImport_AddModuleRef(m, aB+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[166]))) = aC
	if aC == 0 {
		o = C
		goto e
	}
	aD = m.G1
	aE = m.Env.PyImport_AddModuleRef(m, aD+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[167]))) = aE
	if aE == 0 {
		o = C
		goto e
	}
	aF = 0
	R = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	bW = m.Env.PyObject_SetAttrString(m, bU, R+80526, bV)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T + 38558
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T + 43845
	aH = f + 32
	bY = m.Env.PyOS_snprintf(m, aH, int32(200), T+65154, f)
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
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[168]))) = aJ
	if aJ == V {
		o = V
		goto e
	}
	W = 0
	aK = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, aK+100125, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[169]))) = aL
	if aL == W {
		o = W
		goto e
	}
	X = 0
	aM = m.G1
	aN = m.Env.PyUnicode_FromStringAndSize(m, aM+100125, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[170]))) = aN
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+400992+D))))
	aP = b1 & 31
	aQ = 0
	E = m.Env.PyUnicode_DecodeUTF8(m, aO+401040+Z, aP, aQ)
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
	*(*int32)(unsafe.Add(a, uint32(b3+881332+D+24))) = F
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[171])))
	b6 = m.Env.PyObject_Hash(m, b5)
	a = m.M
	if b6 == -1 {
		d = h
		b = g
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[172])))
	b9 = m.Env.PyObject_Hash(m, b8)
	a = m.M
	if b9 == -1 {
		d = h
		b = g
		goto a
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[173])))
	cc = m.Env.PyObject_Hash(m, cb)
	a = m.M
	if cc == -1 {
		d = h
		b = g
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[174])))
	cf = m.Env.PyObject_Hash(m, ce)
	a = m.M
	if cf == -1 {
		d = h
		b = g
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[175])))
	ci = m.Env.PyObject_Hash(m, ch)
	a = m.M
	if ci == -1 {
		d = h
		b = g
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[176])))
	cl = m.Env.PyObject_Hash(m, ck)
	a = m.M
	if cl == -1 {
		d = h
		b = g
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[177])))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		d = h
		b = g
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[178])))
	cr = m.Env.PyObject_Hash(m, cq)
	a = m.M
	if cr == -1 {
		d = h
		b = g
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[179])))
	cu = m.Env.PyObject_Hash(m, ct)
	a = m.M
	if cu == -1 {
		d = h
		b = g
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[180])))
	cx = m.Env.PyObject_Hash(m, cw)
	a = m.M
	if cx == -1 {
		d = h
		b = g
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[181])))
	cA = m.Env.PyObject_Hash(m, cz)
	a = m.M
	if cA == -1 {
		d = h
		b = g
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[182])))
	if cC == 0 {
		goto B
	}
	ab = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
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
	cI = m.Env.PyDict_GetItemString(m, ac, cH+38558)
	a = m.M
	if cI != 0 {
		goto C
	}
	aS = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[164])))
	cK = m.Env.PyDict_SetItemString(m, ac, aS+38558, cJ)
	a = m.M
	if cK < 0 {
		goto f
	}
C:
	aT = 4
	aU = 1
	ad = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[165])))
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[179])))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[171])))
	cO = m.Env.PyDict_SetItem(m, cL, cM, cN)
	a = m.M
	if cO < 0 {
		d = aU
		b = aT
		goto a
	}
	ae = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[165])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[171])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[165])))
	cU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[178])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[164])))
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
	m.Env.PyErr_SetString(m, bT, bR+97172)
	a = m.M
	aw = -1
	goto m
a:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[164])))
	if cX == 0 {
		goto G
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[165])))
	if d^1|base.B2i32(cZ == 0) != 0 {
		goto d
	}
	c0 = m.G1
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[183])))
	if x == 0 {
		goto g
	}
	c1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[184])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[165])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[164])))
	if Q == 0 {
		goto c
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[164]))) = 0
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
	al = m.Env.PyCode_NewEmpty(m, a7+2001, a7+38553, b)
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
	m.Env.PyErr_SetString(m, c6, c4+38553)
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
	q = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[183])))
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
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[183]))) = L
	*(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[184]))) = 274877906945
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
	bg = m.Env.PyCode_NewEmpty(m, bf+2001, bf+38553, b)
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
	k = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[184])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[185])))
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
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[185]))) = bv
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[183]))) = as
	di = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[184])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[184])))
	bD = dk
X:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[184]))) = bD + 1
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
func Fn6174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, b9, b, e, ca, cb, aq, cc, cd, ce, R, ar, cf, cg, as, ch int32
	var ci, cj, d, ck, z, cl, cm, S, cn, co, cp, at, g, cq, cr, cs int32
	var ct, cu, T, au, av, aw, cv, A, ax, ay, cw, az, U, cx, aA, cy int32
	var cz, cA, cB, aB, cC, aC, V, cD, aD, cE, cF, t, aE, aF, aG, cG int32
	var cH, aH, W, cI, aI, cJ, cK, h, cL, aJ, X, cM, aK, cN, cO, o int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, cP, cQ, i, cR, cS, Y, Z, aT int32
	var aU, aV, aW, B, aX, aY, p, aa, cT, cU, q, aZ, C, a0, a1, a2 int32
	var a3, a4, cV, f, cW, a5, ab, cX, a6, cY, cZ, j, c0, a7, ac, c1 int32
	var a8, c2, c3, r, a9, ba, bb, c4, bc, ad, c5, bd, c6, c7, u, c8 int32
	var c9, ae, af, be, bf, bg, bh, bi, ag, D, bj, E, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, ah, bw, bx, v, by, da, db, dc int32
	var F, bz, bA, bB, bC, bD, bE, ai, bF, bG, L, bH, bI, w, bJ, bK int32
	var bL, dd, bM, de, aj, df, G, bN, bO, dg, dh, di, bP, x, bQ, ak int32
	var bR, bS, bT, bU, bV, al, am, an, ao, bW, s, y, H, I, J, K int32
	var bX, bY, bZ, b0, N, O, P, Q, b1, b2, k, l, n, b3, b4, b5 int32
	var b6, c, dj, b7, dk, b8 int32
	ap = 0
	b9 = m.G0
	b = b9 - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ca {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
		b8 = ap
	}
O:
	m.G0 = b + 32
	return b8
h:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b8 = dk
	goto O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6047(m, l0)
	a = m.M
	goto h
a:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dj == 0 {
		goto c
	}
	b7 = m.G1
	Fn6153(m)
	a = m.M
	Fn6036(m, b7+8508, c, b7+816)
	a = m.M
	goto c
b:
	if l == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		c = k
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		c = k
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = k
	goto a
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		k = N
		l = O
		n = P
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		k = N
		l = O
		n = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k = N
	l = O
	n = P
	goto b
d:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if s == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if K == 0 {
		k = H
		l = I
		n = J
		goto b
	}
	N = H
	O = I
	P = J
	Q = K
	goto n
k:
	bW = 0
	s = al
	y = am
	H = an
	I = bW
	J = ao
	K = bW
	goto d
p:
	bV = 0
	al = bV
	am = bT
	an = bU
	ao = bV
	goto k
q:
	bM = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[187])))
	aj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[188])))
	df = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, de, aj, df)
	a = m.M
	if G == 0 {
		goto P
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		x = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	x = G
r:
	bQ = 0
	Fn6069(m, x, bQ, bQ)
	a = m.M
	ak = 121
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bR {
		c = ak
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	if bS != 0 {
		c = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = ak
	goto a
e:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		goto c
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = bL + 1
	goto c
Q:
	w = 0
	bJ = 119
	if B == w {
		N = bJ
		O = w
		P = w
		Q = p
		goto n
	}
	s = w
	y = B
	H = bJ
	I = w
	J = w
	K = p
	goto d
N:
	if l2 != 0 {
		goto e
	}
	c = 122
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
R:
	da = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	F = m.Env.PyObject_VectorcallMethod(m, dc, b, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bB = 122
	if F == 0 {
		c = bB
		goto a
	}
	bC = Fn6152(m, l0, F, b+28)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if bC == 1 {
		goto S
	}
	if bC != 0 {
		c = bB
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
M:
	if l2 != 0 {
		goto q
	}
	c = 120
	goto a
L:
	cb = m.G5
	if l2 == cb {
		goto T
	}
	aq = 115
	if l2 == 0 {
		c = aq
		goto a
	}
	cc = m.G1
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+54604)
	a = m.M
	c = aq
	goto a
T:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cf = m.G11
	cg = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[186])))
	if ar == cf {
		goto U
	}
	ch = m.G33
	if ar != ch {
		goto V
	}
U:
	ci = Fn6151(m, R, as)
	a = m.M
	d = ci
W:
	if d != 0 {
		goto X
	}
	c = 116
	goto a
V:
	cj = m.Env.PyObject_GetItem(m, R, as)
	a = m.M
	d = cj
	goto W
X:
	ck = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[190])))
	cl = m.G5
	if z != cl {
		goto Y
	}
	cm = m.G5
	if d != cm {
		goto f
	}
	A = 1
g:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if A == 0 {
		goto l
	}
	cw = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[191])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aA == 0 {
		goto Z
	}
	cy = m.G9
	cz = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, U, az, cy)
	a = m.M
	aB = cz
aa:
	if 0 <= aB {
		goto ab
	}
	c = 117
	goto a
ac:
	cv = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(cv != 0)
	goto g
f:
	at = 116
	g = m.Env.PyObject_RichCompare(m, d, z, int32(2))
	a = m.M
	if g == 0 {
		bT = d
		bU = at
		goto p
	}
	cq = m.G9
	if g == cq {
		goto v
	}
	cr = m.G10
	if g == cr {
		goto v
	}
	cs = m.G5
	if g != cs {
		goto ad
	}
v:
	ct = m.G9
	T = base.B2i32(g == ct)
ae:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aw = 0
	if aw <= T {
		A = T
		goto g
	}
	al = aw
	am = d
	an = at
	ao = 0
	goto k
Y:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G34
	if S == cn {
		goto f
	}
	co = m.G12
	if S != co {
		goto af
	}
	if d != z {
		goto f
	}
	A = 1
	goto g
af:
	cp = m.G14
	if S != cp {
		goto f
	}
	if d != z {
		goto ac
	}
	A = 1
	goto g
ad:
	cu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	T = cu
	goto ae
Z:
	cA = m.G9
	cB = m.Env.PyObject_SetAttr(m, U, az, cA)
	a = m.M
	aB = cB
	goto aa
ab:
	cC = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[192])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aD == 0 {
		goto ag
	}
	cE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, V, aC)
	a = m.M
	t = cE
ah:
	aE = 118
	if t == 0 {
		c = aE
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	cG = m.G5
	if t == cG {
		goto l
	}
	cH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[192])))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aI == 0 {
		goto ai
	}
	cJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, W, aH)
	a = m.M
	h = cJ
aj:
	if h == 0 {
		c = aE
		goto a
	}
	cL = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[193])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aK == 0 {
		goto ak
	}
	cN = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, X, aJ)
	a = m.M
	o = cN
al:
	aL = 118
	if o == 0 {
		bT = h
		bU = aL
		goto p
	}
	aM = 0
	aN = Fn6162(m, h, o)
	a = m.M
	if aN < aM {
		al = o
		am = h
		an = aL
		ao = aM
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aN == 0 {
		goto l
	}
	aS = 119
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[194])))
	i = Fn6030(m, cQ)
	a = m.M
	if i == 0 {
		c = aS
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cS = m.G23
	if cR == cS {
		goto am
	}
	B = 0
	aX = b + 4
	aY = -2147483647
	p = i
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	aa = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[197])))
	if q == 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
ao:
	C = m.Env.PyObject_Vectorcall(m, p, aX, aY, q)
	a = m.M
	Fn6015(m, B)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if C == 0 {
		c = aS
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		f = C
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = cV
ap:
	cW = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[198])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a6 == 0 {
		goto aq
	}
	cY = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, ab, a5)
	a = m.M
	j = cY
ar:
	if j != 0 {
		goto as
	}
	k = 120
	l = f
	n = 0
	goto b
ag:
	cF = m.Env.PyObject_GetAttr(m, V, aC)
	a = m.M
	t = cF
	goto ah
ai:
	cK = m.Env.PyObject_GetAttr(m, W, aH)
	a = m.M
	h = cK
	goto aj
ak:
	cO = m.Env.PyObject_GetAttr(m, X, aJ)
	a = m.M
	o = cO
	goto al
am:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
at:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	B = Z
	aX = b
	aY = 2
	p = Y
	goto an
aq:
	cZ = m.Env.PyObject_GetAttr(m, ab, a5)
	a = m.M
	j = cZ
	goto ar
as:
	c0 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[199])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a8 == 0 {
		goto av
	}
	c2 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ac, a7)
	a = m.M
	r = c2
aw:
	a9 = 120
	ba = 0
	if r != 0 {
		goto ax
	}
	bb = 0
	s = ba
	y = j
	H = a9
	I = f
	J = bb
	K = bb
	goto d
av:
	c3 = m.Env.PyObject_GetAttr(m, ac, a7)
	a = m.M
	r = c3
	goto aw
ax:
	c4 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[189])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bd == 0 {
		goto ay
	}
	c6 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ad, bc)
	a = m.M
	u = c6
az:
	if u != 0 {
		goto aA
	}
	s = ba
	y = j
	H = a9
	I = f
	J = r
	K = 0
	goto d
ay:
	c7 = m.Env.PyObject_GetAttr(m, ad, bc)
	a = m.M
	u = c7
	goto az
aA:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G23
	if c8 == c9 {
		goto aB
	}
	bi = b | 4
	ag = 0
	D = f
	bj = -2147483645
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	E = Fn6031(m, D, bi, bj)
	a = m.M
	Fn6015(m, ag)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	bs = 120
	if E == 0 {
		c = bs
		goto a
	}
	bt = Fn6152(m, l0, E, b+28)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if bt == 1 {
		goto aD
	}
	if bt != 0 {
		c = bs
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto q
aB:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bf {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf + 1
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bi = b
	ag = af
	D = ae
	bj = 4
	goto aC
aD:
	Fn6057(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
S:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
P:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto K
	}
	dg = m.G18
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bO, dh)
	a = m.M
	if di != 0 {
		goto aG
	}
	c = 121
	goto a
K:
	bP = Fn6039(m, aj)
	a = m.M
	if bP != 0 {
		x = bP
		goto r
	}
	c = 121
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6206(m, l0)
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
	Fn6309(m)
	a = m.M
	Fn6196(m, bw+89794, c, bw+1207)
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
	n = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[201])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[202])))
	C = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483644), n)
	a = m.M
	Fn6180(m, B)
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
	Fn6216(m, l0+16)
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
	cd = m.G23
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
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[203])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[204])))
	if aq == b2 {
		goto Y
	}
	b4 = m.G33
	if aq != b4 {
		goto Z
	}
Y:
	b5 = Fn6306(m, K, ar)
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
	m.Env.PyErr_SetString(m, bF, bD+54604)
	a = m.M
	c = Y
	goto a
ac:
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bG = m.G11
	bH = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[200])))
	if Z == bG {
		goto ad
	}
	bI = m.G33
	if Z != bI {
		goto ae
	}
ad:
	bJ = Fn6306(m, G, aa)
	a = m.M
	e = bJ
af:
	D = 78
	if e == 0 {
		c = D
		goto a
	}
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[205])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[206])))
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
	aj = Fn6307(m, l0, t, b+28)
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
	bO = m.G34
	if H == bO {
		goto h
	}
	bP = m.G12
	if H != bP {
		goto al
	}
	if e != r {
		goto h
	}
	s = 0
	goto i
al:
	bQ = m.G14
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
	b7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[207])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[208])))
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
	b9 = m.G18
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, au, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	c = 83
	goto a
y:
	av = Fn6237(m, N)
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
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[203])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[210])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[211])))
	aS = Fn6308(m, cm, cn)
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
	cq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[212])))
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
	l = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[201])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[213])))
	y = m.Env.PyObject_VectorcallMethod(m, cu, b, int32(-2147483647), l)
	a = m.M
	Fn6180(m, x)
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
	cx = m.G23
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
	A = Fn6194(m, z, a4, a5)
	a = m.M
	Fn6180(m, T)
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
	a9 = Fn6307(m, l0, A, b+28)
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
	bl = Fn6307(m, l0, C, b+28)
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
	Fn6216(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
}
func Fn7607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, b, f, bE, I, J, ag, K, ah, L, ai, N, aj, O, ak, P int32
	var al, Q, am, R, an, bF, bG, bH, bI, S, ao, bJ, bK, ap, bL, bM int32
	var bN, bO, aq, bP, bQ, bR, bS, ar, bT, bU, as, bV, k, at, l, au int32
	var bW, av, bX, aw, n, bY, T, bZ, U, ax, V, ay, W, az, X, aA int32
	var Y, aB, Z, aC, aa, aD, ab, aE, b0, b1, ac, aF, b2, b3, aG, b4 int32
	var b5, b6, b7, aH, b8, b9, ca, cb, aI, cc, cd, aJ, ce, o, aK, ad int32
	var aL, cf, aM, cg, aN, g, ch, aO, aP, ci, cj, ck, h, i, cl, cm int32
	var cn, co, cp, c, ae, aQ, af, aR, aS, d, aT, cq, cr, p, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, e, q, a5, a6, r, a7, a8 int32
	var s, a9, ba, t, bb, bc, u, bd, be, v, bf, bg, w, bh, bi, x int32
	var bj, bk, bl, y, cs, ct, cu, z, bm, bn, A, bo, bp, B, bq, br int32
	var C, bs, bt, D, bu, bv, E, bw, bx, F, by, bz, G, bA, bB, bC int32
	var j int32
	var H, cv, cw, cx, cy int64
	_, _, _ = ch, ck, cu
	bD = m.G0
	b = bD - 144
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	f = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	cv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	if l3 == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto B
	case 8:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58702
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 20997
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	aO = g + 4790
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 2 {
		goto R
	}
	aP = 8
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, g+99579, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	bC = m.G1
	Fn7374(m, bC+58673, 137, bC+1651)
	a = m.M
	j = 0
c:
	m.G0 = b + 144
	return j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 58702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 20997
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, y+99579, b+32)
	a = m.M
	goto e
a:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		af = ae
		goto T
	}
	aQ = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	af = aQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	d = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[222])))
	if d == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
V:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[223])))
	p = m.Env.PyObject_VectorcallMethod(m, cr, b+96, int32(-2147483646), d)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if p == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		e = a0
		goto G
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	e = a2
G:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		j = e
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		j = e
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = e
	goto c
t:
	switch l2 + -2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto W
	default:
		goto O
	}
u:
	bF = m.G1
	bG = Fn7584(m, l3, l1+l2<<2, b+96, b+64, l2, I, bF+58702)
	a = m.M
	if bG < 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH != 0 {
		goto X
	}
	bI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[219])))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ != 0 {
		goto Z
	}
	bK = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ap {
		goto aa
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ap + 1
aa:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bN != 0 {
		goto ab
	}
	bO = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aq {
		goto ac
	}
	bP = m.G10
	*(*int32)(unsafe.Add(a, uint32(bP))) = aq + 1
ac:
	bQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bR != 0 {
		goto ad
	}
	bS = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ar {
		goto ae
	}
	bT = m.G10
	*(*int32)(unsafe.Add(a, uint32(bT))) = ar + 1
ae:
	bU = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
ad:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		l = as
		goto af
	}
	bV = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[220])))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
af:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au != 0 {
		n = au
		goto ah
	}
	bW = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto ai
	}
	bX = m.G10
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
ai:
	aw = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	n = aw
ah:
	if 1 < uint32(l2) {
		h = l
		i = n
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bY == 0 {
		bl = l2
		goto C
	}
	T = l2 + 1
	if T == 2 {
		h = l
		i = n
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if bZ == 0 {
		bl = T
		goto C
	}
	h = l
	i = n
	goto a
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto x
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	goto y
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto z
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto A
N:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	goto B
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b0 != 0 {
		goto at
	}
	b1 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[219])))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b2 != 0 {
		goto av
	}
	b3 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aG {
		goto aw
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aG + 1
aw:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
av:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b6 != 0 {
		goto ax
	}
	b7 = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aH {
		goto ay
	}
	b8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b8))) = aH + 1
ay:
	b9 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
ax:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ca != 0 {
		goto az
	}
	cb = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aI {
		goto aA
	}
	cc = m.G10
	*(*int32)(unsafe.Add(a, uint32(cc))) = aI + 1
aA:
	cd = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ != 0 {
		ad = aJ
		goto aB
	}
	ce = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[220])))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	ad = o
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL != 0 {
		h = ad
		i = aL
		goto a
	}
	cf = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aM {
		goto aD
	}
	cg = m.G10
	*(*int32)(unsafe.Add(a, uint32(cg))) = aM + 1
aD:
	aN = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	h = ad
	i = aN
	goto a
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto H
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto I
K:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	goto J
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	goto K
M:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto L
W:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	goto M
P:
	aO = g + 5543
	goto Q
R:
	aP = 2
	goto S
d:
	a4 = m.G1
	Fn7374(m, a4+58673, 147, a4+1651)
	a = m.M
	e = 0
	goto G
U:
	if 1073741823 < af {
		goto d
	}
	a3 = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
}
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7759(m, l0)
	a = m.M
	goto g
a:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if db == 0 {
		goto d
	}
	b7 = m.G1
	Fn7955(m)
	a = m.M
	Fn7746(m, b7+57928, c, b7+2212)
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
	Fn7769(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
n:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto b
j:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = m.G23
	if cZ == c0 {
		goto Q
	}
	y = f
	q = 0
	bu = b | 4
	bv = -2147483647
R:
	ag = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[225])))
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
	bj = Fn7954(m, l0, I, b+28)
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
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[229])))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[230])))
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
	Fn7781(m, G, a8, a8)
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
	av = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[231])))
	if au == cn {
		goto aa
	}
	cp = m.G33
	if au != cp {
		goto ab
	}
aa:
	cq = Fn7987(m, T, av)
	a = m.M
	g = cq
ac:
	if g == 0 {
		c = ao
		goto a
	}
	cs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[224])))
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
	m.Env.PyErr_SetString(m, ce, cc+54604)
	a = m.M
	c = al
	goto a
ag:
	cf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[224])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[224])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[232])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[233])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[225])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[234])))
	j = Fn7743(m, cK)
	a = m.M
	if j == 0 {
		c = N
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cM = m.G23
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
	cO = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	o = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[228])))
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
	Fn7707(m, O)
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
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bd, cS)
	a = m.M
	if cT != 0 {
		goto at
	}
	c = 300
	goto a
G:
	be = Fn7753(m, ac)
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
	c6 = m.G23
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
	L = Fn7744(m, K, bM, bL, bN)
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
	bT = Fn7954(m, l0, L, b+28)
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
func Fn9144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, b, ai, b2, E, aj, R, ak, S, al, b3, b4, T, am, U, an int32
	var F, b5, b6, b7, b8, b9, ao, V, W, ap, ca, aq, ar, X, v, w int32
	var cb, cc, cd, ce, as, cf, at, au, c, cg, av, ch, ci, f, aw, ax int32
	var cj, ay, az, ck, cl, cm, aA, cn, aB, G, aC, aD, co, aE, cp, aF int32
	var cq, cr, g, Y, cs, ct, cu, cv, aG, aH, aI, aJ, aK, cw, aL, cx int32
	var aM, cy, cz, h, aN, aO, cA, cB, aP, aQ, aR, Z, aS, aT, aU, d int32
	var aV, cC, cD, aW, aX, aY, H, cE, aZ, e, aa, I, q, r, cF, cG int32
	var a0, cH, ab, a1, ac, a2, ad, a3, ae, a4, a5, cI, cJ, cK, a6, a7 int32
	var a8, a9, ba, bb, i, bc, bd, be, bf, cL, cM, J, bg, bh, af, bi int32
	var bj, cN, bk, cO, bl, cP, cQ, j, bm, cR, cS, cT, cU, bn, bo, bp int32
	var bq, cV, br, cW, bs, cX, cY, k, bt, bu, cZ, c0, bv, K, bw, ag int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, n, s, t, u, l int32
	var bI, bJ, bK, bL, ah, bM, x, y, z, bN, o, A, p, bO, bP, bQ int32
	var bR, B, L, bS, bT, N, bU, bV, C, O, c1, c2, c3, P, bW, bX int32
	var Q, bY, bZ, b0, D int32
	var c4 int64
	var c5 float64
	_, _ = b7, c3
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	c4 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto t
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto u
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 19142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 20997
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+99579, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	b0 = m.G1
	Fn8917(m, b0+19112, 925, b0+2374)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 19142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 20997
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, O+99579, b+32)
	a = m.M
	goto c
N:
	C = v + 2
	goto b
O:
	C = v + 3
	goto b
f:
	cf = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[237])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if av == 0 {
		goto P
	}
	ch = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = ch
Q:
	aw = 0
	ax = 926
	if f == aw {
		ah = ax
		goto k
	}
	cj = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[238])))
	if f != ay {
		goto R
	}
	G = 1
l:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if G != 0 {
		goto S
	}
	co = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[239])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aF == 0 {
		goto T
	}
	cq = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	g = cq
U:
	Y = 0
	if g == Y {
		x = Y
		y = ax
		z = Y
		goto g
	}
	cs = m.G9
	if g == cs {
		goto w
	}
	ct = m.G10
	if g == ct {
		goto w
	}
	cu = m.G5
	if g != cu {
		goto V
	}
w:
	cv = m.G9
	aI = base.B2i32(g == cv)
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aI == 0 {
		goto X
	}
S:
	cw = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[240])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aM == 0 {
		goto Y
	}
	cy = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cy
Z:
	aN = 927
	if h == 0 {
		ah = aN
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aP = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, cB, b+56, int32(-2147483646), aP)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto m
	}
	Z = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		aT = Z
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS
ab:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if aQ != 0 {
		B = aQ
		goto ac
	}
	x = aP
	y = aN
	z = 0
g:
	bN = m.G1
	Fn8917(m, bN+19112, y, bN+2374)
	a = m.M
	o = x
	A = aw
	p = z
h:
	if p == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	B = A
ac:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		D = B
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		D = B
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		D = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = B
	goto e
y:
	ao = (2 - l2) & 3
	if ao == 0 {
		X = l2
		goto ad
	}
	V = l2
	W = b + 72 + l2<<2
	ap = ao
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if ca == 0 {
		C = V
		goto b
	}
	aq = V + 1
	ar = ap + -1
	if ar != 0 {
		V = aq
		W = W + 4
		ap = ar
		goto ae
	}
	X = aq
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = X
	w = b + 72 + X<<2
af:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if cb == 0 {
		C = v
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cc != 0 {
		goto ag
	}
	C = v + 1
	goto b
K:
	b8 = m.G1
	b9 = Fn9042(m, l3, aj, b+56, b+72, l2, E, b8+19142)
	a = m.M
	if b9 < 0 {
		goto c
	}
	goto y
t:
	if l2 != 2 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto f
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	b3 = m.G1
	b4 = Fn9042(m, l3, aj, b+56, b+72, l2, E, b3+19142)
	a = m.M
	if b4 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto u
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cd == 0 {
		goto N
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ce == 0 {
		goto O
	}
	as = v + 4
	if as != 2 {
		v = as
		w = w + 16
		goto af
	}
	goto f
P:
	ci = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = ci
	goto Q
k:
	bM = 0
	x = bM
	y = ah
	z = bM
	goto g
a:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if l == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	x = s
	y = t
	z = u
	goto g
A:
	bH = 0
	n = bE
	s = bH
	t = bF
	u = bG
	l = bH
	goto a
B:
	bE = bC
	bF = 926
	bG = bD
	goto A
R:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ck = m.G12
	if az == ck {
		cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
		G = cl & 1
		goto l
	}
	cm = m.G34
	if az == cm {
		c5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
		G = base.F64_eq(c5, float64(0))
		goto l
	}
	aA = 0
	cn = m.Env.PyObject_RichCompare(m, f, ay, int32(2))
	a = m.M
	aB = Fn9056(m, cn)
	a = m.M
	if aB < aA {
		bC = f
		bD = aA
		goto B
	}
	G = aB
	goto l
X:
	d = m.Env.PyObject_GetIter(m, au)
	a = m.M
	if d != 0 {
		goto al
	}
	ah = 929
	goto k
T:
	cr = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	g = cr
	goto U
V:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aH < aG {
		bC = g
		bD = aG
		goto B
	}
	aI = aH
	goto W
Y:
	cz = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = cz
	goto Z
al:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = m.G31
	if aV == cC {
		goto am
	}
	cD = m.G32
	if aV != cD {
		goto an
	}
am:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		e = d
		aa = aW
		I = aW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
	aY = 0
	e = d
	aa = aY
	I = aY
C:
	q = 0
	r = aa
ao:
	if I != 0 {
		goto ap
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G31
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != cG {
		goto aq
	}
	if a0 <= r {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(cH+r<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a1 < 1073741824 {
		ad = ab
		a3 = a1
		goto D
	}
	ae = ab
E:
	i = ae
	bc = r + 1
ar:
	if q == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	J = m.Env.PyObject_VectorcallMethod(m, cM, b+56, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	af = 0
	if J != 0 {
		goto at
	}
	n = e
	s = i
	t = 931
	u = d
	l = af
	goto a
an:
	H = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if H == 0 {
		x = 0
		y = 930
		z = d
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+112))
	if aZ != 0 {
		e = H
		aa = -1
		I = aZ
		goto C
	}
	bE = H
	bF = 930
	bG = d
	goto A
au:
	cV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[240])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bs == 0 {
		goto av
	}
	cX = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	k = cX
aw:
	bt = 933
	if k != 0 {
		goto ax
	}
	n = e
	s = i
	t = bt
	u = d
	l = af
	goto a
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		bb = a8
		goto ay
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	bb = ba
ay:
	o = q
	A = bb
	p = d
	goto h
ap:
	a4 = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a4 != 0 {
		i = a4
		bc = r
		goto ar
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto i
	}
	cI = m.G27
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = Fn8951(m, a5, cJ)
	a = m.M
	if cK != 0 {
		goto az
	}
	n = e
	s = q
	t = 930
	u = d
	l = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	ae = ad
	goto E
aq:
	if a0 <= r {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+16+r<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		ae = ac
		goto E
	}
	ad = ac
	a3 = a2
	goto D
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
at:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	cN = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[239])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bl == 0 {
		goto aA
	}
	cP = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	j = cP
aB:
	bm = 932
	if j != 0 {
		goto aC
	}
	n = e
	s = i
	t = bm
	u = d
	l = af
	goto a
aA:
	cQ = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	j = cQ
	goto aB
aC:
	cR = m.G9
	if j == cR {
		goto I
	}
	cS = m.G10
	if j == cS {
		goto I
	}
	cT = m.G5
	if j != cT {
		goto aD
	}
I:
	cU = m.G9
	bo = base.B2i32(j == cU)
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if bo == 0 {
		q = i
		r = bc
		goto ao
	}
	goto au
aD:
	bn = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bn {
		bo = bn
		goto aE
	}
	n = e
	s = i
	t = bm
	u = d
	l = j
	goto a
av:
	cY = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	k = cY
	goto aw
ax:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bu + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bv = 0
	K = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483646), bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto s
	}
	ag = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		by = ag
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto s
	}
	by = bx
aG:
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if K == 0 {
		n = e
		s = i
		t = bt
		u = d
		l = bv
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(bA <= 1073741823) {
		o = i
		A = K
		p = d
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		o = i
		A = K
		p = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = i
	A = K
	p = d
	goto h
}
func Fn9527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bJ, b, bK, P, Q, aa, R, bL, bM, l, C, bN, bO, bP, D int32
	var ab, j, S, bQ, ac, bR, ad, bS, E, bT, bU, bV, ae, af, bW, h int32
	var bX, ag, ah, n, bY, ai, aj, ak, c, bZ, al, am, o, an, ao, ap int32
	var F, b0, p, aq, b1, G, T, ar, as, at, au, z, t, av, aw, ax int32
	var A, ay, az, aA, aB, aC, aD, aE, aF, aG, H, b2, U, q, b3, aH int32
	var V, aI, W, aJ, b4, r, d, e, b5, aK, b6, aL, b7, b8, b9, ca int32
	var aM, aN, u, v, i, w, cb, aO, cc, aP, aQ, aR, aS, aT, aU, cd int32
	var aV, ce, aW, cf, cg, ch, aX, ci, cj, ck, cl, f, aY, aZ, a0, a1 int32
	var cm, cn, co, cp, cq, X, a2, a3, cr, I, s, a4, J, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, K, bi, bj, bk, bl, bm int32
	var bn, cs, ct, bo, cu, cv, cw, cx, x, bp, bq, br, bs, bt, cy, cz int32
	var Y, bu, bv, cA, cB, g, L, bw, bx, k, N, by, bz, bA, bB, bC int32
	var bD, bE, bF, y, O, bG, bH, bI, B int32
	var cC int64
	_, _ = bP, bV
	Z = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bK = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == Z {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 32519
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+99579, b)
	a = m.M
b:
	bI = m.G1
	Fn9343(m, bI+32462, 636, bI+2269)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if h != 0 {
		goto R
	}
	k = 0
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	bC = m.G1
	Fn9343(m, bC+32462, 643, bC+2269)
	a = m.M
	y = 0
A:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		B = y
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		B = y
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		B = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = y
	goto d
S:
	bW = m.Env.PyObject_GetAttr(m, j, ac)
	a = m.M
	h = bW
	goto z
T:
	if l == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bQ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[244])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ad == S {
		goto S
	}
	bS = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, j, ac)
	a = m.M
	h = bS
	goto z
x:
	if l2 != 1 {
		goto Q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	j = D
	goto h
y:
	R = 0
	bL = m.G1
	bM = Fn9435(m, l3, l1+l2<<2, b+56, R, b+52, l2, P, bL+32519, R)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < R {
		goto T
	}
	if l2 != 0 {
		j = l
		goto h
	}
	if l != 0 {
		j = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 32519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 100125
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+99579, b+32)
	a = m.M
	goto b
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto y
c:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		y = bD
		goto A
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	y = bF
	goto A
R:
	bX = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[245])))
	n = m.Env.X_PyType_Lookup(m, ag, ah)
	a = m.M
	if n == 0 {
		goto W
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bY)+136))
	if ai != 0 {
		goto X
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	c = n
B:
	bZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[246])))
	o = m.Env.X_PyType_Lookup(m, al, am)
	a = m.M
	if o == 0 {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if ao != 0 {
		goto Z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = o
	aq = an
ab:
	b1 = m.G23
	if aq == b1 {
		goto ac
	}
	z = p
	t = 0
	av = b + 60
	aw = -2147483648
ad:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	A = Fn9355(m, z, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if t == ax {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	if A == aC {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto E
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	U = b2
ae:
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	if q == 0 {
		goto af
	}
	b3 = m.G5
	if q != b3 {
		goto ag
	}
af:
	aH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aH != 0 {
		U = aH
		goto ae
	}
	V = 0
	r = V
	d = V
	e = V
ah:
	b5 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[247])))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aL == 0 {
		goto ai
	}
	b7 = m.G10
	b8 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, j, aK, b7)
	a = m.M
	aM = b8
aj:
	if -1 < aM {
		goto ak
	}
	aN = m.G1
	Fn9343(m, aN+32462, 644, aN+2269)
	a = m.M
	Fn9344(m, H, b+76, b+72, b+68)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	w = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if w == 0 {
		s = i
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+64))
	if aO != 0 {
		goto al
	}
	cc = m.Env.PyObject_Call(m, c, w, int32(0))
	a = m.M
	f = cc
F:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if f == 0 {
		s = i
		goto k
	}
	cm = m.G9
	if f == cm {
		goto I
	}
	cn = m.G10
	if f == cn {
		goto I
	}
	co = m.G5
	if f != co {
		goto am
	}
I:
	cp = m.G9
	X = base.B2i32(f == cp)
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if X < 0 {
		s = i
		goto k
	}
	if X != 0 {
		goto ao
	}
	cr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, cr, u, v, i)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	s = I
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = r
	if J == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		g = s
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		g = s
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		g = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = s
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		k = g
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		k = g
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = g
	goto e
n:
	g = 0
	goto a
W:
	cA = m.G4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetObject(m, cB, ah)
	a = m.M
	goto n
X:
	ak = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, n, h, ag)
	a = m.M
	if ak == 0 {
		goto n
	}
	c = ak
	goto B
j:
	Y = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		g = Y
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = Y
	goto a
Y:
	cy = m.G4
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetObject(m, cz, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
Z:
	F = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, o, h, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	if F == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = F
	aq = b0
	goto ab
ac:
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ap:
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto K
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	z = G
	t = T
	av = b + 56
	aw = 1
	goto ad
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
ar:
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
as:
	b4 = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	d = b4
	e = W
	goto ah
ai:
	b9 = m.G10
	ca = m.Env.PyObject_SetAttr(m, j, aK, b9)
	a = m.M
	aM = ca
	goto aj
L:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto c
o:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if x == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto c
	}
	bt = x
	goto L
at:
	cs = m.G1
	ct = m.Env.Py_EnterRecursiveCall(m, cs+10430)
	a = m.M
	if ct != 0 {
		goto N
	}
	bo = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bo != 0 {
		x = bo
		goto o
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu != 0 {
		goto N
	}
	cv = m.G1
	cw = m.G19
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+41256)
	a = m.M
N:
	x = 0
	goto o
ao:
	if u == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bh = *(*int32)(unsafe.Add(a, uint32(H)+92))
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = r
	if K == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if d == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn == 0 {
		bt = d
		goto L
	}
	goto c
al:
	cg = m.G1
	ch = m.Env.Py_EnterRecursiveCall(m, cg+10430)
	a = m.M
	if ch != 0 {
		goto O
	}
	aX = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, w, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aX != 0 {
		f = aX
		goto F
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci != 0 {
		goto O
	}
	cj = m.G1
	ck = m.G19
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+41256)
	a = m.M
O:
	f = 0
	goto F
ak:
	if e == 0 {
		goto u
	}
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
	if r == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cd = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[248])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if aW != 0 {
		goto at
	}
	cf = m.Env.PyObject_Call(m, c, aV, int32(0))
	a = m.M
	x = cf
	goto o
am:
	cq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	X = cq
	goto an
}
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cN = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[243])))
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
	bV = Fn9435(m, l3, l1+l2<<2, b+56, 0, b+52, ak, S, bU+3807, al)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[249])))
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
	Fn9343(m, bK+3778, 892, bK+2269)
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
	Fn9343(m, bR+3778, 887, bR+2269)
	a = m.M
	B = R
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 3807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 100125
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Q+99579, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 3807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 100125
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, D+99579, b)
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
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[245])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[246])))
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
	b7 = m.G23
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
	y = Fn9355(m, x, aO, aP)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[250])))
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
	Fn9327(m, J)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9327(m, cD)
	a = m.M
	bu = m.G1
	Fn9343(m, bu+3778, 893, bu+2269)
	a = m.M
	Fn9344(m, z, b+76, b+72, b+68)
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
	j = Fn9356(m, c, A, 0)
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
	cE = m.G9
	if j == cE {
		goto A
	}
	cF = m.G10
	if j == cF {
		goto A
	}
	cG = m.G5
	if j != cG {
		goto ao
	}
A:
	cH = m.G9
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
	Fn9433(m, cJ, ad, ae, w)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = K
m:
	Fn9345(m, z, s, G, t)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[251])))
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
	cl = m.Env.Py_EnterRecursiveCall(m, ck+10430)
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
	co = m.G19
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+41256)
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
	bl = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[248])))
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
	cu = m.Env.Py_EnterRecursiveCall(m, ct+10430)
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
	cx = m.G19
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+41256)
	a = m.M
J:
	v = 0
	goto H
aq:
	Fn9327(m, ad)
	a = m.M
	Fn9327(m, ae)
	a = m.M
	Fn9327(m, w)
	a = m.M
	Fn9345(m, z, s, G, t)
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
func Fn10221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, W, cb, X, Y, aA, Z, aB, aa, aC, ab, aD, ac, cc, cd int32
	var aE, ce, A, aF, ad, aG, cf, aH, cg, aI, ae, aJ, ch, aK, ci, aL int32
	var af, cj, B, ck, cl, cm, C, aM, aN, p, D, aO, aP, E, aQ, aR int32
	var aS, F, aT, ag, ah, ai, aj, aU, cn, G, aV, ak, co, aW, cp, aX int32
	var al, cq, aY, cr, aZ, d, e, H, c, a0, a1, a2, cs, ct, cu, cv int32
	var cw, cx, q, cy, a3, a4, a5, cz, cA, cB, I, a6, a7, J, a8, a9 int32
	var K, ba, bb, bc, bd, cC, be, cD, cE, bf, cF, cG, t, am, bg, bh int32
	var bi, an, cH, cI, cJ, cK, u, cL, bj, ao, bk, cM, bl, cN, bm, bn int32
	var bo, bp, bq, br, cO, cP, ap, bs, cQ, cR, L, cS, bt, cT, bu, cU int32
	var k, cV, cW, aq, bv, cX, cY, N, cZ, bw, c0, bx, c1, l, by, c2 int32
	var c3, O, bz, bA, bB, bC, v, w, r, bD, c4, ar, c5, x, bE, bF int32
	var c6, c7, c8, bG, j, c9, da, as, at, bH, bI, bJ, bK, y, s, bL int32
	var bM, bN, bO, bP, bQ, bR, f, g, h, i, bS, au, bT, bU, bV, db int32
	var av, aw, ax, ay, az, bW, P, Q, R, bX, bY, n, o, bZ, b0, S int32
	var b1, b2, T, b3, b4, U, b5, b6, V, b7, b8, z int32
	var b9, dc, dd int64
	_, _, _ = cm, cy, cB
	ca = m.G0
	b = ca - 112
	m.G0 = b
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	W = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	dc = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto g
	}
	if X == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 47725
	cy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	a3 = q + 4790
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 1 {
		goto O
	}
	a4 = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	if l2 < 1 {
		goto Q
	}
	a5 = q + 20997
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, q+99579, b)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bc = m.G1
	Fn9973(m, bc+47712, 1020, bc+2323)
	a = m.M
	z = 0
c:
	m.G0 = b + 112
	return z
d:
	if n == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		z = o
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		z = o
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		z = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	z = o
	goto c
x:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		n = P
		o = R
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		n = P
		o = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = P
	o = R
	goto d
y:
	if 1073741823 < aw {
		goto z
	}
	bW = aw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	if ay == 0 {
		n = ax
		o = az
		goto d
	}
	P = ax
	Q = ay
	R = az
	goto x
A:
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	av = au
	aw = db
	ax = bT
	ay = bU
	az = bV
	goto y
a:
	bS = m.G1
	Fn9973(m, bS+47712, i, bS+2323)
	a = m.M
	au = f
	bT = g
	bU = h
	bV = 0
	goto A
e:
	bD = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[257])))
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[258])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c4, ar, c5)
	a = m.M
	if x == 0 {
		goto S
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		j = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bE + 1
	j = x
B:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	da = m.G23
	if c9 == da {
		goto T
	}
	y = j
	s = 0
	bL = b + 68
	bM = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bN = Fn9963(m, y, bL, bM)
	a = m.M
	if s == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if bN == 0 {
		goto p
	}
	au = r
	bT = v
	bU = w
	bV = bN
	goto A
D:
	if bp != 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq <= 1073741823 {
		goto W
	}
	P = d
	Q = e
	R = c
	goto x
X:
	cC = m.G5
	if e == cC {
		goto Y
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	bf = 1069
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	t = Fn9963(m, cG, b+68, -2147483647)
	a = m.M
	if t == be {
		f = c
		g = d
		h = e
		i = bf
		goto a
	}
	am = 0
	Fn10006(m, t, am, am, am)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		f = c
		g = d
		h = e
		i = bf
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	bi = 1069
	if bh != 0 {
		f = c
		g = d
		h = e
		i = bi
		goto a
	}
	bn = t
	bo = bi
Z:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	f = c
	g = d
	h = e
	i = bo
	goto a
aa:
	bd = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bd {
		bp = bd
		goto D
	}
	f = c
	g = d
	h = e
	i = 1060
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+87)))
	if ct&16 == 0 {
		goto X
	}
	cu = m.G9
	if c == cu {
		goto E
	}
	cv = m.G10
	if c == cv {
		goto E
	}
	cw = m.G5
	if c != cw {
		goto aa
	}
E:
	cx = m.G9
	bp = base.B2i32(c == cx)
	goto D
s:
	p = 0
	switch l2 + -1 {
	case 0:
		ag = p
		ah = p
		ai = p
		goto F
	case 1:
		aR = p
		aS = p
		goto G
	case 2:
		aP = p
		goto H
	case 3:
		goto ae
	default:
		goto L
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
t:
	ac = 0
	cc = m.G1
	cd = Fn10103(m, l3, l1+l2<<2, b+64, ac, b+96, l2, X, cc+47725, ac)
	a = m.M
	if cd < ac {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE != 0 {
		ad = aE
		goto af
	}
	ce = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[255])))
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	ad = A
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG != 0 {
		ae = aG
		goto ah
	}
	cf = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aH {
		goto ai
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aH + 1
ai:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	ae = aI
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != 0 {
		af = aJ
		goto aj
	}
	ch = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aK {
		goto ak
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aK + 1
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	af = aL
aj:
	if l2 != 0 {
		d = af
		e = ae
		H = ad
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cj != 0 {
		d = af
		e = ae
		H = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 47725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 100125
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, B+99579, b+32)
	a = m.M
	goto g
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	goto t
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	goto v
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	goto w
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	if ai != 0 {
		ak = ai
		goto aq
	}
	cn = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[255])))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	ak = G
aq:
	if ah != 0 {
		al = ah
		goto as
	}
	co = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aW {
		goto at
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aW + 1
at:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	al = aX
as:
	if ag != 0 {
		d = ag
		e = al
		H = ak
		goto f
	}
	cq = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aY {
		goto au
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aY + 1
au:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	d = aZ
	e = al
	H = ak
	goto f
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	ag = aR
	ah = aS
	ai = F
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	aR = aP
	aS = E
	goto G
ae:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	aP = D
	goto H
M:
	a3 = q + 5543
	goto N
O:
	a4 = 1
	goto P
Q:
	a5 = q + 100125
	goto R
Y:
	an = m.G5
	if d == an {
		v = an
		w = an
		r = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	u = Fn9963(m, cK, b+68, -2147483647)
	a = m.M
	cL = m.G5
	bj = 1071
	if u == 0 {
		f = c
		g = d
		h = cL
		i = bj
		goto a
	}
	ao = 0
	Fn10006(m, u, ao, ao, ao)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = m.G5
	if !(bk <= 1073741823) {
		f = c
		g = d
		h = cM
		i = bj
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	cN = m.G5
	bm = 1071
	if bl == 0 {
		bn = u
		bo = bm
		goto Z
	}
	f = c
	g = d
	h = cN
	i = bm
	goto a
V:
	cO = m.G5
	if e != cO {
		k = e
		goto q
	}
	cP = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[260])))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		L = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs + 1
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[260])))
	L = cR
ay:
	cS = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bt {
		k = L
		goto q
	}
	cT = m.G5
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = bu
	if bu != 0 {
		k = L
		goto q
	}
	cU = m.G5
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	k = L
q:
	cV = m.G5
	if d != cV {
		l = d
		goto r
	}
	cW = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[261])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		N = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[261])))
	N = cY
az:
	cZ = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bw {
		l = N
		goto r
	}
	c0 = m.G5
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = bx
	if bx != 0 {
		l = N
		goto r
	}
	c1 = m.G5
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	l = N
r:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483645), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if O != 0 {
		goto aB
	}
	f = c
	g = l
	h = k
	i = 1066
	goto a
W:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	av = c
	aw = br
	ax = d
	ay = e
	az = c
	goto y
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		v = l
		w = k
		r = O
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		v = l
		w = k
		r = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = l
	w = k
	r = O
	goto e
p:
	f = r
	g = v
	h = w
	i = 1072
	goto a
S:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aC
	}
	c6 = m.G18
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bF, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bG = Fn9980(m, ar)
	a = m.M
	if bG == 0 {
		goto p
	}
	j = bG
	goto B
T:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bH + 1
aD:
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bI + 1
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	y = as
	s = at
	bL = b + 64
	bM = 3
	goto U
}
func Fn10230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bC, b, bD, P, Q, aj, R, bE, bF, q, E, bG, bH, bI, F int32
	var ak, i, S, al, T, bJ, bK, am, G, bL, bM, bN, an, ao, U, bO int32
	var H, V, n, ap, bP, bQ, c, aq, W, ar, as, at, au, bR, bS, av int32
	var bT, bU, bV, bW, aw, ax, ay, az, aA, bX, bY, bZ, b0, b1, X, b2 int32
	var b3, e, b4, aB, Y, b5, b6, b7, b8, s, Z, aC, aD, b9, aE, ca int32
	var cb, cc, cd, ce, aF, cf, aG, cg, t, ch, aH, u, aI, aJ, aK, aL int32
	var aM, ci, cj, ck, cl, cm, cn, co, f, cp, aN, aa, cq, cr, cs, ct int32
	var v, ab, aO, aP, cu, aQ, cv, cw, cx, cy, cz, aR, cA, aS, cB, w int32
	var cC, aT, x, aU, aV, aW, aX, aY, cD, cE, cF, cG, cH, aZ, cI, cJ int32
	var k, a0, a1, cK, cL, a2, a3, ac, a4, a5, a6, a7, a8, g, a9, ba int32
	var bb, cM, cN, cO, cP, cQ, cR, cS, j, cT, y, cU, cV, ad, cW, cX int32
	var cY, bc, o, cZ, c0, c1, c2, c3, ae, bd, be, c4, z, bf, bg, bh int32
	var bi, bj, c5, c6, c7, c8, c9, bk, da, db, l, bl, bm, dc, dd, I int32
	var bn, af, bo, bp, bq, br, bs, p, bt, bu, J, K, L, A, B, C int32
	var bv, bw, d, h, bx, de, N, ag, ah, by, r, O, bz, bA, bB, D int32
	var df int64
	_, _, _, _, _, _, _, _ = bI, bN, bW, b1, cm, cH, cQ, c9
	ai = 0
	bC = m.G0
	b = bC - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	bD = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = df
	if l3 == ai {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G + 33916
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 100125
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+99579, b+96)
	a = m.M
b:
	bB = m.G1
	Fn9973(m, bB+33903, 1223, bB+2323)
	a = m.M
	D = 0
c:
	m.G0 = b + 160
	return D
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if O == 0 {
		D = r
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		D = r
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		D = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = r
	goto c
t:
	if 1073741823 < ag {
		r = N
		goto d
	}
	by = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		r = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	r = N
	goto d
a:
	bx = m.G1
	Fn9973(m, bx+33903, h, bx+2323)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	N = 0
	ag = de
	ah = d
	goto t
u:
	d = i
	h = 1228
	goto a
k:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	c = m.Env.PyObject_VectorcallMethod(m, bQ, b+152, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto l
	}
	W = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		as = W
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto l
	}
	as = ar
K:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if c == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G14
	if au == bR {
		goto v
	}
	bS = m.G5
	if c == bS {
		goto v
	}
	av = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, av+20768, b+80)
	a = m.M
	J = c
	K = i
	L = 1228
w:
	if J == 0 {
		d = K
		h = L
		goto a
	}
	A = J
	B = K
	C = L
x:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		d = B
		h = C
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		d = B
		h = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = B
	h = C
	goto a
y:
	if 1073741823 < V {
		n = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
	n = H
	goto k
L:
	U = m.Env.PyObject_Str(m, i)
	a = m.M
	if U == 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	H = U
	V = bO
	goto y
M:
	if q == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = S
		goto N
	}
	al = S + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	T = al
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = m.G14
	if bJ != bK {
		goto L
	}
	if 1073741823 < T {
		n = i
		goto k
	}
	am = T + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	H = i
	V = am
	goto y
r:
	if l2 != 1 {
		goto J
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	i = F
	goto m
s:
	R = 0
	bE = m.G1
	bF = Fn10103(m, l3, l1+l2<<2, b+152, R, b+148, l2, P, bE+33916, R)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bF < R {
		goto M
	}
	if l2 != 0 {
		i = q
		goto m
	}
	if q != 0 {
		i = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E + 33916
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E + 100125
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, E+99579, b+128)
	a = m.M
	goto b
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	goto s
v:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if az == 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if aA != 0 {
		goto R
	}
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	bY = m.G1
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, bY+58385, b)
	a = m.M
	d = c
	h = 1229
	goto a
R:
	X = 1229
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[265])))
	e = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	if e == 0 {
		d = c
		h = X
		goto a
	}
	b4 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[266])))
	if e == aB {
		goto A
	}
	Y = 0
	b5 = m.G5
	if e == b5 {
		u = Y
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G14
	if b6 != b7 {
		goto S
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 != 1 {
		u = Y
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = s & 32
	aC = int32(uint32(s)>>2) & 7
	if aC == 1 {
		goto T
	}
	if aC != 2 {
		goto U
	}
	if Z == 0 {
		goto V
	}
	if s&64 != 0 {
		goto W
	}
	aD = 28
X:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(e+aD))))
	t = b9
f:
	if t == 60 {
		goto A
	}
	u = Y
e:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if u == 0 {
		g = c
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if aL == 0 {
		goto Y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM != 0 {
		goto Z
	}
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = m.G1
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, cj+58385, b+48)
	a = m.M
	d = c
	h = X
	goto a
A:
	u = 1
	goto e
S:
	ch = m.Env.PyObject_RichCompare(m, e, aB, int32(2))
	a = m.M
	aH = Fn10117(m, ch)
	a = m.M
	if 0 <= aH {
		u = aH
		goto e
	}
	J = e
	K = c
	L = 1229
	goto w
U:
	if Z == 0 {
		goto aa
	}
	if s&64 != 0 {
		goto ab
	}
	aF = 28
ac:
	aG = e + aF
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	t = cg
	goto f
V:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	t = ce
	goto f
T:
	if Z == 0 {
		goto ae
	}
	if s&64 != 0 {
		goto af
	}
	aE = 28
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e+aE))))
	t = ca
	goto f
W:
	aD = 20
	goto X
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	t = cc
	goto f
af:
	aE = 20
	goto ag
aa:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aG = cf
	goto ad
ab:
	aF = 20
	goto ac
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if ba == 0 {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bb != 0 {
		goto ai
	}
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = m.G1
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+58385, b+16)
	a = m.M
	d = g
	h = 1231
	goto a
Z:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[267])))
	f = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	if f == 0 {
		d = c
		h = X
		goto a
	}
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[268])))
	if f == aN {
		goto C
	}
	aa = 0
	cq = m.G5
	if f == cq {
		x = aa
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G14
	if cr != cs {
		goto aj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ct != 1 {
		x = aa
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = v & 32
	aO = int32(uint32(v)>>2) & 7
	if aO == 1 {
		goto ak
	}
	if aO != 2 {
		goto al
	}
	if ab == 0 {
		goto am
	}
	if v&64 != 0 {
		goto an
	}
	aP = 28
ao:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(f+aP))))
	w = cu
h:
	if w == 62 {
		goto C
	}
	x = aa
g:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if x == 0 {
		g = c
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	if aX == 0 {
		goto ap
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY != 0 {
		goto aq
	}
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	cE = m.G1
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+58385, b+64)
	a = m.M
	d = c
	h = 1230
	goto a
C:
	x = 1
	goto g
aj:
	cC = m.Env.PyObject_RichCompare(m, f, aN, int32(2))
	a = m.M
	aT = Fn10117(m, cC)
	a = m.M
	if 0 <= aT {
		x = aT
		goto g
	}
	J = f
	K = c
	L = 1229
	goto w
al:
	if ab == 0 {
		goto ar
	}
	if v&64 != 0 {
		goto as
	}
	aR = 28
at:
	aS = f + aR
au:
	cB = *(*int32)(unsafe.Add(a, uint32(aS)))
	w = cB
	goto h
am:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	w = cz
	goto h
ak:
	if ab == 0 {
		goto av
	}
	if v&64 != 0 {
		goto aw
	}
	aQ = 28
ax:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f+aQ))))
	w = cv
	goto h
an:
	aP = 20
	goto ao
av:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	w = cx
	goto h
aw:
	aQ = 20
	goto ax
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = cA
	goto au
as:
	aR = 20
	goto at
aq:
	aZ = 1230
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[269])))
	k = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	if k == 0 {
		d = c
		h = aZ
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a0 + 1
ay:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	a2 = m.Env.PyObject_VectorcallMethod(m, cL, b+152, int32(-2147483647), a1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto o
	}
	ac = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		a5 = ac
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4
az:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if a2 == 0 {
		d = c
		h = aZ
		goto a
	}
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
	g = a2
	goto n
ai:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[270])))
	j = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, g, cS)
	a = m.M
	if j == 0 {
		d = g
		h = 1231
		goto a
	}
	cT = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[271])))
	cU = m.G5
	if y != cU {
		goto aA
	}
	cV = m.G5
	if j != cV {
		goto i
	}
	z = 1
j:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if z != 0 {
		goto aB
	}
	p = g
p:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		r = p
		goto d
	}
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	N = p
	ag = bu
	ah = p
	goto t
aC:
	c4 = m.Env.PyUnicode_Equal(m, j, y)
	a = m.M
	z = base.B2i32(c4 != 0)
	goto j
i:
	bc = 1231
	o = m.Env.PyObject_RichCompare(m, j, y, int32(2))
	a = m.M
	if o == 0 {
		A = j
		B = g
		C = bc
		goto x
	}
	cZ = m.G9
	if o == cZ {
		goto G
	}
	c0 = m.G10
	if o == c0 {
		goto G
	}
	c1 = m.G5
	if o != c1 {
		goto aD
	}
G:
	c2 = m.G9
	ae = base.B2i32(o == c2)
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if ae < 0 {
		A = j
		B = g
		C = bc
		goto x
	}
	z = ae
	goto j
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = m.G34
	if ad == cW {
		goto i
	}
	cX = m.G12
	if ad != cX {
		goto aF
	}
	if j != y {
		goto i
	}
	z = 1
	goto j
aF:
	cY = m.G14
	if ad != cY {
		goto i
	}
	if j != y {
		goto aC
	}
	z = 1
	goto j
aD:
	c3 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ae = c3
	goto aE
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if bi == 0 {
		goto aG
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bj != 0 {
		goto aH
	}
aG:
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = m.G1
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, c6+58385, b+32)
	a = m.M
	d = g
	h = 1232
	goto a
aH:
	bk = 1232
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[272])))
	l = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, g, db)
	a = m.M
	if l == 0 {
		d = g
		h = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
aI:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	I = m.Env.PyObject_VectorcallMethod(m, dd, b+152, int32(-2147483647), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto q
	}
	af = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		bp = af
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo
aJ:
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if I == 0 {
		d = g
		h = bk
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		p = I
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		p = I
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = I
	goto p
}
func Fn10848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aL, b, aM, D, E, O, F, aN, aO, l, y, aP, aQ, aR, z int32
	var P, p, aS, Q, aT, R, aU, A, aV, aW, aX, S, T, aY, e, U int32
	var aZ, a0, c, V, G, W, X, Y, a1, a2, a3, a4, Z, aa, ab, B int32
	var H, a5, a6, q, ac, ad, v, f, a7, a8, ae, a9, af, ba, bb, r int32
	var bc, ag, bd, ah, be, bf, n, I, bg, ai, bh, aj, bi, bj, d, bk int32
	var bl, bm, bn, ak, al, J, am, K, an, ao, ap, o, aq, i, w, L int32
	var j, s, ar, t, u, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, g, h, aE, aF, aG, aH, k, C, aI, aJ, aK, x int32
	var bo int64
	_, _ = aR, aX
	N = 0
	aL = m.G0
	b = aL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aM = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == N {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 42540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 100125
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, A+99579, b)
	a = m.M
a:
	aK = m.G1
	Fn10624(m, aK+42499, 502, aK+2289)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
p:
	if e == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto f
	}
	G = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		X = G
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto f
	}
	X = W
D:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		goto q
	}
	a1 = m.G9
	if c == a1 {
		goto r
	}
	a2 = m.G10
	if c == a2 {
		goto r
	}
	a3 = m.G5
	if c != a3 {
		goto E
	}
r:
	a4 = m.G9
	ab = base.B2i32(c == a4)
F:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto G
	}
	if 1073741823 < B {
		f = c
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	f = c
s:
	a7 = m.G5
	if f == a7 {
		goto H
	}
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[276])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af == 0 {
		goto I
	}
	ba = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	r = ba
J:
	if r != 0 {
		goto K
	}
	aB = f
	aC = 508
L:
	aD = m.G1
	Fn10624(m, aD+42499, aC, aD+2289)
	a = m.M
	g = aB
	h = 0
c:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if g == 0 {
		k = h
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		k = h
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		k = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		x = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		x = k
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		x = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = k
	goto d
M:
	aY = m.Env.PyObject_GetAttr(m, p, Q)
	a = m.M
	e = aY
	goto p
N:
	if l == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
g:
	aS = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[274])))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if R == 0 {
		goto M
	}
	aU = m.T0[R].(func(*base.Module, int32, int32) int32)(m, p, Q)
	a = m.M
	e = aU
	goto p
n:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	p = z
	goto g
o:
	F = 0
	aN = m.G1
	aO = Fn10751(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aN+42540, F)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO < F {
		goto N
	}
	if l2 != 0 {
		p = l
		goto g
	}
	if l != 0 {
		p = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 42540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 100125
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, y+99579, b+32)
	a = m.M
	goto a
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto o
h:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if t == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	aA = m.G1
	Fn10624(m, aA+42499, 508, aA+2289)
	a = m.M
	g = f
	h = 0
	goto c
l:
	t = 0
	u = I
	goto h
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap != 0 {
		goto Q
	}
	if 1073741823 < o {
		goto w
	}
	aq = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w == 0 {
		L = i
		goto x
	}
	j = i
b:
	s = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if s != 0 {
		goto R
	}
	t = j
	u = I
	goto h
S:
	ao = m.G1
	Fn10624(m, ao+42499, 506, ao+2289)
	a = m.M
	g = 0
	h = Z
	goto c
q:
	an = m.G1
	Fn10624(m, an+42499, 505, an+2289)
	a = m.M
	k = 0
	goto e
E:
	Z = 0
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < Z {
		goto S
	}
	ab = aa
	goto F
G:
	if 1073741823 < B {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
T:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483647), H)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto y
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if q == 0 {
		aB = H
		aC = 506
		goto L
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
	if v == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	if v != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	f = q
	goto s
H:
	J = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		g = J
		h = J
		goto c
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
	g = K
	h = K
	goto c
I:
	bb = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	r = bb
	goto J
K:
	bc = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[278])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ah == 0 {
		goto U
	}
	be = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	n = be
V:
	I = 0
	if n == I {
		goto l
	}
	bg = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[279])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aj == 0 {
		goto W
	}
	bi = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = bi
X:
	if d == 0 {
		goto l
	}
	bk = m.G9
	if d == bk {
		goto z
	}
	bl = m.G10
	if d == bl {
		goto z
	}
	bm = m.G5
	if d != bm {
		goto Y
	}
z:
	bn = m.G9
	ap = base.B2i32(d == bn)
	goto v
U:
	bf = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	n = bf
	goto V
W:
	bj = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bj
	goto X
Y:
	ak = 0
	al = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ak <= al {
		ap = al
		goto v
	}
	t = ak
	u = d
	goto h
x:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	j = L
	goto b
Q:
	if 1073741823 < o {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		j = d
		goto b
	}
	L = d
	goto x
R:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = f
	g = f
	h = s
	goto c
}
func Fn11182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, ak, bR, F, al, T, am, U, an, bS, bT, V, ao, W, ap int32
	var G, bU, bV, bW, bX, bY, aq, X, Y, ar, bZ, as, at, Z, o, p int32
	var b0, b1, b2, b3, au, b4, av, b5, c, b6, aw, b7, b8, q, ax, ay int32
	var b9, az, aA, aB, aC, ca, aa, cb, v, aD, aE, cc, cd, ce, aF, g int32
	var cf, aG, cg, aH, ch, ci, r, cj, ck, ab, ac, aI, aJ, aK, aL, aM int32
	var w, s, aN, k, aO, aP, aQ, aR, aS, aT, cl, aU, cm, aV, cn, co int32
	var aW, ad, aX, aY, cp, aZ, cq, a0, cr, cs, e, a1, ct, cu, cv, cw int32
	var a2, a3, a4, a5, cx, a6, cy, a7, cz, cA, i, cB, a8, cC, a9, cD int32
	var cE, l, ba, bb, bc, bd, be, bf, H, cF, cG, f, cH, bg, cI, bh int32
	var cJ, cK, h, cL, ae, cM, bi, cN, cO, cP, cQ, t, I, bj, cR, cS int32
	var x, y, bk, bl, af, ag, bm, bn, n, z, J, K, A, bo, bp, bq int32
	var br, ah, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, u, B, C, bC int32
	var bD, L, N, bE, bF, ai, aj, d, bG, j, O, bH, bI, P, bJ, bK int32
	var D, Q, cT, cU, cV, R, bL, bM, S, bN, bO, bP, E int32
	var cW int64
	_, _ = bW, cV
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ak = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cW = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto n
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto o
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 65355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 20997
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, G+99579, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	bP = m.G1
	Fn10885(m, bP+65336, 1124, bP+2805)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 65355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 20997
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Q+99579, b+32)
	a = m.M
	goto c
L:
	D = o + 2
	goto b
M:
	D = o + 3
	goto b
f:
	b4 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[282])))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aw == 0 {
		goto N
	}
	b7 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	q = b7
O:
	if q != 0 {
		goto P
	}
	d = 1126
a:
	bG = m.G1
	Fn10885(m, bG+65336, d, bG+2805)
	a = m.M
	j = 0
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		E = j
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		E = j
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		E = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = j
	goto e
p:
	aq = (2 - l2) & 3
	if aq == 0 {
		Z = l2
		goto Q
	}
	X = l2
	Y = b + 56 + l2<<2
	ar = aq
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bZ == 0 {
		D = X
		goto b
	}
	as = X + 1
	at = ar + -1
	if at != 0 {
		X = as
		Y = Y + 4
		ar = at
		goto R
	}
	Z = as
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b0 == 0 {
		D = o
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b1 != 0 {
		goto T
	}
	D = o + 1
	goto b
I:
	bX = m.G1
	bY = Fn11038(m, l3, al, b+64, b+56, l2, F, bX+65355)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bS = m.G1
	bT = Fn11038(m, l3, al, b+64, b+56, l2, F, bS+65355)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto o
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b2 == 0 {
		goto L
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if b3 == 0 {
		goto M
	}
	au = o + 4
	if au != 2 {
		o = au
		p = p + 16
		goto S
	}
	goto f
N:
	b8 = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	q = b8
	goto O
P:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	b9 = m.G5
	if q != b9 {
		goto Y
	}
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		j = az
		goto g
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	j = aB
	goto g
Y:
	aC = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[283])))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[284])))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ca, aa, cb)
	a = m.M
	if v == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		g = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	g = v
r:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[285])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aH == 0 {
		goto aa
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	r = ch
ab:
	if r != 0 {
		goto ac
	}
	L = 1129
	N = g
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		d = L
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		d = L
		goto a
	}
	ai = L
	aj = N
s:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto a
Z:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto t
	}
	cc = m.G18
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aE, cd)
	a = m.M
	if ce != 0 {
		goto ae
	}
	d = 1129
	goto a
t:
	aF = Fn10904(m, aa)
	a = m.M
	if aF != 0 {
		g = aF
		goto r
	}
	d = 1129
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
aa:
	ci = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	r = ci
	goto ab
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G23
	if cj == ck {
		goto af
	}
	aM = b + 68
	w = g
	s = 0
	aN = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	k = Fn10894(m, w, aM, aN)
	a = m.M
	if s == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if k != 0 {
		goto ah
	}
	d = 1129
	goto a
af:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aM = b + 64
	w = ab
	s = ac
	aN = 3
	goto ag
ah:
	cl = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[285])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aV == 0 {
		goto ak
	}
	cn = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, k)
	a = m.M
	aW = cn
al:
	ad = 0
	if ad <= aW {
		goto am
	}
	u = k
	B = 1129
	C = ad
l:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if C == 0 {
		d = B
		goto a
	}
	L = B
	N = C
	goto ad
ak:
	co = m.Env.PyObject_SetAttr(m, c, aU, k)
	a = m.M
	aW = co
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	cp = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[286])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a0 == 0 {
		goto an
	}
	cr = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	e = cr
ao:
	a1 = 1131
	if e == 0 {
		d = a1
		goto a
	}
	ct = m.G9
	if e == ct {
		goto z
	}
	cu = m.G10
	if e == cu {
		goto z
	}
	cv = m.G5
	if e != cv {
		goto ap
	}
z:
	cw = m.G9
	a3 = base.B2i32(e == cw)
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if a3 == 0 {
		goto B
	}
	cx = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[285])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a7 == 0 {
		goto ar
	}
	cz = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	i = cz
as:
	if i == 0 {
		d = a1
		goto a
	}
	cB = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[282])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if a9 == 0 {
		goto at
	}
	cD = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	l = cD
au:
	ba = 1131
	if l == 0 {
		u = i
		B = ba
		C = ad
		goto l
	}
	bb = Fn11093(m, i, l)
	a = m.M
	if 0 <= bb {
		goto av
	}
	u = i
	B = ba
	C = l
	goto l
an:
	cs = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	e = cs
	goto ao
ap:
	a2 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto aq
	}
	u = e
	B = 1131
	C = 0
	goto l
B:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		j = bz
		goto g
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	j = bB
	goto g
ar:
	cA = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	i = cA
	goto as
at:
	cE = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	l = cE
	goto au
av:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if bb == 0 {
		goto B
	}
	H = 1132
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[287])))
	f = Fn10883(m, cG)
	a = m.M
	if f == 0 {
		d = H
		goto a
	}
	cH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[288])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bh == 0 {
		goto aw
	}
	cJ = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	h = cJ
ax:
	if h == 0 {
		goto h
	}
	cL = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[289])))
	cM = m.G5
	if ae == cM {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	cO = m.G14
	if bi == cO {
		goto E
	}
	if cN&268435456 == 0 {
		goto E
	}
ay:
	cP = m.Env.PyNumber_Remainder(m, ae, h)
	a = m.M
	t = cP
az:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto aA
	}
	if 1073741823 < I {
		goto F
	}
	bj = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = m.G23
	if cR == cS {
		goto aB
	}
	n = f
	z = 0
	J = b + 68
	K = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	A = Fn10894(m, n, J, K)
	a = m.M
	Fn10863(m, z)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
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
	if A == 0 {
		d = H
		goto a
	}
	ah = 0
	Fn10935(m, A, ah, ah, ah)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		d = H
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	bu = 1132
	if bt == 0 {
		ai = bu
		aj = A
		goto s
	}
	d = bu
	goto a
aw:
	cK = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	h = cK
	goto ax
h:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		d = H
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	by = 1132
	if bx != 0 {
		d = by
		goto a
	}
	ai = by
	aj = f
	goto s
E:
	cQ = m.Env.PyUnicode_Format(m, ae, h)
	a = m.M
	t = cQ
	goto az
aA:
	if 1073741823 < I {
		goto h
	}
	bv = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto h
aB:
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bl + 1
aD:
	af = 2
	ag = b + 64
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		n = x
		z = y
		J = ag
		K = af
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		n = x
		z = y
		J = ag
		K = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = x
	z = y
	J = ag
	K = af
	goto m
}
func Fn11404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, cj, d, e, az, aA, g, aB, aC, ck, aj, ak, aD, aE, aF, cl int32
	var cm, z, al, aG, am, aH, aI, aJ, an, aK, ao, W, D, aL, aM, cn int32
	var ap, co, E, aN, aO, cp, cq, cr, aP, h, cs, aQ, ct, aR, cu, cv int32
	var i, aS, aT, cw, aU, cx, aV, cy, cz, f, aq, aW, aX, cA, F, cB int32
	var cC, cD, ar, cE, cF, cG, cH, cI, cJ, cK, cL, aY, aZ, a0, c, a1 int32
	var a2, cM, cN, cO, cP, a3, a4, a5, a6, a7, cQ, as, cR, G, a8, a9 int32
	var cS, cT, cU, ba, j, cV, bb, cW, bc, cX, cY, u, bd, be, bf, cZ int32
	var c0, k, bg, bh, H, b, bi, c1, c2, A, at, bj, bk, bl, c3, c4 int32
	var c5, c6, c7, c8, c9, da, bm, bn, db, B, l, bo, dc, au, dd, I int32
	var bp, bq, de, df, dg, br, n, dh, bs, di, bt, dj, dk, o, bu, bv int32
	var dl, dm, av, aw, bw, bx, by, bz, bA, C, J, bB, ax, bC, bD, bE int32
	var bF, K, bG, bH, X, Y, Z, aa, bI, bJ, bK, p, q, r, bL, ab int32
	var ac, ad, ae, af, bM, bN, L, N, O, bO, bP, ag, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, P, Q, R, ah, bZ, ay, S, T, U, V, b0 int32
	var b1, v, w, x, b2, b3, b4, b5, y, ai, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, s int32
	var dn, do, dp, ch, ci int64
	var dq float64
	t = 0
	cj = m.G0
	d = cj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	az = 1
	if az < l2 {
		goto O
	}
	aA = az
P:
	g = m.Env.PyTuple_FromArray(m, l1+4, aA+-1)
	a = m.M
	if g != 0 {
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		s = t
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		s = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = t
b:
	m.G0 = d + 32
	return s
Q:
	ck = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dn
	if l3 == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj <= -1 {
		goto c
	}
	if aj == 0 {
		goto p
	}
	if l2 == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
S:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
R:
	aE = 1
	if l2 < aE {
		goto T
	}
	aF = aE
U:
	cl = m.G1
	cm = Fn11373(m, l3, l1+l2<<2, d+16, e, d+12, aF, aj, cl+44826, 1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cm < 0 {
		goto V
	}
	if z != 0 {
		aL = z
		goto W
	}
	al = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if aG < 1073741824 {
		ao = aG
		W = al
		goto i
	}
	D = al
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	aL = D
W:
	aM = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[291])))
	ap = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[292])))
	co = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ap, co)
	a = m.M
	if E == 0 {
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		h = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
	h = E
q:
	cs = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[293])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aR == 0 {
		goto Y
	}
	cu = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, h, aQ)
	a = m.M
	i = cu
Z:
	if i != 0 {
		goto aa
	}
	L = h
	N = 0
	O = 199
r:
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if bO <= 1073741823 {
		goto ab
	}
	P = 0
	Q = 0
	R = N
	ah = O
k:
	bZ = m.G1
	Fn11290(m, bZ+44812, ah, bZ+2615)
	a = m.M
	ay = 0
	if R == ay {
		v = P
		w = Q
		x = ay
		goto l
	}
	S = P
	T = Q
	U = ay
	V = R
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		v = S
		w = T
		x = U
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b1
	if b1 != 0 {
		v = S
		w = T
		x = U
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	v = S
	w = T
	x = U
l:
	if v == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if w == 0 {
		y = x
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		y = x
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		y = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	y = x
g:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		s = y
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		s = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = y
	goto b
O:
	aA = l2
	goto P
c:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	cg = m.G1
	Fn11290(m, cg+44812, 197, cg+2615)
	a = m.M
	s = t
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
	D = W
	goto j
ac:
	an = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= aK {
		D = an
		goto j
	}
	ao = aK
	W = an
	goto i
V:
	if z == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	if l2 == 0 {
		goto ac
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(am)))
	if aH < 1073741824 {
		ao = aH
		W = am
		goto i
	}
	D = am
	goto j
T:
	aF = l2
	goto U
w:
	P = bV
	Q = bY
	R = bW
	ah = bX
	goto k
x:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	bV = bQ
	bW = bS
	bX = bT
	bY = bU
	goto w
y:
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bM {
		bV = ab
		bW = ad
		bX = ae
		bY = af
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bN
	if bN == 0 {
		bQ = ab
		bR = ac
		bS = ad
		bT = ae
		bU = af
		goto x
	}
	P = ab
	Q = af
	R = ad
	ah = ae
	goto k
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cM = m.G9
	if c == cM {
		goto A
	}
	cN = m.G10
	if c == cN {
		goto A
	}
	cO = m.G5
	if c != cO {
		goto ad
	}
A:
	cP = m.G9
	a5 = base.B2i32(c == cP)
ae:
	if a5 != 0 {
		goto af
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		b = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
	b = c
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = m.G12
	c2 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[294])))
	if bi != c1 {
		goto ag
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at&1 == 0 {
		goto ah
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		l = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bj + 1
	l = A
B:
	bo = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[291])))
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[295])))
	dd = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dc, au, dd)
	a = m.M
	if I == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		n = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bp + 1
	n = I
C:
	dh = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[296])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bt == 0 {
		goto aj
	}
	dj = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, bs)
	a = m.M
	o = dj
ak:
	if o != 0 {
		goto al
	}
	X = b
	Y = 204
	Z = l
	aa = n
am:
	bI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bI {
		p = X
		q = Y
		r = Z
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ
	if bJ != 0 {
		p = X
		q = Y
		r = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	p = X
	q = Y
	r = Z
a:
	bL = m.G1
	Fn11290(m, bL+44812, q, bL+2615)
	a = m.M
	S = p
	T = r
	U = 0
	V = c
	goto s
h:
	a0 = m.Env.PyObject_RichCompare(m, f, F, int32(2))
	a = m.M
	if a0 != 0 {
		c = a0
		goto d
	}
	L = f
	N = 0
	O = 199
	goto r
D:
	aZ = m.G1
	Fn11290(m, aZ+44812, 199, aZ+2615)
	a = m.M
	y = 0
	goto g
X:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto an
	}
	cp = m.G18
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aO, cq)
	a = m.M
	if cr == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aP = Fn11297(m, ap)
	a = m.M
	if aP == 0 {
		goto D
	}
	h = aP
	goto q
Y:
	cv = m.Env.PyObject_GetAttr(m, h, aQ)
	a = m.M
	i = cv
	goto Z
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cw = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[297])))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aV == 0 {
		goto ao
	}
	cy = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, aU)
	a = m.M
	f = cy
ap:
	if f != 0 {
		goto aq
	}
	aq = 0
	ab = aq
	ac = i
	ad = aq
	ae = 199
	af = aq
	goto y
ao:
	cz = m.Env.PyObject_GetAttr(m, i, aU)
	a = m.M
	f = cz
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	cA = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[298])))
	cB = m.G5
	if F != cB {
		goto ar
	}
	cC = m.G5
	cD = m.G9
	if f != cC {
		goto h
	}
	c = cD
	goto d
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G34
	if ar == cE {
		goto h
	}
	cF = m.G12
	if ar != cF {
		goto as
	}
	cG = m.G9
	if f == F {
		c = cG
		goto d
	}
	goto h
as:
	cH = m.G14
	if ar != cH {
		goto h
	}
	cI = m.G9
	if f == F {
		c = cI
		goto d
	}
	cJ = m.G10
	cK = m.G9
	cL = m.Env.PyUnicode_Equal(m, f, F)
	a = m.M
	if cL != 0 {
		goto at
	}
	aY = cJ
au:
	c = aY
	goto d
at:
	aY = cK
	goto au
ad:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a3 <= a4 {
		a5 = a4
		goto ae
	}
	p = a3
	q = 202
	r = 0
	goto a
G:
	bK = 0
	p = bK
	q = 202
	r = bK
	goto a
af:
	a7 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[291])))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[292])))
	cR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, as, cR)
	a = m.M
	if G == 0 {
		goto av
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		j = G
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
	j = G
H:
	cV = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[299])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bc == 0 {
		goto aw
	}
	cX = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, j, bb)
	a = m.M
	u = cX
ax:
	if u != 0 {
		goto ay
	}
	L = j
	N = c
	O = 202
	goto r
av:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto az
	}
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, a9, cT)
	a = m.M
	if cU == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	ba = Fn11297(m, as)
	a = m.M
	if ba == 0 {
		goto G
	}
	j = ba
	goto H
aw:
	cY = m.Env.PyObject_GetAttr(m, j, bb)
	a = m.M
	u = cY
	goto ax
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bf = 0
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[300])))
	k = m.Env.PyObject_RichCompare(m, u, c0, bf)
	a = m.M
	if k == 0 {
		X = 0
		Y = 202
		Z = bf
		aa = u
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		b = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		b = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		b = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = k
	goto e
f:
	if B != 0 {
		l = B
		goto B
	}
	p = b
	q = 203
	r = 0
	goto a
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bk != 0 {
		goto aB
	}
	bn = bm
aC:
	db = m.Env.PyLong_FromLong(m, bn+3)
	a = m.M
	B = db
	goto f
ag:
	c8 = m.G34
	if bi != c8 {
		goto aD
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c9 = m.Env.PyFloat_FromDouble(m, base.F64_add(dq, float64(3)))
	a = m.M
	B = c9
	goto f
ah:
	bk = at & 2
	bl = int32(uint32(at) >> 3)
	if bl == 1 {
		goto aA
	}
	if bl != 2 {
		goto aE
	}
	do = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	ch = do<<30 | dp
	if bk != 0 {
		goto aF
	}
	ci = ch
aG:
	c3 = m.Env.PyLong_FromLongLong(m, ci+3)
	a = m.M
	B = c3
	goto f
aE:
	c4 = m.G12
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+48))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, A, b)
	a = m.M
	B = c7
	goto f
aF:
	ci = 0 - ch
	goto aG
aD:
	da = m.Env.PyNumber_Add(m, A, b)
	a = m.M
	B = da
	goto f
aB:
	bn = 0 - bm
	goto aC
ai:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto K
	}
	de = m.G18
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bq, df)
	a = m.M
	if dg != 0 {
		goto aH
	}
	p = b
	q = 204
	r = l
	goto a
K:
	br = Fn11297(m, au)
	a = m.M
	if br != 0 {
		n = br
		goto C
	}
	p = b
	q = 204
	r = l
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aj:
	dk = m.Env.PyObject_GetAttr(m, n, bs)
	a = m.M
	o = dk
	goto ak
al:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G23
	if dl == dm {
		goto aI
	}
	bA = d + 20
	C = 0
	J = o
	bB = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	ax = Fn11284(m, J, bA, bB)
	a = m.M
	if C == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if ax != 0 {
		goto aK
	}
	p = b
	q = 204
	r = l
	goto a
aI:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bw {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bx {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bx + 1
aM:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	bA = d + 16
	C = aw
	J = av
	bB = 3
	goto aJ
aK:
	K = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if K == 0 {
		ab = b
		ac = ax
		ad = c
		ae = 204
		af = l
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ax
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = g
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bH + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = e
	S = b
	T = l
	U = K
	V = c
	goto s
ab:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	ag = 0
	if bP != 0 {
		P = ag
		Q = ag
		R = N
		ah = O
		goto k
	}
	bQ = ag
	bR = L
	bS = N
	bT = O
	bU = ag
	goto x
}
func Fn11961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, ch, b, ci, ak, al, aF, cj, ck, p, R, cl, cm, cn, S, aG int32
	var T, aH, co, am, cp, z, aI, U, cq, cr, cs, aJ, aK, aL, ct, cu int32
	var cv, aM, l, cw, cx, an, ao, aN, aO, aP, aQ, aR, v, A, aS, V int32
	var aT, aU, aV, aW, ap, aX, aY, aZ, cy, aq, cz, B, a0, a1, cA, cB int32
	var cC, a2, f, a3, cD, cE, a4, a5, a6, a7, a8, W, a9, cF, ba, cG int32
	var ar, X, Y, Z, bb, aa, c, C, bc, i, q, r, cH, cI, bd, cJ int32
	var as, be, at, bf, bg, au, av, bh, bi, cK, cL, cM, bj, bk, bl, bm int32
	var bn, bo, e, bp, bq, br, bs, cN, aw, cO, D, bt, bu, cP, cQ, cR int32
	var bv, n, cS, bw, cT, bx, cU, cV, g, by, bz, bA, bB, cW, cX, d int32
	var bC, ax, bD, bE, bF, E, bG, bH, bI, cY, ay, cZ, F, bJ, bK, c0 int32
	var c1, c2, bL, j, c3, bM, c4, bN, c5, c6, h, ab, bO, bP, c7, c8 int32
	var k, bQ, az, bR, bS, bT, c9, da, db, dc, bU, aA, bV, bW, bX, bY int32
	var bZ, b0, b1, G, ac, ad, ae, af, b2, b3, H, I, J, K, L, N int32
	var o, O, s, P, b4, b5, b6, b7, b8, ag, ah, ai, b9, aB, aC, aD int32
	var w, x, y, ca, cb, t, u, cc, cd, aj, ce, cf, cg, Q int32
	var dd int64
	_, _ = cn, cs
	aE = 0
	ch = m.G0
	b = ch - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	ci = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 56576
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 100125
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, U+99579, b)
	a = m.M
a:
	cg = m.G1
	Fn11857(m, cg+56559, 78, cg+2185)
	a = m.M
	Q = 0
c:
	m.G0 = b + 80
	return Q
d:
	if u == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		Q = t
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ce {
		Q = t
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cf
	if cf != 0 {
		Q = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = t
	goto c
e:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		t = w
		u = x
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		t = w
		u = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = w
	u = x
	goto d
w:
	if aD == 0 {
		t = aB
		u = aC
		goto d
	}
	w = aB
	x = aC
	y = aD
	goto e
f:
	b9 = m.G1
	Fn11857(m, b9+56559, ai, b9+2185)
	a = m.M
	aB = 0
	aC = ag
	aD = ah
	goto w
x:
	ag = b8
	ah = 0
	ai = 80
	goto f
y:
	b8 = 0
	goto x
j:
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cx = m.G23
	if cw == cx {
		goto T
	}
	aR = b + 68
	v = 0
	A = l
	aS = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	V = Fn11865(m, A, aR, aS)
	a = m.M
	if v == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	ap = 0
	if V == ap {
		b8 = ap
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	aZ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[302])))
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[303])))
	cz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cy, aq, cz)
	a = m.M
	if B == 0 {
		goto V
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		f = B
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
	f = B
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = m.G31
	if a3 == cD {
		goto W
	}
	cE = m.G32
	if a3 != cE {
		goto X
	}
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto Y
	}
	aa = 0
	c = f
	C = 0
l:
	bc = 0
	i = bc
	q = bc
	r = aa
Z:
	if C != 0 {
		goto aa
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G31
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cH != cI {
		goto ab
	}
	if bd <= r {
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cJ+r<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if be < 1073741824 {
		bg = be
		au = as
		goto C
	}
	av = as
D:
	e = av
	bp = r + 1
ac:
	if q == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bs = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[302])))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[304])))
	cO = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cN, aw, cO)
	a = m.M
	if D == 0 {
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		n = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	n = D
E:
	cS = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[305])))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if bx == 0 {
		goto ae
	}
	cU = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, n, bw)
	a = m.M
	g = cU
af:
	by = 82
	if g != 0 {
		goto ag
	}
	N = i
	o = n
	O = e
	s = c
	P = by
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto F
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if o == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ag = N
	ah = O
	ai = P
	goto f
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ai
	}
	ct = m.G18
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aL, cu)
	a = m.M
	if cv == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aM = Fn11864(m, am)
	a = m.M
	if aM == 0 {
		goto y
	}
	l = aM
	goto j
aj:
	if p == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
o:
	aH = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[302])))
	am = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[306])))
	cp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, co, am, cp)
	a = m.M
	if z == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		l = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
	l = z
	goto j
u:
	if l2 != 1 {
		goto S
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = S
	goto o
v:
	cj = m.G1
	ck = Fn11947(m, l3, l1+l2<<2, b+64, b+60, l2, ak, cj+56576)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ck < 0 {
		goto aj
	}
	if l2 != 0 {
		T = p
		goto o
	}
	if p != 0 {
		T = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 56576
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 100125
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, R+99579, b+32)
	a = m.M
	goto a
R:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto v
T:
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aN + 1
am:
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
an:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	aR = b + 64
	v = ao
	A = an
	aS = 2
	goto U
H:
	ag = ap
	ah = 0
	ai = 81
	goto f
V:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ao
	}
	cA = m.G18
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a1, cB)
	a = m.M
	if cC == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a2 = Fn11864(m, aq)
	a = m.M
	if a2 == 0 {
		goto H
	}
	f = a2
	goto B
I:
	N = i
	o = 0
	O = e
	s = c
	P = 82
	goto h
b:
	N = I
	o = H
	O = J
	s = K
	P = L
	goto h
p:
	H = E
	I = d
	J = e
	K = c
	L = 83
	goto b
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	if ae == 0 {
		ag = ac
		ah = ad
		ai = af
		goto f
	}
	H = 0
	I = ac
	J = ad
	K = ae
	L = af
	goto b
K:
	if 1073741823 < ar {
		aa = X
		c = Y
		C = Z
		goto l
	}
	bb = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		aa = X
		c = Y
		C = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aa = X
	c = Y
	C = Z
	goto l
X:
	a7 = 81
	a8 = 0
	W = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if W != 0 {
		goto ap
	}
	a9 = 0
	G = f
	ac = a9
	ad = a8
	ae = a9
	af = a7
	goto q
Y:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	a6 = 0
	ar = a5
	X = a6
	Y = f
	Z = a6
	goto K
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	if ba == 0 {
		G = f
		ac = 0
		ad = a8
		ae = W
		af = a7
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = cG
	X = -1
	Y = W
	Z = ba
	goto K
aq:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
ar:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 <= 1073741823 {
		goto as
	}
	w = d
	x = d
	y = e
	goto e
g:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		bo = bl
		goto at
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	bo = bn
at:
	aB = bo
	aC = i
	aD = q
	goto w
aa:
	bh = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bh != 0 {
		e = bh
		bp = r
		goto ac
	}
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto g
	}
	cK = m.G27
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = Fn11880(m, bi, cL)
	a = m.M
	if cM != 0 {
		goto au
	}
	N = i
	o = 0
	O = q
	s = c
	P = 81
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
	av = au
	goto D
ab:
	if bd <= r {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16+r<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bf {
		av = at
		goto D
	}
	bg = bf
	au = at
	goto C
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ad:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto av
	}
	cP = m.G18
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bu, cQ)
	a = m.M
	if cR == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bv = Fn11864(m, aw)
	a = m.M
	if bv == 0 {
		goto I
	}
	n = bv
	goto E
ae:
	cV = m.Env.PyObject_GetAttr(m, n, bw)
	a = m.M
	g = cV
	goto af
ag:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, cX, b+64, int32(-2147483645), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto r
	}
	ax = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		bE = ax
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD
ax:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	E = 0
	if d == 0 {
		N = i
		o = E
		O = e
		s = c
		P = by
		goto h
	}
	if i == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[302])))
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[304])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ay, cZ)
	a = m.M
	if F == 0 {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		j = F
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ + 1
	j = F
N:
	c3 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[305])))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bN == 0 {
		goto az
	}
	c5 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, j, bM)
	a = m.M
	h = c5
aA:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto aB
	}
	if 1073741823 < ab {
		goto O
	}
	bO = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	k = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto t
	}
	az = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		bS = az
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto t
	}
	bS = bR
aD:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if k == 0 {
		goto p
	}
	c9 = m.G9
	if k == c9 {
		goto P
	}
	da = m.G10
	if k == da {
		goto P
	}
	db = m.G5
	if k != db {
		goto aE
	}
P:
	dc = m.G9
	bW = base.B2i32(k == dc)
aF:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if bW == 0 {
		i = d
		q = e
		r = bp
		goto Z
	}
	goto aq
ay:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aG
	}
	c0 = m.G18
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bK, c1)
	a = m.M
	if c2 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bL = Fn11864(m, ay)
	a = m.M
	if bL == 0 {
		goto p
	}
	j = bL
	goto N
az:
	c6 = m.Env.PyObject_GetAttr(m, j, bM)
	a = m.M
	h = c6
	goto aA
aB:
	aA = 83
	if 1073741823 < ab {
		H = E
		I = d
		J = e
		K = c
		L = aA
		goto b
	}
	bV = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		H = E
		I = d
		J = e
		K = c
		L = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	H = E
	I = d
	J = e
	K = c
	L = aA
	goto b
aE:
	bU = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bU {
		bW = bU
		goto aF
	}
	G = k
	ac = d
	ad = e
	ae = c
	af = 83
	goto q
as:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		w = d
		x = d
		y = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = d
	x = d
	y = e
	goto e
}
