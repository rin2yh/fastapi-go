//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p85"
	"unsafe"
)

func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = Fn574(m, l3, l1+l2<<2, b+32, b+64, ab, I, bE+16020)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF < ab {
		goto H
	}
	if g != 0 {
		J = g
		goto I
	}
	bG = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ac {
		goto J
	}
	bH = m.G12
	*(*int32)(unsafe.Add(a, uint32(bH))) = ac + 1
J:
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	J = ad
I:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae != 0 {
		K = ae
		goto K
	}
	bI = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < af {
		goto L
	}
	bJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(bJ))) = af + 1
L:
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	K = ag
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		L = ah
		goto M
	}
	bK = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ai {
		goto N
	}
	bL = m.G12
	*(*int32)(unsafe.Add(a, uint32(bL))) = ai + 1
N:
	aj = m.G12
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
	bQ = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ar {
		goto S
	}
	bR = m.G12
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar + 1
S:
	as = m.G12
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
	bc = Fn352(m, o, a9, ba, bb)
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
	Fn363(m, bn+16002, 391, bn+1587)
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
	Fn363(m, aM+16002, 373, aM+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 16020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, u+88888, b)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	at = 1073741824
	bS = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	if e < at {
		goto ac
	}
	bT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	av = e
ad:
	bU = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	s = av
B:
	bW = m.G12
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
	b1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b1))) = s + 1
af:
	k = m.G12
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
	aw = m.G12
	*(*int32)(unsafe.Add(a, uint32(aw))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	if 1073741821 < e {
		s = 1073741824
		goto B
	}
	bV = m.G12
	ax = e + 3
	*(*int32)(unsafe.Add(a, uint32(bV))) = ax
	s = ax
	goto B
ac:
	au = m.G12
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
	Fn363(m, aY+16002, 384, aY+1587)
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
	Fn363(m, aX+16002, 384, aX+1587)
	a = m.M
	goto E
U:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ah
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aP, cq)
	a = m.M
	if cr == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aQ = Fn366(m, V)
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
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aT, cv)
	a = m.M
	if cw == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aU = Fn366(m, W)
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
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, J+88888, b)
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
	Fn363(m, bz+81182, 415, bz+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 18628
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, Q+88888, b+32)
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
	Fn363(m, bq+81182, n, bq+1587)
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
	bI = Fn574(m, l3, af, b+64, b+56, l2, I, bH+81547)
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
	bD = Fn574(m, l3, af, b+64, b+56, l2, I, bC+81547)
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
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ar, bS)
	a = m.M
	if bT != 0 {
		goto ab
	}
	n = 417
	goto b
x:
	as = Fn366(m, aa)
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
	b6 = m.G11
	if d == b6 {
		goto y
	}
	b7 = m.G12
	if d == b7 {
		goto y
	}
	b8 = m.G5
	if d != b8 {
		goto ai
	}
y:
	b9 = m.G11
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
func Fn1412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 23076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 89434
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, Q+88888, b)
	a = m.M
c:
	aO = m.G1
	Fn1227(m, aO+23053, 242, aO+1069)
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
	Fn1227(m, b6+23053, z, b6+1069)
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
	cl = m.G15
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
	cc = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, af, cb+23076)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 23076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 89434
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, O+88888, b+32)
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
	aj = Fn1230(m, ai)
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
	y = Fn1223(m, E, a6, a7)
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
	cz = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = m.G38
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
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a1, cu)
	a = m.M
	if cv == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	ap = Fn1230(m, ao)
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
	Fn1227(m, X+23053, 247, X+1069)
	a = m.M
	Fn1364(m, C, b+76, b+68, b+72)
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
	K = Fn1223(m, w, Y, Z)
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
	Fn1264(m, K, bO, bO)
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
	cE = m.G18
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
	cF = m.G18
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
	cG = m.G18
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
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bz, cM)
	a = m.M
	if cN == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bA = Fn1230(m, aC)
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
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, B, al, C, D, f, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, i, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, g, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[26])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 20 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))) = D
	f = *(*int32)(unsafe.Add(a, uint32(C+765220+D<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	am = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + h
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = i + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 20 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26]))) = Z
	g = *(*int32)(unsafe.Add(a, uint32(Y+765220+Z<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(g))) = ai
	aB = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	j = g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bM, b, j, I, o, bN, bO, i, bP, af, bQ, ag, J, ah, bR int32
	var ai, bS, aj, K, ak, bT, al, bU, am, L, an, bV, ao, bW, ap, N int32
	var aq, bX, ar, bY, as, O, at, bZ, au, b0, av, P, aw, b1, ax, b2 int32
	var ay, Q, az, b3, aA, b4, aB, R, aC, b5, aD, b6, aE, b7, c, b8 int32
	var aF, b9, aG, ca, aH, cb, aI, cc, aJ, cd, aK, ce, aL, cf, aM, cg int32
	var d, p, ch, ci, cj, aN, aO, q, aP, aQ, r, aR, aS, s, aT, aU int32
	var t, aV, aW, u, aX, aY, v, aZ, a0, w, a1, a2, x, a3, a4, a5 int32
	var S, T, U, V, W, X, Y, Z, aa, a6, ck, ab, cl, k, a7, a8 int32
	var cm, cn, co, a9, f, cp, cq, ac, ad, ba, bb, bc, bd, e, g, be int32
	var bf, bg, cr, h, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, l, y, bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC int32
	var bD, D, bE, bF, E, bG, bH, F, bI, bJ, G, bK, bL, n int32
	var H, cs, ct, cu, cv, cw int64
	_ = cj
	ae = 0
	bM = m.G0
	b = bM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	j = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	if l3 == ae {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto a
	}
	if I == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	o = 0
	bN = m.G1
	bO = Fn1888(m, l3, l1+l2<<2, b+80, o, b+32, o, I, bN+60887, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bO < o {
		goto D
	}
	if i != 0 {
		J = i
		goto E
	}
	bP = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < af {
		goto F
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = af + 1
F:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	J = ag
E:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah != 0 {
		K = ah
		goto G
	}
	bR = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ai {
		goto H
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ai + 1
H:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	K = aj
G:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak != 0 {
		L = ak
		goto I
	}
	bT = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto J
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
J:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	L = am
I:
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an != 0 {
		N = an
		goto K
	}
	bV = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ao {
		goto L
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao + 1
L:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	N = ap
K:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq != 0 {
		O = aq
		goto M
	}
	bX = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ar {
		goto N
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ar + 1
N:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	O = as
M:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at != 0 {
		P = at
		goto O
	}
	bZ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < au {
		goto P
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = au + 1
P:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	P = av
O:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		Q = aw
		goto Q
	}
	b1 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ax {
		goto R
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ax + 1
R:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	Q = ay
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		R = az
		goto S
	}
	b3 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aA {
		goto T
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aA + 1
T:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	R = aB
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC != 0 {
		S = J
		T = aC
		U = K
		V = L
		W = N
		X = O
		Y = P
		Z = Q
		aa = R
		goto x
	}
	b5 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aD {
		goto U
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aD + 1
U:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	S = J
	T = aE
	U = K
	V = L
	W = N
	X = O
	Y = P
	Z = Q
	aa = R
x:
	a6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[33])))
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ab, cl)
	a = m.M
	if k == 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	f = k
y:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = m.G28
	if cp == cq {
		goto W
	}
	e = 0
	g = f
	be = b + 80 | 4
	bf = -2147483648
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bg = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	h = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[35])))
	if h == 0 {
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
Z:
	bi = m.Env.PyObject_Vectorcall(m, g, be, bf, h)
	a = m.M
	if e == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if bi == 0 {
		goto b
	}
	l = bi
aa:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		n = l
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		n = l
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = l
c:
	m.G0 = b + 128
	return n
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	a5 = m.G1
	Fn1783(m, a5+60861, 856, a5+2303)
	a = m.M
	n = 0
	goto c
D:
	if i == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 60887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+88888, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	if c < 1073741824 {
		goto ab
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
ac:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
ad:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
ae:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
af:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
ag:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
ah:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ce
ai:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
B:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	Y = d
	Z = d
	aa = d
	goto x
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	if 1073741815 < c {
		goto B
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = c + 9
	goto B
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if c != 1073741817 {
		goto aj
	}
	goto ai
al:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	if c < 1073741818 {
		goto ak
	}
	goto ah
am:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	if c != 1073741819 {
		goto al
	}
	goto ag
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	if c < 1073741820 {
		goto am
	}
	goto af
ao:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	if c != 1073741821 {
		goto an
	}
	goto ae
ap:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if c < 1073741822 {
		goto ao
	}
	goto ad
ab:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	if c != 1073741823 {
		goto ap
	}
	goto ac
b:
	bt = m.G1
	Fn1783(m, bt+60861, 891, bt+2303)
	a = m.M
	l = 0
	goto aa
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aq
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a9 = Fn1799(m, ab)
	a = m.M
	if a9 == 0 {
		goto b
	}
	f = a9
	goto y
W:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba + 1
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	e = ad
	g = ac
	be = b + 80
	bf = 1
	goto X
Y:
	if e == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 38239
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	bP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	ax = o + 4318
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 2 {
		goto O
	}
	ay = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, o+88888, b)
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
	Fn3477(m, bH+38232, 249, bH+1979)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 38239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 18628
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, O+88888, b+32)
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
	bT = m.G11
	if d == bT {
		goto y
	}
	bU = m.G12
	if d == bU {
		goto y
	}
	bV = m.G5
	if d != bV {
		goto R
	}
y:
	bW = m.G11
	aB = base.B2i32(d == bW)
S:
	if aB == 0 {
		goto T
	}
	n = d
g:
	b2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[38])))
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
	Fn3477(m, br+38232, H, br+1979)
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
	bK = Fn3620(m, l3, l1+l2<<2, b+64, b+80, l2, T, bJ+38239, aq)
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
	x = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[39])))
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
	A = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39])))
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
	ax = o + 5029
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
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[40])))
	ad = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[41])))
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
	bZ = m.G15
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
	aF = Fn3501(m, ad)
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
	aK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[42])))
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
	Fn3477(m, bk+38232, ak, bk+1979)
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
	c = Fn3502(m, j, C, B, aS)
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
	Fn3477(m, bj+38232, 256, bj+1979)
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
	cc = m.G11
	if c == cc {
		goto H
	}
	cd = m.G12
	if c == cd {
		goto H
	}
	ce = m.G5
	if c != ce {
		goto av
	}
H:
	cf = m.G11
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
	F = Fn3502(m, k, E, D, a8)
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
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, B, ad, O, ae, P, af, bH, ag, bI, Q, ah, R int32
	var ai, C, bJ, bK, bL, bM, aj, bN, ak, S, T, al, bO, am, an, U int32
	var n, o, bP, bQ, bR, bS, ao, ap, bT, bU, bV, V, bW, r, aq, ar int32
	var bX, bY, bZ, as, h, b0, at, b1, au, b2, b3, l, av, aw, e, D int32
	var ax, b4, b5, b6, b7, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, b8 int32
	var W, b9, s, aI, aJ, ca, cb, cc, aK, f, cd, aL, ce, aM, cf, cg int32
	var d, E, aN, aO, ch, X, ci, t, aP, aQ, cj, ck, cl, aR, i, cm int32
	var aS, cn, aT, co, cp, j, aU, aV, cq, cr, Y, Z, aW, aX, aY, aZ int32
	var u, a0, p, a1, a2, v, a3, a4, a5, a6, cs, ct, aa, ab, a7, a8 int32
	var a9, ba, q, bb, w, bc, bd, k, be, bf, bg, bh, bi, bj, x, bk int32
	var bl, y, bm, bn, bo, bp, bq, br, F, bs, bt, bu, G, H, c, bv int32
	var g, I, bw, bx, J, by, bz, z, K, cu, cv, cw, L, bA, bB, N int32
	var bC, bD, bE, A int32
	var cx int64
	_, _ = bL, cw
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	cx = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto n
	}
	ad = l1 + l2<<2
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 26025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 18628
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, C+88888, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bE = m.G1
	Fn3477(m, bE+26018, 1561, bE+1979)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 26025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 18628
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, K+88888, b+32)
	a = m.M
	goto d
L:
	z = n + 2
	goto c
M:
	z = n + 3
	goto c
g:
	ap = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[45])))
	bW = *(*int32)(unsafe.Add(a, uint32(V)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bV, V, bW)
	a = m.M
	if r == 0 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		h = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	h = r
p:
	b0 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[46])))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if au == 0 {
		goto O
	}
	b2 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	l = b2
P:
	if l != 0 {
		goto Q
	}
	F = h
R:
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if bs <= 1073741823 {
		goto S
	}
	c = 1567
a:
	bv = m.G1
	Fn3477(m, bv+26018, c, bv+1979)
	a = m.M
	g = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		A = g
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		A = g
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		A = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	A = g
	goto f
q:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto T
	}
	S = l2
	T = b + 72 + l2<<2
	al = ak
U:
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if bO == 0 {
		z = S
		goto c
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto U
	}
	U = am
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = U
	o = b + 72 + U<<2
V:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP == 0 {
		z = n
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bQ != 0 {
		goto W
	}
	z = n + 1
	goto c
I:
	bM = m.G1
	aj = 0
	bN = Fn3620(m, l3, ad, b+56, b+72, l2, B, bM+26025, aj)
	a = m.M
	if bN < aj {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bH = m.G1
	ag = 0
	bI = Fn3620(m, l3, ad, b+56, b+72, l2, B, bH+26025, ag)
	a = m.M
	if bI < ag {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto o
W:
	bR = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bR == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bS == 0 {
		goto M
	}
	ao = n + 4
	if ao != 2 {
		n = ao
		o = o + 16
		goto V
	}
	goto g
N:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto r
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, ar, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	c = 1567
	goto a
r:
	as = Fn3501(m, V)
	a = m.M
	if as != 0 {
		h = as
		goto p
	}
	c = 1567
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
O:
	b3 = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	l = b3
	goto P
h:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = G
	goto a
Q:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	e = Fn3686(m, bT, l)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto ac
	}
	if 1073741823 < D {
		goto t
	}
	ax = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b4 = m.G11
	if e == b4 {
		goto u
	}
	b5 = m.G12
	if e == b5 {
		goto u
	}
	b6 = m.G5
	if e != b6 {
		goto ad
	}
u:
	b7 = m.G11
	aB = base.B2i32(e == b7)
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aB != 0 {
		goto af
	}
	aE = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		g = aE
		goto b
	}
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	g = aG
	goto b
ac:
	if D <= 1073741823 {
		goto ag
	}
	c = 1567
	goto a
ad:
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ay {
		aB = ay
		goto ae
	}
	F = e
	goto R
ag:
	az = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	aA = 1567
	if az == 0 {
		G = aA
		H = l
		goto h
	}
	c = aA
	goto a
af:
	aH = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[40])))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[47])))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b8, W, b9)
	a = m.M
	if s == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		f = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	f = s
w:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[48])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto ai
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, aL)
	a = m.M
	d = cf
aj:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto ak
	}
	if 1073741823 < E {
		goto x
	}
	aN = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[45])))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ch, X, ci)
	a = m.M
	if t == 0 {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		i = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	i = t
y:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[49])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto am
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, i, aS)
	a = m.M
	j = co
an:
	if j == 0 {
		y = i
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cr = m.G28
	if cq == cr {
		goto ao
	}
	u = j
	a0 = b + 60
	p = 0
	a1 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	a2 = 0
	v = Fn3502(m, u, a0, a1, a2)
	a = m.M
	if p == a2 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if v == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G28
	if cs == ct {
		goto aq
	}
	q = 0
	bb = b + 60
	w = d
	bc = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bd = 0
	k = Fn3502(m, w, bb, bc, bd)
	a = m.M
	if q == bd {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if k != 0 {
		goto as
	}
	c = 1567
	goto a
ah:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto E
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aJ, cb)
	a = m.M
	if cc != 0 {
		goto at
	}
	c = 1567
	goto a
E:
	aK = Fn3501(m, W)
	a = m.M
	if aK != 0 {
		f = aK
		goto w
	}
	c = 1567
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ai:
	cg = m.Env.PyObject_GetAttr(m, f, aL)
	a = m.M
	d = cg
	goto aj
z:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bo = 1568
	if y == 0 {
		c = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		c = bo
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	br = 1568
	if bq == 0 {
		G = br
		H = y
		goto h
	}
	c = br
	goto a
l:
	y = 0
	goto z
ak:
	if E <= 1073741823 {
		goto au
	}
	c = 1567
	goto a
al:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto av
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aR = Fn3501(m, X)
	a = m.M
	if aR == 0 {
		goto l
	}
	i = aR
	goto y
am:
	cp = m.Env.PyObject_GetAttr(m, i, aS)
	a = m.M
	j = cp
	goto an
ao:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	u = Y
	a0 = b + 56
	p = Z
	a1 = 2
	goto ap
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	q = ab
	bb = b + 56
	w = aa
	bc = 2
	goto ar
as:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	if x == 1073741823 {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = k
	goto b
au:
	bk = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	bl = 1567
	if bk != 0 {
		c = bl
		goto a
	}
	G = bl
	H = f
	goto h
S:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = 1567
	if bt != 0 {
		c = bu
		goto a
	}
	G = bu
	H = F
	goto h
}
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4433(m, l0)
	a = m.M
	goto i
a:
	Fn4406(m, g)
	a = m.M
	Fn4406(m, f)
	a = m.M
	Fn4406(m, i)
	a = m.M
	Fn4406(m, j)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if da == 0 {
		goto f
	}
	bO = m.G1
	Fn4526(m)
	a = m.M
	Fn4422(m, bO+79869, h, bO+2210)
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
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[53])))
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
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[54])))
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
	cd = m.G21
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
	aF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[55])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[50])))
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
	b0 = m.G11
	if r == b0 {
		goto s
	}
	b1 = m.G12
	if r == b1 {
		goto s
	}
	b2 = m.G5
	if r != b2 {
		goto ag
	}
s:
	b3 = m.G11
	au = base.B2i32(r == b3)
	goto p
ad:
	bT = m.G1
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+48817)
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
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[51])))
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[52])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[53])))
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
		cl = m.G13
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		m.Env.PyErr_SetString(m, cm, ck+48097)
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
	cu = m.Env.Py_EnterRecursiveCall(m, ct+9520)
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
	m.Env.PyErr_SetString(m, cy, cw+36487)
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
	I = Fn4416(m, cr, c+12, -2147483647)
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
	aV = Fn4525(m, l0, A, c+4)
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
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a4, cC)
	a = m.M
	if cD == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a5 = Fn4425(m, aa)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[54])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[55])))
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
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+48097)
	a = m.M
	cX = m.G5
	R = n
	S = cX
	goto h
au:
	cM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cN = m.G21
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
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+9520)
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
	m.Env.PyErr_SetString(m, c8, c6+36487)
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
	P = Fn4416(m, c1, c+12, -2147483647)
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
	bB = Fn4525(m, l0, C, c+4)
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
func Fn4814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, I, bx, J, K, aa, L, ab, N, ac, O, ad, P, by, bz int32
	var ae, bA, r, af, s, bB, bC, Q, ag, bD, R, bE, ah, S, ai, aj int32
	var t, ak, al, T, U, am, V, an, bF, u, ao, W, bG, X, ap, o int32
	var bH, aq, ar, bI, bJ, bK, d, f, as, bL, bM, bN, at, Y, bO, bP int32
	var au, bQ, bR, av, bS, bT, aw, ax, ay, bU, bV, az, aA, aB, bW, aC int32
	var bX, aD, bY, bZ, e, b0, aE, b1, aF, Z, b2, b3, aG, b4, b5, b6 int32
	var b7, aH, c, aI, aJ, aK, aL, aM, aN, b8, b9, g, aO, aP, ca, cb int32
	var cc, cd, aQ, aR, aS, aT, aU, aV, aW, ce, cf, cg, ch, ci, cj, ck int32
	var l, cl, cm, v, aX, aY, aZ, a0, n, cn, a1, co, cp, cq, a2, a3 int32
	var a4, cr, a5, cs, w, x, a6, a7, k, j, a8, a9, h, i, ba, y int32
	var p, bb, bc, z, bd, be, A, bf, bg, B, bh, bi, C, bj, bk, bl int32
	var D, ct, cu, cv, E, bm, bn, F, bo, bp, G, bq, br, H, bs, bt int32
	var bu, q int32
	var bv, cw, cx int64
	_, _, _, _ = bH, bK, ci, cv
	bw = m.G0
	b = bw - 128
	m.G0 = b
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	I = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	cw = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto g
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	bH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto L
	}
	aq = o + 4318
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 2 {
		goto N
	}
	ar = 4
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, o+88888, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bu = m.G1
	Fn4649(m, bu+62644, 201, bu+1526)
	a = m.M
	q = 0
f:
	m.G0 = b + 128
	return q
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 18628
	ct = m.G13
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, D+88888, b+48)
	a = m.M
	goto g
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
P:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[60])))
	if bN == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
Q:
	Y = 202
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[68])))
	au = Fn4795(m, d, bP)
	a = m.M
	if au < 0 {
		k = Y
		j = d
		goto b
	}
	if au != 0 {
		goto u
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[69])))
	av = Fn4795(m, d, bR)
	a = m.M
	if av < 0 {
		k = Y
		j = d
		goto b
	}
	if av != 0 {
		goto u
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[59])))
	aw = Fn4795(m, d, bT)
	a = m.M
	if aw < 0 {
		k = Y
		j = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if aw != 0 {
		goto d
	}
	bU = m.G50
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	az = 0
	Fn4683(m, bV, az, az)
	a = m.M
	h = f
	i = 202
a:
	ba = m.G1
	Fn4649(m, ba+62644, i, ba+1526)
	a = m.M
	y = h
	p = 0
R:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		q = p
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		q = p
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		q = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	goto f
o:
	ah = 1
	switch l2 + -2 {
	case 0:
		al = ah
		T = 0
		goto x
	case 1:
		aj = ah
		goto y
	case 2:
		goto S
	default:
		goto K
	}
p:
	P = 0
	by = m.G1
	bz = Fn4767(m, l3, l1+l2<<2, b+80, P, b+112, l2, J, by+62800, P)
	a = m.M
	if bz < P {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae != 0 {
		s = ae
		goto T
	}
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	s = r
T:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		goto V
	}
	bC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[59])))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
V:
	if 1 < uint32(l2) {
		d = s
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bD == 0 {
		bl = l2
		goto t
	}
	R = l2 + 1
	if R == 2 {
		d = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+112+R<<2)))
	if bE == 0 {
		bl = R
		goto t
	}
	d = s
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	goto r
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	if T != 0 {
		W = T
		goto ad
	}
	bF = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	W = u
ad:
	if al == 0 {
		d = W
		goto c
	}
	bG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	d = W
	goto c
y:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	al = aj
	T = t
	goto x
S:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	aj = 0
	goto y
L:
	aq = o + 5029
	goto M
N:
	ar = 2
	goto O
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	h = f
	i = k
	goto a
d:
	bW = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[61])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aD == 0 {
		goto ai
	}
	bY = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	e = bY
aj:
	if e != 0 {
		goto ak
	}
	h = f
	i = 203
	goto a
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
ai:
	bZ = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	e = bZ
	goto aj
ak:
	b0 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[62])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if aF == 0 {
		goto al
	}
	Z = 203
	b2 = m.G1
	b3 = m.Env.Py_EnterRecursiveCall(m, b2+9520)
	a = m.M
	if b3 != 0 {
		k = Z
		j = e
		goto b
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, e, aE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		c = aG
		goto A
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 != 0 {
		k = Z
		j = e
		goto b
	}
	b5 = m.G1
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+36487)
	a = m.M
	k = Z
	j = e
	goto b
A:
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
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
am:
	aN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	g = m.Env.PyObject_VectorcallMethod(m, b9, b+80, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if g != 0 {
		goto an
	}
	h = c
	i = 204
	goto a
al:
	aH = m.Env.PyObject_Call(m, e, aE, int32(0))
	a = m.M
	if aH != 0 {
		c = aH
		goto A
	}
	k = 203
	j = e
	goto b
an:
	ca = m.G11
	if g == ca {
		goto E
	}
	cb = m.G12
	if g == cb {
		goto E
	}
	cc = m.G5
	if g != cc {
		goto ao
	}
E:
	cd = m.G11
	aR = base.B2i32(g == cd)
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if aR != 0 {
		goto aq
	}
	n = c
n:
	cn = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a1 {
		goto ar
	}
	co = m.G10
	*(*int32)(unsafe.Add(a, uint32(co))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[67])))
	a2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = m.Env.PyObject_VectorcallMethod(m, cq, b+80, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a4 {
		goto G
	}
	cr = m.G10
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = a5
	if a5 != 0 {
		goto G
	}
	cs = m.G10
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
G:
	if a3 == 0 {
		goto as
	}
	y = n
	p = a3
	goto R
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		h = c
		i = w
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		h = c
		i = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = c
	i = w
	goto a
ao:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ap
	}
	w = 204
	x = g
	goto H
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aV == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW != 0 {
		goto au
	}
at:
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = m.G1
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, cf+52105, b+32)
	a = m.M
	h = c
	i = 206
	goto a
au:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[65])))
	l = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	if l == 0 {
		h = c
		i = 206
		goto a
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[66])))
	v = m.Env.PyNumber_Add(m, cm, l)
	a = m.M
	if v == 0 {
		w = 206
		x = l
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		n = v
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		n = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = v
	goto n
as:
	h = n
	i = 207
	goto a
}
func Fn4869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bH, b, P, Q, R, ac, S, ad, T, bI, bJ, ae, bK, af, bL int32
	var ag, u, ah, bM, ai, bN, aj, v, ak, bO, al, bP, am, w, bQ, U int32
	var bR, V, an, W, ao, bS, k, bT, ap, bU, aq, bV, x, y, bW, bX int32
	var bY, o, e, p, bZ, ar, as, c, b0, at, b1, b2, au, av, b3, aw int32
	var b4, ax, b5, b6, ay, b7, az, b8, aA, b9, ca, aB, cb, cc, cd, ce int32
	var aC, aD, aE, aF, cf, X, cg, q, aG, aH, ch, ci, cj, aI, g, ck int32
	var cl, Y, Z, aJ, aK, aL, aM, r, aN, l, aO, aa, h, aP, aQ, aR int32
	var aS, s, f, cm, aT, cn, aU, co, cp, aV, aW, aX, cq, aY, cr, aZ int32
	var cs, ct, j, a0, a1, z, cu, cv, a2, a3, i, a4, a5, cw, a6, cx int32
	var a7, cy, cz, a8, A, a9, ba, bb, bc, bd, be, B, C, bf, bg, bh int32
	var bi, d, bj, n, D, bk, bl, E, bm, bn, F, bo, bp, G, bq, br int32
	var H, bs, bt, bu, I, cA, cB, cC, J, bv, bw, K, bx, by, L, bz int32
	var bA, N, bB, bC, O, bD, bE, bF, t int32
	var bG, cD, cE, cF int64
	_, _ = bY, cC
	ab = 0
	bH = m.G0
	b = bH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	P = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	if l3 == ab {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 18628
	bW = m.G13
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, y+88888, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bF = m.G1
	Fn4649(m, bF+67497, 439, bF+1526)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+88888, b+32)
	a = m.M
	goto f
e:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[73])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if at == 0 {
		goto G
	}
	b1 = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, o)
	a = m.M
	au = b1
H:
	av = 0
	if av <= au {
		goto I
	}
	d = 447
a:
	bj = m.G1
	Fn4649(m, bj+67497, d, bj+1526)
	a = m.M
	n = av
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		t = n
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		t = n
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	t = n
	goto d
p:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	bS = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	if k < 1073741824 {
		goto L
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
M:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
u:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	o = x
	e = x
	p = x
	goto e
q:
	T = 0
	bI = m.G1
	bJ = Fn4767(m, l3, l1+l2<<2, b+64, T, b+96, l2, Q, bI+68419, T)
	a = m.M
	if bJ < T {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae != 0 {
		u = ae
		goto N
	}
	bK = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < af {
		goto O
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	u = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		v = ah
		goto P
	}
	bM = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ai {
		goto Q
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	v = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		w = ak
		goto R
	}
	bO = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < al {
		goto S
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	w = am
R:
	if 1 < uint32(l2) {
		o = v
		e = w
		p = u
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bQ == 0 {
		bu = l2
		goto s
	}
	U = l2 + 1
	if U == 2 {
		o = v
		e = w
		p = u
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bR == 0 {
		bu = U
		goto s
	}
	o = v
	e = w
	p = u
	goto e
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto q
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto r
V:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	if 1073741821 < k {
		goto u
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = k + 3
	goto u
L:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if k != 1073741823 {
		goto V
	}
	goto M
G:
	b2 = m.Env.PyObject_SetAttr(m, c, ar, o)
	a = m.M
	au = b2
	goto H
I:
	b3 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[74])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ax == 0 {
		goto W
	}
	b5 = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, as)
	a = m.M
	ay = b5
X:
	if 0 <= ay {
		goto Y
	}
	d = 448
	goto a
W:
	b6 = m.Env.PyObject_SetAttr(m, c, aw, as)
	a = m.M
	ay = b6
	goto X
Y:
	b7 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[75])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aA == 0 {
		goto Z
	}
	b9 = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, p)
	a = m.M
	aB = b9
aa:
	if 0 <= aB {
		goto ab
	}
	d = 449
	goto a
Z:
	ca = m.Env.PyObject_SetAttr(m, c, az, p)
	a = m.M
	aB = ca
	goto aa
ab:
	cb = m.G11
	if e == cb {
		goto v
	}
	cc = m.G12
	if e == cc {
		goto v
	}
	cd = m.G5
	if e != cd {
		goto ac
	}
v:
	ce = m.G11
	aD = base.B2i32(e == ce)
ad:
	if aD == 0 {
		goto ae
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
	f = e
b:
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[76])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aU == 0 {
		goto af
	}
	co = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, f)
	a = m.M
	aV = co
ag:
	if 0 <= aV {
		goto ah
	}
	B = 450
	C = f
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		d = B
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		d = B
		goto a
	}
	bh = B
	bi = C
aj:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	d = bh
	goto a
ac:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto ad
	}
	d = 450
	goto a
ae:
	aF = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[77])))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[78])))
	cg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cf, X, cg)
	a = m.M
	if q == 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		g = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
	g = q
w:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cl = m.G28
	if ck == cl {
		goto al
	}
	r = g
	aN = b + 68
	l = 0
	aO = -2147483648
am:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	h = Fn4644(m, r, aN, aO, aa)
	a = m.M
	if l == aa {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if h != 0 {
		goto an
	}
	d = 450
	goto a
ak:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto y
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aH, ci)
	a = m.M
	if cj != 0 {
		goto ao
	}
	d = 450
	goto a
y:
	aI = Fn4652(m, X)
	a = m.M
	if aI != 0 {
		g = aI
		goto w
	}
	d = 450
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
al:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	r = Y
	aN = b + 64
	l = Z
	aO = 1
	goto am
an:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	if s == 1073741823 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = h
	goto b
af:
	cp = m.Env.PyObject_SetAttr(m, c, aT, f)
	a = m.M
	aV = cp
	goto ag
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cq = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[74])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aZ == 0 {
		goto ar
	}
	cs = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	j = cs
as:
	a0 = 454
	if j == 0 {
		d = a0
		goto a
	}
	a1 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
	cu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[80])))
	cv = m.Env.PyObject_GetOptionalAttr(m, j, cu, b+64)
	a = m.M
	if cv != 0 {
		goto at
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		i = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a2 + 1
	i = z
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cw = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[81])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if a7 == 0 {
		goto au
	}
	cy = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, i)
	a = m.M
	a8 = cy
av:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 < 0 {
		goto aw
	}
	if 1073741823 < A {
		goto D
	}
	a9 = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		n = ba
		goto t
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	n = bc
	goto t
ar:
	ct = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	j = ct
	goto as
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 != 0 {
		i = a3
		goto B
	}
	B = 454
	C = j
	goto ai
au:
	cz = m.Env.PyObject_SetAttr(m, c, a6, i)
	a = m.M
	a8 = cz
	goto av
aw:
	if 1073741823 < A {
		d = a0
		goto a
	}
	bd = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	be = 454
	if bd != 0 {
		d = be
		goto a
	}
	bh = be
	bi = i
	goto aj
}
func Fn4896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int64)(unsafe.Add(a, uint32(cd)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 89434
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+88888, b+48)
	a = m.M
a:
	b8 = m.G1
	Fn4649(m, b8+13775, 558, b8+1526)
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
	Fn4649(m, b9+13775, 559, b9+1526)
	a = m.M
	H = aE
	goto w
Q:
	cm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[83])))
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
	cf = Fn4767(m, l3, l1+l2<<2, b+104, aj, b+100, l2, ah, ce+13808, aj)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 13808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 89434
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, J+88888, b+80)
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
	cv = m.G20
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
	cA = m.G21
	if a6 == cA {
		goto ab
	}
	cB = m.G20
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
	cN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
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
	cq = m.G20
	if aK == cq {
		goto aj
	}
	cr = m.G21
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
	cT = Fn4776(m)
	a = m.M
	if cT != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	bM = m.G1
	if u != 0 {
		goto ap
	}
	bN = 18628
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bM + bN
	cU = m.G38
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, bM+37992, b+32)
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
	cx = m.G37
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = Fn4684(m, aX, cy)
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
	cE = m.G38
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+88972, b)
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
	be = 18628
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + be
	cH = m.G38
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bd+37992, b+16)
	a = m.M
	W = as
	goto h
aw:
	be = 89434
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
	cM = Fn4773(m, cL, 2)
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
	cP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85])))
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
	bN = 89434
	goto aq
}
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	cC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, v+88888, b)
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
	Fn5875(m, bt+65461, 85, bt+1686)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 18628
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, A+88888, b+32)
	a = m.M
	goto e
b:
	bF = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[89])))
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
	Fn5875(m, bc+65461, d, bc+1686)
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
	by = Fn6007(m, l3, l1+l2<<2, b+64, b+96, l2, G, bx+68419)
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
	al = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[90])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	Q = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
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
	g = Fn5873(m, o, aw, ax)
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
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aq, bQ)
	a = m.M
	if bR != 0 {
		goto Y
	}
	d = 94
	goto a
u:
	ar = Fn5878(m, Q)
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
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[91])))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[94])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[95])))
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
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	d = 95
	goto a
z:
	aK = Fn5878(m, T)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[96])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[97])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if aW == 0 {
		goto am
	}
	cd = m.G12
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
	cf = m.G12
	cg = m.Env.PyObject_SetAttr(m, c, aV, cf)
	a = m.M
	aX = cg
	goto an
ao:
	ch = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[98])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aZ == 0 {
		goto ap
	}
	cj = m.G12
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
	cl = m.G12
	cm = m.Env.PyObject_SetAttr(m, c, aY, cl)
	a = m.M
	a0 = cm
	goto aq
ar:
	cn = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[99])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if a2 == 0 {
		goto as
	}
	cp = m.G12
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
	cr = m.G12
	cs = m.Env.PyObject_SetAttr(m, c, a1, cr)
	a = m.M
	a3 = cs
	goto at
au:
	ct = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[100])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if a5 == 0 {
		goto av
	}
	cv = m.G12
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
	cx = m.G12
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
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bB, b, ai, A, aj, Q, ak, R, al, S, am, T, bC, bD, U int32
	var an, V, ao, W, ap, B, bE, bF, bG, X, bH, bI, aq, ar, Y, Z int32
	var bJ, aa, ab, n, o, bK, bL, bM, bN, as, p, at, j, bO, q, bP int32
	var bQ, d, au, av, C, bR, bS, bT, aw, ax, ay, ac, D, ad, az, k int32
	var bU, bV, e, aA, aB, aC, l, bW, bX, bY, aD, aE, aF, E, ae, bZ int32
	var b0, b1, aG, aH, b2, b3, c, aI, aJ, aK, af, b4, aL, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, F, aM, i, cg, ch, ci, h, aN int32
	var ag, cj, ck, cl, aO, cm, cn, aP, aQ, aR, aS, aT, t, aU, aV, aW int32
	var aX, co, cp, G, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, u, v, H, w, x, bd, be, bf, bg, bh, bi, bj, bk int32
	var f, g, bl, r, s, bm, bn, I, bo, bp, J, bq, br, K, bs, bt int32
	var y, L, cq, cr, cs, N, bu, bv, O, bw, bx, P, by, bz, bA, z int32
	var ct, cu int64
	_, _ = bG, cs
	ah = 0
	bB = m.G0
	b = bB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	if l3 == ah {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto p
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, B+88888, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bA = m.G1
	Fn6328(m, bA+67733, 36, bA+2057)
	a = m.M
	z = 0
e:
	m.G0 = b + 112
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 18628
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, L+88888, b+32)
	a = m.M
	goto c
L:
	y = o + 2
	goto b
M:
	y = o + 3
	goto b
N:
	y = l2 + Z
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
O:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = m.Env.PyObject_VectorcallMethod(m, bQ, b+80, int32(-2147483647), q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	C = 37
	if d == 0 {
		f = q
		g = C
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G20
	if bR != bS {
		goto t
	}
	bT = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if bT == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto P
	}
	k = d
i:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104])))
	e = m.Env.PyUnicode_Join(m, bV, k)
	a = m.M
	if e != 0 {
		goto Q
	}
	aA = 0
	a9 = aA
	ba = aA
	bb = k
	bc = 37
R:
	u = a9
	v = ba
	H = bb
	w = 0
	x = bc
S:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if u == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if w == 0 {
		f = e
		g = x
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		f = e
		g = x
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		f = e
		g = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = e
	g = x
a:
	bl = m.G1
	Fn6328(m, bl+67733, g, bl+2057)
	a = m.M
	r = 0
	s = f
v:
	if s == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		z = r
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		z = r
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = r
	goto e
w:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		ab = l2
		goto T
	}
	Y = b + 56 + l2<<2
	Z = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bJ == 0 {
		goto N
	}
	aa = Z + 1
	if ar^aa != 3 {
		Y = Y + 4
		Z = aa
		goto U
	}
	ab = l2 + aa
T:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 56 + ab<<2
	o = ab
V:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if bK == 0 {
		y = o
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bL != 0 {
		goto W
	}
	y = o + 1
	goto b
I:
	X = 0
	bH = m.G1
	bI = Fn6525(m, l3, aj, b+80, X, b+56, l2, A, bH+68419, X)
	a = m.M
	if bI < X {
		goto c
	}
	goto w
p:
	if l2 != 3 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = 0
	bC = m.G1
	bD = Fn6525(m, l3, aj, b+80, T, b+56, l2, A, bC+68419, T)
	a = m.M
	if bD < T {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto q
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto r
W:
	bM = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bM == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bN == 0 {
		goto M
	}
	as = o + 4
	if as != 3 {
		n = n + 16
		o = as
		goto V
	}
	goto f
o:
	cg = m.G5
	if e != cg {
		h = e
		goto ad
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[105])))
	h = ci
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ae:
	ag = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = 25
	aQ = 31
	aR = 2
	aS = 7
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = Fn6526(m, b+80, 5, cm+cn+42, aO<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aO)>>(uint(aR)%32))&aS|(aT<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aT)>>(uint(aR)%32))&aS))
	a = m.M
	if t != 0 {
		goto af
	}
	u = c
	v = h
	H = c
	w = i
	x = 38
	goto S
ag:
	if 1073741823 < ac {
		f = q
		g = C
		goto a
	}
	aM = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		f = q
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	g = C
	goto a
x:
	if 1073741823 < ad {
		k = D
		goto i
	}
	az = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		k = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = D
	goto i
t:
	ay = m.Env.PySequence_List(m, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		goto ag
	}
	D = ay
	ad = ac
	goto x
P:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	D = d
	ad = ax
	goto x
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		bW = m.G1
		bX = m.G6
		bY = *(*int32)(unsafe.Add(a, uint32(bX)))
		m.Env.PyErr_SetString(m, bY, bW+36336)
		a = m.M
		f = e
		g = 38
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = b + 84
	aF = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[109])))
	ae = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[110])))
	if ae != bZ {
		goto ai
	}
	aG = 24
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(E+aG)))
	if aH == 0 {
		goto z
	}
	b2 = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, E, aE, -2147483646, 0)
	a = m.M
	c = b2
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if c != 0 {
		goto al
	}
	f = e
	g = 38
	goto a
z:
	b3 = m.Env.PyObject_VectorcallDict(m, E, aE, int32(-2147483646), int32(0))
	a = m.M
	c = b3
	goto ak
ai:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if b0&8 == 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aG = b1
	goto aj
al:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
am:
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b4 = m.G10
	if af != b4 {
		goto an
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		i = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	i = j
	goto o
an:
	b5 = m.G26
	if af != b5 {
		goto ao
	}
	b6 = m.G26
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+44))
	b8 = m.T0[b7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	F = b8
B:
	if F != 0 {
		i = F
		goto o
	}
	a9 = c
	ba = 0
	bb = c
	bc = 38
	goto R
ao:
	b9 = m.G27
	if af == b9 {
		ca = m.G27
		cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
		cc = m.T0[cb].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		F = cc
		goto B
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[111])))
	cf = m.Env.PyObject_Format(m, j, ce)
	a = m.M
	F = cf
	goto B
af:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	G = m.Env.PyObject_VectorcallMethod(m, cp, b+72, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if G == 0 {
		f = e
		g = 38
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		r = a6
		s = e
		goto v
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	r = a8
	s = e
	goto v
}
func Fn7289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cm = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[113])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + 89434
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, B+88888, b+64)
	a = m.M
b:
	bc = m.G1
	Fn7211(m, bc+5564, 135, bc+2436)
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
	Fn7211(m, a7+5564, d, a7+2436)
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
	bt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 39688
	bw = m.G19
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, ao+48262, b+48)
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
	bk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[115])))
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
	bm = m.G11
	if g == bm {
		goto q
	}
	bn = m.G12
	if g == bn {
		goto q
	}
	bo = m.G5
	if g != bo {
		goto I
	}
q:
	bp = m.G11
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
	bg = Fn7273(m, l3, l1+l2<<2, b+128, Q, b+124, l2, O, bf+5591, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 89434
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, y+88888, b+96)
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
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[115])))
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
		bB = Fn7290(m, u, f)
		a = m.M
		h = bB
		goto t
	}
S:
	bC = Fn7291(m, u, f)
	a = m.M
	h = bC
	goto t
R:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bE = m.G10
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 40323
	bJ = m.G19
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aD+48262, b+32)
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
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[115])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 40323
	bV = m.G19
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, aN+48262, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 40323
	b2 = m.G19
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, aT+48262, b)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[123])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[118])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	aX = b + 132
	cc = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[120])))
	cd = m.G38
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
	Fn7286(m, p)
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
func Fn7454(m *base.Module, l0 int32, l1 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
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
	bE = m.G11
	if f == bE {
		goto k
	}
	bF = m.G12
	if f == bF {
		goto k
	}
	bG = m.G5
	if f != bG {
		goto P
	}
k:
	bH = m.G11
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
	ah = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[124])))
	if ae == 0 {
		goto R
	}
	bJ = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[128])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[132])))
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
	Fn7350(m, bu+49461, br, bu+2462)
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
	Fn7350(m, bx+49461, G, bx+2462)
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
	Fn7350(m, bo+49461, 470, bo+2462)
	a = m.M
	goto g
a:
	bm = m.G1
	Fn7350(m, bm+49461, b, bm+2462)
	a = m.M
	goto g
O:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto t
	}
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aa, bC)
	a = m.M
	if bD != 0 {
		goto Z
	}
	b = 468
	goto a
t:
	ab = Fn7352(m, I)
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
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[124])))
	U = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[128])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[129])))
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
	K = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[126])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW
	au = Fn7342(m, t, as, at)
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
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aj, bM)
	a = m.M
	if bN != 0 {
		goto ah
	}
	b = 469
	goto a
x:
	ak = Fn7352(m, J)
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
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, am, bR)
	a = m.M
	if bS != 0 {
		goto ai
	}
	b = 474
	goto a
y:
	an = Fn7352(m, K)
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
	u = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[133])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[124])))
	if v == 0 {
		goto am
	}
	ce = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[128])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[129])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[124])))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[134])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[131])))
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
	b8 = m.G11
	if k == b8 {
		goto J
	}
	b9 = m.G12
	if k == b9 {
		goto J
	}
	ca = m.G5
	if k != ca {
		goto as
	}
J:
	cb = m.G11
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
	b4 = m.G27
	if O == b4 {
		goto d
	}
	b5 = m.G26
	if O != b5 {
		goto au
	}
	if d != u {
		goto d
	}
	v = 1
	goto e
au:
	b6 = m.G10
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
	R = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[134])))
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
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aJ, ch)
	a = m.M
	if ci != 0 {
		goto aw
	}
	b = 470
	goto a
L:
	aK = Fn7352(m, Q)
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
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aM, cm)
	a = m.M
	if cn != 0 {
		goto ax
	}
	b = 472
	goto a
M:
	aN = Fn7352(m, R)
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
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aW, cv)
	a = m.M
	if cw == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aX = Fn7352(m, T)
	a = m.M
	if aX == 0 {
		goto r
	}
	p = aX
	goto E
f:
	bl = m.G1
	Fn7350(m, bl+49461, 475, bl+2462)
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
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a8, cC)
	a = m.M
	if cD == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a9 = Fn7352(m, U)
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
	cI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[131])))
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
func Fn8135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, U, bw, z, V, G, W, H, X, I, bx, by, J, Y, K int32
	var Z, A, bz, bA, bB, L, bC, bD, aa, N, O, ab, bE, ac, ad, P int32
	var q, r, bF, bG, bH, bI, ae, af, e, c, bJ, Q, bK, u, ag, ah int32
	var bL, bM, bN, ai, n, aj, ak, al, bO, am, bP, an, bQ, bR, i, bS int32
	var ao, bT, ap, bU, bV, aq, ar, as, bW, at, bX, au, bY, bZ, j, b0 int32
	var av, b1, aw, b2, b3, ax, ay, az, b4, aA, b5, aB, b6, b7, k, b8 int32
	var aC, b9, aD, ca, cb, aE, aF, aG, o, cc, aH, cd, aI, ce, cf, aJ int32
	var aK, aL, l, cg, aM, ch, aN, aO, aP, ci, cj, ck, aQ, cl, aR, cm int32
	var cn, aS, aT, aU, aV, co, R, cp, v, aW, aX, cq, cr, cs, aY, f int32
	var ct, cu, S, T, aZ, a0, a1, a2, s, a3, w, a4, a5, p, a6, a7 int32
	var a8, a9, cv, ba, cw, bb, cx, cy, bc, bd, be, bf, bg, bh, bi, g int32
	var h, bj, bk, d, bl, t, B, bm, bn, C, bo, bp, x, D, cz, cA int32
	var cB, E, bq, br, F, bs, bt, bu, y int32
	var cC int64
	_, _ = bB, cB
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	cC = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto l
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 18628
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+88888, b)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bu = m.G1
	Fn7925(m, bu+67698, 963, bu+2114)
	a = m.M
	y = 0
g:
	m.G0 = b + 80
	return y
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 18628
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, D+88888, b+32)
	a = m.M
	goto e
E:
	x = q + 2
	goto c
F:
	x = q + 3
	goto c
h:
	af = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[139])))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Q, bK)
	a = m.M
	if u == 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		n = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	n = u
n:
	aj = m.Env.PyObject_IsInstance(m, e, n)
	a = m.M
	if aj != -1 {
		goto H
	}
	g = 964
	h = n
b:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		d = g
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = g
a:
	bl = m.G1
	Fn7925(m, bl+67698, d, bl+2114)
	a = m.M
	t = 0
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = t
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		y = t
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		y = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = t
	goto g
p:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto I
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
J:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if bE == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto J
	}
	P = ac
I:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = P
	r = b + 72 + P<<2
K:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF == 0 {
		x = q
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bG != 0 {
		goto L
	}
	x = q + 1
	goto c
B:
	L = 0
	bC = m.G1
	bD = Fn8017(m, l3, V, b+56, L, b+72, l2, z, bC+68419, L)
	a = m.M
	if bD < L {
		goto e
	}
	goto p
l:
	if l2 != 2 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	bx = m.G1
	by = Fn8017(m, l3, V, b+56, I, b+72, l2, z, bx+68419, I)
	a = m.M
	if by < I {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
L:
	bH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bH == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bI == 0 {
		goto F
	}
	ae = q + 4
	if ae != 2 {
		q = ae
		r = r + 16
		goto K
	}
	goto h
G:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ah, bM)
	a = m.M
	if bN != 0 {
		goto Q
	}
	d = 964
	goto a
q:
	ai = Fn7944(m, Q)
	a = m.M
	if ai != 0 {
		n = ai
		goto n
	}
	d = 964
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if aj == 0 {
		goto R
	}
	bO = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[140])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if an == 0 {
		goto S
	}
	bQ = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	i = bQ
T:
	if i != 0 {
		goto U
	}
	d = 965
	goto a
d:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		t = bg
		goto o
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	t = bi
	goto o
s:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
R:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto V
	}
	d = 969
	goto a
S:
	bR = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	i = bR
	goto T
U:
	bS = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[140])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if ap == 0 {
		goto W
	}
	bU = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = bU
X:
	if 0 <= aq {
		goto Y
	}
	g = 965
	h = i
	goto b
W:
	bV = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = bV
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bW = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[141])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if au == 0 {
		goto Z
	}
	bY = m.T0[au].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	j = bY
aa:
	if j != 0 {
		goto ab
	}
	d = 966
	goto a
Z:
	bZ = m.Env.PyObject_GetAttr(m, e, at)
	a = m.M
	j = bZ
	goto aa
ab:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[141])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aw == 0 {
		goto ac
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, j)
	a = m.M
	ax = b2
ad:
	if 0 <= ax {
		goto ae
	}
	g = 966
	h = j
	goto b
ac:
	b3 = m.Env.PyObject_SetAttr(m, c, av, j)
	a = m.M
	ax = b3
	goto ad
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	b4 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[142])))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aB == 0 {
		goto af
	}
	b6 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	k = b6
ag:
	if k != 0 {
		goto ah
	}
	d = 967
	goto a
af:
	b7 = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	k = b7
	goto ag
ah:
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[142])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aD == 0 {
		goto ai
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, k)
	a = m.M
	aE = ca
aj:
	if 0 <= aE {
		goto ak
	}
	g = 967
	h = k
	goto b
ai:
	cb = m.Env.PyObject_SetAttr(m, c, aC, k)
	a = m.M
	aE = cb
	goto aj
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG == 0 {
		bf = k
		goto s
	}
	goto d
V:
	cc = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[140])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aI == 0 {
		goto al
	}
	ce = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, o)
	a = m.M
	aJ = ce
am:
	if 0 <= aJ {
		goto an
	}
	g = 969
	h = o
	goto b
al:
	cf = m.Env.PyObject_SetAttr(m, c, aH, o)
	a = m.M
	aJ = cf
	goto am
an:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	l = m.Env.PyList_New(m, int32(2))
	a = m.M
	if l == 0 {
		d = 970
		goto a
	}
	cg = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aM {
		goto ao
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		goto ap
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aP + 1
ap:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cj
	ck = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[141])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aR == 0 {
		goto aq
	}
	cm = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, l)
	a = m.M
	aS = cm
ar:
	if 0 <= aS {
		goto as
	}
	g = 970
	h = l
	goto b
aq:
	cn = m.Env.PyObject_SetAttr(m, c, aQ, l)
	a = m.M
	aS = cn
	goto ar
as:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[143])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, co, R, cp)
	a = m.M
	if v == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		f = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
	f = v
x:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G28
	if ct == cu {
		goto au
	}
	s = 0
	a3 = b + 60
	w = f
	a4 = -2147483648
av:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	p = Fn7937(m, w, a3, a4)
	a = m.M
	if s == a5 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if p != 0 {
		goto aw
	}
	d = 971
	goto a
at:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto z
	}
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aX, cr)
	a = m.M
	if cs != 0 {
		goto ax
	}
	d = 971
	goto a
z:
	aY = Fn7944(m, R)
	a = m.M
	if aY != 0 {
		f = aY
		goto x
	}
	d = 971
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
au:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ + 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	s = T
	a3 = b + 56
	w = S
	a4 = 1
	goto av
aw:
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[142])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bb == 0 {
		goto aA
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, p)
	a = m.M
	bc = cx
aB:
	if 0 <= bc {
		goto aC
	}
	g = 971
	h = p
	goto b
aA:
	cy = m.Env.PyObject_SetAttr(m, c, ba, p)
	a = m.M
	bc = cy
	goto aB
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto d
	}
	bf = p
	goto s
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bJ, c, bK, Y, Z, av, aa, bL, bM, p, H, bN, bO, bP, I int32
	var aw, t, bQ, ax, bR, ay, bS, J, bT, bU, bV, az, aA, bW, n, aB int32
	var b, K, aC, aD, aE, aF, bX, bY, h, aG, aH, ab, bZ, b0, b1, b2 int32
	var aI, aJ, aK, aL, aM, aN, b3, b4, i, aO, aP, b5, b6, b7, b8, aQ int32
	var aR, aS, aT, b9, ca, aU, cb, d, aV, aW, cc, q, cd, aX, ce, u int32
	var ac, aY, ad, aZ, a0, a1, a2, v, a3, ae, af, ag, cf, cg, ah, a4 int32
	var ch, ci, cj, ck, ai, cl, w, L, cm, cn, co, a5, r, cp, cq, x int32
	var N, a6, cr, cs, y, a7, a8, aj, a9, ba, bb, bc, bd, O, be, bf int32
	var bg, bh, bi, ct, cu, z, bj, P, bk, cv, j, cw, bl, cx, ak, cy int32
	var bm, k, cz, cA, cB, cC, cD, Q, bn, bo, cE, A, al, bp, am, bq int32
	var br, bs, bt, B, bu, an, ao, ap, cF, cG, aq, bv, cH, cI, C, cJ int32
	var cK, D, bw, R, bx, cL, cM, by, cN, cO, E, ar, bz, bA, bB, S int32
	var T, U, e, f, bC, cP, g, bD, bE, as, V, at, W, bF, o, l int32
	var X, bG, bH, bI, F, G int32
	var cQ int64
	var s float64
	_, _ = bP, bV
	au = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	bK = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cQ
	if l3 == au {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 5204
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+88888, c)
	a = m.M
c:
	bI = m.G1
	Fn8555(m, bI+5134, 197, bI+2168)
	a = m.M
	F = 0
	G = c
e:
	m.G0 = G + 64
	return F
s:
	if n == 0 {
		goto f
	}
	aB = 0
	b = Fn8709(m, n, 1, aB)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == aB {
		goto O
	}
	if 1073741823 < K {
		goto t
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aD = m.G5
	if b == aD {
		g = aD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 1
P:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aF
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	h = m.Env.PyObject_VectorcallMethod(m, bY, c+56, int32(-2147483647), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	ab = 201
	if h == 0 {
		e = b
		f = ab
		goto a
	}
	bZ = m.G11
	if h == bZ {
		goto v
	}
	b0 = m.G12
	if h == b0 {
		goto v
	}
	b1 = m.G5
	if h != b1 {
		goto Q
	}
v:
	b2 = m.G11
	aJ = base.B2i32(h == b2)
R:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
S:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aN
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	i = m.Env.PyObject_VectorcallMethod(m, b4, c+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if i == 0 {
		e = b
		f = ab
		goto a
	}
	b5 = m.G11
	if i == b5 {
		goto z
	}
	b6 = m.G12
	if i == b6 {
		goto z
	}
	b7 = m.G5
	if i != b7 {
		goto T
	}
z:
	b8 = m.G11
	aR = base.B2i32(i == b8)
U:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aR == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = m.G26
	if b9 != ca {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		d = b
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 1
	d = b
B:
	if d != 0 {
		goto W
	}
	e = b
	f = 202
a:
	bC = m.G1
	Fn8555(m, bC+5134, f, bC+2168)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	as = cP
	V = 0
	at = e
	W = c
X:
	if 1073741823 < as {
		o = V
		l = W
		goto g
	}
	bF = as + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bF
	if bF != 0 {
		o = V
		l = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	o = V
	l = W
g:
	X = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if X == 0 {
		F = o
		G = l
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		F = o
		G = l
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		F = o
		G = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = o
	G = l
	goto e
Y:
	bW = m.Env.PyObject_GetAttr(m, t, ax)
	a = m.M
	n = bW
	goto s
Z:
	if p == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
m:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto Y
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, t, ax)
	a = m.M
	n = bS
	goto s
q:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	t = I
	goto m
r:
	aa = 0
	bL = m.G1
	bM = Fn8685(m, l3, l1+l2<<2, c+56, aa, c+52, l2, Y, bL+5204, aa)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < aa {
		goto Z
	}
	if l2 != 0 {
		t = p
		goto m
	}
	if p != 0 {
		t = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 5204
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 89434
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+88888, c+32)
	a = m.M
	goto c
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	goto r
b:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		o = g
		l = c
		goto g
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	as = bE
	V = g
	at = g
	W = c
	goto X
n:
	e = d
	f = 205
	goto a
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = T
	f = U
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cM
	by = 206
	cN = m.G38
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	E = Fn8545(m, cO, c+60, -2147483647)
	a = m.M
	if E != 0 {
		goto ac
	}
	e = d
	f = by
	goto a
i:
	cv = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[149])))
	cw = m.G5
	if j == cw {
		goto C
	}
	if d == j {
		g = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G27
	if bl != cx {
		goto ad
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(ak) {
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.F64_le(s, base.F64_convert_i32_s(cy*(1-ak&3))) != 0 {
		g = d
		goto b
	}
	goto d
D:
	if bk == 0 {
		goto d
	}
	goto i
j:
	bk = base.B2i32(P < 1)
	goto D
o:
	if z == 0 {
		goto i
	}
	if u&2 != 0 {
		goto af
	}
	bj = z
ag:
	P = bj
	goto j
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = ct - cu
	goto o
ai:
	if 1073741823 < N {
		e = b
		f = w
		goto a
	}
	bh = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	bi = 204
	if bh == 0 {
		S = r
		T = b
		U = bi
		goto h
	}
	e = b
	f = bi
	goto a
E:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		e = b
		f = ab
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	bg = 201
	if bf == 0 {
		S = O
		T = b
		U = bg
		goto h
	}
	e = b
	f = bg
	goto a
f:
	bd = m.G1
	Fn8555(m, bd+5134, 199, bd+2168)
	a = m.M
	o = 0
	l = c
	goto g
O:
	if 1073741823 < K {
		goto f
	}
	bc = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
Q:
	aI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aI < 0 {
		O = h
		goto E
	}
	aJ = aI
	goto R
x:
	cl = m.G1
	w = 204
	L = m.Env.PyObject_Repr(m, b)
	a = m.M
	if L == 0 {
		e = b
		f = w
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[150])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	co = m.G10
	if cn == co {
		r = L
		goto aj
	}
	a5 = Fn8720(m, L, cm)
	a = m.M
	if a5 == 0 {
		e = b
		f = w
		goto a
	}
	r = a5
aj:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[151])))
	x = m.Env.PyUnicode_Concat(m, cq, r)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if x == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto F
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	cr = m.G38
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	y = Fn8545(m, cs, c+60, -2147483647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if y == 0 {
		e = b
		f = w
		goto a
	}
	aj = 0
	Fn8588(m, y, aj, aj, aj)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		e = b
		f = w
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	bb = 204
	if ba == 0 {
		S = y
		T = b
		U = bb
		goto h
	}
	e = b
	f = bb
	goto a
T:
	aQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aQ < 0 {
		O = i
		goto E
	}
	aR = aQ
	goto U
V:
	cb = m.Env.PyNumber_Long(m, b)
	a = m.M
	d = cb
	goto B
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	cc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[152])))
	cd = m.G5
	if q == cd {
		goto I
	}
	if q == d {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G26
	if aX != ce {
		goto ak
	}
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != ac {
		goto al
	}
	v = int32(uint32(u) >> 3)
am:
	if v == 0 {
		goto i
	}
	if v == 1 {
		goto ah
	}
	a3 = v<<2 + 8
	ae = q + a3
	af = v
	ag = d + a3
an:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cf - cg
	if uint32(af) < 2 {
		z = ah
		goto o
	}
	a4 = -4
	if ah == 0 {
		ae = ae + a4
		af = af + -1
		ag = ag + a4
		goto an
	}
	z = ah
	goto o
J:
	if 0 <= ai {
		bk = ai
		goto D
	}
	goto n
I:
	cj = m.Env.PyObject_RichCompare(m, q, d, int32(1))
	a = m.M
	ck = Fn8699(m, cj)
	a = m.M
	ai = ck
	goto J
ak:
	ch = m.G27
	if aX != ch {
		goto I
	}
	ci = Fn8719(m, q, d)
	a = m.M
	ai = ci
	goto J
al:
	aY = 3
	ad = u & aY
	aZ = ac & aY
	if !(uint32(ad) <= uint32(aZ)) {
		P = -1
		goto j
	}
	if !(uint32(aZ) <= uint32(ad)) {
		P = 1
		goto j
	}
	a0 = 3
	a1 = int32(uint32(u) >> (uint(a0) % 32))
	a2 = (a1 - int32(uint32(ac)>>(uint(a0)%32))) * (1 - ad)
	if a2 != 0 {
		P = a2
		goto j
	}
	v = a1
	goto am
af:
	bj = 0 - z
	goto ag
K:
	if bx != 0 {
		g = d
		goto b
	}
	goto d
k:
	bx = base.B2i32(R < 1)
	goto K
p:
	if D == 0 {
		g = d
		goto b
	}
	if A&2 != 0 {
		goto ao
	}
	bw = D
ap:
	R = bw
	goto k
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = cJ - cK
	goto p
l:
	if C < 0 {
		goto n
	}
	bx = C
	goto K
C:
	cH = m.Env.PyObject_RichCompare(m, d, j, int32(1))
	a = m.M
	cI = Fn8699(m, cH)
	a = m.M
	C = cI
	goto l
ad:
	cE = m.G26
	if bl != cE {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if A != al {
		goto ar
	}
	B = int32(uint32(A) >> 3)
as:
	if B == 0 {
		g = d
		goto b
	}
	if B == 1 {
		goto aq
	}
	bu = B<<2 + 8
	an = d + bu
	ao = B
	ap = j + bu
at:
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = cF - cG
	if uint32(ao) < 2 {
		D = aq
		goto p
	}
	bv = -4
	if aq == 0 {
		an = an + bv
		ao = ao + -1
		ap = ap + bv
		goto at
	}
	D = aq
	goto p
ae:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto au
	}
	if base.F64_le(s, float64(0)) != 0 {
		g = d
		goto b
	}
	goto d
au:
	bm = ak & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto av
	}
	if 1 < uint32(bm) {
		goto d
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		g = d
		goto b
	}
aw:
	k = m.Env.PyObject_RichCompare(m, d, j, int32(1))
	a = m.M
	if k == 0 {
		goto n
	}
	cz = m.G11
	if k == cz {
		goto L
	}
	cA = m.G12
	if k == cA {
		goto L
	}
	cB = m.G5
	if k != cB {
		goto ax
	}
L:
	cC = m.G11
	Q = base.B2i32(k == cC)
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		C = Q
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		C = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	C = Q
	goto l
av:
	if bm == 0 {
		g = d
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto aw
ax:
	cD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	Q = cD
	goto ay
ar:
	bp = 3
	am = A & bp
	bq = al & bp
	if !(uint32(am) <= uint32(bq)) {
		R = -1
		goto k
	}
	if !(uint32(bq) <= uint32(am)) {
		R = 1
		goto k
	}
	br = 3
	bs = int32(uint32(A) >> (uint(br) % 32))
	bt = (bs - int32(uint32(al)>>(uint(br)%32))) * (1 - am)
	if bt != 0 {
		R = bt
		goto k
	}
	B = bs
	goto as
ao:
	bw = 0 - D
	goto ap
ac:
	ar = 0
	Fn8588(m, E, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(bz <= 1073741823) {
		e = d
		f = by
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	bB = 206
	if bA != 0 {
		e = d
		f = bB
		goto a
	}
	S = E
	T = d
	U = bB
	goto h
}
func Fn8747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, aI, bY, an, ao, aJ, ap, aK, aq, bZ, b0, aL, b1, V, aM int32
	var ar, b2, W, b3, b4, b5, X, aN, aO, Y, aP, as, at, aQ, b6, Z int32
	var aR, G, aS, f, g, aT, aU, z, b7, aV, aW, aX, b8, b9, ca, aa int32
	var aY, aZ, a0, au, a1, a2, q, ab, d, a3, cb, cc, H, cd, ce, c int32
	var a4, a5, a6, a7, a8, a9, cf, n, cg, ba, ch, av, ci, bb, o, cj int32
	var ck, cl, cm, cn, ac, bc, bd, co, I, aw, be, ax, bf, bg, bh, bi int32
	var J, bj, bk, ay, az, aA, cp, cq, aB, bl, cr, cs, K, ct, cu, L int32
	var bm, ad, bn, bo, bp, bq, br, cv, bs, bt, aC, ae, bu, p, bv, bw int32
	var N, bx, by, e, bz, aD, cw, bA, cx, O, cy, A, bB, bC, bD, aE int32
	var cz, aF, aG, bE, P, cA, aH, bF, bG, af, cB, cC, cD, cE, cF, bH int32
	var B, r, C, D, E, bI, bJ, ag, ah, ai, aj, ak, bK, bL, s, t int32
	var u, v, w, x, bM, bN, cG, cH, cI, cJ, cK, h, i, j, k, l int32
	var bO, Q, y, R, S, bP, bQ, bR, bS, al, bT, bU, am, bV, bW, T int32
	var U int32
	var cL int64
	var F float64
	_, _, _, _, _ = b5, b7, ca, cF, cK
	bX = m.G0
	b = bX - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	cL = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	if l3 == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto j
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 58324
	b7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aV = z + 4318
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto O
	}
	aW = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto Q
	}
	aX = z + 18628
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, z+88888, b)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	a0 = m.G1
	Fn8555(m, a0+58311, 501, a0+2168)
	a = m.M
	T = b
	U = 0
f:
	m.G0 = T + 112
	return U
w:
	if R == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if al == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if am == 0 {
		T = y
		U = S
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		T = y
		U = S
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bW
	if bW != 0 {
		T = y
		U = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	T = y
	U = S
	goto f
a:
	bO = m.G1
	Fn8555(m, bO+58311, i, bO+2168)
	a = m.M
	Q = h
	y = j
	R = k
	S = l
	goto w
S:
	au = 0
	a1 = m.Env.PyLong_FromSsize_t(m, aT)
	a = m.M
	if a1 == au {
		h = au
		i = aS
		j = b
		k = au
		l = f
		goto a
	}
	a2 = 0
	q = a2
	ab = a2
	d = a1
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb+516120+ab)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + 1
U:
	H = m.Env.PyUnicode_FromOrdinal(m, cc)
	a = m.M
	if H != 0 {
		goto V
	}
	ag = q
	ah = 504
	ai = d
	aj = g
	ak = 0
W:
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bK {
		s = ag
		t = ah
		u = b
		v = ai
		w = f
		x = ak
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bL
	if bL != 0 {
		s = ag
		t = ah
		u = b
		v = ai
		w = f
		x = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	s = ag
	t = ah
	u = b
	v = ai
	w = f
	x = ak
o:
	if x == 0 {
		h = s
		i = t
		j = u
		k = v
		l = w
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		h = s
		i = t
		j = u
		k = v
		l = w
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		h = s
		i = t
		j = u
		k = v
		l = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = s
	i = t
	j = u
	k = v
	l = w
	goto a
g:
	aS = 502
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aT = m.Env.PyObject_Size(m, g)
	a = m.M
	if aT != -1 {
		goto S
	}
	aU = 0
	h = aU
	i = aS
	j = b
	k = aU
	l = f
	goto a
t:
	switch l2 + -1 {
	case 0:
		as = 0
		goto x
	case 1:
		goto X
	default:
		goto L
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
u:
	aq = 0
	bZ = m.G1
	b0 = Fn8685(m, l3, l1+l2<<2, b+96, aq, b+88, l2, an, bZ+58324, aq)
	a = m.M
	if b0 < aq {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL != 0 {
		ar = aL
		goto Y
	}
	b1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[152])))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	ar = V
Y:
	if l2 != 0 {
		G = ar
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b2 != 0 {
		G = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W + 58324
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W + 89434
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, W+88888, b+64)
	a = m.M
	goto j
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto u
K:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	goto v
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aQ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if as != 0 {
		G = as
		goto g
	}
	b6 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[152])))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	G = Z
	goto g
X:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	as = Y
	goto x
M:
	aV = z + 5029
	goto N
O:
	aW = 1
	goto P
Q:
	aX = z + 89434
	goto R
y:
	cG = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	cH = m.G1
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+52105, b+32)
	a = m.M
	h = c
	i = 507
	j = b
	k = e
	l = f
	goto a
d:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if D == 0 {
		s = c
		t = B
		u = b
		v = C
		w = f
		x = E
		goto o
	}
	ag = c
	ah = B
	ai = C
	aj = D
	ak = E
	goto W
af:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if aD == 0 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cw == 0 {
		goto y
	}
	bA = 507
	cx = m.G5
	O = m.Env.PySlice_New(m, G, e, cx)
	a = m.M
	if O == 0 {
		h = c
		i = bA
		j = b
		k = e
		l = f
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	A = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if A == 0 {
		h = c
		i = bA
		j = b
		k = e
		l = f
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+56))
	if aE == 0 {
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if cz == 0 {
		goto B
	}
	aF = 507
	aG = 0
	bE = m.G5
	P = m.Env.PySlice_New(m, e, bE, bE)
	a = m.M
	if P != 0 {
		goto ag
	}
	B = aF
	r = A
	C = e
	D = 0
	E = aG
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	c = m.Env.PyObject_VectorcallMethod(m, ce, b+96, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	if c == 0 {
		h = q
		i = 504
		j = b
		k = d
		l = f
		goto a
	}
	if q == 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	cf = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[152])))
	cg = m.G5
	if n == cg {
		goto E
	}
	if c == n {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G27
	if ba != ch {
		goto ah
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(av) {
		goto ai
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.F64_ge(F, base.F64_convert_i32_s(ci*(1-av&3))) == 0 {
		e = d
		goto c
	}
b:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ak:
	bq = Fn8748(m, c, d)
	a = m.M
	if 0 <= bq {
		goto al
	}
	B = 506
	r = c
	C = d
	D = 0
	E = d
	goto d
c:
	if uint32(ab) < 8 {
		q = c
		ab = ab + 4
		d = e
		goto T
	}
	goto af
F:
	if bn == 0 {
		e = d
		goto c
	}
	goto b
h:
	bn = int32(uint32(ad^-1) >> 31)
	goto F
q:
	if L == 0 {
		goto b
	}
	if I&2 != 0 {
		goto am
	}
	bm = L
an:
	ad = bm
	goto h
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	L = ct - cu
	goto q
i:
	if 0 <= K {
		bn = K
		goto F
	}
	h = c
	i = 505
	j = b
	k = d
	l = f
	goto a
E:
	cr = m.Env.PyObject_RichCompare(m, c, n, int32(5))
	a = m.M
	cs = Fn8699(m, cr)
	a = m.M
	K = cs
	goto i
ah:
	co = m.G26
	if ba != co {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if I != aw {
		goto ap
	}
	J = int32(uint32(I) >> 3)
aq:
	if J == 0 {
		goto b
	}
	if J == 1 {
		goto ao
	}
	bj = J << 2
	bk = 8
	ay = c + bj + bk
	az = J
	aA = n + bj + bk
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cp - cq
	if uint32(az) < 2 {
		L = aB
		goto q
	}
	bl = -4
	if aB == 0 {
		ay = ay + bl
		az = az + -1
		aA = aA + bl
		goto ar
	}
	L = aB
	goto q
ai:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto as
	}
	if base.F64_ge(F, float64(0)) != 0 {
		goto b
	}
	e = d
	goto c
as:
	bb = av & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto at
	}
	if 1 < uint32(bb) {
		goto b
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		e = d
		goto c
	}
au:
	o = m.Env.PyObject_RichCompare(m, c, n, int32(5))
	a = m.M
	if o != 0 {
		goto av
	}
	h = c
	i = 505
	j = b
	k = d
	l = f
	goto a
at:
	if bb == 0 {
		e = d
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto au
av:
	cj = m.G11
	if o == cj {
		goto G
	}
	ck = m.G12
	if o == ck {
		goto G
	}
	cl = m.G5
	if o != cl {
		goto aw
	}
G:
	cm = m.G11
	ac = base.B2i32(o == cm)
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		K = ac
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		K = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	K = ac
	goto i
aw:
	cn = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ac = cn
	goto ax
ap:
	be = 3
	ax = I & be
	bf = aw & be
	if !(uint32(ax) <= uint32(bf)) {
		ad = -1
		goto h
	}
	if !(uint32(bf) <= uint32(ax)) {
		ad = 1
		goto h
	}
	bg = 3
	bh = int32(uint32(I) >> (uint(bg) % 32))
	bi = (bh - int32(uint32(aw)>>(uint(bg)%32))) * (1 - ax)
	if bi != 0 {
		ad = bi
		goto h
	}
	J = bh
	goto aq
am:
	bm = 0 - L
	goto an
al:
	if bq == 0 {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
az:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = cv
	ae = c
aA:
	if 1073741823 < aC {
		p = ae
		goto r
	}
	bu = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		p = ae
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = ae
r:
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
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
	if N == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	e = p
	goto c
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		p = d
		goto r
	}
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	aC = bt
	ae = d
	goto aA
B:
	cB = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = m.G1
	cD = m.G13
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, cC+52105, b+48)
	a = m.M
	bH = 0
	B = 507
	r = A
	C = e
	D = bH
	E = bH
	goto d
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aH = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if aH == 0 {
		B = aF
		r = A
		C = e
		D = 0
		E = aG
		goto d
	}
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		B = aF
		r = A
		C = e
		D = aH
		E = aG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = A
	Q = c
	y = b
	R = e
	S = af
	goto w
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bH, b, bI, T, U, ai, V, bJ, bK, o, J, bL, bM, bN, K int32
	var aj, f, ak, al, bO, bP, p, g, am, an, L, bQ, bR, bS, ao, ap int32
	var bT, bU, bV, bW, aq, ar, as, at, bX, au, bY, W, bZ, v, av, aw int32
	var b0, b1, b2, ax, b3, X, b4, w, ay, az, b5, b6, b7, aA, h, b8 int32
	var aB, b9, aC, ca, cb, j, N, aD, cc, cd, Y, Z, aE, aF, aG, aH int32
	var aI, r, x, aJ, e, aK, aL, aM, aN, aO, ce, aa, cf, y, aP, aQ int32
	var cg, ch, ci, aR, aS, aT, aU, k, cj, aV, ck, aW, cl, cm, q, aX int32
	var aY, aZ, a0, a1, a2, cn, co, a3, cp, cq, z, ab, a4, a5, a6, l int32
	var cr, a7, cs, a8, ct, cu, n, O, P, Q, a9, ba, bb, bc, cv, cw int32
	var ac, ad, bd, be, bf, bg, A, bh, s, bi, cx, cy, i, bj, bk, bl int32
	var bm, cz, cA, cB, cC, bn, bo, bp, bq, br, ae, cD, cE, bs, cF, cG int32
	var B, R, bt, bu, bv, af, ag, bw, bx, by, C, D, E, bz, bA, F int32
	var G, H, c, d, bB, t, u, bC, bD, S, bE, bF, bG, I int32
	var cH int64
	_, _ = bN, bS
	ah = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bI = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == ah {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 4424
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 89434
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, L+88888, b)
	a = m.M
b:
	bG = m.G1
	Fn8555(m, bG+4411, 546, bG+2168)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
e:
	if t == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		I = u
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		I = u
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		I = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = u
	goto d
a:
	bB = m.G1
	Fn8555(m, bB+4411, c, bB+2168)
	a = m.M
	t = d
	u = 0
	goto e
I:
	bT = m.G11
	if g == bT {
		goto n
	}
	bU = m.G12
	if g == bU {
		goto n
	}
	bV = m.G5
	if g != bV {
		goto J
	}
n:
	bW = m.G11
	ar = base.B2i32(g == bW)
K:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bX = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[159])))
	if ar == 0 {
		goto L
	}
	bY = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[164])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, au, W, bZ)
	a = m.M
	if v == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		l = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	l = v
p:
	cr = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[165])))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a8 == 0 {
		goto N
	}
	ct = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	n = ct
O:
	if n != 0 {
		goto P
	}
	O = 548
	P = 0
	Q = l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		c = O
		d = P
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba == 0 {
		F = O
		G = P
		H = Q
		goto c
	}
	c = O
	d = P
	goto a
R:
	if o == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
S:
	al = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = 0
	g = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483646), p)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g != 0 {
		goto I
	}
	c = 547
	d = p
	goto a
l:
	if l2 != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	f = K
	goto g
m:
	V = 0
	bJ = m.G1
	bK = Fn8685(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bJ+4424, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK < V {
		goto R
	}
	if l2 != 0 {
		f = o
		goto g
	}
	if o != 0 {
		f = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 4424
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 89434
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+88888, b+32)
	a = m.M
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto m
c:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = F
	d = G
	goto a
h:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		c = C
		d = D
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		c = C
		d = D
		goto a
	}
	F = C
	G = D
	H = E
	goto c
J:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto K
	}
	C = 547
	D = 0
	E = g
	goto h
r:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		t = ag
		u = bw
		goto e
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	t = ag
	u = by
	goto e
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = m.G28
	if cv == cw {
		goto V
	}
	A = n
	bh = b + 68
	s = 0
	bi = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	i = Fn8545(m, A, bh, bi)
	a = m.M
	if s == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if i != 0 {
		goto X
	}
	c = 548
	d = 0
	goto a
L:
	b3 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[160])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, au, X, b4)
	a = m.M
	if w == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		h = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	h = w
u:
	b8 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[161])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aC == 0 {
		goto Z
	}
	ca = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	j = ca
aa:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto ab
	}
	if 1073741823 < N {
		goto v
	}
	aD = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G28
	if cc == cd {
		goto ac
	}
	aI = b + 68
	r = 0
	x = j
	aJ = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	e = Fn8545(m, x, aI, aJ)
	a = m.M
	if r == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if e != 0 {
		goto ae
	}
	c = 551
	d = 0
	goto a
M:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto x
	}
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aw, b1)
	a = m.M
	if b2 != 0 {
		goto af
	}
	c = 548
	d = p
	goto a
x:
	ax = Fn8562(m, W)
	a = m.M
	if ax != 0 {
		l = ax
		goto p
	}
	c = 548
	d = p
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Y:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto y
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, az, b6)
	a = m.M
	if b7 != 0 {
		goto ag
	}
	c = 551
	d = p
	goto a
y:
	aA = Fn8562(m, X)
	a = m.M
	if aA != 0 {
		h = aA
		goto u
	}
	c = 551
	d = p
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Z:
	cb = m.Env.PyObject_GetAttr(m, h, aB)
	a = m.M
	j = cb
	goto aa
k:
	cj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[162])))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aW == 0 {
		goto ah
	}
	cl = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, k, aV)
	a = m.M
	q = cl
ai:
	if q != 0 {
		goto aj
	}
	C = 552
	D = e
	E = k
	goto h
ab:
	if N <= 1073741823 {
		goto ak
	}
	c = 551
	d = p
	goto a
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
al:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aI = b + 64
	r = Z
	x = Y
	aJ = 2
	goto ad
ae:
	aO = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[159])))
	aa = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[160])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aa, cf)
	a = m.M
	if y == 0 {
		goto an
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		k = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	k = y
	goto k
an:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto A
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aQ, ch)
	a = m.M
	if ci != 0 {
		goto ao
	}
	c = 552
	d = e
	goto a
A:
	aR = Fn8562(m, aa)
	a = m.M
	if aR != 0 {
		k = aR
		goto k
	}
	c = 552
	d = e
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	aS = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	aT = 551
	aU = 0
	if aS != 0 {
		c = aT
		d = aU
		goto a
	}
	F = aT
	G = aU
	H = h
	goto c
ah:
	cm = m.Env.PyObject_GetAttr(m, k, aV)
	a = m.M
	q = cm
	goto ai
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	aZ = m.Env.PyObject_IsInstance(m, e, q)
	a = m.M
	if aZ == -1 {
		O = 552
		P = e
		Q = q
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if aZ == 0 {
		ag = e
		goto r
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	a3 = 553
	cp = m.G38
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	z = Fn8545(m, cq, b+68, -2147483647)
	a = m.M
	if z == a2 {
		c = a3
		d = e
		goto a
	}
	ab = 0
	Fn8588(m, z, ab, ab, ab)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		c = a3
		d = e
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	a6 = 553
	if a5 == 0 {
		F = a6
		G = e
		H = z
		goto c
	}
	c = a6
	d = e
	goto a
N:
	cu = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	n = cu
	goto O
V:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
ap:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	A = ac
	bh = b + 64
	s = ad
	bi = 3
	goto W
X:
	cz = m.G11
	if i == cz {
		goto E
	}
	cA = m.G12
	if i == cA {
		goto E
	}
	cB = m.G5
	if i != cB {
		goto ar
	}
E:
	cC = m.G11
	bp = base.B2i32(i == cC)
as:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if bp != 0 {
		ag = 0
		goto r
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	bs = 549
	cF = m.G38
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	B = Fn8545(m, cG, b+68, -2147483647)
	a = m.M
	if B == ae {
		c = bs
		d = ae
		goto a
	}
	R = 0
	Fn8588(m, B, R, R, R)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		c = bs
		d = R
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	bv = 549
	af = 0
	if bu == af {
		F = bv
		G = af
		H = B
		goto c
	}
	c = bv
	d = af
	goto a
ar:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bn <= bo {
		bp = bo
		goto as
	}
	C = 548
	D = bn
	E = i
	goto h
}
func Fn9075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cg, b, an, ch, aa, ci, G, ao, ap, cj, ck, cl, aq, f, cm, cn int32
	var co, cp, ar, as, at, au, av, aw, cq, ab, cr, H, ax, ay, cs, ct int32
	var cu, az, g, cv, cw, cx, cy, aA, aB, aC, aD, aE, aF, cz, ac, cA int32
	var I, aG, aH, cB, cC, cD, aI, j, cE, cF, ad, ae, aJ, aK, aL, aM int32
	var aN, J, w, aO, aP, c, aQ, aR, aS, aT, aU, cG, cH, aV, aW, V int32
	var aX, cI, aY, af, aZ, a0, K, cJ, cK, cL, cM, a1, a2, a3, cN, cO int32
	var cP, W, a4, ag, a5, a6, ah, a7, L, N, a8, a9, e, ba, bb, bc int32
	var cQ, ai, k, O, bd, cR, cS, be, bf, bg, bh, bi, h, d, bj, cT int32
	var aj, cU, P, bk, bl, cV, cW, cX, bm, i, cY, cZ, X, Q, bn, bo int32
	var bp, bq, c0, br, ak, c1, bs, bt, o, R, S, bu, bv, l, bw, bx int32
	var by, bz, bA, bB, bC, c2, bD, c3, bE, c4, c5, T, bF, bG, bH, Y int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, c6, bS, bT, c7, c8, c9 int32
	var al, bU, x, y, U, z, A, bV, bW, bX, bY, bZ, b0, B, C, D int32
	var E, b1, b2, b3, b4, b5, b6, p, q, F, b7, am, r, s, t, b8 int32
	var b9, u, v, ca, cb, Z, cc, cd, ce, cf, n int32
	_, _, _ = cM, cP, c9
	cg = m.G0
	b = cg - 48
	m.G0 = b
	an = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[168])))
	aa = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[169])))
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aa, ci)
	a = m.M
	if G == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		f = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
	f = G
m:
	cm = m.G11
	if f == cm {
		goto n
	}
	cn = m.G12
	if f == cn {
		goto n
	}
	co = m.G5
	if f != co {
		goto P
	}
n:
	cp = m.G11
	at = base.B2i32(f == cp)
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if at == 0 {
		goto p
	}
	aw = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[168])))
	ab = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[170])))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ab, cr)
	a = m.M
	if H == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		g = H
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
	g = H
q:
	cv = m.G11
	if g == cv {
		goto r
	}
	cw = m.G12
	if g == cw {
		goto r
	}
	cx = m.G5
	if g != cx {
		goto S
	}
r:
	cy = m.G11
	aC = base.B2i32(g == cy)
T:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if aC == 0 {
		goto p
	}
	aF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[168])))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[169])))
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ac, cA)
	a = m.M
	if I == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		j = I
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aG + 1
	j = I
t:
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cF = m.G28
	if cE == cF {
		goto V
	}
	aN = b + 44
	J = j
	w = 0
	aO = -2147483648
W:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	c = Fn8850(m, J, aN, aO)
	a = m.M
	if w == aP {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if c != 0 {
		goto X
	}
	Z = 648
i:
	cc = m.G1
	Fn8860(m, cc+52930, Z, cc+2241)
	a = m.M
	n = 0
a:
	m.G0 = b + 48
	return n
p:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		n = cd
		goto a
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	n = cf
	goto a
d:
	Z = 647
	goto i
O:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto Y
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, ap, ck)
	a = m.M
	if cl == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aq = Fn8866(m, aa)
	a = m.M
	if aq == 0 {
		goto d
	}
	f = aq
	goto m
e:
	if v == 0 {
		n = u
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		n = u
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		n = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = u
	goto a
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		u = r
		v = t
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		u = r
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = r
	v = t
	goto e
b:
	b7 = m.G1
	Fn8860(m, b7+52930, F, b7+2241)
	a = m.M
	am = 0
	if p == am {
		u = am
		v = q
		goto e
	}
	r = am
	s = p
	t = q
	goto c
v:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	p = b4
	q = b5
	F = b6
	goto b
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		p = C
		q = D
		F = E
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		p = C
		q = D
		F = E
		goto b
	}
	b3 = B
	b4 = C
	b5 = D
	b6 = E
	goto v
w:
	B = bZ
	C = b0
	D = 0
	E = 647
	goto f
P:
	ar = 0
	as = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if as < ar {
		bZ = f
		b0 = ar
		goto w
	}
	at = as
	goto Q
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, ay, ct)
	a = m.M
	if cu == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn8866(m, ab)
	a = m.M
	if az == 0 {
		goto d
	}
	g = az
	goto q
S:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aB < aA {
		bZ = g
		b0 = aA
		goto w
	}
	aC = aB
	goto T
U:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto x
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aH, cC)
	a = m.M
	if cD != 0 {
		goto aa
	}
	Z = 648
	goto i
x:
	aI = Fn8866(m, ac)
	a = m.M
	if aI != 0 {
		j = aI
		goto t
	}
	Z = 648
	goto i
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aN = b + 40
	J = ad
	w = ae
	aO = 1
	goto W
X:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = m.G21
	if aU == cG {
		goto ad
	}
	cH = m.G20
	if aU != cH {
		goto ae
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != 2 {
		K = aV
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aX {
		aY = aW
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aX + 1
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cI
af:
	af = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ <= 1073741823 {
		a6 = aZ
		ah = af
		a7 = V
		goto A
	}
	L = af
	N = V
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		h = L
		d = N
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bg = c
		bh = L
		bi = N
		goto C
	}
	h = L
	d = N
g:
	bj = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[168])))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[171])))
	cU = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cT, aj, cU)
	a = m.M
	if P == 0 {
		goto ag
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		i = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bk + 1
	i = P
D:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G28
	if cY != cZ {
		goto ah
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn + 1
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bo + 1
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	c0 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[172])))
	if br == 0 {
		goto ak
	}
	bt = b + 40
	o = br
	R = Q
	S = X
	bu = 1
al:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
am:
	l = m.Env.PyObject_Vectorcall(m, S, bt, bu, o)
	a = m.M
	if R == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto F
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if l != 0 {
		goto an
	}
	bC = m.G1
	Fn8860(m, bC+52930, 649, bC+2241)
	a = m.M
ao:
	r = 0
	s = d
	t = h
	goto c
k:
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bV {
		goto H
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	if bW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	if x == 0 {
		p = y
		q = z
		F = A
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		p = y
		q = z
		F = A
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		p = y
		q = z
		F = A
		goto b
	}
	b3 = x
	b4 = y
	b5 = z
	b6 = A
	goto v
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	c6 = Fn8969(m)
	a = m.M
	if c6 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP
	bS = m.G1
	if k != 0 {
		goto aq
	}
	bT = 18628
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + bT
	c7 = m.G38
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, bS+37992, b+32)
	a = m.M
ap:
	if k == 0 {
		goto as
	}
	al = 0
	x = al
	y = al
	U = k
	z = al
	A = 648
	goto k
l:
	x = bH
	y = bK
	U = bJ
	z = bI
	A = bL
	goto k
K:
	bO = m.G1
	Fn8860(m, bO+52930, 649, bO+2241)
	a = m.M
	goto ao
at:
	x = 0
	y = d
	U = i
	z = h
	A = 649
	goto k
L:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto l
C:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	h = bh
	d = bi
	goto g
au:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	k = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k != 0 {
		goto av
	}
	bP = 0
	goto I
N:
	ba = 0
	B = c
	C = ba
	D = ba
	E = 648
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto au
	}
	goto N
A:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
	L = ah
	N = a7
	goto B
aw:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a4 + 1
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a5 {
		L = ag
		N = W
		goto B
	}
	a6 = a5
	ah = ag
	a7 = W
	goto A
z:
	if K < 3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cJ = m.G1
	cK = m.G38
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, cJ+88972, b)
	a = m.M
	goto N
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 2 {
		goto aw
	}
	K = a0
	goto z
ay:
	a1 = 0
	if K < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	a2 = m.G1
	if K == 1 {
		goto aA
	}
	a3 = 18628
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	cN = m.G38
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, a2+37992, b+16)
	a = m.M
az:
	B = c
	C = a1
	D = 0
	E = 648
	goto f
aA:
	a3 = 89434
	goto aB
av:
	O = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if O == 0 {
		bP = 1
		goto I
	}
	bd = 0
	cR = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cS = Fn8968(m, cR, 2)
	a = m.M
	if !(bd <= cS) {
		bH = e
		Y = O
		bI = bd
		bJ = k
		bK = 0
		bL = 648
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		h = O
		d = k
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		h = O
		d = k
		goto g
	}
	bg = e
	bh = O
	bi = k
	goto C
ag:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aC
	}
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bl, cW)
	a = m.M
	if cX == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bm = Fn8866(m, aj)
	a = m.M
	if bm == 0 {
		goto K
	}
	i = bm
	goto D
ak:
	bH = 0
	Y = Q
	bI = h
	bJ = X
	bK = d
	bL = 649
	goto L
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	c1 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[172])))
	if bs == ak {
		goto at
	}
	bt = b + 44
	o = bs
	R = ak
	S = i
	bu = -2147483648
	goto al
an:
	c2 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[173])))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bE == 0 {
		goto aD
	}
	c4 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	T = c4
aE:
	if T != 0 {
		goto aF
	}
	B = l
	C = d
	D = h
	E = 649
	goto f
aD:
	c5 = m.Env.PyObject_GetAttr(m, l, bD)
	a = m.M
	T = c5
	goto aE
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(bF <= 1073741823) {
		r = T
		s = d
		t = h
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		r = T
		s = d
		t = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = T
	s = d
	t = h
	goto c
aq:
	bT = 89434
	goto ar
as:
	bU = m.G1
	Fn8860(m, bU+52930, 648, bU+2241)
	a = m.M
	n = 0
	goto a
}
func Fn9781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, F, bI, t, V, G, W, H, X, I, Y, J, Z, bJ, bK int32
	var K, aa, L, ab, N, ac, O, ad, u, bL, bM, bN, bO, bP, ae, af int32
	var P, ag, Q, bQ, ah, ai, R, i, j, bR, bS, bT, bU, aj, ak, bV int32
	var al, am, g, an, c, bW, ao, bX, bY, ap, aq, bZ, ar, b0, as, b1 int32
	var b2, at, b3, au, b4, av, b5, b6, aw, ax, b7, S, b8, o, ay, az int32
	var b9, ca, cb, aA, e, cc, aB, cd, aC, ce, cf, f, cg, aD, ch, aE int32
	var ci, cj, k, ck, cl, T, U, aF, aG, aH, aI, p, l, aJ, aK, h int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, cm, aU, cn, aV, co, cp, aW int32
	var v, aX, aY, aZ, a0, cq, a1, cr, cs, a2, a3, a4, a5, ct, a6, cu int32
	var cv, a7, a8, a9, ba, cw, bb, cx, cy, bc, bd, be, bf, bg, bh, q int32
	var bi, bj, bk, bl, bm, bn, d, bo, n, w, bp, bq, x, br, bs, y int32
	var bt, bu, z, bv, bw, r, A, cz, cA, cB, B, bx, by, C, bz, bA int32
	var D, bB, bC, E, bD, bE, bF, s int32
	var bG, cC, cD int64
	_, _ = bN, cB
	bH = m.G0
	b = bH - 112
	m.G0 = b
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	F = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, u+88888, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bF = m.G1
	Fn9467(m, bF+67437, 1326, bF+2593)
	a = m.M
	s = 0
e:
	m.G0 = b + 112
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 18628
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, A+88888, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	bV = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[177])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if ao == 0 {
		goto G
	}
	bX = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	ap = bX
H:
	aq = 0
	if aq <= ap {
		goto I
	}
	d = 1327
a:
	bo = m.G1
	Fn9467(m, bo+67437, d, bo+2593)
	a = m.M
	n = aq
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		s = n
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		s = n
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = n
	goto e
s:
	ae = 0
	af = (ae - l2) & 3
	if af == ae {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ag = af
	Q = l2
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ == 0 {
		r = Q
		goto b
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto K
	}
	R = ah
J:
	if uint32(l2+-1) < 3 {
		goto f
	}
	i = b + 96 + R<<2
	j = R
L:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if bR == 0 {
		r = j
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bS != 0 {
		goto M
	}
	r = j + 1
	goto b
B:
	bO = m.G1
	bP = Fn9620(m, l3, V, b+64, b+96, l2, t, bO+68419)
	a = m.M
	if bP < 0 {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bJ = m.G1
	bK = Fn9620(m, l3, V, b+64, b+96, l2, t, bJ+68419)
	a = m.M
	if bK < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bT == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bU == 0 {
		goto F
	}
	aj = 4
	ak = j + aj
	if ak != aj {
		i = i + 16
		j = ak
		goto L
	}
	goto f
G:
	bY = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	ap = bY
	goto H
I:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[178])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if as == 0 {
		goto V
	}
	b1 = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, am)
	a = m.M
	at = b1
W:
	if 0 <= at {
		goto X
	}
	d = 1328
	goto a
V:
	b2 = m.Env.PyObject_SetAttr(m, c, ar, am)
	a = m.M
	at = b2
	goto W
X:
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[179])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if av == 0 {
		goto Y
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, an)
	a = m.M
	aw = b5
Z:
	if 0 <= aw {
		goto aa
	}
	d = 1329
	goto a
Y:
	b6 = m.Env.PyObject_SetAttr(m, c, au, an)
	a = m.M
	aw = b6
	goto Z
aa:
	ax = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[181])))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b7, S, b8)
	a = m.M
	if o == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		e = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
	e = o
t:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[182])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aC == 0 {
		goto ac
	}
	ce = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, g, aB)
	a = m.M
	f = ce
ad:
	if f != 0 {
		goto ae
	}
	q = 1330
af:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if f == 0 {
		d = q
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		d = q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = q
		goto a
	}
	bm = q
	bn = f
ag:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	d = bm
	goto a
ab:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto v
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, az, ca)
	a = m.M
	if cb != 0 {
		goto ah
	}
	d = 1330
	goto a
v:
	aA = Fn9486(m, S)
	a = m.M
	if aA != 0 {
		e = aA
		goto t
	}
	d = 1330
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	cf = m.Env.PyObject_GetAttr(m, g, aB)
	a = m.M
	f = cf
	goto ad
ae:
	cg = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[183])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aE == 0 {
		goto ai
	}
	ci = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, g, aD)
	a = m.M
	k = ci
aj:
	if k != 0 {
		goto ak
	}
	q = 1331
	goto af
ai:
	cj = m.Env.PyObject_GetAttr(m, g, aD)
	a = m.M
	k = cj
	goto aj
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G28
	if ck == cl {
		goto al
	}
	p = e
	l = 0
	aJ = b + 68
	aK = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	h = Fn9476(m, p, aJ, aK)
	a = m.M
	if l == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aT = 1330
	if h == 0 {
		d = aT
		goto a
	}
	cm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[184])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aV == 0 {
		goto an
	}
	co = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, h)
	a = m.M
	aW = co
ao:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW < 0 {
		goto ap
	}
	if 1073741823 < v {
		goto z
	}
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[185])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[186])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if a1 == 0 {
		goto aq
	}
	cr = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, aZ)
	a = m.M
	a2 = cr
ar:
	if 0 <= a2 {
		goto as
	}
	d = 1332
	goto a
al:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aF + 1
at:
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
au:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	p = T
	l = U
	aJ = b + 64
	aK = 3
	goto am
an:
	cp = m.Env.PyObject_SetAttr(m, c, aU, h)
	a = m.M
	aW = cp
	goto ao
ap:
	if 1073741823 < v {
		d = aT
		goto a
	}
	bg = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	bh = 1330
	if bg != 0 {
		d = bh
		goto a
	}
	bm = bh
	bn = h
	goto ag
aq:
	cs = m.Env.PyObject_SetAttr(m, c, a0, aZ)
	a = m.M
	a2 = cs
	goto ar
as:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[185])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[187])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if a6 == 0 {
		goto av
	}
	cu = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = cu
aw:
	if 0 <= a7 {
		goto ax
	}
	d = 1333
	goto a
av:
	cv = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = cv
	goto aw
ax:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[188])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bb == 0 {
		goto ay
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a9)
	a = m.M
	bc = cx
az:
	if 0 <= bc {
		goto aA
	}
	d = 1334
	goto a
ay:
	cy = m.Env.PyObject_SetAttr(m, c, ba, a9)
	a = m.M
	bc = cy
	goto az
aA:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		n = bd
		goto r
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	n = bf
	goto r
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, b, f, bV, bW, ae, bX, bY, bZ, n, af, ag, b0, Q, b1, A int32
	var ah, ai, b2, b3, b4, aj, h, b5, ak, b6, al, b7, b8, t, am, an int32
	var b9, ca, ao, ap, aq, ar, as, R, at, au, av, cb, S, cc, B, aw int32
	var ax, cd, ce, cf, ay, i, cg, az, ch, aA, ci, cj, j, aB, aC, ck int32
	var cl, T, U, aD, aE, aF, aG, aH, C, aI, u, cm, c, aJ, aK, aL int32
	var aM, aN, cn, co, aO, aP, K, aQ, cp, aR, V, aS, aT, D, cq, cr int32
	var cs, ct, aU, aV, aW, cu, cv, cw, L, aX, W, aY, aZ, X, a0, E int32
	var F, a1, a2, e, a3, a4, cx, Y, o, G, cy, cz, a5, a6, a7, a8 int32
	var a9, H, I, Z, ba, bb, N, bc, bd, be, bf, bg, cA, bh, bi, cB int32
	var cC, cD, bj, bk, bl, k, bm, bn, cE, aa, cF, J, bo, bp, cG, cH int32
	var cI, bq, l, cJ, br, cK, bs, cL, cM, v, bt, bu, cN, cO, g, bv int32
	var bw, bx, by, cP, cQ, cR, cS, bz, q, r, bA, bB, bC, bD, bE, ab int32
	var bF, cT, bG, O, bH, bI, bJ, bK, bL, bM, w, s, p, x, bN, bO int32
	var bP, bQ, y, z, bR, bS, d, ac, cU, bT, P, ad int32
	_, _, _ = ct, cw, cD
	bU = m.G0
	b = bU - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bV {
	case 0:
		goto N
	case 1:
		goto O
	default:
		ad = 0
	}
k:
	m.G0 = b + 48
	return ad
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9883(m, l0)
	a = m.M
	ad = P
	goto k
a:
	ac = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cU == ac {
		P = ac
		goto e
	}
	bT = m.G1
	Fn9966(m)
	a = m.M
	Fn9872(m, bT+185, d, bT+2403)
	a = m.M
	P = ac
	goto e
f:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		d = y
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		d = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = y
	goto a
c:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if p == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if x == 0 {
		d = w
		goto a
	}
	y = w
	z = x
	goto f
m:
	bM = 0
	w = 66
	s = n
	p = bM
	x = bM
	goto c
n:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if bC == 0 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bF {
		bG = ab
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF + 1
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = cT
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ad = bG
	goto k
d:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		d = r
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = r
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bm + 1
R:
	bn = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[189])))
	aa = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[190])))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cE, aa, cF)
	a = m.M
	if J == 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		l = J
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bo + 1
	l = J
p:
	cJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[191])))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bs == 0 {
		goto T
	}
	cL = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l, br)
	a = m.M
	v = cL
U:
	if v != 0 {
		goto V
	}
	w = 67
	s = l
	p = 0
	x = k
	goto c
q:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto b
O:
	if l2 != 0 {
		goto W
	}
	d = 68
	goto a
N:
	bW = m.G5
	if l2 == bW {
		goto X
	}
	ae = 45
	if l2 == 0 {
		d = ae
		goto a
	}
	bX = m.G1
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+22475)
	a = m.M
	d = ae
	goto a
X:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
Y:
	ag = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189])))
	Q = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[190])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Q, b1)
	a = m.M
	if A == 0 {
		goto Z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		h = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	h = A
r:
	b5 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[191])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if al == 0 {
		goto aa
	}
	b7 = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	t = b7
ab:
	if t != 0 {
		goto ac
	}
	w = 66
	s = n
	p = h
	x = 0
	goto c
Z:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ad
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, ai, b3)
	a = m.M
	if b4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aj = Fn9879(m, Q)
	a = m.M
	if aj == 0 {
		goto m
	}
	h = aj
	goto r
aa:
	b8 = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	t = b8
	goto ab
ac:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	ao = m.Env.PyObject_VectorcallMethod(m, ca, b+40, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if ao == 0 {
		d = 66
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	if au != 0 {
		goto b
	}
	bl = R
	goto q
W:
	av = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[189])))
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[190])))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cb, S, cc)
	a = m.M
	if B == 0 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		i = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aw + 1
	i = B
v:
	cg = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[193])))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aA == 0 {
		goto af
	}
	ci = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, i, az)
	a = m.M
	j = ci
ag:
	if j != 0 {
		goto ah
	}
	y = 69
	z = i
	goto f
ae:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto w
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, ax, ce)
	a = m.M
	if cf != 0 {
		goto ai
	}
	d = 69
	goto a
w:
	ay = Fn9879(m, S)
	a = m.M
	if ay != 0 {
		i = ay
		goto v
	}
	d = 69
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	cj = m.Env.PyObject_GetAttr(m, i, az)
	a = m.M
	j = cj
	goto ag
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G28
	if ck == cl {
		goto aj
	}
	aH = b + 44
	C = j
	aI = -2147483647
	u = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	c = Fn9866(m, C, aH, aI)
	a = m.M
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if c != 0 {
		goto al
	}
	d = 69
	goto a
aj:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
am:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
an:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aH = b + 40
	C = T
	aI = 2
	u = U
	goto ak
al:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G21
	if aN == cn {
		goto ao
	}
	co = m.G20
	if aN != co {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		D = aO
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		aR = aP
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = cp
aq:
	V = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if aS <= 1073741823 {
		aZ = K
		X = V
		a0 = aS
		goto B
	}
	E = K
	F = V
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		H = E
		I = F
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		a7 = c
		a8 = E
		a9 = F
		goto D
	}
	H = E
	I = F
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	if N == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd == 0 {
		bl = N
		goto q
	}
	goto b
F:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cA = Fn9965(m)
	a = m.M
	if cA != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	bh = m.G1
	if o != 0 {
		goto as
	}
	bi = 18628
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + bi
	cB = m.G38
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, bh+37992, b+32)
	a = m.M
ar:
	bj = 69
	if o == 0 {
		d = bj
		goto a
	}
	bk = 0
	w = bj
	s = o
	p = bk
	x = bk
	goto c
D:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	H = a8
	I = a9
	goto g
ap:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto au
	}
	q = c
	r = 69
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	E = aZ
	F = X
	goto C
av:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
aw:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= aY {
		E = L
		F = W
		goto C
	}
	aZ = L
	X = W
	a0 = aY
	goto B
A:
	if D < 3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cq = m.G1
	cr = m.G38
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+88972, b)
	a = m.M
	q = c
	r = 69
	goto d
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto av
	}
	D = aT
	goto A
ax:
	aU = 69
	if D < 0 {
		q = c
		r = aU
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	aV = m.G1
	if D == 1 {
		goto ay
	}
	aW = 18628
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cu = m.G38
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, aV+37992, b+16)
	a = m.M
	q = c
	r = aU
	goto d
ay:
	aW = 89434
	goto az
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	o = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		be = 0
		goto F
	}
	G = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if G == 0 {
		be = 1
		goto F
	}
	cy = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cz = Fn9964(m, cy, 2)
	a = m.M
	if !(0 <= cz) {
		w = 69
		s = o
		p = G
		x = e
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		H = o
		I = G
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		H = o
		I = G
		goto g
	}
	a7 = e
	a8 = o
	a9 = G
	goto D
as:
	bi = 89434
	goto at
S:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto I
	}
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, bp, cH)
	a = m.M
	if cI != 0 {
		goto aA
	}
	y = 67
	z = k
	goto f
I:
	bq = Fn9879(m, aa)
	a = m.M
	if bq != 0 {
		l = bq
		goto p
	}
	y = 67
	z = k
	goto f
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
T:
	cM = m.Env.PyObject_GetAttr(m, l, br)
	a = m.M
	v = cM
	goto U
V:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	g = m.Env.PyObject_VectorcallMethod(m, cO, b+40, int32(-2147483646), int32(0))
	a = m.M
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
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if g == 0 {
		d = 67
		goto a
	}
	cP = m.G11
	if g == cP {
		goto M
	}
	cQ = m.G12
	if g == cQ {
		goto M
	}
	cR = m.G5
	if g != cR {
		goto aB
	}
M:
	cS = m.G11
	bC = base.B2i32(g == cS)
	goto n
aB:
	bz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bz {
		bC = bz
		goto n
	}
	q = g
	r = 67
	goto d
P:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		P = bJ
		goto e
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	P = bL
	goto e
}
