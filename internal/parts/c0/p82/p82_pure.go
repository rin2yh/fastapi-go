//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p81"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 4941
	ch = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	if -1 < l2 {
		goto S
	}
	av = w + 7131
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if -1 < l2 {
		goto U
	}
	aw = w + 30144
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, w+122397, b)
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
	Fn388(m, cc+4930, 381, cc+2351)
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
	Fn388(m, bV+4930, k, bV+2351)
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
	cg = Fn524(m, l3, l1+l2<<2, b+48, d, b+36, l2, ab, cf+4941, 1)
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
	av = w + 6181
	goto T
U:
	aw = w + 122975
	goto V
G:
	b3 = m.G1
	Fn388(m, b3+4930, b2, b3+2351)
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
	m.Env.PyErr_SetString(m, dh, df+50280)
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
	cW = m.Env.PyErr_Format(m, cV, cT+88525, b+32)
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
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, co, b, au, aa, ab, av, ac, aw, ad, ax, ae, cp, cq, ay, cr int32
	var az, cs, aA, N, ct, af, cu, O, aB, ag, ah, aC, ai, aD, cv, aE int32
	var cw, aF, z, cx, aG, aH, cy, cz, cA, A, f, g, aI, aJ, aK, cB int32
	var aj, cC, B, aL, aM, cD, cE, cF, aN, j, cG, cH, ak, al, aO, aP int32
	var aQ, aR, aS, C, r, aT, d, aU, aV, aW, aX, aY, cI, cJ, aZ, a0 int32
	var P, a1, cK, a2, am, a3, a4, D, cL, cM, cN, cO, an, a5, a6, a7 int32
	var cP, cQ, cR, Q, a8, ao, a9, ba, ap, bb, E, F, bc, bd, h, be int32
	var bf, cS, aq, k, q, cT, cU, bg, bh, bi, bj, bk, c, e, bl, bm int32
	var bn, bo, cV, cW, bp, bq, cX, cY, br, i, bs, bt, cZ, c0, c1, c2 int32
	var bu, bv, bw, bx, by, bz, bA, bB, c3, c4, s, bC, bD, c5, c6, R int32
	var bE, bF, G, ar, as, bG, bH, bI, c7, bJ, bK, c8, c9, da, bL, H int32
	var bM, bN, at, bO, bP, bQ, bR, bS, t, u, v, w, x, bT, bU, bV int32
	var bW, bX, bY, bZ, l, n, o, p, b0, b1, b2, b3, I, b4, b5, J int32
	var y, K, b6, b7, b8, b9, S, ca, cb, T, cc, cd, U, ce, cf, cg int32
	var V, db, dc, dd, W, ch, ci, X, cj, ck, Y, cl, cm, cn, L int32
	var de, df int64
	_, _, _, _, _, _ = cx, cA, cO, cR, da, dd
	Z = 0
	co = m.G0
	b = co - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	au = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	if l3 == Z {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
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
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 95080
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Z
	}
	aH = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, z+122397, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cn = m.G1
	Fn388(m, cn+95029, 934, cn+2351)
	a = m.M
	L = 0
d:
	m.G0 = b + 144
	return L
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if W == 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 95080
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 30144
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+122397, b+80)
	a = m.M
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	aK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aj, cC)
	a = m.M
	if B == 0 {
		goto ad
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
	j = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cH = m.G43
	if cG == cH {
		goto ae
	}
	aS = b + 116
	C = j
	r = 0
	aT = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	d = Fn399(m, C, aS, aT)
	a = m.M
	if r == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G21
	if aY == cI {
		goto ag
	}
	cJ = m.G20
	if aY != cJ {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 2 {
		D = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		a2 = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK
ai:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		ba = P
		ap = am
		bb = a3
		goto y
	}
	E = P
	F = am
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		c = E
		e = F
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bi = d
		bj = E
		bk = F
		goto A
	}
	c = E
	e = F
e:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[13])))
	if e != cW {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp <= 1073741823 {
		goto ak
	}
	J = c
	y = e
	K = e
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		L = y
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		L = y
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		L = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = y
	goto d
q:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto G
	case 1:
		goto al
	default:
		goto W
	}
r:
	ae = 0
	cp = m.G1
	cq = Fn524(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+95080, ae)
	a = m.M
	if cq < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		N = ay
		goto am
	}
	cr = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < az {
		goto an
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = az + 1
an:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	N = aA
am:
	if 1 < uint32(l2) {
		A = N
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ct == 0 {
		cg = l2
		goto u
	}
	af = l2 + 1
	if af == 2 {
		A = N
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+128+af<<2)))
	if cu == 0 {
		cg = af
		goto u
	}
	A = N
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	goto s
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	goto t
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	if ag != 0 {
		A = ag
		goto b
	}
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		goto at
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	A = aF
	goto b
al:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	ag = O
	goto G
X:
	aG = z + 7131
	goto Y
Z:
	aH = 2
	goto aa
H:
	if I == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = b3
	y = b2
	K = b1
	goto D
a:
	b0 = m.G1
	Fn388(m, b0+95029, n, b0+2351)
	a = m.M
	b1 = l
	b2 = 0
	b3 = o
	I = p
	goto H
l:
	l = f
	n = 935
	o = g
	p = 0
	goto a
ad:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto av
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aM, cE)
	a = m.M
	if cF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aN = Fn410(m, aj)
	a = m.M
	if aN == 0 {
		goto l
	}
	j = aN
	goto v
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aS = b + 112
	C = ak
	r = al
	aT = 3
	goto af
J:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	l = bW
	n = bX
	o = bY
	p = bZ
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bV = t
	bW = u
	bX = v
	bY = w
	bZ = x
	goto J
ay:
	l = f
	n = 935
	o = g
	p = bL
	goto a
K:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	at = 0
	bO = 935
	if H == at {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	bR = 0
	bS = 935
	if bQ != 0 {
		l = f
		n = bS
		o = g
		p = bR
		goto a
	}
	bV = H
	bW = f
	bX = bS
	bY = g
	bZ = bR
	goto J
M:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	c7 = Fn553(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 30144
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+59132, b+64)
	a = m.M
az:
	bL = 0
	if k == bL {
		goto ay
	}
	H = 0
	goto K
p:
	l = e
	n = ar
	o = c
	p = as
	goto a
O:
	if bx == 0 {
		goto aC
	}
	by = m.G30
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		G = by
		goto g
	}
	bA = m.G30
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	G = bA
g:
	b1 = e
	b2 = G
	b3 = c
	I = i
	goto H
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	H = h
	goto K
A:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c = bj
	e = bk
	goto e
aE:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	k = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bG = 0
	goto M
R:
	t = d
	u = f
	v = 935
	w = g
	x = 0
	goto f
ah:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
	E = ba
	F = ap
	goto z
aG:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a9 {
		E = Q
		F = ao
		goto z
	}
	ba = Q
	ap = ao
	bb = a9
	goto y
x:
	if D < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cL = m.G1
	cM = m.G25
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+122481, b+32)
	a = m.M
	goto R
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 2 {
		goto aG
	}
	D = a4
	goto x
aI:
	an = 0
	a5 = 935
	if D < an {
		t = d
		u = f
		v = a5
		w = g
		x = an
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a6 = m.G1
	if D == 1 {
		goto aJ
	}
	a7 = 30144
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+59132, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 122975
	goto aK
aF:
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q == 0 {
		bG = 1
		goto M
	}
	cT = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn556(m, cT)
	a = m.M
	if cU < 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		c = k
		e = q
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		c = k
		e = q
		goto e
	}
	bi = h
	bj = k
	bk = q
	goto A
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	br = 0
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	ar = 938
	as = br
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	J = c
	y = e
	K = e
	goto D
aM:
	cZ = m.G31
	if i == cZ {
		goto T
	}
	c0 = m.G30
	if i == c0 {
		goto T
	}
	c1 = m.G5
	if i != c1 {
		goto aN
	}
T:
	c2 = m.G31
	bx = base.B2i32(i == c2)
	goto O
aN:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto O
	}
	ar = 939
	as = i
	goto p
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if s == 0 {
		ar = 941
		as = i
		goto p
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[16])))
	R = Fn613(m, s, c6)
	a = m.M
	if R == 0 {
		t = s
		u = e
		v = 941
		w = c
		x = i
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		G = R
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		G = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = R
	goto g
aA:
	bK = 122975
	goto aB
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, co, b, au, aa, ab, av, ac, aw, ad, ax, ae, cp, cq, ay, cr int32
	var az, cs, aA, N, ct, af, cu, O, aB, ag, ah, aC, ai, aD, cv, aE int32
	var cw, aF, z, cx, aG, aH, cy, cz, cA, A, f, g, aI, aJ, aK, cB int32
	var aj, cC, B, aL, aM, cD, cE, cF, aN, j, cG, cH, ak, al, aO, aP int32
	var aQ, aR, aS, C, r, aT, d, aU, aV, aW, aX, aY, cI, cJ, aZ, a0 int32
	var P, a1, cK, a2, am, a3, a4, D, cL, cM, cN, cO, an, a5, a6, a7 int32
	var cP, cQ, cR, Q, a8, ao, a9, ba, ap, bb, E, F, bc, bd, h, be int32
	var bf, cS, aq, k, q, cT, cU, bg, bh, bi, bj, bk, c, e, bl, bm int32
	var bn, bo, cV, cW, bp, bq, cX, cY, br, i, bs, bt, cZ, c0, c1, c2 int32
	var bu, bv, bw, bx, by, bz, bA, bB, c3, c4, s, bC, bD, c5, c6, R int32
	var bE, bF, G, ar, as, bG, bH, bI, c7, bJ, bK, c8, c9, da, bL, H int32
	var bM, bN, at, bO, bP, bQ, bR, bS, t, u, v, w, x, bT, bU, bV int32
	var bW, bX, bY, bZ, l, n, o, p, b0, b1, b2, b3, I, b4, b5, J int32
	var y, K, b6, b7, b8, b9, S, ca, cb, T, cc, cd, U, ce, cf, cg int32
	var V, db, dc, dd, W, ch, ci, X, cj, ck, Y, cl, cm, cn, L int32
	var de, df int64
	_, _, _, _, _, _ = cx, cA, cO, cR, da, dd
	Z = 0
	co = m.G0
	b = co - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	au = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	if l3 == Z {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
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
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 102700
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Z
	}
	aH = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, z+122397, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cn = m.G1
	Fn388(m, cn+102649, 952, cn+2351)
	a = m.M
	L = 0
d:
	m.G0 = b + 144
	return L
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if W == 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 102700
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 30144
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+122397, b+80)
	a = m.M
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	aK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aj, cC)
	a = m.M
	if B == 0 {
		goto ad
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
	j = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cH = m.G43
	if cG == cH {
		goto ae
	}
	aS = b + 116
	C = j
	r = 0
	aT = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	d = Fn399(m, C, aS, aT)
	a = m.M
	if r == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G21
	if aY == cI {
		goto ag
	}
	cJ = m.G20
	if aY != cJ {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 2 {
		D = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		a2 = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK
ai:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		ba = P
		ap = am
		bb = a3
		goto y
	}
	E = P
	F = am
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		c = E
		e = F
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bi = d
		bj = E
		bk = F
		goto A
	}
	c = E
	e = F
e:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[13])))
	if e != cW {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp <= 1073741823 {
		goto ak
	}
	J = c
	y = e
	K = e
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		L = y
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		L = y
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		L = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = y
	goto d
q:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto G
	case 1:
		goto al
	default:
		goto W
	}
r:
	ae = 0
	cp = m.G1
	cq = Fn524(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+102700, ae)
	a = m.M
	if cq < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		N = ay
		goto am
	}
	cr = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < az {
		goto an
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = az + 1
an:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	N = aA
am:
	if 1 < uint32(l2) {
		A = N
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ct == 0 {
		cg = l2
		goto u
	}
	af = l2 + 1
	if af == 2 {
		A = N
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+128+af<<2)))
	if cu == 0 {
		cg = af
		goto u
	}
	A = N
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	goto s
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	goto t
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	if ag != 0 {
		A = ag
		goto b
	}
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		goto at
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	A = aF
	goto b
al:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	ag = O
	goto G
X:
	aG = z + 7131
	goto Y
Z:
	aH = 2
	goto aa
H:
	if I == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = b3
	y = b2
	K = b1
	goto D
a:
	b0 = m.G1
	Fn388(m, b0+102649, n, b0+2351)
	a = m.M
	b1 = l
	b2 = 0
	b3 = o
	I = p
	goto H
l:
	l = f
	n = 953
	o = g
	p = 0
	goto a
ad:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto av
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aM, cE)
	a = m.M
	if cF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aN = Fn410(m, aj)
	a = m.M
	if aN == 0 {
		goto l
	}
	j = aN
	goto v
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aS = b + 112
	C = ak
	r = al
	aT = 3
	goto af
J:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	l = bW
	n = bX
	o = bY
	p = bZ
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bV = t
	bW = u
	bX = v
	bY = w
	bZ = x
	goto J
ay:
	l = f
	n = 953
	o = g
	p = bL
	goto a
K:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	at = 0
	bO = 953
	if H == at {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	bR = 0
	bS = 953
	if bQ != 0 {
		l = f
		n = bS
		o = g
		p = bR
		goto a
	}
	bV = H
	bW = f
	bX = bS
	bY = g
	bZ = bR
	goto J
M:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	c7 = Fn553(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 30144
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+59132, b+64)
	a = m.M
az:
	bL = 0
	if k == bL {
		goto ay
	}
	H = 0
	goto K
p:
	l = e
	n = ar
	o = c
	p = as
	goto a
O:
	if bx == 0 {
		goto aC
	}
	by = m.G30
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		G = by
		goto g
	}
	bA = m.G30
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	G = bA
g:
	b1 = e
	b2 = G
	b3 = c
	I = i
	goto H
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	H = h
	goto K
A:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c = bj
	e = bk
	goto e
aE:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	k = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bG = 0
	goto M
R:
	t = d
	u = f
	v = 953
	w = g
	x = 0
	goto f
ah:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
	E = ba
	F = ap
	goto z
aG:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a9 {
		E = Q
		F = ao
		goto z
	}
	ba = Q
	ap = ao
	bb = a9
	goto y
x:
	if D < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cL = m.G1
	cM = m.G25
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+122481, b+32)
	a = m.M
	goto R
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 2 {
		goto aG
	}
	D = a4
	goto x
aI:
	an = 0
	a5 = 953
	if D < an {
		t = d
		u = f
		v = a5
		w = g
		x = an
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a6 = m.G1
	if D == 1 {
		goto aJ
	}
	a7 = 30144
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+59132, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 122975
	goto aK
aF:
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q == 0 {
		bG = 1
		goto M
	}
	cT = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn556(m, cT)
	a = m.M
	if cU < 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		c = k
		e = q
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		c = k
		e = q
		goto e
	}
	bi = h
	bj = k
	bk = q
	goto A
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	br = 0
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	ar = 956
	as = br
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	J = c
	y = e
	K = e
	goto D
aM:
	cZ = m.G31
	if i == cZ {
		goto T
	}
	c0 = m.G30
	if i == c0 {
		goto T
	}
	c1 = m.G5
	if i != c1 {
		goto aN
	}
T:
	c2 = m.G31
	bx = base.B2i32(i == c2)
	goto O
aN:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto O
	}
	ar = 957
	as = i
	goto p
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if s == 0 {
		ar = 959
		as = i
		goto p
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[16])))
	R = Fn616(m, s, c6)
	a = m.M
	if R == 0 {
		t = s
		u = e
		v = 959
		w = c
		x = i
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		G = R
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		G = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = R
	goto g
aA:
	bK = 122975
	goto aB
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, co, b, au, aa, ab, av, ac, aw, ad, ax, ae, cp, cq, ay, cr int32
	var az, cs, aA, N, ct, af, cu, O, aB, ag, ah, aC, ai, aD, cv, aE int32
	var cw, aF, z, cx, aG, aH, cy, cz, cA, A, f, g, aI, aJ, aK, cB int32
	var aj, cC, B, aL, aM, cD, cE, cF, aN, j, cG, cH, ak, al, aO, aP int32
	var aQ, aR, aS, C, r, aT, d, aU, aV, aW, aX, aY, cI, cJ, aZ, a0 int32
	var P, a1, cK, a2, am, a3, a4, D, cL, cM, cN, cO, an, a5, a6, a7 int32
	var cP, cQ, cR, Q, a8, ao, a9, ba, ap, bb, E, F, bc, bd, h, be int32
	var bf, cS, aq, k, q, cT, cU, bg, bh, bi, bj, bk, c, e, bl, bm int32
	var bn, bo, cV, cW, bp, bq, cX, cY, br, i, bs, bt, cZ, c0, c1, c2 int32
	var bu, bv, bw, bx, by, bz, bA, bB, c3, c4, s, bC, bD, c5, c6, R int32
	var bE, bF, G, ar, as, bG, bH, bI, c7, bJ, bK, c8, c9, da, bL, H int32
	var bM, bN, at, bO, bP, bQ, bR, bS, t, u, v, w, x, bT, bU, bV int32
	var bW, bX, bY, bZ, l, n, o, p, b0, b1, b2, b3, I, b4, b5, J int32
	var y, K, b6, b7, b8, b9, S, ca, cb, T, cc, cd, U, ce, cf, cg int32
	var V, db, dc, dd, W, ch, ci, X, cj, ck, Y, cl, cm, cn, L int32
	var de, df int64
	_, _, _, _, _, _ = cx, cA, cO, cR, da, dd
	Z = 0
	co = m.G0
	b = co - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	au = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	if l3 == Z {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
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
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 112662
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Z
	}
	aH = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, z+122397, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cn = m.G1
	Fn388(m, cn+112577, 961, cn+2351)
	a = m.M
	L = 0
d:
	m.G0 = b + 144
	return L
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if W == 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 112662
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 30144
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+122397, b+80)
	a = m.M
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	aK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aj, cC)
	a = m.M
	if B == 0 {
		goto ad
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
	j = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cH = m.G43
	if cG == cH {
		goto ae
	}
	aS = b + 116
	C = j
	r = 0
	aT = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	d = Fn399(m, C, aS, aT)
	a = m.M
	if r == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G21
	if aY == cI {
		goto ag
	}
	cJ = m.G20
	if aY != cJ {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 2 {
		D = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		a2 = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK
ai:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		ba = P
		ap = am
		bb = a3
		goto y
	}
	E = P
	F = am
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		c = E
		e = F
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bi = d
		bj = E
		bk = F
		goto A
	}
	c = E
	e = F
e:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[13])))
	if e != cW {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp <= 1073741823 {
		goto ak
	}
	J = c
	y = e
	K = e
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		L = y
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		L = y
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		L = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = y
	goto d
q:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto G
	case 1:
		goto al
	default:
		goto W
	}
r:
	ae = 0
	cp = m.G1
	cq = Fn524(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+112662, ae)
	a = m.M
	if cq < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		N = ay
		goto am
	}
	cr = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < az {
		goto an
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = az + 1
an:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	N = aA
am:
	if 1 < uint32(l2) {
		A = N
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ct == 0 {
		cg = l2
		goto u
	}
	af = l2 + 1
	if af == 2 {
		A = N
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+128+af<<2)))
	if cu == 0 {
		cg = af
		goto u
	}
	A = N
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	goto s
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	goto t
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	if ag != 0 {
		A = ag
		goto b
	}
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		goto at
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	A = aF
	goto b
al:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	ag = O
	goto G
X:
	aG = z + 7131
	goto Y
Z:
	aH = 2
	goto aa
H:
	if I == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = b3
	y = b2
	K = b1
	goto D
a:
	b0 = m.G1
	Fn388(m, b0+112577, n, b0+2351)
	a = m.M
	b1 = l
	b2 = 0
	b3 = o
	I = p
	goto H
l:
	l = f
	n = 962
	o = g
	p = 0
	goto a
ad:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto av
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aM, cE)
	a = m.M
	if cF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aN = Fn410(m, aj)
	a = m.M
	if aN == 0 {
		goto l
	}
	j = aN
	goto v
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aS = b + 112
	C = ak
	r = al
	aT = 3
	goto af
J:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	l = bW
	n = bX
	o = bY
	p = bZ
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bV = t
	bW = u
	bX = v
	bY = w
	bZ = x
	goto J
ay:
	l = f
	n = 962
	o = g
	p = bL
	goto a
K:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	at = 0
	bO = 962
	if H == at {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	bR = 0
	bS = 962
	if bQ != 0 {
		l = f
		n = bS
		o = g
		p = bR
		goto a
	}
	bV = H
	bW = f
	bX = bS
	bY = g
	bZ = bR
	goto J
M:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	c7 = Fn553(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 30144
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+59132, b+64)
	a = m.M
az:
	bL = 0
	if k == bL {
		goto ay
	}
	H = 0
	goto K
p:
	l = e
	n = ar
	o = c
	p = as
	goto a
O:
	if bx == 0 {
		goto aC
	}
	by = m.G30
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		G = by
		goto g
	}
	bA = m.G30
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	G = bA
g:
	b1 = e
	b2 = G
	b3 = c
	I = i
	goto H
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	H = h
	goto K
A:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c = bj
	e = bk
	goto e
aE:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	k = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bG = 0
	goto M
R:
	t = d
	u = f
	v = 962
	w = g
	x = 0
	goto f
ah:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
	E = ba
	F = ap
	goto z
aG:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a9 {
		E = Q
		F = ao
		goto z
	}
	ba = Q
	ap = ao
	bb = a9
	goto y
x:
	if D < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cL = m.G1
	cM = m.G25
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+122481, b+32)
	a = m.M
	goto R
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 2 {
		goto aG
	}
	D = a4
	goto x
aI:
	an = 0
	a5 = 962
	if D < an {
		t = d
		u = f
		v = a5
		w = g
		x = an
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a6 = m.G1
	if D == 1 {
		goto aJ
	}
	a7 = 30144
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+59132, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 122975
	goto aK
aF:
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q == 0 {
		bG = 1
		goto M
	}
	cT = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn556(m, cT)
	a = m.M
	if cU < 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		c = k
		e = q
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		c = k
		e = q
		goto e
	}
	bi = h
	bj = k
	bk = q
	goto A
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	br = 0
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	ar = 965
	as = br
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	J = c
	y = e
	K = e
	goto D
aM:
	cZ = m.G31
	if i == cZ {
		goto T
	}
	c0 = m.G30
	if i == c0 {
		goto T
	}
	c1 = m.G5
	if i != c1 {
		goto aN
	}
T:
	c2 = m.G31
	bx = base.B2i32(i == c2)
	goto O
aN:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto O
	}
	ar = 966
	as = i
	goto p
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if s == 0 {
		ar = 968
		as = i
		goto p
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[16])))
	R = Fn589(m, s, c6)
	a = m.M
	if R == 0 {
		t = s
		u = e
		v = 968
		w = c
		x = i
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		G = R
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		G = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = R
	goto g
aA:
	bK = 122975
	goto aB
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aI, b, w, aJ, aK, E, aL, aM, aN, F, aO, x, aP, q, G int32
	var H, aQ, aR, aS, I, h, aT, J, aU, K, aV, aW, c, L, N, O int32
	var aX, P, y, aY, Q, aZ, a0, i, a1, R, a2, S, a3, a4, d, T int32
	var U, a5, V, z, a6, W, a7, a8, f, a9, ba, A, B, X, Y, Z int32
	var aa, j, ab, g, ac, bb, bc, l, ad, r, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, C, as, at, au, av, bd, u, aw int32
	var ax, ay, az, n, k, o, aA, aB, s, t, aC, aD, p, v, aE, aF int32
	var e, be, aG, bf, aH int32
	D = 0
	aI = m.G0
	b = aI - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aJ {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aH = D
	}
w:
	m.G0 = b + 32
	return aH
j:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = bf
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aG = m.G1
	Fn2373(m, aG+84081, e, aG+2228)
	a = m.M
	goto c
d:
	v = 759
	if p == 0 {
		e = v
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		e = v
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
f:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		p = t
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
	goto d
b:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if n == 0 {
		p = o
		goto d
	}
	s = n
	t = o
	goto f
x:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		n = j
		k = f
		o = d
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
y:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
e:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		goto c
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = av + 1
	goto c
h:
	aT = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[19])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if K == 0 {
		goto z
	}
	aV = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aV
A:
	if c != 0 {
		goto B
	}
	L = 0
	n = L
	k = h
	o = L
	goto b
v:
	if l2 != 0 {
		goto e
	}
	e = 759
	goto a
u:
	aK = m.G5
	if l2 == aK {
		goto C
	}
	E = 758
	if l2 == 0 {
		e = E
		goto a
	}
	aL = m.G1
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+77816)
	a = m.M
	e = E
	goto a
C:
	F = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aO, x, aP)
	a = m.M
	if q == 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		h = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
	h = q
	goto h
D:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto l
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, H, aR)
	a = m.M
	if aS != 0 {
		goto E
	}
	e = 759
	goto a
l:
	I = Fn2376(m, x)
	a = m.M
	if I != 0 {
		h = I
		goto h
	}
	e = 759
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
z:
	aW = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aW
	goto A
B:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aX = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Q == 0 {
		goto F
	}
	aZ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aZ
G:
	if i != 0 {
		goto H
	}
	s = c
	t = 0
	goto f
F:
	a0 = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = a0
	goto G
H:
	a1 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[21])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if S == 0 {
		goto I
	}
	a3 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = a3
J:
	if d != 0 {
		goto K
	}
	n = c
	k = i
	o = 0
	goto b
I:
	a4 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a4
	goto J
K:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto L
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a7
M:
	if f == 0 {
		s = c
		t = d
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G43
	if a9 == ba {
		goto N
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	if l == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ao = 759
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if ap == 1 {
		goto y
	}
	if ap != 0 {
		e = ao
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
L:
	a8 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a8
	goto M
N:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = A
	ab = b
	g = B
	ac = 3
	goto O
}
func Fn4206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cz, b, cA, J, aL, ag, aM, cB, cC, cD, cE, cF, K, cG, cH int32
	var cI, ah, aN, ai, aO, i, cJ, aj, q, cK, aP, ak, L, cL, cM, cN int32
	var aQ, al, aR, cO, N, e, f, aS, cP, am, cQ, x, aT, aU, cR, cS int32
	var cT, aV, j, cU, cV, y, z, aW, aX, an, ao, aY, aZ, n, r, O int32
	var P, a0, cW, a1, a2, a3, a4, h, a5, a6, cX, cY, t, a7, ap, a8 int32
	var a9, ba, bb, bc, Q, bd, be, bf, bg, bh, bi, R, bj, bk, S, bl int32
	var bm, o, aq, bn, u, bo, v, bp, k, c, bq, cZ, ar, c0, A, br int32
	var bs, c1, c2, c3, bt, d, c4, c5, c6, c7, bu, c8, bv, as, bw, at int32
	var au, bx, by, av, bz, c9, B, bA, aw, ax, bB, da, bC, ay, w, db int32
	var dc, dd, T, az, bD, aA, bE, de, bF, aB, bG, df, bH, C, aC, dg int32
	var U, bI, bJ, dh, di, V, bK, bL, bM, bN, bO, bP, aD, W, dj, aE int32
	var dk, D, bQ, bR, dl, dm, dn, bS, l, do, dp, E, F, bT, bU, aF int32
	var aG, bV, bW, X, p, s, Y, bX, G, bY, bZ, b0, b1, aH, b2, b3 int32
	var aI, b4, b5, aJ, b6, b7, b8, Z, b9, ca, cb, cc, cd, ce, cf, H int32
	var cg, aa, ch, ci, cj, ck, cl, cm, ab, cn, co, ac, cp, cq, ad, cr int32
	var cs, ct, g, ae, cu, cv, af, cw, cx, cy, I int32
	var dq int64
	_, _, _ = cI, cN, di
	aK = 0
	cz = m.G0
	b = cz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	cA = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == aK {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto F
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 122975
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, L+122397, b)
	a = m.M
c:
	cy = m.G1
	Fn3995(m, cy+93431, 91, cy+2258)
	a = m.M
	I = 0
h:
	m.G0 = b + 80
	return I
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
H:
	aS = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	am = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[26])))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cP, am, cQ)
	a = m.M
	if x == 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		j = x
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	j = x
I:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = m.G43
	if cU == cV {
		goto aa
	}
	n = 0
	r = j
	O = aO
	P = -2147483648
i:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	cW = Fn3987(m, r, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	if n == a0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if h == 0 {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a5 + 1
ac:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	t = m.Env.PyObject_VectorcallMethod(m, cY, b+56, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a7 < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
k:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	if t == bb {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = N
	if Q == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		g = t
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		g = t
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi == 0 {
		cf = t
		goto K
	}
	g = t
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		I = g
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		I = g
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		I = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = g
	goto h
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
af:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ag:
	cO = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	N = q
	e = al
	f = cO
	goto H
n:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aO = b + 60
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aj = cJ
ah:
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
		goto ai
	}
	cK = m.G5
	if q != cK {
		goto ae
	}
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aP != 0 {
		aj = aP
		goto ah
	}
	ak = 0
	N = ak
	e = ak
	f = ak
	goto H
F:
	if l2 != 1 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto n
W:
	cD = m.G1
	cE = Fn4207(m, l3, aL, b+56, b+52, l2, J, cD+94073)
	a = m.M
	if cE < 0 {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cF != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 122975
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, K+122397, b+32)
	a = m.M
	goto c
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	cB = m.G1
	cC = Fn4207(m, l3, aL, b+56, b+52, l2, J, cB+94073)
	a = m.M
	if 0 <= cC {
		goto n
	}
	goto G
d:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = N
	if aa == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ct = m.G1
	Fn3995(m, ct+93431, H, ct+2258)
	a = m.M
	g = 0
	goto b
K:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = cf
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	o = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	if o != 0 {
		goto al
	}
	bn = 0
	k = bn
	c = bn
v:
	bq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[25])))
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[28])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ar, c0)
	a = m.M
	if A == 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		d = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = br + 1
	d = A
L:
	if c == d {
		U = 1
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if -1 < c5 {
		goto x
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c6&64 == 0 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < bu {
		goto M
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c8&64 == 0 {
		goto M
	}
	bv = 1
	if c == d {
		B = bv
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if as == 0 {
		goto an
	}
	bw = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if 1 <= bw {
		goto ao
	}
	bA = 0
ap:
	U = bA
w:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if dh == k {
		goto O
	}
	di = m.Env.PyException_SetTraceback(m, o, k)
	a = m.M
O:
	V = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = o
	if V == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		goto y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bL
	if bL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	if U != 0 {
		goto aq
	}
	H = 93
	goto d
Z:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ar
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aU, cS)
	a = m.M
	if cT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aV = Fn3998(m, am)
	a = m.M
	if aV == 0 {
		goto a
	}
	j = aV
	goto I
aa:
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aW + 1
as:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
at:
	an = 1
	ao = b + 56
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		n = z
		r = y
		O = ao
		P = an
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		n = z
		r = y
		O = ao
		P = an
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = z
	r = y
	O = ao
	P = an
	goto i
ab:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bk
	if bk != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
ad:
	ap = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a9 = ap
av:
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto k
au:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8
	goto av
al:
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bo + 1
aw:
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if v == 0 {
		k = 0
		c = u
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		k = v
		c = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bp + 1
	k = v
	c = u
	goto v
am:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto ax
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bs, c2)
	a = m.M
	if c3 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bt = Fn3998(m, ar)
	a = m.M
	if bt != 0 {
		d = bt
		goto L
	}
ay:
	H = 94
	goto d
x:
	dg = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	U = dg
	goto w
M:
	if bu&67108864 == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aw {
		goto az
	}
	aC = 0
P:
	U = aC
	goto w
e:
	bA = B
	goto ap
an:
	av = c
aA:
	if av == 0 {
		goto aB
	}
	bz = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bz != d {
		av = bz
		goto aA
	}
	B = bv
	goto e
ao:
	at = as + 16
	au = bw + -1
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	by = base.B2i32(bx == d)
	if bx == d {
		B = by
		goto e
	}
	if au != 0 {
		at = at + 4
		au = au + -1
		goto aC
	}
	B = by
	goto e
aB:
	c9 = m.G14
	B = base.B2i32(d == c9)
	goto e
az:
	ax = d + 16
	bB = aw
aD:
	da = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c == da {
		goto aE
	}
	bC = bB + -1
	if bC != 0 {
		ax = ax + 4
		bB = bC
		goto aD
	}
	ay = 0
aF:
	w = *(*int32)(unsafe.Add(a, uint32(d+16+ay<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if -1 < dc {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if dd&64 == 0 {
		goto f
	}
	T = 1
	if c == w {
		C = T
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if az == 0 {
		goto aG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bD < 1 {
		goto f
	}
	aA = az + 16
	bE = bD
aH:
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if de == w {
		C = T
		goto g
	}
	bF = bE + -1
	if bF == 0 {
		goto f
	}
	aA = aA + 4
	bE = bF
	goto aH
aE:
	aC = 1
	goto P
g:
	aC = C
	goto P
aI:
	C = 0
	goto g
f:
	bH = ay + 1
	if bH != aw {
		ay = bH
		goto aF
	}
	goto aI
aG:
	aB = c
aJ:
	if aB == 0 {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bG != w {
		aB = bG
		goto aJ
	}
	C = T
	goto g
aK:
	df = m.G14
	if w == df {
		C = T
		goto g
	}
	goto f
aq:
	W = m.G1
	Fn3995(m, W+93431, 93, W+2258)
	a = m.M
	Fn4208(m, i, b+72, b+68, b+76)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	dk = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aE, dk)
	a = m.M
	if D == 0 {
		goto aL
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		l = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ + 1
	l = D
Q:
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dp = m.G43
	if do == dp {
		goto aM
	}
	X = -2147483648
	p = 0
	s = l
	Y = aO
B:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	G = Fn3987(m, s, Y, X)
	a = m.M
	if p == bX {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto C
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if G != 0 {
		goto aN
	}
	H = 95
	goto d
aL:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto S
	}
	dl = m.G11
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bR, dm)
	a = m.M
	if dn != 0 {
		goto aO
	}
	H = 95
	goto d
S:
	bS = Fn3998(m, aE)
	a = m.M
	if bS != 0 {
		l = bS
		goto Q
	}
	H = 95
	goto d
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aM:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bT + 1
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bU + 1
aQ:
	aF = 1
	aG = b + 56
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		X = aF
		p = F
		s = E
		Y = aG
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		X = aF
		p = F
		s = E
		Y = aG
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	X = aF
	p = F
	s = E
	Y = aG
	goto B
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
T:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = N
	if Z == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if f == 0 {
		g = G
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		g = G
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		g = G
		goto b
	}
	cf = G
	goto K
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
	db = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, v+122397, b)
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
	Fn4778(m, bS+100888, 22, bS+2419)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, H+122397, b+32)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[35])))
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
	Fn4778(m, bv+100888, r, bv+2419)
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
	b1 = Fn4864(m, l3, ai, b+64, b+96, l2, u, b0+102489)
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
	bW = Fn4864(m, l3, ai, b+64, b+96, l2, u, bV+102489)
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
	Fn4778(m, bu+100888, 30, bu+2419)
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
	Fn4778(m, bo+100888, 30, bo+2419)
	a = m.M
	j = 0
	goto g
F:
	bl = m.G1
	Fn4778(m, bl+100888, 29, bl+2419)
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
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[36])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[37])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[38])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[39])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[40])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[40])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[41])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[42])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[43])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	dE = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 77718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 30144
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, J+122397, b)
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
	Fn6074(m, cc+77701, 51, cc+1616)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 77718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 30144
	dB = m.G10
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, ab+122397, b+32)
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
	cv = m.Env.Py_EnterRecursiveCall(m, cu+19140)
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
	Fn6074(m, bW+77701, z, bW+1616)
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
	cl = Fn6186(m, l3, aK, b+80, h, b+64, l2, I, ck+77718, 1)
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
	cg = Fn6186(m, l3, aK, b+80, h, b+64, l2, I, cf+77718, 1)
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
	cA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[46])))
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47])))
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
	m.Env.PyErr_SetString(m, cz, cx+55227)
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[48])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[49])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[50])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[51])))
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[52])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[56])))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bg {
		o = ar
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bg + 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[56])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[52])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[52])))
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
	dx = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 4047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 122975
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, X+122397, b)
	a = m.M
b:
	cg = m.G1
	Fn8947(m, cg+4027, 194, cg+918)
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
	Fn8947(m, cc+4027, o, cc+918)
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
	ay = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58])))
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
	ck = Fn9245(m, l3, l1+l2<<2, b+64, ag, b+60, l2, ae, cj+4047, ag)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 4047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 122975
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, V+122397, b+32)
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
	cv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	ah = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[60])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[61])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59])))
	aj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[60])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[62])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[59])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[60])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[64])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[65])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[59])))
	am = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[60])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[66])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[60])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[66])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[60])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[67])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[69])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	cO = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 45012
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 30144
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, L+122397, b+64)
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
	Fn10373(m, bS+44994, 200, bS+1487)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y + 45012
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 30144
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, Y+122397, b+96)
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
	Fn10373(m, bF+44994, g, bF+1487)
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
	b1 = Fn10414(m, l3, aq, b+120, b+136, l2, K, b0+45012)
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
	bW = Fn10414(m, l3, aq, b+120, b+136, l2, K, bV+45012)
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
	cK = m.Env.PyErr_Format(m, cJ, cH+81188, b+32)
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
	cF = m.Env.PyErr_Format(m, cE, cC+81188, b)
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
	cA = m.Env.PyErr_Format(m, cz, cx+11047, b+48)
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
	cv = m.Env.PyErr_Format(m, cu, cs+11047, b+16)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[72])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[73])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[74])))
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[73])))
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
func Fn11183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dj = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 21898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 30144
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+122397, b)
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
	Fn11106(m, b3+21881, 61, b3+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 21898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 30144
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, S+122397, b+32)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[77])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[78])))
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
	a6 = Fn11184(m, f, d)
	a = m.M
	if a6 < a4 {
		g = a5
		goto a
	}
	if a6 == 0 {
		goto V
	}
	cQ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[79])))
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
	cT = Fn11185(m, d, l)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[80])))
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c4 = m.G17
	if c3 == c4 {
		i = L
		goto Z
	}
	bi = Fn11187(m, L, c2)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c8 = m.G17
	if c7 == c8 {
		j = N
		goto aa
	}
	bk = Fn11187(m, N, c6)
	a = m.M
	if bk == 0 {
		r = bj
		s = at
		goto y
	}
	j = bk
aa:
	au = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[83])))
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
	B = Fn11188(m, b+80, 5, dc+dd+38, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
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
	Fn11106(m, bJ+21881, g, bJ+2201)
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
	cd = Fn11177(m, l3, ay, b+80, b+56, l2, I, cc+21898)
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
	b8 = Fn11177(m, l3, ay, b+80, b+56, l2, I, b7+21898)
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
	Fn11106(m, bO+21881, bN, bO+2201)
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
	Fn11106(m, a2+21881, 71, a2+2201)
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
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[78])))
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
	cY = Fn11186(m, cX)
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
	C = Fn11117(m, df, b+76, -2147483647)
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
	Fn11178(m, C)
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
func Fn11269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	c0 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[85])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 70314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30144
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+122397, b)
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
	Fn11106(m, bM+70285, 661, bM+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 70314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, L+122397, b+32)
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
	E = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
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
	Fn11106(m, bC+70285, d, bC+2201)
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
	bV = Fn11177(m, l3, aa, b+64, b+56, l2, C, bU+70314)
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
	bQ = Fn11177(m, l3, aa, b+64, b+56, l2, C, bP+70314)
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
	ao = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[86])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[87])))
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
	az = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[86])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[88])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[89])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[90])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[89])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[91])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[92])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[86])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[93])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[94])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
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
func Fn11292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dl = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 22028
	cE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aM = t + 6181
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
	aO = t + 30144
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, t+122397, b)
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
	Fn11106(m, aT+21999, 863, aT+2201)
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
	Fn11106(m, cc+21999, j, cc+2201)
	a = m.M
	E = 0
	R = h
	S = i
	goto t
l:
	aW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[100])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[101])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[98])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[99])))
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
	cp = Fn11177(m, l3, l1+l2<<2, b+128, b+112, l2, W, co+22028)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 22028
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 122975
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, H+122397, b+80)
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
	aM = t + 7131
	goto U
V:
	aN = 1
	goto W
X:
	aO = t + 122975
	goto Y
y:
	aV = Fn11122(m, ag)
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
	aZ = Fn11122(m, ah)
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
	e = Fn11117(m, z, a8, a9)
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
	bH = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[102])))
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
	dh = Fn11294(m)
	a = m.M
	if dh != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bW = m.G1
	if l != 0 {
		goto aJ
	}
	bX = 30144
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW + bX
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bW+59132, b+64)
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
	c2 = m.Env.PyErr_Format(m, c1, cZ+122481, b+32)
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
	bp = 30144
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + bp
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+59132, b+48)
	a = m.M
	goto f
aQ:
	bp = 122975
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
	c8 = Fn11293(m, c7)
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
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[103])))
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
	bX = 122975
	goto aK
}
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dl = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 22446
	cE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aM = t + 6181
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
	aO = t + 30144
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, t+122397, b)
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
	Fn11106(m, aT+22417, 898, aT+2201)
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
	Fn11106(m, cc+22417, j, cc+2201)
	a = m.M
	E = 0
	R = h
	S = i
	goto t
l:
	aW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[100])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[104])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[98])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[99])))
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
	cp = Fn11177(m, l3, l1+l2<<2, b+128, b+112, l2, W, co+22446)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 22446
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 122975
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, H+122397, b+80)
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
	aM = t + 7131
	goto U
V:
	aN = 1
	goto W
X:
	aO = t + 122975
	goto Y
y:
	aV = Fn11122(m, ag)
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
	aZ = Fn11122(m, ah)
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
	e = Fn11117(m, z, a8, a9)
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
	bH = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[105])))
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
	dh = Fn11294(m)
	a = m.M
	if dh != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bW = m.G1
	if l != 0 {
		goto aJ
	}
	bX = 30144
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW + bX
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bW+59132, b+64)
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
	c2 = m.Env.PyErr_Format(m, c1, cZ+122481, b+32)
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
	bp = 30144
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + bp
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+59132, b+48)
	a = m.M
	goto f
aQ:
	bp = 122975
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
	c8 = Fn11293(m, c7)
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
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[106])))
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
	bX = 122975
	goto aK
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
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	c4 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 49519
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30144
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, x+122397, b)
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
	Fn11698(m, bU+49484, 618, bU+1643)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 49519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, H+122397, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[109])))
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
	Fn11698(m, bL+49484, d, bL+1643)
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
	b3 = Fn11866(m, l3, ae, b+64, Q, b+56, l2, w, b2+49519, Q)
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
	bY = Fn11866(m, l3, ae, b+64, N, b+56, l2, w, bX+49519, N)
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
	ax = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[109])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[110])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[111])))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[112])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[113])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[114])))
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
	br = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[115])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[115])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[116])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[118])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[109])))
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
	cv = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 7674
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30144
	cf = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto O
	}
	aT = j + 6181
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
	ci = m.Env.PyErr_Format(m, ch, j+122397, b)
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
	Fn12445(m, bZ+7570, 198, bZ+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 7674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, C+122397, b+32)
	a = m.M
	goto f
a:
	aV = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[124])))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	as = *(*int32)(unsafe.Add(a, uint32(b)+124))
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[125])))
	if aW < 1 {
		goto J
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cj != 84 {
		goto J
	}
	aX = m.G1
	aY = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[125]))) = aY
	r = *(*int32)(unsafe.Add(a, uint32(aX+979556+aY<<2)+2524))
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
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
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
	b2 = Fn12564(m, l3, l1+l2<<2, b+64, e, b+112, l2, O, b1+7674, 1)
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
	aT = j + 7131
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
	Fn12445(m, bf+7570, 198, bf+854)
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
func Fn12656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	da = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, w+122397, b)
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
	Fn12445(m, bX+6461, 619, bX+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30144
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+122397, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[134])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[135])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ay == 0 {
		goto R
	}
	ck = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	f = ck
S:
	az = 623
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[136])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[135])))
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
	d = 624
a:
	bO = m.G1
	Fn12445(m, bO+6461, d, bO+854)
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
	b6 = Fn12564(m, l3, ae, b+56, S, b+72, l2, v, b5+6504, S)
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
	b1 = Fn12564(m, l3, ae, b+56, P, b+72, l2, v, b0+6504, P)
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
	Fn12582(m, o, b+92, b+88, b+84)
	a = m.M
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[135])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto ag
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	g = cJ
ah:
	a2 = 623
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[136])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[135])))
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
	k = 624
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
	aL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[133])))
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
	d = 625
	goto a
ar:
	cy = m.G5
	cz = m.Env.PyObject_SetAttr(m, c, aL, cy)
	a = m.M
	aN = cz
	goto as
at:
	cA = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[137])))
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
	d = 626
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
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[133])))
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
	k = 625
	goto g
ay:
	cX = m.G5
	cY = m.Env.PyObject_SetAttr(m, c, be, cX)
	a = m.M
	bg = cY
	goto az
aA:
	cZ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[137])))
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
	k = 626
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
	bv = 621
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
	by = 621
	if bx != 0 {
		d = by
		goto a
	}
	bM = p
	bN = by
	goto an
}
func Fn12680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	da = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, w+122397, b)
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
	Fn12445(m, bX+6395, 837, bX+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30144
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+122397, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[134])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[135])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[136])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[135])))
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
	Fn12445(m, bO+6395, d, bO+854)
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
	b6 = Fn12564(m, l3, ae, b+56, S, b+72, l2, v, b5+6504, S)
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
	b1 = Fn12564(m, l3, ae, b+56, P, b+72, l2, v, b0+6504, P)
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
	Fn12582(m, o, b+92, b+88, b+84)
	a = m.M
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[135])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[136])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[135])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[133])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[137])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[133])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[137])))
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
func Fn13709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	c8 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[139])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 71103
	ck = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	if -1 < l2 {
		goto S
	}
	aA = p + 7131
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if -1 < l2 {
		goto U
	}
	aB = p + 30144
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, p+122397, b)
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
	Fn13657(m, aG+71071, 65, aG+1691)
	a = m.M
	J = 0
e:
	m.G0 = b + 96
	return J
t:
	aI = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[141])))
	ae = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[142])))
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
	f = Fn13652(m, A, aQ, aR)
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
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[141])))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[143])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[144])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	n = Fn13652(m, C, bm, bn)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[141])))
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[146])))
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
	e = Fn13652(m, E, bK, bL)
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
	Fn13657(m, bY+71071, t, bY+1691)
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
	ch = Fn13703(m, l3, l1+l2<<2, b+80, b+72, l2, Y, cg+71103)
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
	K = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[140])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[140])))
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
	aA = p + 6181
	goto T
U:
	aB = p + 122975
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
	Fn13657(m, bF+71071, 74, bF+1691)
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
	aL = Fn13659(m, ae)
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
	Fn13657(m, bC+71071, 76, bC+1691)
	a = m.M
	bD = c
	goto H
b:
	bA = m.G1
	Fn13657(m, bA+71071, 75, bA+1691)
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
	be = Fn13659(m, ai)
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
	cK = Fn13711(m)
	a = m.M
	if cK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc + 30144
	cL = m.G25
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bc+59132, b+64)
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
	cH = Fn13710(m, cG, 1)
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
	cB = m.Env.PyErr_Format(m, cA, cy+122481, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3 + 30144
	cC = m.G25
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, a3+59132, b+48)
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
	bv = Fn13659(m, al)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[147])))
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
