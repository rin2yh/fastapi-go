//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p89"
	"unsafe"
)

func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, cd, b, d, ce, ab, ac, as, cf, cg, v, ad, at, ae, au, w int32
	var ch, av, aw, ci, cj, ck, ax, ay, af, az, ag, O, A, B, aA, cl int32
	var aB, cm, ah, cn, C, aC, aD, co, cp, cq, cr, cs, aE, l, ct, cu int32
	var ai, aj, aF, aG, aH, aI, aJ, x, D, aK, aL, P, aM, aN, aO, aP int32
	var cv, cw, aQ, cx, aR, cy, y, aS, cz, ak, cA, E, aT, aU, cB, cC int32
	var cD, aV, n, cE, cF, al, am, aW, aX, aY, aZ, a0, F, z, a1, h int32
	var a2, a3, a4, a5, a6, a7, a8, cG, a9, p, q, cH, an, ba, cI, c int32
	var ao, bb, cJ, e, bc, bd, be, bf, bg, cK, Q, cL, G, bh, bi, cM int32
	var cN, cO, bj, cP, cQ, cR, bk, bl, bm, cS, cT, cU, cV, cW, bn, bo int32
	var bp, bq, r, br, bs, bt, bu, ap, cX, bv, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, R, bw, c9, bx, da, by, db, dc, s, bz, bA int32
	var dd, bB, bC, de, bD, bE, df, dg, dh, bF, o, bG, di, dj, H, dk int32
	var bH, I, bI, bJ, bK, dl, dm, J, bL, bM, K, bN, bO, S, T, i int32
	var f, j, g, k, bP, bQ, bR, bS, bT, bU, bV, dn, U, V, W, aq int32
	var bW, t, u, X, bX, bY, bZ, b0, ar, b1, b2, b3, Y, Z, b4, b5 int32
	var aa, b6, b7, b8, b9, ca, cb, cc, L int32
	var do int64
	_, _, _ = ck, cR, cW
	N = 0
	cd = m.G0
	b = cd - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == N {
		L = N
		goto c
	}
	ce = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = do
	if l3 == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab <= -1 {
		goto b
	}
	if ab == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 4502
	ch = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	if -1 < l2 {
		goto S
	}
	av = w + 6863
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if -1 < l2 {
		goto U
	}
	aw = w + 24710
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, w+98279, b)
	a = m.M
b:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cc = m.G1
	Fn393(m, cc+4491, 381, cc+1936)
	a = m.M
	L = N
c:
	m.G0 = b + 64
	return L
x:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
W:
	cl = m.G5
	if B != cl {
		y = B
		goto f
	}
	aB = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	cn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ah, cn)
	a = m.M
	if C == 0 {
		goto X
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		l = C
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
	l = C
y:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = m.G43
	if ct == cu {
		goto Y
	}
	aJ = b + 52
	x = 0
	D = l
	aK = -2147483648
Z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	P = Fn404(m, D, aJ, aK)
	a = m.M
	if x == aL {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cv = m.G5
	if P == 0 {
		ar = cv
		goto h
	}
	cw = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aQ {
		y = P
		goto f
	}
	cx = m.G5
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = aR
	if aR != 0 {
		y = P
		goto f
	}
	cy = m.G5
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	y = P
f:
	aS = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	ak = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ak, cA)
	a = m.M
	if E == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		n = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aT + 1
	n = E
A:
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cF = m.G43
	if cE == cF {
		goto ab
	}
	a0 = b + 52
	F = n
	z = 0
	a1 = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	h = Fn404(m, F, a0, a1)
	a = m.M
	if z == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if h == 0 {
		goto j
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = m.Env.PyDict_Size(m, d)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
ad:
	cG = m.Env.PyDict_Size(m, d)
	a = m.M
	if a7 != cG {
		bD = a6
		bE = 0
		goto C
	}
	a9 = 0
	p = a9
	q = a9
ae:
	cH = m.Env.PyDict_Next(m, d, b+60, b+48, b+40)
	a = m.M
	if cH == 0 {
		goto af
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ba {
		c = an
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ba + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = cI
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bb {
		e = ao
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = cJ
ah:
	if q == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bg = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cK, Q, cL)
	a = m.M
	if G == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		r = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh + 1
	r = G
D:
	br = 0
	bs = m.Env.PySequence_Contains(m, r, c)
	a = m.M
	if br <= bs {
		goto aj
	}
	i = e
	f = r
	j = c
	g = br
	k = 421
a:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if f == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bV = m.G1
	Fn393(m, bV+4491, k, bV+1936)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	U = i
	V = j
	W = 0
	aq = dn
ak:
	if 1073741823 < aq {
		t = U
		u = V
		X = W
		goto o
	}
	bW = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		t = U
		u = V
		X = W
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = U
	u = V
	X = W
o:
	if u == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	Y = y
	Z = X
al:
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto F
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		L = Z
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		L = Z
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = Z
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = A
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
	A = O
	goto d
am:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= az {
		A = af
		goto d
	}
	ag = az
	O = af
	goto s
an:
	if v == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto am
	default:
		goto R
	}
v:
	cf = m.G1
	cg = Fn529(m, l3, l1+l2<<2, b+48, d, b+36, l2, ab, cf+4502, 1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cg < 0 {
		goto an
	}
	if v != 0 {
		B = v
		goto x
	}
	ad = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if at < 1073741824 {
		ag = at
		O = ad
		goto s
	}
	A = ad
	goto d
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	goto v
ao:
	ae = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	if au < 1073741824 {
		ag = au
		O = ae
		goto s
	}
	A = ae
	goto d
S:
	av = w + 5792
	goto T
U:
	aw = w + 98896
	goto V
G:
	b3 = m.G1
	Fn393(m, b3+4491, b2, b3+1936)
	a = m.M
	Y = b1
	Z = 0
	goto al
h:
	b1 = ar
	b2 = 418
	goto G
X:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aq
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.G5
	cr = m.Env.PyErr_GivenExceptionMatches(m, aD, cp)
	a = m.M
	if cr == 0 {
		ar = cq
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	cs = m.G5
	aE = Fn415(m, ah)
	a = m.M
	if aE == 0 {
		ar = cs
		goto h
	}
	l = aE
	goto y
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ar:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
as:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto H
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	aJ = b + 48
	x = aj
	D = ai
	aK = 1
	goto Z
j:
	b1 = y
	b2 = 419
	goto G
aa:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto at
	}
	cB = m.G11
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aU, cC)
	a = m.M
	if cD == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aV = Fn415(m, ak)
	a = m.M
	if aV == 0 {
		goto j
	}
	n = aV
	goto A
ab:
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
au:
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	a0 = b + 48
	F = al
	z = am
	a1 = 2
	goto ac
e:
	i = e
	f = S
	j = c
	g = 0
	k = T
	goto a
t:
	bG = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = 422
	dk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	I = Fn556(m, b+48, 3, dk+51, bH<<25>>31+int32(uint32(bH)>>2)&7)
	a = m.M
	if I != 0 {
		goto aw
	}
	i = e
	f = 0
	j = c
	g = o
	k = H
	goto a
C:
	df = m.G1
	dg = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetString(m, dh, df+42035)
	a = m.M
	bF = 0
	i = bD
	f = bF
	j = bE
	g = bF
	k = 420
	goto a
ax:
	bD = e
	bE = c
	goto C
af:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if bp <= 1073741823 {
		goto ay
	}
	t = p
	u = q
	X = h
	goto o
ai:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto K
	}
	cM = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, bi, cN)
	a = m.M
	if cO != 0 {
		goto az
	}
	bj = 0
	i = e
	f = bj
	j = c
	g = bj
	k = 421
	goto a
K:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[7])))
	cR = m.Env.PyObject_GetOptionalAttr(m, cQ, Q, b+48)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bk != 0 {
		r = bk
		goto D
	}
	bl = 421
	bm = 0
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		S = bm
		T = bl
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	cT = m.G1
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+73342, b+32)
	a = m.M
	S = bm
	T = bl
	goto e
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ay:
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	U = p
	V = q
	W = h
	aq = bq
	goto ak
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if bs != 0 {
		goto aA
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G17
	if ap != cX {
		goto aB
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		o = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
	o = c
	goto t
aA:
	c9 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[8])))
	da = *(*int32)(unsafe.Add(a, uint32(h)+4))
	by = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if by == 0 {
		goto aC
	}
	db = m.T0[by].(func(*base.Module, int32, int32) int32)(m, h, bx)
	a = m.M
	s = db
aD:
	bz = 423
	bA = 0
	if s != 0 {
		goto aE
	}
	i = e
	f = 0
	j = c
	g = bA
	k = bz
	goto a
aB:
	cY = m.G36
	if ap != cY {
		goto aF
	}
	cZ = m.G36
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = c1
M:
	if R != 0 {
		o = R
		goto t
	}
	bw = 0
	i = e
	f = bw
	j = c
	g = bw
	k = 422
	goto a
aF:
	c2 = m.G35
	if ap == c2 {
		c3 = m.G35
		c4 = *(*int32)(unsafe.Add(a, uint32(c3)+44))
		c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		R = c5
		goto M
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[9])))
	c8 = m.Env.PyObject_Format(m, c, c7)
	a = m.M
	R = c8
	goto M
aC:
	dc = m.Env.PyObject_GetAttr(m, h, bx)
	a = m.M
	s = dc
	goto aD
aE:
	dd = m.Env.PyObject_SetAttr(m, s, c, e)
	a = m.M
	if dd == -1 {
		i = e
		f = s
		j = c
		g = bA
		k = bz
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	de = m.Env.PyDict_Size(m, d)
	a = m.M
	if a7 == de {
		p = e
		q = c
		goto ae
	}
	goto ax
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	J = Fn404(m, dm, b+44, -2147483647)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	if J == 0 {
		i = e
		f = 0
		j = c
		g = bK
		k = H
		goto a
	}
	K = 0
	Fn406(m, J, K, K)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		S = K
		T = H
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		S = K
		T = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	i = e
	f = K
	j = c
	g = 0
	k = H
	goto a
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c6 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 90043
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 98896
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+98279, b)
	a = m.M
c:
	b2 = m.G1
	Fn1375(m, b2+90018, 296, b2+2201)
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
	Fn1375(m, bX+90018, ab, bX+2201)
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
	az = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[11])))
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
	b6 = Fn1500(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, b5+90043, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 90043
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 98896
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, J+98279, b+32)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[11])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[12])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13])))
	an = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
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
	cz = Fn1367(m, y, aU, aT)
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
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	aZ = b + 64 | 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[11])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[11])))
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
	cQ = Fn1523(m, r, k)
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
	Fn1375(m, av+90018, 302, av+2201)
	a = m.M
	Fn1518(m, P, b+92, b+84, b+88)
	a = m.M
	s = 304
	W = m.Env.PyObject_Repr(m, p)
	a = m.M
	if W == 0 {
		d = s
		e = j
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c0 = m.G17
	if cZ == c0 {
		w = W
		goto as
	}
	bA = Fn1501(m, W, cY)
	a = m.M
	if bA == 0 {
		d = s
		e = j
		goto a
	}
	w = bA
as:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[20])))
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
	aO = Fn1378(m, an)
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
	C = Fn1367(m, c4, b+68, -2147483647)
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
	Fn1408(m, C, D, D)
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
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, ch, b, ci, ae, af, aw, ag, cj, ck, p, V, cl, cm, cn, W int32
	var ax, c, co, ay, cp, az, cq, X, cr, cs, ct, aA, aB, cu, d, aC int32
	var cv, ah, cw, B, aD, aE, cx, cy, cz, aF, e, cA, aG, cB, aH, cC int32
	var cD, q, C, aI, aJ, ai, aK, aL, aM, aN, cE, aj, cF, D, aO, aP int32
	var cG, cH, cI, aQ, f, cJ, aR, cK, aS, cL, cM, r, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, cN, a3, cO, a4, cP, cQ, g, a5, cR, ak int32
	var cS, E, a6, a7, cT, cU, cV, a8, h, cW, a9, cX, ba, cY, cZ, s int32
	var bb, bc, bd, al, be, bf, bg, bh, bi, c0, bj, c1, bk, c2, c3, i int32
	var bl, c4, am, c5, F, bm, bn, c6, c7, c8, bo, j, c9, bp, da, bq int32
	var db, dc, t, br, bs, bt, bu, bv, bw, bx, by, bz, bA, dd, an, de int32
	var G, bB, bC, df, dg, dh, bD, k, di, bE, dj, bF, dk, dl, l, bG int32
	var bH, bI, bJ, bK, dm, ao, dn, H, bL, bM, do, dp, dq, bN, n, dr int32
	var bO, ds, bP, dt, du, A, bQ, bR, bS, dv, dw, Y, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, ap, I, J, K, u, v, w, x, aq int32
	var ar, Z, as, at, b4, b5, aa, ab, ac, ad, b6, b7, L, N, O, P int32
	var Q, R, b8, b9, y, z, ca, cb, o, cc, au, cd, S, T, ce, cf int32
	var cg, U int32
	var dx int64
	_, _ = cn, ct
	av = 0
	ch = m.G0
	b = ch - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	ci = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dx
	if l3 == av {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 3461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 98896
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, X+98279, b)
	a = m.M
b:
	cg = m.G1
	Fn1958(m, cg+3441, 194, cg+1003)
	a = m.M
	U = 0
f:
	m.G0 = b + 80
	return U
n:
	if d != 0 {
		goto U
	}
	o = 195
a:
	cc = m.G1
	Fn1958(m, cc+3441, o, cc+1003)
	a = m.M
	au = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd == au {
		U = au
		goto f
	}
	S = au
	T = cd
o:
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		U = S
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		U = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	U = S
	goto f
V:
	cu = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	d = cu
	goto n
W:
	if p == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
h:
	co = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[22])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if az == 0 {
		goto V
	}
	cq = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	d = cq
	goto n
l:
	if l2 != 1 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	c = W
	goto h
m:
	ag = 0
	cj = m.G1
	ck = Fn2256(m, l3, l1+l2<<2, b+64, ag, b+60, l2, ae, cj+3461, ag)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ck < ag {
		goto W
	}
	if l2 != 0 {
		c = p
		goto h
	}
	if p != 0 {
		c = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 3461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 98896
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, V+98279, b+32)
	a = m.M
	goto b
S:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto m
U:
	aC = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23])))
	ah = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[24])))
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ah, cw)
	a = m.M
	if B == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		e = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD + 1
	e = B
p:
	cA = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[25])))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aH == 0 {
		goto aa
	}
	cC = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	q = cC
ab:
	C = 195
	if q == 0 {
		I = e
		J = d
		K = C
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = 0
	aK = Fn2264(m, d, q)
	a = m.M
	if aK < ai {
		u = ai
		v = q
		w = d
		x = C
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if aK != 0 {
		goto ac
	}
	aN = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
	aj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[24])))
	cF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cE, aj, cF)
	a = m.M
	if D == 0 {
		goto ad
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		f = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
	f = D
s:
	cJ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[26])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aS == 0 {
		goto ae
	}
	cL = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	r = cL
af:
	if r == 0 {
		u = ai
		v = f
		w = d
		x = C
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aV = 0
	aW = Fn2264(m, d, r)
	a = m.M
	if aV <= aW {
		goto ag
	}
	u = r
	v = aV
	w = d
	x = C
c:
	aq = u
	ar = v
	Z = w
	as = x
	at = 0
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	if aq == 0 {
		L = ar
		N = as
		O = at
		goto i
	}
	aa = aq
	ab = ar
	ac = as
	ad = at
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		L = ab
		N = ac
		O = ad
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		L = ab
		N = ac
		O = ad
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = ab
	N = ac
	O = ad
i:
	if L == 0 {
		y = N
		z = O
		goto j
	}
	P = L
	Q = N
	R = O
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		y = Q
		z = R
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		y = Q
		z = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = Q
	z = R
j:
	if z == 0 {
		o = y
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		o = y
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		o = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = y
	goto a
e:
	u = I
	v = 0
	w = J
	x = K
	goto c
w:
	I = 0
	J = d
	K = 195
	goto e
Z:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto aj
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aE, cy)
	a = m.M
	if cz == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aF = Fn1978(m, ah)
	a = m.M
	if aF == 0 {
		goto w
	}
	e = aF
	goto p
aa:
	cD = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	q = cD
	goto ab
x:
	I = 0
	J = d
	K = C
	goto e
y:
	I = 0
	J = g
	K = 196
	goto e
z:
	P = i
	Q = 197
	R = 0
	goto v
k:
	P = c
	Q = 198
	R = ap
	goto v
A:
	ap = 0
	goto k
d:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		S = b1
		T = c
		goto o
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	S = b3
	T = c
	goto o
g:
	cN = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[27])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a4 == 0 {
		goto ak
	}
	cP = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	g = cP
al:
	if g != 0 {
		goto am
	}
	o = 196
	goto a
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
ad:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto an
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aP, cH)
	a = m.M
	if cI == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aQ = Fn1978(m, aj)
	a = m.M
	if aQ == 0 {
		goto x
	}
	f = aQ
	goto s
ae:
	cM = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	r = cM
	goto af
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if aW != 0 {
		goto g
	}
	goto d
ak:
	cQ = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	g = cQ
	goto al
am:
	a5 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[24])))
	cS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ak, cS)
	a = m.M
	if E == 0 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		h = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a6 + 1
	h = E
D:
	cW = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[28])))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if ba == 0 {
		goto ap
	}
	cY = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, h, a9)
	a = m.M
	s = cY
aq:
	bb = 196
	if s == 0 {
		I = h
		J = g
		K = bb
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	al = 0
	be = Fn2264(m, g, s)
	a = m.M
	if be < al {
		u = al
		v = s
		w = g
		x = bb
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	if be == 0 {
		goto d
	}
	c0 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[29])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bk == 0 {
		goto ar
	}
	c2 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	i = c2
as:
	if i != 0 {
		goto at
	}
	o = 197
	goto a
ao:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a7, cU)
	a = m.M
	if cV == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn1978(m, ak)
	a = m.M
	if a8 == 0 {
		goto y
	}
	h = a8
	goto D
ap:
	cZ = m.Env.PyObject_GetAttr(m, h, a9)
	a = m.M
	s = cZ
	goto aq
ar:
	c3 = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	i = c3
	goto as
at:
	bl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	am = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[24])))
	c5 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c4, am, c5)
	a = m.M
	if F == 0 {
		goto av
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		j = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bm + 1
	j = F
H:
	c9 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[30])))
	da = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bq == 0 {
		goto aw
	}
	db = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, bp)
	a = m.M
	t = db
ax:
	if t != 0 {
		goto ay
	}
	u = al
	v = i
	w = j
	x = 197
	goto c
av:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto az
	}
	c6 = m.G11
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bn, c7)
	a = m.M
	if c8 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bo = Fn1978(m, am)
	a = m.M
	if bo == 0 {
		goto z
	}
	j = bo
	goto H
aw:
	dc = m.Env.PyObject_GetAttr(m, j, bp)
	a = m.M
	t = dc
	goto ax
ay:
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
	bt = 0
	bu = Fn2264(m, i, t)
	a = m.M
	if !(bt <= bu) {
		aa = t
		ab = i
		ac = 197
		ad = bt
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if bu == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aA:
	bA = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[23])))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[24])))
	de = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, an, de)
	a = m.M
	if G == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		k = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
	k = G
L:
	di = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[30])))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bF == 0 {
		goto aC
	}
	dk = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, k, bE)
	a = m.M
	l = dk
aD:
	bG = 198
	bH = 0
	if l != 0 {
		goto aE
	}
	u = bH
	v = c
	w = k
	x = bG
	goto c
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aF
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bC, dg)
	a = m.M
	if dh == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bD = Fn1978(m, an)
	a = m.M
	if bD == 0 {
		goto A
	}
	k = bD
	goto L
aC:
	dl = m.Env.PyObject_GetAttr(m, k, bE)
	a = m.M
	l = dl
	goto aD
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bK = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[23])))
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[24])))
	dn = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ao, dn)
	a = m.M
	if H == 0 {
		goto aG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		n = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bL + 1
	n = H
N:
	dr = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[31])))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bP == 0 {
		goto aH
	}
	dt = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, n, bO)
	a = m.M
	A = dt
aI:
	if A != 0 {
		goto aJ
	}
	aq = bH
	ar = c
	Z = n
	as = bG
	at = l
	goto ah
aG:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aK
	}
	do = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bM, dp)
	a = m.M
	if dq == 0 {
		ap = l
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bN = Fn1978(m, ao)
	a = m.M
	if bN == 0 {
		ap = l
		goto k
	}
	n = bN
	goto N
aH:
	du = m.Env.PyObject_GetAttr(m, n, bO)
	a = m.M
	A = du
	goto aI
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bS = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, dw, b+64, int32(-2147483644), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if Y == 0 {
		o = 198
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bZ {
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b0
	if b0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, ap, bU, K, aq, ab, ar, ac, as, bV, bW, ad, at, ae, au int32
	var L, bX, bY, bZ, b0, b1, av, af, ag, aw, b2, ax, ay, ah, l, n int32
	var b3, b4, b5, b6, az, s, aA, h, aB, c, i, o, aC, t, b7, b8 int32
	var d, aD, aE, aF, aG, aH, aI, p, aJ, b9, ca, N, cb, cc, u, aK int32
	var aL, aM, ai, cd, aj, v, aN, w, aO, aP, ce, cf, aQ, aR, aS, x int32
	var cg, ch, O, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ak, ci, q int32
	var y, a3, z, a4, a5, cj, j, a6, a7, a8, al, ck, A, a9, B, ba int32
	var bb, cl, cm, bc, bd, be, bf, bg, C, cn, co, P, bh, bi, bj, bk int32
	var bl, bm, bn, am, cp, an, D, bo, E, bp, bq, cq, Q, br, bs, bt int32
	var bu, bv, bw, bx, by, cr, cs, ct, cu, cv, bz, bA, ao, bB, bC, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, R, S int32
	var bD, bE, e, f, g, bF, T, U, V, F, G, H, bG, bH, r, k int32
	var bI, bJ, W, bK, bL, X, bM, bN, I, Y, cL, cM, cN, Z, bO, bP int32
	var aa, bQ, bR, bS, J int32
	var cO int64
	_, _, _, _, _, _ = bZ, cv, cA, cF, cK, cN
	bT = m.G0
	b = bT - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	ap = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	cO = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	if l3 == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto c
	}
	if K == 0 {
		goto l
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto m
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 38358
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 24710
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, L+98279, b+64)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aa == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	bS = m.G1
	Fn3384(m, bS+38340, 200, bS+1368)
	a = m.M
	J = 0
e:
	m.G0 = b + 144
	return J
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Z == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y + 38358
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 24710
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, Y+98279, b+96)
	a = m.M
	goto c
Q:
	I = l + 2
	goto b
R:
	I = l + 3
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aA + 1
S:
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aB = m.Env.PyObject_Size(m, s)
	a = m.M
	if aB != -1 {
		goto T
	}
	e = s
	f = 0
	g = 201
a:
	bF = m.G1
	Fn3384(m, bF+38340, g, bF+1368)
	a = m.M
	T = e
	U = f
	V = 0
n:
	if U == 0 {
		r = T
		k = V
		goto i
	}
	F = T
	G = U
	H = V
o:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		r = F
		k = H
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		r = F
		k = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	r = F
	k = H
i:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if X == 0 {
		J = k
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		J = k
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		J = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = k
	goto e
q:
	av = (2 - l2) & 3
	if av == 0 {
		ah = l2
		goto U
	}
	af = l2
	ag = b + 136 + l2<<2
	aw = av
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b2 == 0 {
		I = af
		goto b
	}
	ax = af + 1
	ay = aw + -1
	if ay != 0 {
		af = ax
		ag = ag + 4
		aw = ay
		goto V
	}
	ah = ax
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = ah
	n = b + 136 + ah<<2
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b3 == 0 {
		I = l
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b4 != 0 {
		goto X
	}
	I = l + 1
	goto b
N:
	b0 = m.G1
	b1 = Fn3425(m, l3, aq, b+120, b+136, l2, K, b0+38358)
	a = m.M
	if b1 < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto P
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ae
	goto f
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	bV = m.G1
	bW = Fn3425(m, l3, aq, b+120, b+136, l2, K, bV+38358)
	a = m.M
	if bW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	goto m
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b5 == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b6 == 0 {
		goto R
	}
	az = l + 4
	if az != 2 {
		l = az
		n = n + 16
		goto W
	}
	goto f
T:
	c = s
	i = 0
	o = aB
ac:
	if o == 0 {
		goto ad
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
ae:
	t = m.Env.PyLong_FromSsize_t(m, o)
	a = m.M
	if t != 0 {
		goto af
	}
	R = i
	S = 203
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bD <= 1073741823 {
		goto ah
	}
	e = c
	f = R
	g = S
	goto a
r:
	cG = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	cH = m.G1
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+67404, b+32)
	a = m.M
	e = c
	f = d
	g = 215
	goto a
s:
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	cC = m.G1
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, cC+67404, b)
	a = m.M
	e = c
	f = d
	g = 213
	goto a
t:
	cw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = m.G1
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, cx+11081, b+48)
	a = m.M
	e = c
	f = d
	g = 209
	goto a
ai:
	ao = 210
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		e = c
		f = d
		g = ao
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		e = c
		f = d
		g = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = d
	g = ao
	goto a
g:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		e = c
		f = d
		g = q
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		e = c
		f = d
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = d
	g = q
	goto a
u:
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = m.G1
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, cs+11081, b+16)
	a = m.M
	goto g
ad:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx <= 1073741823 {
		goto aj
	}
	T = c
	U = i
	V = bw
	goto n
ak:
	e = Q
	f = d
	g = 216
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	d = m.Env.PyObject_VectorcallMethod(m, b8, b+120, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if d == 0 {
		e = c
		f = i
		g = 203
		goto a
	}
	if i == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	p = m.Env.PyObject_Size(m, d)
	a = m.M
	switch p + 1 {
	case 0:
		e = c
		f = d
		g = 204
		goto a
	case 1:
		goto al
	default:
	}
	if p < o {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	if ai == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if cd == 0 {
		goto t
	}
	aj = 209
	v = m.Env.PyLong_FromSsize_t(m, o)
	a = m.M
	if v == 0 {
		e = c
		f = d
		g = aj
		goto a
	}
	aN = m.G5
	w = m.Env.PySlice_New(m, aN, v, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if w == 0 {
		e = c
		f = d
		g = aj
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cf = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, d, w, c)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if cf < 0 {
		e = c
		f = d
		g = aj
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 1
an:
	x = m.Env.PyLong_FromSsize_t(m, o)
	a = m.M
	if x == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	O = m.Env.PyObject_VectorcallMethod(m, ch, b+120, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if O != 0 {
		goto ao
	}
	e = c
	f = d
	g = 210
	goto a
al:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	N = 206
	cb = m.G6
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	u = Fn3391(m, cc, b+124, -2147483647)
	a = m.M
	if u == aJ {
		e = c
		f = d
		g = N
		goto a
	}
	Fn3444(m, u)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		e = c
		f = d
		g = N
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		e = c
		f = d
		g = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = c
	f = d
	g = N
	goto a
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if ak == 0 {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if ci == 0 {
		goto s
	}
	q = 213
	y = m.Env.PyLong_FromSsize_t(m, p)
	a = m.M
	if y == 0 {
		e = c
		f = d
		g = q
		goto a
	}
	a3 = m.G5
	z = m.Env.PySlice_New(m, a3, y, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if z == 0 {
		e = c
		f = d
		g = q
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if j == 0 {
		e = c
		f = d
		g = q
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	if al == 0 {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if ck == 0 {
		goto u
	}
	A = m.Env.PyLong_FromSsize_t(m, p)
	a = m.M
	if A == 0 {
		goto g
	}
	a9 = m.G5
	B = m.Env.PySlice_New(m, a9, A, a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if B == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, d, B, j)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if cm < 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bg + 1
ap:
	C = m.Env.PyLong_FromSsize_t(m, p)
	a = m.M
	if C != 0 {
		goto aq
	}
	R = d
	S = 214
	goto ag
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		F = c
		G = d
		H = aZ
		goto o
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	F = c
	G = d
	H = a1
	goto o
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	P = m.Env.PyObject_VectorcallMethod(m, co, b+120, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if P == 0 {
		e = c
		f = d
		g = 214
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if am == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if cp == 0 {
		goto r
	}
	an = 215
	D = m.Env.PyLong_FromSsize_t(m, p)
	a = m.M
	if D == 0 {
		e = c
		f = d
		g = an
		goto a
	}
	bo = m.G5
	E = m.Env.PySlice_New(m, D, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if E == 0 {
		e = c
		f = d
		g = an
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Q = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if Q == 0 {
		e = c
		f = d
		g = an
		goto a
	}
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
	bv = m.Env.PyObject_Size(m, Q)
	a = m.M
	if bv != -1 {
		c = Q
		i = d
		o = bv
		goto ac
	}
	goto ak
aj:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	T = c
	U = i
	V = by
	goto n
ah:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		e = c
		f = R
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = R
	g = S
	goto a
}
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b6, b, ax, I, ay, W, az, X, aA, Y, aB, b7, b8, Z, aC int32
	var aa, aD, ab, aE, J, b9, ca, cb, cc, cd, aF, aG, ac, ad, ce, ae int32
	var af, p, q, cf, cg, ch, ci, aH, cj, c, t, h, ck, aI, cl, cm int32
	var aJ, ag, aK, aL, aM, cn, co, cp, cq, cr, cs, ct, cu, u, ah, aN int32
	var ai, aO, cv, cw, aP, aj, aQ, aR, cx, cy, cz, cA, cB, cC, cD, cE int32
	var k, aS, cF, e, cG, cH, cI, aT, ak, aU, aV, aW, cJ, cK, cL, cM int32
	var cN, cO, v, w, aX, aY, aZ, a0, al, a1, cP, x, a2, a3, d, f int32
	var a4, a5, a6, cQ, l, cR, a7, cS, cT, cU, y, am, a8, an, a9, ba int32
	var bb, bc, z, bd, ao, ap, aq, cV, cW, ar, be, cX, cY, as, cZ, c0 int32
	var A, bf, K, bg, c1, bh, L, c2, c3, c4, bi, i, c5, bj, at, N int32
	var c6, c7, c8, bk, j, au, c9, da, db, bl, dc, dd, bm, bn, bo, bp int32
	var bq, B, r, s, br, bs, bt, bu, bv, bw, bx, by, de, df, C, bz int32
	var bA, bB, bC, bD, bE, bF, bG, O, bH, bI, g, bJ, D, E, F, bK int32
	var bL, bM, bN, bO, n, o, bP, bQ, P, bR, bS, Q, bT, bU, R, bV int32
	var bW, G, S, dg, dh, di, T, bX, bY, U, bZ, b0, V, b1, b2, b3 int32
	var H int32
	var dj, dk, dl, dm, b4, av, b5 int64
	var dn, do float64
	_, _ = cb, di
	aw = 0
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dk
	if l3 == aw {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto u
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 18237
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24710
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+98279, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	b3 = m.G1
	Fn4117(m, b3+18220, 61, b3+1880)
	a = m.M
	H = 0
g:
	m.G0 = b + 112
	return H
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 18237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 24710
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, S+98279, b+32)
	a = m.M
	goto e
L:
	G = q + 2
	goto c
M:
	G = q + 3
	goto c
N:
	G = l2 + ad
	goto c
h:
	cj = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cj != t {
		goto O
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = m.G5
	if c != ck {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G36
	cm = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[41])))
	if aI != cl {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ag&1 == 0 {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		e = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
	e = h
o:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G36
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[42])))
	if cG != cH {
		goto S
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak&1 == 0 {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if aU <= 1073741823 {
		goto U
	}
	d = e
	f = e
b:
	a4 = 0
	a5 = 75
	a6 = Fn4195(m, f, d)
	a = m.M
	if a6 < a4 {
		g = a5
		goto a
	}
	if a6 == 0 {
		goto V
	}
	cQ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[43])))
	cR = m.G5
	if l == cR {
		goto x
	}
	if d == l {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G35
	if a7 != cS {
		goto W
	}
	cT = Fn4196(m, d, l)
	a = m.M
	as = cT
X:
	if as < 0 {
		g = a5
		goto a
	}
	bg = as
Y:
	if bg != 0 {
		goto i
	}
V:
	c1 = m.G1
	bh = 77
	L = m.Env.PyObject_Repr(m, f)
	a = m.M
	if L == 0 {
		g = bh
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[44])))
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c4 = m.G17
	if c3 == c4 {
		i = L
		goto Z
	}
	bi = Fn4198(m, L, c2)
	a = m.M
	if bi == 0 {
		g = bh
		goto a
	}
	i = bi
Z:
	c5 = m.G1
	bj = 77
	at = 0
	N = m.Env.PyObject_Repr(m, d)
	a = m.M
	if N == at {
		r = bj
		s = at
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[44])))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c8 = m.G17
	if c7 == c8 {
		j = N
		goto aa
	}
	bk = Fn4198(m, N, c6)
	a = m.M
	if bk == 0 {
		r = bj
		s = at
		goto y
	}
	j = bk
aa:
	au = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	B = Fn4199(m, b+80, 5, dc+dd+38, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if B != 0 {
		goto ab
	}
	r = 76
	s = j
y:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if s == 0 {
		g = r
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		g = r
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu == 0 {
		bF = r
		bG = s
		goto A
	}
	g = r
a:
	bJ = m.G1
	Fn4117(m, bJ+18220, g, bJ+1880)
	a = m.M
	D = d
	E = f
	F = a4
B:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		n = D
		o = F
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		n = D
		o = F
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = D
	o = F
p:
	if n == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		H = o
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		H = o
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		H = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	H = o
	goto g
C:
	aF = 3
	aG = l2 & aF
	if aG == aF {
		af = l2
		goto ac
	}
	ac = b + 56 + l2<<2
	ad = 0
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ce == 0 {
		goto N
	}
	ae = ad + 1
	if aG^ae != 3 {
		ac = ac + 4
		ad = ae
		goto ad
	}
	af = l2 + ae
ac:
	if uint32(l2) < 3 {
		goto h
	}
	p = b + 56 + af<<2
	q = af
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if cf == 0 {
		G = q
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cg != 0 {
		goto af
	}
	G = q + 1
	goto c
I:
	cc = m.G1
	cd = Fn4188(m, l3, ay, b+80, b+56, l2, I, cc+18237)
	a = m.M
	if cd < 0 {
		goto e
	}
	goto C
u:
	if l2 != 3 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto h
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	b7 = m.G1
	b8 = Fn4188(m, l3, ay, b+80, b+56, l2, I, b7+18237)
	a = m.M
	if b8 < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto v
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	goto w
af:
	ch = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ch == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ci == 0 {
		goto M
	}
	aH = q + 4
	if aH != 3 {
		p = p + 16
		q = aH
		goto ae
	}
	goto h
D:
	bO = m.G1
	Fn4117(m, bO+18220, bN, bO+1880)
	a = m.M
	n = bM
	o = 0
	goto p
j:
	if x != 0 {
		d = x
		f = e
		goto b
	}
	a2 = m.G1
	Fn4117(m, a2+18220, 71, a2+1880)
	a = m.M
	a3 = 0
	D = a3
	E = e
	F = a3
	goto B
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV != 0 {
		goto an
	}
	al = a0
ao:
	a1 = base.I32_div_s(al, int32(4))
	cP = m.Env.PyLong_FromLong(m, a1-base.B2i32(al < a1<<2))
	a = m.M
	x = cP
	goto j
E:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
ap:
	if v == 0 {
		d = c
		f = w
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		d = c
		f = w
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		d = c
		f = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	f = w
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aS + 1
aq:
	cF = m.G5
	if c != cF {
		v = 0
		w = t
		goto E
	}
	e = t
	goto o
P:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		ai = ah
		goto ar
	}
	aN = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	ai = aN
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G36
	cw = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[42])))
	if aO != cv {
		goto as
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj&1 == 0 {
		goto at
	}
	if 1073741823 < ai {
		k = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	k = c
d:
	if k != 0 {
		v = c
		w = k
		goto E
	}
	bM = c
	bN = 67
	goto D
k:
	if u != 0 {
		e = u
		goto o
	}
	bM = 0
	bN = 64
	goto D
Q:
	cs = m.G35
	if aI != cs {
		goto au
	}
	dn = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ct = m.Env.PyFloat_FromDouble(m, base.F64_mul(dn, float64(1024)))
	a = m.M
	u = ct
	goto k
R:
	if ag&-8 != 8 {
		goto av
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ag&2 != 0 {
		goto aw
	}
	aM = aL
ax:
	cn = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aM)<<10)
	a = m.M
	u = cn
	goto k
av:
	co = m.G36
	cp = *(*int32)(unsafe.Add(a, uint32(co)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	cr = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, h, aJ)
	a = m.M
	u = cr
	goto k
aw:
	aM = 0 - aL
	goto ax
au:
	cu = m.Env.PyNumber_Multiply(m, h, aJ)
	a = m.M
	u = cu
	goto k
as:
	cC = m.G35
	if aO != cC {
		goto ay
	}
	do = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cD = m.Env.PyFloat_FromDouble(m, base.F64_mul(do, float64(4)))
	a = m.M
	k = cD
	goto d
at:
	if aj&-8 != 8 {
		goto az
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj&2 != 0 {
		goto aA
	}
	aR = aQ
aB:
	cx = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aR)<<2)
	a = m.M
	k = cx
	goto d
az:
	cy = m.G36
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, aP, c)
	a = m.M
	k = cB
	goto d
aA:
	aR = 0 - aQ
	goto aB
ay:
	cE = m.Env.PyNumber_Multiply(m, aP, c)
	a = m.M
	k = cE
	goto d
S:
	cO = m.Env.PyNumber_FloorDivide(m, e, aT)
	a = m.M
	x = cO
	goto j
T:
	aV = ak & 2
	aW = int32(uint32(ak) >> 3)
	if aW == 1 {
		goto am
	}
	if aW != 2 {
		goto aC
	}
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	b4 = dl<<30 | dm
	if aV != 0 {
		goto aD
	}
	av = b4
aE:
	b5 = base.I64_div_s(av, int64(4))
	cJ = m.Env.PyLong_FromLongLong(m, b5-base.I64_extend_i32_u(base.B2i32(av < b5<<2)))
	a = m.M
	x = cJ
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
	d = e
	f = e
	goto b
aC:
	cK = m.G36
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+116))
	cN = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, e, aT)
	a = m.M
	x = cN
	goto j
aD:
	av = 0 - b4
	goto aE
an:
	al = 0 - a0
	goto ao
i:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto aF
	}
	g = 79
	goto a
l:
	bg = int32(uint32(K^-1) >> 31)
	goto Y
t:
	if A == 0 {
		goto i
	}
	if y&2 != 0 {
		goto aG
	}
	bf = A
aH:
	K = bf
	goto l
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = cZ - c0
	goto t
x:
	cX = m.Env.PyObject_RichCompare(m, d, l, int32(5))
	a = m.M
	cY = Fn4197(m, cX)
	a = m.M
	as = cY
	goto X
W:
	cU = m.G36
	if a7 != cU {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if y != am {
		goto aJ
	}
	z = int32(uint32(y) >> 3)
aK:
	if z == 0 {
		goto i
	}
	if z == 1 {
		goto aI
	}
	bd = z<<2 + 8
	ao = z
	ap = d + bd
	aq = l + bd
aL:
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cV - cW
	if uint32(ao) < 2 {
		A = ar
		goto t
	}
	be = -4
	if ar == 0 {
		ao = ao + -1
		ap = ap + be
		aq = aq + be
		goto aL
	}
	A = ar
	goto t
aJ:
	a8 = 3
	an = y & a8
	a9 = am & a8
	if !(uint32(an) <= uint32(a9)) {
		K = -1
		goto l
	}
	if !(uint32(a9) <= uint32(an)) {
		K = 1
		goto l
	}
	ba = 3
	bb = int32(uint32(y) >> (uint(ba) % 32))
	bc = (bb - int32(uint32(am)>>(uint(ba)%32))) * (1 - an)
	if bc != 0 {
		K = bc
		goto l
	}
	z = bb
	goto aK
aG:
	bf = 0 - A
	goto aH
A:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	g = bF
	goto a
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	C = Fn4128(m, df, b+76, -2147483647)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	bB = 76
	if C == 0 {
		g = bB
		goto a
	}
	Fn4189(m, C)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		g = bB
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	bE = 76
	if bD != 0 {
		g = bE
		goto a
	}
	bF = bE
	bG = C
	goto A
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = f
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = d
	D = d
	E = f
	F = O
	goto B
}
func Fn4280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, Z, bO, C, aa, P, ab, Q, ac, bP, bQ, R, ad, S, ae int32
	var D, bR, bS, bT, bU, bV, af, T, U, ag, bW, ah, ai, V, q, r int32
	var bX, bY, bZ, b0, aj, b1, c, s, b2, b3, b4, ak, al, b5, E, b6 int32
	var F, b7, b8, t, am, an, b9, ca, ao, cb, ap, cc, cd, g, aq, ar int32
	var as, ce, cf, G, at, W, au, av, aw, ax, ay, cg, az, ch, aA, ci int32
	var cj, ck, cl, aB, aC, cm, cn, H, aD, aE, aF, aG, co, cp, u, aH int32
	var aI, cq, cr, aJ, cs, aK, ct, cu, e, X, aL, cv, aM, cw, aN, cx int32
	var cy, j, aO, cz, aP, cA, aQ, cB, cC, v, cD, cE, i, aR, aS, aT int32
	var aU, aV, aW, aX, aY, cF, aZ, cG, a0, cH, cI, a1, I, a2, cJ, a3 int32
	var cK, a4, cL, cM, f, a5, cN, a6, cO, a7, cP, cQ, h, a8, a9, cR int32
	var ba, cS, bb, cT, cU, w, bc, bd, cV, cW, J, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, x, k, l, n, o, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, d, bC, Y, bD, y, z, bE, bF int32
	var p, K, bG, bH, A, L, cX, cY, cZ, N, bI, bJ, O, bK, bL, bM int32
	var B int32
	var c0 int64
	_, _ = bT, cZ
	bN = m.G0
	b = bN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	c0 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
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
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto p
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 58852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24710
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+98279, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bM = m.G1
	Fn4117(m, bM+58823, 661, bM+1880)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 58852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, L+98279, b+32)
	a = m.M
	goto d
L:
	A = q + 2
	goto b
M:
	A = q + 3
	goto b
g:
	b1 = m.G31
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 == s {
		goto q
	}
	b2 = m.G30
	if s == b2 {
		goto q
	}
	b3 = m.G5
	if s != b3 {
		goto N
	}
q:
	b4 = m.G31
	al = base.B2i32(s == b4)
O:
	b5 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[50])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if al == 0 {
		goto P
	}
	if F == 0 {
		goto Q
	}
	b7 = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	t = b7
R:
	if t != 0 {
		goto S
	}
	d = 663
a:
	bC = m.G1
	Fn4117(m, bC+58823, d, bC+1880)
	a = m.M
	Y = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bD == Y {
		p = Y
		goto k
	}
	y = Y
	z = bD
r:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		p = y
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		p = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = y
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		B = p
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		B = p
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		B = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = p
	goto f
s:
	af = (2 - l2) & 3
	if af == 0 {
		V = l2
		goto T
	}
	T = l2
	U = b + 56 + l2<<2
	ag = af
U:
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if bW == 0 {
		A = T
		goto b
	}
	ah = T + 1
	ai = ag + -1
	if ai != 0 {
		T = ah
		U = U + 4
		ag = ai
		goto U
	}
	V = ah
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = V
	r = b + 56 + V<<2
V:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if bX == 0 {
		A = q
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bY != 0 {
		goto W
	}
	A = q + 1
	goto b
I:
	bU = m.G1
	bV = Fn4188(m, l3, aa, b+64, b+56, l2, C, bU+58852)
	a = m.M
	if bV < 0 {
		goto d
	}
	goto s
o:
	if l2 != 2 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto g
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bP = m.G1
	bQ = Fn4188(m, l3, aa, b+64, b+56, l2, C, bP+58852)
	a = m.M
	if bQ < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto p
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bZ == 0 {
		goto L
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b0 == 0 {
		goto M
	}
	aj = q + 4
	if aj != 2 {
		q = aj
		r = r + 16
		goto V
	}
	goto g
N:
	ak = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= ak {
		al = ak
		goto O
	}
	d = 662
	goto a
t:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	d = bA
	goto a
h:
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
	if o == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if n == 0 {
		d = k
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		d = k
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		d = k
		goto a
	}
	bA = k
	bB = n
	goto t
ab:
	if 1073741823 < I {
		d = X
		goto a
	}
	bq = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	br = 673
	if bq != 0 {
		d = br
		goto a
	}
	bA = br
	bB = i
	goto t
c:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		y = bn
		z = c
		goto r
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	y = bp
	z = c
	goto r
v:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto c
P:
	if F == 0 {
		goto ac
	}
	co = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	u = co
ad:
	if u != 0 {
		goto ae
	}
	d = 672
	goto a
Q:
	b8 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	t = b8
	goto R
S:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	b9 = m.G5
	if t == b9 {
		goto af
	}
	ca = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[50])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ap == 0 {
		goto ag
	}
	cc = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	g = cc
ah:
	aq = 664
	if g == 0 {
		d = aq
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
ai:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	G = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto n
	}
	W = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		av = W
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto n
	}
	av = au
aj:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if G == 0 {
		d = aq
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	cg = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[50])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if aA == 0 {
		goto ak
	}
	ci = m.G5
	cj = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, ci)
	a = m.M
	aB = cj
al:
	if !(0 <= aB) {
		d = 665
		goto a
	}
af:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if H != 0 {
		goto an
	}
	d = 666
	goto a
ag:
	cd = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	g = cd
	goto ah
ak:
	ck = m.G5
	cl = m.Env.PyObject_SetAttr(m, c, az, ck)
	a = m.M
	aB = cl
	goto al
an:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	if aG == 0 {
		bm = H
		goto v
	}
	goto c
ac:
	cp = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	u = cp
	goto ad
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	cq = m.G5
	if u != cq {
		goto i
	}
	cr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[53])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aK == 0 {
		goto ao
	}
	ct = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	e = ct
ap:
	X = 673
	if e == 0 {
		d = X
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
aq:
	cv = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[54])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aN == 0 {
		goto ar
	}
	cx = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	j = cx
as:
	aO = 0
	if j != 0 {
		goto at
	}
	x = e
	k = 674
	l = 0
	n = aO
	o = e
	goto h
i:
	cJ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[53])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a4 == 0 {
		goto au
	}
	cL = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	f = cL
av:
	if f != 0 {
		goto aw
	}
	d = 677
	goto a
ao:
	cu = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	e = cu
	goto ap
ar:
	cy = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	j = cy
	goto as
at:
	cz = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[55])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aQ == 0 {
		goto ax
	}
	cB = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	v = cB
ay:
	if v != 0 {
		goto az
	}
	x = e
	k = 675
	l = j
	n = aO
	o = e
	goto h
ax:
	cC = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	v = cC
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	i = m.Env.PyObject_VectorcallMethod(m, cE, b+64, int32(-2147483645), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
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
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if i == 0 {
		d = X
		goto a
	}
	cF = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[50])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if a0 == 0 {
		goto aA
	}
	cH = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, i)
	a = m.M
	a1 = cH
aB:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 < 0 {
		goto ab
	}
	if 1073741823 < I {
		goto i
	}
	a2 = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
aA:
	cI = m.Env.PyObject_SetAttr(m, c, aZ, i)
	a = m.M
	a1 = cI
	goto aB
au:
	cM = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	f = cM
	goto av
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
aC:
	cN = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[57])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a7 == 0 {
		goto aD
	}
	cP = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	h = cP
aE:
	a8 = 677
	a9 = 0
	if h != 0 {
		goto aF
	}
	x = f
	k = a8
	l = 0
	n = f
	o = a9
	goto h
aD:
	cQ = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	h = cQ
	goto aE
aF:
	cR = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[58])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bb == 0 {
		goto aG
	}
	cT = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, h, ba)
	a = m.M
	w = cT
aH:
	if w != 0 {
		goto aI
	}
	x = f
	k = a8
	l = h
	n = f
	o = a9
	goto h
aG:
	cU = m.Env.PyObject_GetAttr(m, h, ba)
	a = m.M
	w = cU
	goto aH
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	J = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if J == 0 {
		d = 677
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto c
	}
	bm = J
	goto v
}
func Fn4303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cn, b, ao, W, X, ap, Y, aq, Z, ar, co, cp, as, cq, at int32
	var cr, au, aa, av, cs, aw, ct, ax, ab, cu, H, cv, cw, cx, I, ay int32
	var az, J, aA, aB, K, aC, ac, ad, ae, aD, cy, aE, cz, aF, af, cA int32
	var aG, cB, aH, c, d, s, aI, aJ, aK, cC, ag, cD, x, aL, t, cE int32
	var aM, aN, aO, cF, cG, cH, L, aP, aQ, N, aR, aS, aT, aU, cI, cJ int32
	var cK, aV, g, aW, cL, ah, cM, y, aX, aY, cN, cO, cP, aZ, k, cQ int32
	var a0, cR, a1, cS, cT, u, a2, a3, cU, cV, ai, aj, a4, a5, a6, a7 int32
	var v, z, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, cW, cX, bi int32
	var bj, O, bk, cY, bl, ak, bm, bn, A, cZ, c0, c1, c2, bo, bp, c3 int32
	var c4, c5, P, bq, al, br, bs, bt, am, B, C, bu, bv, f, bw, bx int32
	var c6, an, l, D, by, c7, c8, Q, bz, bA, bB, bC, n, o, bD, bE int32
	var bF, bG, c9, bH, da, bI, db, dc, bJ, dd, bK, de, bL, df, dg, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, dh, bW, bX, di, dj, dk, bY int32
	var bZ, b0, b1, b2, b3, p, w, q, r, b4, b5, b6, b7, b8, b9, ca int32
	var cb, h, i, j, cc, E, R, S, cd, ce, cf, cg, T, ch, ci, U int32
	var cj, ck, V, cl, cm, F int32
	var dl, dm int64
	_, _, _, _, _, _ = cx, cE, cH, c2, c5, dk
	G = 0
	cn = m.G0
	b = cn - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ao = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	if l3 == G {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 18367
	cE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aM = t + 5792
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 1 {
		goto V
	}
	aN = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if l2 < 1 {
		goto X
	}
	aO = t + 24710
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, t+98279, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	aT = m.G1
	Fn4117(m, aT+18338, 863, aT+1880)
	a = m.M
	F = 0
c:
	m.G0 = b + 144
	return F
t:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		F = E
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		F = E
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		F = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = E
	goto c
a:
	cc = m.G1
	Fn4117(m, cc+18338, j, cc+1880)
	a = m.M
	E = 0
	R = h
	S = i
	goto t
l:
	aW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[62])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ah, cM)
	a = m.M
	if y == 0 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		k = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	k = y
w:
	cQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[65])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a1 == 0 {
		goto aa
	}
	cS = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, k, a0)
	a = m.M
	u = cS
ab:
	if u != 0 {
		goto ac
	}
	p = k
	w = g
	q = 0
	r = 865
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if p == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		h = c
		i = d
		j = r
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		h = c
		i = d
		j = r
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		h = c
		i = d
		j = r
		goto a
	}
	ca = q
	cb = r
ad:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	h = c
	i = d
	j = cb
	goto a
ae:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto y
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aU, cJ)
	a = m.M
	if cK != 0 {
		goto af
	}
	h = c
	i = d
	j = 864
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ah:
	aK = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if x == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		g = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	g = x
	goto l
p:
	switch l2 + -1 {
	case 0:
		ac = 0
		ad = G
		goto z
	case 1:
		aB = G
		goto A
	case 2:
		goto ai
	default:
		goto S
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
q:
	co = m.G1
	cp = Fn4188(m, l3, l1+l2<<2, b+128, b+112, l2, W, co+18367)
	a = m.M
	if cp < 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as != 0 {
		aa = as
		goto aj
	}
	cq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < at {
		goto ak
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	aa = au
aj:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av != 0 {
		ab = av
		goto al
	}
	cs = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aw {
		goto am
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aw + 1
am:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ab = ax
al:
	if l2 != 0 {
		c = aa
		d = ab
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu != 0 {
		c = aa
		d = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 18367
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 98896
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, H+98279, b+80)
	a = m.M
	goto g
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto q
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto r
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto s
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		af = ac
		goto ar
	}
	cy = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto as
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
as:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	af = aF
ar:
	if ad != 0 {
		c = af
		d = ad
		goto d
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto at
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
at:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	c = af
	d = aH
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	ac = K
	ad = aB
	goto z
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	aB = J
	goto A
T:
	aM = t + 6863
	goto U
V:
	aN = 1
	goto W
X:
	aO = t + 98896
	goto Y
y:
	aV = Fn4133(m, ag)
	a = m.M
	if aV != 0 {
		g = aV
		goto l
	}
	h = c
	i = d
	j = 864
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
B:
	b3 = 0
	p = b3
	w = g
	q = b3
	r = 865
	goto m
Z:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aw
	}
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aY, cO)
	a = m.M
	if cP == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aZ = Fn4133(m, ah)
	a = m.M
	if aZ == 0 {
		goto B
	}
	k = aZ
	goto w
aa:
	cT = m.Env.PyObject_GetAttr(m, k, a0)
	a = m.M
	u = cT
	goto ab
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = m.G43
	if cU == cV {
		goto ax
	}
	v = 0
	z = g
	a8 = b + 128 | 4
	a9 = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	e = Fn4128(m, z, a8, a9)
	a = m.M
	if v == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	bg = 864
	if e == 0 {
		h = c
		i = d
		j = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G21
	if bh == cW {
		goto az
	}
	cX = m.G20
	if bh != cX {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi != 2 {
		A = bi
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		bl = bj
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + 1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = cY
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bm <= 1073741823 {
		bs = bm
		bt = O
		am = ak
		goto G
	}
	B = O
	C = ak
H:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		n = B
		o = C
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv == 0 {
		bA = B
		bB = e
		bC = C
		goto I
	}
	n = B
	o = C
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[66])))
	da = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if bI == 0 {
		goto aC
	}
	db = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, s, bH, n)
	a = m.M
	bJ = db
aD:
	if 0 <= bJ {
		goto aE
	}
	bS = 866
aF:
	h = n
	i = o
	j = bS
	goto a
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	v = aj
	z = ai
	a8 = b + 128
	a9 = 4
	goto ay
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		h = c
		i = d
		j = bg
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	b2 = 864
	if b1 == 0 {
		ca = e
		cb = b2
		goto ad
	}
	h = c
	i = d
	j = b2
	goto a
M:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dh = Fn4305(m)
	a = m.M
	if dh != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bW = m.G1
	if l != 0 {
		goto aJ
	}
	bX = 24710
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW + bX
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bW+49421, b+64)
	a = m.M
aI:
	bY = 864
	if l == 0 {
		h = c
		i = d
		j = bY
		goto a
	}
	bZ = 0
	p = bZ
	w = l
	q = bZ
	r = bY
	goto m
O:
	E = bR
	R = n
	S = o
	goto t
aL:
	if 1073741823 < Q {
		goto P
	}
	bQ = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	p = by
	w = l
	q = D
	r = 864
	goto m
I:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	n = bA
	o = bC
	goto e
aA:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	l = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l != 0 {
		goto aM
	}
	bT = 0
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
	B = bt
	C = am
	goto H
aN:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
aO:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= br {
		B = P
		C = al
		goto H
	}
	bs = br
	bt = P
	am = al
	goto G
F:
	if A < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+98363, b+32)
	a = m.M
	goto f
az:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == 2 {
		goto aN
	}
	A = bn
	goto F
aP:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bo = m.G1
	if A != 0 {
		goto aQ
	}
	bp = 24710
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + bp
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+49421, b+48)
	a = m.M
	goto f
aQ:
	bp = 98896
	goto aR
aM:
	D = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		bT = 1
		goto M
	}
	by = 0
	c7 = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c8 = Fn4304(m, c7)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 < by {
		goto aL
	}
	if 1073741823 < Q {
		n = l
		o = D
		goto e
	}
	bz = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		n = l
		o = D
		goto e
	}
	bA = l
	bB = f
	bC = D
	goto I
aC:
	dc = m.Env.PyObject_SetAttr(m, s, bH, n)
	a = m.M
	bJ = dc
	goto aD
aE:
	dd = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[67])))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bL == 0 {
		goto aS
	}
	df = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, s, bK, o)
	a = m.M
	bM = df
aT:
	if 0 <= bM {
		goto aU
	}
	bS = 867
	goto aF
aS:
	dg = m.Env.PyObject_SetAttr(m, s, bK, o)
	a = m.M
	bM = dg
	goto aT
aU:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		bR = bN
		goto O
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	bR = bP
	goto O
aJ:
	bX = 98896
	goto aK
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cn, b, ao, W, X, ap, Y, aq, Z, ar, co, cp, as, cq, at int32
	var cr, au, aa, av, cs, aw, ct, ax, ab, cu, H, cv, cw, cx, I, ay int32
	var az, J, aA, aB, K, aC, ac, ad, ae, aD, cy, aE, cz, aF, af, cA int32
	var aG, cB, aH, c, d, s, aI, aJ, aK, cC, ag, cD, x, aL, t, cE int32
	var aM, aN, aO, cF, cG, cH, L, aP, aQ, N, aR, aS, aT, aU, cI, cJ int32
	var cK, aV, g, aW, cL, ah, cM, y, aX, aY, cN, cO, cP, aZ, k, cQ int32
	var a0, cR, a1, cS, cT, u, a2, a3, cU, cV, ai, aj, a4, a5, a6, a7 int32
	var v, z, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, cW, cX, bi int32
	var bj, O, bk, cY, bl, ak, bm, bn, A, cZ, c0, c1, c2, bo, bp, c3 int32
	var c4, c5, P, bq, al, br, bs, bt, am, B, C, bu, bv, f, bw, bx int32
	var c6, an, l, D, by, c7, c8, Q, bz, bA, bB, bC, n, o, bD, bE int32
	var bF, bG, c9, bH, da, bI, db, dc, bJ, dd, bK, de, bL, df, dg, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, dh, bW, bX, di, dj, dk, bY int32
	var bZ, b0, b1, b2, b3, p, w, q, r, b4, b5, b6, b7, b8, b9, ca int32
	var cb, h, i, j, cc, E, R, S, cd, ce, cf, cg, T, ch, ci, U int32
	var cj, ck, V, cl, cm, F int32
	var dl, dm int64
	_, _, _, _, _, _ = cx, cE, cH, c2, c5, dk
	G = 0
	cn = m.G0
	b = cn - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ao = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	if l3 == G {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 18785
	cE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aM = t + 5792
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 1 {
		goto V
	}
	aN = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if l2 < 1 {
		goto X
	}
	aO = t + 24710
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, t+98279, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	aT = m.G1
	Fn4117(m, aT+18756, 898, aT+1880)
	a = m.M
	F = 0
c:
	m.G0 = b + 144
	return F
t:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		F = E
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		F = E
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		F = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = E
	goto c
a:
	cc = m.G1
	Fn4117(m, cc+18756, j, cc+1880)
	a = m.M
	E = 0
	R = h
	S = i
	goto t
l:
	aW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[62])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ah, cM)
	a = m.M
	if y == 0 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		k = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	k = y
w:
	cQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[68])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a1 == 0 {
		goto aa
	}
	cS = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, k, a0)
	a = m.M
	u = cS
ab:
	if u != 0 {
		goto ac
	}
	p = k
	w = g
	q = 0
	r = 900
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if p == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		h = c
		i = d
		j = r
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		h = c
		i = d
		j = r
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		h = c
		i = d
		j = r
		goto a
	}
	ca = q
	cb = r
ad:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	h = c
	i = d
	j = cb
	goto a
ae:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto y
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aU, cJ)
	a = m.M
	if cK != 0 {
		goto af
	}
	h = c
	i = d
	j = 899
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ah:
	aK = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if x == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		g = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	g = x
	goto l
p:
	switch l2 + -1 {
	case 0:
		ac = 0
		ad = G
		goto z
	case 1:
		aB = G
		goto A
	case 2:
		goto ai
	default:
		goto S
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
q:
	co = m.G1
	cp = Fn4188(m, l3, l1+l2<<2, b+128, b+112, l2, W, co+18785)
	a = m.M
	if cp < 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as != 0 {
		aa = as
		goto aj
	}
	cq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < at {
		goto ak
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	aa = au
aj:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av != 0 {
		ab = av
		goto al
	}
	cs = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aw {
		goto am
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aw + 1
am:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ab = ax
al:
	if l2 != 0 {
		c = aa
		d = ab
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu != 0 {
		c = aa
		d = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 18785
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 98896
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, H+98279, b+80)
	a = m.M
	goto g
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto q
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto r
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto s
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		af = ac
		goto ar
	}
	cy = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto as
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
as:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	af = aF
ar:
	if ad != 0 {
		c = af
		d = ad
		goto d
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto at
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
at:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	c = af
	d = aH
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	ac = K
	ad = aB
	goto z
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	aB = J
	goto A
T:
	aM = t + 6863
	goto U
V:
	aN = 1
	goto W
X:
	aO = t + 98896
	goto Y
y:
	aV = Fn4133(m, ag)
	a = m.M
	if aV != 0 {
		g = aV
		goto l
	}
	h = c
	i = d
	j = 899
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
B:
	b3 = 0
	p = b3
	w = g
	q = b3
	r = 900
	goto m
Z:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aw
	}
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aY, cO)
	a = m.M
	if cP == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aZ = Fn4133(m, ah)
	a = m.M
	if aZ == 0 {
		goto B
	}
	k = aZ
	goto w
aa:
	cT = m.Env.PyObject_GetAttr(m, k, a0)
	a = m.M
	u = cT
	goto ab
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = m.G43
	if cU == cV {
		goto ax
	}
	v = 0
	z = g
	a8 = b + 128 | 4
	a9 = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	e = Fn4128(m, z, a8, a9)
	a = m.M
	if v == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	bg = 899
	if e == 0 {
		h = c
		i = d
		j = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G21
	if bh == cW {
		goto az
	}
	cX = m.G20
	if bh != cX {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi != 2 {
		A = bi
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		bl = bj
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + 1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = cY
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bm <= 1073741823 {
		bs = bm
		bt = O
		am = ak
		goto G
	}
	B = O
	C = ak
H:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		n = B
		o = C
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv == 0 {
		bA = B
		bB = e
		bC = C
		goto I
	}
	n = B
	o = C
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[69])))
	da = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if bI == 0 {
		goto aC
	}
	db = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, s, bH, n)
	a = m.M
	bJ = db
aD:
	if 0 <= bJ {
		goto aE
	}
	bS = 901
aF:
	h = n
	i = o
	j = bS
	goto a
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	v = aj
	z = ai
	a8 = b + 128
	a9 = 4
	goto ay
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		h = c
		i = d
		j = bg
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	b2 = 899
	if b1 == 0 {
		ca = e
		cb = b2
		goto ad
	}
	h = c
	i = d
	j = b2
	goto a
M:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dh = Fn4305(m)
	a = m.M
	if dh != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bW = m.G1
	if l != 0 {
		goto aJ
	}
	bX = 24710
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW + bX
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bW+49421, b+64)
	a = m.M
aI:
	bY = 899
	if l == 0 {
		h = c
		i = d
		j = bY
		goto a
	}
	bZ = 0
	p = bZ
	w = l
	q = bZ
	r = bY
	goto m
O:
	E = bR
	R = n
	S = o
	goto t
aL:
	if 1073741823 < Q {
		goto P
	}
	bQ = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	p = by
	w = l
	q = D
	r = 899
	goto m
I:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	n = bA
	o = bC
	goto e
aA:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	l = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l != 0 {
		goto aM
	}
	bT = 0
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
	B = bt
	C = am
	goto H
aN:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
aO:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= br {
		B = P
		C = al
		goto H
	}
	bs = br
	bt = P
	am = al
	goto G
F:
	if A < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+98363, b+32)
	a = m.M
	goto f
az:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == 2 {
		goto aN
	}
	A = bn
	goto F
aP:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bo = m.G1
	if A != 0 {
		goto aQ
	}
	bp = 24710
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + bp
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+49421, b+48)
	a = m.M
	goto f
aQ:
	bp = 98896
	goto aR
aM:
	D = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		bT = 1
		goto M
	}
	by = 0
	c7 = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c8 = Fn4304(m, c7)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 < by {
		goto aL
	}
	if 1073741823 < Q {
		n = l
		o = D
		goto e
	}
	bz = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		n = l
		o = D
		goto e
	}
	bA = l
	bB = f
	bC = D
	goto I
aC:
	dc = m.Env.PyObject_SetAttr(m, s, bH, n)
	a = m.M
	bJ = dc
	goto aD
aE:
	dd = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[70])))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bL == 0 {
		goto aS
	}
	df = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, s, bK, o)
	a = m.M
	bM = df
aT:
	if 0 <= bM {
		goto aU
	}
	bS = 902
	goto aF
aS:
	dg = m.Env.PyObject_SetAttr(m, s, bK, o)
	a = m.M
	bM = dg
	goto aT
aU:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		bR = bN
		goto O
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	bR = bP
	goto O
aJ:
	bX = 98896
	goto aK
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, ad, bW, w, ae, K, af, L, ag, N, bX, bY, O, ah, P int32
	var ai, x, bZ, b0, b1, Q, b2, b3, aj, R, S, ak, b4, al, am, T int32
	var n, o, b5, b6, b7, b8, an, b9, ao, U, c, ca, ap, cb, cc, f int32
	var cd, ce, cf, cg, aq, ar, as, at, au, av, aw, ch, ax, ci, ay, cj int32
	var ck, g, az, aA, cl, cm, y, aB, V, aC, aD, aE, aF, aG, aH, cn int32
	var W, co, s, aI, aJ, cp, cq, cr, aK, k, cs, aL, ct, aM, cu, cv int32
	var e, z, aN, cw, aO, cx, aP, cy, cz, p, cA, cB, X, Y, aQ, aR int32
	var aS, aT, t, q, aU, aV, aW, A, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var cC, a5, cD, a6, cE, cF, h, a7, a8, cG, cH, B, a9, Z, ba, bb int32
	var bc, bd, be, cI, bf, cJ, bg, cK, cL, i, bh, cM, cN, cO, cP, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, cQ, br, cR, bs, cS, cT, r, bt int32
	var bu, cU, cV, bv, cW, bw, cX, cY, j, bx, by, bz, cZ, c0, C, bA int32
	var aa, bB, bC, bD, bE, bF, bG, bH, bI, D, E, bJ, bK, ab, ac, d int32
	var bL, l, F, bM, bN, G, bO, bP, u, H, c1, c2, c3, I, bQ, bR int32
	var J, bS, bT, bU, v int32
	var c4 int64
	_, _ = b1, c3
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	c4 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto p
	}
	ae = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 41328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24710
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, x+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bU = m.G1
	Fn4709(m, bU+41293, 618, bU+1425)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 41328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, H+98279, b+32)
	a = m.M
	goto c
L:
	u = n + 2
	goto b
M:
	u = n + 3
	goto b
f:
	b9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[73])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if ap == 0 {
		goto N
	}
	cb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	f = cb
O:
	if f != 0 {
		goto P
	}
	d = 619
a:
	bL = m.G1
	Fn4709(m, bL+41293, d, bL+1425)
	a = m.M
	l = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		v = l
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		v = l
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		v = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = l
	goto e
r:
	aj = (2 - l2) & 3
	if aj == 0 {
		T = l2
		goto Q
	}
	R = l2
	S = b + 56 + l2<<2
	ak = aj
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b4 == 0 {
		u = R
		goto b
	}
	al = R + 1
	am = ak + -1
	if am != 0 {
		R = al
		S = S + 4
		ak = am
		goto R
	}
	T = al
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = T
	o = b + 56 + T<<2
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b5 == 0 {
		u = n
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b6 != 0 {
		goto T
	}
	u = n + 1
	goto b
I:
	Q = 0
	b2 = m.G1
	b3 = Fn4877(m, l3, ae, b+64, Q, b+56, l2, w, b2+41328, Q)
	a = m.M
	if b3 < Q {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = 0
	bX = m.G1
	bY = Fn4877(m, l3, ae, b+64, N, b+56, l2, w, bX+41328, N)
	a = m.M
	if bY < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto q
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b7 == 0 {
		goto L
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b8 == 0 {
		goto M
	}
	an = n + 4
	if an != 2 {
		n = an
		o = o + 16
		goto S
	}
	goto f
N:
	cc = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	f = cc
	goto O
P:
	cd = m.G31
	if f == cd {
		goto s
	}
	ce = m.G30
	if f == ce {
		goto s
	}
	cf = m.G5
	if f != cf {
		goto Y
	}
s:
	cg = m.G31
	ar = base.B2i32(f == cg)
Z:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if ar != 0 {
		goto aa
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		l = au
		goto g
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	l = aw
	goto g
k:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	goto a
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		d = E
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		d = E
		goto a
	}
	ab = D
	ac = E
	goto k
Y:
	aq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto Z
	}
	D = f
	E = 619
	goto u
aa:
	ch = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[73])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if ay == 0 {
		goto ab
	}
	cj = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	g = cj
ac:
	az = 621
	if g == 0 {
		d = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	y = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto l
	}
	V = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		aD = V
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC
ae:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if y == 0 {
		d = az
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	aH = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[75])))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[76])))
	co = *(*int32)(unsafe.Add(a, uint32(W)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cn, W, co)
	a = m.M
	if s == 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		k = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	k = s
w:
	cs = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[77])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aM == 0 {
		goto ag
	}
	cu = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, k, aL)
	a = m.M
	e = cu
ah:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto ai
	}
	if 1073741823 < z {
		goto x
	}
	aN = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[78])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aP == 0 {
		goto aj
	}
	cy = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	p = cy
ak:
	if p == 0 {
		goto al
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G43
	if cA == cB {
		goto am
	}
	t = e
	q = 0
	aU = b + 68
	aV = -2147483646
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aW = 0
	A = Fn4697(m, t, aU, aV, aW)
	a = m.M
	if q == aW {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if A != 0 {
		goto ao
	}
	d = 622
	goto a
ab:
	ck = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	g = ck
	goto ac
af:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto A
	}
	cp = m.G11
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aJ, cq)
	a = m.M
	if cr != 0 {
		goto ap
	}
	d = 622
	goto a
A:
	aK = Fn4712(m, W)
	a = m.M
	if aK != 0 {
		k = aK
		goto w
	}
	d = 622
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ag:
	cv = m.Env.PyObject_GetAttr(m, k, aL)
	a = m.M
	e = cv
	goto ah
B:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bo != 0 {
		goto h
	}
	cQ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[79])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bs == 0 {
		goto aq
	}
	cS = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	r = cS
ar:
	if r == 0 {
		d = bh
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cU = m.G5
	if r == cU {
		goto h
	}
	cV = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[79])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bw == 0 {
		goto as
	}
	cX = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	j = cX
at:
	bx = 625
	if j == 0 {
		d = bx
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
au:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	C = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto n
	}
	aa = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		bC = aa
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB
av:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if C == 0 {
		d = bx
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		l = bG
		goto g
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	l = bI
	goto g
al:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl <= 1073741823 {
		goto aw
	}
	d = 622
	goto a
ai:
	if z <= 1073741823 {
		goto ax
	}
	d = 622
	goto a
aj:
	cz = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	p = cz
	goto ak
am:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ + 1
ay:
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
az:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	t = X
	q = Y
	aU = b + 64
	aV = 3
	goto an
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cC = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[81])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a6 == 0 {
		goto aA
	}
	cE = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	h = cE
aB:
	a7 = 623
	if h == 0 {
		d = a7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	B = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto o
	}
	Z = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		bb = Z
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba
aD:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if B == 0 {
		d = a7
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	cI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[73])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bg == 0 {
		goto aE
	}
	cK = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	i = cK
aF:
	bh = 624
	if i == 0 {
		d = bh
		goto a
	}
	cM = m.G31
	if i == cM {
		goto H
	}
	cN = m.G30
	if i == cN {
		goto H
	}
	cO = m.G5
	if i != cO {
		goto aG
	}
H:
	cP = m.G31
	bo = base.B2i32(i == cP)
	goto B
aA:
	cF = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	h = cF
	goto aB
aE:
	cL = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	i = cL
	goto aF
aG:
	bi = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bi {
		bo = bi
		goto B
	}
	D = i
	E = 624
	goto u
ax:
	bj = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = 622
	if bj == 0 {
		ab = k
		ac = bk
		goto k
	}
	d = bk
	goto a
aw:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	bn = 622
	if bm != 0 {
		d = bn
		goto a
	}
	ab = e
	ac = bn
	goto k
aq:
	cT = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	r = cT
	goto ar
as:
	cY = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	j = cY
	goto at
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b0, b, e, i, O, P, aw, Q, ax, R, ay, S, az, T, aA int32
	var U, aB, V, aC, W, aD, X, aE, b1, b2, aF, b3, aG, b4, aH, f int32
	var b5, Y, b6, Z, b7, aa, b8, ab, b9, ac, ca, ad, cb, ae, cc, p int32
	var aI, af, ag, aJ, ah, aK, ai, aL, aj, aM, ak, aN, al, aO, am, aP int32
	var an, aQ, cd, aR, ce, aS, j, cf, aT, aU, cg, ch, ci, d, aV, q int32
	var ao, ap, aq, ar, as, at, au, av, aW, cj, aX, aY, r, ck, cl, aZ int32
	var a0, a1, a2, c, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, cm, k int32
	var cn, co, cp, cq, cr, s, bd, be, l, bf, bg, bh, bi, bj, bk, h int32
	var t, bl, bm, u, bn, bo, v, bp, bq, w, br, bs, x, bt, bu, y int32
	var bv, bw, z, bx, by, A, bz, bA, B, bB, bC, bD, bE, g, C, cs int32
	var ct, cu, D, bF, bG, E, bH, bI, F, bJ, bK, G, bL, bM, H, bN int32
	var bO, I, bP, bQ, J, bR, bS, K, bT, bU, L, bV, bW, bX, bY, bZ int32
	var n int32
	var N, cv, cw, cx, cy, cz int64
	_, _, _, _ = cf, ci, ck, cu
	o = 0
	b0 = m.G0
	b = b0 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == o {
		n = o
		goto c
	}
	i = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	if l3 == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 7406
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	cf = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto O
	}
	aT = j + 5792
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 8 {
		goto Q
	}
	aU = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, j+98279, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if L == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bZ = m.G1
	Fn5456(m, bZ+7302, 198, bZ+939)
	a = m.M
	n = o
c:
	m.G0 = b + 160
	return n
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 7406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, C+98279, b+32)
	a = m.M
	goto f
a:
	aV = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[88])))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	as = *(*int32)(unsafe.Add(a, uint32(b)+124))
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[89])))
	if aW < 1 {
		goto J
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cj != 84 {
		goto J
	}
	aX = m.G1
	aY = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[89]))) = aY
	r = *(*int32)(unsafe.Add(a, uint32(aX+815524+aY<<2)+2524))
	base.MemoryFill(m, r, int32(0), int32(84))
	ck = m.Env.PyObject_Init(m, r, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	c = r
S:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a7 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a8 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a8 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a9 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a9 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ba {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
ac:
	cm = m.G2
	k = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	s = Fn5608(m, cn, cm+3144, co, c, cp, cq, cr)
	a = m.M
	if s == 0 {
		l = c
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		h = s
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be == 0 {
		bj = c
		bk = s
		goto K
	}
	h = s
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if v == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if w == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto u
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto w
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bD {
		n = h
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = h
	goto c
y:
	switch l2 + -8 {
	case 0:
		af = 0
		goto L
	case 1:
		goto ad
	default:
		goto N
	}
z:
	b1 = m.G1
	b2 = Fn5575(m, l3, l1+l2<<2, b+64, e, b+112, l2, O, b1+7406, 1)
	a = m.M
	if b2 < 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aF != 0 {
		f = aF
		goto ae
	}
	b3 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aG {
		goto af
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aG + 1
af:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	f = aH
ae:
	if 7 < uint32(l2) {
		d = f
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b5 != 0 {
		goto ag
	}
	g = l2
	goto b
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	goto z
B:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	goto A
C:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	goto B
D:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto C
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto D
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	goto E
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto F
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto G
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto H
ag:
	Y = l2 + 1
	if Y == 8 {
		d = f
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+112+Y<<2)))
	if b6 == 0 {
		g = Y
		goto b
	}
	Z = l2 + 2
	if Z == 8 {
		d = f
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if b7 == 0 {
		g = Z
		goto b
	}
	aa = l2 + 3
	if aa == 8 {
		d = f
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b+112+aa<<2)))
	if b8 == 0 {
		g = aa
		goto b
	}
	ab = l2 + 4
	if ab == 8 {
		d = f
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if b9 == 0 {
		g = ab
		goto b
	}
	ac = l2 + 5
	if ac == 8 {
		d = f
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if ca == 0 {
		g = ac
		goto b
	}
	ad = l2 + 6
	if ad == 8 {
		d = f
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+112+ad<<2)))
	if cb == 0 {
		g = ad
		goto b
	}
	ae = l2 + 7
	if ae == 8 {
		d = f
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+112+ae<<2)))
	if cc == 0 {
		g = ae
		goto b
	}
	d = f
	goto a
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	if af != 0 {
		d = af
		goto a
	}
	cd = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aR {
		goto ay
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aR + 1
ay:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	d = aS
	goto a
ad:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	af = p
	goto L
O:
	aT = j + 6863
	goto P
Q:
	aU = 8
	goto R
K:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	h = bk
	goto e
o:
	bf = m.G1
	Fn5456(m, bf+7302, 198, bf+939)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		h = 0
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	bi = 0
	if bh != 0 {
		h = bi
		goto e
	}
	bj = l
	bk = bi
	goto K
J:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aZ = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto S
	}
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		l = a0
		goto o
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	l = a2
	goto o
}
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ad, bZ, v, ae, N, af, O, ag, P, b0, b1, Q, ah, R int32
	var ai, w, b2, b3, b4, S, b5, b6, aj, T, U, ak, b7, al, am, V int32
	var l, n, b8, b9, ca, cb, an, r, c, x, cc, ao, cd, ap, ce, cf int32
	var e, aq, cg, ch, y, ar, W, as, at, au, av, aw, ci, ax, cj, ay int32
	var ck, cl, f, az, aA, aB, cm, cn, z, aC, X, aD, aE, aF, aG, aH int32
	var co, aI, cp, aJ, cq, cr, cs, ct, aK, cu, aL, cv, aM, cw, cx, cy int32
	var cz, aN, cA, aO, cB, aP, cC, cD, cE, cF, aQ, o, aR, h, Y, cG int32
	var aS, aT, Z, aU, s, aV, aa, aW, aX, aY, aZ, i, j, ab, cH, a0 int32
	var cI, a1, cJ, cK, g, a2, a3, a4, cL, cM, A, a5, ac, a6, a7, a8 int32
	var a9, ba, cN, bb, cO, bc, cP, cQ, cR, cS, bd, cT, be, cU, bf, cV int32
	var cW, cX, cY, bg, cZ, bh, c0, bi, c1, c2, c3, c4, bj, bk, B, bl int32
	var bm, bn, bo, bp, bq, p, C, D, c5, c6, E, br, bs, bt, bu, bv int32
	var bw, bx, by, k, bz, F, bA, bB, bC, bD, bE, bF, G, bG, bH, H int32
	var bI, bJ, I, bK, bL, bM, bN, d, bO, q, bP, bQ, bR, bS, t, J int32
	var c7, c8, c9, K, bT, bU, L, bV, bW, bX, u int32
	var da int64
	_, _, _ = b4, c6, c9
	bY = m.G0
	b = bY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	da = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = da
	if l3 == 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto w
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto x
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, w+98279, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bX = m.G1
	Fn5456(m, bX+6006, 837, bX+939)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24710
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+98279, b+32)
	a = m.M
	goto c
L:
	t = l + 2
	goto b
M:
	t = l + 3
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	cc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[97])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if ap == x {
		goto N
	}
	ce = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = ce
O:
	if e == 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = m.Env.PyObject_VectorcallMethod(m, ch, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto j
	}
	W = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		at = W
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	at = as
Q:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if y == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ci = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[99])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ay == 0 {
		goto R
	}
	ck = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	f = ck
S:
	az = 841
	if f == 0 {
		d = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	z = m.Env.PyObject_VectorcallMethod(m, cn, b+56, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto k
	}
	X = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		aE = X
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD
U:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if z == 0 {
		d = az
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	co = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[99])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aJ == 0 {
		goto V
	}
	cq = m.G5
	cr = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, cq)
	a = m.M
	aK = cr
W:
	if 0 <= aK {
		goto X
	}
	d = 842
a:
	bO = m.G1
	Fn5456(m, bO+6006, d, bO+939)
	a = m.M
	q = 0
B:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if r == 0 {
		u = q
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		u = q
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		u = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = q
	goto e
D:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b7 == 0 {
		t = T
		goto b
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto Z
	}
	V = al
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = V
	n = b + 72 + V<<2
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b8 == 0 {
		t = l
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b9 != 0 {
		goto ab
	}
	t = l + 1
	goto b
I:
	S = 0
	b5 = m.G1
	b6 = Fn5575(m, l3, ae, b+56, S, b+72, l2, v, b5+6115, S)
	a = m.M
	if b6 < S {
		goto c
	}
	goto D
w:
	if l2 != 2 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto f
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	b0 = m.G1
	b1 = Fn5575(m, l3, ae, b+56, P, b+72, l2, v, b0+6115, P)
	a = m.M
	if b1 < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto x
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ca == 0 {
		goto L
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cb == 0 {
		goto M
	}
	an = l + 4
	if an != 2 {
		l = an
		n = n + 16
		goto aa
	}
	goto f
N:
	cf = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = cf
	goto O
E:
	Fn5593(m, o, b+92, b+88, b+84)
	a = m.M
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[99])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto ag
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	g = cJ
ah:
	a2 = 841
	if g == 0 {
		k = a2
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + 1
ai:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cM, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto l
	}
	ac = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		a7 = ac
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6
aj:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if A == 0 {
		k = a2
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cN = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[99])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bc == 0 {
		goto ak
	}
	cP = m.G5
	cQ = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, cP)
	a = m.M
	bd = cQ
al:
	if 0 <= bd {
		goto am
	}
	k = 842
g:
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ab
	if F == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		d = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		d = k
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		d = k
		goto a
	}
	bM = I
	bN = k
an:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	d = bN
	goto a
h:
	aZ = 0
	i = aZ
	j = aZ
	ab = Y
	goto E
ao:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		q = aW
		goto B
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	q = aY
	goto B
y:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	if h == Y {
		goto ap
	}
	cG = m.G5
	if h != cG {
		goto aq
	}
ap:
	if h == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto h
R:
	cl = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	f = cl
	goto S
V:
	cs = m.G5
	ct = m.Env.PyObject_SetAttr(m, c, aI, cs)
	a = m.M
	aK = ct
	goto W
X:
	cu = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[97])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if aM == 0 {
		goto ar
	}
	cw = m.G5
	cx = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, cw)
	a = m.M
	aN = cx
as:
	if 0 <= aN {
		goto at
	}
	d = 843
	goto a
ar:
	cy = m.G5
	cz = m.Env.PyObject_SetAttr(m, c, aL, cy)
	a = m.M
	aN = cz
	goto as
at:
	cA = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[101])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aP == 0 {
		goto au
	}
	cC = m.G5
	cD = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, cC)
	a = m.M
	aQ = cD
av:
	if 0 <= aQ {
		goto ao
	}
	d = 844
	goto a
au:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, c, aO, cE)
	a = m.M
	aQ = cF
	goto av
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
aw:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != 0 {
		goto ax
	}
	aa = 0
G:
	i = aa
	j = Z
	ab = h
	goto E
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		aa = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
	aa = s
	goto G
ag:
	cK = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	g = cK
	goto ah
ak:
	cR = m.G5
	cS = m.Env.PyObject_SetAttr(m, c, bb, cR)
	a = m.M
	bd = cS
	goto al
am:
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[97])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if bf == 0 {
		goto ay
	}
	cV = m.G5
	cW = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, cV)
	a = m.M
	bg = cW
az:
	if 0 <= bg {
		goto aA
	}
	k = 843
	goto g
ay:
	cX = m.G5
	cY = m.Env.PyObject_SetAttr(m, c, be, cX)
	a = m.M
	bg = cY
	goto az
aA:
	cZ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[101])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bi == 0 {
		goto aB
	}
	c1 = m.G5
	c2 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, c1)
	a = m.M
	bj = c2
aC:
	if 0 <= bj {
		goto aD
	}
	k = 844
	goto g
aB:
	c3 = m.G5
	c4 = m.Env.PyObject_SetAttr(m, c, bh, c3)
	a = m.M
	bj = c4
	goto aC
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	if B == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if c5 == p {
		goto H
	}
	c6 = m.Env.PyException_SetTraceback(m, D, p)
	a = m.M
H:
	E = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = D
	if E == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	bv = 839
	if p == 0 {
		d = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		d = bv
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	by = 839
	if bx != 0 {
		d = by
		goto a
	}
	bM = p
	bN = by
	goto an
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, aq, cf, ar, Y, Z, as, cg, ch, o, ci, K, at, L, au int32
	var N, av, aa, aw, cj, ab, ax, ay, ac, x, O, az, p, ck, aA, aB int32
	var cl, cm, cn, aC, aD, P, aE, aF, aG, y, Q, ad, aH, aI, co, ae int32
	var cp, z, aJ, aK, cq, cr, cs, aL, h, ct, cu, af, ag, aM, aN, aO int32
	var aP, q, A, aQ, aR, f, aS, aT, aU, aV, aW, cv, cw, aX, cx, R int32
	var aY, aZ, ah, cy, cz, cA, cB, a0, a1, a2, a3, cC, cD, cE, S, a4 int32
	var d, cF, a5, l, cG, cH, a6, a7, c, a8, cI, ai, cJ, B, a9, ba int32
	var bb, cK, bc, cL, cM, cN, bd, cO, cP, cQ, be, g, cR, bf, cS, bg int32
	var cT, cU, i, T, bh, cV, cW, aj, ak, bi, bj, bk, bl, C, r, bm int32
	var bn, cX, cY, n, bo, bp, bq, br, U, bs, cZ, al, c0, D, bt, bu int32
	var c1, c2, c3, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, j, c4 int32
	var c5, am, an, bG, bH, bI, bJ, E, bK, s, bL, e, bM, bN, bO, bP int32
	var bQ, c6, c7, V, bR, bS, bT, bU, bV, bW, ao, ap, bX, t, u, v int32
	var w, bY, bZ, b0, b1, F, G, H, I, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, k, W, ca, cb, X, cc, cd, J int32
	var c8 int64
	_, _, _, _ = cn, cB, cE, cN
	ce = m.G0
	b = ce - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	c8 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y <= -1 {
		goto c
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59554
	ck = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	if -1 < l2 {
		goto S
	}
	aA = p + 6863
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if -1 < l2 {
		goto U
	}
	aB = p + 24710
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, p+98279, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	aG = m.G1
	Fn6668(m, aG+59522, 65, aG+1487)
	a = m.M
	J = 0
e:
	m.G0 = b + 96
	return J
t:
	aI = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
	ae = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[106])))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, co, ae, cp)
	a = m.M
	if z == 0 {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		h = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	h = z
u:
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cu = m.G43
	if ct == cu {
		goto X
	}
	q = 0
	A = h
	aQ = b + 84
	aR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	f = Fn6663(m, A, aQ, aR)
	a = m.M
	if q == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if f == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = m.G21
	if aW == cv {
		goto Z
	}
	cw = m.G20
	if aW != cw {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX != 1 {
		ah = aX
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(cx)))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		c = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
	c = R
a:
	a8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[105])))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[107])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ai, cJ)
	a = m.M
	if B == 0 {
		goto ab
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		g = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a9 + 1
	g = B
x:
	cR = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[108])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bg == 0 {
		goto ac
	}
	cT = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	i = cT
ad:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto ae
	}
	if 1073741823 < T {
		goto y
	}
	bh = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G43
	if cV == cW {
		goto af
	}
	C = i
	r = 0
	bm = b + 80 | 4
	bn = -2147483645
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	n = Fn6663(m, C, bm, bn)
	a = m.M
	if r == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	U = 0
	if n == U {
		bW = U
		goto A
	}
	bs = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[105])))
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, al, c0)
	a = m.M
	if D == 0 {
		goto ah
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		j = D
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	j = D
B:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G43
	if c4 == c5 {
		goto ai
	}
	E = j
	bK = b + 84
	s = 0
	bL = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	e = Fn6663(m, E, bK, bL)
	a = m.M
	if s == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if e != 0 {
		goto ak
	}
	t = 77
	u = 0
	v = n
	w = c
d:
	bY = m.G1
	Fn6668(m, bY+59522, t, bY+1487)
	a = m.M
	bZ = u
	b0 = v
	b1 = w
al:
	F = 0
	G = bZ
	H = b0
	I = b1
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto D
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if I == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if G == 0 {
		k = F
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		k = F
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b9
	if b9 != 0 {
		k = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = F
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		J = k
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		J = k
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		J = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = k
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = y
	aH = Q
	goto t
an:
	if o == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
r:
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
		goto R
	}
s:
	cg = m.G1
	ch = Fn6714(m, l3, l1+l2<<2, b+80, b+72, l2, Y, cg+59554)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ch < 0 {
		goto an
	}
	if o != 0 {
		L = o
		goto aq
	}
	ci = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[104])))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = K
aq:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au != 0 {
		ad = au
		aH = L
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		y = N
		Q = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
	y = N
	Q = L
	goto g
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	O = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		y = O
		Q = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	y = O
	Q = x
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	x = ac
	goto p
ao:
	cj = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[104])))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		x = ab
		goto p
	}
	ay = ax
	ac = ab
	goto E
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aw < 1073741824 {
		ay = aw
		ac = aa
		goto E
	}
	x = aa
	goto p
S:
	aA = p + 5792
	goto T
U:
	aB = p + 98896
	goto V
q:
	bX = 0
	t = ao
	u = ap
	v = bX
	w = bX
	goto d
A:
	t = 76
	u = bW
	v = 0
	w = c
	goto d
F:
	bW = 0
	goto A
j:
	bF = m.G1
	Fn6668(m, bF+59522, 74, bF+1487)
	a = m.M
	k = 0
	goto f
W:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto at
	}
	cq = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aK, cr)
	a = m.M
	if cs == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aL = Fn6670(m, ae)
	a = m.M
	if aL == 0 {
		goto j
	}
	h = aL
	goto u
X:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
au:
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + 1
av:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto G
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	q = ag
	A = af
	aQ = b + 80
	aR = 2
	goto Y
H:
	bE = 0
	bZ = bE
	b0 = bE
	b1 = bD
	goto al
ae:
	if 1073741823 < T {
		goto I
	}
	bB = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	bC = m.G1
	Fn6668(m, bC+59522, 76, bC+1487)
	a = m.M
	bD = c
	goto H
b:
	bA = m.G1
	Fn6668(m, bA+59522, 75, bA+1487)
	a = m.M
	bD = 0
	goto H
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
ab:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ax
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bd, cP)
	a = m.M
	if cQ == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	be = Fn6670(m, ai)
	a = m.M
	if be == 0 {
		goto F
	}
	g = be
	goto x
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	cK = Fn6722(m)
	a = m.M
	if cK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc + 24710
	cL = m.G25
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bc+49421, b+64)
	a = m.M
	goto b
aa:
	d = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if d == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	l = m.T0[a5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l == 0 {
		goto ay
	}
	cG = m.T0[a5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cH = Fn6721(m, cG, 1)
	a = m.M
	if cH < 0 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		c = l
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
az:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a4 {
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a4 + 1
	c = S
	goto a
w:
	if ah < 2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	cy = m.G1
	cz = m.G25
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+98363, b+32)
	a = m.M
	ao = 75
	ap = 0
	goto q
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aZ == 1 {
		goto az
	}
	ah = aZ
	goto w
aA:
	a0 = 0
	a1 = 75
	if ah < a0 {
		ao = a1
		ap = a0
		goto q
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3 + 24710
	cC = m.G25
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, a3+49421, b+48)
	a = m.M
	ao = a1
	ap = a2
	goto q
ac:
	cU = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	i = cU
	goto ad
af:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj + 1
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	C = aj
	r = ak
	bm = b + 80
	bn = 4
	goto ag
ah:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto M
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bu, c2)
	a = m.M
	if c3 != 0 {
		goto aD
	}
	t = 77
	u = U
	v = n
	w = c
	goto d
M:
	bv = Fn6670(m, al)
	a = m.M
	if bv != 0 {
		j = bv
		goto B
	}
	t = 77
	u = U
	v = n
	w = c
	goto d
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ai:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bG + 1
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 1
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	E = am
	bK = b + 80
	s = an
	bL = 2
	goto aj
ak:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	V = m.Env.PyObject_VectorcallMethod(m, c7, b+80, int32(-2147483645), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if V == 0 {
		t = 78
		u = e
		v = n
		w = c
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
aH:
	F = e
	G = e
	H = n
	I = c
	goto am
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	db = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = T + 22096
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = T + 98896
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, T+98279, d+32)
	a = m.M
c:
	bO = m.G1
	Fn7465(m, bO+22092, 171, bO+1473)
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
	Fn7465(m, bB+22092, i, bB+1473)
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
	bS = Fn7598(m, l3, l1+l2<<2, d+96, W, d+92, l2, U, bR+22096, W)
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
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = K + 22096
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+98279, d+64)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[113])))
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
	Fn7465(m, bx+22092, 173, bx+1473)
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[114])))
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
	bZ = m.G36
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
	cl = m.G31
	if l == cl {
		goto y
	}
	cm = m.G30
	if l == cm {
		goto y
	}
	cn = m.G5
	if l != cn {
		goto ah
	}
y:
	co = m.G31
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
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[115])))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[116])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[117])))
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
	cz = m.G43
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
	q = Fn7449(m, C, aV, aU, aW)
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
	b8 = m.G41
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	if b8 != aC {
		p = aC
		goto b
	}
	b9 = m.G41
	aD = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aD {
		goto g
	}
	ca = m.G41
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = aE
	if aE != 0 {
		goto g
	}
	cb = m.G41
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
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, cg+98679, d)
	a = m.M
	f = c
	g = b
	h = e
	i = 176
	goto a
F:
	b5 = m.G36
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
	cr = m.G11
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
	aM = Fn7466(m, Z)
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
	cD = m.G36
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
	c0 = m.G31
	if o == c0 {
		goto L
	}
	c1 = m.G30
	if o == c1 {
		goto L
	}
	c2 = m.G5
	if o != c2 {
		goto aA
	}
L:
	c3 = m.G31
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
	cM = m.G41
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	if cM != bl {
		v = bl
		goto d
	}
	cN = m.G41
	bm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bm {
		goto h
	}
	cO = m.G41
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = bn
	if bn != 0 {
		goto h
	}
	cP = m.G41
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
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, cU+98679, d+16)
	a = m.M
	f = c
	g = b
	h = e
	i = 178
	goto a
P:
	cJ = m.G36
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
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 81865
	cz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	aZ = d + 5792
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
	a1 = d + 24710
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, d+98279, b)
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
	Fn7465(m, bg+80029, 443, bg+1473)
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
	Fn7465(m, bB+80029, e, bB+1473)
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
	aT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[124])))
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
	bV = Fn7598(m, l3, l1+l2<<2, b+64, N, b+112, l2, E, bU+81865, N)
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
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[123])))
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
	P = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[123])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[123])))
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
	R = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[123])))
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
	b8 = m.G30
	as = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < as {
		goto af
	}
	b9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b9))) = as + 1
af:
	at = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	S = at
ae:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au != 0 {
		T = au
		goto ag
	}
	ca = m.G30
	av = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < av {
		goto ah
	}
	cb = m.G30
	*(*int32)(unsafe.Add(a, uint32(cb))) = av + 1
ah:
	aw = m.G30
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, k+98279, b+32)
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
	aa = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[123])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[123])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[123])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[123])))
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
	cs = m.G30
	aO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aO {
		goto aB
	}
	ct = m.G30
	*(*int32)(unsafe.Add(a, uint32(ct))) = aO + 1
aB:
	aP = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	ae = aP
aA:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ != 0 {
		h = ae
		i = aQ
		goto d
	}
	cu = m.G30
	aR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aR {
		goto aC
	}
	cv = m.G30
	*(*int32)(unsafe.Add(a, uint32(cv))) = aR + 1
aC:
	aS = m.G30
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
	aZ = d + 6863
	goto M
N:
	a0 = 1
	goto O
P:
	a1 = d + 98896
	goto Q
R:
	cE = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[125])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[126])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[127])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[128])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[129])))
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
func Fn8127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aJ, b, aK, x, y, F, z, aL, aM, g, t, aN, aO, aP, u int32
	var G, f, aQ, d, H, aR, I, aS, J, aT, v, aU, aV, aW, K, L int32
	var aX, e, N, O, aY, P, aZ, Q, a0, a1, h, R, S, i, a2, a3 int32
	var a4, T, U, V, w, A, a5, a6, a7, W, X, a8, a9, c, Y, Z int32
	var aa, ab, ac, B, ba, bb, p, ad, C, ae, af, ag, bc, bd, j, ah int32
	var ai, aj, ak, al, am, an, ao, be, ap, aq, bf, bg, bh, bi, ar, as int32
	var at, au, av, l, n, o, aw, ax, ay, az, aA, aB, aC, aD, k, aE int32
	var D, aF, q, r, aG, aH, aI, s int32
	var bj int64
	_, _, _ = aP, aW, bi
	E = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aK = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	if l3 == E {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 98896
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+98279, b+16)
	a = m.M
a:
	aI = m.G1
	Fn7966(m, aI+84194, 145, aI+1698)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
i:
	N = 146
	O = 0
	if e != 0 {
		goto u
	}
	l = O
	n = 0
	o = N
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if n == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	if l == 0 {
		k = o
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		k = o
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		k = o
		goto b
	}
	aC = l
	aD = o
v:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	k = aD
b:
	aE = m.G1
	Fn7966(m, aE+84194, k, aE+1698)
	a = m.M
	D = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == D {
		s = D
		goto c
	}
	q = aF
	r = D
l:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		s = r
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
w:
	aX = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	e = aX
	goto i
x:
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aQ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
y:
	aR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[132])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if J == 0 {
		goto w
	}
	aT = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	e = aT
	goto i
g:
	if l2 != 1 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	f = u
	goto e
h:
	z = 0
	aL = m.G1
	aM = Fn8112(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aL+85637, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM < z {
		goto x
	}
	if l2 != 0 {
		f = g
		goto e
	}
	if g != 0 {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+98279, b+48)
	a = m.M
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto h
u:
	aY = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[133])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Q == 0 {
		goto B
	}
	a0 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	h = a0
C:
	if h == 0 {
		l = O
		n = e
		o = N
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto D
	}
	a2 = m.G1
	a3 = m.G6
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+46286)
	a = m.M
	ab = 147
E:
	au = 0
	av = ab
F:
	l = h
	n = au
	o = av
	goto j
B:
	a1 = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	h = a1
	goto C
G:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, bb, b+80, int32(-2147483647), B)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto f
	}
	C = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		af = C
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto f
	}
	af = ae
I:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if p == 0 {
		au = B
		av = aa
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, bd, b+80, int32(-2147483645), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	an = 146
	if j == 0 {
		k = an
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = m.G17
	if ao != be {
		goto J
	}
	q = f
	r = j
	goto l
D:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	U = b + 84
	V = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135])))
	if A != a5 {
		goto L
	}
	W = 24
M:
	X = *(*int32)(unsafe.Add(a, uint32(w+W)))
	if X == 0 {
		goto q
	}
	a8 = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, U, -2147483646, 0)
	a = m.M
	c = a8
N:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aa = 147
	if c != 0 {
		goto G
	}
	ab = aa
	goto E
q:
	a9 = m.Env.PyObject_VectorcallDict(m, w, U, int32(-2147483646), int32(0))
	a = m.M
	c = a9
	goto N
L:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if a6&8 == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	W = a7
	goto M
J:
	ap = m.G5
	if j == ap {
		q = f
		r = ap
		goto l
	}
	aq = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, aq+24481, b)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		k = an
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	at = 146
	if as != 0 {
		k = at
		goto b
	}
	aC = j
	aD = at
	goto v
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b2
	do = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 81865
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 24710
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+98279, c)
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
	Fn8378(m, b0+79602, 225, b0+1789)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J + 81865
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J + 24710
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, J+98279, c+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[140])))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[141])))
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
	Fn8378(m, bQ+79602, d, bQ+1789)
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
	b9 = Fn8419(m, l3, Y, c+56, c+72, l2, E, b8+81865)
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
	b4 = Fn8419(m, l3, Y, c+56, c+72, l2, E, b3+81865)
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
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[142])))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[143])))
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[146])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[147])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[145])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[147])))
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
	l = Fn8436(m, i, k, aI)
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
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[148])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[141])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[145])))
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
	o = Fn8436(m, j, n, 0)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[147])))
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
	q = Fn8436(m, o, p, a3)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[149])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[149])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[150])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[151])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	if bk == 0 {
		goto aE
	}
	V = 242
	c3 = m.G1
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+15237)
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
	c7 = m.G12
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+46857)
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
	bq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[152])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[153])))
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
	by = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[154])))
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
func Fn8948(m *base.Module, l0 int32) int32 {
	a := m.M
	var bF, d, bG, aa, bH, bI, bJ, ab, ac, E, J, ad, ae, af, ag, ah int32
	var ai, K, bK, bL, bM, bN, L, aj, N, ak, bO, al, O, bP, am, bQ int32
	var an, ao, ap, aq, P, ar, as, Q, F, R, S, at, bR, au, av, G int32
	var bS, H, bT, aw, ax, ay, az, l, aA, i, k, bU, aB, bV, aC, bW int32
	var aD, bX, aE, bY, aF, bZ, aG, T, b0, b1, b2, aH, b3, aI, y, aJ int32
	var aK, aL, aM, b4, b5, aN, b6, b7, b8, b9, U, ca, cb, cc, cd, V int32
	var ce, cf, aO, cg, ch, j, W, ci, cj, g, ck, aP, u, X, aQ, cl int32
	var cm, cn, aR, aS, aT, co, cp, n, aU, cq, cr, v, aV, cs, ct, cu int32
	var aW, aX, aY, aZ, a0, cv, cw, o, a1, cx, cy, w, a2, cz, cA, cB int32
	var a3, a4, a5, a6, z, cC, cD, cE, cF, p, cG, a7, a8, cH, cI, cJ int32
	var a9, ba, A, cK, cL, cM, cN, q, cO, bb, bc, cP, cQ, cR, bd, be int32
	var B, cS, cT, cU, cV, r, cW, bf, bg, cX, cY, cZ, bh, bi, C, c0 int32
	var c1, c2, c3, s, c4, bj, bk, c5, c6, c7, bl, bm, D, c8, c9, da int32
	var db, t, dc, bn, bo, dd, de, df, bp, bq, x, br, bs, dg, dh, di int32
	var bt, bu, h, e, f, bv, bw, bx, by, bz, b, c, dj, bA, dk, dl int32
	var Y, bB, I, dm, bC, bD, dn, do, dp, dq, dr, ds, bE, Z int32
	var dt, du int64
	_, _, _, _, _, _ = bO, cG, cO, cW, c4, dc
	bF = m.G0
	d = bF - 256
	m.G0 = d
	bG = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
	if aa == 0 {
		goto s
	}
	if aa != l0 {
		goto t
	}
	Z = 0
e:
	m.G0 = d + 256
	return Z
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + 1
u:
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[155]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[156]))) = E
	J = 0
	if E != 0 {
		goto v
	}
	b = J
	c = 1
a:
	dj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[155])))
	if bA == 0 {
		goto w
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[156])))
	if b^1|base.B2i32(dl == 0) != 0 {
		I = bA
		goto x
	}
	Y = m.G1
	Fn8957(m, Y+19864, c, Y+1199)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[155])))
	if bB == 0 {
		goto c
	}
	I = bB
x:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[155]))) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[155])))
	if ds != 0 {
		goto y
	}
	bE = -1
z:
	Z = bE
	goto e
t:
	bH = m.G1
	bI = m.G6
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+94542)
	a = m.M
	Z = -1
	goto e
v:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
A:
	ae = m.G1
	af = m.Env.PyImport_AddModuleRef(m, ae+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[157]))) = af
	if af == 0 {
		b = J
		c = 1
		goto a
	}
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158]))) = ah
	if ah == 0 {
		b = J
		c = 1
		goto a
	}
	ai = 0
	K = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	bM = m.Env.PyObject_SetAttrString(m, bK, K+83040, bL)
	a = m.M
	if !(ai <= bM) {
		b = ai
		c = 1
		goto a
	}
	bN = m.G7
	L = *(*int32)(unsafe.Add(a, uint32(bN)))
	if L&-65536 == 51314688 {
		goto B
	}
	aj = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(L) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(L)>>(uint(aj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N + 19869
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N + 50801
	ak = d + 48
	bO = m.Env.PyOS_snprintf(m, ak, int32(200), N+74492, d+aj)
	a = m.M
	al = 1
	O = 0
	bP = m.Env.PyErr_WarnEx(m, O, ak, al)
	a = m.M
	if bP < O {
		b = O
		c = al
		goto a
	}
B:
	am = 0
	bQ = m.G1
	an = m.Env.PyTuple_New(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[159]))) = an
	if an == 0 {
		b = am
		c = 1
		goto a
	}
	ao = 0
	ap = m.G1
	aq = m.Env.PyBytes_FromStringAndSize(m, ap+98896, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[160]))) = aq
	if aq == 0 {
		b = ao
		c = 1
		goto a
	}
	P = 0
	ar = m.G1
	as = m.Env.PyUnicode_FromStringAndSize(m, ar+98896, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[161]))) = as
	if as == P {
		b = P
		c = 1
		goto a
	}
	Q = 0
	F = Q
	R = Q
	S = Q
C:
	at = m.G1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(at+556880+F))))
	au = bR & 31
	av = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, at+557072+S, au, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	if G == av {
		H = G
		goto f
	}
	if uint32(R) < 7 {
		H = G
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	H = bS
f:
	if H != 0 {
		goto D
	}
	b = 0
	c = 1
	goto a
E:
	ay = 1
	az = m.G1
	l = az + 557072 + aw
	aA = m.Env.PyBytes_FromStringAndSize(m, l, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[162]))) = aA
	i = 0
	if aA == i {
		b = i
		c = ay
		goto a
	}
	k = 1
	bU = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, l+k, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[163]))) = aB
	if aB == 0 {
		b = i
		c = k
		goto a
	}
	bV = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, l+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[164]))) = aC
	if aC == 0 {
		b = i
		c = k
		goto a
	}
	bW = m.G1
	aD = m.Env.PyBytes_FromStringAndSize(m, l+6, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[165]))) = aD
	if aD == 0 {
		b = i
		c = k
		goto a
	}
	bX = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, l+34, int32(74))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[166]))) = aE
	if aE == 0 {
		b = i
		c = k
		goto a
	}
	bY = m.G1
	aF = m.Env.PyBytes_FromStringAndSize(m, l+108, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[167]))) = aF
	if aF == 0 {
		b = i
		c = k
		goto a
	}
	bZ = m.G1
	aG = m.Env.PyBytes_FromStringAndSize(m, l+159, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[168]))) = aG
	if aG == 0 {
		b = i
		c = k
		goto a
	}
	T = 116
F:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+846324+T)))
	b2 = m.Env.PyObject_Hash(m, b1)
	a = m.M
	if b2 == -1 {
		b = i
		c = k
		goto a
	}
	aH = T + 4
	if aH != 328 {
		T = aH
		goto F
	}
	b3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	aI = 1
	y = m.Env.PyTuple_Pack(m, aI, d)
	a = m.M
	if y == 0 {
		goto G
	}
	aJ = m.G1
	aK = Fn8949(m, 0, aJ+752720, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[169]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		aN = aK
		goto H
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[169])))
	aN = b5
H:
	if aN != 0 {
		goto g
	}
G:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto g
	}
	b = 1
	c = aI
	goto a
D:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT+846324+F+116))) = H
	aw = S + au
	ax = R + 1
	if ax != 46 {
		F = F + 4
		R = ax
		S = aw
		goto C
	}
	goto E
g:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto d
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[170])))
	if b9 == 0 {
		goto J
	}
	U = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[172])))
	cd = m.Env.PyObject_SetAttr(m, ca, cb, cc)
	a = m.M
	if cd < 0 {
		goto d
	}
J:
	V = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if V == 0 {
		goto d
	}
	ce = m.G1
	cf = m.Env.PyDict_GetItemString(m, V, ce+19869)
	a = m.M
	if cf != 0 {
		goto K
	}
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[155])))
	ch = m.Env.PyDict_SetItemString(m, V, aO+19869, cg)
	a = m.M
	if ch < 0 {
		goto d
	}
K:
	j = m.G1
	W = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174]))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176]))) = j + 846620
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177]))) = j + 846592
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178]))) = j + 846580
	ci = Fn8950(m)
	a = m.M
	if ci < 0 {
		goto d
	}
	cj = Fn8951(m)
	a = m.M
	if cj < 0 {
		goto d
	}
	g = 1
	ck = Fn8952(m)
	a = m.M
	if 0 <= ck {
		goto L
	}
	b = g
	c = 1
	goto a
d:
	bz = 1
	b = bz
	c = bz
	goto a
L:
	aP = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = du
	u = Fn8953(m, d+48, 4)
	a = m.M
	if u == 0 {
		b = g
		c = 7
		goto a
	}
	X = 0
	aQ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[156])))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[181])))
	cn = m.Env.PyDict_SetItem(m, cl, cm, u)
	a = m.M
	if X <= cn {
		goto M
	}
	h = u
	e = 7
	f = X
b:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if f == 0 {
		b = g
		c = e
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		b = g
		c = e
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		b = g
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = g
	c = e
	goto a
M:
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[183])))
	n = Fn8954(m, cp, d+48)
	a = m.M
	if n == 0 {
		b = g
		c = 15
		goto a
	}
	aU = 15
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[182])))
	v = Fn8955(m, n, cr)
	a = m.M
	if v == 0 {
		h = n
		e = aU
		f = X
		goto b
	}
	aV = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[156])))
	ct = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[184])))
	cu = m.Env.PyDict_SetItem(m, cs, ct, v)
	a = m.M
	if !(0 <= cu) {
		h = n
		e = aU
		f = v
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a0 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[186])))
	o = Fn8954(m, cw, d+48)
	a = m.M
	if o == 0 {
		b = g
		c = 16
		goto a
	}
	a1 = 16
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[185])))
	w = Fn8955(m, o, cy)
	a = m.M
	if w == 0 {
		h = o
		e = a1
		f = 0
		goto b
	}
	a2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[156])))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[187])))
	cB = m.Env.PyDict_SetItem(m, cz, cA, w)
	a = m.M
	if cB < 0 {
		h = o
		e = a1
		f = w
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	z = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	cF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	p = Fn8956(m, z+752640, cC, cD, cE, cF)
	a = m.M
	if p == 0 {
		b = g
		c = 19
		goto a
	}
	cG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	a7 = 0
	a8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[156])))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[188])))
	cJ = m.Env.PyDict_SetItem(m, cH, cI, p)
	a = m.M
	if !(a7 <= cJ) {
		h = p
		e = 19
		f = a7
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	A = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[189])))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
	q = Fn8956(m, A+752656, cK, cL, cM, cN)
	a = m.M
	if q == 0 {
		b = g
		c = 25
		goto a
	}
	cO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bb = 0
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[156])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[191])))
	cR = m.Env.PyDict_SetItem(m, cP, cQ, q)
	a = m.M
	if !(bb <= cR) {
		h = q
		e = 25
		f = bb
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	B = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[189])))
	cU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	cV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	r = Fn8956(m, B+752672, cS, cT, cU, cV)
	a = m.M
	if r == 0 {
		b = g
		c = 36
		goto a
	}
	cW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	bf = 0
	bg = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	cY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[193])))
	cZ = m.Env.PyDict_SetItem(m, cX, cY, r)
	a = m.M
	if !(bf <= cZ) {
		h = r
		e = 36
		f = bf
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	C = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[189])))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	s = Fn8956(m, C+752688, c0, c1, c2, c3)
	a = m.M
	if s == 0 {
		b = g
		c = 47
		goto a
	}
	c4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bj = 0
	bk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[156])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[179])))
	c7 = m.Env.PyDict_SetItem(m, c5, c6, s)
	a = m.M
	if !(bj <= c7) {
		h = s
		e = 47
		f = bj
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	D = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	da = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	db = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196])))
	t = Fn8956(m, D+752704, c8, c9, da, db)
	a = m.M
	if t == 0 {
		b = g
		c = 64
		goto a
	}
	dc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	bn = 0
	bo = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
	de = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[180])))
	df = m.Env.PyDict_SetItem(m, dd, de, t)
	a = m.M
	if !(bn <= df) {
		h = t
		e = 64
		f = bn
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		goto d
	}
	br = 0
	bs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[156])))
	dh = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[197])))
	di = m.Env.PyDict_SetItem(m, dg, dh, x)
	a = m.M
	if !(br <= di) {
		h = x
		e = 1
		f = br
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
w:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn != 0 {
		goto c
	}
	do = m.G1
	dp = m.G3
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+19864)
	a = m.M
	goto c
y:
	bE = 0
	goto z
}
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cd, b, at, X, Y, au, Z, av, aa, aw, ab, ce, cf, ax, cg int32
	var ay, ch, az, ac, aA, ci, aB, cj, aC, ad, ck, H, cl, cm, cn, I int32
	var aD, aE, J, aF, aG, K, aH, ae, af, ag, aI, co, aJ, cp, aK, ah int32
	var cq, aL, cr, aM, d, L, N, aN, aO, cs, ct, i, cu, cv, c, r int32
	var aP, aQ, cw, cx, aR, cy, aS, cz, o, cA, aT, aU, aV, cB, cC, cD int32
	var O, aW, aX, P, aY, aZ, a0, cE, ai, cF, a1, cG, cH, a2, a3, aj int32
	var Q, a4, k, a5, cI, ak, cJ, s, a6, a7, cK, cL, cM, a8, g, cN int32
	var cO, al, am, a9, ba, bb, bc, p, t, bd, be, bf, f, bg, bh, bi int32
	var bj, bk, cP, cQ, u, v, bl, bm, an, ao, bn, bo, R, j, h, S int32
	var cR, cS, l, bp, e, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cT int32
	var n, bA, cU, cV, T, bB, bC, bD, bE, bF, w, x, y, z, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, cW, cX, bO, bP, bQ, bR, bS, bT, bU, A int32
	var B, bV, ap, aq, ar, as, bW, bX, C, D, bY, bZ, b0, b1, b2, b3 int32
	var b4, q, E, b5, b6, U, b7, b8, V, b9, ca, W, cb, cc, F int32
	var cY, cZ int64
	_, _, _ = cn, cA, cD
	G = 0
	cd = m.G0
	b = cd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	at = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	if l3 == G {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto f
	}
	if X == 0 {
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22955
	cA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	aT = o + 5792
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto U
	}
	aU = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto W
	}
	aV = o + 24710
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, o+98279, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	a0 = m.G1
	Fn9771(m, a0+22933, 202, a0+2156)
	a = m.M
	F = 0
c:
	m.G0 = b + 96
	return F
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		F = q
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		F = q
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		F = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = q
	goto c
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if D == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	q = bX
	E = bY
	goto i
n:
	bW = m.G1
	Fn9771(m, bW+22933, ap, bW+2156)
	a = m.M
	bX = 0
	C = aq
	D = ar
	bY = as
	goto z
o:
	bV = 0
	ap = 212
	aq = bV
	ar = bV
	as = k
	goto n
a:
	ap = A
	aq = B
	ar = f
	as = k
	goto n
Y:
	A = 215
	B = e
	goto a
Z:
	bU = m.G1
	Fn9771(m, bU+22933, 210, bU+2156)
	a = m.M
	q = 0
	E = d
	goto i
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bT = m.G1
	Fn9771(m, bT+22933, 210, bT+2156)
	a = m.M
	q = 0
	E = d
	goto i
d:
	a5 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[202])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[203])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ak, cJ)
	a = m.M
	if s == 0 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		g = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
	g = s
C:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cO = m.G43
	if cN == cO {
		goto ac
	}
	p = 0
	t = g
	bd = b + 84
	be = -2147483648
ad:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	f = Fn9763(m, t, bd, be)
	a = m.M
	if p == bf {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if f == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G43
	if cP == cQ {
		goto af
	}
	R = b + 80 | 4
	j = c
	h = 0
	S = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	cR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cS = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[204])))
	if l == 0 {
		bx = j
		by = h
		goto ag
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bp + 1
ah:
	e = m.Env.PyObject_Vectorcall(m, j, R, S, l)
	a = m.M
	if h == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if e != 0 {
		goto ai
	}
	bw = 0
	bx = bw
	by = bw
ag:
	w = 213
	x = 0
	y = bx
	z = by
aj:
	if y == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if z == 0 {
		A = w
		B = x
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		A = w
		B = x
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		A = w
		B = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = w
	B = x
	goto a
G:
	if 1073741823 < aj {
		k = Q
		goto d
	}
	a4 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		k = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = Q
	goto d
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 <= 1073741823 {
		goto al
	}
	k = d
	goto d
H:
	cF = m.G5
	if ai != 0 {
		goto am
	}
	a1 = 0
	ap = 211
	aq = a1
	ar = a1
	as = cF
	goto n
an:
	cE = m.Env.PyObject_GetAttr(m, N, aR)
	a = m.M
	ai = cE
	goto H
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
ao:
	aO = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[201])))
	i = Fn9760(m, ct, b+80, 1)
	a = m.M
	if i == 0 {
		goto Z
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[200])))
	c = Fn9761(m, i, cv)
	a = m.M
	if c == 0 {
		goto aa
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto I
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cw = m.G5
	if d != cw {
		goto ak
	}
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[205])))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aS == 0 {
		goto an
	}
	cz = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, N, aR)
	a = m.M
	ai = cz
	goto H
u:
	switch l2 + -1 {
	case 0:
		ae = G
		af = 0
		goto J
	case 1:
		aG = G
		goto K
	case 2:
		goto ap
	default:
		goto R
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
v:
	ab = 0
	ce = m.G1
	cf = Fn9873(m, l3, l1+l2<<2, b+80, ab, b+64, l2, X, ce+22955, ab)
	a = m.M
	if cf < ab {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax != 0 {
		ac = ax
		goto aq
	}
	cg = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ay {
		goto ar
	}
	ch = m.G30
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay + 1
ar:
	az = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	ac = az
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		ad = aA
		goto as
	}
	ci = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aB {
		goto at
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB + 1
at:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	ad = aC
as:
	if l2 != 0 {
		d = ad
		L = ac
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ck != 0 {
		d = ad
		L = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 22955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 98896
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, H+98279, b+32)
	a = m.M
	goto f
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto w
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto x
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	if af != 0 {
		ah = af
		goto ay
	}
	co = m.G30
	aJ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aJ {
		goto az
	}
	cp = m.G30
	*(*int32)(unsafe.Add(a, uint32(cp))) = aJ + 1
az:
	aK = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ah = aK
ay:
	if ae != 0 {
		d = ae
		L = ah
		goto e
	}
	cq = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aL {
		goto aA
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aL + 1
aA:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	d = aM
	L = ah
	goto e
K:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ae = aG
	af = K
	goto J
ap:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aG = J
	goto K
S:
	aT = o + 6863
	goto T
U:
	aU = 1
	goto V
W:
	aV = o + 98896
	goto X
am:
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aj = cH
	Q = ai
	goto G
al:
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	aj = a3
	Q = d
	goto G
ab:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aD
	}
	cK = m.G11
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, a7, cL)
	a = m.M
	if cM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a8 = Fn9774(m, ak)
	a = m.M
	if a8 == 0 {
		goto o
	}
	g = a8
	goto C
ac:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	p = am
	t = al
	bd = b + 80
	be = 1
	goto ad
af:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bl + 1
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bm + 1
aH:
	an = 2
	ao = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		R = ao
		j = u
		h = v
		S = an
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		R = ao
		j = u
		h = v
		S = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = ao
	j = u
	h = v
	S = an
	goto q
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bM + 1
aJ:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bO = m.Env.PyObject_VectorcallMethod(m, cX, b+80, int32(-2147483647), bN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if bO == 0 {
		goto Y
	}
	bX = bO
	C = e
	D = f
	bY = k
	goto z
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cT = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[207])))
	if n == 0 {
		bF = e
		goto aL
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bA + 1
aM:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[208])))
	T = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483646), n)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if T != 0 {
		goto aI
	}
	bF = 0
aL:
	w = 214
	x = e
	y = bF
	z = 0
	goto aj
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	dv = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 83108
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 24710
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, U+98279, b+48)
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
	Fn9771(m, cz+83086, 463, cz+2156)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 83108
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 24710
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ao+98279, b+80)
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[211])))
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
	Fn9771(m, a3+83086, 464, a3+2156)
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
	cI = Fn9873(m, l3, aP, b+104, aw, b+120, l2, T, cH+83108, aw)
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
	cD = Fn9873(m, l3, aP, b+104, at, b+120, l2, T, cC+83108, at)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[212])))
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
	Fn9771(m, a6+83086, 465, a6+2156)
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
	cU = m.G20
	if a7 == cU {
		goto ai
	}
	cV = m.G21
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
	cZ = m.G20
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
	c4 = m.G21
	if bt == c4 {
		goto ap
	}
	c5 = m.G20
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[211])))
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
	Fn9771(m, ck+83086, aj, ck+2156)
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
	do = Fn9908(m)
	a = m.M
	if do != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b7 = m.G1
	if r != 0 {
		goto aw
	}
	b8 = 24710
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7 + b8
	dp = m.G25
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, b7+49421, b+32)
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
	dj = m.G31
	b1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < b1 {
		goto az
	}
	dk = m.G31
	*(*int32)(unsafe.Add(a, uint32(dk))) = b1 + 1
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = m.G31
	if 1073741823 < b2 {
		aN = dl
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	dm = m.G31
	if b3 != 0 {
		aN = dm
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dn = m.G31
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
	bp = m.G30
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		l = bp
		n = e
		o = f
		goto h
	}
	br = m.G30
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
	c1 = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = Fn9795(m, bm, c2)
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
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+98363, b)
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
	bC = 24710
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + bC
	db = m.G25
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bB+49421, b+16)
	a = m.M
	s = c
	j = d
	t = bA
	u = e
	v = f
	goto a
aF:
	bC = 98896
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
	dg = Fn9907(m, df, 2)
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
	bY = Fn9895(m, D, C)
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
	b8 = 98896
	goto ax
}
