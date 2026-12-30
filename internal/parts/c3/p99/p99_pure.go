//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p98"
	"unsafe"
)

func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b9, b, g, Q, R, am, S, ca, cb, an, cc, ao, cd, ap, T int32
	var aq, ce, ar, cf, as, U, at, cg, au, ch, av, V, aw, ci, ax, cj int32
	var ay, W, az, ck, aA, cl, aB, X, aC, cm, aD, cn, aE, Y, aF, co int32
	var aG, cp, aH, Z, aI, cq, aJ, cr, aK, aa, cs, k, ct, cu, cv, l int32
	var aL, aM, n, aN, aO, cw, aP, cx, aQ, ab, aR, cy, aS, cz, aT, ac int32
	var aU, cA, aV, cB, aW, ad, aX, cC, aY, cD, aZ, ae, a0, cE, a1, cF int32
	var a2, af, a3, cG, a4, cH, a5, ag, a6, cI, a7, cJ, a8, ah, a9, cK int32
	var ba, cL, bb, o, p, q, r, s, t, u, v, bc, cM, cN, ai, cO int32
	var h, bd, w, cP, cQ, cR, x, be, bf, y, bg, bh, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, bu, bv int32
	var cS, cT, cU, bw, d, cV, cW, aj, ak, bx, by, bz, bA, c, e, bB int32
	var bC, bD, cX, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, i, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ int32
	var b0, K, b1, b2, L, b3, b4, N, b5, b6, O, b7, b8, j int32
	var P, cY, cZ, c0, c1, c2 int64
	_, _ = cv, cR
	al = 0
	b9 = m.G0
	b = b9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	g = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	if l3 == al {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 71092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 102944
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, w+102398, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bu = m.G1
	Fn2729(m, bu+71066, 1932, bu+2572)
	a = m.M
	j = 0
c:
	m.G0 = b + 160
	return j
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		j = i
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		j = i
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = i
	goto c
a:
	bQ = m.G1
	Fn2729(m, bQ+71066, 1969, bQ+2572)
	a = m.M
	i = 0
	goto A
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G28
	if cV == cW {
		goto G
	}
	c = 0
	e = d
	bB = b + 112 | 4
	bC = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	bD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	f = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	if f == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
J:
	bF = m.Env.PyObject_Vectorcall(m, e, bB, bC, f)
	a = m.M
	if c == 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bF == 0 {
		goto a
	}
	i = bF
	goto A
K:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto L
	}
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bv, cT)
	a = m.M
	if cU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	bw = Fn2745(m, ai)
	a = m.M
	if bw == 0 {
		goto a
	}
	d = bw
	goto v
d:
	bc = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ai, cO)
	a = m.M
	if h == 0 {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		d = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
	d = h
	goto v
y:
	if l2 != 1 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN < 1073741824 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
N:
	cw = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aP {
		goto O
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aP + 1
O:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	ab = aQ
P:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		ac = aR
		goto Q
	}
	cy = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aS {
		goto R
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aS + 1
R:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	ac = aT
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU != 0 {
		ad = aU
		goto S
	}
	cA = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aV {
		goto T
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aV + 1
T:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	ad = aW
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		ae = aX
		goto U
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto V
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	ae = aZ
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 != 0 {
		af = a0
		goto W
	}
	cE = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a1 {
		goto X
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1 + 1
X:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	af = a2
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 != 0 {
		ag = a3
		goto Y
	}
	cG = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a4 {
		goto Z
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a4 + 1
Z:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ag = a5
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		ah = a6
		goto aa
	}
	cI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < a7 {
		goto ab
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7 + 1
ab:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	ah = a8
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 != 0 {
		o = ad
		p = ac
		q = ae
		r = af
		s = ab
		t = ag
		u = ah
		v = a9
		goto d
	}
	cK = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ba {
		goto ac
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba + 1
ac:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	o = ad
	p = ac
	q = ae
	r = af
	s = ab
	t = ag
	u = ah
	v = bb
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
z:
	S = 0
	ca = m.G1
	cb = Fn2834(m, l3, l1+l2<<2, b+112, S, b+64, l2, Q, ca+71092, S)
	a = m.M
	if cb < S {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an != 0 {
		T = an
		goto ad
	}
	cc = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ao {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	T = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		U = aq
		goto af
	}
	ce = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto ag
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	U = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		V = at
		goto ah
	}
	cg = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < au {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	V = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw != 0 {
		W = aw
		goto aj
	}
	ci = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ax {
		goto ak
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	W = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != 0 {
		X = az
		goto al
	}
	ck = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aA {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	X = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		Y = aC
		goto an
	}
	cm = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aD {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Y = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF != 0 {
		Z = aF
		goto ap
	}
	co = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aG {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	Z = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI != 0 {
		aa = aI
		goto ar
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	aa = aK
ar:
	if l2 != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 71092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, k+102398, b+32)
	a = m.M
	goto e
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto z
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO != 0 {
		ab = aO
		goto P
	}
	goto N
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
au:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
av:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	c = ak
	e = aj
	bB = b + 112
	bC = 1
	goto H
I:
	if c == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b9, b, g, Q, R, am, S, ca, cb, an, cc, ao, cd, ap, T int32
	var aq, ce, ar, cf, as, U, at, cg, au, ch, av, V, aw, ci, ax, cj int32
	var ay, W, az, ck, aA, cl, aB, X, aC, cm, aD, cn, aE, Y, aF, co int32
	var aG, cp, aH, Z, aI, cq, aJ, cr, aK, aa, cs, k, ct, cu, cv, l int32
	var aL, aM, n, aN, aO, cw, aP, cx, aQ, ab, aR, cy, aS, cz, aT, ac int32
	var aU, cA, aV, cB, aW, ad, aX, cC, aY, cD, aZ, ae, a0, cE, a1, cF int32
	var a2, af, a3, cG, a4, cH, a5, ag, a6, cI, a7, cJ, a8, ah, a9, cK int32
	var ba, cL, bb, o, p, q, r, s, t, u, v, bc, cM, cN, ai, cO int32
	var h, bd, w, cP, cQ, cR, x, be, bf, y, bg, bh, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, bu, bv int32
	var cS, cT, cU, bw, d, cV, cW, aj, ak, bx, by, bz, bA, c, e, bB int32
	var bC, bD, cX, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, i, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ int32
	var b0, K, b1, b2, L, b3, b4, N, b5, b6, O, b7, b8, j int32
	var P, cY, cZ, c0, c1, c2 int64
	_, _ = cv, cR
	al = 0
	b9 = m.G0
	b = b9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	g = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	if l3 == al {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 70169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 102944
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, w+102398, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bu = m.G1
	Fn2729(m, bu+70143, 3161, bu+2572)
	a = m.M
	j = 0
c:
	m.G0 = b + 160
	return j
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		j = i
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		j = i
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = i
	goto c
a:
	bQ = m.G1
	Fn2729(m, bQ+70143, 3198, bQ+2572)
	a = m.M
	i = 0
	goto A
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G28
	if cV == cW {
		goto G
	}
	c = 0
	e = d
	bB = b + 112 | 4
	bC = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	bD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	f = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
	if f == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE + 1
J:
	bF = m.Env.PyObject_Vectorcall(m, e, bB, bC, f)
	a = m.M
	if c == 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bF == 0 {
		goto a
	}
	i = bF
	goto A
K:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto L
	}
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bv, cT)
	a = m.M
	if cU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	bw = Fn2745(m, ai)
	a = m.M
	if bw == 0 {
		goto a
	}
	d = bw
	goto v
d:
	bc = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ai, cO)
	a = m.M
	if h == 0 {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		d = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
	d = h
	goto v
y:
	if l2 != 1 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN < 1073741824 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
N:
	cw = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aP {
		goto O
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aP + 1
O:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	ab = aQ
P:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		ac = aR
		goto Q
	}
	cy = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aS {
		goto R
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aS + 1
R:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	ac = aT
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU != 0 {
		ad = aU
		goto S
	}
	cA = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aV {
		goto T
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aV + 1
T:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	ad = aW
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		ae = aX
		goto U
	}
	cC = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aY {
		goto V
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aY + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	ae = aZ
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 != 0 {
		af = a0
		goto W
	}
	cE = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a1 {
		goto X
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1 + 1
X:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	af = a2
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 != 0 {
		ag = a3
		goto Y
	}
	cG = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a4 {
		goto Z
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a4 + 1
Z:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ag = a5
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		ah = a6
		goto aa
	}
	cI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < a7 {
		goto ab
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7 + 1
ab:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	ah = a8
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 != 0 {
		o = ad
		p = ac
		q = ae
		r = af
		s = ab
		t = ag
		u = ah
		v = a9
		goto d
	}
	cK = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ba {
		goto ac
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba + 1
ac:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	o = ad
	p = ac
	q = ae
	r = af
	s = ab
	t = ag
	u = ah
	v = bb
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
z:
	S = 0
	ca = m.G1
	cb = Fn2834(m, l3, l1+l2<<2, b+112, S, b+64, l2, Q, ca+70169, S)
	a = m.M
	if cb < S {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an != 0 {
		T = an
		goto ad
	}
	cc = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ao {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	T = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		U = aq
		goto af
	}
	ce = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto ag
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	U = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		V = at
		goto ah
	}
	cg = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < au {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	V = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw != 0 {
		W = aw
		goto aj
	}
	ci = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ax {
		goto ak
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	W = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != 0 {
		X = az
		goto al
	}
	ck = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aA {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	X = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		Y = aC
		goto an
	}
	cm = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aD {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Y = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF != 0 {
		Z = aF
		goto ap
	}
	co = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aG {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	Z = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI != 0 {
		aa = aI
		goto ar
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	aa = aK
ar:
	if l2 != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != 0 {
		o = V
		p = U
		q = W
		r = X
		s = T
		t = Y
		u = Z
		v = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, k+102398, b+32)
	a = m.M
	goto e
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto z
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO != 0 {
		ab = aO
		goto P
	}
	goto N
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
au:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
av:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	c = ak
	e = aj
	bB = b + 112
	bC = 1
	goto H
I:
	if c == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dh = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 102944
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, N+102398, b)
	a = m.M
b:
	bU = m.G1
	Fn2729(m, bU+83399, 5084, bU+2572)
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
	Fn2729(m, bL+83399, j, bL+2572)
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
	aC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[18])))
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
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aA, b8)
	a = m.M
	if b9 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aB = Fn2745(m, ad)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[7])))
	ad = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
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
	bY = Fn2834(m, l3, l1+l2<<2, b+80, ac, b+60, l2, aa, bX+83425, ac)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 102944
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, K+102398, b+32)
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
	cf = m.G28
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
	d = Fn2731(m, D, aK, aL, aM)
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
	ch = m.G11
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
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = Fn2972(m, b+80, 3, db+42, bo<<25>>31+int32(uint32(bo)>>2)&7)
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
	G = Fn2731(m, dd, b+68, -2147483647, an)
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
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[21])))
	e = Fn2723(m, cv, P, P)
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
	ci = m.G25
	if ai != ci {
		goto af
	}
	cj = m.G25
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
	cm = m.G22
	if ai == cm {
		cn = m.G22
		co = *(*int32)(unsafe.Add(a, uint32(cn)+44))
		cp = m.T0[co].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		O = cp
		goto z
	}
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[22])))
	cs = m.Env.PyObject_Format(m, c, cr)
	a = m.M
	O = cs
	goto z
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G11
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
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[23])))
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
	cx = m.G25
	if aj != cx {
		goto al
	}
	cy = m.G25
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
	cB = m.G22
	if aj == cB {
		cC = m.G22
		cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
		cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cE
		goto D
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[22])))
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
	cM = m.G11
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
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[26])))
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
	E = Fn2972(m, b+80, 5, c2+c3+33, a0<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(a0)>>(uint(a3)%32))&a4|(aZ<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(aZ)>>(uint(a3)%32))&a4))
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
	cN = m.G25
	if ak != cN {
		goto ap
	}
	cO = m.G25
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
	cR = m.G22
	if ak == cR {
		cS = m.G22
		cT = *(*int32)(unsafe.Add(a, uint32(cS)+44))
		cU = m.T0[cT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		R = cU
		goto F
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[22])))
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
	c4 = m.G45
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	ba = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c6
	r = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[28])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[29])))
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
	Fn2778(m, G, X, X)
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
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bJ, b, bK, S, T, ao, bL, bM, t, F, bN, bO, bP, G, ap int32
	var c, aq, bQ, ar, bR, as, bS, H, bT, bU, bV, at, au, bW, y, U int32
	var av, aw, ax, bX, bY, ay, bZ, az, b0, b1, u, aA, aB, aC, b2, aD int32
	var b3, aE, b4, b5, j, f, aF, aG, aH, b6, b7, b8, b9, ca, aI, cb int32
	var cc, aJ, aK, aL, I, g, aM, aN, aO, cd, ce, cf, cg, ch, aP, ci int32
	var V, aQ, W, aR, cj, aS, aT, ck, aU, cl, aV, cm, cn, v, aW, aX int32
	var aY, aZ, co, a0, a1, cp, k, h, J, a2, K, a3, X, a4, cq, cr int32
	var cs, ct, cu, cv, cw, Y, cx, cy, a5, a6, a7, cz, Z, cA, cB, aa int32
	var a8, cC, cD, ab, w, ac, a9, ba, d, bb, cE, bc, cF, bd, cG, cH int32
	var z, x, be, cI, bf, cJ, bg, cK, cL, e, ad, bh, bi, ae, cM, bj int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, L, bk, bl, cY, bm int32
	var cZ, bn, c0, c1, l, af, c2, N, c3, c4, c5, bo, n, bp, bq, c6 int32
	var c7, c8, i, br, ag, c9, ah, da, db, bs, bt, dc, dd, de, ai, aj int32
	var ak, al, bu, bv, am, bw, bx, by, bz, bA, bB, o, bC, A, B, O int32
	var P, Q, p, q, r, s, df, bD, C, D, bE, bF, R, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _ = bP, bV, ca
	an = 0
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bK = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	if l3 == an {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto d
	}
	if S == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 102944
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, H+102398, b+16)
	a = m.M
d:
	bI = m.G1
	Fn3161(m, bI+86083, 384, bI+811)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
n:
	U = 385
	av = 0
	if y == av {
		o = U
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bX = m.G5
	if y == bX {
		goto p
	}
	bY = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[31])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if az == 0 {
		goto G
	}
	b0 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	u = b0
H:
	if u == 0 {
		o = U
		goto a
	}
	aA = m.Env.PyObject_Size(m, u)
	a = m.M
	if aA == -1 {
		A = u
		B = U
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if aA < 98 {
		goto p
	}
	b2 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[31])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aE == 0 {
		goto I
	}
	b4 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	j = b4
J:
	f = 388
	if j == 0 {
		o = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	if aG == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 0 {
		goto L
	}
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, b7+60018, b)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	O = j
	P = f
	Q = aI
i:
	p = 0
	q = O
	r = P
	s = Q
c:
	Fn3129(m, q)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3129(m, df)
	a = m.M
	Fn3129(m, s)
	a = m.M
	bD = m.G1
	Fn3161(m, bD+86083, r, bD+811)
	a = m.M
	C = p
	D = av
M:
	if C == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		E = D
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		E = D
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		E = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = D
	goto f
N:
	bW = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	y = bW
	goto n
O:
	if t == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
k:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[31])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == aq {
		goto N
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	y = bS
	goto n
l:
	if l2 != 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = G
	goto k
m:
	bL = m.G1
	bM = Fn3268(m, l3, l1+l2<<2, b+80, b+76, l2, S, bL+86199)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		c = t
		goto k
	}
	if t != 0 {
		c = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 102944
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, F+102398, b+48)
	a = m.M
	goto d
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto m
e:
	O = A
	P = B
	Q = 0
	goto i
a:
	bC = 0
	O = bC
	P = o
	Q = bC
	goto i
g:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	cE = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[32])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bd == bb {
		goto R
	}
	cG = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	z = cG
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	x = 392
	be = 0
	if z != 0 {
		goto T
	}
	p = d
	q = 0
	r = x
	s = be
	goto c
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	cp = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[33])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J != 0 {
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2 < 1073741824 {
		X = k
		a4 = a2
		goto t
	}
	w = k
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a9 {
		d = w
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba
	if ba != 0 {
		d = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = w
	goto g
p:
	ck = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[31])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aV == 0 {
		goto V
	}
	cm = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	v = cm
W:
	aW = 390
	if v == 0 {
		o = aW
		goto a
	}
	aX = m.Env.PyObject_Repr(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	if aX == 0 {
		A = v
		B = aW
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = co
	goto g
G:
	b1 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	u = b1
	goto H
I:
	b5 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	j = b5
	goto J
L:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[34])))
	aJ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	if aJ == 0 {
		A = j
		B = f
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = m.Env.PyObject_Repr(m, I)
	a = m.M
	if g == 0 {
		o = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	cd = m.G5
	if g == cd {
		ce = m.G1
		cf = m.G15
		cg = *(*int32)(unsafe.Add(a, uint32(cf)))
		m.Env.PyErr_SetString(m, cg, ce+59626)
		a = m.M
		ch = m.G5
		O = ch
		P = f
		Q = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 < aP {
		goto X
	}
	ci = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[35])))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aQ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto r
X:
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if W&32 == 0 {
		goto Z
	}
	if W&64 != 0 {
		goto aa
	}
	aR = 28
ab:
	aS = g + aR
ac:
	aT = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(W)>>2)&7, aS, aP+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	if aT != 0 {
		goto r
	}
	A = g
	B = f
	goto e
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aS = cj
	goto ac
aa:
	aR = 20
	goto ab
V:
	cn = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	v = cn
	goto W
ad:
	if J <= K^2147483647 {
		goto ae
	}
	cq = m.G1
	cr = m.G32
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.Env.PyErr_SetString(m, cs, cq+11322)
	a = m.M
	o = f
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
	w = X
	goto h
U:
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if K != 0 {
		goto ad
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a3 {
		w = h
		goto h
	}
	X = h
	a4 = a3
	goto t
ae:
	if h == k {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct != 1 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cu != -1 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = m.G11
	if cv != cw {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Y&3 != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cy = m.G11
	if cx != cy {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a6 = 2
	a7 = 7
	if uint32(int32(uint32(Y)>>(uint(a6)%32))&a7) < uint32(int32(uint32(a5)>>(uint(a6)%32))&a7) {
		goto b
	}
	if Y&64 == 0 {
		goto af
	}
	if a5&64 == 0 {
		goto b
	}
af:
	cz = m.Env.PyUnicode_Resize(m, b+108, K+J)
	a = m.M
	if cz != 0 {
		o = f
		goto a
	}
	Z = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cB = m.Env.PyUnicode_CopyCharacters(m, cA, J, k, Z, K)
	a = m.M
	if cB < Z {
		A = Z
		B = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		w = aa
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = cC
ag:
	if ab == 0 {
		o = f
		goto a
	}
	w = ab
	goto h
b:
	cD = m.Env.PyUnicode_Concat(m, h, k)
	a = m.M
	ab = cD
	goto ag
R:
	cH = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	z = cH
	goto S
T:
	cI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bg == 0 {
		goto ah
	}
	cK = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, z, bf)
	a = m.M
	e = cK
ai:
	if e != 0 {
		goto aj
	}
	p = d
	q = 0
	r = x
	s = be
	goto c
ah:
	cL = m.Env.PyObject_GetAttr(m, z, bf)
	a = m.M
	e = cL
	goto ai
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G11
	if ae != cM {
		goto ak
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
am:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[37])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bn == 0 {
		goto an
	}
	c0 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	l = c0
ao:
	af = 0
	if l != 0 {
		goto ap
	}
	p = d
	q = 0
	r = x
	s = af
	goto c
ak:
	cN = m.G25
	if ae != cN {
		goto aq
	}
	cO = m.G25
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = cQ
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto am
	}
	p = d
	q = e
	r = x
	s = 0
	goto c
aq:
	cR = m.G22
	if ae == cR {
		cS = m.G22
		cT = *(*int32)(unsafe.Add(a, uint32(cS)+44))
		cU = m.T0[cT].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		L = cU
		goto z
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[35])))
	cX = m.Env.PyObject_Format(m, e, cW)
	a = m.M
	L = cX
	goto z
an:
	c1 = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	l = c1
	goto ao
ap:
	c2 = m.G1
	N = m.Env.PyObject_Repr(m, l)
	a = m.M
	if N == 0 {
		p = d
		q = l
		r = x
		s = af
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[35])))
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c5 = m.G11
	if c4 == c5 {
		n = N
		goto ar
	}
	bo = Fn3308(m, N, c3)
	a = m.M
	if bo == 0 {
		p = d
		q = l
		r = x
		s = af
		goto c
	}
	n = bo
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	c6 = m.G5
	if d != c6 {
		i = d
		goto as
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[38])))
	i = c8
as:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
at:
	ag = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	da = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	bt = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	de = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = 25
	aj = 31
	ak = 2
	al = 7
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = Fn3309(m, b+80, 6, dc+dd+de+21, bt<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(bt)>>(uint(ak)%32))&al|(bs<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(bs)>>(uint(ak)%32))&al)|(bu<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(bu)>>(uint(ak)%32))&al))
	a = m.M
	if bv == 0 {
		p = d
		q = i
		r = x
		s = n
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto D
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	C = d
	D = bv
	goto M
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bx, b, aj, y, ak, O, al, P, am, Q, an, by, bz, R, ao int32
	var S, ap, T, aq, z, bA, bB, bC, bD, bE, ar, as, U, V, bF, W int32
	var X, n, o, bG, bH, bI, bJ, at, bK, au, av, Y, d, bL, aw, ax int32
	var bM, bN, bO, bP, bQ, bR, ay, bS, bT, az, bU, bV, bW, A, i, bX int32
	var aA, B, aB, C, aC, aD, aE, aF, bY, bZ, b0, b1, aG, b2, b3, e int32
	var g, aH, b4, b5, b6, Z, b7, aI, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, q, h, aJ, ck, cl, cm, aK, r, aL, aM, cn, co int32
	var aa, ab, aN, aO, aP, aQ, aR, s, ac, aS, t, aT, aU, aV, aW, D int32
	var aX, aY, aZ, f, a0, cp, cq, cr, a1, a2, ad, cs, a3, ae, ct, u int32
	var cu, v, a4, a5, cv, cw, E, a6, a7, a8, a9, ba, bb, cx, bc, cy int32
	var cz, bd, cA, cB, cC, cD, cE, af, ag, j, p, k, be, bf, bg, bh int32
	var c, bi, ah, bj, F, G, bk, bl, l, H, bm, bn, I, bo, bp, w int32
	var J, cF, cG, cH, K, bq, br, L, bs, bt, N, bu, bv, bw, x int32
	var cI, cJ int64
	_, _, _, _, _, _, _, _ = bC, bO, bW, b0, b6, cr, cE, cH
	ai = 0
	bx = m.G0
	b = bx - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	aj = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	if l3 == ai {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto o
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z + 67721
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 21592
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+102398, b+96)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if L == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if N == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bw = m.G1
	Fn3161(m, bw+67674, 1999, bw+811)
	a = m.M
	x = 0
e:
	m.G0 = b + 208
	return x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if K == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J + 67721
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J + 21592
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, J+102398, b+128)
	a = m.M
	goto c
J:
	w = o + 2
	goto b
K:
	w = o + 3
	goto b
L:
	w = l2 + V
	goto b
f:
	bK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+192))
	av = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[44])))
	if bL == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aw != 0 {
		goto M
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 31314
	bM = m.G18
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, ax+55644, b+80)
	a = m.M
	c = 2001
a:
	bi = m.G1
	Fn3161(m, bi+67674, c, bi+811)
	a = m.M
	ah = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bj == ah {
		l = ah
		goto j
	}
	F = ah
	G = bj
N:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		l = F
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		l = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = F
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if H == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if I == 0 {
		x = l
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		x = l
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = l
	goto e
s:
	ar = 3
	as = l2 & ar
	if as == ar {
		X = l2
		goto O
	}
	U = b + 184 + l2<<2
	V = 0
P:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if bF == 0 {
		goto L
	}
	W = V + 1
	if as^W != 3 {
		U = U + 4
		V = W
		goto P
	}
	X = l2 + W
O:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 184 + X<<2
	o = X
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if bG == 0 {
		w = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bH != 0 {
		goto R
	}
	w = o + 1
	goto b
G:
	bD = m.G1
	bE = Fn3268(m, l3, ak, b+160, b+184, l2, y, bD+67721)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto s
o:
	if l2 != 3 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = T
	goto f
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	by = m.G1
	bz = Fn3268(m, l3, ak, b+160, b+184, l2, y, by+67721)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = O
	goto q
R:
	bI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bI == 0 {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bJ == 0 {
		goto K
	}
	at = o + 4
	if at != 3 {
		n = n + 16
		o = at
		goto Q
	}
	goto f
r:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bS != 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bT != 0 {
		goto Y
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 47069
	bU = m.G18
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, az+55644, b)
	a = m.M
	c = 2003
	goto a
M:
	bP = m.G5
	if aw != bP {
		goto r
	}
	bQ = m.G44
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ay = 0
	Fn3198(m, bR, ay, ay)
	a = m.M
	c = 2001
	goto a
g:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if k == 0 {
		c = j
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		c = j
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = j
	goto a
l:
	j = af
	p = ag
	k = 0
	goto g
v:
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = m.G1
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+60018, b+48)
	a = m.M
	af = 2006
	ag = f
	goto l
Z:
	if 1073741823 < B {
		c = A
		goto a
	}
	bd = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = A
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if f != 0 {
		goto aa
	}
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 31314
	cp = m.G18
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, a0+55644, b+32)
	a = m.M
	c = 2006
	goto a
Y:
	A = 2003
	i = Fn3360(m, au, av)
	a = m.M
	if i == 0 {
		c = A
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = Fn3282(m, bX, i, 1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA == 0 {
		goto Z
	}
	if 1073741823 < B {
		goto w
	}
	aB = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	if C == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aE == 0 {
		aF = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF + 47065
		bY = m.G18
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
		b0 = m.Env.PyErr_Format(m, bZ, aF+55644, b+16)
		a = m.M
		c = 2004
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = Fn3330(m, b1, aE)
	a = m.M
	if !(0 <= aG) {
		c = 2004
		goto a
	}
	if aG == 0 {
		goto t
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[45])))
	e = Fn3143(m, b3)
	a = m.M
	if e == 0 {
		c = 2005
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if g == 0 {
		aH = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 47065
		b4 = m.G18
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
		b6 = m.Env.PyErr_Format(m, b5, aH+55644, b+64)
		a = m.M
		af = 2005
		ag = e
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G11
	if Z != b7 {
		goto ab
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		h = g
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	q = b8
n:
	if q != 0 {
		h = q
		goto x
	}
	af = 2005
	ag = e
	goto l
x:
	aJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = Fn3309(m, b+160, 3, cm+38, aK<<25>>31+int32(uint32(aK)>>2)&7)
	a = m.M
	if r != 0 {
		goto ac
	}
	j = 2005
	p = e
	k = h
	goto g
ab:
	b9 = m.G25
	if Z == b9 {
		ca = m.G25
		cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
		cc = m.T0[cb].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		q = cc
		goto n
	}
	cd = m.G22
	if Z == cd {
		ce = m.G22
		cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
		cg = m.T0[cf].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		q = cg
		goto n
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[35])))
	cj = m.Env.PyObject_Format(m, g, ci)
	a = m.M
	q = cj
	goto n
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = m.G28
	if cn == co {
		goto ad
	}
	aR = b + 204
	s = e
	ac = 0
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	t = Fn3151(m, s, aR, aS, 0)
	a = m.M
	Fn3129(m, ac)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	D = 2005
	if t == 0 {
		c = D
		goto a
	}
	aX = 0
	Fn3198(m, t, aX, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		c = D
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = D
	goto a
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
af:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aR = b + 200
	s = aa
	ac = ab
	aS = 2
	goto ae
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if ad == 0 {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if cs == 0 {
		goto v
	}
	a3 = 2006
	ae = 0
	ct = m.G5
	u = m.Env.PySlice_New(m, av, au, ct)
	a = m.M
	if u == ae {
		j = a3
		p = f
		k = ae
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	v = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, Y, u)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if v == 0 {
		j = a3
		p = f
		k = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	E = m.Env.PyObject_VectorcallMethod(m, cw, b+200, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if E == 0 {
		c = 2006
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	cx = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bc {
		goto ai
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = bc + 1
ai:
	cz = m.G5
	F = cz
	G = Y
	goto N
}
func Fn3443(m *base.Module) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	N = Fn3460(m, b+124, b+128, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	O = Fn3460(m, b+120, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))) = O
	if O == 0 {
		goto a
	}
	t = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	P = Fn3460(m, b+116, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	Q = Fn3460(m, b+112, b+128, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	R = Fn3460(m, b+108, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72]))) = R
	if R == 0 {
		goto a
	}
	w = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	S = Fn3460(m, b+104, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	T = Fn3460(m, b+100, b+128, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	U = Fn3460(m, b+96, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	V = Fn3460(m, b+92, b+128, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	W = Fn3460(m, b+88, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	X = Fn3460(m, b+84, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102]))) = X
	if X == 0 {
		goto a
	}
	l = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	Y = Fn3460(m, b+80, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	Z = Fn3460(m, b+76, b+128, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	aa = Fn3460(m, b+72, b+128, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = aa
	if aa == 0 {
		goto a
	}
	z = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	ab = Fn3460(m, b+68, b+128, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[118]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	ac = Fn3460(m, b+64, b+128, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121]))) = ac
	if ac == 0 {
		goto a
	}
	A = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	ad = Fn3460(m, b+60, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	ae = Fn3460(m, b+56, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126]))) = ae
	if ae == 0 {
		goto a
	}
	B = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	ck = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128])))
	af = Fn3460(m, b+52, b+128, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[129]))) = af
	if af == 0 {
		goto a
	}
	q = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	ag = Fn3460(m, b+48, b+128, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))) = ag
	if ag == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	ah = Fn3460(m, b+44, b+128, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133]))) = ah
	if ah == 0 {
		goto a
	}
	r = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	ai = Fn3460(m, b+40, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135]))) = ai
	if ai == 0 {
		goto a
	}
	D = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	aj = Fn3460(m, b+36, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[138]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	cL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	cM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	ak = Fn3460(m, b+32, b+128, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141]))) = ak
	if ak == 0 {
		goto a
	}
	f = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	al = Fn3460(m, b+28, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))) = al
	if al == 0 {
		goto a
	}
	g = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	am = Fn3460(m, b+24, b+128, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))) = am
	if am == 0 {
		goto a
	}
	s = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	an = Fn3460(m, b+20, b+128, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149]))) = an
	if an == 0 {
		goto a
	}
	F = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	ao = Fn3460(m, b+16, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[151]))) = ao
	if ao == 0 {
		goto a
	}
	G = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	dg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	dh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	ap = Fn3460(m, b+12, b+128, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154]))) = ap
	if ap == 0 {
		goto a
	}
	H = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	dl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[66])))
	dm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	aq = Fn3460(m, b+8, b+128, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157]))) = aq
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
func Fn3902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	cR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 13766
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21592
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, G+102398, b)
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
	Fn3701(m, bD+13746, 910, bD+2189)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 13766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21592
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, R+102398, b+32)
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[160])))
	aA = Fn3834(m, e, bX)
	a = m.M
	if az <= aA {
		goto M
	}
	u = 912
b:
	bu = m.G1
	Fn3701(m, bu+13746, u, bu+2189)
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
	bQ = Fn3786(m, l3, an, b+56, b+72, l2, F, bP+13766, at)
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
	bL = Fn3786(m, l3, an, b+56, b+72, l2, F, bK+13766, aq)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	H = 913
	b0 = m.G35
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	v = Fn3687(m, b1, b+60, -2147483647)
	a = m.M
	if v == aB {
		u = H
		goto b
	}
	ab = 0
	Fn3734(m, v, ab, ab, ab)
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
	b2 = m.G25
	b3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[162])))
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
	ce = m.G25
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[163])))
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
	co = m.G25
	aS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aS {
		goto ab
	}
	cp = m.G25
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS + 1
ab:
	aT = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[164])))
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[165])))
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
	cy = m.G28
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
	z = Fn3687(m, y, a1, a2)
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
	cz = m.G25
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
	Fn3701(m, bp+13746, N, bp+2189)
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
	b9 = m.G22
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
	b5 = m.G25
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
	ch = m.G25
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
	cs = m.G17
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.G25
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
	cw = m.G25
	aW = Fn3704(m, ag)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[166])))
	a7 = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	s = m.Env.PyObject_VectorcallMethod(m, cB, b+56, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		goto C
	}
	cC = m.G25
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = a9
	if a9 != 0 {
		goto C
	}
	cD = m.G25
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
	Fn3701(m, bk+13746, B, bk+2189)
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
	Fn3701(m, bm+13746, 916, bm+2189)
	a = m.M
	goto ay
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G25
	cF = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[163])))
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
	k = Fn3828(m, h, e)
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
	cL = m.G22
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
	cH = m.G25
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
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, af, bC, D, ag, Q, ah, R, ai, bD, aj, bE, S, ak, T int32
	var al, E, bF, bG, bH, bI, am, bJ, an, U, V, ao, bK, ap, aq, W int32
	var q, r, bL, bM, bN, bO, ar, as, bP, X, bQ, Y, bR, t, at, au int32
	var bS, bT, bU, av, i, bV, aw, bW, ax, bX, bY, g, F, ay, az, bZ int32
	var b0, d, aA, Z, aB, aC, aD, u, b1, b2, b3, b4, aE, aF, aG, aH int32
	var o, aI, aJ, b5, aa, b6, v, aK, aL, b7, b8, b9, aM, j, ca, aN int32
	var cb, aO, cc, cd, n, G, aP, ce, cf, ab, ac, aQ, aR, aS, aT, w int32
	var aU, s, aV, aW, e, aX, aY, aZ, a0, cg, ch, ci, cj, a1, a2, a3 int32
	var a4, p, a5, a6, ck, ad, cl, x, a7, a8, cm, cn, co, a9, k, cp int32
	var ba, cq, bb, cr, cs, h, H, bc, bd, ct, cu, l, be, ae, bf, bg int32
	var bh, cv, cw, cx, cy, bi, y, z, bj, bk, bl, bm, I, J, c, bn int32
	var bo, bp, bq, cz, cA, A, br, f, K, bs, bt, L, bu, bv, B, N int32
	var cB, cC, cD, O, bw, bx, P, by, bz, bA, C int32
	var cE int64
	_, _ = bH, cD
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto o
	}
	ag = l1 + l2<<2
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 43963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21592
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+102398, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bA = m.G1
	Fn4423(m, bA+43956, 1556, bA+2220)
	a = m.M
	C = 0
f:
	m.G0 = b + 80
	return C
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 43963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 21592
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, N+102398, b+32)
	a = m.M
	goto d
L:
	B = q + 2
	goto c
M:
	B = q + 3
	goto c
g:
	as = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[169])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[170])))
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, Y, bR)
	a = m.M
	if t == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		i = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
	i = t
q:
	bV = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[171])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ax == 0 {
		goto O
	}
	bX = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, i, aw)
	a = m.M
	g = bX
P:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < F {
		goto r
	}
	ay = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto j
	}
	Z = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		aC = Z
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB
S:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	u = 1557
	if d == 0 {
		c = u
		goto a
	}
	b1 = m.G23
	if d == b1 {
		goto s
	}
	b2 = m.G24
	if d == b2 {
		goto s
	}
	b3 = m.G5
	if d != b3 {
		goto T
	}
s:
	b4 = m.G23
	aH = base.B2i32(d == b4)
U:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH == 0 {
		goto V
	}
	if 1073741823 < o {
		goto t
	}
	aI = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aJ = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[169])))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[170])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b5, aa, b6)
	a = m.M
	if v == 0 {
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	j = v
u:
	ca = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[173])))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aO == 0 {
		goto X
	}
	cc = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, j, aN)
	a = m.M
	n = cc
Y:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto Z
	}
	if 1073741823 < G {
		goto v
	}
	aP = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cf = m.G28
	if ce == cf {
		goto aa
	}
	w = n
	aU = b + 68
	s = 0
	aV = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aW = 0
	e = Fn4448(m, w, aU, aV, aW)
	a = m.M
	if s == aW {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if e == 0 {
		c = u
		goto a
	}
	cg = m.G23
	if e == cg {
		goto x
	}
	ch = m.G24
	if e == ch {
		goto x
	}
	ci = m.G5
	if e != ci {
		goto ac
	}
x:
	cj = m.G23
	a4 = base.B2i32(e == cj)
ad:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		goto ae
	}
	if 1073741823 < p {
		goto y
	}
	a5 = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	a6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[169])))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[170])))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ad, cl)
	a = m.M
	if x == 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		k = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a7 + 1
	k = x
z:
	cp = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[171])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if bb == 0 {
		goto ag
	}
	cr = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, k, ba)
	a = m.M
	h = cr
ah:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < H {
		goto A
	}
	bc = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto l
	}
	ae = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		bg = ae
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf
ak:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if l != 0 {
		goto al
	}
	c = 1558
a:
	bn = m.G1
	Fn4423(m, bn+43956, c, bn+2220)
	a = m.M
	f = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		C = f
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		C = f
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		C = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = f
	goto f
B:
	an = (2 - l2) & 3
	if an == 0 {
		W = l2
		goto am
	}
	U = l2
	V = b + 56 + l2<<2
	ao = an
an:
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if bK == 0 {
		B = U
		goto c
	}
	ap = U + 1
	aq = ao + -1
	if aq != 0 {
		U = ap
		V = V + 4
		ao = aq
		goto an
	}
	W = ap
am:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = W
	r = b + 56 + W<<2
ao:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if bL == 0 {
		B = q
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bM != 0 {
		goto ap
	}
	B = q + 1
	goto c
I:
	bI = m.G1
	am = 0
	bJ = Fn4566(m, l3, ag, b+64, b+56, l2, D, bI+43963, am)
	a = m.M
	if bJ < am {
		goto d
	}
	goto B
o:
	if l2 != 2 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto g
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bD = m.G1
	aj = 0
	bE = Fn4566(m, l3, ag, b+64, b+56, l2, D, bD+43963, aj)
	a = m.M
	if bE < aj {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto p
ap:
	bN = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bN == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bO == 0 {
		goto M
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto ao
	}
	goto g
C:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cz = m.G23
	cA = m.G24
	if bo != 0 {
		goto au
	}
	A = cz
av:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = br + 1
	f = A
	goto b
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto E
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, au, bT)
	a = m.M
	if bU != 0 {
		goto aw
	}
	c = 1557
	goto a
E:
	av = Fn4447(m, Y)
	a = m.M
	if av != 0 {
		i = av
		goto q
	}
	c = 1557
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	bY = m.Env.PyObject_GetAttr(m, i, aw)
	a = m.M
	g = bY
	goto P
h:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = I
	goto a
ai:
	if H <= 1073741823 {
		goto ax
	}
	c = 1558
	goto a
n:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		c = y
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk == 0 {
		I = y
		J = z
		goto h
	}
	c = y
	goto a
Q:
	if F <= 1073741823 {
		goto ay
	}
	c = 1557
	goto a
T:
	aE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aE {
		aH = aE
		goto U
	}
	y = 1557
	z = d
	goto n
ay:
	aF = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	aG = 1557
	if aF == 0 {
		I = aG
		J = i
		goto h
	}
	c = aG
	goto a
V:
	if 1073741823 < o {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto b
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto az
	}
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aL, b8)
	a = m.M
	if b9 == 0 {
		c = u
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aM = Fn4447(m, aa)
	a = m.M
	if aM != 0 {
		j = aM
		goto u
	}
	c = u
	goto a
X:
	cd = m.Env.PyObject_GetAttr(m, j, aN)
	a = m.M
	n = cd
	goto Y
Z:
	if 1073741823 < G {
		c = u
		goto a
	}
	a2 = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	a3 = 1557
	if a2 == 0 {
		I = a3
		J = j
		goto h
	}
	c = a3
	goto a
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	w = ab
	aU = b + 64
	s = ac
	aV = 3
	goto ab
ac:
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a1 {
		a4 = a1
		goto ad
	}
	y = 1557
	z = e
	goto n
ae:
	if 1073741823 < p {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto b
af:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto G
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co != 0 {
		goto aC
	}
	c = 1558
	goto a
G:
	a9 = Fn4447(m, ad)
	a = m.M
	if a9 != 0 {
		k = a9
		goto z
	}
	c = 1558
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ag:
	cs = m.Env.PyObject_GetAttr(m, k, ba)
	a = m.M
	h = cs
	goto ah
al:
	cv = m.G23
	if l == cv {
		goto H
	}
	cw = m.G24
	if l == cw {
		goto H
	}
	cx = m.G5
	if l != cx {
		goto aD
	}
H:
	cy = m.G23
	bo = base.B2i32(l == cy)
	goto C
aD:
	bi = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bi {
		bo = bi
		goto C
	}
	y = 1558
	z = l
	goto n
ax:
	bl = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	bm = 1558
	if bl != 0 {
		c = bm
		goto a
	}
	I = bm
	J = k
	goto h
au:
	A = cA
	goto av
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6414(m, l0)
	a = m.M
	goto h
a:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dj == 0 {
		goto c
	}
	b7 = m.G1
	Fn6520(m)
	a = m.M
	Fn6403(m, b7+8680, c, b7+848)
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
	de = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[176])))
	aj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[177])))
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
	Fn6436(m, x, bQ, bQ)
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[178])))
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
	bC = Fn6519(m, l0, F, b+28)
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
	m.Env.PyErr_SetString(m, ce, cc+56199)
	a = m.M
	c = aq
	goto a
T:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cf = m.G9
	cg = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[175])))
	if ar == cf {
		goto U
	}
	ch = m.G33
	if ar != ch {
		goto V
	}
U:
	ci = Fn6518(m, R, as)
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
	z = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[179])))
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
	az = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[180])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aA == 0 {
		goto Z
	}
	cy = m.G23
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
	cq = m.G23
	if g == cq {
		goto v
	}
	cr = m.G24
	if g == cr {
		goto v
	}
	cs = m.G5
	if g != cs {
		goto ad
	}
v:
	ct = m.G23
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
	cn = m.G22
	if S == cn {
		goto f
	}
	co = m.G25
	if S != co {
		goto af
	}
	if d != z {
		goto f
	}
	A = 1
	goto g
af:
	cp = m.G11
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
	cA = m.G23
	cB = m.Env.PyObject_SetAttr(m, U, az, cA)
	a = m.M
	aB = cB
	goto aa
ab:
	cC = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[181])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[181])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[182])))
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
	aN = Fn6529(m, h, o)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[183])))
	i = Fn6397(m, cQ)
	a = m.M
	if i == 0 {
		c = aS
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cS = m.G28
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
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[186])))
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
	Fn6382(m, B)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[187])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[188])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[178])))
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
	c9 = m.G28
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
	E = Fn6398(m, D, bi, bj)
	a = m.M
	Fn6382(m, ag)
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
	bt = Fn6519(m, l0, E, b+28)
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
	Fn6424(m, l0+16)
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
	dg = m.G17
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bO, dh)
	a = m.M
	if di != 0 {
		goto aG
	}
	c = 121
	goto a
K:
	bP = Fn6406(m, aj)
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
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	cv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 60335
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21592
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	aO = g + 4913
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
	ck = m.Env.PyErr_Format(m, cj, g+102398, b)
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
	Fn7741(m, bC+60306, 137, bC+1683)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, y+102398, b+32)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	d = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[197])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[198])))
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
	bG = Fn7951(m, l3, l1+l2<<2, b+96, b+64, l2, I, bF+60335)
	a = m.M
	if bG < 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH != 0 {
		goto X
	}
	bI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[194])))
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
	bO = m.G24
	aq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aq {
		goto ac
	}
	bP = m.G24
	*(*int32)(unsafe.Add(a, uint32(bP))) = aq + 1
ac:
	bQ = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bR != 0 {
		goto ad
	}
	bS = m.G24
	ar = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ar {
		goto ae
	}
	bT = m.G24
	*(*int32)(unsafe.Add(a, uint32(bT))) = ar + 1
ae:
	bU = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
ad:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		l = as
		goto af
	}
	bV = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[195])))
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
	bW = m.G24
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto ai
	}
	bX = m.G24
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
ai:
	aw = m.G24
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
	ac = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[194])))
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
	b7 = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aH {
		goto ay
	}
	b8 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b8))) = aH + 1
ay:
	b9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
ax:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ca != 0 {
		goto az
	}
	cb = m.G24
	aI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aI {
		goto aA
	}
	cc = m.G24
	*(*int32)(unsafe.Add(a, uint32(cc))) = aI + 1
aA:
	cd = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ != 0 {
		ad = aJ
		goto aB
	}
	ce = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[195])))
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
	cf = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aM {
		goto aD
	}
	cg = m.G24
	*(*int32)(unsafe.Add(a, uint32(cg))) = aM + 1
aD:
	aN = m.G24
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
	aO = g + 5666
	goto Q
R:
	aP = 2
	goto S
d:
	a4 = m.G1
	Fn7741(m, a4+60306, 147, a4+1683)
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
func Fn8964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bA, b, f, bB, bC, ad, bD, bE, bF, L, ae, bG, d, bH, A int32
	var bI, bJ, N, bK, bL, bM, bN, g, bO, bP, bQ, bR, bS, O, af, ag int32
	var ah, bT, B, bU, bV, P, bW, bX, bY, bZ, h, b0, b1, b2, b3, b4 int32
	var Q, ai, aj, C, ak, al, am, b5, b6, I, b7, b8, D, an, ao, ap int32
	var J, aq, ar, as, at, au, b9, R, ca, E, av, aw, cb, cc, cd, ax int32
	var i, ce, ay, cf, az, cg, ch, j, aA, aB, ci, cj, S, T, aC, aD int32
	var aE, aF, t, aG, p, aH, ck, cl, aI, cm, u, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, cn, F, co, v, cp, U, cq, cr, cs, ct, aR, aS, k int32
	var cu, cv, cw, cx, cy, V, aT, aU, aV, l, aW, n, aX, aY, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, G, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var W, a7, a8, q, a9, X, e, ba, cI, cJ, cK, w, bb, bc, cL, cM int32
	var x, bd, be, cN, cO, cP, bf, bg, cQ, cR, H, bh, bi, bj, bk, bl int32
	var bm, Y, bn, bo, bp, Z, aa, ab, K, bq, br, r, o, s, bs, bt int32
	var y, z, bu, bv, c, cS, bw, bx, by, cT, cU, bz int32
	ac = 0
	bA = m.G0
	b = bA - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
		bz = ac
	}
S:
	m.G0 = b + 32
	return bz
m:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = cU
	goto S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8732(m, l0)
	a = m.M
	goto m
b:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		goto d
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = by + 1
	goto d
a:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto d
	}
	Fn8926(m, 0)
	a = m.M
	bw = m.G1
	Fn8718(m, bw+36644, c, bw+1043)
	a = m.M
	goto d
e:
	au = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[200])))
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[201])))
	ca = *(*int32)(unsafe.Add(a, uint32(R)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, b9, R, ca)
	a = m.M
	if E == 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		i = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
	i = E
p:
	ce = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[202])))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if az == 0 {
		goto U
	}
	cg = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	j = cg
V:
	if j != 0 {
		goto W
	}
	r = 0
	o = i
	s = 180
c:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if r == 0 {
		c = s
		goto a
	}
	y = r
	z = s
n:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		c = z
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
f:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
g:
	J = 178
	if d == 0 {
		c = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		c = J
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = J
	goto a
r:
	if ah == 0 {
		goto f
	}
	bT = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[203])))
	bU = m.G5
	if B != bU {
		goto X
	}
	bV = m.G5
	if d != bV {
		goto h
	}
	C = 0
i:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if C == 0 {
		goto e
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	I = 179
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	D = Fn8722(m, b8, b+4, -2147483647)
	a = m.M
	if D == am {
		c = I
		goto a
	}
	an = 0
	Fn8755(m, D, an, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		c = I
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = I
	goto a
j:
	g = m.Env.PyObject_RichCompare(m, d, A, int32(3))
	a = m.M
	if g == 0 {
		goto g
	}
	bO = m.G23
	if g == bO {
		goto t
	}
	bP = m.G24
	if g == bP {
		goto t
	}
	bQ = m.G5
	if g != bQ {
		goto Y
	}
t:
	bR = m.G23
	O = base.B2i32(g == bR)
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if O < 0 {
		goto g
	}
	ah = O
	goto r
R:
	if l2 != 0 {
		goto b
	}
	c = 184
	goto a
Q:
	if l2 != 0 {
		goto b
	}
	c = 182
	goto a
P:
	bC = m.G5
	if l2 == bC {
		goto aa
	}
	ad = 177
	if l2 == 0 {
		c = ad
		goto a
	}
	bD = m.G1
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+56199)
	a = m.M
	c = ad
	goto a
aa:
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		d = L
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = bG
ab:
	bH = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[199])))
	bI = m.G5
	if A != bI {
		goto ac
	}
	bJ = m.G5
	if d != bJ {
		goto j
	}
	goto f
ac:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G22
	if N == bK {
		goto j
	}
	bL = m.G25
	if N != bL {
		goto ad
	}
	if d == A {
		goto f
	}
	goto j
ad:
	bM = m.G11
	if N != bM {
		goto j
	}
	if d == A {
		goto f
	}
	bN = m.Env.PyUnicode_Equal(m, d, A)
	a = m.M
	ah = base.B2i32(bN == 0)
	goto r
Y:
	bS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bS
	goto Z
h:
	h = m.Env.PyObject_RichCompare(m, d, B, int32(3))
	a = m.M
	if h == 0 {
		goto g
	}
	b0 = m.G23
	if h == b0 {
		goto v
	}
	b1 = m.G24
	if h == b1 {
		goto v
	}
	b2 = m.G5
	if h != b2 {
		goto ae
	}
v:
	b3 = m.G23
	Q = base.B2i32(h == b3)
af:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto w
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if Q < 0 {
		goto g
	}
	C = Q
	goto i
X:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G22
	if P == bW {
		goto h
	}
	bX = m.G25
	if P != bX {
		goto ag
	}
	if d != B {
		goto h
	}
	C = 0
	goto i
ag:
	bY = m.G11
	if P != bY {
		goto h
	}
	if d == B {
		C = 0
		goto i
	}
	bZ = m.Env.PyUnicode_Equal(m, d, B)
	a = m.M
	C = base.B2i32(bZ == 0)
	goto i
ae:
	b4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Q = b4
	goto af
T:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto x
	}
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aw, cc)
	a = m.M
	if cd != 0 {
		goto ah
	}
	c = 180
	goto a
x:
	ax = Fn8721(m, R)
	a = m.M
	if ax != 0 {
		i = ax
		goto p
	}
	c = 180
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	ch = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	j = ch
	goto V
W:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cj = m.G28
	if ci == cj {
		goto ai
	}
	t = j
	aG = b | 4
	p = 0
	aH = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	aI = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	u = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[206])))
	if u == 0 {
		goto ak
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
al:
	aK = m.Env.PyObject_Vectorcall(m, t, aG, aH, u)
	a = m.M
	if p == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if aK != 0 {
		goto am
	}
	c = 180
	goto a
ai:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
an:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aD + 1
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	t = S
	aG = b
	p = T
	aH = 2
	goto aj
C:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if aa == 0 {
		y = Z
		z = ab
		goto n
	}
	r = Z
	o = aa
	s = ab
	goto c
ap:
	Fn8743(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
E:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto b
aq:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a9 + 1
ar:
	X = 184
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto as
	}
	r = 0
	o = q
	s = X
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aW + 1
at:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto au
	}
	y = l
	z = 182
	goto n
F:
	if aV == 0 {
		goto aq
	}
	goto k
l:
	aS = 181
	k = m.Env.PyObject_RichCompare(m, v, F, int32(2))
	a = m.M
	if k == 0 {
		c = aS
		goto a
	}
	cu = m.G23
	if k == cu {
		goto G
	}
	cv = m.G24
	if k == cv {
		goto G
	}
	cw = m.G5
	if k != cw {
		goto av
	}
G:
	cx = m.G23
	V = base.B2i32(k == cx)
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if V < 0 {
		c = aS
		goto a
	}
	aV = V
	goto F
ak:
	aR = 180
	if p == 0 {
		y = t
		z = aR
		goto n
	}
	Z = t
	aa = 0
	ab = aR
	K = p
	goto C
am:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aK
	cn = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[199])))
	co = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F != co {
		goto ax
	}
	cp = m.G5
	if v != cp {
		goto l
	}
	goto k
ax:
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = m.G22
	if U == cq {
		goto l
	}
	cr = m.G25
	if U != cr {
		goto ay
	}
	if v == F {
		goto k
	}
	goto l
ay:
	cs = m.G11
	if U != cs {
		goto l
	}
	if v == F {
		goto k
	}
	ct = m.Env.PyUnicode_Equal(m, v, F)
	a = m.M
	aV = base.B2i32(ct != 0)
	goto F
av:
	cy = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	V = cy
	goto aw
au:
	aX = 182
	aY = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[207])))
	cA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[208])))
	cB = m.Env.PyDict_SetItem(m, n, cz, cA)
	a = m.M
	if cB < 0 {
		r = l
		o = n
		s = aX
		goto c
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[199])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cF = m.Env.PyDict_SetItem(m, n, cD, cE)
	a = m.M
	if cF < 0 {
		r = l
		o = n
		s = aX
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	G = m.Env.PyObject_VectorcallMethod(m, cH, b, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto J
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	a3 = 182
	if G == 0 {
		c = a3
		goto a
	}
	a4 = Fn8924(m, l0, G, b+28)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if a4 == 1 {
		goto az
	}
	if a4 != 0 {
		c = a3
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 == 0 {
		bp = W
		goto E
	}
	goto b
az:
	Fn8743(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
as:
	ba = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[207])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[208])))
	cK = m.Env.PyDict_SetItem(m, e, cI, cJ)
	a = m.M
	if cK < 0 {
		r = e
		o = q
		s = X
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb + 1
aA:
	bc = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.Env.PyObject_VectorcallMethod(m, cM, b, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if x == 0 {
		r = e
		o = q
		s = X
		goto c
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[212])))
	cP = m.Env.PyDict_SetItem(m, e, cO, x)
	a = m.M
	if !(0 <= cP) {
		Z = e
		aa = q
		ab = 184
		K = x
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	H = m.Env.PyObject_VectorcallMethod(m, cR, b, int32(-2147483646), int32(0))
	a = m.M
	Fn8686(m, q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bj = 184
	if H == 0 {
		c = bj
		goto a
	}
	bk = Fn8924(m, l0, H, b+28)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto O
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if bk == 1 {
		goto ap
	}
	if bk != 0 {
		c = bj
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	if bo != 0 {
		goto b
	}
	bp = Y
	goto E
}
func Fn9511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	c4 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[214])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 19737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21592
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+102398, b)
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
	Fn9284(m, b0+19707, 925, b0+2460)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 19737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21592
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, O+102398, b+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[215])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[216])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[217])))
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
	cs = m.G23
	if g == cs {
		goto w
	}
	ct = m.G24
	if g == ct {
		goto w
	}
	cu = m.G5
	if g != cu {
		goto V
	}
w:
	cv = m.G23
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
	aL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[218])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[219])))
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
	Fn9284(m, bN+19707, y, bN+2460)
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
	b9 = Fn9409(m, l3, aj, b+56, b+72, l2, E, b8+19737)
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
	b4 = Fn9409(m, l3, aj, b+56, b+72, l2, E, b3+19737)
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
	ck = m.G25
	if az == ck {
		cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
		G = cl & 1
		goto l
	}
	cm = m.G22
	if az == cm {
		c5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
		G = base.F64_eq(c5, float64(0))
		goto l
	}
	aA = 0
	cn = m.Env.PyObject_RichCompare(m, f, ay, int32(2))
	a = m.M
	aB = Fn9423(m, cn)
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
	cC = m.G12
	if aV == cC {
		goto am
	}
	cD = m.G29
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
	cG = m.G12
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[220])))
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
	br = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[218])))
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
	cI = m.G30
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = Fn9318(m, a5, cJ)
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
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[217])))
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
	cR = m.G23
	if j == cR {
		goto I
	}
	cS = m.G24
	if j == cS {
		goto I
	}
	cT = m.G5
	if j != cT {
		goto aD
	}
I:
	cU = m.G23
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[219])))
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
func Fn9894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 33579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+102398, b)
	a = m.M
b:
	bI = m.G1
	Fn9710(m, bI+33522, 636, bI+2355)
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
	Fn9710(m, bC+33522, 643, bC+2355)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[222])))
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
	bM = Fn9802(m, l3, l1+l2<<2, b+56, R, b+52, l2, P, bL+33579, R)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 33579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+102398, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[223])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[224])))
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
	b1 = m.G28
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
	A = Fn9722(m, z, av, aw)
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
	aK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[225])))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aL == 0 {
		goto ai
	}
	b7 = m.G24
	b8 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, j, aK, b7)
	a = m.M
	aM = b8
aj:
	if -1 < aM {
		goto ak
	}
	aN = m.G1
	Fn9710(m, aN+33522, 644, aN+2355)
	a = m.M
	Fn9711(m, H, b+76, b+72, b+68)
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
	cm = m.G23
	if f == cm {
		goto I
	}
	cn = m.G24
	if f == cn {
		goto I
	}
	co = m.G5
	if f != co {
		goto am
	}
I:
	cp = m.G23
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
	Fn9800(m, cr, u, v, i)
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
	b9 = m.G24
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
	ct = m.Env.Py_EnterRecursiveCall(m, cs+10679)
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
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+42561)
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
	ch = m.Env.Py_EnterRecursiveCall(m, cg+10679)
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
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+42561)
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
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[226])))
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
func Fn10588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	dc = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 49241
	cy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	a3 = q + 4913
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
	a5 = q + 21592
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, q+102398, b)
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
	Fn10340(m, bc+49228, 1020, bc+2409)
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
	Fn10340(m, bS+49228, i, bS+2409)
	a = m.M
	au = f
	bT = g
	bU = h
	bV = 0
	goto A
e:
	bD = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[232])))
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[233])))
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
	da = m.G28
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
	bN = Fn10330(m, y, bL, bM)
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	bf = 1069
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	t = Fn10330(m, cG, b+68, -2147483647)
	a = m.M
	if t == be {
		f = c
		g = d
		h = e
		i = bf
		goto a
	}
	am = 0
	Fn10373(m, t, am, am, am)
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
	cu = m.G23
	if c == cu {
		goto E
	}
	cv = m.G24
	if c == cv {
		goto E
	}
	cw = m.G5
	if c != cw {
		goto aa
	}
E:
	cx = m.G23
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
	cd = Fn10470(m, l3, l1+l2<<2, b+64, ac, b+96, l2, X, cc+49241, ac)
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
	A = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 49241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 102944
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, B+102398, b+32)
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
	G = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[230])))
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
	a3 = q + 5666
	goto N
O:
	a4 = 1
	goto P
Q:
	a5 = q + 102944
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	u = Fn10330(m, cK, b+68, -2147483647)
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
	Fn10373(m, u, ao, ao, ao)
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
	ap = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[235])))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		L = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs + 1
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[235])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[236])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		N = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[236])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[237])))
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
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bF, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bG = Fn10347(m, ar)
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
func Fn10597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	df = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[238])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G + 34976
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 102944
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+102398, b+96)
	a = m.M
b:
	bB = m.G1
	Fn10340(m, bB+34963, 1223, bB+2409)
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
	Fn10340(m, bx+34963, h, bx+2409)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[239])))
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
	bR = m.G11
	if au == bR {
		goto v
	}
	bS = m.G5
	if c == bS {
		goto v
	}
	av = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, av+21363, b+80)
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
	bK = m.G11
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
	bF = Fn10470(m, l3, l1+l2<<2, b+152, R, b+148, l2, P, bE+34976, R)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E + 34976
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E + 102944
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, E+102398, b+128)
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
	b1 = m.Env.PyErr_Format(m, b0, bY+60018, b)
	a = m.M
	d = c
	h = 1229
	goto a
R:
	X = 1229
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[240])))
	e = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	if e == 0 {
		d = c
		h = X
		goto a
	}
	b4 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[241])))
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
	b7 = m.G11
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
	cm = m.Env.PyErr_Format(m, cl, cj+60018, b+48)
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
	aH = Fn10484(m, ch)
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
	cQ = m.Env.PyErr_Format(m, cP, cN+60018, b+16)
	a = m.M
	d = g
	h = 1231
	goto a
Z:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[242])))
	f = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	if f == 0 {
		d = c
		h = X
		goto a
	}
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[243])))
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
	cs = m.G11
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
	cH = m.Env.PyErr_Format(m, cG, cE+60018, b+64)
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
	aT = Fn10484(m, cC)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[244])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[239])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[245])))
	j = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, g, cS)
	a = m.M
	if j == 0 {
		d = g
		h = 1231
		goto a
	}
	cT = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[246])))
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
	cZ = m.G23
	if o == cZ {
		goto G
	}
	c0 = m.G24
	if o == c0 {
		goto G
	}
	c1 = m.G5
	if o != c1 {
		goto aD
	}
G:
	c2 = m.G23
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
	cW = m.G22
	if ad == cW {
		goto i
	}
	cX = m.G25
	if ad != cX {
		goto aF
	}
	if j != y {
		goto i
	}
	z = 1
	goto j
aF:
	cY = m.G11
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
	c9 = m.Env.PyErr_Format(m, c8, c6+60018, b+32)
	a = m.M
	d = g
	h = 1232
	goto a
aH:
	bk = 1232
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[247])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[239])))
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
func Fn10835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bd, d, be, L, N, af, bf, bg, r, A, bh, bi, bj, B, ag int32
	var l, bk, ah, bl, ai, bm, C, bn, bo, bp, aj, ak, bq, c, s, al int32
	var am, br, O, bs, u, an, ao, bt, bu, bv, ap, b, v, bw, aq, bx int32
	var by, P, ar, bz, as, i, bA, bB, bC, bD, bE, D, at, au, bF, av int32
	var bG, E, Q, aw, ax, ay, az, aA, w, aB, R, S, T, bH, bI, aC int32
	var aD, bJ, U, aE, bK, aF, j, bL, bM, bN, bO, bP, F, aG, aH, bQ int32
	var bR, bS, bT, bU, aI, bV, V, bW, bX, bY, W, aJ, bZ, b0, b1, b2 int32
	var aK, b3, b4, b5, b6, k, b7, b8, b9, ca, cb, G, aL, aM, X, Y int32
	var n, cc, cd, e, aN, aO, aP, aQ, ce, aR, cf, aS, cg, ch, t, H int32
	var ci, cj, f, aT, aU, ck, cl, aV, aW, aX, aY, aZ, cm, cn, co, cp int32
	var Z, cq, aa, I, a0, g, cr, cs, a1, a2, a3, ct, J, ab, a4, a5 int32
	var a6, a7, a8, ac, ad, o, p, q, a9, h, K, ba, bb, bc, x int32
	var cu int64
	var cv, cw, y, z float64
	_, _ = bj, bp
	ae = 0
	bd = m.G0
	d = bd - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ae
	be = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cu
	if l3 == ae {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 39881
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 102944
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, C+102398, d)
	a = m.M
e:
	bc = m.G1
	Fn10645(m, bc+39846, 417, bc+2510)
	a = m.M
	x = 0
h:
	m.G0 = d + 80
	return x
o:
	s = 420
	al = 0
	if c == al {
		a8 = s
		goto p
	}
	am = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[249])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[250])))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, O, bs)
	a = m.M
	if u == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		b = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	b = u
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G22
	if v != bw {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = m.G22
	if aq != bx {
		goto F
	}
	cv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(cv, cw) != 0 {
		goto b
	}
	e = 1
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if e == 0 {
		goto G
	}
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[251])))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aS == 0 {
		goto H
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l, aR)
	a = m.M
	t = cg
I:
	H = 421
	if t == 0 {
		a8 = H
		goto p
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[252])))
	f = m.Env.PyNumber_Rshift(m, t, cj)
	a = m.M
	if f == 0 {
		ac = t
		ad = H
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = m.G25
	if ck != cl {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aV&1 == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW <= 1073741823 {
		goto L
	}
	g = f
j:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G25
	if cr != cs {
		goto M
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto N
	}
	h = g
f:
	K = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if K == 0 {
		x = h
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		x = h
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		x = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = h
	goto h
O:
	bq = m.Env.PyObject_GetAttr(m, l, ah)
	a = m.M
	c = bq
	goto o
P:
	if r == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto e
k:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[253])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ai == 0 {
		goto O
	}
	bm = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, ah)
	a = m.M
	c = bm
	goto o
m:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	l = B
	goto k
n:
	bf = m.G1
	bg = Fn10745(m, l3, l1+l2<<2, d+64, d+76, l2, L, bf+39881)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bg < 0 {
		goto P
	}
	if l2 != 0 {
		l = r
		goto k
	}
	if r != 0 {
		l = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A + 39881
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A + 102944
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+102398, d+32)
	a = m.M
	goto e
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = N
	goto n
c:
	Fn10620(m, o)
	a = m.M
	Fn10620(m, p)
	a = m.M
	a9 = m.G1
	Fn10645(m, a9+39846, q, a9+2510)
	a = m.M
	h = al
	goto f
i:
	o = 0
	p = ac
	q = ad
	goto c
p:
	ac = 0
	ad = a8
	goto i
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bt = m.G17
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ao, bu)
	a = m.M
	if bv != 0 {
		goto S
	}
	o = c
	p = 0
	q = s
	goto c
u:
	ap = Fn10651(m, O)
	a = m.M
	if ap != 0 {
		b = ap
		goto q
	}
	o = c
	p = 0
	q = s
	goto c
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
T:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = base.B2i32(cc-cd == 0)
	goto a
d:
	if n < 0 {
		o = c
		p = b
		q = s
		goto c
	}
	e = n
	goto a
l:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	n = X
	goto d
g:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if k == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	b7 = m.G23
	if k == b7 {
		goto v
	}
	b8 = m.G24
	if k == b8 {
		goto v
	}
	b9 = m.G5
	if k != b9 {
		goto U
	}
v:
	ca = m.G23
	G = base.B2i32(k == ca)
V:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		n = G
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		n = G
		goto d
	}
	X = G
	Y = k
	goto l
W:
	b2 = m.G26
	if v != b2 {
		goto g
	}
	if c != b {
		goto X
	}
	e = 1
	goto a
Y:
	b0 = m.G26
	if aI != b0 {
		goto g
	}
	b1 = Fn10836(m, c, b)
	a = m.M
	e = b1
	goto a
b:
	e = 0
	goto a
E:
	bF = m.G25
	if v != bF {
		goto Z
	}
	if c == b {
		e = 1
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = m.G25
	if av != bG {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != Q {
		goto ab
	}
	w = int32(uint32(E) >> 3)
ac:
	if w == 0 {
		e = 1
		goto a
	}
	if w == 1 {
		goto T
	}
	aB = w<<2 + 8
	R = c + aB
	S = w
	T = b + aB
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = bH - bI
	if uint32(S) < 2 {
		goto ae
	}
	aD = -4
	if aC == 0 {
		R = R + aD
		S = S + -1
		T = T + aD
		goto ad
	}
ae:
	e = base.B2i32(aC == 0)
	goto a
F:
	by = m.G25
	if aq != by {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(P) {
		goto af
	}
	ar = 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ne(y, base.F64_convert_i32_s(bz*(ar-P&3))) != 0 {
		goto b
	}
	e = ar
	goto a
af:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(y)<<1) {
		goto b
	}
	as = P & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(as) {
		goto b
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto b
	}
ah:
	i = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	bA = m.G23
	if i == bA {
		goto w
	}
	bB = m.G24
	if i == bB {
		goto w
	}
	bC = m.G5
	if i != bC {
		goto ai
	}
w:
	bD = m.G23
	D = base.B2i32(i == bD)
aj:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		n = D
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au == 0 {
		X = D
		Y = i
		goto l
	}
	n = D
	goto d
ag:
	if as == 0 {
		goto b
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ah
ai:
	bE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	D = bE
	goto aj
Z:
	bQ = m.G11
	if v != bQ {
		goto ak
	}
	if c != b {
		goto al
	}
	e = 1
	goto a
aa:
	bJ = m.G22
	if av != bJ {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(U) {
		goto am
	}
	aE = 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(z, base.F64_convert_i32_s(bK*(aE-U&3))) != 0 {
		goto b
	}
	e = aE
	goto a
ab:
	aw = 3
	ax = E & aw
	if ax != Q&aw {
		e = 0
		goto a
	}
	ay = 0
	az = 3
	aA = int32(uint32(E) >> (uint(az) % 32))
	if base.B2i32(aA-int32(uint32(Q)>>(uint(az)%32)) != ay)&base.B2i32(ax != 1) != 0 {
		e = ay
		goto a
	}
	w = aA
	goto ac
am:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(z)<<1) {
		goto b
	}
	aF = U & 3
	if base.F64_ge(z, float64(0)) == 0 {
		goto an
	}
	if 1 < uint32(aF) {
		goto b
	}
	if base.F64_lt(z, float64(1.073741824e+09)) != 0 {
		goto b
	}
ao:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if j == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	bL = m.G23
	if j == bL {
		goto x
	}
	bM = m.G24
	if j == bM {
		goto x
	}
	bN = m.G5
	if j != bN {
		goto ap
	}
x:
	bO = m.G23
	F = base.B2i32(j == bO)
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		n = F
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH == 0 {
		X = F
		Y = j
		goto l
	}
	n = F
	goto d
an:
	if aF == 0 {
		goto b
	}
	if base.F64_gt(z, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ao
ap:
	bP = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	F = bP
	goto aq
ak:
	bU = m.G10
	if v != bU {
		goto W
	}
	if c != b {
		goto ar
	}
	e = 1
	goto a
al:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = m.G11
	if bR != bS {
		goto g
	}
	bT = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	e = base.B2i32(bT != 0)
	goto a
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = m.G10
	if aI != bV {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != bW {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bX != bY {
		goto b
	}
	W = 1
	if V == W {
		e = W
		goto a
	}
	aJ = 16
	bZ = m.Env.Memcmp(m, c+aJ, b+aJ, V)
	a = m.M
	if bZ == 0 {
		e = W
		goto a
	}
	goto b
X:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = m.G26
	if aK == b3 {
		b4 = Fn10837(m, c, b)
		a = m.M
		e = b4
		goto a
	}
	b5 = m.G10
	if aK != b5 {
		goto g
	}
	b6 = Fn10838(m, c, b)
	a = m.M
	e = b6
	goto a
U:
	cb = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	G = cb
	goto V
G:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		h = a5
		goto f
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	h = a7
	goto f
H:
	ch = m.Env.PyObject_GetAttr(m, l, aR)
	a = m.M
	t = ch
	goto I
y:
	if 1073741823 < aa {
		g = I
		goto j
	}
	a0 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		g = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = I
	goto j
z:
	if Z != 0 {
		goto as
	}
	o = f
	p = 0
	q = H
	goto c
J:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[254])))
	cp = m.Env.PyNumber_And(m, f, co)
	a = m.M
	Z = cp
	goto z
K:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aV&2 == 0 {
		aZ = aY
		goto at
	}
	aZ = 1073741824 - aY
at:
	cm = m.Env.PyLong_FromLong(m, aZ&15)
	a = m.M
	Z = cm
	goto z
L:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	aa = aX
	I = f
	goto y
as:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = cq
	I = Z
	goto y
A:
	if ab <= 1073741823 {
		goto au
	}
	h = J
	goto f
M:
	a3 = m.Env.PyNumber_Long(m, g)
	a = m.M
	if a3 == 0 {
		ac = g
		ad = H
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	J = a3
	ab = ct
	goto A
N:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	J = g
	ab = a2
	goto A
au:
	a4 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		h = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = J
	goto f
}
func Fn11528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bI, b, bJ, Q, R, ag, bK, bL, j, N, bM, bN, bO, O, ah int32
	var i, ai, bP, S, bQ, s, aj, P, bR, bS, bT, ak, al, am, bU, bV int32
	var bW, an, k, ao, ap, aq, ar, bX, T, bY, t, as, at, bZ, b0, b1 int32
	var au, l, av, aw, ax, b2, ay, b3, U, b4, u, az, aA, b5, b6, b7 int32
	var aB, e, b8, b9, ca, cb, aC, cc, V, cd, v, aD, aE, ce, cf, cg int32
	var aF, n, aG, aH, aI, ch, aJ, ci, W, cj, w, aK, aL, ck, cl, cm int32
	var aM, f, cn, co, cp, cq, aN, cr, X, cs, x, aO, aP, ct, cu, cv int32
	var aQ, o, aR, aS, aT, aU, cw, Y, cx, y, aV, aW, cy, cz, cA, aX int32
	var g, cB, cC, cD, cE, aY, aZ, cF, cG, p, a0, a1, a2, a3, cH, cI int32
	var h, cJ, cK, cL, cM, a4, a5, a6, a7, Z, cN, cO, a8, cP, cQ, z int32
	var A, a9, ba, bb, aa, cR, cS, bc, cT, cU, B, C, bd, be, bf, bg int32
	var bh, bi, ab, cV, cW, bj, cX, cY, D, E, bk, bl, bm, bn, bo, bp int32
	var ac, cZ, c0, bq, c1, c2, F, G, br, bs, bt, bu, bv, bw, ad, c3 int32
	var c4, bx, c5, c6, H, I, by, bz, bA, J, K, ae, bB, bC, bD, c int32
	var d, bE, c7, q, r, bF, bG, bH, L int32
	var c8 int64
	_, _ = bO, bT
	af = 0
	bI = m.G0
	b = bI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bJ = m.G1
	c8 = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	if l3 == af {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 39432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 102944
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, P+102398, b)
	a = m.M
b:
	bH = m.G1
	Fn11252(m, bH+39424, 840, bH+2891)
	a = m.M
	L = 0
d:
	m.G0 = b + 64
	return L
f:
	if q == 0 {
		L = r
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		L = r
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		L = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = r
	goto d
a:
	Fn11230(m, d)
	a = m.M
	bE = m.G1
	Fn11252(m, bE+39424, c, bE+2891)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = c7
	r = 0
	goto f
k:
	c = 841
	d = 0
	goto a
g:
	ao = Fn11426(m, i, k)
	a = m.M
	if 0 <= ao {
		goto N
	}
	c = 841
	d = k
	goto a
O:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto P
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, am, bV)
	a = m.M
	if bW == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	an = Fn11271(m, S)
	a = m.M
	if an == 0 {
		goto k
	}
	k = an
	goto g
Q:
	if j == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	ai = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[256])))
	S = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[257])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bP, S, bQ)
	a = m.M
	if s == 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		k = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	k = s
	goto g
i:
	if l2 != 1 {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	i = O
	goto h
j:
	bK = m.G1
	bL = Fn11405(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bK+39432)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bL < 0 {
		goto Q
	}
	if l2 != 0 {
		i = j
		goto h
	}
	if j != 0 {
		i = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 39432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 102944
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, N+102398, b+32)
	a = m.M
	goto b
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto j
N:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if ao != 0 {
		goto c
	}
	ar = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[256])))
	T = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[258])))
	bY = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bX, T, bY)
	a = m.M
	if t == 0 {
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		l = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	l = t
m:
	av = Fn11426(m, i, l)
	a = m.M
	if 0 <= av {
		goto U
	}
	c = 843
	d = l
	goto a
n:
	c = 843
	d = 0
	goto a
o:
	c = 844
	d = 0
	goto a
c:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		q = i
		r = bB
		goto f
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	q = i
	r = bD
	goto f
T:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto V
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, at, b0)
	a = m.M
	if b1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	au = Fn11271(m, T)
	a = m.M
	if au == 0 {
		goto n
	}
	l = au
	goto m
U:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[256])))
	if av == 0 {
		goto W
	}
	b3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[259])))
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ay, U, b4)
	a = m.M
	if u == 0 {
		goto X
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		e = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
	e = u
q:
	b8 = m.G23
	if e == b8 {
		goto r
	}
	b9 = m.G24
	if e == b9 {
		goto r
	}
	ca = m.G5
	if e != ca {
		goto Y
	}
r:
	cb = m.G23
	bu = base.B2i32(e == cb)
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if bu != 0 {
		goto c
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	bx = 845
	c5 = m.G6
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	H = Fn11261(m, c6, b+60, -2147483647)
	a = m.M
	if H == ad {
		c = bx
		d = ad
		goto a
	}
	I = 0
	Fn11302(m, H, I, I, I)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		c = bx
		d = I
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	bA = 845
	if bz != 0 {
		c = bA
		d = I
		goto a
	}
	J = H
	K = bA
e:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ae = K
t:
	c = ae
	d = 0
	goto a
W:
	cc = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[261])))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ay, V, cd)
	a = m.M
	if v == 0 {
		goto aa
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		n = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	n = v
u:
	aG = Fn11426(m, i, n)
	a = m.M
	if 0 <= aG {
		goto ab
	}
	c = 847
	d = n
	goto a
X:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ac
	}
	b5 = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aA, b6)
	a = m.M
	if b7 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aB = Fn11271(m, U)
	a = m.M
	if aB == 0 {
		goto o
	}
	e = aB
	goto q
Y:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aC {
		bu = aC
		goto Z
	}
	c = 844
	d = e
	goto a
v:
	c = 847
	d = 0
	goto a
aa:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ad
	}
	ce = m.G17
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aE, cf)
	a = m.M
	if cg == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aF = Fn11271(m, V)
	a = m.M
	if aF == 0 {
		goto v
	}
	n = aF
	goto u
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	ch = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[256])))
	if aG == 0 {
		goto ae
	}
	ci = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[262])))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, W, cj)
	a = m.M
	if w == 0 {
		goto af
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		f = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aK + 1
	f = w
x:
	cn = m.G23
	if f == cn {
		goto y
	}
	co = m.G24
	if f == co {
		goto y
	}
	cp = m.G5
	if f != cp {
		goto ag
	}
y:
	cq = m.G23
	bn = base.B2i32(f == cq)
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if bn != 0 {
		goto c
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	bq = 849
	c1 = m.G6
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	F = Fn11261(m, c2, b+60, -2147483647)
	a = m.M
	if F == ac {
		c = bq
		d = ac
		goto a
	}
	G = 0
	Fn11302(m, F, G, G, G)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		c = bq
		d = G
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	bt = 849
	if bs == 0 {
		J = F
		K = bt
		goto e
	}
	c = bt
	d = G
	goto a
A:
	c = 848
	d = 0
	goto a
ae:
	cr = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[264])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, X, cs)
	a = m.M
	if x == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		o = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	o = x
B:
	aR = Fn11426(m, i, o)
	a = m.M
	if 0 <= aR {
		goto aj
	}
	c = 851
	d = o
	goto a
af:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ak
	}
	ck = m.G17
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aL, cl)
	a = m.M
	if cm == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aM = Fn11271(m, W)
	a = m.M
	if aM == 0 {
		goto A
	}
	f = aM
	goto x
ag:
	aN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aN {
		bn = aN
		goto ah
	}
	c = 848
	d = f
	goto a
C:
	c = 851
	d = 0
	goto a
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto al
	}
	ct = m.G17
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aP, cu)
	a = m.M
	if cv == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aQ = Fn11271(m, X)
	a = m.M
	if aQ == 0 {
		goto C
	}
	o = aQ
	goto B
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if aR == 0 {
		goto am
	}
	aU = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[256])))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[265])))
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cw, Y, cx)
	a = m.M
	if y == 0 {
		goto an
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		g = y
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
	g = y
E:
	cB = m.G23
	if g == cB {
		goto F
	}
	cC = m.G24
	if g == cC {
		goto F
	}
	cD = m.G5
	if g != cD {
		goto ao
	}
F:
	cE = m.G23
	bg = base.B2i32(g == cE)
ap:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if bg != 0 {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	bj = 853
	cX = m.G6
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	D = Fn11261(m, cY, b+60, -2147483647)
	a = m.M
	if D == ab {
		c = bj
		d = ab
		goto a
	}
	E = 0
	Fn11302(m, D, E, E, E)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		c = bj
		d = E
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	bm = 853
	if bl == 0 {
		J = D
		K = bm
		goto e
	}
	c = bm
	d = E
	goto a
H:
	c = 852
	d = 0
	goto a
am:
	aZ = 855
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[267])))
	p = Fn11250(m, cG)
	a = m.M
	if p == 0 {
		ae = aZ
		goto t
	}
	a0 = Fn11426(m, i, p)
	a = m.M
	if a0 < 0 {
		c = aZ
		d = p
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if a0 == 0 {
		goto aq
	}
	a3 = 856
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[268])))
	h = Fn11250(m, cI)
	a = m.M
	if h == 0 {
		ae = a3
		goto t
	}
	cJ = m.G23
	if h == cJ {
		goto J
	}
	cK = m.G24
	if h == cK {
		goto J
	}
	cL = m.G5
	if h != cL {
		goto ar
	}
J:
	cM = m.G23
	a5 = base.B2i32(h == cM)
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if a5 != 0 {
		goto c
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	a8 = 857
	cP = m.G6
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	z = Fn11261(m, cQ, b+60, -2147483647)
	a = m.M
	if z == Z {
		c = a8
		d = Z
		goto a
	}
	A = 0
	Fn11302(m, z, A, A, A)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		c = a8
		d = A
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	bb = 857
	if ba == 0 {
		J = z
		K = bb
		goto e
	}
	c = bb
	d = A
	goto a
an:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto at
	}
	cy = m.G17
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aW, cz)
	a = m.M
	if cA == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aX = Fn11271(m, Y)
	a = m.M
	if aX == 0 {
		goto H
	}
	g = aX
	goto E
ao:
	aY = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aY {
		bg = aY
		goto ap
	}
	c = 852
	d = g
	goto a
aq:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	bc = 860
	cT = m.G60
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	B = Fn11261(m, cU, b+60, -2147483647)
	a = m.M
	if B == aa {
		c = bc
		d = aa
		goto a
	}
	C = 0
	Fn11302(m, B, C, C, C)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		c = bc
		d = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	bf = 860
	if be == 0 {
		J = B
		K = bf
		goto e
	}
	c = bf
	d = C
	goto a
ar:
	a4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a4 < 0 {
		c = a3
		d = h
		goto a
	}
	a5 = a4
	goto as
}
func Fn11549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cW = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[272])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 67069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21592
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, G+102398, b)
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
	Fn11252(m, bP+67050, 1124, bP+2891)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 67069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21592
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Q+102398, b+32)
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
	av = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[273])))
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
	Fn11252(m, bG+67050, d, bG+2891)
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
	bY = Fn11405(m, l3, al, b+64, b+56, l2, F, bX+67069)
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
	bT = Fn11405(m, l3, al, b+64, b+56, l2, F, bS+67069)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[274])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[275])))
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
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aE, cd)
	a = m.M
	if ce != 0 {
		goto ae
	}
	d = 1129
	goto a
t:
	aF = Fn11271(m, aa)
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
	ck = m.G28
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
	k = Fn11261(m, w, aM, aN)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[275])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[276])))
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
	ct = m.G23
	if e == ct {
		goto z
	}
	cu = m.G24
	if e == cu {
		goto z
	}
	cv = m.G5
	if e != cv {
		goto ap
	}
z:
	cw = m.G23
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[275])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[273])))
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
	bb = Fn11460(m, i, l)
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[277])))
	f = Fn11250(m, cG)
	a = m.M
	if f == 0 {
		d = H
		goto a
	}
	cH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[278])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[279])))
	cM = m.G5
	if ae == cM {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	cO = m.G11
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
	cS = m.G28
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
	A = Fn11261(m, n, J, K)
	a = m.M
	Fn11230(m, z)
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
	Fn11302(m, A, ah, ah, ah)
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
func Fn11771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dn = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[280])))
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
	cm = Fn11740(m, l3, l1+l2<<2, d+16, e, d+12, aF, aj, cl+46255, 1)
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
	cn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[281])))
	ap = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[282])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[283])))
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
	Fn11657(m, bZ+46241, ah, bZ+2701)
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
	Fn11657(m, cg+46241, 197, cg+2701)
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
	cM = m.G23
	if c == cM {
		goto A
	}
	cN = m.G24
	if c == cN {
		goto A
	}
	cO = m.G5
	if c != cO {
		goto ad
	}
A:
	cP = m.G23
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
	c1 = m.G25
	c2 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[284])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[281])))
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[285])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[286])))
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
	Fn11657(m, bL+46241, q, bL+2701)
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
	Fn11657(m, aZ+46241, 199, aZ+2701)
	a = m.M
	y = 0
	goto g
X:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto an
	}
	cp = m.G17
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aO, cq)
	a = m.M
	if cr == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aP = Fn11664(m, ap)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[287])))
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
	F = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[288])))
	cB = m.G5
	if F != cB {
		goto ar
	}
	cC = m.G5
	cD = m.G23
	if f != cC {
		goto h
	}
	c = cD
	goto d
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G22
	if ar == cE {
		goto h
	}
	cF = m.G25
	if ar != cF {
		goto as
	}
	cG = m.G23
	if f == F {
		c = cG
		goto d
	}
	goto h
as:
	cH = m.G11
	if ar != cH {
		goto h
	}
	cI = m.G23
	if f == F {
		c = cI
		goto d
	}
	cJ = m.G24
	cK = m.G23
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
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[281])))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[282])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[289])))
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
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, a9, cT)
	a = m.M
	if cU == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	ba = Fn11664(m, as)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[290])))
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
	c8 = m.G22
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
	c4 = m.G25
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
	de = m.G17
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
	br = Fn11664(m, au)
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
	dm = m.G28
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
	ax = Fn11651(m, J, bA, bB)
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
func Fn12328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dd = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[291])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 102944
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, U+102398, b)
	a = m.M
a:
	cg = m.G1
	Fn12224(m, cg+58154, 78, cg+2271)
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
	Fn12224(m, b9+58154, ai, b9+2271)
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
	cx = m.G28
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
	V = Fn12232(m, A, aR, aS)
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
	cy = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[292])))
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[293])))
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
	cD = m.G12
	if a3 == cD {
		goto W
	}
	cE = m.G29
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
	cI = m.G12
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
	cN = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[292])))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[294])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[295])))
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
	ct = m.G17
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aL, cu)
	a = m.M
	if cv == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aM = Fn12231(m, am)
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
	co = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[292])))
	am = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[296])))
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
	ck = Fn12314(m, l3, l1+l2<<2, b+64, b+60, l2, ak, cj+58171)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 102944
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, R+102398, b+32)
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
	cA = m.G17
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a1, cB)
	a = m.M
	if cC == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a2 = Fn12231(m, aq)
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
	cK = m.G30
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = Fn12247(m, bi, cL)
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
	cP = m.G17
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bu, cQ)
	a = m.M
	if cR == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bv = Fn12231(m, aw)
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
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[297])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[292])))
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[294])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[295])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[298])))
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
	c9 = m.G23
	if k == c9 {
		goto P
	}
	da = m.G24
	if k == da {
		goto P
	}
	db = m.G5
	if k != db {
		goto aE
	}
P:
	dc = m.G23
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
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bK, c1)
	a = m.M
	if c2 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bL = Fn12231(m, ay)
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
