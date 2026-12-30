//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p83"
	"unsafe"
)

func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 5091
	ch = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	if -1 < l2 {
		goto S
	}
	av = w + 7301
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if -1 < l2 {
		goto U
	}
	aw = w + 30434
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, w+123345, b)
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
	Fn388(m, cc+5080, 381, cc+2422)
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
	P = Fn399(m, D, aJ, aK)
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
	h = Fn399(m, F, a0, a1)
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
	Fn388(m, bV+5080, k, bV+2422)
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
	cg = Fn524(m, l3, l1+l2<<2, b+48, d, b+36, l2, ab, cf+5091, 1)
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
	av = w + 6331
	goto T
U:
	aw = w + 123923
	goto V
G:
	b3 = m.G1
	Fn388(m, b3+5080, b2, b3+2422)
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
	aE = Fn410(m, ah)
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
	aV = Fn410(m, ak)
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
	I = Fn551(m, b+48, 3, dk+51, bH<<25>>31+int32(uint32(bH)>>2)&7)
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
	m.Env.PyErr_SetString(m, dh, df+50634)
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
	cW = m.Env.PyErr_Format(m, cV, cT+89092, b+32)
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
	J = Fn399(m, dm, b+44, -2147483647)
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
	Fn401(m, J, K, K)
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
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, be, b, O, B, C, P, D, Q, E, R, F, bf, bg, bh, bi int32
	var S, bj, bk, bl, G, bm, H, T, U, I, V, J, W, bn, X, bo int32
	var bp, k, bq, Y, Z, br, bs, bt, e, aa, i, ab, bu, K, bv, l int32
	var ac, ad, bw, bx, by, ae, c, bz, bA, r, g, af, ag, ah, ai, bB int32
	var bC, aj, bD, L, bE, ak, h, n, o, al, am, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, bF, bG, d, ay, az, aA, aB, bH, bI int32
	var j, aC, aD, aE, bJ, bK, aF, aG, aH, aI, aJ, s, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, t, p, aY, aZ, u, a0 int32
	var a1, v, a2, a3, w, a4, a5, a6, x, bL, bM, bN, y, a7, a8, z int32
	var a9, ba, A, bb, bc, bd, q int32
	var bO, bP int64
	_, _, _ = bq, bt, bN
	N = 0
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 64914
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	bq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	Y = k + 6331
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto K
	}
	Z = 3
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, k+123345, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	bd = m.G1
	Fn388(m, bd+64895, 3072, bd+2422)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 64914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, x+123345, b+32)
	a = m.M
	goto e
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	c = l
q:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G43
	if bz != bA {
		goto O
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bC = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	if aj == 0 {
		goto R
	}
	h = aj
	n = r
	o = g
	al = b + 64
	am = 2
S:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
T:
	f = m.Env.PyObject_Vectorcall(m, n, al, am, h)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if f == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if d != 0 {
		goto V
	}
	aU = f
	aV = 3080
W:
	aW = m.G1
	Fn388(m, aW+64895, aV, aW+2422)
	a = m.M
	aX = aU
X:
	t = aX
	p = 0
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		q = p
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		q = p
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
l:
	switch l2 + -2 {
	case 0:
		U = 1
		goto x
	case 1:
		goto Z
	default:
		goto H
	}
m:
	F = 0
	bf = m.G1
	bg = Fn524(m, l3, l1+l2<<2, b+64, F, b+80, l2, B, bf+64914, F)
	a = m.M
	if bg < F {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh != 0 {
		goto aa
	}
	bi = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < S {
		goto ab
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = S + 1
ab:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
aa:
	if 1 < uint32(l2) {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bl == 0 {
		a6 = l2
		goto p
	}
	G = l2 + 1
	if G == 2 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+80+G<<2)))
	if bm == 0 {
		a6 = G
		goto p
	}
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto n
G:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto o
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if U == 0 {
		goto a
	}
	bn = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < X {
		goto ah
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = X + 1
ah:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	goto a
Z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	U = 0
	goto x
I:
	Y = k + 7301
	goto J
K:
	Z = 2
	goto L
y:
	aU = e
	aV = 3078
	goto W
N:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto aj
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ad, bx)
	a = m.M
	if by == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ae = Fn410(m, K)
	a = m.M
	if ae == 0 {
		goto y
	}
	c = ae
	goto q
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if j == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	t = f
	p = aP
	goto Y
B:
	aO = m.G1
	Fn388(m, aO+64895, aN, aO+2422)
	a = m.M
	aP = 0
	goto z
d:
	aM = m.G1
	Fn388(m, aM+64895, 3078, aM+2422)
	a = m.M
	aX = e
	goto X
C:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
R:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	s = r
	goto C
O:
	bD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bE = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[13])))
	if ak == L {
		s = c
		goto C
	}
	h = ak
	n = c
	o = L
	al = b + 68
	am = -2147483647
	goto S
V:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
ak:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if j == 0 {
		aN = 3081
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aF = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if aF != 0 {
		aP = aF
		goto z
	}
	aN = 3082
	goto B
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
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	de = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 57182
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	av = t + 6331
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
	ax = t + 30434
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, t+123345, b)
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
	Fn388(m, aA+57163, 3200, aA+2422)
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
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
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
	bK = Fn524(m, l3, l1+l2<<2, b+56, P, b+72, l2, L, bJ+57182, P)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 57182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 123923
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+123345, b+32)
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
	av = t + 7301
	goto N
O:
	aw = 1
	goto P
Q:
	ax = t + 123923
	goto R
b:
	bA = m.G1
	Fn388(m, bA+57163, k, bA+2422)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[19])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[20])))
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
	c6 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 113320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 123923
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+123345, b)
	a = m.M
c:
	b2 = m.G1
	Fn1370(m, b2+113295, 296, b2+2819)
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
	Fn1370(m, bX+113295, ab, bX+2819)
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
	az = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[22])))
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
	b6 = Fn1495(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, b5+113320, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 113320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 123923
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, J+123345, b+32)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[22])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[23])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[24])))
	an = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[25])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	aZ = b + 64 | 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[22])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[22])))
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
	Fn1370(m, av+113295, 302, av+2819)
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
	cY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[31])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	cZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 52630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 30434
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+123345, b)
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
	Fn1370(m, b6+52603, 440, b6+2819)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 52630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 30434
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, X+123345, b+32)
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
	P = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[34])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[35])))
	if aH < 1 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cm != 16 {
		goto s
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[35]))) = aJ
	E = *(*int32)(unsafe.Add(a, uint32(aI+910484+aJ<<2)+2492))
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
	Fn1370(m, bV+52603, I, bV+2819)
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
	cg = Fn1495(m, l3, aw, b+64, af, b+56, l2, N, cf+52630, af)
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
	cb = Fn1495(m, l3, aw, b+64, ac, b+56, l2, N, ca+52630, ac)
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
	Fn1370(m, bS+52603, T, bS+2819)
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
	Fn1370(m, bF+52603, 452, bF+2819)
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[36])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	s = Fn1363(m, F+663860, 0, cr, c, cs, ct, cu)
	a = m.M
	if s == 0 {
		I = 444
		J = c
		goto h
	}
	aR = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	ak = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[41])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[42])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[43])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[44])))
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
	w = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[45])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	c4 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 52504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, C+123345, b+32)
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
	Fn2373(m, bx+52479, 1005, bx+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 52504
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 30434
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, L+123345, b+64)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[48])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[49])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[50])))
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
	Fn2373(m, bm+52479, s, bm+2299)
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
	bI = Fn2868(m, l3, ae, b+96, b+112, l2, B, bH+52504)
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
	bD = Fn2868(m, l3, ae, b+96, b+112, l2, B, bC+52504)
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[51])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[52])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[50])))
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
	cT = m.Env.PyErr_Format(m, cS, cQ+123706, b+16)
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
	cv = m.Env.PyErr_Format(m, cu, cs+123706, b)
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
func Fn4863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bU, b, O, u, ai, P, aj, Q, ak, R, al, S, am, T, an int32
	var bV, bW, U, ao, V, ap, W, aq, X, ar, Y, as, v, bX, bY, bZ int32
	var b0, b1, at, Z, au, aa, b2, av, aw, ab, l, n, b3, b4, b5, b6 int32
	var ax, ay, az, aA, aB, aC, c, b7, ac, b8, o, aD, aE, b9, ca, cb int32
	var aF, g, cc, aG, cd, aH, ce, cf, d, ad, cg, aI, aJ, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, w, cs, ae, x, aK, f, ct, aL int32
	var cu, aM, cv, cw, e, af, cx, aN, aO, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, y, cJ, z, ag, aP, h, cK, cL, aQ, cM, cN, aR int32
	var aS, aT, aU, aV, i, aW, aX, aY, aZ, cO, a0, cP, a1, cQ, cR, a2 int32
	var a3, a4, a5, cS, a6, cT, a7, cU, cV, a8, cW, a9, cX, ba, cY, cZ int32
	var bb, c0, bc, c1, bd, c2, c3, be, c4, bf, c5, bg, c6, c7, bh, bi int32
	var bj, bk, bl, p, A, bm, bn, bo, bp, q, B, bq, br, bs, bt, bu int32
	var r, bv, j, bw, bx, k, C, by, bz, D, bA, bB, E, bC, bD, F int32
	var bE, bF, G, bG, bH, s, H, c8, c9, da, I, bI, bJ, J, bK, bL int32
	var K, bM, bN, L, bO, bP, N, bQ, bR, bS, t int32
	var bT, db, dc, dd int64
	_, _ = bZ, da
	ah = 0
	bU = m.G0
	b = bU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	O = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == ah {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30434
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, v+123345, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	bS = m.G1
	Fn4778(m, bS+101477, 22, bS+2490)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, H+123345, b+32)
	a = m.M
	goto b
Q:
	s = n + 2
	goto a
R:
	s = n + 3
	goto a
e:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[57])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ac, b8)
	a = m.M
	if o == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		g = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
	g = o
z:
	cc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[58])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aH == 0 {
		goto T
	}
	ce = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	d = ce
U:
	if d != 0 {
		goto V
	}
	r = 30
f:
	bv = m.G1
	Fn4778(m, bv+101477, r, bv+2490)
	a = m.M
	j = 0
g:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		k = j
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		k = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = j
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		t = k
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		t = k
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = k
	goto d
A:
	at = (1 - l2) & 3
	if at == 0 {
		ab = l2
		goto W
	}
	Z = b + 96 + l2<<2
	au = at
	aa = l2
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b2 == 0 {
		s = aa
		goto a
	}
	av = aa + 1
	aw = au + -1
	if aw != 0 {
		Z = Z + 4
		au = aw
		aa = av
		goto X
	}
	ab = av
W:
	if uint32(l2+-2) < 3 {
		goto e
	}
	l = b + 96 + ab<<2
	n = ab
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b3 == 0 {
		s = n
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if b4 != 0 {
		goto Z
	}
	s = n + 1
	goto a
N:
	b0 = m.G1
	b1 = Fn4864(m, l3, ai, b+64, b+96, l2, u, b0+103078)
	a = m.M
	if b1 < 0 {
		goto b
	}
	goto A
u:
	if l2 != 5 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto e
v:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	bV = m.G1
	bW = Fn4864(m, l3, ai, b+64, b+96, l2, u, bV+103078)
	a = m.M
	if bW < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto A
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto v
x:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto w
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto x
O:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto y
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if b5 == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b6 == 0 {
		goto R
	}
	ax = n + 4
	if ax != 5 {
		l = l + 16
		n = ax
		goto Y
	}
	goto e
B:
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if q == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bu = m.G1
	Fn4778(m, bu+101477, 30, bu+2490)
	a = m.M
	j = 0
	goto g
D:
	q = 0
	B = bp
	goto B
r:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if A != 0 {
		bp = A
		goto D
	}
	bo = m.G1
	Fn4778(m, bo+101477, 30, bo+2490)
	a = m.M
	j = 0
	goto g
F:
	bl = m.G1
	Fn4778(m, bl+101477, 29, bl+2490)
	a = m.M
	k = 0
	goto l
S:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ak
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aE, ca)
	a = m.M
	if cb == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aF = Fn4818(m, ac)
	a = m.M
	if aF == 0 {
		goto F
	}
	g = aF
	goto z
T:
	cf = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	d = cf
	goto U
V:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G17
	if ad != cg {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI <= 1073741823 {
		goto am
	}
	f = d
s:
	ct = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[59])))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aM == 0 {
		goto an
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, g, aL)
	a = m.M
	e = cv
ao:
	if e == 0 {
		bp = f
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G17
	if af != cx {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN <= 1073741823 {
		goto aq
	}
	h = e
t:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	cM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = 25
	aT = 31
	aU = 2
	aV = 7
	i = Fn4865(m, b+64, 3, cM+cN+1, aR<<(uint(aS)%32)>>(uint(aT)%32)+int32(uint32(aR)>>(uint(aU)%32))&aV|(aQ<<(uint(aS)%32)>>(uint(aT)%32)+int32(uint32(aQ)>>(uint(aU)%32))&aV))
	a = m.M
	if i == 0 {
		q = h
		B = f
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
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
	cO = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[61])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cP)+76))
	if a1 == 0 {
		goto ar
	}
	cQ = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, i)
	a = m.M
	a2 = cQ
as:
	a3 = 0
	if a2 < a3 {
		p = i
		A = a3
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[62])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if a7 == 0 {
		goto at
	}
	cU = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, aC)
	a = m.M
	a8 = cU
au:
	if 0 <= a8 {
		goto av
	}
	r = 31
	goto f
J:
	if 1073741823 < ae {
		f = x
		goto s
	}
	aK = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		f = x
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = x
	goto s
al:
	ch = m.G36
	if ad != ch {
		goto aw
	}
	ci = m.G36
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
	ck = m.T0[cj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = ck
K:
	if w != 0 {
		goto ax
	}
	p = d
	A = 0
	goto r
am:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	ae = aJ
	x = d
	goto J
aw:
	cl = m.G35
	if ad == cl {
		cm = m.G35
		cn = *(*int32)(unsafe.Add(a, uint32(cm)+44))
		co = m.T0[cn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		w = co
		goto K
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[63])))
	cr = m.Env.PyObject_Format(m, d, cq)
	a = m.M
	w = cr
	goto K
ax:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = cs
	x = w
	goto J
an:
	cw = m.Env.PyObject_GetAttr(m, g, aL)
	a = m.M
	e = cw
	goto ao
L:
	if 1073741823 < ag {
		h = z
		goto t
	}
	aP = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		h = z
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = z
	goto t
ap:
	cy = m.G36
	if af != cy {
		goto ay
	}
	cz = m.G36
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = cB
M:
	if y == 0 {
		p = e
		A = f
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	z = y
	ag = cJ
	goto L
aq:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	z = e
	ag = aO
	goto L
ay:
	cC = m.G35
	if af == cC {
		cD = m.G35
		cE = *(*int32)(unsafe.Add(a, uint32(cD)+44))
		cF = m.T0[cE].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		y = cF
		goto M
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[63])))
	cI = m.Env.PyObject_Format(m, e, cH)
	a = m.M
	y = cI
	goto M
ar:
	cR = m.Env.PyObject_SetAttr(m, c, a0, i)
	a = m.M
	a2 = cR
	goto as
at:
	cV = m.Env.PyObject_SetAttr(m, c, a6, aC)
	a = m.M
	a8 = cV
	goto au
av:
	cW = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[64])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if ba == 0 {
		goto az
	}
	cY = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, aB)
	a = m.M
	bb = cY
aA:
	if 0 <= bb {
		goto aB
	}
	r = 32
	goto f
az:
	cZ = m.Env.PyObject_SetAttr(m, c, a9, aB)
	a = m.M
	bb = cZ
	goto aA
aB:
	c0 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[65])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bd == 0 {
		goto aC
	}
	c2 = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, aA)
	a = m.M
	be = c2
aD:
	if 0 <= be {
		goto aE
	}
	r = 33
	goto f
aC:
	c3 = m.Env.PyObject_SetAttr(m, c, bc, aA)
	a = m.M
	be = c3
	goto aD
aE:
	c4 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[66])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if bg == 0 {
		goto aF
	}
	c6 = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, az)
	a = m.M
	bh = c6
aG:
	if 0 <= bh {
		goto aH
	}
	r = 34
	goto f
aF:
	c7 = m.Env.PyObject_SetAttr(m, c, bf, az)
	a = m.M
	bh = c7
	goto aG
aH:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		j = bi
		goto g
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	j = bk
	goto g
}
func Fn6194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, cd, b, h, aJ, ce, I, aK, af, aL, ag, aM, cf, cg, ah, aN int32
	var ai, aO, J, ch, ci, cj, ck, cl, aP, aj, ak, aQ, cm, aR, aS, al int32
	var t, u, cn, co, cp, cq, aT, i, v, cr, cs, aU, am, w, aV, an int32
	var l, ct, aW, cu, cv, aX, aY, ao, aZ, cw, cx, cy, cz, a0, d, a1 int32
	var a2, a3, a4, a5, cA, ap, cB, C, a6, a7, cC, cD, cE, a8, n, a9 int32
	var ba, bb, K, f, cF, cG, cH, cI, bc, cJ, bd, cK, cL, e, aq, cM int32
	var be, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, L, bf, cY, ar int32
	var bg, cZ, c0, bh, bi, bj, bk, c1, c2, bl, as, bm, bn, o, c3, c4 int32
	var c5, N, bo, c6, bp, c7, bq, c8, c9, c, at, au, da, br, bs, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, O, dm, av, P, bt, g int32
	var dn, Q, do, dp, dq, bu, j, aw, dr, ax, ds, dt, bv, du, dv, dw int32
	var bw, ay, az, aA, aB, bx, D, aC, by, bz, bA, bB, bC, bD, aD, dx int32
	var dy, E, bE, bF, R, F, bG, bH, bI, aE, aF, S, T, U, bJ, V int32
	var W, aG, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, x, y int32
	var p, k, z, A, B, dz, bW, dA, aH, X, Y, aI, bX, q, r, bY int32
	var bZ, s, Z, b0, b1, aa, b2, b3, b4, b5, G, ab, dB, dC, dD, ac int32
	var b6, b7, ad, b8, b9, ca, cb, cc, H int32
	var dE int64
	_, _ = cj, dD
	ae = 0
	cd = m.G0
	b = cd - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == ae {
		H = ae
		goto c
	}
	aJ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	dE = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto q
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto r
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 78170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 30434
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, J+123345, b)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= ca {
		goto s
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cc = m.G1
	Fn6074(m, cc+78153, 51, cc+1687)
	a = m.M
	H = ae
c:
	m.G0 = b + 112
	return H
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 78170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 30434
	dB = m.G10
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, ab+123345, b+32)
	a = m.M
	goto d
Q:
	G = t + 2
	goto a
R:
	G = t + 3
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cs = m.G21
	if cr != cs {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	w = v
U:
	aV = 63
	an = 0
	l = m.Env.PyDict_Copy(m, h)
	a = m.M
	if l == an {
		aX = an
		aY = aV
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if aW == 0 {
		goto V
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+19374)
	a = m.M
	if cv == 0 {
		goto W
	}
j:
	bP = 0
	bQ = an
	bR = l
	bS = aV
	bT = bP
	bU = bP
X:
	bV = 0
	x = bQ
	y = bR
	p = bV
	k = bV
	z = bS
	A = bT
	B = bU
b:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn6052(m, dz)
	a = m.M
	Fn6052(m, y)
	a = m.M
	Fn6052(m, x)
	a = m.M
	Fn6052(m, A)
	a = m.M
	Fn6052(m, B)
	a = m.M
	bW = m.G1
	Fn6074(m, bW+78153, z, bW+1687)
	a = m.M
	if k != 0 {
		goto Y
	}
	q = p
	r = 0
k:
	if q == 0 {
		s = r
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		s = r
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		s = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b4 {
		H = s
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		H = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = s
	goto c
u:
	aP = (2 - l2) & 3
	if aP == 0 {
		al = l2
		goto Z
	}
	aj = l2
	ak = b + 64 + l2<<2
	aQ = aP
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cm == 0 {
		G = aj
		goto a
	}
	aR = aj + 1
	aS = aQ + -1
	if aS != 0 {
		aj = aR
		ak = ak + 4
		aQ = aS
		goto aa
	}
	al = aR
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = al
	u = b + 64 + al<<2
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if cn == 0 {
		G = t
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if co != 0 {
		goto ac
	}
	G = t + 1
	goto a
N:
	ck = m.G1
	cl = Fn6186(m, l3, aK, b+80, h, b+64, l2, I, ck+78170, 1)
	a = m.M
	if cl < 0 {
		goto d
	}
	goto u
q:
	if l2 != 2 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto f
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	cf = m.G1
	cg = Fn6186(m, l3, aK, b+80, h, b+64, l2, I, cf+78170, 1)
	a = m.M
	if cg < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto r
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cp == 0 {
		goto Q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cq == 0 {
		goto R
	}
	aT = t + 4
	if aT != 2 {
		t = aT
		u = u + 16
		goto ab
	}
	goto f
v:
	if 1073741823 < aH {
		q = X
		r = Y
		goto k
	}
	bX = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bX
	if bX != 0 {
		q = X
		r = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	q = X
	r = Y
	goto k
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a5 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69])))
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[70])))
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ap, cB)
	a = m.M
	if C == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		n = C
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
	n = C
z:
	a9 = m.Env.PyObject_IsInstance(m, d, n)
	a = m.M
	if a9 != -1 {
		goto ai
	}
	V = n
	W = 64
n:
	aG = 0
	bK = V
	bL = aG
	bM = W
	bN = aG
	bO = aG
aj:
	x = bK
	y = bL
	p = 0
	k = d
	z = bM
	A = bN
	B = bO
	goto b
V:
	a0 = m.Env.PyObject_Call(m, i, w, l)
	a = m.M
	if a0 == 0 {
		goto j
	}
	d = a0
	goto w
W:
	aZ = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, i, w, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		d = aZ
		goto w
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto j
	}
	cx = m.G1
	cy = m.G12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+55649)
	a = m.M
	goto j
t:
	ao = 0
	bQ = aX
	bR = ao
	bS = aY
	bT = ao
	bU = ao
	goto X
S:
	am = m.Env.PySequence_Tuple(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am != 0 {
		w = am
		goto U
	}
	aX = 0
	aY = 63
	goto t
A:
	V = 0
	W = 64
	goto n
ah:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ak
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a7, cD)
	a = m.M
	if cE == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a8 = Fn6077(m, ap)
	a = m.M
	if a8 == 0 {
		goto A
	}
	n = a8
	goto z
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if a9 != 0 {
		goto al
	}
	K = 65
	f = 0
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[71])))
	cH = m.Env.PyObject_HasAttrWithError(m, i, cG)
	a = m.M
	switch cH + 1 {
	case 0:
		x = f
		y = f
		p = f
		k = d
		z = K
		A = f
		B = f
		goto b
	case 1:
		goto am
	default:
	}
	cI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[71])))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bd == 0 {
		goto an
	}
	cK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	e = cK
ao:
	if e == 0 {
		V = f
		W = K
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G17
	if aq != cM {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = be + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[72])))
	bl = Fn6195(m, b+108, c2)
	a = m.M
	if bl == 0 {
		V = f
		W = K
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	o = bl
E:
	c3 = m.G5
	if o != c3 {
		N = o
		goto as
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[73])))
	N = c5
as:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	c6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[74])))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bq == 0 {
		goto au
	}
	c8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, i, bp)
	a = m.M
	c = c8
av:
	at = 67
	if c == 0 {
		aE = f
		aF = at
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G17
	if au != da {
		goto aw
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br <= 1073741823 {
		goto ax
	}
	g = c
p:
	dn = m.G1
	Q = m.Env.PyObject_Repr(m, d)
	a = m.M
	if Q == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[75])))
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dq = m.G17
	if dp == dq {
		j = Q
		goto ay
	}
	bu = Fn6196(m, Q, do)
	a = m.M
	if bu == 0 {
		goto F
	}
	j = bu
ay:
	aw = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dt
	bv = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	du = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = 25
	az = 31
	aA = 2
	aB = 7
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	D = Fn6197(m, b+80, du+dv+dw+84, bw<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bw)>>(uint(aA)%32))&aB|(bv<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bv)>>(uint(aA)%32))&aB)|(bx<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bx)>>(uint(aA)%32))&aB))
	a = m.M
	if D != 0 {
		goto az
	}
	x = f
	y = 0
	p = o
	k = d
	z = at
	A = j
	B = g
	goto b
al:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh <= 1073741823 {
		goto aA
	}
	s = d
	goto g
am:
	cY = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[79])))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bg {
		o = ar
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bg + 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
	o = c0
	goto E
an:
	cL = m.Env.PyObject_GetAttr(m, i, bc)
	a = m.M
	e = cL
	goto ao
ap:
	cN = m.G36
	if aq != cN {
		goto aB
	}
	cO = m.G36
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = cQ
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto ar
	}
	bf = 0
	bK = f
	bL = e
	bM = K
	bN = bf
	bO = bf
	goto aj
aB:
	cR = m.G35
	if aq == cR {
		cS = m.G35
		cT = *(*int32)(unsafe.Add(a, uint32(cS)+44))
		cU = m.T0[cT].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		L = cU
		goto G
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[75])))
	cX = m.Env.PyObject_Format(m, e, cW)
	a = m.M
	L = cX
	goto G
aA:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	aH = bi
	X = 0
	Y = d
	aI = d
	goto v
au:
	c9 = m.Env.PyObject_GetAttr(m, i, bp)
	a = m.M
	c = c9
	goto av
h:
	bJ = 0
	x = S
	y = bJ
	p = o
	k = d
	z = T
	A = U
	B = bJ
	goto b
o:
	S = aE
	T = aF
	U = 0
	goto h
H:
	if 1073741823 < av {
		g = P
		goto p
	}
	bt = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		g = P
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = P
	goto p
aw:
	db = m.G36
	if au != db {
		goto aC
	}
	dc = m.G36
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+44))
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = de
I:
	if O == 0 {
		S = f
		T = at
		U = c
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	av = dm
	P = O
	goto H
ax:
	bs = br + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	av = bs
	P = c
	goto H
aC:
	df = m.G35
	if au == df {
		dg = m.G35
		dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
		di = m.T0[dh].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		O = di
		goto I
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[75])))
	dl = m.Env.PyObject_Format(m, c, dk)
	a = m.M
	O = dl
	goto I
F:
	bI = 0
	x = f
	y = bI
	p = o
	k = d
	z = 68
	A = bI
	B = g
	goto b
az:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	by = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	E = Fn6067(m, dy, b+76, -2147483647, aD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	R = 66
	if E == 0 {
		S = 0
		T = R
		U = aD
		goto h
	}
	F = 0
	Fn6107(m, E, F, F)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		aE = F
		aF = R
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		aE = F
		aF = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	S = F
	T = R
	U = 0
	goto h
Y:
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = dA
	X = p
	Y = 0
	aI = k
	goto v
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
	Fn6767(m, cc+111626, l3)
	a = m.M
n:
	ao = m.G1
	Fn6585(m, ao+111427, 245, ao+1532)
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
	Fn6585(m, b6+111427, d, b6+1532)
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
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[80])))
	if aD == 0 {
		goto S
	}
	cs = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[86])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[84])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[85])))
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
	by = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[87])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[88])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[80])))
	X = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 111626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30434
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, Q+123345, b)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[83])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[82])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[84])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[85])))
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
	w = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[89])))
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
	Fn6832(m, cn+24582, r, cn+1506)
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[90])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[91])))
	if bX == 0 {
		goto S
	}
	bY = m.G1
	bZ = bX + -1
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[91]))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+948980+bZ<<2+2488)))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[92])))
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
	m.Env.PyErr_SetString(m, ct, cr+34428)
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
	cu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[93])))
	ao = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[94])))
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
	cI = m.Env.PyErr_Format(m, cH, cF+30297, b)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[95])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[96])))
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
	Fn6832(m, cn+11373, r, cn+1506)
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[90])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[91])))
	if bX == 0 {
		goto S
	}
	bY = m.G1
	bZ = bX + -1
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[91]))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+948980+bZ<<2+2488)))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[92])))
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
	m.Env.PyErr_SetString(m, ct, cr+34428)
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
	cu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[93])))
	ao = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[94])))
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
	cI = m.Env.PyErr_Format(m, cH, cF+30297, b)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[95])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[97])))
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
	c4 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 72005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 123923
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, T+123345, b)
	a = m.M
b:
	cj = m.G1
	Fn8628(m, cj+72001, 653, cj+775)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
H:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[99])))
	at = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[100])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[101])))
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
	Fn8628(m, ce+72001, P, ce+775)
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
	cn = Fn8746(m, l3, l1+l2<<2, b+56, ao, b+52, l2, am, cm+72005, ao)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 72005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 123923
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, R+123345, b+32)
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
	Fn8628(m, Y+72001, 656, Y+775)
	a = m.M
	Fn8781(m, H, b+76, b+68, b+72)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	aC = 658
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
	v = Fn8617(m, cP, b+56, 1)
	a = m.M
	if v == 0 {
		l = f
		n = aC
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[102])))
	C = Fn8772(m, v, cR)
	a = m.M
	if C == 0 {
		D = v
		E = f
		F = aC
		goto t
	}
	bl = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[99])))
	cT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[100])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[99])))
	aD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[100])))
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
func Fn9281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dx = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[104])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 4155
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 123923
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, X+123345, b)
	a = m.M
b:
	cg = m.G1
	Fn8947(m, cg+4135, 194, cg+967)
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
	Fn8947(m, cc+4135, o, cc+967)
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
	ay = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[105])))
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
	ck = Fn9245(m, l3, l1+l2<<2, b+64, ag, b+60, l2, ae, cj+4155, ag)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 4155
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 123923
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, V+123345, b+32)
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
	cv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[106])))
	ah = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[107])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[108])))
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
	aK = Fn9253(m, d, q)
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
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106])))
	aj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[107])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[109])))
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
	aW = Fn9253(m, d, r)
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
	aF = Fn8967(m, ah)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[110])))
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
	aQ = Fn8967(m, aj)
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
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[106])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[111])))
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
	be = Fn9253(m, g, s)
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
	bj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[112])))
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
	a8 = Fn8967(m, ak)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[106])))
	am = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[107])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[113])))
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
	bo = Fn8967(m, am)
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
	bu = Fn9253(m, i, t)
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
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[106])))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[107])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[113])))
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
	bD = Fn8967(m, an)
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
	dm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[106])))
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[114])))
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
	bN = Fn8967(m, ao)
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
	dv = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[116])))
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
func Fn10432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	cO = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 45366
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 30434
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, L+123345, b+64)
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
	Fn10373(m, bS+45348, 200, bS+1558)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y + 45366
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 30434
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, Y+123345, b+96)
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
	Fn10373(m, bF+45348, g, bF+1558)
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
	b1 = Fn10414(m, l3, aq, b+120, b+136, l2, K, b0+45366)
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
	bW = Fn10414(m, l3, aq, b+120, b+136, l2, K, bV+45366)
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
	cK = m.Env.PyErr_Format(m, cJ, cH+81690, b+32)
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
	cF = m.Env.PyErr_Format(m, cE, cC+81690, b)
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
	cA = m.Env.PyErr_Format(m, cz, cx+11217, b+48)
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
	cv = m.Env.PyErr_Format(m, cu, cs+11217, b+16)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[119])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[120])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	N = 206
	cb = m.G6
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	u = Fn10380(m, cc, b+124, -2147483647)
	a = m.M
	if u == aJ {
		e = c
		f = d
		g = N
		goto a
	}
	Fn10433(m, u)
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[120])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bP = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 10798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30434
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+123345, b)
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
	Fn10638(m, bO+10775, 160, bO+1175)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 10798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30434
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, J+123345, b+32)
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
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[125])))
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
	Fn10638(m, bx+10775, c, bx+1175)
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
	b1 = Fn10726(m, l3, ah, b+64, b+96, l2, A, b0+10798)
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
	bW = Fn10726(m, l3, ah, b+64, b+96, l2, A, bV+10798)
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
	n = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[126])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[125])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[125])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[126])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[127])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[128])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[129])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	cP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	s = Fn10637(m, r+837668, 0, cM, cN, cO, cP)
	a = m.M
	if s == 0 {
		w = e
		E = e
		x = 165
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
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
func Fn11937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	c4 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 49873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30434
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, x+123345, b)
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
	Fn11698(m, bU+49838, 618, bU+1714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 49873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30434
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, H+123345, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[137])))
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
	Fn11698(m, bL+49838, d, bL+1714)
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
	b3 = Fn11866(m, l3, ae, b+64, Q, b+56, l2, w, b2+49873, Q)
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
	bY = Fn11866(m, l3, ae, b+64, N, b+56, l2, w, bX+49873, N)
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
	ax = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[137])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[138])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[139])))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[141])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[142])))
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
	A = Fn11686(m, t, aU, aV, aW)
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
	aK = Fn11701(m, W)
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
	br = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[143])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[143])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[144])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[145])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[146])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[137])))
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
func Fn12595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cv = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 7844
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	cf = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto O
	}
	aT = j + 6331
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
	ci = m.Env.PyErr_Format(m, ch, j+123345, b)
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
	Fn12445(m, bZ+7740, 198, bZ+903)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 7844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, C+123345, b+32)
	a = m.M
	goto f
a:
	aV = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[152])))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	as = *(*int32)(unsafe.Add(a, uint32(b)+124))
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[153])))
	if aW < 1 {
		goto J
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cj != 84 {
		goto J
	}
	aX = m.G1
	aY = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[153]))) = aY
	r = *(*int32)(unsafe.Add(a, uint32(aX+991460+aY<<2)+2524))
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
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	s = Fn12597(m, cn, cm+7693, co, c, cp, cq, cr)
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
	b2 = Fn12564(m, l3, l1+l2<<2, b+64, e, b+112, l2, O, b1+7844, 1)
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
	aT = j + 7301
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
	Fn12445(m, bf+7740, 198, bf+903)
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
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[159])))
	al = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[160])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[161])))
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
	Fn12445(m, cn+86750, u, cn+903)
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
	bd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[162])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[159])))
	ax = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[160])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[161])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[163])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[159])))
	aq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[160])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[164])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[159])))
	au = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[160])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	c1 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 30434
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, D+123345, b+48)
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
	Fn13806(m, ca+97882, 512, ca+2798)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 30434
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, Q+123345, b+80)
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
	ck = Fn14062(m, l3, ap, b+112, af, b+144, l2, C, cj+98671, af)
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
	cf = Fn14062(m, l3, ap, b+112, aa, b+144, l2, C, ce+98671, aa)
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
	aI = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[168])))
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
	Fn13806(m, bT+97882, K, bT+2798)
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
	Fn13806(m, bL+97882, t, bL+2798)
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
	Fn13806(m, bS+97882, 527, bS+2798)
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
	cv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[169])))
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[168])))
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
	bI = 30434
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH + bI
	cV = m.G25
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bH+59554, b+32)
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
	Fn13806(m, by+97882, 530, by+2798)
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[171])))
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
	cM = m.Env.PyErr_Format(m, cL, cJ+123429, b)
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
	be = 30434
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + be
	cN = m.G25
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, bd+59554, b+16)
	a = m.M
	h = c
	t = bc
	goto c
aD:
	be = 123923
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
	bI = 123923
	goto au
}
