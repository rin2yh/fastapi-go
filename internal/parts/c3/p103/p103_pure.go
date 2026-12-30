//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p102"
	"unsafe"
)

func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, r, bD, I, ab, bE, bF, g, bG, ac, bH, ad, J, ae, bI int32
	var af, bJ, ag, K, ah, bK, ai, bL, aj, L, ak, bM, al, bN, am, N int32
	var an, bO, ao, bP, ap, O, aq, bQ, ar, bR, as, at, bS, e, bT, au int32
	var av, bU, aw, bV, ax, s, bW, bX, t, bY, ay, bZ, b0, b1, k, az int32
	var u, b2, b3, b4, aA, aB, v, aC, aD, w, aE, aF, x, aG, aH, y int32
	var aI, aJ, z, aK, aL, aM, P, Q, R, S, T, U, c, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, aN int32
	var cn, V, co, l, aO, aP, cp, cq, cr, aQ, d, aR, cs, W, ct, n int32
	var aS, aT, cu, cv, cw, aU, aV, aW, aX, aY, A, h, aZ, cx, a0, cy int32
	var cz, X, cA, cB, a1, cC, a2, cD, cE, cF, cG, i, a3, a4, cH, cI int32
	var Y, Z, a5, a6, a7, a8, o, a9, j, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, p, bj, bk, bl, bm, bn, B, bo, bp, f, C, bq, br, D int32
	var bs, bt, E, bu, bv, F, bw, bx, G, by, bz, H, bA, bB, q int32
	var aa, cJ, cK, cL int64
	_ = b4
	bC = m.G0
	b = bC - 96
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	r = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	cJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto a
	}
	if I == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	ab = 0
	bE = m.G1
	bF = Fn1520(m, l3, l1+l2<<2, b+32, b+64, ab, I, bE+18599)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF < ab {
		goto H
	}
	if g != 0 {
		J = g
		goto I
	}
	bG = m.G24
	ac = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ac {
		goto J
	}
	bH = m.G24
	*(*int32)(unsafe.Add(a, uint32(bH))) = ac + 1
J:
	ad = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	J = ad
I:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae != 0 {
		K = ae
		goto K
	}
	bI = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < af {
		goto L
	}
	bJ = m.G24
	*(*int32)(unsafe.Add(a, uint32(bJ))) = af + 1
L:
	ag = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	K = ag
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		L = ah
		goto M
	}
	bK = m.G24
	ai = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ai {
		goto N
	}
	bL = m.G24
	*(*int32)(unsafe.Add(a, uint32(bL))) = ai + 1
N:
	aj = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	L = aj
M:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		N = ak
		goto O
	}
	bM = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < al {
		goto P
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	N = am
O:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an != 0 {
		O = an
		goto Q
	}
	bO = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ao {
		goto R
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ao + 1
R:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	O = ap
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq != 0 {
		P = K
		Q = J
		R = aq
		S = L
		T = N
		U = O
		goto t
	}
	bQ = m.G24
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ar {
		goto S
	}
	bR = m.G24
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar + 1
S:
	as = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	P = K
	Q = J
	R = as
	S = L
	T = N
	U = O
t:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto T
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	b7 = m.Env.PyDict_SetItem(m, c, b6, Q)
	a = m.M
	if b7 < 0 {
		goto b
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5])))
	ca = m.Env.PyDict_SetItem(m, c, b9, P)
	a = m.M
	if ca < 0 {
		goto b
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6])))
	cd = m.Env.PyDict_SetItem(m, c, cc, S)
	a = m.M
	if cd < 0 {
		goto b
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	cg = m.Env.PyDict_SetItem(m, c, cf, T)
	a = m.M
	if cg < 0 {
		goto b
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[8])))
	cj = m.Env.PyDict_SetItem(m, c, ci, U)
	a = m.M
	if cj < 0 {
		goto b
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[9])))
	cm = m.Env.PyDict_SetItem(m, c, cl, R)
	a = m.M
	if cm < 0 {
		goto b
	}
	aN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[10])))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[11])))
	co = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, cn, V, co)
	a = m.M
	if l == 0 {
		goto U
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		d = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
	d = l
u:
	aR = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[10])))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[12])))
	ct = *(*int32)(unsafe.Add(a, uint32(W)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cs, W, ct)
	a = m.M
	if n == 0 {
		goto V
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		A = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
	A = n
v:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		p = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	aZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cx
	a0 = b + 32 | 4
	cy = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[14])))
	cz = m.G8
	X = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if cy != X {
		goto W
	}
	a1 = 24
X:
	cC = m.G8
	a2 = *(*int32)(unsafe.Add(a, uint32(cC+a1)))
	if a2 == 0 {
		goto x
	}
	cD = m.G8
	cE = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, cD, a0, -2147483645, 0)
	a = m.M
	i = cE
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if i == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G28
	if cH == cI {
		goto Z
	}
	o = d
	a9 = b + 36
	j = 0
	ba = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	bb = 0
	bc = Fn1298(m, o, a9, ba, bb)
	a = m.M
	if j == bb {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if bc != 0 {
		B = bc
		goto ab
	}
c:
	bn = m.G1
	Fn1309(m, bn+18581, 391, bn+1774)
	a = m.M
	B = 0
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		f = B
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		f = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		q = f
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		q = f
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = f
d:
	m.G0 = b + 96
	return q
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	aM = m.G1
	Fn1309(m, aM+18581, 373, aM+1774)
	a = m.M
	q = 0
	goto d
H:
	if g == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 18599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21592
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, u+102398, b)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	at = 1073741824
	bS = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	if e < at {
		goto ac
	}
	bT = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	av = e
ad:
	bU = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	s = av
B:
	bW = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(bX)))
	if t < 1073741824 {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
C:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	if 1073741823 < s {
		goto af
	}
	b1 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b1))) = s + 1
af:
	k = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	az = m.G5
	P = k
	Q = k
	R = k
	S = k
	T = az
	U = az
	goto t
ag:
	aw = m.G24
	*(*int32)(unsafe.Add(a, uint32(aw))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	if 1073741821 < e {
		s = 1073741824
		goto B
	}
	bV = m.G24
	ax = e + 3
	*(*int32)(unsafe.Add(a, uint32(bV))) = ax
	s = ax
	goto B
ac:
	au = m.G24
	*(*int32)(unsafe.Add(a, uint32(au))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if e != 1073741823 {
		goto ag
	}
	av = at
	goto ad
ae:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	if t == 1073741823 {
		goto C
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = t + 2
	goto C
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if p == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
e:
	p = 0
	goto w
E:
	f = 0
	goto g
T:
	aY = m.G1
	Fn1309(m, aY+18581, 384, aY+1774)
	a = m.M
	goto E
b:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	aX = m.G1
	Fn1309(m, aX+18581, 384, aX+1774)
	a = m.M
	goto E
U:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ah
	}
	cp = m.G17
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aP, cq)
	a = m.M
	if cr == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aQ = Fn1312(m, V)
	a = m.M
	if aQ == 0 {
		goto c
	}
	d = aQ
	goto u
V:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ai
	}
	cu = m.G17
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aT, cv)
	a = m.M
	if cw == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aU = Fn1312(m, W)
	a = m.M
	if aU != 0 {
		A = aU
		goto v
	}
	goto e
x:
	cF = m.G8
	cG = m.Env.PyObject_VectorcallDict(m, cF, a0, int32(-2147483645), int32(0))
	a = m.M
	i = cG
	goto Y
W:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if cA&8 == 0 {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)+28))
	a1 = cB
	goto X
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5 + 1
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	o = Y
	a9 = b + 32
	j = Z
	ba = 2
	goto aa
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, ae, bB, I, af, T, ag, U, ah, bC, bD, V, ai, W, aj int32
	var J, bE, bF, bG, bH, bI, ak, X, Y, al, bJ, am, an, Z, o, p int32
	var bK, bL, bM, bN, ao, ap, bO, c, bP, aa, bQ, y, aq, ar, bR, bS int32
	var bT, as, e, bU, at, bV, au, bW, bX, h, K, av, bY, aw, bZ, ax int32
	var b0, b1, f, ay, b2, az, b3, aA, b4, b5, d, L, b6, b7, b8, b9 int32
	var aB, aC, aD, k, aE, aF, ca, aG, cb, aH, cc, cd, q, ce, cf, j int32
	var aI, aJ, aK, aL, aM, z, ab, g, cg, ch, ac, ad, aN, aO, aP, aQ int32
	var r, i, aR, aS, ci, l, aT, N, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, A, B, C, D int32
	var E, s, F, t, u, v, w, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, n, bq, x, O, br, bs, P, bt, bu, G, Q, cj, ck int32
	var cl, R, bv, bw, S, bx, by, bz, H int32
	var cm int64
	_, _ = bG, cl
	bA = m.G0
	b = bA - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	cm = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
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
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto r
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, J+102398, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	bz = m.G1
	Fn1309(m, bz+93667, 415, bz+1774)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21592
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, Q+102398, b+32)
	a = m.M
	goto d
N:
	G = o + 2
	goto c
O:
	G = o + 3
	goto c
g:
	ap = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	aa = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bP, aa, bQ)
	a = m.M
	if y == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		e = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
	e = y
s:
	bU = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[7])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if au == 0 {
		goto Q
	}
	bW = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	h = bW
R:
	K = 0
	if h != 0 {
		goto S
	}
	av = 0
	A = av
	B = e
	C = av
	D = 419
	E = K
h:
	s = A
	F = B
	t = 0
	u = C
	v = D
	w = E
t:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if h == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if s == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if t == 0 {
		n = v
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		n = v
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		n = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = v
b:
	bq = m.G1
	Fn1309(m, bq+93667, n, bq+1774)
	a = m.M
	x = 0
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		H = x
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		H = x
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		H = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = x
	goto f
w:
	ak = (2 - l2) & 3
	if ak == 0 {
		Z = l2
		goto T
	}
	X = l2
	Y = b + 56 + l2<<2
	al = ak
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bJ == 0 {
		G = X
		goto c
	}
	am = X + 1
	an = al + -1
	if an != 0 {
		X = am
		Y = Y + 4
		al = an
		goto U
	}
	Z = am
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = Z
	p = b + 56 + Z<<2
V:
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if bK == 0 {
		G = o
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bL != 0 {
		goto W
	}
	G = o + 1
	goto c
K:
	bH = m.G1
	bI = Fn1520(m, l3, af, b+64, b+56, l2, I, bH+94235)
	a = m.M
	if bI < 0 {
		goto d
	}
	goto w
q:
	if l2 != 2 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto g
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bC = m.G1
	bD = Fn1520(m, l3, af, b+64, b+56, l2, I, bC+94235)
	a = m.M
	if bD < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
L:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto r
W:
	bM = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bM == 0 {
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bN == 0 {
		goto O
	}
	ao = o + 4
	if ao != 2 {
		o = ao
		p = p + 16
		goto V
	}
	goto g
P:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto x
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ar, bS)
	a = m.M
	if bT != 0 {
		goto ab
	}
	n = 417
	goto b
x:
	as = Fn1312(m, aa)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	n = 417
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Q:
	bX = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	h = bX
	goto R
S:
	bY = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[8])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ax == 0 {
		goto ac
	}
	b0 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = b0
ad:
	if f != 0 {
		goto ae
	}
	ay = 0
	A = ay
	B = e
	C = ay
	D = 420
	E = K
	goto h
ac:
	b1 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = b1
	goto ad
ae:
	b2 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aA == 0 {
		goto af
	}
	b4 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	d = b4
ag:
	L = 421
	if d != 0 {
		goto ah
	}
	A = f
	B = e
	C = 0
	D = L
	E = K
	goto h
af:
	b5 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	d = b5
	goto ag
ah:
	b6 = m.G23
	if d == b6 {
		goto y
	}
	b7 = m.G24
	if d == b7 {
		goto y
	}
	b8 = m.G5
	if d != b8 {
		goto ai
	}
y:
	b9 = m.G23
	aD = base.B2i32(d == b9)
aj:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD == 0 {
		goto ak
	}
	if 1073741823 < k {
		goto z
	}
	aE = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
al:
	ca = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[18])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aH == 0 {
		goto am
	}
	cc = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	q = cc
an:
	if q != 0 {
		goto ao
	}
	s = f
	F = e
	t = c
	u = 0
	v = L
	w = K
	goto t
ai:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aB <= aC {
		aD = aC
		goto aj
	}
	s = f
	F = e
	t = aB
	u = d
	v = L
	w = 0
	goto t
a:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = m.G28
	if cg == ch {
		goto ap
	}
	r = e
	i = 0
	aR = b + 64 | 4
	aS = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ci = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[19])))
	if l == 0 {
		goto ar
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
as:
	N = m.Env.PyObject_Vectorcall(m, r, aR, aS, l)
	a = m.M
	if i == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if N != 0 {
		goto at
	}
	n = 417
	goto b
F:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	g = ab
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto H
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if j != 0 {
		goto au
	}
	aM = 0
	A = f
	B = e
	C = aM
	D = L
	E = aM
	goto h
ak:
	if 1073741823 < k {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		ab = d
		goto F
	}
	g = d
	goto a
am:
	cd = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	q = cd
	goto an
au:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		g = j
		goto a
	}
	ab = j
	goto F
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
av:
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto I
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	r = ac
	i = ad
	aR = b + 64
	aS = 2
	goto aq
ar:
	bb = 0
	if i == bb {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	A = f
	B = r
	C = bb
	D = 417
	E = g
	goto h
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		x = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	x = ba
	goto v
}
func Fn2358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b9, b, ca, af, ag, aG, cb, cc, t, O, cd, ce, cf, P, aH int32
	var o, ah, aI, cg, ai, ch, A, aJ, Q, ci, cj, ck, aK, aL, aM, cl int32
	var cm, cn, aN, aj, aO, B, aP, aQ, aR, aS, aT, aU, C, co, ak, u int32
	var cp, aV, al, aW, am, aX, cq, an, i, j, aY, aZ, cr, ao, cs, D int32
	var a0, a1, ct, cu, cv, ap, p, cw, cx, R, S, a2, a3, a4, a5, E int32
	var x, a6, a7, y, a8, a9, ba, bb, bc, T, bd, be, bf, bg, bh, bi int32
	var U, bj, bk, aq, V, bl, bm, ar, bn, cy, c, cz, v, cA, e, cB int32
	var cC, cD, F, as, at, bo, bp, au, av, bq, aw, cE, ax, br, cF, bs int32
	var ay, bt, az, aA, bu, bv, aB, bw, cG, d, W, cH, cI, bx, X, cJ int32
	var aC, cK, G, by, bz, cL, cM, cN, bA, k, cO, bB, cP, bC, cQ, cR int32
	var l, H, bD, bE, cS, cT, I, J, bF, bG, aD, aE, bH, bI, q, w int32
	var Y, Z, bJ, K, bK, bL, bM, bN, L, bO, bP, bQ, f, g, bR, aa int32
	var bS, bT, bU, bV, bW, bX, r, s, ab, bY, bZ, n, z, ac, b0, b1 int32
	var ad, b2, b3, b4, b5, b6, h, ae, b7, b8, N int32
	var cU int64
	_, _ = cf, ck
	aF = 0
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	ca = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	if l3 == aF {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 27286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 102944
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, Q+102398, b)
	a = m.M
c:
	aO = m.G1
	Fn2173(m, aO+27263, 242, aO+1168)
	a = m.M
	N = 0
g:
	m.G0 = b + 80
	return N
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		N = h
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		N = h
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		N = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto g
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	b6 = m.G1
	Fn2173(m, b6+27263, z, b6+1168)
	a = m.M
	h = 0
	goto b
y:
	aP = m.Env.PyObject_IsInstance(m, o, B)
	a = m.M
	if aP != -1 {
		goto K
	}
	r = 0
	s = 243
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		n = r
		z = s
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		n = r
		z = s
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		n = r
		z = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	n = r
	z = s
	goto d
L:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto z
	}
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aM, cm)
	a = m.M
	if cn != 0 {
		goto M
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	n = aN
	z = 243
	goto d
N:
	if t == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	aI = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	ai = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ai, ch)
	a = m.M
	if A == ah {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	B = A
	goto y
w:
	if l2 != 1 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	o = P
	goto m
x:
	cb = m.G1
	cc = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, af, cb+27286)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cc < 0 {
		goto N
	}
	if l2 != 0 {
		o = t
		goto m
	}
	if t != 0 {
		o = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 27286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 102944
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, O+102398, b+32)
	a = m.M
	goto c
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	goto x
z:
	aj = Fn2176(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj != 0 {
		B = aj
		goto y
	}
	n = 0
	z = 243
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aP == aS {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		h = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	h = o
	goto b
R:
	aU = b + 60
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ak = co
S:
	u = *(*int32)(unsafe.Add(a, uint32(ak)))
	if u == 0 {
		goto T
	}
	cp = m.G5
	if u != cp {
		goto U
	}
T:
	aV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aV != 0 {
		ak = aV
		goto S
	}
	al = 0
	an = al
	i = al
	j = al
V:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[22])))
	ao = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23])))
	cs = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ao, cs)
	a = m.M
	if D == aY {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	p = D
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cx = m.G28
	if cw == cx {
		goto Z
	}
	E = p
	x = 0
	a6 = aU
	a7 = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = Fn2169(m, E, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if x == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if y == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = an
	if T == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		h = y
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		h = y
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		h = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = y
	goto b
U:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aW + 1
ac:
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aX + 1
ad:
	cq = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	an = u
	i = am
	j = cq
	goto V
e:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == aq {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	bn = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if bn == ar {
		c = aq
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	c = cy
ae:
	cz = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = m.G35
	if c == v {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(cA)))
	if c == e {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+84))
	if -1 < cC {
		goto C
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cD&64 == 0 {
		goto C
	}
	if v == 0 {
		goto af
	}
	F = 1
	if c == v {
		d = F
		goto a
	}
	if c == e {
		d = F
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if as != 0 {
		goto ag
	}
	at = c
ah:
	if at == 0 {
		goto ai
	}
	bo = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bo != v {
		at = bo
		goto ah
	}
	d = F
a:
	W = d
r:
	bx = W
aj:
	if bx != 0 {
		goto i
	}
	f = 0
	g = 247
f:
	bR = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = an
	if aa == 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j == 0 {
		r = f
		s = g
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		r = f
		s = g
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		r = f
		s = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = f
	s = g
	goto h
W:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ak
	}
	ct = m.G17
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a1, cu)
	a = m.M
	if cv == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	ap = Fn2176(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	if ap == 0 {
		goto e
	}
	p = ap
	goto Y
Z:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a2 + 1
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	E = S
	x = R
	a6 = b + 56
	a7 = 2
	goto aa
ab:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bk
	if bk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
i:
	X = m.G1
	Fn2173(m, X+27263, 247, X+1168)
	a = m.M
	Fn2310(m, C, b+76, b+68, b+72)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	aC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	cK = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, aC, cK)
	a = m.M
	if G == 0 {
		goto an
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		k = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = by + 1
	k = G
E:
	cO = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[25])))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bC == 0 {
		goto ao
	}
	cQ = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, k, bB)
	a = m.M
	l = cQ
ap:
	H = 249
	if l == 0 {
		f = k
		g = H
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cT = m.G28
	if cS == cT {
		goto aq
	}
	q = 0
	w = l
	Y = aU
	Z = -2147483648
u:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	K = Fn2169(m, w, Y, Z)
	a = m.M
	if q == bJ {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto G
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	L = 0
	if K == L {
		f = L
		g = H
		goto f
	}
	bO = 0
	Fn2210(m, K, bO, bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		f = L
		g = H
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		f = L
		g = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = L
	g = H
	goto f
C:
	cH = m.Env.PyErr_GivenExceptionMatches(m, c, v)
	a = m.M
	if cH != 0 {
		goto i
	}
	cI = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	bx = cI
	goto aj
af:
	bs = 1
	if c == e {
		d = bs
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ay == 0 {
		goto ar
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if 1 <= bt {
		goto as
	}
	W = 0
	goto r
ai:
	cE = m.G20
	if v == cE {
		d = F
		goto a
	}
	ax = c
at:
	if ax == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if br != e {
		ax = br
		goto at
	}
	d = F
	goto a
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if !(1 <= bp) {
		W = 0
		goto r
	}
	au = as + 16
	av = bp + -1
av:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = base.B2i32(bq == v) | base.B2i32(bq == e)
	if aw != 0 {
		d = aw
		goto a
	}
	if av != 0 {
		au = au + 4
		av = av + -1
		goto av
	}
	d = aw
	goto a
au:
	cF = m.G20
	W = base.B2i32(e == cF)
	goto r
ar:
	aB = c
aw:
	if aB == 0 {
		goto ax
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bw != e {
		aB = bw
		goto aw
	}
	d = bs
	goto a
as:
	az = ay + 16
	aA = bt + -1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	bv = base.B2i32(bu == e)
	if bu == e {
		d = bv
		goto a
	}
	if aA != 0 {
		az = az + 4
		aA = aA + -1
		goto ay
	}
	d = bv
	goto a
ax:
	cG = m.G20
	d = base.B2i32(e == cG)
	goto a
H:
	f = 0
	g = 249
	goto f
an:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto az
	}
	cL = m.G17
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bz, cM)
	a = m.M
	if cN == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bA = Fn2176(m, aC)
	a = m.M
	if bA == 0 {
		goto H
	}
	k = bA
	goto E
ao:
	cR = m.Env.PyObject_GetAttr(m, k, bB)
	a = m.M
	l = cR
	goto ap
aq:
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bF + 1
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bG + 1
aB:
	aD = 1
	aE = b + 56
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		q = J
		w = I
		Y = aE
		Z = aD
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		q = J
		w = I
		Y = aE
		Z = aD
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = J
	w = I
	Y = aE
	Z = aD
	goto u
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 68360
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5666
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 21592
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+102398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn2729(m, a6+68334, 1718, a6+2572)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[32])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn2834(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+68360, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4913
	goto G
H:
	aP = i + 102944
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn2729(m, bA+68334, 1750, bA+2572)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G17
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn2745(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70747
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5666
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 21592
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+102398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn2729(m, a6+70721, 1775, a6+2572)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[32])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn2834(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+70747, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4913
	goto G
H:
	aP = i + 102944
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn2729(m, bA+70721, 1812, bA+2572)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G17
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn2745(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 68524
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5666
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 21592
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+102398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn2729(m, a6+68498, 1995, a6+2572)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[32])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn2834(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+68524, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4913
	goto G
H:
	aP = i + 102944
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn2729(m, bA+68498, 2029, bA+2572)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G17
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn2745(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, j, bS, F, G, ak, H, bT, bU, h, bV, al, bW, am, I int32
	var an, bX, ao, bY, ap, J, aq, bZ, ar, b0, as, K, at, b1, au, b2 int32
	var av, L, aw, b3, ax, b4, ay, N, az, b5, aA, b6, aB, O, aC, b7 int32
	var aD, b8, aE, P, aF, b9, aG, ca, aH, Q, aI, cb, cc, cd, aJ, R int32
	var aK, aL, o, S, ce, aM, cf, cg, T, ch, ci, aN, i, cj, aO, aP int32
	var ck, cl, cm, aQ, aR, p, aS, aT, q, aU, aV, r, aW, aX, s, aY int32
	var aZ, t, a0, a1, u, a2, a3, v, a4, a5, a6, a7, cn, co, a8, U int32
	var cp, cq, a9, cr, cs, V, ct, cu, ba, cv, cw, W, cx, cy, bb, cz int32
	var cA, X, cB, cC, bc, cD, cE, Y, cF, cG, e, Z, aa, ab, ac, ad int32
	var ae, af, ag, bd, cH, ah, cI, k, be, bf, cJ, cK, cL, bg, d, cM int32
	var cN, ai, aj, bh, bi, bj, bk, c, f, bl, bm, bn, cO, g, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, w, bB, bC, x int32
	var bD, bE, y, bF, bG, z, bH, bI, A, bJ, bK, B, bL, bM, C, bN int32
	var bO, D, bP, bQ, n int32
	var E, cP, cQ, cR, cS int64
	_ = cm
	bR = m.G0
	b = bR - 112
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto b
	}
	if F == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 68481
	cj = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	if -1 < l2 {
		goto F
	}
	aO = i + 5666
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto H
	}
	aP = i + 21592
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, i+102398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a6 = m.G1
	Fn2729(m, a6+68455, 2054, a6+2572)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
k:
	bd = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[32])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if k == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = be + 1
	d = k
w:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G28
	if cM == cN {
		goto K
	}
	c = 0
	f = d
	bl = b + 64 | 4
	bm = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bn = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	if g == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bo + 1
N:
	bp = m.Env.PyObject_Vectorcall(m, f, bl, bm, g)
	a = m.M
	if c == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if bp == 0 {
		goto a
	}
	l = bp
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		n = l
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		n = l
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	if 1073741823 < U {
		goto P
	}
	cq = m.G5
	a9 = U + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = a9
	V = a9
Q:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	if 1073741823 < V {
		goto R
	}
	cu = m.G5
	ba = V + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ba
	W = ba
S:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 1073741823 < W {
		goto T
	}
	cy = m.G5
	bb = W + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = bb
	X = bb
U:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	if 1073741823 < X {
		goto V
	}
	cC = m.G5
	bc = X + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bc
	Y = bc
W:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if 1073741823 < Y {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = Y + 1
X:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	Z = a8
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	goto k
A:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a8 = a7
	U = co
	goto z
Y:
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto E
	}
v:
	H = 0
	bT = m.G1
	bU = Fn2834(m, l3, l1+l2<<2, b+64, H, b+32, l2, F, bT+68481, H)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bU < H {
		goto Y
	}
	if h != 0 {
		I = h
		goto ab
	}
	bV = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < al {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	I = am
ab:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		J = an
		goto ad
	}
	bX = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ao {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ao + 1
ae:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	J = ap
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		K = aq
		goto af
	}
	bZ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ar {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar + 1
ag:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	K = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		L = at
		goto ah
	}
	b1 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < au {
		goto ai
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	L = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		N = aw
		goto aj
	}
	b3 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ax {
		goto ak
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	N = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		O = az
		goto al
	}
	b5 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto am
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
am:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	O = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		P = aC
		goto an
	}
	b7 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aD {
		goto ao
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	P = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		Z = I
		aa = aF
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		ag = P
		goto k
	}
	b9 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aG {
		goto ap
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aG + 1
ap:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	Z = I
	aa = aH
	ab = J
	ac = K
	ad = L
	ae = N
	af = O
	ag = P
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if 1073741823 < S {
		goto ar
	}
	ce = m.G5
	aM = S + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM
	T = aM
as:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	if 1073741823 < T {
		a7 = o
		goto A
	}
	ci = m.G5
	aN = T + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	a8 = o
	U = aN
	goto z
Z:
	cd = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aJ < 1073741824 {
		goto at
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	a7 = R
	goto A
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
au:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	o = Q
	S = cc
	goto B
at:
	aK = m.G5
	aL = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	o = aK
	S = aL
	goto B
ar:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = cg
	goto as
F:
	aO = i + 4913
	goto G
H:
	aP = i + 102944
	goto I
P:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto Q
R:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	W = cw
	goto S
T:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	X = cA
	goto U
V:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Y = cE
	goto W
a:
	bA = m.G1
	Fn2729(m, bA+68455, 2088, bA+2572)
	a = m.M
	l = 0
	goto O
J:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cJ = m.G17
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bf, cK)
	a = m.M
	if cL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn2745(m, ah)
	a = m.M
	if bg == 0 {
		goto a
	}
	d = bg
	goto w
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = aj
	f = ai
	bl = b + 64
	bm = 1
	goto L
M:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, i, bF, T, U, ag, V, ah, W, bG, bH, ai, bI, aj, bJ int32
	var ak, n, al, bK, am, bL, an, o, ao, bM, ap, bN, aq, p, ar, bO int32
	var as, bP, at, q, au, bQ, av, bR, aw, r, ax, bS, ay, bT, az, s int32
	var bU, X, bV, Y, aA, Z, aB, bW, h, bX, aC, aD, bY, aE, bZ, b0 int32
	var aF, aa, b1, b2, aG, t, b3, b4, b5, b6, b7, ab, b8, b9, aH, ca int32
	var cb, ac, cc, cd, f, u, v, w, x, y, z, aI, ce, cf, cg, ad int32
	var ch, j, aJ, aK, ci, cj, ck, aL, d, cl, cm, ae, af, aM, aN, aO int32
	var aP, c, e, aQ, aR, aS, cn, g, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, k, A, a6, a7, B, a8, a9, C, ba, bb, D int32
	var bc, bd, E, be, bf, F, bg, bh, G, bi, bj, H, bk, bl, bm, I int32
	var co, cp, cq, J, bn, bo, K, bp, bq, L, br, bs, N, bt, bu, O int32
	var bv, bw, P, bx, by, Q, bz, bA, R, bB, bC, bD, l int32
	var S, cr, cs, ct, cu int64
	_, _ = b5, cq
	bE = m.G0
	b = bE - 144
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	i = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	cr = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	if l3 == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 69161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, t+102398, b)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	bD = m.G1
	Fn2729(m, bD+69135, 3914, bD+2572)
	a = m.M
	l = 0
c:
	m.G0 = b + 144
	return l
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 69161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21592
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, I+102398, b+32)
	a = m.M
	goto e
d:
	aI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32])))
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ad, ch)
	a = m.M
	if j == 0 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		d = j
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	d = j
z:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G28
	if cl == cm {
		goto I
	}
	c = 0
	e = d
	aQ = b + 96 | 4
	aR = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	aS = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	g = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	if g == 0 {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
L:
	aU = m.Env.PyObject_Vectorcall(m, e, aQ, aR, g)
	a = m.M
	if c == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if aU == 0 {
		goto a
	}
	k = aU
M:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		l = k
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		l = k
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = k
	goto c
C:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	if 1073741823 < ab {
		goto N
	}
	b9 = m.G5
	aH = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH
	ac = aH
O:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	if 1073741823 < ac {
		goto P
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ac + 1
P:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	u = f
	v = f
	w = f
	x = f
	y = f
	z = f
	goto d
D:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ab = b7
	goto C
v:
	if l2 != 2 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bW = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	if h < 1073741824 {
		goto S
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
T:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	aa = bY
U:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	if 1073741823 < aa {
		goto D
	}
	b2 = m.G5
	aG = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aG
	ab = aG
	goto C
w:
	W = 0
	bG = m.G1
	bH = Fn2834(m, l3, l1+l2<<2, b+96, W, b+64, l2, T, bG+69161, W)
	a = m.M
	if bH < W {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		n = ai
		goto V
	}
	bI = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aj {
		goto W
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aj + 1
W:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	n = ak
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		o = al
		goto X
	}
	bK = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < am {
		goto Y
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = am + 1
Y:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	o = an
X:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao != 0 {
		p = ao
		goto Z
	}
	bM = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ap {
		goto aa
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	p = aq
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar != 0 {
		q = ar
		goto ab
	}
	bO = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < as {
		goto ac
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	q = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au != 0 {
		r = au
		goto ad
	}
	bQ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < av {
		goto ae
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	r = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax != 0 {
		s = ax
		goto af
	}
	bS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay {
		goto ag
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	s = az
af:
	if 1 < uint32(l2) {
		u = n
		v = s
		w = o
		x = p
		y = q
		z = r
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bU == 0 {
		bm = l2
		goto y
	}
	X = l2 + 1
	if X == 2 {
		u = n
		v = s
		w = o
		x = p
		y = q
		z = r
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if bV == 0 {
		bm = X
		goto y
	}
	u = n
	v = s
	w = o
	x = p
	y = q
	z = r
	goto d
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto w
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ag + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto x
aj:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if h < 1073741822 {
		goto ak
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	goto D
S:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if h != 1073741823 {
		goto aj
	}
	goto T
ak:
	b0 = m.G5
	aF = h + 3
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF
	aa = aF
	goto U
N:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ac = cb
	goto O
a:
	a5 = m.G1
	Fn2729(m, a5+69135, 3952, a5+2572)
	a = m.M
	k = 0
	goto M
H:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto al
	}
	ci = m.G17
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aK, cj)
	a = m.M
	if ck == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aL = Fn2745(m, ad)
	a = m.M
	if aL == 0 {
		goto a
	}
	d = aL
	goto z
I:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
am:
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	c = af
	e = ae
	aQ = b + 96
	aR = 1
	goto J
K:
	if c == 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3133(m *base.Module) int32 {
	a := m.M
	var am, b, g, an, ao, ap, q, h, aq, ar, r, i, as, at, s, j int32
	var au, av, aw, t, u, ax, v, w, x, ay, y, z, az, A, aA, B int32
	var aB, C, aC, D, aD, E, aE, F, d, aF, aG, aH, G, H, aI, I int32
	var J, aJ, K, aK, aL, L, N, aM, O, P, k, aN, aO, Q, R, aP int32
	var S, T, aQ, U, aR, V, e, aS, aT, aU, W, aV, X, aW, Y, Z int32
	var aX, aa, ab, aY, ac, l, aZ, a0, ad, n, a1, a2, ae, f, a3, a4 int32
	var af, o, a5, a6, ag, c, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, ah, p, bi, ai, aj, bj, ak, al int32
	var bk, bl, bm, bn int64
	am = m.G0
	b = am - 64
	m.G0 = b
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	ap = m.G5
	q = m.Env.PySlice_New(m, an, ao, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	aw = m.G5
	t = m.Env.PySlice_New(m, au, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	v = m.G5
	w = m.Env.PySlice_New(m, v, ax, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ay, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59]))) = z
	if z == 0 {
		goto a
	}
	az = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	A = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61]))) = B
	if B == 0 {
		goto a
	}
	aB = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63]))) = D
	if D == 0 {
		goto a
	}
	aD = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	G = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72]))) = K
	if K == 0 {
		goto a
	}
	aK = m.G24
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = m.G1
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[73]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	O = m.G5
	P = m.Env.PySlice_New(m, aM, O, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74]))) = P
	if P == 0 {
		goto a
	}
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	S = m.G5
	T = m.Env.PySlice_New(m, S, aP, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78]))) = T
	if T == 0 {
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	U = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[80]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = W
	if W == 0 {
		goto a
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[87]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[89]))) = ac
	if ac == 0 {
		goto a
	}
	l = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))) = ad
	if ad == 0 {
		goto a
	}
	n = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	bk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	af = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))) = ag
	if ag == 0 {
		goto a
	}
	c = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	bl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bm
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	ah = m.Env.PyTuple_FromArray(m, b, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	bn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	ai = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[115]))) = ak
	if ak != 0 {
		al = 0
		goto b
	}
a:
	al = -1
b:
	m.G0 = b + 64
	return al
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bF, b, bG, Q, R, ah, bH, bI, k, J, bJ, bK, bL, K, ai int32
	var d, aj, bM, bN, bO, bP, ak, bQ, bR, L, bS, bT, bU, al, am, bV int32
	var bW, S, an, bX, bY, bZ, b0, q, T, ao, b1, ap, b2, b3, b4, aq int32
	var b5, b6, b7, b8, N, b9, ca, r, c, ar, as, at, cb, U, cc, s int32
	var au, av, cd, ce, cf, aw, g, ax, cg, V, ch, t, ay, az, ci, cj int32
	var ck, aA, e, cl, cm, cn, aB, W, aC, aD, aE, co, cp, cq, cr, cs int32
	var ct, aF, X, aG, cu, u, h, aH, aI, aJ, aK, cv, cw, cx, cy, j int32
	var aL, aM, aN, aO, aP, aQ, cz, Y, cA, v, aR, aS, cB, cC, cD, aT int32
	var f, cE, cF, cG, aU, Z, aV, aW, aX, cH, cI, cJ, cK, cL, cM, aY int32
	var aZ, cN, w, a0, i, a1, a2, a3, a4, cO, cP, cQ, cR, x, a5, a6 int32
	var a7, a8, l, aa, ab, cS, p, a9, ba, bb, bc, bd, be, bf, ac, bg int32
	var bh, ad, ae, bi, y, z, A, B, C, D, E, F, G, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, n, o, bv, H, O, bw, bx int32
	var P, by, bz, bA, I int32
	var cT, cU, cV, bB, af, bC, bD, bE int64
	_, _, _ = bL, bU, b0
	ag = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	bG = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	if l3 == ag {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 49241
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 102944
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, L+102398, b+16)
	a = m.M
b:
	bA = m.G1
	Fn3575(m, bA+49215, 34, bA+2254)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
r:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		I = H
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		I = H
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		I = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = H
	goto d
a:
	bv = m.G1
	Fn3575(m, bv+49215, o, bv+2254)
	a = m.M
	H = 0
	O = n
	goto r
t:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW&16 == 0 {
		goto S
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 1 {
		goto T
	}
	an = 37
	if S < 0 {
		n = d
		o = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	bX = m.G1
	bY = m.G35
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, bX+62269, b)
	a = m.M
	n = d
	o = an
	goto a
U:
	if k == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
h:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
V:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[117])))
	if bN == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if bP&8 == 0 {
		goto W
	}
	ak = m.Env.PyObject_Size(m, d)
	a = m.M
	if ak == 1 {
		goto t
	}
	if ak == -1 {
		goto X
	}
W:
	bQ = m.G44
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	Fn3632(m, bR, 0)
	a = m.M
X:
	n = d
	o = 36
	goto a
p:
	if l2 != 1 {
		goto R
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	d = K
	goto h
q:
	bH = m.G1
	bI = Fn3631(m, l3, l1+l2<<2, b+72, b+68, l2, Q, bH+49241)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bI < 0 {
		goto U
	}
	if l2 != 0 {
		d = k
		goto h
	}
	if k != 0 {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 49241
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, J+102398, b+48)
	a = m.M
	goto b
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto q
c:
	c = m.Env.PyLong_FromLong(m, r)
	a = m.M
	if c != 0 {
		goto aa
	}
	n = d
	o = 37
	goto a
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	r = ca
	goto c
i:
	if N != -1 {
		r = N
		goto c
	}
	n = d
	o = 37
	goto a
S:
	b8 = Fn3646(m, d)
	a = m.M
	N = b8
	goto i
T:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = q & 32
	switch int32(uint32(q)>>2)&7 + -1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	if T == 0 {
		goto ae
	}
	if q&64 != 0 {
		goto af
	}
	aq = 28
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+aq)))
	N = b5
	goto i
ad:
	if T == 0 {
		goto ah
	}
	if q&64 != 0 {
		goto ai
	}
	ap = 28
aj:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ap))))
	r = b2
	goto c
ac:
	if T == 0 {
		goto ab
	}
	if q&64 != 0 {
		goto ak
	}
	ao = 28
al:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ao))))
	r = b1
	goto c
ak:
	ao = 20
	goto al
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	r = b4
	goto c
ai:
	ap = 20
	goto aj
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	N = b7
	goto i
af:
	aq = 20
	goto ag
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	at = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	U = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cb, U, cc)
	a = m.M
	if s == 0 {
		goto am
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		g = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	g = s
v:
	ax = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[118])))
	V = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[120])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if t == 0 {
		goto an
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		e = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	e = t
w:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G25
	cn = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[121])))
	if cl != cm {
		goto ao
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W&1 == 0 {
		goto ap
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		h = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	h = c
x:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	if aJ == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK == 0 {
		goto y
	}
	cv = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	j = cv
z:
	aL = 0
	if j != 0 {
		goto aq
	}
	y = h
	z = e
	A = aL
	B = 0
e:
	C = y
	D = z
	E = A
	F = B
	G = 0
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if E == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if G == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	n = c
	o = 38
	goto a
B:
	n = c
	o = 38
	goto a
am:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto as
	}
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, av, ce)
	a = m.M
	if cf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aw = Fn3589(m, U)
	a = m.M
	if aw == 0 {
		goto B
	}
	g = aw
	goto v
o:
	bi = 0
	y = bi
	z = ad
	A = ae
	B = bi
	goto e
C:
	bh = 0
	ad = bh
	ae = bh
	goto o
an:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto at
	}
	ci = m.G17
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, az, cj)
	a = m.M
	if ck == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aA = Fn3589(m, V)
	a = m.M
	if aA == 0 {
		goto C
	}
	e = aA
	goto w
D:
	ad = bg
	ae = 0
	goto o
f:
	if u == 0 {
		bg = e
		goto D
	}
	h = u
	goto x
au:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD != 0 {
		goto av
	}
	X = aF
aw:
	aG = base.I32_div_s(X, int32(16))
	cu = m.Env.PyLong_FromLong(m, aG-base.B2i32(X < aG<<4))
	a = m.M
	u = cu
	goto f
ao:
	ct = m.Env.PyNumber_FloorDivide(m, c, aB)
	a = m.M
	u = ct
	goto f
ap:
	aD = W & 2
	aE = int32(uint32(W) >> 3)
	if aE == 1 {
		goto au
	}
	if aE != 2 {
		goto ax
	}
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bB = cU<<30 | cV
	if aD != 0 {
		goto ay
	}
	af = bB
az:
	bC = base.I64_div_s(af, int64(16))
	co = m.Env.PyLong_FromLongLong(m, bC-base.I64_extend_i32_u(base.B2i32(af < bC<<4)))
	a = m.M
	u = co
	goto f
ax:
	cp = m.G25
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+116))
	cs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	u = cs
	goto f
ay:
	af = 0 - bB
	goto az
av:
	X = 0 - aF
	goto aw
y:
	if aI == 0 {
		goto aA
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if cw != 0 {
		cx = Fn3647(m, e, h)
		a = m.M
		j = cx
		goto z
	}
aA:
	cy = Fn3648(m, e, h)
	a = m.M
	j = cy
	goto z
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aQ = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[118])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cz, Y, cA)
	a = m.M
	if v == 0 {
		goto aB
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		f = v
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
	f = v
G:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G25
	cG = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[121])))
	if cE != cF {
		goto aC
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z&1 == 0 {
		goto aD
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		i = c
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	i = c
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a3 == 0 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4 == 0 {
		goto I
	}
	cO = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, i)
	a = m.M
	x = cO
J:
	if x == 0 {
		y = f
		z = i
		A = aL
		B = j
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto aE
	}
	aa = 0
	C = aa
	D = aa
	E = aa
	F = j
	G = x
	goto ar
M:
	ac = 0
	y = ac
	z = ac
	A = ac
	B = j
	goto e
aB:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aF
	}
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aS, cC)
	a = m.M
	if cD == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aT = Fn3589(m, Y)
	a = m.M
	if aT == 0 {
		goto M
	}
	f = aT
	goto G
g:
	if w != 0 {
		i = w
		goto H
	}
	a0 = 0
	y = f
	z = a0
	A = a0
	B = j
	goto e
aG:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW != 0 {
		goto aH
	}
	aZ = aY
aI:
	cN = m.Env.PyLong_FromLong(m, aZ&15)
	a = m.M
	w = cN
	goto g
aC:
	cM = m.Env.PyNumber_Remainder(m, c, aU)
	a = m.M
	w = cM
	goto g
aD:
	aW = Z & 2
	aX = int32(uint32(Z) >> 3)
	if aX == 1 {
		goto aG
	}
	if aX != 2 {
		goto aJ
	}
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	if aW != 0 {
		goto aK
	}
	bE = bD
aL:
	cH = m.Env.PyLong_FromLongLong(m, bE&15)
	a = m.M
	w = cH
	goto g
aJ:
	cI = m.G25
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cL = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	w = cL
	goto g
aK:
	bE = 0 - bD
	goto aL
aH:
	aZ = 0 - aY
	goto aI
I:
	if a2 == 0 {
		goto aM
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cP != 0 {
		cQ = Fn3647(m, f, i)
		a = m.M
		x = cQ
		goto J
	}
aM:
	cR = Fn3648(m, f, i)
	a = m.M
	x = cR
	goto J
aE:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	cS = m.G10
	p = Fn3581(m, cS, b+76, -2147483647)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if p == 0 {
		bg = ab
		goto D
	}
	bb = m.Env.PyNumber_Add(m, g, p)
	a = m.M
	if bb == 0 {
		ad = ab
		ae = p
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto O
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	H = bb
	O = c
	goto r
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bI, b, am, T, U, an, V, ao, W, ap, bJ, aq, bK, ar, bL int32
	var x, as, y, bM, X, bN, z, at, Y, Z, au, aa, av, bO, A, aw int32
	var o, bP, ax, ay, bQ, bR, bS, d, ab, ac, az, bT, bU, bV, bW, aA int32
	var aB, aC, bX, ad, bY, p, aD, aE, bZ, b0, b1, aF, q, aG, aH, n int32
	var b2, aI, b3, aJ, b4, b5, f, b6, aK, b7, aL, b8, b9, e, aM, g int32
	var aN, ca, cb, r, s, aO, aP, ae, af, aQ, aR, j, B, h, C, aS int32
	var c, aT, aU, aV, aW, aX, aY, aZ, cc, cd, ce, cf, cg, a0, ag, ah int32
	var a1, a2, a3, ch, ci, t, u, a4, a5, ai, aj, a6, a7, k, i, D int32
	var E, a8, F, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, ak, al int32
	var bk, l, G, bl, bm, bn, bo, bp, bq, H, I, br, J, v, bs, bt int32
	var K, bu, bv, L, bw, bx, N, by, bz, bA, O, cj, ck, cl, P, bB int32
	var bC, Q, bD, bE, R, bF, bG, bH, w int32
	var cm, cn int64
	_, _, _ = bP, bS, cl
	S = 0
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	am = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == S {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44457
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	bP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	ax = o + 4913
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 2 {
		goto O
	}
	ay = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, o+102398, b)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
f:
	bH = m.G1
	Fn4423(m, bH+44450, 249, bH+2220)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 44457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21592
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, O+102398, b+32)
	a = m.M
	goto d
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
Q:
	bT = m.G23
	if d == bT {
		goto y
	}
	bU = m.G24
	if d == bU {
		goto y
	}
	bV = m.G5
	if d != bV {
		goto R
	}
y:
	bW = m.G23
	aB = base.B2i32(d == bW)
S:
	if aB == 0 {
		goto T
	}
	n = d
g:
	b2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[124])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aJ == 0 {
		goto U
	}
	b4 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, ac, aI)
	a = m.M
	f = b4
V:
	if f != 0 {
		goto W
	}
	H = 254
	I = n
h:
	br = m.G1
	Fn4423(m, br+44450, H, br+2220)
	a = m.M
	J = I
	v = 0
X:
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		w = v
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		w = v
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = v
	goto c
t:
	switch l2 + -2 {
	case 0:
		Y = S
		goto A
	case 1:
		goto Y
	default:
		goto L
	}
u:
	bJ = m.G1
	aq = 0
	bK = Fn4566(m, l3, l1+l2<<2, b+64, b+80, l2, T, bJ+44457, aq)
	a = m.M
	if bK < aq {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar != 0 {
		y = ar
		goto Z
	}
	bL = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[125])))
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = x
Z:
	if 1 < uint32(l2) {
		d = y
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bM == 0 {
		bA = l2
		goto x
	}
	X = l2 + 1
	if X == 2 {
		d = y
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+80+X<<2)))
	if bN == 0 {
		bA = X
		goto x
	}
	d = y
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	goto u
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto v
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto w
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	if Y != 0 {
		d = Y
		goto a
	}
	bO = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[125])))
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	d = A
	goto a
Y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	Y = z
	goto A
M:
	ax = o + 5666
	goto N
O:
	ay = 2
	goto P
R:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aA {
		aB = aA
		goto S
	}
	H = 251
	I = d
	goto h
T:
	aC = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[126])))
	ad = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[127])))
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ad, bY)
	a = m.M
	if p == 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		q = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
	q = p
B:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		n = q
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		n = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = q
	goto g
ai:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto C
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aE, b0)
	a = m.M
	if b1 != 0 {
		goto aj
	}
	H = 252
	I = d
	goto h
C:
	aF = Fn4447(m, ad)
	a = m.M
	if aF != 0 {
		q = aF
		goto B
	}
	H = 252
	I = d
	goto h
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
U:
	b5 = m.Env.PyObject_GetAttr(m, ac, aI)
	a = m.M
	f = b5
	goto V
W:
	b6 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[128])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aL == 0 {
		goto ak
	}
	b8 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, ab, aK)
	a = m.M
	e = b8
al:
	if e != 0 {
		goto am
	}
	ak = 255
	al = 0
D:
	bk = m.G1
	Fn4423(m, bk+44450, ak, bk+2220)
	a = m.M
	l = al
	G = 0
k:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if e == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	J = n
	v = G
	goto X
ak:
	b9 = m.Env.PyObject_GetAttr(m, ab, aK)
	a = m.M
	e = b9
	goto al
am:
	aM = b + 68
	g = 0
n:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
an:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G28
	if ca == cb {
		goto ao
	}
	j = f
	B = -2147483647
	h = 0
	C = aM
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aS = 0
	c = Fn4448(m, j, C, B, aS)
	a = m.M
	if h == aS {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if c != 0 {
		goto ap
	}
	ak = 256
	al = g
	goto D
aq:
	if 1073741823 < ag {
		goto G
	}
	bi = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bj = m.G1
	Fn4423(m, bj+44450, 256, bj+2220)
	a = m.M
	l = c
	G = 0
	goto k
ar:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		l = c
		G = bf
		goto k
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	l = c
	G = bh
	goto k
ao:
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
as:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aP + 1
at:
	ae = 2
	af = b + 64
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		j = r
		B = ae
		h = s
		C = af
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		j = r
		B = ae
		h = s
		C = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = r
	B = ae
	h = s
	C = af
	goto o
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
au:
	if g == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	cc = m.G23
	if c == cc {
		goto H
	}
	cd = m.G24
	if c == cd {
		goto H
	}
	ce = m.G5
	if c != ce {
		goto av
	}
H:
	cf = m.G23
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = cg
	a1 = base.B2i32(c == cf)
aw:
	if 1073741823 < ah {
		goto I
	}
	a2 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if a1 == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
ax:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G28
	if ch == ci {
		goto ay
	}
	k = e
	i = 0
	D = -2147483647
	E = aM
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a8 = 0
	F = Fn4448(m, k, E, D, a8)
	a = m.M
	if i == a8 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if F != 0 {
		goto az
	}
	ak = 257
	al = c
	goto D
av:
	a0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 < 0 {
		goto aq
	}
	ah = ag
	a1 = a0
	goto aw
ay:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a5 + 1
aB:
	ai = 2
	aj = b + 64
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		k = t
		i = u
		D = ai
		E = aj
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		k = t
		i = u
		D = ai
		E = aj
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = t
	i = u
	D = ai
	E = aj
	goto r
az:
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		g = c
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		g = c
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	g = c
	goto n
}
func Fn4681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, bL, b, R, S, T, al, U, am, V, an, W, ao, X, ap, bM int32
	var aq, bN, ar, bO, as, bP, at, l, au, bQ, x, av, n, bR, Y, bS int32
	var Z, bT, y, aw, ax, z, ay, aa, ab, ac, az, ad, aA, ae, aB, bU int32
	var aC, bV, aD, af, bW, A, aE, o, bX, aF, aG, bY, bZ, b0, g, e int32
	var B, C, b1, aH, b2, b3, D, b4, aI, b5, aJ, b6, d, aK, b7, ag int32
	var b8, p, aL, aM, b9, ca, cb, aN, f, cc, cd, ah, ai, aO, aP, aQ int32
	var aR, q, i, aS, aT, aU, E, aV, aW, aX, aY, aZ, a0, r, c, a1 int32
	var a2, a3, a4, a5, ce, aj, cf, s, a6, a7, cg, ch, ci, a8, h, cj int32
	var a9, ba, bb, bc, bd, be, t, bf, bg, bh, bi, bj, j, bk, bl, bm int32
	var k, u, bn, bo, F, bp, bq, G, br, bs, H, bt, bu, I, bv, bw int32
	var J, bx, by, ak, K, ck, cl, cm, L, bz, bA, N, bB, bC, O, bD int32
	var bE, P, bF, bG, Q, bH, bI, bJ, v int32
	var bK, cn, co, cp int64
	_, _, _ = bX, b0, cm
	w = 0
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	R = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == w {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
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
		goto v
	case 4:
		goto w
	case 5:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11184
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	bX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto M
	}
	aF = o + 4913
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 3 {
		goto O
	}
	aG = 5
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, o+102398, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bJ = m.G1
	Fn4423(m, bJ+11177, 1291, bJ+2220)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 11184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21592
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, K+102398, b+32)
	a = m.M
	goto f
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
Q:
	b2 = m.G5
	if e != b2 {
		d = e
		goto e
	}
	b3 = m.G5
	D = m.Env.PyList_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto R
	}
	bk = b3
	bl = 1309
S:
	bm = m.G1
	Fn4423(m, bm+11177, bl, bm+2220)
	a = m.M
	k = 0
	u = bk
x:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		v = k
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		v = k
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = k
	goto d
r:
	switch l2 + -3 {
	case 0:
		aa = w
		ab = 0
		goto z
	case 1:
		ax = w
		goto A
	case 2:
		goto T
	default:
		goto L
	}
s:
	bM = m.G1
	aq = 0
	bN = Fn4566(m, l3, l1+l2<<2, b+64, b+96, l2, S, bM+11184, aq)
	a = m.M
	if bN < aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		l = ar
		goto U
	}
	bO = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < as {
		goto V
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = as + 1
V:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	l = at
U:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au != 0 {
		n = au
		goto W
	}
	bQ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[132])))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	n = x
W:
	if 2 < uint32(l2) {
		g = n
		e = l
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bR != 0 {
		goto Y
	}
	ak = l2
	goto k
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto s
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto t
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto u
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto v
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto w
Y:
	Y = l2 + 1
	if Y == 3 {
		g = n
		e = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bS == 0 {
		ak = Y
		goto k
	}
	Z = l2 + 2
	if Z == 3 {
		g = n
		e = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bT == 0 {
		ak = Z
		goto k
	}
	g = n
	e = l
	goto a
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ab != 0 {
		af = ab
		goto ah
	}
	bU = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aC {
		goto ai
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	af = aD
ah:
	if aa != 0 {
		g = aa
		e = af
		goto a
	}
	bW = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[132])))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	g = A
	e = af
	goto a
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	aa = ax
	ab = z
	goto z
T:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	ax = y
	goto A
M:
	aF = o + 5666
	goto N
O:
	aG = 3
	goto P
e:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[126])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ag, b8)
	a = m.M
	if p == 0 {
		goto am
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		f = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	f = p
B:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G28
	if cc == cd {
		goto an
	}
	q = f
	i = 0
	aS = b + 64 | 4
	aT = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aU = 0
	E = Fn4448(m, q, aS, aT, aU)
	a = m.M
	if i == aU {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if E == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	r = 1311
	c = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if c == 0 {
		j = r
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a1 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	a5 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[126])))
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aj, cf)
	a = m.M
	if s == 0 {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		h = s
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
	h = s
E:
	cj = m.Env.PyObject_SetItem(m, h, b1, c)
	a = m.M
	if cj < 0 {
		t = h
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be <= 1073741823 {
		goto au
	}
	k = bd
	u = d
	goto x
R:
	b4 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aI {
		d = D
		goto e
	}
	b5 = m.G5
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = aJ
	if aJ != 0 {
		d = D
		goto e
	}
	b6 = m.G5
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	d = D
	goto e
b:
	bk = d
	bl = j
	goto S
q:
	j = 1310
	goto b
am:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto av
	}
	b9 = m.G17
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aN = Fn4447(m, ag)
	a = m.M
	if aN == 0 {
		goto q
	}
	f = aN
	goto B
an:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	q = ah
	i = ai
	aS = b + 64
	aT = 4
	goto ao
au:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = be + 1
	k = bj
	u = d
	goto x
F:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if t == 0 {
		j = r
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		j = r
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		j = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = r
	goto b
at:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ay
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, a7, ch)
	a = m.M
	if ci == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a8 = Fn4447(m, aj)
	a = m.M
	if a8 != 0 {
		h = a8
		goto E
	}
az:
	t = 0
	goto F
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, bQ, c, x, bR, bS, ak, al, bT, bU, bV, bW, am, T, bX, an int32
	var bY, bZ, r, ao, u, b0, b1, b2, b3, ap, aq, ar, as, D, E, F int32
	var at, au, av, aw, b4, ax, U, b5, ay, b6, b7, b, s, b8, az, V int32
	var b9, aA, ca, cb, p, cc, cd, aB, aC, aD, ce, G, W, aE, d, cf int32
	var aF, X, cg, aG, ch, ci, k, cj, ck, cl, cm, cn, co, cp, cq, H int32
	var aH, aI, cr, I, aJ, aK, aL, l, cs, aM, ct, cu, aN, cv, cw, cx int32
	var cy, aO, A, aP, aQ, aR, aS, aT, aU, aV, aW, aX, Y, Z, aY, aZ int32
	var J, a0, a1, a2, cz, aa, cA, B, a3, a4, cB, cC, cD, a5, t, cE int32
	var a6, ab, cF, a7, cG, cH, K, L, a8, v, cI, a9, ac, cJ, ba, cK int32
	var cL, q, cM, cN, bb, bc, bd, cO, N, ad, be, w, n, bf, bg, bh int32
	var bi, bj, cP, bk, ae, cQ, bl, cR, cS, e, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, O, bm, bn, bo, c1, P, bp, bq, br, o, c2, bs, c3, c4 int32
	var bt, c5, c6, c7, c8, bu, C, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var af, ag, bE, bF, Q, bG, bH, R, S, bI, y, z, bJ, bK, bL, c9 int32
	var bM, ah, ai, bN, f, g, h, i, j, da, bO, db, bP int32
	aj = 0
	bQ = m.G0
	c = bQ - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bR {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
		bP = aj
	}
R:
	m.G0 = c + 16
	return bP
i:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = db
	goto R
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5574(m, l0)
	a = m.M
	goto i
a:
	Fn5547(m, g)
	a = m.M
	Fn5547(m, f)
	a = m.M
	Fn5547(m, i)
	a = m.M
	Fn5547(m, j)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if da == 0 {
		goto f
	}
	bO = m.G1
	Fn5667(m)
	a = m.M
	Fn5563(m, bO+92072, h, bO+2479)
	a = m.M
	goto f
j:
	bN = 0
	f = bN
	g = ah
	h = ai
	i = bN
	j = u
	goto a
o:
	ah = 0
	ai = bM
	goto j
b:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		goto f
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = bL + 1
	goto f
p:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if au == 0 {
		goto S
	}
	b4 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[138])))
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ay == 0 {
		goto T
	}
	b6 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, U, ax)
	a = m.M
	b = b6
U:
	s = 21
	if b == 0 {
		bM = s
		goto o
	}
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[139])))
	V = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aA == 0 {
		goto V
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, V, az)
	a = m.M
	p = ca
W:
	if p == 0 {
		ah = b
		ai = s
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cd = m.G29
	if cc != cd {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB <= 1073741823 {
		goto Y
	}
	d = p
k:
	cf = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[140])))
	X = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aG == 0 {
		goto Z
	}
	ch = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, X, aF)
	a = m.M
	k = ch
aa:
	if k != 0 {
		goto ab
	}
	f = 0
	g = b
	h = s
	i = d
	j = u
	goto a
g:
	at = 0
	f = D
	g = E
	h = F
	i = at
	j = at
	goto a
r:
	as = 0
	D = as
	E = as
	F = ar
	goto g
Q:
	if l2 != 0 {
		goto b
	}
	ar = 23
	goto r
P:
	if l2 != 0 {
		goto b
	}
	ar = 21
	goto r
O:
	bS = m.G5
	if l2 == bS {
		goto ac
	}
	ak = 19
	al = 0
	if l2 != 0 {
		goto ad
	}
	D = 0
	E = al
	F = ak
	goto g
ac:
	bW = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[135])))
	T = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if an == 0 {
		goto ae
	}
	bY = m.T0[an].(func(*base.Module, int32, int32) int32)(m, T, am)
	a = m.M
	r = bY
af:
	ao = 20
	u = 0
	if r == u {
		bM = ao
		goto o
	}
	b0 = m.G23
	if r == b0 {
		goto s
	}
	b1 = m.G24
	if r == b1 {
		goto s
	}
	b2 = m.G5
	if r != b2 {
		goto ag
	}
s:
	b3 = m.G23
	au = base.B2i32(r == b3)
	goto p
ad:
	bT = m.G1
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+56199)
	a = m.M
	D = 0
	E = al
	F = ak
	goto g
ae:
	bZ = m.Env.PyObject_GetAttr(m, T, am)
	a = m.M
	r = bZ
	goto af
ag:
	ap = 0
	aq = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ap <= aq {
		au = aq
		goto p
	}
	D = ap
	E = r
	F = ao
	goto g
t:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto b
S:
	a2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[136])))
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[137])))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cz, aa, cA)
	a = m.M
	if B == 0 {
		goto ah
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		t = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
	t = B
u:
	cE = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[138])))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a7 == 0 {
		goto ai
	}
	cG = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, ab, a6)
	a = m.M
	K = cG
aj:
	L = 23
	if K != 0 {
		goto ak
	}
	a8 = 0
	y = a8
	z = a8
c:
	f = y
	g = z
	h = L
	i = 0
	j = t
	goto a
T:
	b7 = m.Env.PyObject_GetAttr(m, U, ax)
	a = m.M
	b = b7
	goto U
V:
	cb = m.Env.PyObject_GetAttr(m, V, az)
	a = m.M
	p = cb
	goto W
v:
	if 1073741823 < W {
		d = G
		goto k
	}
	aE = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		d = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = G
	goto k
X:
	aD = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if aD != 0 {
		goto al
	}
	f = p
	g = b
	h = s
	i = 0
	j = u
	goto a
Y:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	G = p
	W = aC
	goto v
al:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	G = aD
	W = ce
	goto v
Z:
	ci = m.Env.PyObject_GetAttr(m, X, aF)
	a = m.M
	k = ci
	goto aa
ab:
	cj = m.G5
	if k == cj {
		ck = m.G1
		cl = m.G15
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		m.Env.PyErr_SetString(m, cm, ck+55479)
		a = m.M
		cn = m.G5
		f = 0
		g = b
		h = s
		i = d
		j = cn
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cp = m.G9
	if co != cp {
		goto am
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if cq != 1 {
		goto an
	}
	l = k
d:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cs)+64))
	if aM == 0 {
		goto ao
	}
	ct = m.G1
	cu = m.Env.Py_EnterRecursiveCall(m, ct+10679)
	a = m.M
	if cu != 0 {
		f = l
		g = b
		h = s
		i = d
		j = u
		goto a
	}
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, b, d, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aN != 0 {
		A = aN
		goto w
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		f = l
		g = b
		h = s
		i = d
		j = u
		goto a
	}
	cw = m.G1
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+42561)
	a = m.M
	f = l
	g = b
	h = s
	i = d
	j = u
	goto a
x:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = aL
	goto d
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		l = I
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		l = I
		goto d
	}
	aL = I
	goto x
y:
	f = 0
	g = b
	h = s
	i = d
	j = k
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cr = m.G9
	I = Fn5557(m, cr, c+12, -2147483647)
	a = m.M
	if I != 0 {
		goto ap
	}
	goto y
an:
	H = m.Env.PyDict_Copy(m, k)
	a = m.M
	if H == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		l = H
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI == 0 {
		aL = H
		goto x
	}
	l = H
	goto d
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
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
	aV = Fn5666(m, l0, A, c+4)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if aV == 1 {
		goto aq
	}
	Y = 0
	if aV != 0 {
		f = Y
		g = Y
		h = s
		i = Y
		j = u
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aZ
	if aZ != 0 {
		goto b
	}
	bJ = Z
	goto t
ao:
	aO = m.Env.PyObject_Call(m, b, d, l)
	a = m.M
	if aO == 0 {
		f = l
		g = b
		h = s
		i = d
		j = u
		goto a
	}
	A = aO
	goto w
aq:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
D:
	ah = 0
	ai = 23
	goto j
ah:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto ar
	}
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a4, cC)
	a = m.M
	if cD == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a5 = Fn5566(m, aa)
	a = m.M
	if a5 == 0 {
		goto D
	}
	t = a5
	goto u
ai:
	cH = m.Env.PyObject_GetAttr(m, ab, a6)
	a = m.M
	K = cH
	goto aj
ak:
	v = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if v == 0 {
		bI = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = K
	cI = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[139])))
	ac = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if ba == 0 {
		goto as
	}
	cK = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ac, a9)
	a = m.M
	q = cK
at:
	if q != 0 {
		goto au
	}
	bf = 0
av:
	f = 0
	g = bf
	h = L
	i = v
	j = t
	goto a
E:
	y = bI
	z = 0
	goto c
as:
	cL = m.Env.PyObject_GetAttr(m, ac, a9)
	a = m.M
	q = cL
	goto at
h:
	f = R
	g = 0
	h = L
	i = S
	j = t
	goto a
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	cP = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[140])))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bl == 0 {
		goto ax
	}
	cR = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ae, bk)
	a = m.M
	e = cR
ay:
	if e == 0 {
		bI = n
		goto E
	}
	cT = m.G5
	if e != cT {
		goto az
	}
	cU = m.G1
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+55479)
	a = m.M
	cX = m.G5
	R = n
	S = cX
	goto h
au:
	cM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cN = m.G29
	if cM != cN {
		goto aA
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if bb <= 1073741823 {
		goto aB
	}
	w = q
m:
	n = m.Env.PyNumber_Add(m, v, w)
	a = m.M
	if n != 0 {
		goto aw
	}
	bf = w
	goto av
H:
	if 1073741823 < ad {
		w = N
		goto m
	}
	be = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		w = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = N
	goto m
aA:
	bd = m.Env.PySequence_Tuple(m, q)
	a = m.M
	if bd == 0 {
		R = q
		S = v
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	N = bd
	ad = cO
	goto H
aB:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	N = q
	ad = bc
	goto H
ax:
	cS = m.Env.PyObject_GetAttr(m, ae, bk)
	a = m.M
	e = cS
	goto ay
az:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = m.G9
	if cY != cZ {
		goto aC
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c0 != 1 {
		goto aD
	}
	o = e
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	if bs == 0 {
		goto aE
	}
	c3 = m.G1
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+10679)
	a = m.M
	if c4 != 0 {
		y = n
		z = o
		goto c
	}
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, t, n, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bt != 0 {
		C = bt
		goto I
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		y = n
		z = o
		goto c
	}
	c6 = m.G1
	c7 = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+42561)
	a = m.M
	y = n
	z = o
	goto c
J:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = br
	goto e
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bo
	c1 = m.G9
	P = Fn5557(m, c1, c+12, -2147483647)
	a = m.M
	if P == bo {
		R = n
		S = e
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		o = P
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		o = P
		goto e
	}
	br = P
	goto J
aD:
	O = m.Env.PyDict_Copy(m, e)
	a = m.M
	if O == 0 {
		R = n
		S = e
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		o = O
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn == 0 {
		br = O
		goto J
	}
	o = O
	goto e
I:
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	bB = Fn5666(m, l0, C, c+4)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if bB == 1 {
		goto aF
	}
	af = 0
	if bB != 0 {
		f = af
		g = af
		h = L
		i = af
		j = u
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bE {
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF
	if bF == 0 {
		bJ = ag
		goto t
	}
	goto b
aE:
	bu = m.Env.PyObject_Call(m, t, n, o)
	a = m.M
	if bu == 0 {
		y = n
		z = o
		goto c
	}
	C = bu
	goto I
aF:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto i
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cc, b, cd, ah, ai, aC, aj, ce, cf, s, J, cg, ch, ci, K int32
	var aD, w, aE, k, L, cj, ck, cl, aF, aG, cm, aH, cn, aI, co, cp int32
	var g, aJ, aK, cq, cr, aL, aM, aN, N, cs, aO, ak, al, aP, ct, am int32
	var O, P, Q, aQ, R, d, x, aR, i, j, t, cu, cv, aS, cw, an int32
	var aT, ao, aU, aV, ap, aq, aW, aX, cx, cy, cz, aY, aZ, a0, a1, a2 int32
	var a3, a4, c, a5, a6, cA, cB, a7, a8, S, a9, cC, ba, ar, bb, bc int32
	var y, cD, cE, cF, cG, as, bd, be, cH, cI, cJ, T, bf, at, bg, au int32
	var bh, bi, z, A, bj, bk, h, bl, bm, cK, av, u, B, bn, cL, cM int32
	var bo, bp, bq, br, bs, e, f, bt, bu, bv, bw, bx, by, cN, cO, U int32
	var bz, bA, aw, bB, bC, cP, cQ, ax, bD, bE, bF, bG, l, cR, ay, cS int32
	var az, bH, bI, V, aA, bJ, bK, bL, cT, bM, bN, cU, cV, cW, bO, bP int32
	var bQ, W, bR, X, Y, Z, aa, ab, v, ac, ad, ae, af, bS, bT, C int32
	var D, E, F, G, bU, bV, n, o, p, q, r, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, H, ag, ca, cb, I int32
	var cX int64
	_, _, _, _, _ = ci, cl, cG, cJ, cW
	aB = 0
	cc = m.G0
	b = cc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	cd = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(cd)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	if l3 == aB {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto a
	}
	if ah == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 16104
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 102944
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+102398, b+48)
	a = m.M
a:
	b8 = m.G1
	Fn5790(m, b8+16071, 558, b8+1713)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		I = H
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		I = H
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		I = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	I = H
	goto c
b:
	b9 = m.G1
	Fn5790(m, b9+16071, 559, b9+1713)
	a = m.M
	H = aE
	goto w
Q:
	cm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[142])))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aI == 0 {
		goto R
	}
	co = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, w, aH)
	a = m.M
	g = co
S:
	if g != 0 {
		goto T
	}
	aJ = 0
	ak = aJ
	al = aJ
x:
	aP = 0
	n = ak
	o = aP
	p = 0
	q = al
	r = aP
d:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if n == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if r == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if p == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
U:
	if s == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
m:
	aE = 0
	k = m.Env.PyList_New(m, aE)
	a = m.M
	if k != 0 {
		goto Q
	}
	goto b
u:
	if l2 != 1 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	w = K
	goto m
v:
	aj = 0
	ce = m.G1
	cf = Fn5908(m, l3, l1+l2<<2, b+104, aj, b+100, l2, ah, ce+16104, aj)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cf < aj {
		goto U
	}
	if l2 != 0 {
		w = s
		goto m
	}
	if s != 0 {
		w = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 16104
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 102944
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, J+102398, b+80)
	a = m.M
	goto a
O:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	goto v
R:
	cp = m.Env.PyObject_GetAttr(m, w, aH)
	a = m.M
	g = cp
	goto S
e:
	aR = 0
	i = aR
	j = aR
	t = R
X:
	if x != 0 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu != cv {
		goto Z
	}
	if aS <= t {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cw+t<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if aT < 1073741824 {
		aV = aT
		ap = an
		goto z
	}
	aq = an
A:
	c = aq
	a5 = t + 1
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = m.G29
	if a6 == cA {
		goto ab
	}
	cB = m.G12
	if a6 != cB {
		goto ac
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a7 != 2 {
		y = a7
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a9 {
		ba = a8
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a9 + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = cC
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bb <= 1073741823 {
		au = ar
		bh = S
		bi = bb
		goto C
	}
	z = ar
	A = S
D:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		e = z
		f = A
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk == 0 {
		bq = z
		br = A
		bs = c
		goto E
	}
	e = z
	f = A
g:
	if j == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx + 1
ae:
	by = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	U = m.Env.PyObject_VectorcallMethod(m, cO, b+104, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aw = 0
	if U != 0 {
		goto af
	}
	bF = 0
ag:
	bG = 0
	ab = e
	v = f
	ac = bF
	ad = bG
	ae = aw
	af = bG
p:
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	C = ac
	D = ad
	E = ae
	F = af
	G = ab
ah:
	if G == 0 {
		n = C
		o = D
		p = E
		q = d
		r = F
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		n = C
		o = D
		p = E
		q = d
		r = F
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		n = C
		o = D
		p = E
		q = d
		r = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = C
	o = D
	p = E
	q = d
	r = F
	goto d
H:
	if 1073741823 < am {
		R = O
		d = P
		x = Q
		goto e
	}
	aQ = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		R = O
		d = P
		x = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = O
	d = P
	x = Q
	goto e
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	am = ct
	O = -1
	P = N
	Q = aO
	goto H
T:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G12
	if aK == cq {
		goto aj
	}
	cr = m.G29
	if aK != cr {
		goto ak
	}
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL <= 1073741823 {
		goto al
	}
	R = 0
	d = g
	x = 0
	goto e
ak:
	N = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if N != 0 {
		goto am
	}
	ak = g
	al = 0
	goto x
al:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	aN = 0
	am = aM
	O = aN
	P = g
	Q = aN
	goto H
am:
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	if aO != 0 {
		goto ai
	}
	ak = g
	al = N
	goto x
q:
	if j == 0 {
		C = X
		D = Y
		E = Z
		F = aa
		G = i
		goto ah
	}
	ab = i
	v = j
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto p
h:
	bR = 0
	X = c
	Y = bR
	Z = bR
	aa = W
	goto q
I:
	bQ = 0
	X = bQ
	Y = bO
	Z = bQ
	aa = bP
	goto q
an:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	cT = Fn5917(m)
	a = m.M
	if cT != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	bM = m.G1
	if u != 0 {
		goto ap
	}
	bN = 21592
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bM + bN
	cU = m.G35
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, bM+44210, b+32)
	a = m.M
ao:
	bO = 0
	bP = u
	goto I
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if j == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	H = k
	goto w
Y:
	aW = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aW != 0 {
		c = aW
		a5 = t
		goto aa
	}
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto f
	}
	cx = m.G30
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = Fn5825(m, aX, cy)
	a = m.M
	if cz != 0 {
		goto ar
	}
	aY = 0
	bO = aY
	bP = aY
	goto I
z:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
	aq = ap
	goto A
Z:
	if aS <= t {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aU {
		aq = ao
		goto A
	}
	aV = aU
	ap = ao
	goto z
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	goto an
E:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	e = bq
	f = br
	goto g
ac:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto as
	}
	W = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(au))) = bi + 1
	z = au
	A = bh
	goto D
at:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bf + 1
au:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= bg {
		z = at
		A = T
		goto D
	}
	au = at
	bh = T
	bi = bg
	goto C
B:
	if y < 3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cD = m.G1
	cE = m.G35
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+102482, b)
	a = m.M
	W = 0
	goto h
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc == 2 {
		goto at
	}
	y = bc
	goto B
av:
	as = 0
	if y < as {
		W = as
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bd = m.G1
	if y == 1 {
		goto aw
	}
	be = 21592
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + be
	cH = m.G35
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bd+44210, b+16)
	a = m.M
	W = as
	goto h
aw:
	be = 102944
	goto ax
as:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cK)+112))
	u = m.T0[av].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		bJ = 0
		goto L
	}
	B = m.T0[av].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if B == 0 {
		bJ = 1
		goto L
	}
	bn = 0
	cL = m.T0[av].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cM = Fn5914(m, cL, 2)
	a = m.M
	if !(bn <= cM) {
		X = bn
		Y = B
		Z = h
		aa = u
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		e = B
		f = u
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		e = B
		f = u
		goto g
	}
	bq = B
	br = u
	bs = h
	goto E
ay:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto az
	}
	ab = e
	v = f
	ac = U
	ad = ax
	ae = aw
	af = 0
	goto p
af:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + 1
aA:
	bC = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	ax = m.Env.PyObject_VectorcallMethod(m, cQ, b+104, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if ax != 0 {
		goto ay
	}
	bF = U
	goto ag
az:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	cR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cR <= ay {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ay + 1
	cS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(cS+ay<<2))) = l
	V = 0
t:
	aA = 0
	if V == aA {
		i = e
		j = f
		t = a5
		goto X
	}
	ab = e
	v = f
	ac = aA
	ad = aA
	ae = aw
	af = l
	goto p
aB:
	az = m.Env.PyList_Append(m, k, l)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		V = az
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		V = az
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	V = az
	goto t
ap:
	bN = 102944
	goto aq
}
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, F, bw, V, G, H, W, I, X, J, Y, bx, by, Z, t int32
	var aa, k, bz, K, bA, L, bB, N, ab, O, ac, P, ad, u, ae, v int32
	var bC, bD, bE, l, bF, af, ag, ah, c, bG, ai, bH, bI, aj, ak, bJ int32
	var al, bK, am, bL, bM, an, ao, bN, Q, bO, n, ap, aq, bP, bQ, bR int32
	var ar, e, bS, bT, R, S, as, at, au, av, o, aw, i, ax, g, ay int32
	var az, aA, aB, bU, aC, bV, aD, bW, bX, aE, aF, aG, aH, bY, T, bZ int32
	var p, aI, aJ, b0, b1, b2, aK, f, b3, aL, b4, aM, b5, b6, aN, aO int32
	var aP, h, b7, aQ, b8, aR, b9, ca, aS, aT, aU, cb, aV, cc, aW, cd int32
	var ce, cf, cg, aX, ch, aY, ci, aZ, cj, ck, cl, cm, a0, cn, a1, co int32
	var a2, cp, cq, cr, cs, a3, ct, a4, cu, a5, cv, cw, cx, cy, a6, a7 int32
	var a8, a9, q, r, ba, bb, d, bc, j, w, bd, be, x, bf, bg, y int32
	var bh, bi, z, bj, bk, U, A, cz, cA, cB, B, bl, bm, C, bn, bo int32
	var D, bp, bq, E, br, bs, bt, s int32
	var bu, cC, cD int64
	_, _ = bE, cB
	bv = m.G0
	b = bv - 112
	m.G0 = b
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	F = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	cC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, v+102398, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	bt = m.G1
	Fn7016(m, bt+75225, 85, bt+1873)
	a = m.M
	s = 0
d:
	m.G0 = b + 112
	return s
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21592
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, A+102398, b+32)
	a = m.M
	goto e
b:
	bF = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[148])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if ai == 0 {
		goto E
	}
	bH = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, af, ah)
	a = m.M
	aj = bH
F:
	ak = 0
	if ak <= aj {
		goto G
	}
	d = 92
a:
	bc = m.G1
	Fn7016(m, bc+75225, d, bc+1873)
	a = m.M
	j = ak
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		s = j
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		s = j
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		s = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = j
	goto d
n:
	if l2 != 3 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	u = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	l = u
	goto b
o:
	bx = m.G1
	by = Fn7148(m, l3, l1+l2<<2, b+64, b+96, l2, G, bx+78734)
	a = m.M
	if by < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		k = Z
		goto L
	}
	t = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	k = t
L:
	if 2 < uint32(l2) {
		l = k
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bz != 0 {
		goto N
	}
	U = l2
	goto i
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto q
N:
	K = l2 + 1
	if K == 3 {
		l = k
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bA == 0 {
		U = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		l = k
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bB == 0 {
		U = L
		goto i
	}
	l = k
	goto b
E:
	bI = m.Env.PyObject_SetAttr(m, c, af, ah)
	a = m.M
	aj = bI
	goto F
G:
	bJ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[149])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if am == 0 {
		goto R
	}
	bL = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, ag)
	a = m.M
	an = bL
S:
	if 0 <= an {
		goto T
	}
	d = 93
	goto a
R:
	bM = m.Env.PyObject_SetAttr(m, c, al, ag)
	a = m.M
	an = bM
	goto S
T:
	ao = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[150])))
	Q = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[151])))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bN, Q, bO)
	a = m.M
	if n == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		e = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	e = n
s:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G28
	if bS == bT {
		goto V
	}
	o = e
	aw = b + 68
	i = 0
	ax = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	g = Fn7014(m, o, aw, ax)
	a = m.M
	if i == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if g != 0 {
		goto X
	}
	d = 94
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto u
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aq, bQ)
	a = m.M
	if bR != 0 {
		goto Y
	}
	d = 94
	goto a
u:
	ar = Fn7019(m, Q)
	a = m.M
	if ar != 0 {
		e = ar
		goto s
	}
	d = 94
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
V:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	o = R
	aw = b + 64
	i = S
	ax = 2
	goto W
X:
	bU = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[152])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if aD == 0 {
		goto ab
	}
	bW = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, g)
	a = m.M
	aE = bW
ac:
	if 0 <= aE {
		goto ad
	}
	q = 94
	r = g
w:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		d = q
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = q
	goto a
ab:
	bX = m.Env.PyObject_SetAttr(m, c, aC, g)
	a = m.M
	aE = bX
	goto ac
ad:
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
	aH = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[150])))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[153])))
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bY, T, bZ)
	a = m.M
	if p == 0 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		f = p
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
	f = p
y:
	b3 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[154])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aM == 0 {
		goto af
	}
	b5 = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, f)
	a = m.M
	aN = b5
ag:
	if 0 <= aN {
		goto ah
	}
	q = 95
	r = f
	goto w
ae:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto z
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	d = 95
	goto a
z:
	aK = Fn7019(m, T)
	a = m.M
	if aK != 0 {
		f = aK
		goto y
	}
	d = 95
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	b6 = m.Env.PyObject_SetAttr(m, c, aL, f)
	a = m.M
	aN = b6
	goto ag
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = 96
		goto a
	}
	b7 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[155])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aR == 0 {
		goto aj
	}
	b9 = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, h)
	a = m.M
	aS = b9
ak:
	if 0 <= aS {
		goto al
	}
	q = 96
	r = h
	goto w
aj:
	ca = m.Env.PyObject_SetAttr(m, c, aQ, h)
	a = m.M
	aS = ca
	goto ak
al:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	cb = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[156])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if aW == 0 {
		goto am
	}
	cd = m.G24
	ce = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, cd)
	a = m.M
	aX = ce
an:
	if 0 <= aX {
		goto ao
	}
	d = 97
	goto a
am:
	cf = m.G24
	cg = m.Env.PyObject_SetAttr(m, c, aV, cf)
	a = m.M
	aX = cg
	goto an
ao:
	ch = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[157])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aZ == 0 {
		goto ap
	}
	cj = m.G24
	ck = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, cj)
	a = m.M
	a0 = ck
aq:
	if 0 <= a0 {
		goto ar
	}
	d = 98
	goto a
ap:
	cl = m.G24
	cm = m.Env.PyObject_SetAttr(m, c, aY, cl)
	a = m.M
	a0 = cm
	goto aq
ar:
	cn = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[158])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if a2 == 0 {
		goto as
	}
	cp = m.G24
	cq = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, cp)
	a = m.M
	a3 = cq
at:
	if 0 <= a3 {
		goto au
	}
	d = 99
	goto a
as:
	cr = m.G24
	cs = m.Env.PyObject_SetAttr(m, c, a1, cr)
	a = m.M
	a3 = cs
	goto at
au:
	ct = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[159])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if a5 == 0 {
		goto av
	}
	cv = m.G24
	cw = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, cv)
	a = m.M
	a6 = cw
aw:
	if 0 <= a6 {
		goto ax
	}
	d = 100
	goto a
av:
	cx = m.G24
	cy = m.Env.PyObject_SetAttr(m, c, a4, cx)
	a = m.M
	a6 = cy
	goto aw
ax:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		j = a7
		goto r
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	j = a9
	goto r
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bd, b, be, O, P, X, Q, bf, bg, j, y, bh, bi, bj, z int32
	var Y, c, A, Z, aa, bk, bl, ab, g, ac, ad, s, bm, bn, bo, bp int32
	var B, bq, br, bs, ae, af, C, ag, ah, k, ai, aj, ak, bt, bu, al int32
	var i, am, an, t, R, f, bv, u, ao, bw, bx, by, ap, aq, ar, as int32
	var bz, bA, bB, bC, h, D, bD, bE, at, au, av, S, E, T, aw, ax int32
	var ay, bF, bG, v, az, aA, bH, aB, aC, bI, F, aD, bJ, bK, bL, bM int32
	var bN, aE, bO, aF, bP, bQ, U, aG, aH, aI, bR, bS, w, aJ, aK, bT int32
	var aL, aM, bU, l, aN, bV, bW, bX, bY, aO, bZ, b0, G, aP, aQ, b1 int32
	var aR, aS, H, aT, b2, b3, b4, b5, b6, aU, b7, aV, b8, b9, o, ca int32
	var aW, cb, aX, cc, cd, I, V, ce, cf, aY, aZ, cg, ch, p, a0, a1 int32
	var ci, J, a2, cj, a3, ck, cl, a4, a5, a6, d, e, a7, q, r, K int32
	var L, a8, a9, n, N, ba, bb, bc, x int32
	var cm int64
	_, _, _, _, _, _ = bj, bs, by, bL, bX, b4
	W = 0
	bd = m.G0
	b = bd - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	be = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	if l3 == W {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + 102944
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, B+102398, b+64)
	a = m.M
b:
	bc = m.G1
	Fn8996(m, bc+6286, 135, bc+2734)
	a = m.M
	x = 0
e:
	m.G0 = b + 144
	return x
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if N == 0 {
		x = n
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		x = n
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		x = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	x = n
	goto e
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		n = L
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		n = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	n = L
	goto f
d:
	if q == 0 {
		n = r
		goto f
	}
	K = q
	L = r
	goto k
a:
	a7 = m.G1
	Fn8996(m, a7+6286, d, a7+2734)
	a = m.M
	q = e
	r = 0
	goto d
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		d = s
		e = C
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		d = s
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = s
	e = C
	goto a
l:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		goto E
	}
	if 1073741823 < k {
		goto m
	}
	ai = k + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	ak = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	al = 0
	i = m.Env.PyObject_VectorcallMethod(m, bu, b+128, int32(-2147483646), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if i == 0 {
		d = s
		e = al
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	if t == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t == 0 {
		R = i
		goto o
	}
	f = i
c:
	bv = m.G5
	if f == bv {
		goto G
	}
	u = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if u != 0 {
		goto H
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 46039
	bw = m.G18
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, ao+55644, b+48)
	a = m.M
	d = 139
	e = f
	goto a
I:
	C = 0
	ag = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ag < C {
		goto D
	}
	ah = ag
	goto l
J:
	if j == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
K:
	aa = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ab = 0
	g = m.Env.PyObject_VectorcallMethod(m, bl, b+128, int32(-2147483646), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	s = 137
	if g == 0 {
		d = s
		e = ab
		goto a
	}
	bm = m.G23
	if g == bm {
		goto q
	}
	bn = m.G24
	if g == bn {
		goto q
	}
	bo = m.G5
	if g != bo {
		goto I
	}
q:
	bp = m.G23
	ah = base.B2i32(g == bp)
	goto l
i:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	c = z
	goto h
j:
	Q = 0
	bf = m.G1
	bg = Fn9058(m, l3, l1+l2<<2, b+128, Q, b+124, l2, O, bf+6313, Q)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg < Q {
		goto J
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 102944
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, y+102398, b+96)
	a = m.M
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	goto j
o:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = R
	goto c
E:
	if 1073741823 < k {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		f = g
		goto c
	}
	R = g
	goto o
N:
	if S <= 1073741823 {
		goto O
	}
	d = D
	e = f
	goto a
G:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
P:
	ay = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bG, b+128, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bH = m.G5
	if v != 0 {
		goto Q
	}
	d = 140
	e = bH
	goto a
H:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if ar == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto s
	}
	bz = m.T0[as].(func(*base.Module, int32, int32) int32)(m, u, f)
	a = m.M
	h = bz
t:
	D = 139
	if h != 0 {
		goto R
	}
	d = D
	e = f
	goto a
s:
	if aq == 0 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bA != 0 {
		bB = Fn9075(m, u, f)
		a = m.M
		h = bB
		goto t
	}
S:
	bC = Fn9076(m, u, f)
	a = m.M
	h = bC
	goto t
R:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bE = m.G11
	if bD != bE {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if at <= 1073741823 {
		goto U
	}
	q = f
	r = h
	goto d
u:
	if T <= 1073741823 {
		goto V
	}
	q = f
	r = E
	goto d
T:
	av = m.Env.PyObject_Str(m, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if av == 0 {
		goto N
	}
	E = av
	T = S
	goto u
U:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	E = h
	T = au
	goto u
V:
	aw = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		q = f
		r = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = f
	r = E
	goto d
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bI = m.G5
	if v == bI {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if F != 0 {
		goto X
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 46674
	bJ = m.G18
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aD+55644, b+32)
	a = m.M
	bM = m.G5
	d = 141
	e = bM
	goto a
W:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
Y:
	aI = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bS, b+128, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bT = m.G5
	if w != 0 {
		goto Z
	}
	d = 142
	e = bT
	goto a
X:
	bN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[169])))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aF == 0 {
		goto aa
	}
	bP = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, F, aE)
	a = m.M
	U = bP
ab:
	aG = m.G5
	if U != 0 {
		K = aG
		L = U
		goto k
	}
	d = 141
	e = aG
	goto a
aa:
	bQ = m.Env.PyObject_GetAttr(m, F, aE)
	a = m.M
	U = bQ
	goto ab
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	bU = m.G5
	if w == bU {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if l != 0 {
		goto ac
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 46674
	bV = m.G18
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, aN+55644, b+16)
	a = m.M
	bY = m.G5
	d = 143
	e = bY
	goto a
g:
	H = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if H != 0 {
		goto ad
	}
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 46674
	b2 = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, aT+55644, b)
	a = m.M
	b5 = m.G5
	d = 145
	e = b5
	goto a
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	G = m.Env.PyObject_VectorcallMethod(m, b0, b+128, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	b1 = m.G5
	if G == 0 {
		d = 143
		e = b1
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
ad:
	b6 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[165])))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aV == 0 {
		goto af
	}
	b8 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, H, aU)
	a = m.M
	o = b8
ag:
	ca = m.G5
	if o != 0 {
		goto ah
	}
	d = 145
	e = ca
	goto a
af:
	b9 = m.Env.PyObject_GetAttr(m, H, aU)
	a = m.M
	o = b9
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	aW = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	aX = b + 132
	cc = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[167])))
	cd = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(cd)))
	V = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if cc != V {
		goto ai
	}
	aY = 24
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(I+aY)))
	if aZ == 0 {
		goto z
	}
	cg = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, aX, -2147483646, 0)
	a = m.M
	p = cg
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	ci = m.G5
	J = 144
	if p == 0 {
		d = J
		e = ci
		goto a
	}
	Fn9071(m, p)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	cj = m.G5
	if 1073741823 < a2 {
		d = J
		e = cj
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	ck = m.G5
	if a3 != 0 {
		d = J
		e = ck
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cl = m.G5
	d = J
	e = cl
	goto a
z:
	ch = m.Env.PyObject_VectorcallDict(m, I, aX, int32(-2147483646), int32(0))
	a = m.M
	p = ch
	goto ak
ai:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if ce&8 == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)+28))
	aY = cf
	goto aj
O:
	a4 = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		d = D
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = D
	e = f
	goto a
}
func Fn9239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, c, Y, bz, I, bA, q, Z, aa, bB, bC, bD, ab, f, bE, bF int32
	var bG, bH, ac, ad, ae, af, ag, bI, ah, bJ, J, bK, r, ai, aj, bL int32
	var bM, bN, ak, bO, K, bP, s, al, am, bQ, bR, bS, an, i, bT, bU int32
	var L, N, ao, ap, aq, ar, t, o, as, at, bV, bW, au, av, aw, ax int32
	var ay, j, bX, az, bY, aA, bZ, b0, d, aB, aC, b1, u, b2, b3, O int32
	var b4, b5, b6, b7, k, b8, b9, ca, cb, cc, P, aD, aE, v, aF, aG int32
	var cd, aH, ce, Q, cf, w, aI, aJ, cg, ch, ci, aK, cj, R, ck, x int32
	var aL, aM, cl, cm, cn, aN, S, aO, aP, h, co, aQ, cp, aR, cq, cr int32
	var e, E, aS, aT, aU, cs, T, ct, y, aV, aW, cu, cv, cw, aX, p int32
	var aY, cx, cy, aZ, a0, a1, a2, a3, a4, a5, n, a6, cz, U, cA, z int32
	var a7, a8, cB, cC, cD, a9, l, cE, ba, cF, bb, cG, cH, g, bc, bd int32
	var be, bf, cI, cJ, bg, bh, V, bi, bj, bk, bl, b, bm, bn, bo, A int32
	var F, G, bp, bq, H, W, br, bs, bt, bu, X, B, C, bv, bw, bx int32
	var D int32
	by = m.G0
	c = by - 16
	m.G0 = c
	Y = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[171])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[172])))
	bA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bz, I, bA)
	a = m.M
	if q == 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		f = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	f = q
j:
	bE = m.G23
	if f == bE {
		goto k
	}
	bF = m.G24
	if f == bF {
		goto k
	}
	bG = m.G5
	if f != bG {
		goto P
	}
k:
	bH = m.G23
	ae = base.B2i32(f == bH)
Q:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	bI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[171])))
	if ae == 0 {
		goto R
	}
	bJ = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[175])))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ah, J, bK)
	a = m.M
	if r == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		j = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
	j = r
m:
	bX = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[179])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aA == 0 {
		goto T
	}
	bZ = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	d = bZ
U:
	if d != 0 {
		goto V
	}
	A = j
	F = 0
	G = 469
n:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if F == 0 {
		goto W
	}
	H = F
	W = 0
	br = G
X:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	bu = m.G1
	Fn9135(m, bu+56843, br, bu+2760)
	a = m.M
	X = 0
	if W == X {
		D = X
		goto c
	}
	B = X
	C = W
q:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		D = B
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		D = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	D = B
c:
	m.G0 = c + 16
	return D
g:
	D = 0
	goto c
W:
	bx = m.G1
	Fn9135(m, bx+56843, G, bx+2760)
	a = m.M
	goto g
r:
	A = e
	F = e
	G = 470
	goto n
Y:
	if 1073741823 < E {
		goto s
	}
	bn = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bo = m.G1
	Fn9135(m, bo+56843, 470, bo+2760)
	a = m.M
	goto g
a:
	bm = m.G1
	Fn9135(m, bm+56843, b, bm+2760)
	a = m.M
	goto g
O:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto t
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aa, bC)
	a = m.M
	if bD != 0 {
		goto Z
	}
	b = 468
	goto a
t:
	ab = Fn9137(m, I)
	a = m.M
	if ab != 0 {
		f = ab
		goto j
	}
	b = 468
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
P:
	ac = 0
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ac <= ad {
		ae = ad
		goto Q
	}
	A = f
	F = ac
	G = 468
	goto n
b:
	a6 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[171])))
	U = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[175])))
	cA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cz, U, cA)
	a = m.M
	if z == 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		l = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
	l = z
u:
	cE = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[176])))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bb == 0 {
		goto ab
	}
	cG = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l, ba)
	a = m.M
	g = cG
ac:
	if g != 0 {
		goto ad
	}
	H = l
	W = n
	br = 475
	goto X
R:
	bO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[173])))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, ah, K, bP)
	a = m.M
	if s == 0 {
		goto ae
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		i = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	i = s
v:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = m.G28
	if bT == bU {
		goto af
	}
	t = i
	o = 0
	as = c + 8
	at = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW
	au = Fn9127(m, t, as, at)
	a = m.M
	if o == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if au != 0 {
		n = au
		goto b
	}
	b = 474
	goto a
S:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto x
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aj, bM)
	a = m.M
	if bN != 0 {
		goto ah
	}
	b = 469
	goto a
x:
	ak = Fn9137(m, J)
	a = m.M
	if ak != 0 {
		j = ak
		goto m
	}
	b = 469
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ae:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto y
	}
	bQ = m.G17
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, am, bR)
	a = m.M
	if bS != 0 {
		goto ai
	}
	b = 474
	goto a
y:
	an = Fn9137(m, K)
	a = m.M
	if an != 0 {
		i = an
		goto v
	}
	b = 474
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
af:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	t = L
	o = N
	as = c + 4
	at = 2
	goto ag
T:
	b0 = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	d = b0
	goto U
V:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	b1 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[180])))
	b2 = m.G5
	if u != b2 {
		goto al
	}
	b3 = m.G5
	if d != b3 {
		goto d
	}
	v = 1
e:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	cd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[171])))
	if v == 0 {
		goto am
	}
	ce = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[175])))
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, aH, Q, cf)
	a = m.M
	if w == 0 {
		goto an
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		h = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aI + 1
	h = w
C:
	co = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[176])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aR == 0 {
		goto ao
	}
	cq = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, h, aQ)
	a = m.M
	e = cq
ap:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto Y
	}
	if 1073741823 < E {
		goto D
	}
	aS = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT + 1
aq:
	aU = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[171])))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[181])))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cs, T, ct)
	a = m.M
	if y == 0 {
		goto ar
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		p = y
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
	p = y
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	aY = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aZ = m.Env.PyObject_VectorcallMethod(m, cy, c+4, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if aZ != 0 {
		n = aZ
		goto b
	}
	b = 470
	goto a
I:
	S = 469
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		b = S
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		b = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = S
	goto a
d:
	k = m.Env.PyObject_RichCompare(m, d, u, int32(2))
	a = m.M
	if k == 0 {
		goto I
	}
	b8 = m.G23
	if k == b8 {
		goto J
	}
	b9 = m.G24
	if k == b9 {
		goto J
	}
	ca = m.G5
	if k != ca {
		goto as
	}
J:
	cb = m.G23
	P = base.B2i32(k == cb)
at:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto K
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if P < 0 {
		goto I
	}
	v = P
	goto e
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = m.G22
	if O == b4 {
		goto d
	}
	b5 = m.G25
	if O != b5 {
		goto au
	}
	if d != u {
		goto d
	}
	v = 1
	goto e
au:
	b6 = m.G11
	if O != b6 {
		goto d
	}
	if d == u {
		v = 1
		goto e
	}
	b7 = m.Env.PyUnicode_Equal(m, d, u)
	a = m.M
	v = base.B2i32(b7 != 0)
	goto e
as:
	cc = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	P = cc
	goto at
am:
	cj = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[181])))
	ck = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aH, R, ck)
	a = m.M
	if x == 0 {
		goto av
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		n = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	n = x
	goto b
an:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto L
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aJ, ch)
	a = m.M
	if ci != 0 {
		goto aw
	}
	b = 470
	goto a
L:
	aK = Fn9137(m, Q)
	a = m.M
	if aK != 0 {
		h = aK
		goto C
	}
	b = 470
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
av:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto M
	}
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aM, cm)
	a = m.M
	if cn != 0 {
		goto ax
	}
	b = 472
	goto a
M:
	aN = Fn9137(m, R)
	a = m.M
	if aN != 0 {
		n = aN
		goto b
	}
	b = 472
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ao:
	cr = m.Env.PyObject_GetAttr(m, h, aQ)
	a = m.M
	e = cr
	goto ap
ar:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ay
	}
	cu = m.G17
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aW, cv)
	a = m.M
	if cw == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aX = Fn9137(m, T)
	a = m.M
	if aX == 0 {
		goto r
	}
	p = aX
	goto E
f:
	bl = m.G1
	Fn9135(m, bl+56843, 475, bl+2760)
	a = m.M
	B = 0
	C = n
	goto q
aa:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto az
	}
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a8, cC)
	a = m.M
	if cD == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a9 = Fn9137(m, U)
	a = m.M
	if a9 == 0 {
		goto f
	}
	l = a9
	goto u
ab:
	cH = m.Env.PyObject_GetAttr(m, l, ba)
	a = m.M
	g = cH
	goto ac
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto N
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	bf = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	bg = m.Env.PyObject_VectorcallMethod(m, cJ, c+4, int32(-2147483645), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto i
	}
	V = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		bj = V
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi
aB:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if bg != 0 {
		B = bg
		C = n
		goto q
	}
	goto f
	goto f
}
func Fn10596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bz, b, bA, Q, R, am, S, bB, bC, r, A, bD, bE, bF, B int32
	var an, c, C, ao, bG, bH, D, bI, bJ, bK, ap, aq, E, bL, T, s int32
	var bM, ar, U, as, V, at, bN, v, j, k, au, av, bO, bP, g, aw int32
	var ax, ay, az, bQ, bR, x, aA, W, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, l, aO, aP, f, aQ, bS, F, t, o, bT, aR int32
	var bU, bV, bW, bX, bY, X, aS, Y, aT, bZ, aU, Z, aV, b0, b1, aa int32
	var aW, h, p, b2, b3, ab, b4, b5, b6, ac, aX, aY, b7, n, i, G int32
	var aZ, H, a0, ad, a1, b8, b9, ca, cb, cc, cd, ce, ae, cf, cg, a2 int32
	var a3, a4, ch, ci, a5, cj, af, a6, ck, cl, ag, q, ah, a7, a8, ai int32
	var cm, cn, y, a9, ba, w, bb, bc, d, e, bd, I, be, bf, bg, bh int32
	var bi, bj, J, bk, bl, K, bm, bn, L, bo, bp, bq, br, N, bs, bt int32
	var bu, co, aj, ak, O, bv, u, P, bw, bx, by, z int32
	var cp int64
	_, _ = bF, bK
	al = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bA = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	if l3 == al {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 18833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 102944
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+102398, b)
	a = m.M
c:
	by = m.G1
	Fn10340(m, by+18820, 1209, by+2409)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		z = u
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		z = u
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		z = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = u
	goto e
x:
	if 1073741823 < ak {
		u = O
		goto f
	}
	bv = ak + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv
	if bv != 0 {
		u = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	u = O
	goto f
y:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+88))
	bS = m.G81
	F = 1216
	if aQ == f {
		d = f
		e = F
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	o = *(*int32)(unsafe.Add(a, uint32(bS)))
	if t == o {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if aR&67108864 == 0 {
		goto J
	}
	bU = Fn10487(m, t, o)
	a = m.M
	aa = bU
z:
	if aa == 0 {
		d = f
		e = F
		goto a
	}
i:
	aW = m.G1
	Fn10340(m, aW+18820, 1216, aW+2409)
	a = m.M
	Fn10481(m, E, b+76, b+68, b+72)
	a = m.M
	h = 1218
	p = m.Env.PyObject_Repr(m, c)
	a = m.M
	if p == 0 {
		d = f
		e = h
		goto a
	}
	b2 = m.G5
	b3 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[184])))
	if p == b2 {
		goto K
	}
	b4 = m.G5
	if ab != b4 {
		goto L
	}
K:
	b5 = m.Env.PyNumber_Add(m, ab, p)
	a = m.M
	ac = b5
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if ac != 0 {
		goto N
	}
	d = p
	e = h
a:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = v
	if I == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	bu = m.G1
	Fn10340(m, bu+18820, e, bu+2409)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = c
	ak = co
	O = 0
	goto x
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		u = l
		goto f
	}
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	aj = l
	ak = aP
	O = l
	goto x
O:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = bL
P:
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	if s == 0 {
		goto Q
	}
	bM = m.G5
	if s != bM {
		goto R
	}
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ar != 0 {
		T = ar
		goto P
	}
	U = 0
	v = U
	j = U
	k = U
S:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
T:
	av = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bP, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if g == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
U:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	x = m.Env.PyObject_VectorcallMethod(m, bR, b+56, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA < 1073741824 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
r:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if x == aE {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	if j == aH {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if k == 0 {
		l = x
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		l = x
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		l = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = x
	goto d
W:
	if r == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
u:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
X:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&16 != 0 {
		goto O
	}
	l = c
	goto d
v:
	if l2 != 1 {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	c = B
	goto u
w:
	S = 0
	bB = m.G1
	bC = Fn10470(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bB+18833, S)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bC < S {
		goto W
	}
	if l2 != 0 {
		c = r
		goto u
	}
	if r != 0 {
		c = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 18833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 102944
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, A+102398, b+32)
	a = m.M
	goto c
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto w
R:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
aa:
	V = *(*int32)(unsafe.Add(a, uint32(s)+4))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ab:
	bN = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	v = s
	j = V
	k = bN
	goto S
V:
	W = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = W
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto r
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB
	goto ad
J:
	bV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto g
	}
	if -1 < aR {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if bX&1073741824 == 0 {
		goto g
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if bY&64 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if X == 0 {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aS < 1 {
		d = f
		e = F
		goto a
	}
	Y = X + 16
	aT = aS
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bZ == o {
		goto i
	}
	aU = aT + -1
	if aU == 0 {
		d = f
		e = F
		goto a
	}
	Y = Y + 4
	aT = aU
	goto af
g:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	aa = b1
	goto z
ae:
	Z = t
ag:
	if Z == 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	if aV != o {
		Z = aV
		goto ag
	}
	goto i
ah:
	b0 = m.G20
	aa = base.B2i32(o == b0)
	goto z
L:
	b6 = m.Env.PyUnicode_Concat(m, ab, p)
	a = m.M
	ac = b6
	goto M
N:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	b7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[188])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G != 0 {
		goto ai
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aZ < 1073741824 {
		ad = n
		a1 = aZ
		goto D
	}
	q = n
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	cm = m.G81
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	y = Fn10330(m, cn, b+60, -2147483647)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if y == 0 {
		d = ai
		e = h
		goto a
	}
	w = 0
	Fn10373(m, y, w, w, w)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		d = w
		e = h
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		d = w
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = w
	e = h
	goto a
aj:
	if G <= H^2147483647 {
		goto ak
	}
	b8 = m.G1
	b9 = m.G32
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+11322)
	a = m.M
	d = f
	e = h
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 1
	q = ad
	goto h
ai:
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H != 0 {
		goto aj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= a0 {
		q = i
		goto h
	}
	ad = i
	a1 = a0
	goto D
ak:
	if i == n {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if cb != 1 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cc != -1 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = m.G11
	if cd != ce {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ae&3 != 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = m.G11
	if cf != cg {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = 2
	a4 = 7
	if uint32(int32(uint32(ae)>>(uint(a3)%32))&a4) < uint32(int32(uint32(a2)>>(uint(a3)%32))&a4) {
		goto b
	}
	if ae&64 == 0 {
		goto al
	}
	if a2&64 == 0 {
		goto b
	}
al:
	ch = m.Env.PyUnicode_Resize(m, b+64, H+G)
	a = m.M
	if ch != 0 {
		d = f
		e = h
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = 0
	cj = m.Env.PyUnicode_CopyCharacters(m, ci, G, n, a5, H)
	a = m.M
	if a5 <= cj {
		goto am
	}
	d = 0
	e = h
	goto a
G:
	if ag == 0 {
		d = f
		e = h
		goto a
	}
	q = ag
	goto h
b:
	cl = m.Env.PyUnicode_Concat(m, i, n)
	a = m.M
	ag = cl
	goto G
am:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		q = af
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = ck
	goto G
}
func Fn10819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, bF, b, bG, ah, ai, aA, bH, bI, z, K, bJ, bK, bL, L, aB int32
	var C, bM, aC, bN, aD, bO, N, bP, bQ, bR, aE, aF, bS, f, aj, aG int32
	var O, D, aH, aI, bT, bU, h, E, ak, bV, aJ, aK, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, P, Q, b7, al, R, aL, d, aM, aN int32
	var aO, aP, aQ, b8, b9, i, aR, am, ca, aS, aT, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, S, aU, cm, T, an, aV, c, aW, ao, aX int32
	var aY, aZ, cn, co, j, a0, a1, a2, a3, ap, cp, a4, a5, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, U, cB, V, aq, a6, e, ar, as int32
	var a7, a8, at, cC, cD, k, au, cE, a9, ba, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, W, bb, cQ, X, av, bc, g, aw, bd, be, cR int32
	var cS, l, ax, cT, bf, bg, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, Y, c5, Z, ay, bh, n, c6, aa, bi, c7, c8, c9, da, db, bj int32
	var F, G, H, I, bk, bl, bm, ab, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, ac, ad, ae, af, by, o, p, q, r, s, dc, dd, de int32
	var df, dg, t, u, v, w, x, y, bz, B, bA, bB, A, ag, bC, bD int32
	var bE, J int32
	var dh int64
	_, _, _ = bL, bR, dg
	az = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	bG = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	if l3 == az {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 102944
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, N+102398, b+16)
	a = m.M
c:
	bE = m.G1
	Fn10645(m, bE+84144, 331, bE+2510)
	a = m.M
	J = 0
d:
	m.G0 = b + 128
	return J
p:
	if f == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if aG != 0 {
		goto I
	}
	O = 0
	o = O
	p = O
	q = O
	r = O
	s = aj
a:
	dc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+60018, b)
	a = m.M
	t = o
	u = 0
	v = p
	w = q
	x = r
	y = 0
b:
	Fn10620(m, u)
	a = m.M
	Fn10620(m, x)
	a = m.M
	Fn10620(m, t)
	a = m.M
	Fn10620(m, v)
	a = m.M
	Fn10620(m, w)
	a = m.M
	Fn10620(m, y)
	a = m.M
	bz = m.G1
	Fn10645(m, bz+84144, 333, bz+2510)
	a = m.M
	B = 0
f:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		A = B
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		A = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = B
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		J = A
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bC {
		J = A
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD
	if bD != 0 {
		J = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	J = A
	goto d
J:
	bS = m.Env.PyObject_GetAttr(m, C, aC)
	a = m.M
	f = bS
	goto p
K:
	if z == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
h:
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[190])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto J
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, C, aC)
	a = m.M
	f = bO
	goto p
n:
	if l2 != 1 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	C = L
	goto h
o:
	bH = m.G1
	bI = Fn10745(m, l3, l1+l2<<2, b+80, b+76, l2, ah, bH+84154)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bI < 0 {
		goto K
	}
	if l2 != 0 {
		C = z
		goto h
	}
	if z != 0 {
		C = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, K+102398, b+48)
	a = m.M
	goto c
F:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aA {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aA + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto o
q:
	by = 0
	o = aM
	p = by
	q = by
	r = d
	s = aN
	goto a
e:
	t = ac
	u = ad
	v = ae
	w = af
	x = d
	y = 0
	goto b
H:
	bx = m.G1
	Fn10645(m, bx+84144, 332, bx+2510)
	a = m.M
	A = 0
	goto g
I:
	D = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == D {
		o = D
		p = D
		q = D
		r = D
		s = aj
		goto a
	}
	aI = 0
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[191])))
	h = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	if h == 0 {
		E = 0
		t = aI
		u = E
		v = E
		w = E
		x = E
		y = E
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = m.G11
	if ak != bV {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ <= 1073741823 {
		goto O
	}
	d = h
i:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aO == aM {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto q
	}
	aQ = 0
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[193])))
	i = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, b9)
	a = m.M
	if i != 0 {
		goto P
	}
	aR = 0
	a0 = aR
	a1 = aQ
	a2 = aR
Q:
	a3 = 0
	t = a0
	u = a3
	v = a1
	w = a2
	x = d
	y = a3
	goto b
r:
	if 1073741823 < al {
		d = R
		goto i
	}
	aL = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		d = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = R
	goto i
N:
	bW = m.G25
	if ak != bW {
		goto R
	}
	bX = m.G25
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	P = bZ
s:
	if P != 0 {
		goto S
	}
	Q = 0
	t = aI
	u = h
	v = Q
	w = Q
	x = Q
	y = Q
	goto b
O:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	al = aK
	R = h
	goto r
R:
	b0 = m.G22
	if ak == b0 {
		b1 = m.G22
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		P = b3
		goto s
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[192])))
	b6 = m.Env.PyObject_Format(m, h, b5)
	a = m.M
	P = b6
	goto s
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	al = b7
	R = P
	goto r
T:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = m.G11
	if ap != cp {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 <= 1073741823 {
		goto V
	}
	e = j
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)+56))
	if a7 == ar {
		o = c
		p = e
		q = ar
		r = d
		s = as
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		o = c
		p = e
		q = ar
		r = d
		s = as
		goto a
	}
	at = 0
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[194])))
	k = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, cD)
	a = m.M
	if k != 0 {
		goto W
	}
	ac = c
	ad = at
	ae = e
	af = 0
	goto e
P:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ca = m.G11
	if am != ca {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS <= 1073741823 {
		goto Y
	}
	c = i
k:
	aW = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aX != 0 {
		goto Z
	}
	o = c
	p = aW
	q = 0
	r = d
	s = ao
	goto a
t:
	if 1073741823 < an {
		c = T
		goto k
	}
	aV = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		c = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = T
	goto k
X:
	cb = m.G25
	if am != cb {
		goto aa
	}
	cc = m.G25
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = ce
u:
	if S != 0 {
		goto ab
	}
	aU = 0
	ac = aU
	ad = i
	ae = aQ
	af = aU
	goto e
Y:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	T = i
	an = aT
	goto t
aa:
	cf = m.G22
	if am == cf {
		cg = m.G22
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		S = ci
		goto u
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[192])))
	cl = m.Env.PyObject_Format(m, i, ck)
	a = m.M
	S = cl
	goto u
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	T = S
	an = cm
	goto t
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		o = c
		p = aW
		q = 0
		r = d
		s = ao
		goto a
	}
	aZ = 0
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[195])))
	j = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, co)
	a = m.M
	if j != 0 {
		goto T
	}
	a0 = c
	a1 = 0
	a2 = aZ
	goto Q
v:
	if 1073741823 < aq {
		e = V
		goto j
	}
	a6 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		e = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = V
	goto j
U:
	cq = m.G25
	if ap != cq {
		goto ac
	}
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	U = ct
w:
	if U != 0 {
		goto ad
	}
	ac = c
	ad = j
	ae = 0
	af = aZ
	goto e
V:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	V = j
	aq = a5
	goto v
ac:
	cu = m.G22
	if ap == cu {
		cv = m.G22
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		U = cx
		goto w
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[192])))
	cA = m.Env.PyObject_Format(m, j, cz)
	a = m.M
	U = cA
	goto w
ad:
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	V = U
	aq = cB
	goto v
W:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cE = m.G11
	if au != cE {
		goto ae
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a9 <= 1073741823 {
		goto af
	}
	g = k
l:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if bd == 0 {
		o = c
		p = e
		q = g
		r = d
		s = aw
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		o = c
		p = e
		q = g
		r = d
		s = aw
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[196])))
	l = m.T0[be].(func(*base.Module, int32, int32) int32)(m, f, cS)
	a = m.M
	if l == 0 {
		ac = c
		ad = at
		ae = e
		af = g
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cT = m.G11
	if ax != cT {
		goto ag
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf <= 1073741823 {
		goto ah
	}
	n = l
m:
	c6 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = 25
	G = 31
	H = 2
	I = 7
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ab = Fn10817(m, b+80, 9, c7+c8+c9+da+db+4, bj<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bj)>>(uint(H)%32))&I|(bi<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bi)>>(uint(H)%32))&I)|(bk<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bk)>>(uint(H)%32))&I)|(bl<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bl)>>(uint(H)%32))&I)|(bm<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(bm)>>(uint(H)%32))&I))
	a = m.M
	if ab == 0 {
		t = c
		u = at
		v = e
		w = g
		x = d
		y = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		B = ab
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		B = ab
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	B = ab
	goto f
B:
	if 1073741823 < av {
		g = X
		goto l
	}
	bc = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		g = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = X
	goto l
ae:
	cF = m.G25
	if au != cF {
		goto ai
	}
	cG = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	W = cI
C:
	if W != 0 {
		goto aj
	}
	bb = 0
	t = c
	u = k
	v = e
	w = bb
	x = d
	y = bb
	goto b
af:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	X = k
	av = ba
	goto B
ai:
	cJ = m.G22
	if au == cJ {
		cK = m.G22
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
		cM = m.T0[cL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		W = cM
		goto C
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[192])))
	cP = m.Env.PyObject_Format(m, k, cO)
	a = m.M
	W = cP
	goto C
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	X = W
	av = cQ
	goto B
D:
	if 1073741823 < ay {
		n = Z
		goto m
	}
	bh = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		n = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = Z
	goto m
ag:
	cU = m.G25
	if ax != cU {
		goto ak
	}
	cV = m.G25
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+44))
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = cX
E:
	if Y != 0 {
		goto al
	}
	t = c
	u = l
	v = e
	w = g
	x = d
	y = 0
	goto b
ah:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	Z = l
	ay = bg
	goto D
ak:
	cY = m.G22
	if ax == cY {
		cZ = m.G22
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
		c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		Y = c1
		goto E
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[192])))
	c4 = m.Env.PyObject_Format(m, l, c3)
	a = m.M
	Y = c4
	goto E
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = Y
	ay = c5
	goto D
}
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b2, b, az, aA, e, aB, b3, aa, ab, aC, ac, aD, aE, aF, b4 int32
	var aG, b5, aH, ad, ae, aI, b6, aJ, aK, af, t, u, b7, b8, b9, ca int32
	var aL, ag, aM, ah, aN, I, cb, cc, cd, aO, ai, l, ce, aj, n, cf int32
	var aP, ak, aQ, al, aR, cg, o, c, d, ch, aS, ci, aT, cj, ck, f int32
	var aU, cl, cm, g, aV, am, aW, aX, aY, cn, co, x, y, aZ, a0, an int32
	var ao, a1, a2, J, h, p, K, ap, i, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, cp, bd, z, cq, q, j, cr, be, cs, ct, cu, cv, cw int32
	var aq, bf, ar, bg, cx, bh, as, bi, cy, cz, at, cA, L, bj, N, bk int32
	var bl, cB, bm, cC, bn, O, bo, bp, bq, br, bs, bt, cD, P, bu, cE int32
	var cF, bv, Q, bw, bx, by, bz, bA, au, bB, bC, bD, av, aw, cG, cH int32
	var A, bE, cI, ax, bF, cJ, bG, bH, bI, bJ, bK, bL, r, s, bM, R int32
	var S, T, U, B, C, D, E, bN, bO, k, v, w, V, bP, bQ, W int32
	var bR, bS, bT, bU, F, X, cK, cL, cM, Y, bV, bW, Z, bX, bY, bZ int32
	var b0, b1, G, H int32
	var cN int64
	_, _ = cd, cM
	ay = 0
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	az = 2
	if az < l2 {
		goto H
	}
	aA = az
I:
	e = m.Env.PyTuple_FromArray(m, l1+8, aA+-2)
	a = m.M
	if e == 0 {
		G = b
		H = ay
		goto c
	}
	aB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	cN = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto z
	}
	if aa == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
J:
	aE = 2
	if l2 < aE {
		goto N
	}
	aF = aE
O:
	b4 = m.G1
	aG = 0
	b5 = Fn11118(m, l3, l1+l2<<2, b+56, 0, b+72, aF, aa, b4+34639, aG)
	a = m.M
	if b5 < aG {
		goto z
	}
	if 1 < l2 {
		goto d
	}
	aH = (2 - l2) & 3
	if aH == 0 {
		af = l2
		goto P
	}
	ad = b + 72 + l2<<2
	ae = l2
	aI = aH
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b6 == 0 {
		F = ae
		goto e
	}
	aJ = ae + 1
	aK = aI + -1
	if aK != 0 {
		ad = ad + 4
		ae = aJ
		aI = aK
		goto Q
	}
	af = aJ
P:
	if uint32(l2+1) < 3 {
		goto d
	}
	t = b + 72 + af<<2
	u = af
R:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b7 == 0 {
		F = u
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if b8 != 0 {
		goto S
	}
	F = u + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 34639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 21592
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, X+102398, b+32)
	a = m.M
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW
	if bW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	b1 = m.G1
	Fn10991(m, b1+34572, 211, b1+2375)
	a = m.M
	G = b
	H = ay
c:
	m.G0 = G + 80
	return H
H:
	aA = l2
	goto I
T:
	F = u + 2
	goto e
U:
	F = u + 3
	goto e
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aj = ce
V:
	n = *(*int32)(unsafe.Add(a, uint32(aj)))
	if n == 0 {
		goto W
	}
	cf = m.G5
	if n != cf {
		goto X
	}
W:
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aP != 0 {
		aj = aP
		goto V
	}
	ak = 0
	o = ak
	c = ak
	d = ak
Y:
	ch = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[200])))
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aT == 0 {
		goto Z
	}
	cj = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, ai, aS)
	a = m.M
	f = cj
aa:
	if f == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto k
	}
	am = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		aX = am
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW
ac:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G28
	if cn == co {
		goto ad
	}
	J = -2147483648
	h = 0
	p = g
	K = b + 60
l:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn10989(m, p, K, J, ap)
	a = m.M
	if h == ap {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if i == 0 {
		goto j
	}
	if c == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	cp = m.G5
	if i == cp {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd <= 1073741823 {
		goto ae
	}
	R = i
	S = b
	T = i
	U = e
C:
	if R == 0 {
		k = S
		v = T
		w = U
		goto q
	}
	B = R
	C = S
	D = T
	E = U
D:
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		k = C
		v = D
		w = E
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		k = C
		v = D
		w = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = C
	v = D
	w = E
q:
	V = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if V == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if W == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= bT {
		G = k
		H = v
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		G = k
		H = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = k
	H = v
	goto c
y:
	if l2 < 2 {
		goto af
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto d
N:
	aF = l2
	goto O
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b9 == 0 {
		goto T
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if ca == 0 {
		goto U
	}
	aL = u + 4
	if aL != 2 {
		t = t + 16
		u = aL
		goto R
	}
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 34639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21592
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, I+102398, b)
	a = m.M
	goto f
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ + 1
ai:
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
aj:
	cg = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	c = al
	d = cg
	goto Y
Z:
	ck = m.Env.PyObject_GetAttr(m, ai, aS)
	a = m.M
	f = ck
	goto aa
ae:
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
	R = i
	S = b
	T = i
	U = e
	goto C
a:
	bM = m.G1
	Fn10991(m, bM+34572, s, bM+2375)
	a = m.M
	R = r
	S = b
	T = 0
	U = e
	goto C
E:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	r = bJ
	s = bK
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	cG = m.G31
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	A = Fn10989(m, cH, b+60, -2147483647, aw)
	a = m.M
	bE = 220
	cI = m.G5
	if A == aw {
		r = cI
		s = bE
		goto a
	}
	ax = 0
	Fn11025(m, A, ax, ax, ax)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	cJ = m.G5
	if 1073741823 < bF {
		r = cJ
		s = bE
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	bH = 220
	bI = m.G5
	if bG != 0 {
		r = bI
		s = bH
		goto a
	}
	bJ = bI
	bK = bH
	bL = A
	goto E
g:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = o
	if Q == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bA = 213
	au = 0
	if d == au {
		r = au
		s = bA
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		r = au
		s = bA
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	bD = 213
	av = 0
	if bC == av {
		bJ = av
		bK = bD
		bL = d
		goto E
	}
	r = av
	s = bD
	goto a
b:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cD == 0 {
		goto ak
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	cE = m.G5
	if 1073741823 < bu {
		B = cE
		C = b
		D = P
		E = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bu + 1
	cF = m.G5
	B = cF
	C = b
	D = P
	E = e
	goto D
j:
	z = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cq = m.G31
	if z == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cq)))
	if q != j {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	N = z
am:
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	cB = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < bm {
		goto an
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = bm + 1
an:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = o
	if O == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	if c == 0 {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if d == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
ad:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0 + 1
ap:
	an = 1
	ao = b + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		J = an
		h = y
		p = x
		K = ao
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		J = an
		h = y
		p = x
		K = ao
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	J = an
	h = y
	p = x
	K = ao
	goto l
al:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cr)+84))
	if be&67108864 == 0 {
		goto aq
	}
	cs = Fn11127(m, q, j)
	a = m.M
	at = cs
F:
	if at == 0 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)+88))
	L = cA
G:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bj
	if L == bj {
		goto v
	}
	N = L
	goto am
aq:
	ct = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	if -1 < cu {
		goto h
	}
	if -1 < be {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cv&1073741824 == 0 {
		goto h
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if cw&64 == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aq == 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bf < 1 {
		goto g
	}
	ar = aq + 16
	bg = bf
as:
	cx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cx == j {
		L = z
		goto G
	}
	bh = bg + -1
	if bh == 0 {
		goto g
	}
	ar = ar + 4
	bg = bh
	goto as
h:
	cz = m.Env.PyErr_GivenExceptionMatches(m, q, j)
	a = m.M
	at = cz
	goto F
ar:
	as = q
at:
	if as == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(as)+128))
	if bi != j {
		as = bi
		goto at
	}
	L = z
	goto G
au:
	cy = m.G20
	at = base.B2i32(j == cy)
	goto F
}
func Fn11193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b1, b, b2, ak, al, aF, am, b3, b4, v, P, b5, b6, b7, Q int32
	var aG, F, aH, aI, b8, an, b9, G, aJ, R, ca, cb, cc, aK, aL, aM int32
	var cd, ce, cf, aN, ao, aO, j, cg, ch, S, ap, aP, aQ, aR, aS, A int32
	var aT, H, aU, aq, f, aV, aW, aX, aY, aZ, ar, as, a0, ci, a1, cj int32
	var a2, ck, cl, d, a3, a4, I, cm, cn, c, a5, at, a6, a7, a8, a9 int32
	var co, ba, cp, cq, cr, bb, cs, ct, bc, cu, bd, be, bf, bg, w, bh int32
	var bi, cv, cw, au, av, bj, bk, cx, T, U, J, aw, ax, ay, k, bl int32
	var bm, bn, bo, K, h, g, i, cy, e, bp, bq, V, br, bs, bt, cz int32
	var cA, B, L, bu, bv, az, aA, bw, bx, l, x, W, X, aB, y, by int32
	var bz, bA, bB, bC, bD, cB, cC, bE, bF, bG, bH, bI, bJ, Y, Z, aa int32
	var ab, bK, bL, ac, bM, n, o, p, q, ad, bN, bO, C, z, D, E int32
	var N, ae, bP, bQ, bR, cD, af, aC, ag, ah, ai, aD, bS, r, s, t int32
	var u, bT, bU, bV, bW, bX, bY, aj, bZ, b0, O int32
	var cE int64
	_, _, _ = b7, cc, cr
	aE = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	b2 = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 721
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 102944
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, R+102398, b+16)
	a = m.M
a:
	aO = m.G1
	Fn10991(m, aO+618, 337, aO+2375)
	a = m.M
	O = 0
d:
	m.G0 = b + 96
	return O
b:
	if r == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		O = u
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		O = u
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	O = u
	goto d
w:
	if 1073741823 < aD {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	bS = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	r = af
	s = ag
	t = ah
	u = ai
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	bR = m.G1
	Fn10991(m, bR+618, N, bR+2375)
	a = m.M
	if z != 0 {
		goto J
	}
	r = C
	s = D
	t = E
	u = 0
	goto b
K:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	ci = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[200])))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a2 == a0 {
		goto L
	}
	ck = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, F, a1)
	a = m.M
	d = ck
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a3 = 339
	if d != 0 {
		goto N
	}
	ac = 0
k:
	bM = 0
	n = ac
	o = bM
	p = bM
	q = a3
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = n
	z = f
	D = o
	E = p
	N = q
	goto c
l:
	as = 0
	C = as
	z = as
	D = ar
	E = as
	N = 338
	goto c
x:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ch = m.G28
	if cg == ch {
		goto O
	}
	A = 0
	aT = b + 76
	H = j
	aU = -2147483648
P:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	f = Fn10989(m, H, aT, aU, aq)
	a = m.M
	if A == aq {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if f != 0 {
		goto K
	}
	ar = aZ
	goto l
Q:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto z
	}
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aM, ce)
	a = m.M
	if cf != 0 {
		goto R
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ar = aN
	goto l
S:
	if v == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[203])))
	an = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[204])))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, b8, an, b9)
	a = m.M
	if G == aH {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	j = G
	goto x
u:
	if l2 != 1 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	F = Q
	goto n
v:
	am = 0
	b3 = m.G1
	b4 = Fn11118(m, l3, l1+l2<<2, b+72, am, b+68, l2, ak, b3+721, am)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < am {
		goto S
	}
	if l2 != 0 {
		F = v
		goto n
	}
	if v != 0 {
		F = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 721
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 102944
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, P+102398, b+48)
	a = m.M
	goto a
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto v
z:
	ao = Fn10994(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao != 0 {
		j = ao
		goto x
	}
	ar = 0
	goto l
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
O:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	A = ap
	aT = b + 72
	H = S
	aU = 1
	goto P
L:
	cl = m.Env.PyObject_GetAttr(m, F, a1)
	a = m.M
	d = cl
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
Y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cn, b+72, int32(-2147483647), I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto o
	}
	at = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		a7 = at
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6
Z:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		ac = I
		goto k
	}
	co = m.G5
	if c == co {
		ba = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ba + 16104
		cp = m.G4
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, ba+102649, b)
		a = m.M
		ac = I
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G9
	ct = m.G1
	if bb == cs {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[206])))
	cu = m.G33
	if bb != cu {
		goto ab
	}
aa:
	bd = m.Env.PyDict_Size(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto ac
	}
	J = c
	aw = bd
	ax = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	ay = 0
	if J == ay {
		n = I
		o = ay
		p = ay
		q = a3
		goto e
	}
	k = J
	bl = aw
	bm = ax
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	h = K
	g = K
	i = K
D:
	cy = Fn11157(m, k, bl, b+88, b+84, b+92, bm)
	a = m.M
	switch cy + 1 {
	case 0:
		Y = h
		Z = g
		aa = i
		ab = 339
		goto ae
	case 1:
		goto af
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = m.G28
	if cz == cA {
		goto ah
	}
	l = 0
	x = e
	W = -2147483648
	X = b + 76
r:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	y = Fn10989(m, x, X, W, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if l == aB {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if y != 0 {
		goto ai
	}
	bI = g
	bJ = 340
aj:
	Y = e
	Z = bI
	aa = V
	ab = bJ
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = Y
	o = Z
	p = aa
	q = ab
	goto e
F:
	k = w
	bl = 0
	bm = bg
	goto ad
ab:
	if bc == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bg = 0
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483647), bg)
	a = m.M
	if w != 0 {
		goto al
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ac = bh
	goto k
ac:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be + bf
	J = c
	aw = bd
	ax = bf
	goto B
f:
	J = T
	aw = U
	ax = 0
	goto B
ak:
	cx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = cx
	U = 0
	goto f
al:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = m.G29
	if bi == cv {
		goto F
	}
	cw = m.G12
	if bi == cw {
		goto F
	}
	au = m.Env.PyObject_GetIter(m, w)
	a = m.M
	av = 0
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		T = au
		U = av
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		T = au
		U = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	T = au
	U = av
	goto f
af:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto am
	}
	r = h
	s = g
	t = i
	u = f
	goto b
an:
	bI = y
	bJ = 342
	goto aj
ah:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bv + 1
ap:
	az = 1
	aA = b + 72
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = B
	x = L
	W = az
	X = aA
	goto r
ai:
	if g == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = m.G5
	if y == cB {
		h = e
		g = y
		i = V
		goto D
	}
	cC = m.Env.PyObject_SetItem(m, f, y, V)
	a = m.M
	if 0 <= cC {
		h = e
		g = y
		i = V
		goto D
	}
	goto an
am:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	af = h
	aC = f
	ag = g
	ah = i
	ai = f
	aD = bH
	goto w
J:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	af = C
	aC = z
	ag = D
	ah = E
	ai = 0
	aD = cD
	goto w
}
func Fn11509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bO, b, bP, P, Q, am, bQ, bR, q, E, bS, bT, bU, F, an int32
	var d, bV, ao, bW, ap, bX, G, bY, bZ, b0, aq, ar, b1, f, as, at int32
	var au, b2, b3, h, av, R, aw, ax, ay, b4, b5, b6, b7, az, aA, aB int32
	var aC, S, aD, aE, b8, T, b9, y, aF, aG, ca, cb, cc, aH, i, cd int32
	var aI, ce, aJ, cf, cg, j, aK, aL, ch, aM, ci, aN, cj, ck, g, U int32
	var aO, aP, cl, cm, cn, co, aQ, aR, aS, aT, cp, aU, cq, aV, cr, cs int32
	var c, aW, aX, aY, ct, V, cu, z, aZ, a0, cv, cw, cx, a1, k, cy int32
	var a2, cz, a3, cA, cB, l, a4, a5, cC, a6, cD, a7, cE, cF, p, a8 int32
	var a9, ba, cG, W, cH, A, bb, bc, cI, cJ, cK, bd, n, cL, be, cM int32
	var bf, cN, cO, o, bg, bh, cP, bi, cQ, bj, cR, cS, H, bk, bl, r int32
	var cT, cU, bm, bn, bo, bp, bq, br, bs, X, bt, bu, Y, I, J, K int32
	var L, N, O, bv, Z, aa, ab, ac, ad, ae, bw, bx, af, ag, ah, ai int32
	var aj, by, s, t, u, v, bz, bA, bB, bC, bD, bE, B, C, bF, bG int32
	var bH, bI, e, bJ, ak, bK, w, x, bL, bM, bN, D int32
	var cV int64
	_, _ = bU, b0
	al = 0
	bO = m.G0
	b = bO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bP = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	if l3 == al {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 30506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 102944
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, G+102398, b)
	a = m.M
b:
	bN = m.G1
	Fn11252(m, bN+30464, 687, bN+2891)
	a = m.M
	D = 0
c:
	m.G0 = b + 64
	return D
o:
	as = 689
	if f == 0 {
		e = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
O:
	au = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	h = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto h
	}
	R = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		ax = R
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw
P:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		e = as
		goto a
	}
	b4 = m.G23
	if h == b4 {
		goto p
	}
	b5 = m.G24
	if h == b5 {
		goto p
	}
	b6 = m.G5
	if h != b6 {
		goto Q
	}
p:
	b7 = m.G23
	aA = base.B2i32(h == b7)
R:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if aA == 0 {
		goto S
	}
	S = m.G23
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if aD < 1073741824 {
		bu = aD
		Y = S
		goto r
	}
	w = d
	x = S
d:
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		D = x
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		D = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	D = x
	goto c
T:
	b1 = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	f = b1
	goto o
U:
	if q == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	bV = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[208])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == 0 {
		goto T
	}
	bX = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	f = bX
	goto o
m:
	if l2 != 1 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto i
n:
	bQ = m.G1
	bR = Fn11405(m, l3, l1+l2<<2, b+56, b+52, l2, P, bQ+30506)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < 0 {
		goto U
	}
	if l2 != 0 {
		d = q
		goto i
	}
	if q != 0 {
		d = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 30506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 102944
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, E+102398, b+32)
	a = m.M
	goto b
M:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto n
a:
	bJ = m.G1
	Fn11252(m, bJ+30464, e, bJ+2891)
	a = m.M
	ak = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK == ak {
		D = ak
		goto c
	}
	w = bK
	x = ak
	goto d
s:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bI
	goto a
j:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		e = C
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		e = C
		goto a
	}
	bH = B
	bI = C
	goto s
Q:
	az = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= az {
		aA = az
		goto R
	}
	B = h
	C = 689
	goto j
e:
	if v == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		e = u
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		e = u
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		e = u
		goto a
	}
	bH = s
	bI = u
	goto s
t:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = by
	if by != 0 {
		s = ag
		t = ah
		u = ai
		v = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	s = ag
	t = ah
	u = ai
	v = aj
	goto e
u:
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		s = ab
		t = ac
		u = ad
		v = ae
		goto e
	}
	bx = bw
	af = aa
	ag = ab
	ah = ac
	ai = ad
	aj = ae
	goto t
v:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		s = L
		t = N
		u = 696
		v = O
		goto e
	}
	Z = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		bx = Z
		af = c
		ag = L
		ah = N
		ai = 696
		aj = O
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = c
	ab = L
	ac = N
	ad = 696
	ae = O
	goto u
f:
	L = 0
	N = J
	O = K
	goto v
g:
	J = 0
	K = I
	goto f
w:
	I = 0
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
	w = d
	x = Y
	goto d
S:
	aE = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[211])))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[212])))
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b8, T, b9)
	a = m.M
	if y == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		i = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF + 1
	i = y
x:
	cd = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[213])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aJ == 0 {
		goto Y
	}
	cf = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	j = cf
Z:
	if j != 0 {
		goto aa
	}
	B = i
	C = 695
	goto j
X:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto y
	}
	ca = m.G17
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aG, cb)
	a = m.M
	if cc != 0 {
		goto ab
	}
	e = 695
	goto a
y:
	aH = Fn11271(m, T)
	a = m.M
	if aH != 0 {
		i = aH
		goto x
	}
	e = 695
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	cg = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	j = cg
	goto Z
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ch = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[214])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aN == 0 {
		goto ac
	}
	cj = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, j, aM)
	a = m.M
	g = cj
ad:
	if g != 0 {
		goto ae
	}
	U = 0
	aa = j
	ab = U
	ac = U
	ad = 695
	ae = U
	goto u
ac:
	ck = m.Env.PyObject_GetAttr(m, j, aM)
	a = m.M
	g = ck
	goto ad
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cl = m.G23
	if g == cl {
		goto B
	}
	cm = m.G24
	if g == cm {
		goto B
	}
	cn = m.G5
	if g != cn {
		goto af
	}
B:
	co = m.G23
	aR = base.B2i32(g == co)
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if aR == 0 {
		goto ah
	}
	cp = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[208])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aV == 0 {
		goto ai
	}
	cr = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	c = cr
aj:
	aW = 696
	if c == 0 {
		e = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
ak:
	aY = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[211])))
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[212])))
	cu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ct, V, cu)
	a = m.M
	if z == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		k = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	k = z
D:
	cy = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[213])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a3 == 0 {
		goto am
	}
	cA = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	l = cA
an:
	if l == 0 {
		I = k
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cC = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[215])))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a7 == 0 {
		goto ao
	}
	cE = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	p = cE
ap:
	if p != 0 {
		goto aq
	}
	J = l
	K = 0
	goto f
af:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ag
	}
	B = g
	C = 695
	goto j
ah:
	X = m.G24
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= bt {
		w = d
		x = X
		goto d
	}
	bu = bt
	Y = X
	goto r
ai:
	cs = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	c = cs
	goto aj
al:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ar
	}
	cv = m.G17
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, a0, cw)
	a = m.M
	if cx == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a1 = Fn11271(m, V)
	a = m.M
	if a1 == 0 {
		goto w
	}
	k = a1
	goto D
am:
	cB = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	l = cB
	goto an
ao:
	cF = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	p = cF
	goto ap
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	ba = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[211])))
	W = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[212])))
	cH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cG, W, cH)
	a = m.M
	if A == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		n = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	n = A
G:
	cL = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[213])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bf == 0 {
		goto at
	}
	cN = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	o = cN
au:
	if o == 0 {
		J = n
		K = p
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	cP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[214])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bj == 0 {
		goto av
	}
	cR = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	H = cR
aw:
	if H != 0 {
		goto ax
	}
	L = o
	N = 0
	O = p
	goto v
as:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ay
	}
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bc, cJ)
	a = m.M
	if cK == 0 {
		I = p
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bd = Fn11271(m, W)
	a = m.M
	if bd == 0 {
		I = p
		goto g
	}
	n = bd
	goto G
at:
	cO = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	o = cO
	goto au
av:
	cS = m.Env.PyObject_GetAttr(m, o, bi)
	a = m.M
	H = cS
	goto aw
ax:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		J = H
		K = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, cU, b+56, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if bm != 0 {
		w = d
		x = bm
		goto d
	}
	e = aW
	goto a
}
