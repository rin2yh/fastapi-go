//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p96"
	"unsafe"
)

func Fn393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var q, r, bv, bw, bx, by, ar, as, k, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, l, W, aw, ax, ay, bE, az, bF, aA, bG, bH, n int32
	var X, bI, aB, bJ, aC, bK, bL, s, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, aO, b5, y, Z int32
	var b6, aP, aa, aQ, aR, aS, aT, z, aU, ab, ac, ad, b7, b8, ae, aV int32
	var b9, af, ca, cb, cc, aW, cd, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var cl, cm, cn, co, aZ, cp, cq, cr, cs, ct, cu, a0, cv, cw, a1, cx int32
	var A, a2, a3, cy, cz, t, a4, e, a5, a6, a7, a8, a9, g, h, i int32
	var ba, ag, bb, o, p, bc, bd, j, H, be, bf, B, I, cA, cB, cC int32
	var J, bg, bh, K, bi, bj, bk, C int32
	var cD int64
	var cE, cF, u, v float64
	_, _ = br, cC
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 72319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+104387, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn225(m, bk+72302, 231, bk+2828)
	a = m.M
	C = 0
h:
	m.G0 = b + 80
	return C
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 72319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21106
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+104387, b+32)
	a = m.M
	goto f
E:
	B = q + 2
	goto e
F:
	B = q + 3
	goto e
i:
	as = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		l = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	l = w
r:
	W = 232
	aw = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aw != -1 {
		goto H
	}
	g = l
	h = 0
	i = W
d:
	Fn206(m, g)
	a = m.M
	Fn206(m, h)
	a = m.M
	ba = m.G1
	Fn225(m, ba+72302, i, ba+2828)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		j = ag
		goto j
	}
	o = bb
	p = ag
k:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		j = p
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		j = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = j
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = j
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = j
	goto h
s:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = U
	r = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if bv == 0 {
		B = q
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bw != 0 {
		goto L
	}
	B = q + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn351(m, l3, ai, b+56, R, b+72, l2, D, bs+72319, R)
	a = m.M
	if bt < R {
		goto f
	}
	goto s
p:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto i
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn351(m, l3, ai, b+56, O, b+72, l2, D, bn+72319, O)
	a = m.M
	if bo < O {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
L:
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if by == 0 {
		goto F
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto K
	}
	goto i
t:
	a9 = 0
	g = a9
	h = a9
	i = 232
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn244(m, V)
	a = m.M
	if av == 0 {
		goto t
	}
	l = av
	goto r
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aw == 0 {
		goto v
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	n = bG
S:
	X = 0
	if n != 0 {
		goto T
	}
	g = X
	h = 0
	i = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 234
	if d != 0 {
		goto X
	}
	g = X
	h = 0
	i = G
	goto d
v:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		o = f
		p = F
		goto k
	}
	j = F
	goto j
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	n = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	s = bK
aa:
	if s != 0 {
		goto ab
	}
	g = n
	h = 0
	i = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	s = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if n == s {
		goto U
	}
	goto v
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		g = X
		h = d
		i = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G23
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G23
	if aM != bW {
		goto af
	}
	cE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G12
	if base.F64_lt(cF, cE) == 0 {
		goto b
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		o = f
		p = e
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		o = f
		p = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = e
	goto k
ac:
	bU = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	c = bU
	goto ad
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
	e = t
	goto a
l:
	cz = m.G11
	t = cz
	goto n
z:
	cy = m.G12
	if a3 < 0 {
		t = cy
		goto n
	}
	goto l
o:
	if A == 0 {
		goto l
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
b:
	cx = m.G11
	e = cx
	goto a
c:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	g = c
	h = d
	i = G
	goto d
ae:
	b4 = m.G24
	if x != b4 {
		goto ai
	}
	if d == c {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G24
	if aO != b5 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	if z == 0 {
		goto l
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = d + aU
	ac = z
	ad = c + aU
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b7 - b8
	if uint32(ac) < 2 {
		A = ae
		goto o
	}
	aV = -4
	if ae == 0 {
		ab = ab + aV
		ac = ac + -1
		ad = ad + aV
		goto an
	}
	A = ae
	goto o
af:
	bY = m.G24
	if aM != bY {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G12
	if base.F64_lt(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto b
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G12
	if base.F64_lt(u, float64(0)) == 0 {
		goto b
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	if 1 < uint32(aN) {
		goto b
	}
	b2 = m.G12
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = b2
	goto a
aq:
	b3 = m.G12
	if aN == 0 {
		e = b3
		goto a
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
am:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cv - cw
	goto o
ai:
	cf = m.G25
	if x != cf {
		goto ar
	}
	if d == c {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G25
	if cg != ch {
		goto c
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto A
	}
	g = c
	h = d
	i = G
	goto d
aj:
	b9 = m.G23
	if aO != b9 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = m.G12
	if base.F64_gt(v, base.F64_convert_i32_s(ca*(1-af&3))) != 0 {
		e = cb
		goto a
	}
	goto b
ak:
	b6 = m.G12
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		t = b6
		goto n
	}
	if uint32(aa) < uint32(aQ) {
		goto l
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto al
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	cc = m.G12
	if base.F64_gt(v, float64(0)) == 0 {
		goto b
	}
	e = cc
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	cd = m.G12
	if 1 < uint32(aW) {
		e = cd
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
au:
	if aW == 0 {
		goto b
	}
	ce = m.G12
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = ce
	goto a
A:
	ct = m.G11
	cu = m.G12
	if aX < 0 {
		goto av
	}
	a0 = ct
aw:
	e = a0
	goto a
ar:
	cj = m.G39
	if x != cj {
		goto ax
	}
	if d == c {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G39
	if aY != ck {
		goto ay
	}
	cl = Fn394(m, d, c)
	a = m.M
	e = cl
	goto a
ax:
	co = m.G40
	if x != co {
		goto c
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G40
	if aZ != cp {
		goto az
	}
	cq = Fn396(m, d, c)
	a = m.M
	e = cq
	goto a
ay:
	cm = m.G40
	if aY != cm {
		goto c
	}
	cn = Fn395(m, d, c)
	a = m.M
	e = cn
	goto a
az:
	cr = m.G39
	if aZ != cr {
		goto c
	}
	cs = Fn397(m, d, c)
	a = m.M
	e = cs
	goto a
av:
	a0 = cu
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var r, s, bv, bw, bx, by, ar, as, l, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, n, W, aw, ax, ay, bE, az, bF, aA, bG, bH, o int32
	var X, bI, aB, bJ, aC, bK, bL, t, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, b5, aO, b6, y int32
	var Z, b7, aP, aa, aQ, aR, aS, aT, z, b8, aU, ab, ac, ad, b9, ca int32
	var ae, aV, cb, af, cc, cd, ce, aW, cf, cg, ch, ci, cj, ck, aX, cl int32
	var cm, cn, aY, co, cp, cq, cr, cs, ct, aZ, cu, cv, cw, cx, cy, cz int32
	var a0, cA, cB, a1, cC, A, cD, a2, a3, cE, cF, g, a4, e, a5, a6 int32
	var a7, a8, a9, h, i, j, ba, ag, bb, p, q, bc, bd, k, H, be int32
	var bf, B, I, cG, cH, cI, J, bg, bh, K, bi, bj, bk, C int32
	var cJ int64
	var cK, cL, u, v float64
	_, _ = br, cI
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto o
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 87724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+104387, b)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn225(m, bk+87707, 236, bk+2828)
	a = m.M
	C = 0
i:
	m.G0 = b + 80
	return C
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 87724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21106
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, I+104387, b+32)
	a = m.M
	goto g
E:
	B = r + 2
	goto e
F:
	B = r + 3
	goto e
j:
	as = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		n = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	n = w
q:
	W = 237
	aw = m.Env.PyObject_IsInstance(m, l, n)
	a = m.M
	if aw != -1 {
		goto H
	}
	h = n
	i = 0
	j = W
d:
	Fn206(m, h)
	a = m.M
	Fn206(m, i)
	a = m.M
	ba = m.G1
	Fn225(m, ba+87707, j, ba+2828)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		k = ag
		goto k
	}
	p = bb
	q = ag
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		k = q
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		k = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = k
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = k
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = k
	goto i
r:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv == 0 {
		B = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bw != 0 {
		goto L
	}
	B = r + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn351(m, l3, ai, b+56, R, b+72, l2, D, bs+87724, R)
	a = m.M
	if bt < R {
		goto g
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn351(m, l3, ai, b+56, O, b+72, l2, D, bn+87724, O)
	a = m.M
	if bo < O {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto r
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
L:
	bx = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if by == 0 {
		goto F
	}
	ar = r + 4
	if ar != 2 {
		r = ar
		s = s + 16
		goto K
	}
	goto j
s:
	a9 = 0
	h = a9
	i = a9
	j = 237
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn244(m, V)
	a = m.M
	if av == 0 {
		goto s
	}
	n = av
	goto q
H:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	o = bG
S:
	X = 0
	if o != 0 {
		goto T
	}
	h = X
	i = 0
	j = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 239
	if d != 0 {
		goto X
	}
	h = X
	i = 0
	j = G
	goto d
u:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		p = f
		q = F
		goto l
	}
	k = F
	goto k
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	o = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	t = bK
aa:
	if t != 0 {
		goto ab
	}
	h = o
	i = 0
	j = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	t = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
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
	if o == t {
		goto U
	}
	goto u
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		h = X
		i = d
		j = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G23
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G23
	if aM != bW {
		goto af
	}
	cK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G12
	if base.F64_le(cL, cK) == 0 {
		goto c
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		p = f
		q = e
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		p = f
		q = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = f
	q = e
	goto l
ac:
	bU = m.Env.PyObject_GetAttr(m, l, aK)
	a = m.M
	c = bU
	goto ad
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
	e = g
	goto a
y:
	cF = m.G11
	g = cF
	goto f
z:
	cE = m.G12
	if a3 < 1 {
		g = cE
		goto f
	}
	goto y
n:
	cD = m.G12
	if A == 0 {
		g = cD
		goto f
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
c:
	cC = m.G11
	e = cC
	goto a
b:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	h = c
	i = d
	j = G
	goto d
ae:
	b4 = m.G24
	if x != b4 {
		goto ai
	}
	b5 = m.G12
	if d == c {
		e = b5
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G24
	if aO != b6 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	b8 = m.G12
	if z == 0 {
		g = b8
		goto f
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = z
	ac = d + aU
	ad = c + aU
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b9 - ca
	if uint32(ab) < 2 {
		A = ae
		goto n
	}
	aV = -4
	if ae == 0 {
		ab = ab + -1
		ac = ac + aV
		ad = ad + aV
		goto an
	}
	A = ae
	goto n
af:
	bY = m.G24
	if aM != bY {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G12
	if base.F64_le(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto c
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G12
	if base.F64_le(u, float64(0)) == 0 {
		goto c
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	if 1 < uint32(aN) {
		goto c
	}
	b2 = m.G12
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = b2
	goto a
aq:
	b3 = m.G12
	if aN == 0 {
		e = b3
		goto a
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
am:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cA - cB
	goto n
ai:
	ch = m.G25
	if x != ch {
		goto ar
	}
	ci = m.G12
	if d == c {
		e = ci
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G25
	if cj != ck {
		goto b
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto A
	}
	h = c
	i = d
	j = G
	goto d
aj:
	cb = m.G23
	if aO != cb {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = m.G12
	if base.F64_ge(v, base.F64_convert_i32_s(cc*(1-af&3))) != 0 {
		e = cd
		goto a
	}
	goto c
ak:
	b7 = m.G12
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		g = b7
		goto f
	}
	if uint32(aa) < uint32(aQ) {
		goto y
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto al
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	ce = m.G12
	if base.F64_ge(v, float64(0)) == 0 {
		goto c
	}
	e = ce
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	cf = m.G12
	if 1 < uint32(aW) {
		e = cf
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto b
au:
	if aW == 0 {
		goto c
	}
	cg = m.G12
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = cg
	goto a
A:
	cy = m.G11
	cz = m.G12
	if aX < 1 {
		goto av
	}
	a0 = cy
aw:
	e = a0
	goto a
ar:
	cm = m.G39
	if x != cm {
		goto ax
	}
	cn = m.G12
	if d == c {
		e = cn
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G39
	if aY != co {
		goto ay
	}
	cp = Fn399(m, d, c)
	a = m.M
	e = cp
	goto a
ax:
	cs = m.G40
	if x != cs {
		goto b
	}
	ct = m.G12
	if d == c {
		e = ct
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G40
	if aZ != cu {
		goto az
	}
	cv = Fn401(m, d, c)
	a = m.M
	e = cv
	goto a
ay:
	cq = m.G40
	if aY != cq {
		goto b
	}
	cr = Fn400(m, d, c)
	a = m.M
	e = cr
	goto a
az:
	cw = m.G39
	if aZ != cw {
		goto b
	}
	cx = Fn402(m, d, c)
	a = m.M
	e = cx
	goto a
av:
	a0 = cz
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var q, r, bv, bw, bx, by, ar, as, k, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, l, W, aw, ax, ay, bE, az, bF, aA, bG, bH, n int32
	var X, bI, aB, bJ, aC, bK, bL, s, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, aO, b5, y, Z int32
	var aP, aa, aQ, b6, aR, aS, aT, z, aU, ab, ac, ad, b7, b8, ae, aV int32
	var b9, af, ca, cb, cc, aW, cd, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var cl, cm, cn, co, aZ, cp, cq, cr, cs, ct, cu, a0, cv, cw, cx, a1 int32
	var A, a2, a3, cy, cz, t, a4, e, a5, a6, a7, a8, a9, g, h, i int32
	var ba, ag, bb, o, p, bc, bd, j, H, be, bf, B, I, cA, cB, cC int32
	var J, bg, bh, K, bi, bj, bk, C int32
	var cD int64
	var cE, cF, u, v float64
	_, _ = br, cC
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 77079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+104387, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn225(m, bk+77062, 241, bk+2828)
	a = m.M
	C = 0
h:
	m.G0 = b + 80
	return C
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 77079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21106
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+104387, b+32)
	a = m.M
	goto f
E:
	B = q + 2
	goto e
F:
	B = q + 3
	goto e
i:
	as = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		l = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	l = w
r:
	W = 242
	aw = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aw != -1 {
		goto H
	}
	g = l
	h = 0
	i = W
d:
	Fn206(m, g)
	a = m.M
	Fn206(m, h)
	a = m.M
	ba = m.G1
	Fn225(m, ba+77062, i, ba+2828)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		j = ag
		goto j
	}
	o = bb
	p = ag
k:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		j = p
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		j = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = j
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = j
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = j
	goto h
s:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = U
	r = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if bv == 0 {
		B = q
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bw != 0 {
		goto L
	}
	B = q + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn351(m, l3, ai, b+56, R, b+72, l2, D, bs+77079, R)
	a = m.M
	if bt < R {
		goto f
	}
	goto s
p:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto i
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn351(m, l3, ai, b+56, O, b+72, l2, D, bn+77079, O)
	a = m.M
	if bo < O {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
L:
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if by == 0 {
		goto F
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto K
	}
	goto i
t:
	a9 = 0
	g = a9
	h = a9
	i = 242
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn244(m, V)
	a = m.M
	if av == 0 {
		goto t
	}
	l = av
	goto r
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aw == 0 {
		goto v
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	n = bG
S:
	X = 0
	if n != 0 {
		goto T
	}
	g = X
	h = 0
	i = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 244
	if d != 0 {
		goto X
	}
	g = X
	h = 0
	i = G
	goto d
v:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		o = f
		p = F
		goto k
	}
	j = F
	goto j
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	n = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	s = bK
aa:
	if s != 0 {
		goto ab
	}
	g = n
	h = 0
	i = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	s = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if n == s {
		goto U
	}
	goto v
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		g = X
		h = d
		i = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G23
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G23
	if aM != bW {
		goto af
	}
	cE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G12
	if base.F64_gt(cF, cE) == 0 {
		goto b
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		o = f
		p = e
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		o = f
		p = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = e
	goto k
ac:
	bU = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	c = bU
	goto ad
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
	e = t
	goto a
l:
	cz = m.G11
	t = cz
	goto n
z:
	cy = m.G12
	if 0 < a3 {
		t = cy
		goto n
	}
	goto l
o:
	if A == 0 {
		goto l
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
c:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	g = c
	h = d
	i = G
	goto d
b:
	cx = m.G11
	e = cx
	goto a
ae:
	b4 = m.G24
	if x != b4 {
		goto ai
	}
	if d == c {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G24
	if aO != b5 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	if z == 0 {
		goto l
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = d + aU
	ac = z
	ad = c + aU
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b7 - b8
	if uint32(ac) < 2 {
		A = ae
		goto o
	}
	aV = -4
	if ae == 0 {
		ab = ab + aV
		ac = ac + -1
		ad = ad + aV
		goto an
	}
	A = ae
	goto o
af:
	bY = m.G24
	if aM != bY {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G12
	if base.F64_gt(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto b
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G12
	if base.F64_gt(u, float64(0)) == 0 {
		goto b
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	b2 = m.G12
	if 1 < uint32(aN) {
		e = b2
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aq:
	if aN == 0 {
		goto b
	}
	b3 = m.G12
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = b3
	goto a
am:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cv - cw
	goto o
ai:
	cf = m.G25
	if x != cf {
		goto ar
	}
	if d == c {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G25
	if cg != ch {
		goto c
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto A
	}
	g = c
	h = d
	i = G
	goto d
aj:
	b9 = m.G23
	if aO != b9 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = m.G12
	if base.F64_lt(v, base.F64_convert_i32_s(ca*(1-af&3))) == 0 {
		goto b
	}
	e = cb
	goto a
ak:
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		goto l
	}
	b6 = m.G12
	if uint32(aa) < uint32(aQ) {
		t = b6
		goto n
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto al
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	cc = m.G12
	if base.F64_lt(v, float64(0)) == 0 {
		goto b
	}
	e = cc
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	if 1 < uint32(aW) {
		goto b
	}
	cd = m.G12
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		e = cd
		goto a
	}
	goto c
au:
	ce = m.G12
	if aW == 0 {
		e = ce
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
A:
	ct = m.G11
	cu = m.G12
	if 0 < aX {
		goto av
	}
	a0 = ct
aw:
	e = a0
	goto a
ar:
	cj = m.G39
	if x != cj {
		goto ax
	}
	if d == c {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G39
	if aY != ck {
		goto ay
	}
	cl = Fn404(m, d, c)
	a = m.M
	e = cl
	goto a
ax:
	co = m.G40
	if x != co {
		goto c
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G40
	if aZ != cp {
		goto az
	}
	cq = Fn406(m, d, c)
	a = m.M
	e = cq
	goto a
ay:
	cm = m.G40
	if aY != cm {
		goto c
	}
	cn = Fn405(m, d, c)
	a = m.M
	e = cn
	goto a
az:
	cr = m.G39
	if aZ != cr {
		goto c
	}
	cs = Fn407(m, d, c)
	a = m.M
	e = cs
	goto a
av:
	a0 = cu
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var r, s, bv, bw, bx, by, ar, as, l, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, n, W, aw, ax, ay, bE, az, bF, aA, bG, bH, o int32
	var X, bI, aB, bJ, aC, bK, bL, t, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, b5, aO, b6, y int32
	var Z, aP, aa, aQ, b7, aR, aS, aT, z, b8, aU, ab, ac, ad, b9, ca int32
	var ae, aV, cb, af, cc, cd, ce, aW, cf, cg, ch, ci, cj, ck, cl, aX int32
	var cm, cn, co, aY, cp, cq, cr, cs, ct, cu, aZ, cv, cw, cx, cy, cz int32
	var cA, a0, cB, cC, a1, A, cD, a2, a3, cE, cF, g, a4, e, a5, a6 int32
	var a7, a8, a9, h, i, j, ba, ag, bb, p, q, bc, bd, k, H, be int32
	var bf, B, I, cG, cH, cI, J, bg, bh, K, bi, bj, bk, C int32
	var cJ int64
	var cK, cL, u, v float64
	_, _ = br, cI
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto o
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 87794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+104387, b)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn225(m, bk+87777, 246, bk+2828)
	a = m.M
	C = 0
i:
	m.G0 = b + 80
	return C
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 87794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21106
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, I+104387, b+32)
	a = m.M
	goto g
E:
	B = r + 2
	goto e
F:
	B = r + 3
	goto e
j:
	as = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		n = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	n = w
q:
	W = 247
	aw = m.Env.PyObject_IsInstance(m, l, n)
	a = m.M
	if aw != -1 {
		goto H
	}
	h = n
	i = 0
	j = W
d:
	Fn206(m, h)
	a = m.M
	Fn206(m, i)
	a = m.M
	ba = m.G1
	Fn225(m, ba+87777, j, ba+2828)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		k = ag
		goto k
	}
	p = bb
	q = ag
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		k = q
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		k = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = k
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = k
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = k
	goto i
r:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv == 0 {
		B = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bw != 0 {
		goto L
	}
	B = r + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn351(m, l3, ai, b+56, R, b+72, l2, D, bs+87794, R)
	a = m.M
	if bt < R {
		goto g
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn351(m, l3, ai, b+56, O, b+72, l2, D, bn+87794, O)
	a = m.M
	if bo < O {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto r
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
L:
	bx = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if by == 0 {
		goto F
	}
	ar = r + 4
	if ar != 2 {
		r = ar
		s = s + 16
		goto K
	}
	goto j
s:
	a9 = 0
	h = a9
	i = a9
	j = 247
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn244(m, V)
	a = m.M
	if av == 0 {
		goto s
	}
	n = av
	goto q
H:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	o = bG
S:
	X = 0
	if o != 0 {
		goto T
	}
	h = X
	i = 0
	j = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 249
	if d != 0 {
		goto X
	}
	h = X
	i = 0
	j = G
	goto d
u:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		p = f
		q = F
		goto l
	}
	k = F
	goto k
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	o = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	t = bK
aa:
	if t != 0 {
		goto ab
	}
	h = o
	i = 0
	j = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	t = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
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
	if o == t {
		goto U
	}
	goto u
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		h = X
		i = d
		j = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G23
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G23
	if aM != bW {
		goto af
	}
	cK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G12
	if base.F64_ge(cL, cK) == 0 {
		goto c
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		p = f
		q = e
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		p = f
		q = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = f
	q = e
	goto l
ac:
	bU = m.Env.PyObject_GetAttr(m, l, aK)
	a = m.M
	c = bU
	goto ad
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
	e = g
	goto a
y:
	cF = m.G11
	g = cF
	goto f
z:
	cE = m.G12
	if -1 < a3 {
		g = cE
		goto f
	}
	goto y
n:
	cD = m.G12
	if A == 0 {
		g = cD
		goto f
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
b:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	h = c
	i = d
	j = G
	goto d
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cB - cC
	goto n
aj:
	ci = m.G25
	if x != ci {
		goto ak
	}
	cj = m.G12
	if d == c {
		e = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G25
	if ck != cl {
		goto b
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto A
	}
	h = c
	i = d
	j = G
	goto d
c:
	ch = m.G11
	e = ch
	goto a
ae:
	b4 = m.G24
	if x != b4 {
		goto aj
	}
	b5 = m.G12
	if d == c {
		e = b5
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G24
	if aO != b6 {
		goto al
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto am
	}
	z = int32(uint32(y) >> 3)
an:
	b8 = m.G12
	if z == 0 {
		g = b8
		goto f
	}
	if z == 1 {
		goto ai
	}
	aU = z<<2 + 8
	ab = z
	ac = d + aU
	ad = c + aU
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b9 - ca
	if uint32(ab) < 2 {
		A = ae
		goto n
	}
	aV = -4
	if ae == 0 {
		ab = ab + -1
		ac = ac + aV
		ad = ad + aV
		goto ao
	}
	A = ae
	goto n
af:
	bY = m.G24
	if aM != bY {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ap
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G12
	if base.F64_ge(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto c
	}
	e = b0
	goto a
ap:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto aq
	}
	b1 = m.G12
	if base.F64_ge(u, float64(0)) == 0 {
		goto c
	}
	e = b1
	goto a
aq:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ar
	}
	b2 = m.G12
	if 1 < uint32(aN) {
		e = b2
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto b
	}
	goto c
ar:
	if aN == 0 {
		goto c
	}
	b3 = m.G12
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = b3
	goto a
al:
	cb = m.G23
	if aO != cb {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = m.G12
	if base.F64_le(v, base.F64_convert_i32_s(cc*(1-af&3))) == 0 {
		goto c
	}
	e = cd
	goto a
am:
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		goto y
	}
	b7 = m.G12
	if uint32(aa) < uint32(aQ) {
		g = b7
		goto f
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto an
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	ce = m.G12
	if base.F64_le(v, float64(0)) == 0 {
		goto c
	}
	e = ce
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	if 1 < uint32(aW) {
		goto c
	}
	cf = m.G12
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		e = cf
		goto a
	}
	goto b
au:
	cg = m.G12
	if aW == 0 {
		e = cg
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
A:
	cz = m.G11
	cA = m.G12
	if -1 < aX {
		goto av
	}
	a0 = cz
aw:
	e = a0
	goto a
ak:
	cn = m.G39
	if x != cn {
		goto ax
	}
	co = m.G12
	if d == c {
		e = co
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G39
	if aY != cp {
		goto ay
	}
	cq = Fn409(m, d, c)
	a = m.M
	e = cq
	goto a
ax:
	ct = m.G40
	if x != ct {
		goto b
	}
	cu = m.G12
	if d == c {
		e = cu
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G40
	if aZ != cv {
		goto az
	}
	cw = Fn411(m, d, c)
	a = m.M
	e = cw
	goto a
ay:
	cr = m.G40
	if aY != cr {
		goto b
	}
	cs = Fn410(m, d, c)
	a = m.M
	e = cs
	goto a
az:
	cx = m.G39
	if aZ != cx {
		goto b
	}
	cy = Fn412(m, d, c)
	a = m.M
	e = cy
	goto a
av:
	a0 = cA
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, am, bI, y, an, P, ao, Q, ap, R, bJ, bK, S, aq, T int32
	var ar, z, bL, bM, bN, U, bO, bP, as, V, W, at, bQ, au, av, X int32
	var l, n, bR, bS, bT, bU, aw, bV, A, ax, o, bW, Y, i, bX, ay int32
	var Z, az, aa, aA, bY, B, c, d, aB, aC, bZ, ab, b0, r, aD, aE int32
	var b1, b2, b3, aF, f, b4, b5, s, t, aG, aH, ac, ad, aI, aJ, g int32
	var j, C, D, aK, b6, aL, aM, aN, aO, u, v, b7, b8, aP, p, aQ int32
	var aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0, a1, F, a2, a3, G int32
	var a4, a5, a6, b9, k, h, ca, a7, cb, cc, cd, ce, cf, ae, a8, af int32
	var a9, cg, ba, ag, bb, ch, ci, ah, ai, q, bc, aj, bd, be, ak, bf int32
	var bg, al, bh, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, I, br, bs int32
	var bt, bu, bv, bw, bx, e, J, by, bz, K, bA, bB, w, L, cj, ck int32
	var cl, N, bC, bD, O, bE, bF, bG, x int32
	var cm int64
	_, _ = bN, cl
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	if l3 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto x
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto y
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 72256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+104387, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bG = m.G1
	Fn702(m, bG+72228, 203, bG+1578)
	a = m.M
	x = 0
f:
	m.G0 = b + 96
	return x
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 72256
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21106
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+104387, b+32)
	a = m.M
	goto d
K:
	w = l + 2
	goto c
L:
	w = l + 3
	goto c
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Y = bW
M:
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	if i == 0 {
		goto N
	}
	bX = m.G5
	if i != bX {
		goto O
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ay != 0 {
		Y = ay
		goto M
	}
	Z = 0
	B = Z
	c = Z
	d = Z
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
Q:
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ab, b0)
	a = m.M
	if r == 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	f = r
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G22
	if b4 == b5 {
		goto S
	}
	g = 0
	j = f
	C = b + 76
	D = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aK = 0
	b6 = Fn701(m, j, C, D, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if g == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	aP = 0
	p = m.Env.PyObject_VectorcallMethod(m, b8, b+72, int32(-2147483645), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if v == aP {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if p == aU {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	if E == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		x = e
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		x = e
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		x = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = e
	goto f
C:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 64 + l2<<2
	at = as
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ == 0 {
		w = V
		goto c
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto V
	}
	X = au
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 64 + X<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR == 0 {
		w = l
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bS != 0 {
		goto X
	}
	w = l + 1
	goto c
H:
	U = 0
	bO = m.G1
	bP = Fn785(m, l3, an, b+72, U, b+64, l2, y, bO+72256, U)
	a = m.M
	if bP < U {
		goto d
	}
	goto C
x:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = 0
	bJ = m.G1
	bK = Fn785(m, l3, an, b+72, R, b+64, l2, y, bJ+72256, R)
	a = m.M
	if bK < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto y
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bU == 0 {
		goto L
	}
	aw = l + 4
	if aw != 2 {
		l = aw
		n = n + 16
		goto W
	}
	goto g
O:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ad:
	bY = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	B = i
	c = aa
	d = bY
	goto P
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	b9 = m.G13
	if a6 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b9)))
	if k == h {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	if a7&67108864 == 0 {
		goto ae
	}
	cb = Fn836(m, k, h)
	a = m.M
	ah = cb
D:
	if ah == 0 {
		goto h
	}
r:
	ai = m.G1
	Fn702(m, ai+72228, 205, ai+1578)
	a = m.M
	Fn810(m, o, b+92, b+84, b+88)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bc + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	if H == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		e = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		e = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	goto a
R:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aE, b2)
	a = m.M
	if b3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn709(m, ab)
	a = m.M
	if aF == 0 {
		goto b
	}
	f = aF
	goto z
S:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
ai:
	ac = 2
	ad = b + 72
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	j = s
	C = ad
	D = ac
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	if I == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bx = m.G1
	Fn702(m, bx+72228, 205, bx+1578)
	a = m.M
	e = 0
	goto a
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto i
	}
	if -1 < a7 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if ce&1073741824 == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cf&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if ae == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if a8 < 1 {
		goto h
	}
	af = ae + 16
	a9 = a8
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg == h {
		goto r
	}
	ba = a9 + -1
	if ba == 0 {
		goto h
	}
	af = af + 4
	a9 = ba
	goto ak
i:
	ci = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	ah = ci
	goto D
aj:
	ag = k
al:
	if ag == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bb != h {
		ag = bb
		goto al
	}
	goto r
am:
	ch = m.G19
	ah = base.B2i32(h == ch)
	goto D
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, am, bI, y, an, P, ao, Q, ap, R, bJ, bK, S, aq, T int32
	var ar, z, bL, bM, bN, U, bO, bP, as, V, W, at, bQ, au, av, X int32
	var l, n, bR, bS, bT, bU, aw, bV, A, ax, o, bW, Y, i, bX, ay int32
	var Z, az, aa, aA, bY, B, c, d, aB, aC, bZ, ab, b0, r, aD, aE int32
	var b1, b2, b3, aF, f, b4, b5, s, t, aG, aH, ac, ad, aI, aJ, g int32
	var j, C, D, aK, b6, aL, aM, aN, aO, u, v, b7, b8, aP, p, aQ int32
	var aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0, a1, F, a2, a3, G int32
	var a4, a5, a6, b9, k, h, ca, a7, cb, cc, cd, ce, cf, ae, a8, af int32
	var a9, cg, ba, ag, bb, ch, ci, ah, ai, q, bc, aj, bd, be, ak, bf int32
	var bg, al, bh, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, I, br, bs int32
	var bt, bu, bv, bw, bx, e, J, by, bz, K, bA, bB, w, L, cj, ck int32
	var cl, N, bC, bD, O, bE, bF, bG, x int32
	var cm int64
	_, _ = bN, cl
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	if l3 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto x
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto y
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 72186
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+104387, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bG = m.G1
	Fn702(m, bG+72158, 209, bG+1578)
	a = m.M
	x = 0
f:
	m.G0 = b + 96
	return x
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 72186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21106
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+104387, b+32)
	a = m.M
	goto d
K:
	w = l + 2
	goto c
L:
	w = l + 3
	goto c
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Y = bW
M:
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	if i == 0 {
		goto N
	}
	bX = m.G5
	if i != bX {
		goto O
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ay != 0 {
		Y = ay
		goto M
	}
	Z = 0
	B = Z
	c = Z
	d = Z
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
Q:
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ab, b0)
	a = m.M
	if r == 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	f = r
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G22
	if b4 == b5 {
		goto S
	}
	g = 0
	j = f
	C = b + 76
	D = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aK = 0
	b6 = Fn701(m, j, C, D, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if g == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	aP = 0
	p = m.Env.PyObject_VectorcallMethod(m, b8, b+72, int32(-2147483645), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if v == aP {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if p == aU {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	if E == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		x = e
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		x = e
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		x = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = e
	goto f
C:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 64 + l2<<2
	at = as
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ == 0 {
		w = V
		goto c
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto V
	}
	X = au
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 64 + X<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR == 0 {
		w = l
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bS != 0 {
		goto X
	}
	w = l + 1
	goto c
H:
	U = 0
	bO = m.G1
	bP = Fn785(m, l3, an, b+72, U, b+64, l2, y, bO+72186, U)
	a = m.M
	if bP < U {
		goto d
	}
	goto C
x:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = 0
	bJ = m.G1
	bK = Fn785(m, l3, an, b+72, R, b+64, l2, y, bJ+72186, R)
	a = m.M
	if bK < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto y
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bU == 0 {
		goto L
	}
	aw = l + 4
	if aw != 2 {
		l = aw
		n = n + 16
		goto W
	}
	goto g
O:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ad:
	bY = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	B = i
	c = aa
	d = bY
	goto P
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	b9 = m.G13
	if a6 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b9)))
	if k == h {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	if a7&67108864 == 0 {
		goto ae
	}
	cb = Fn836(m, k, h)
	a = m.M
	ah = cb
D:
	if ah == 0 {
		goto h
	}
r:
	ai = m.G1
	Fn702(m, ai+72158, 211, ai+1578)
	a = m.M
	Fn810(m, o, b+92, b+84, b+88)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bc + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	if H == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		e = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		e = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	goto a
R:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aE, b2)
	a = m.M
	if b3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn709(m, ab)
	a = m.M
	if aF == 0 {
		goto b
	}
	f = aF
	goto z
S:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
ai:
	ac = 2
	ad = b + 72
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	j = s
	C = ad
	D = ac
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	if I == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bx = m.G1
	Fn702(m, bx+72158, 211, bx+1578)
	a = m.M
	e = 0
	goto a
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto i
	}
	if -1 < a7 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if ce&1073741824 == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cf&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if ae == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if a8 < 1 {
		goto h
	}
	af = ae + 16
	a9 = a8
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg == h {
		goto r
	}
	ba = a9 + -1
	if ba == 0 {
		goto h
	}
	af = af + 4
	a9 = ba
	goto ak
i:
	ci = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	ah = ci
	goto D
aj:
	ag = k
al:
	if ag == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bb != h {
		ag = bb
		goto al
	}
	goto r
am:
	ch = m.G19
	ah = base.B2i32(h == ch)
	goto D
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bB, b, bC, P, Q, an, bD, bE, r, E, bF, bG, bH, F, ao int32
	var d, bI, ap, bJ, aq, bK, G, bL, bM, bN, ar, as, bO, h, bP, bQ int32
	var bR, bS, at, au, av, aw, ax, bT, ay, bU, az, bV, bW, i, aA, aB int32
	var R, bX, bY, c, aC, S, aD, aE, aF, bZ, b0, b1, b2, aG, aH, T int32
	var b3, b4, aI, aJ, aK, aL, b5, aM, b6, aN, b7, b8, b9, ca, aO, aP int32
	var aQ, cb, cc, aR, aS, aT, e, cd, aU, ce, cf, cg, ch, U, ci, f int32
	var cj, ck, aV, cl, V, aW, cm, W, aX, X, l, cn, co, cp, cq, cr int32
	var H, aY, aZ, cs, I, Y, a0, a1, a2, a3, a4, x, a5, a6, Z, aa int32
	var ab, ct, cu, ac, a7, cv, cw, y, cx, cy, ad, g, a8, a9, ba, bb int32
	var ae, cz, cA, n, cB, cC, af, ag, bc, bd, be, bf, ah, z, bg, bh int32
	var cD, cE, A, bi, bj, ai, bk, bl, bm, bn, bo, o, s, p, q, bp int32
	var bq, br, bs, bt, bu, bv, u, v, j, k, bw, J, aj, cF, ak, al int32
	var K, bx, L, N, w, t, O, by, bz, bA, B, C int32
	var cG int64
	var D float64
	_, _ = bH, bN
	am = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bC = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == am {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 50428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 104795
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+104387, b)
	a = m.M
c:
	bA = m.G1
	Fn886(m, bA+50411, 297, bA+2447)
	a = m.M
	B = 0
	C = b
f:
	m.G0 = C + 64
	return B
n:
	if h != 0 {
		goto F
	}
	j = 0
	k = 298
b:
	bw = m.G1
	Fn886(m, bw+50411, k, bw+2447)
	a = m.M
	J = j
	aj = 0
G:
	if J == 0 {
		L = b
		N = aj
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = J
	al = cF
	K = aj
H:
	if 1073741823 < al {
		L = b
		N = K
		goto h
	}
	bx = al + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx
	if bx != 0 {
		L = b
		N = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = b
	N = K
h:
	w = N
	t = L
o:
	O = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if O == 0 {
		B = w
		C = t
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		B = w
		C = t
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		B = w
		C = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = w
	C = t
	goto f
I:
	bO = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	h = bO
	goto n
J:
	if r == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
i:
	bI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[14])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aq == 0 {
		goto I
	}
	bK = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	h = bK
	goto n
l:
	if l2 != 1 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto i
m:
	bD = m.G1
	bE = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, P, bD+50428)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < 0 {
		goto J
	}
	if l2 != 0 {
		d = r
		goto i
	}
	if r != 0 {
		d = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 50428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 104795
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+104387, b+32)
	a = m.M
	goto c
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto m
F:
	bP = m.G12
	if h == bP {
		goto p
	}
	bQ = m.G11
	if h == bQ {
		goto p
	}
	bR = m.G5
	if h != bR {
		goto M
	}
p:
	bS = m.G12
	av = base.B2i32(h == bS)
N:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if av == 0 {
		goto O
	}
	bT = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[14])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if az == 0 {
		goto P
	}
	bV = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	i = bV
Q:
	aA = 299
	if i != 0 {
		goto R
	}
	j = 0
	k = aA
	goto b
d:
	j = u
	k = v
	goto b
r:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	u = bt
	v = bu
	goto d
e:
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if q == 0 {
		u = o
		v = p
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		u = o
		v = p
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		j = o
		k = p
		goto b
	}
	bt = o
	bu = p
	bv = q
	goto r
M:
	at = 0
	au = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if at <= au {
		av = au
		goto N
	}
	o = at
	s = h
	p = 298
	q = 0
	goto e
t:
	if aL != 0 {
		goto S
	}
	b5 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[14])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aN == 0 {
		goto T
	}
	b7 = m.G5
	b8 = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, b7)
	a = m.M
	aO = b8
U:
	if 0 <= aO {
		goto V
	}
	j = c
	k = 301
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
W:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aI = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), T)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if aI != 0 {
		w = aI
		t = b
		goto o
	}
	j = T
	k = 308
	goto b
P:
	bW = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	i = bW
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
X:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bY, b+56, int32(-2147483647), R)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto j
	}
	S = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		aE = S
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD
Y:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		j = R
		k = aA
		goto b
	}
	bZ = m.G12
	if c == bZ {
		goto v
	}
	b0 = m.G11
	if c == b0 {
		goto v
	}
	b1 = m.G5
	if c != b1 {
		goto Z
	}
v:
	b2 = m.G12
	aL = base.B2i32(c == b2)
	goto t
Z:
	aG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aG {
		aL = aG
		goto t
	}
	j = c
	k = 300
	goto b
S:
	e = Fn896(m, c, -1, 1)
	a = m.M
	if e != 0 {
		goto aa
	}
	j = c
	k = 303
	goto b
T:
	b9 = m.G5
	ca = m.Env.PyObject_SetAttr(m, d, aM, b9)
	a = m.M
	aO = ca
	goto U
V:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ab:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aR = m.Env.PyObject_VectorcallMethod(m, cc, b+56, int32(-2147483647), aQ)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if aR != 0 {
		J = c
		aj = aR
		goto G
	}
	j = c
	k = 302
	goto b
aa:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[17])))
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if ce == 0 {
		cf = m.G1
		cg = m.G16
		ch = *(*int32)(unsafe.Add(a, uint32(cg)))
		m.Env.PyErr_SetString(m, ch, cf+53006)
		a = m.M
		o = c
		s = e
		p = 303
		q = 0
		goto e
	}
	U = 303
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	f = m.Env.PyLong_FromLong(m, ci)
	a = m.M
	if f == 0 {
		o = c
		s = e
		p = U
		q = 0
		goto e
	}
	cj = m.G5
	if f != cj {
		goto ac
	}
	ck = m.G5
	if e != ck {
		goto x
	}
	g = 0
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		goto ad
	}
	ae = 304
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[18])))
	n = Fn883(m, cA)
	a = m.M
	if n == 0 {
		u = c
		v = ae
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cC = m.G22
	if cB == cC {
		goto ae
	}
	ah = 0
	z = n
	bg = b + 60
	bh = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	A = Fn895(m, z, bg, bh)
	a = m.M
	Fn871(m, ah)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if A == 0 {
		u = c
		v = ae
		goto d
	}
	ai = 0
	Fn934(m, A, ai, ai, ai)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		u = c
		v = ae
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	bm = 304
	if bl != 0 {
		j = c
		k = bm
		goto b
	}
	bt = c
	bu = bm
	bv = A
	goto r
k:
	g = base.B2i32(ad != 0)
	goto a
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = cx - cy
	goto k
g:
	if y < 0 {
		o = c
		s = e
		p = U
		q = f
		goto e
	}
	g = y
	goto a
x:
	cv = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	cw = Fn988(m, cv)
	a = m.M
	y = cw
	goto g
ac:
	if e == f {
		g = 0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G23
	if aV != cl {
		goto ah
	}
	D = *(*float64)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(V) {
		goto ai
	}
	aW = 1
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(D, base.F64_convert_i32_s(cm*(aW-V&3))) != 0 {
		g = aW
		goto a
	}
	g = 0
	goto a
ah:
	cs = m.G24
	if aV != cs {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I != Y {
		goto aj
	}
	x = int32(uint32(I) >> 3)
ak:
	a5 = 0
	if x == a5 {
		g = a5
		goto a
	}
	if x == 1 {
		goto ag
	}
	a6 = x<<2 + 8
	Z = x
	aa = e + a6
	ab = f + a6
al:
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ct - cu
	if uint32(Z) < 2 {
		ad = ac
		goto k
	}
	a7 = -4
	if ac == 0 {
		Z = Z + -1
		aa = aa + a7
		ab = ab + a7
		goto al
	}
	ad = ac
	goto k
ai:
	W = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(D)<<1) {
		g = W
		goto a
	}
	aX = V & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto am
	}
	X = 1
	if uint32(X) < uint32(aX) {
		g = X
		goto a
	}
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		g = X
		goto a
	}
an:
	l = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if l == 0 {
		o = c
		s = e
		p = U
		q = f
		goto e
	}
	cn = m.G12
	if l == cn {
		goto B
	}
	co = m.G11
	if l == co {
		goto B
	}
	cp = m.G5
	if l != cp {
		goto ao
	}
B:
	cq = m.G12
	H = base.B2i32(l == cq)
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		y = H
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		y = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = H
	goto g
am:
	if aX == 0 {
		g = W
		goto a
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) != 0 {
		g = W
		goto a
	}
	goto an
ao:
	cr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	H = cr
	goto ap
aj:
	a0 = 3
	a1 = I & a0
	if a1 != Y&a0 {
		g = 1
		goto a
	}
	a2 = 1
	a3 = 3
	a4 = int32(uint32(I) >> (uint(a3) % 32))
	if base.B2i32(a4-int32(uint32(Y)>>(uint(a3)%32)) != 0)&base.B2i32(a1 != a2) != 0 {
		g = a2
		goto a
	}
	x = a4
	goto ak
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		w = c
		t = b
		goto o
	}
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	ak = c
	al = bo
	K = c
	goto H
ae:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bc + 1
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
ar:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	ah = ag
	z = af
	bg = b + 56
	bh = 2
	goto af
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bk, d, bl, Q, R, Y, S, bm, bn, u, J, bo, bp, bq, K int32
	var Z, b, c, aa, L, br, bs, bt, ab, ac, T, bu, bv, bw, ad, bx int32
	var U, by, E, ae, af, bz, bA, bB, ag, h, bC, ah, bD, ai, bE, bF int32
	var p, aj, ak, al, bG, bH, i, bI, bJ, bK, bL, bM, V, am, an, ao int32
	var ap, bN, aq, bO, ar, bP, bQ, A, as, at, bR, bS, au, bT, av, bU int32
	var bV, v, bW, bX, bY, aw, ax, bZ, ay, b0, az, b1, b2, B, aA, aB int32
	var b3, b4, aC, b5, aD, b6, b7, w, b8, b9, ca, aE, aF, cb, aG, cc int32
	var aH, cd, ce, C, aI, aJ, cf, cg, aK, ch, aL, ci, cj, x, ck, cl int32
	var cm, aM, aN, cn, aO, co, aP, cp, cq, D, aQ, aR, cr, cs, ct, cu int32
	var cv, aS, cw, W, cx, F, aT, aU, cy, cz, cA, aV, j, cB, aW, cC int32
	var aX, cD, cE, e, aY, aZ, G, f, cF, a0, cG, a1, cH, cI, a2, cJ int32
	var cK, cL, cM, a3, N, a4, a5, a6, a7, k, q, r, s, a8, a9, l int32
	var n, o, ba, bb, H, O, bc, bd, g, be, y, z, bf, bg, t, P int32
	var bh, bi, bj, I int32
	var cN int64
	_, _ = bq, bt
	X = 0
	bk = m.G0
	d = bk - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = X
	bl = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cN
	if l3 == X {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 55771
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L + 104795
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, L+104387, d)
	a = m.M
b:
	bj = m.G1
	Fn1653(m, bj+55739, 208, bj+1412)
	a = m.M
	I = 0
h:
	m.G0 = d + 80
	return I
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if P == 0 {
		I = t
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		I = t
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		I = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = t
	goto h
G:
	T = 0
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[21])))
	bw = m.Env.PyDict_SetItem(m, c, bv, b)
	a = m.M
	if T <= bw {
		goto H
	}
	k = c
	q = T
	r = 0
	s = 209
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if q == 0 {
		H = r
		O = s
		goto k
	}
	l = q
	n = r
	o = s
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		H = n
		O = o
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		H = n
		O = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	H = n
	O = o
k:
	bc = m.G1
	Fn1653(m, bc+55739, O, bc+1412)
	a = m.M
	bd = 0
	if H != 0 {
		y = bd
		z = H
		goto f
	}
	t = bd
	goto e
I:
	if u == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
l:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto G
	}
	aa = m.G1
	Fn1653(m, aa+55739, 209, aa+1412)
	a = m.M
	t = 0
	goto e
n:
	if l2 != 1 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	b = K
	goto l
o:
	S = 0
	bm = m.G1
	bn = Fn1730(m, l3, l1+l2<<2, d+64, S, d+76, l2, Q, bm+55771, S)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bn < S {
		goto I
	}
	if l2 != 0 {
		b = u
		goto l
	}
	if u != 0 {
		b = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J + 55771
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J + 104795
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, J+104387, d+32)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	goto o
f:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		t = y
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		t = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = y
	goto e
a:
	be = m.G1
	Fn1653(m, be+55739, g, be+1412)
	a = m.M
	y = 0
	z = c
	goto f
m:
	g = 212
	goto a
H:
	ad = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	U = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23])))
	by = *(*int32)(unsafe.Add(a, uint32(U)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bx, U, by)
	a = m.M
	if E == 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		h = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	h = E
q:
	bC = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[24])))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ai == 0 {
		goto M
	}
	bE = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, h, ah)
	a = m.M
	p = bE
N:
	if p != 0 {
		goto O
	}
	k = h
	q = T
	r = c
	s = 212
	goto c
L:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto P
	}
	bz = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, af, bA)
	a = m.M
	if bB == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ag = Fn1655(m, U)
	a = m.M
	if ag == 0 {
		goto m
	}
	h = ag
	goto q
M:
	bF = m.Env.PyObject_GetAttr(m, h, ah)
	a = m.M
	p = bF
	goto N
O:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	al = 212
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[25])))
	i = m.Env.PyObject_RichCompare(m, p, bH, int32(5))
	a = m.M
	if i == 0 {
		l = p
		n = c
		o = al
		goto d
	}
	bI = m.G12
	if i == bI {
		goto s
	}
	bJ = m.G11
	if i == bJ {
		goto s
	}
	bK = m.G5
	if i != bK {
		goto Q
	}
s:
	bL = m.G12
	V = base.B2i32(i == bL)
R:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if 0 <= V {
		goto S
	}
	l = p
	n = c
	o = al
	goto d
Q:
	bM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	V = bM
	goto R
S:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if V == 0 {
		goto g
	}
	bN = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[26])))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ar == 0 {
		goto T
	}
	bP = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	A = bP
U:
	if A == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bR = m.G5
	if A == bR {
		goto g
	}
	bS = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[26])))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if av == 0 {
		goto V
	}
	bU = m.T0[av].(func(*base.Module, int32, int32) int32)(m, b, au)
	a = m.M
	v = bU
W:
	if v != 0 {
		goto X
	}
	g = 213
	goto a
g:
	bZ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[27])))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if az == 0 {
		goto Y
	}
	b1 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, b, ay)
	a = m.M
	B = b1
Z:
	if B != 0 {
		goto aa
	}
	g = 216
	goto a
T:
	bQ = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	A = bQ
	goto U
V:
	bV = m.Env.PyObject_GetAttr(m, b, au)
	a = m.M
	v = bV
	goto W
X:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[28])))
	bY = m.Env.PyDict_SetItem(m, c, bX, v)
	a = m.M
	if !(0 <= bY) {
		l = v
		n = c
		o = 213
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto g
Y:
	b2 = m.Env.PyObject_GetAttr(m, b, ay)
	a = m.M
	B = b2
	goto Z
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	b3 = m.G5
	if B == b3 {
		goto i
	}
	b4 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[27])))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aD == 0 {
		goto ab
	}
	b6 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	w = b6
ac:
	if w != 0 {
		goto ad
	}
	g = 217
	goto a
i:
	cb = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[29])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aH == 0 {
		goto ae
	}
	cd = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	C = cd
af:
	if C != 0 {
		goto ag
	}
	g = 220
	goto a
ab:
	b7 = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	w = b7
	goto ac
ad:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[27])))
	ca = m.Env.PyDict_SetItem(m, c, b9, w)
	a = m.M
	if !(0 <= ca) {
		l = w
		n = c
		o = 217
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto i
ae:
	ce = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	C = ce
	goto af
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cf = m.G12
	if C == cf {
		goto j
	}
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[29])))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto ah
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	x = ci
ai:
	if x != 0 {
		goto aj
	}
	g = 221
	goto a
j:
	cn = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30])))
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aP == 0 {
		goto ak
	}
	cp = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	D = cp
al:
	if D != 0 {
		goto am
	}
	g = 225
	goto a
ah:
	cj = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	x = cj
	goto ai
aj:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[29])))
	cm = m.Env.PyDict_SetItem(m, c, cl, x)
	a = m.M
	if !(0 <= cm) {
		l = x
		n = c
		o = 221
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto j
ak:
	cq = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	D = cq
	goto al
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	cr = m.G11
	if D != cr {
		goto an
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[30])))
	cu = m.G11
	cv = m.Env.PyDict_SetItem(m, c, ct, cu)
	a = m.M
	if !(0 <= cv) {
		g = 226
		goto a
	}
an:
	aS = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[22])))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[31])))
	cx = *(*int32)(unsafe.Add(a, uint32(W)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cw, W, cx)
	a = m.M
	if F == 0 {
		goto ao
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		j = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
	j = F
z:
	cB = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[32])))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aX == 0 {
		goto ap
	}
	cD = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	e = cD
aq:
	if e != 0 {
		goto ar
	}
	l = j
	n = c
	o = 228
	goto d
ao:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto A
	}
	cy = m.G17
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aU, cz)
	a = m.M
	if cA != 0 {
		goto as
	}
	g = 228
	goto a
A:
	aV = Fn1655(m, W)
	a = m.M
	if aV != 0 {
		j = aV
		goto z
	}
	g = 228
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ap:
	cE = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	e = cE
	goto aq
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	G = 228
	f = m.Env.PyDict_Copy(m, c)
	a = m.M
	if f == 0 {
		k = e
		q = 0
		r = c
		s = G
		goto c
	}
	cF = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[33])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if a1 == 0 {
		goto at
	}
	cH = m.G1
	cI = m.Env.Py_EnterRecursiveCall(m, cH+8445)
	a = m.M
	if cI != 0 {
		k = e
		q = f
		r = c
		s = G
		goto c
	}
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, e, a0, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		N = a2
		goto C
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		k = e
		q = f
		r = c
		s = G
		goto c
	}
	cK = m.G1
	cL = m.G18
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+40250)
	a = m.M
	k = e
	q = f
	r = c
	s = G
	goto c
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		y = N
		z = c
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		y = N
		z = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = N
	z = c
	goto f
at:
	a3 = m.Env.PyObject_Call(m, e, a0, f)
	a = m.M
	if a3 == 0 {
		k = e
		q = f
		r = c
		s = G
		goto c
	}
	N = a3
	goto C
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, aq, bR, J, ar, aa, as, ab, at, bS, bT, ac, au, ad, av int32
	var K, bU, bV, bW, bX, bY, aw, ae, af, ax, bZ, ay, az, ag, t, u int32
	var b0, b1, b2, b3, aA, aB, l, L, b4, ah, b5, A, aC, aD, b6, b7 int32
	var b8, aE, i, b9, ca, ai, aj, aF, aG, aH, aI, v, aJ, B, aK, C int32
	var aL, aM, aN, aO, aP, ak, cb, cc, e, aQ, aR, aS, cd, ce, aT, aU int32
	var aV, aW, aX, N, cf, aY, cg, al, O, P, Q, aZ, R, c, D, f int32
	var n, ch, ci, a0, cj, am, a1, an, a2, ao, a3, ap, a4, a5, ck, cl int32
	var cm, a6, a7, cn, a8, co, a9, cp, cq, g, ba, bb, bc, bd, cr, cs int32
	var ct, cu, w, be, bf, d, bg, bh, bi, cv, bj, cw, bk, cx, cy, o int32
	var bl, bm, bn, cz, bo, cA, bp, cB, cC, h, bq, br, bs, bt, cD, cE int32
	var cF, cG, x, bu, bv, bw, bx, by, bz, S, E, T, U, bA, bB, p int32
	var q, r, bC, bD, j, k, bE, F, G, y, z, bF, bG, s, V, bH int32
	var bI, W, bJ, bK, H, X, cH, cI, cJ, Y, bL, bM, Z, bN, bO, bP int32
	var I int32
	var cK int64
	_, _ = bW, cJ
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	cK = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto r
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 11323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21106
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, K+104387, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bP = m.G1
	Fn1782(m, bP+11292, 392, bP+798)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 11323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 21106
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, X+104387, b+32)
	a = m.M
	goto c
O:
	H = t + 2
	goto b
P:
	H = t + 3
	goto b
f:
	aB = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[36])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[37])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b4, ah, b5)
	a = m.M
	if A == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		i = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	i = A
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ca = m.G22
	if b9 == ca {
		goto R
	}
	v = 0
	aJ = -2147483647
	B = i
	aK = b + 60
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	C = Fn1776(m, B, aK, aJ)
	a = m.M
	if v == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aP = 407
	ak = 0
	if C == ak {
		j = ak
		k = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	e = Fn1776(m, cc, b+60, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if e == 0 {
		j = ak
		k = aP
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G37
	if aS == cd {
		goto T
	}
	ce = m.G32
	if aS != ce {
		goto U
	}
T:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT <= 1073741823 {
		goto V
	}
	R = 0
	c = e
	D = 0
k:
	f = 0
	n = R
W:
	if D != 0 {
		goto X
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G37
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != ci {
		goto Y
	}
	if a0 <= n {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(cj+n<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a1 < 1073741824 {
		ao = am
		a3 = a1
		goto w
	}
	ap = am
x:
	d = ap
	bg = n + 1
Z:
	if f == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	cv = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[39])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bk == 0 {
		goto aa
	}
	cx = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	o = cx
ab:
	if o != 0 {
		goto ac
	}
	p = d
	q = c
	r = 408
h:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		j = p
		k = r
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		j = p
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = p
	k = r
a:
	bE = m.G1
	Fn1782(m, bE+11292, k, bE+798)
	a = m.M
	F = j
	G = 0
m:
	if F == 0 {
		s = G
		goto n
	}
	y = F
	z = G
o:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		s = z
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		s = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		I = s
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		I = s
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bK
	if bK != 0 {
		I = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	I = s
	goto e
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		ag = l2
		goto ad
	}
	ae = l2
	af = b + 72 + l2<<2
	ax = aw
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ == 0 {
		H = ae
		goto b
	}
	ay = ae + 1
	az = ax + -1
	if az != 0 {
		ae = ay
		af = af + 4
		ax = az
		goto ae
	}
	ag = ay
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ag
	u = b + 72 + ag<<2
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b0 == 0 {
		H = t
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b1 != 0 {
		goto ag
	}
	H = t + 1
	goto b
L:
	bX = m.G1
	bY = Fn1884(m, l3, ar, b+56, b+72, l2, J, bX+11323)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto y
r:
	if l2 != 2 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto f
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	bS = m.G1
	bT = Fn1884(m, l3, ar, b+56, b+72, l2, J, bS+11323)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto s
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if b2 == 0 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b3 == 0 {
		goto P
	}
	aA = t + 4
	if aA != 2 {
		t = aA
		u = u + 16
		goto af
	}
	goto f
z:
	j = 0
	k = 407
	goto a
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto al
	}
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aD, b7)
	a = m.M
	if b8 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aE = Fn1785(m, ah)
	a = m.M
	if aE == 0 {
		goto z
	}
	i = aE
	goto t
R:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	v = aj
	aJ = 2
	B = ai
	aK = b + 56
	goto S
q:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if T == 0 {
		j = S
		k = U
		goto a
	}
	p = S
	q = T
	r = U
	goto h
C:
	if 1073741823 < al {
		R = O
		c = P
		D = Q
		goto k
	}
	aZ = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		R = O
		c = P
		D = Q
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	c = P
	D = Q
	goto k
U:
	aW = 0
	aX = 407
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ao
	}
	S = aW
	E = e
	T = 0
	U = aX
	goto q
V:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 0
	al = aU
	O = aV
	P = e
	Q = aV
	goto C
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cf)+112))
	if aY == 0 {
		S = aW
		E = e
		T = N
		U = aX
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	al = cg
	O = -1
	P = N
	Q = aY
	goto C
D:
	S = d
	E = by
	T = c
	U = bz
	goto q
ap:
	cz = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[39])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bp == 0 {
		goto aq
	}
	cB = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	h = cB
ar:
	if h != 0 {
		goto as
	}
	p = d
	q = c
	r = 409
	goto h
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	cn = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[39])))
	co = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a9 == 0 {
		goto at
	}
	cp = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, L, a8)
	a = m.M
	g = cp
au:
	if g != 0 {
		goto av
	}
	j = f
	k = 410
	goto a
X:
	a4 = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a4 != 0 {
		d = a4
		bg = n
		goto Z
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto g
	}
	ck = m.G27
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = Fn1806(m, a5, cl)
	a = m.M
	if cm != 0 {
		goto aw
	}
	p = f
	q = c
	r = 407
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
	ap = ao
	goto x
Y:
	if a0 <= n {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a2 {
		ap = an
		goto x
	}
	ao = an
	a3 = a2
	goto w
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
at:
	cq = m.Env.PyObject_GetAttr(m, L, a8)
	a = m.M
	g = cq
	goto au
av:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bc == 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto F
	}
	cr = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, g, l)
	a = m.M
	w = cr
G:
	if w != 0 {
		goto ax
	}
	p = f
	q = g
	r = 410
	goto h
F:
	if bb == 0 {
		goto ay
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if cs != 0 {
		ct = Fn1786(m, g, l)
		a = m.M
		w = ct
		goto G
	}
ay:
	cu = Fn1787(m, g, l)
	a = m.M
	w = cu
	goto G
ax:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		F = f
		G = w
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		F = f
		G = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = f
	G = w
	goto m
aa:
	cy = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	o = cy
	goto ab
ac:
	bl = m.Env.PySequence_Contains(m, o, l)
	a = m.M
	if !(0 <= bl) {
		by = o
		bz = 408
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bl != 1 {
		f = d
		n = bg
		goto W
	}
	goto ap
aq:
	cC = m.Env.PyObject_GetAttr(m, d, bo)
	a = m.M
	h = cC
	goto ar
as:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto I
	}
	cD = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	x = cD
J:
	if x != 0 {
		goto az
	}
	by = h
	bz = 409
	goto D
I:
	if br == 0 {
		goto aA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cE != 0 {
		cF = Fn1786(m, h, l)
		a = m.M
		x = cF
		goto J
	}
aA:
	cG = Fn1787(m, h, l)
	a = m.M
	x = cG
	goto J
az:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bw <= 1073741823) {
		y = d
		z = x
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		y = d
		z = x
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = d
	z = x
	goto o
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bx, b, ai, A, aj, P, ak, Q, al, R, am, by, bz, S, an int32
	var T, ao, U, ap, B, bA, bB, bC, bD, bE, aq, ar, V, W, bF, X int32
	var Y, n, o, bG, bH, bI, bJ, as, bK, at, bL, c, k, bM, au, bN int32
	var bO, p, av, aw, bP, ax, bQ, bR, u, v, ay, az, Z, aa, aA, aB int32
	var j, C, l, D, d, aC, aD, aE, aF, bS, bT, ab, bU, aG, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, E, f, b6, aH, b7, aI, b8 int32
	var b9, e, aJ, ac, ca, aK, aL, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, F, cm, G, ad, aM, g, aN, cn, co, aO, cp, cq, aP, aQ int32
	var aR, aS, aT, w, aU, aV, aW, aX, cr, cs, x, aY, aZ, ae, a0, a1 int32
	var a2, ct, a3, cu, a4, cv, cw, a5, af, a6, a7, a8, q, r, a9, ba int32
	var bb, bc, ag, bd, be, bf, bg, h, i, bh, s, t, bi, bj, H, bk int32
	var bl, I, bm, bn, J, bo, bp, y, K, cx, cy, cz, L, bq, br, N int32
	var bs, bt, O, bu, bv, bw, z int32
	var cA, cB int64
	_, _ = bC, cz
	ah = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == ah {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 36496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, B+104387, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bw = m.G1
	Fn2171(m, bw+36469, 159, bw+1602)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 36496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21106
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+104387, b+32)
	a = m.M
	goto c
L:
	y = o + 2
	goto b
M:
	y = o + 3
	goto b
N:
	y = l2 + W
	goto b
f:
	bK = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[42])))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if au == 0 {
		goto O
	}
	bN = m.T0[au].(func(*base.Module, int32, int32) int32)(m, k, at)
	a = m.M
	p = bN
P:
	if p != 0 {
		goto Q
	}
	bg = 164
R:
	h = bg
	i = 0
a:
	bh = m.G1
	Fn2171(m, bh+36469, h, bh+1602)
	a = m.M
	s = 0
	t = i
t:
	if t == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		z = s
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		z = s
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = s
	goto e
u:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		Y = l2
		goto S
	}
	V = b + 56 + l2<<2
	W = 0
T:
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if bF == 0 {
		goto N
	}
	X = W + 1
	if ar^X != 3 {
		V = V + 4
		W = X
		goto T
	}
	Y = l2 + X
S:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 56 + Y<<2
	o = Y
U:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if bG == 0 {
		y = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bH != 0 {
		goto V
	}
	y = o + 1
	goto b
I:
	bD = m.G1
	bE = Fn2280(m, l3, aj, b+80, b+56, l2, A, bD+36496)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto u
q:
	if l2 != 3 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	by = m.G1
	bz = Fn2280(m, l3, aj, b+80, b+56, l2, A, by+36496)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto s
V:
	bI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bJ == 0 {
		goto M
	}
	as = o + 4
	if as != 3 {
		n = n + 16
		o = as
		goto U
	}
	goto f
O:
	bO = m.Env.PyObject_GetAttr(m, k, at)
	a = m.M
	p = bO
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bP = m.G5
	if p != bP {
		af = 0
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G22
	if bQ == bR {
		goto ad
	}
	j = 0
	C = b + 84
	l = c
	D = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	d = Fn2168(m, l, C, D)
	a = m.M
	if j == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if d != 0 {
		goto ae
	}
	bg = 165
	goto R
y:
	h = 167
	i = d
	goto a
z:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto y
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if q == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ag = 167
	if r == 0 {
		h = ag
		i = d
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		h = ag
		i = d
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		h = ag
		i = d
		goto a
	}
	bf = r
	goto z
w:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		s = a6
		t = af
		goto t
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	s = a8
	t = af
	goto t
ad:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
af:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
ag:
	Z = 3
	aa = b + 80
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		j = v
		C = aa
		l = u
		D = Z
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		j = v
		C = aa
		l = u
		D = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = v
	C = aa
	l = u
	D = Z
	goto l
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+87)))
	if bT&16 != 0 {
		goto ah
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G25
	if ab != bU {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	f = c
B:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[43])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aI == 0 {
		goto aj
	}
	b8 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	e = b8
ak:
	aJ = 0
	if e != 0 {
		goto al
	}
	q = 0
	r = aJ
	goto n
ah:
	ct = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[42])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if a4 == 0 {
		goto am
	}
	cv = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, k, a3, d)
	a = m.M
	a5 = cv
an:
	if 0 <= a5 {
		af = d
		goto w
	}
	h = 169
	i = d
	goto a
ai:
	bV = m.G24
	if ab != bV {
		goto ao
	}
	bW = m.G24
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = bY
C:
	if E == 0 {
		goto y
	}
	f = E
	goto B
ao:
	bZ = m.G23
	if ab == bZ {
		b0 = m.G23
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
		b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		E = b2
		goto C
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[44])))
	b5 = m.Env.PyObject_Format(m, c, b4)
	a = m.M
	E = b5
	goto C
aj:
	b9 = m.Env.PyObject_GetAttr(m, d, aH)
	a = m.M
	e = b9
	goto ak
al:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G25
	if ac != ca {
		goto ap
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aq
	}
	g = e
p:
	aN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = 25
	aR = 31
	aS = 2
	aT = 7
	w = Fn2286(m, b+80, 4, cp+cq+44, aP<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aP)>>(uint(aS)%32))&aT|(aO<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aO)>>(uint(aS)%32))&aT))
	a = m.M
	if w != 0 {
		goto ar
	}
	q = 0
	r = g
	goto n
D:
	if 1073741823 < ad {
		g = G
		goto p
	}
	aM = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = G
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto p
ap:
	cb = m.G24
	if ac != cb {
		goto as
	}
	cc = m.G24
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = ce
E:
	if F == 0 {
		q = e
		r = aJ
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F
	ad = cm
	goto D
aq:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	G = e
	ad = aL
	goto D
as:
	cf = m.G23
	if ac == cf {
		cg = m.G23
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = ci
		goto E
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[44])))
	cl = m.Env.PyObject_Format(m, e, ck)
	a = m.M
	F = cl
	goto E
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	x = Fn2168(m, cs, b+76, -2147483647)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	ae = 167
	if x == 0 {
		h = ae
		i = d
		goto a
	}
	a0 = 0
	Fn2204(m, x, a0, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		h = ae
		i = d
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		h = ae
		i = d
		goto a
	}
	bf = x
	goto z
am:
	cw = m.Env.PyObject_SetAttr(m, k, a3, d)
	a = m.M
	a5 = cw
	goto an
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, ae, bw, B, af, O, ag, P, ah, Q, bx, by, R, ai, S int32
	var aj, C, bz, bA, bB, T, bC, bD, ak, U, V, al, bE, am, an, W int32
	var r, s, bF, bG, bH, bI, ao, ap, bJ, D, bK, X, bL, v, aq, ar int32
	var bM, bN, bO, as, i, bP, at, bQ, au, bR, bS, d, w, av, aw, bT int32
	var ax, bU, ay, bV, bW, c, az, Y, bX, aA, aB, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, E, b9, F, Z, aC, g, aD, ca, cb, cc int32
	var aE, j, aF, aG, cd, ce, aa, ab, aH, aI, aJ, aK, k, h, aL, aM int32
	var aN, cf, n, aO, G, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, o int32
	var cg, ch, ci, aZ, a0, a1, H, ac, cj, ck, cl, a2, a3, cm, cn, e int32
	var a4, a5, a6, a7, co, cp, a8, a9, ad, ba, bb, bc, bd, be, p, l int32
	var q, bf, bg, x, t, u, bh, bi, bj, bk, f, bl, y, I, bm, bn int32
	var J, bo, bp, z, K, cq, cr, cs, L, bq, br, N, bs, bt, bu, A int32
	var ct int64
	_, _ = bB, cs
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	ct = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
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
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto o
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 32858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 21106
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+104387, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bu = m.G1
	Fn3304(m, bu+32804, 297, bu+2006)
	a = m.M
	A = 0
f:
	m.G0 = b + 96
	return A
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 32858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21106
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, K+104387, b+32)
	a = m.M
	goto d
I:
	z = r + 2
	goto b
J:
	z = r + 3
	goto b
g:
	ap = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[50])))
	bL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, X, bL)
	a = m.M
	if v == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		i = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
	i = v
p:
	bP = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[51])))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if au == 0 {
		goto L
	}
	bR = m.T0[au].(func(*base.Module, int32, int32) int32)(m, i, at)
	a = m.M
	d = bR
M:
	w = 298
	if d != 0 {
		goto N
	}
	p = 0
	l = i
	q = w
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if p != 0 {
		goto O
	}
	f = q
a:
	bl = m.G1
	Fn3304(m, bl+32804, f, bl+2006)
	a = m.M
	y = 0
P:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		A = y
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		A = y
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		A = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	A = y
	goto f
r:
	ak = (2 - l2) & 3
	if ak == 0 {
		W = l2
		goto Q
	}
	U = l2
	V = b + 56 + l2<<2
	al = ak
R:
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE == 0 {
		z = U
		goto b
	}
	am = U + 1
	an = al + -1
	if an != 0 {
		U = am
		V = V + 4
		al = an
		goto R
	}
	W = am
Q:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = W
	s = b + 56 + W<<2
S:
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if bF == 0 {
		z = r
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bG != 0 {
		goto T
	}
	z = r + 1
	goto b
F:
	T = 0
	bC = m.G1
	bD = Fn3405(m, l3, af, b+80, T, b+56, l2, B, bC+32858, T)
	a = m.M
	if bD < T {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = 0
	bx = m.G1
	by = Fn3405(m, l3, af, b+80, Q, b+56, l2, B, bx+32858, Q)
	a = m.M
	if by < Q {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto o
T:
	bH = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bH == 0 {
		goto I
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bI == 0 {
		goto J
	}
	ao = r + 4
	if ao != 2 {
		r = ao
		s = s + 16
		goto S
	}
	goto g
K:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto s
	}
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ar, bN)
	a = m.M
	if bO != 0 {
		goto Y
	}
	f = 298
	goto a
s:
	as = Fn3307(m, X)
	a = m.M
	if as != 0 {
		i = as
		goto p
	}
	f = 298
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
L:
	bS = m.Env.PyObject_GetAttr(m, i, at)
	a = m.M
	d = bS
	goto M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if u == 0 {
		f = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		f = t
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
	goto a
N:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bT = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[52])))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ay == 0 {
		goto Z
	}
	bV = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, D, ax)
	a = m.M
	c = bV
aa:
	az = 299
	if c != 0 {
		goto ab
	}
	x = d
	t = az
	u = 0
	goto j
Z:
	bW = m.Env.PyObject_GetAttr(m, D, ax)
	a = m.M
	c = bW
	goto aa
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G25
	if Y != bX {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 1073741823 {
		goto ad
	}
	g = c
k:
	aD = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = Fn3406(m, b+80, 3, cc+137, aE<<25>>31+int32(uint32(aE)>>2)&7)
	a = m.M
	if j == 0 {
		x = d
		t = az
		u = g
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G22
	if cd == ce {
		goto ae
	}
	k = d
	h = 0
	aL = b + 72
	aM = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aN = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[56])))
	if n == 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aO + 1
ah:
	G = m.Env.PyObject_Vectorcall(m, k, aL, aM, n)
	a = m.M
	if h == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if G != 0 {
		goto ai
	}
	f = 298
	goto a
z:
	if 1073741823 < Z {
		g = F
		goto k
	}
	aC = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		g = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = F
	goto k
ac:
	bY = m.G24
	if Y != bY {
		goto aj
	}
	bZ = m.G24
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = b1
A:
	if E != 0 {
		goto ak
	}
	p = d
	l = c
	q = 299
	goto c
ad:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	F = c
	Z = aB
	goto z
aj:
	b2 = m.G23
	if Y == b2 {
		b3 = m.G23
		b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
		b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		E = b5
		goto A
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[57])))
	b8 = m.Env.PyObject_Format(m, c, b7)
	a = m.M
	E = b8
	goto A
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = E
	Z = b9
	goto z
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
al:
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
am:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	k = aa
	h = ab
	aL = b + 68
	aM = 2
	goto af
ag:
	if h == 0 {
		p = k
		l = j
		q = w
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		p = k
		l = j
		q = w
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		p = k
		l = j
		q = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = k
	l = j
	q = w
	goto c
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		cg = m.G1
		ch = m.G6
		ci = *(*int32)(unsafe.Add(a, uint32(ch)))
		m.Env.PyErr_SetString(m, ci, cg+40175)
		a = m.M
		f = 303
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a0 = b + 72
	a1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[58])))
	ac = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	if ac != cj {
		goto ao
	}
	a2 = 24
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(H+a2)))
	if a3 == 0 {
		goto D
	}
	cm = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a0, -2147483646, 0)
	a = m.M
	e = cm
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	a6 = 303
	if e == 0 {
		f = a6
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a8 = m.Env.PyObject_VectorcallMethod(m, cp, b+68, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto m
	}
	ad = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		bb = ad
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba
as:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a8 == 0 {
		f = a6
		goto a
	}
	y = a8
	goto P
D:
	cn = m.Env.PyObject_VectorcallDict(m, H, a0, int32(-2147483646), int32(0))
	a = m.M
	e = cn
	goto aq
ao:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+85)))
	if ck&8 == 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	a2 = cl
	goto ap
O:
	x = p
	t = q
	u = 0
	goto j
}
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ab, bC, z, ac, H, ad, I, ae, J, bD, bE, K, af, L int32
	var ag, A, bF, bG, bH, N, bI, bJ, ah, O, P, ai, bK, aj, ak, Q int32
	var p, q, bL, bM, bN, bO, al, am, bP, B, bQ, R, bR, t, an, ao int32
	var bS, bT, bU, ap, e, bV, bW, S, T, aq, ar, as, at, au, u, r int32
	var av, bX, bY, aw, c, ax, ay, az, aA, aB, bZ, U, b0, v, aC, aD int32
	var b1, b2, b3, aE, f, b4, b5, V, W, aF, aG, aH, aI, s, w, aJ int32
	var aK, aL, d, aM, aN, aO, aP, aQ, X, b6, aR, aS, aT, Y, b7, aU int32
	var b8, b9, i, aV, aW, aX, aY, aZ, ca, cb, cc, cd, a0, ce, cf, a1 int32
	var a2, a3, a4, j, cg, a5, ch, a6, ci, cj, k, a7, a8, a9, ba, bb int32
	var ck, bc, cl, bd, cm, cn, be, bf, bg, bh, g, l, bi, bj, bk, bl int32
	var bm, Z, aa, bn, n, o, bo, bp, bq, br, h, C, bs, bt, D, bu int32
	var bv, x, E, co, cp, cq, F, bw, bx, G, by, bz, bA, y int32
	var cr int64
	_, _ = bH, cq
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cr = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 57966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21106
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, A+104387, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bA = m.G1
	Fn3304(m, bA+57927, 499, bA+2006)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 57966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21106
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, E+104387, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto a
M:
	x = p + 3
	goto a
f:
	am = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[49])))
	R = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if t == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		e = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	e = t
t:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G22
	if bV == bW {
		goto O
	}
	au = b + 68
	u = e
	r = 0
	av = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	aw = 0
	c = Fn3295(m, u, au, av, aw)
	a = m.M
	if r == aw {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if c == 0 {
		goto k
	}
	aB = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[65])))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, U, b0)
	a = m.M
	if v == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	f = v
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G22
	if b4 == b5 {
		goto R
	}
	s = 0
	w = f
	aJ = b + 68
	aK = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aL = 0
	d = Fn3295(m, w, aJ, aK, aL)
	a = m.M
	if s == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if d == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
T:
	X = 0
	b6 = m.G5
	aR = Fn3460(m, c, b6)
	a = m.M
	if X <= aR {
		goto U
	}
	g = X
	l = c
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bm = m.G1
	Fn3304(m, bm+57927, 502, bm+2006)
	a = m.M
	n = 0
	o = d
o:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if o == 0 {
		h = n
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		h = n
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		h = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		y = h
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		y = h
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = h
	goto e
z:
	ah = (2 - l2) & 3
	if ah == 0 {
		Q = l2
		goto V
	}
	O = l2
	P = b + 56 + l2<<2
	ai = ah
W:
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if bK == 0 {
		x = O
		goto a
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		O = aj
		P = P + 4
		ai = ak
		goto W
	}
	Q = aj
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = Q
	q = b + 56 + Q<<2
X:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if bL == 0 {
		x = p
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bM != 0 {
		goto Y
	}
	x = p + 1
	goto a
I:
	N = 0
	bI = m.G1
	bJ = Fn3405(m, l3, ac, b+64, N, b+56, l2, z, bI+57966, N)
	a = m.M
	if bJ < N {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = 0
	bD = m.G1
	bE = Fn3405(m, l3, ac, b+64, J, b+56, l2, z, bD+57966, J)
	a = m.M
	if bE < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto s
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bN == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bO == 0 {
		goto M
	}
	al = p + 4
	if al != 2 {
		p = al
		q = q + 16
		goto X
	}
	goto f
q:
	bn = m.G1
	Fn3304(m, bn+57927, Z, bn+2006)
	a = m.M
	n = 0
	o = aa
	goto o
m:
	Z = 501
	aa = 0
	goto q
A:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		n = bf
		o = d
		goto o
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	n = bh
	o = d
	goto o
b:
	ck = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[64])))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if bd == 0 {
		goto ad
	}
	cm = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, B, bc, d)
	a = m.M
	be = cm
ae:
	if 0 <= be {
		goto A
	}
	Z = 509
	aa = d
	goto q
B:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[66])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a6 == 0 {
		goto af
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	k = ci
ag:
	if k != 0 {
		goto ah
	}
	g = 0
	l = j
	goto g
k:
	a4 = m.G1
	Fn3304(m, a4+57927, 500, a4+2006)
	a = m.M
	h = 0
	goto h
N:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ai
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ao, bT)
	a = m.M
	if bU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ap = Fn3307(m, R)
	a = m.M
	if ap == 0 {
		goto k
	}
	e = ap
	goto t
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ak:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	au = b + 64
	u = S
	r = T
	av = 3
	goto P
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto al
	}
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aD, b2)
	a = m.M
	if b3 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aE = Fn3307(m, U)
	a = m.M
	if aE == 0 {
		goto m
	}
	f = aE
	goto v
R:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	s = W
	w = V
	aJ = b + 64
	aK = 2
	goto S
U:
	if aR != 0 {
		goto ao
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[64])))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[67])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aU == 0 {
		goto ap
	}
	b8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, Y, aT)
	a = m.M
	i = b8
aq:
	if i == 0 {
		g = X
		l = c
		goto g
	}
	aV = Fn3460(m, c, i)
	a = m.M
	if 0 <= aV {
		goto ar
	}
	g = i
	l = c
	goto g
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 != 0 {
		j = a3
		goto B
	}
	Z = 502
	aa = d
	goto q
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ap:
	b9 = m.Env.PyObject_GetAttr(m, Y, aT)
	a = m.M
	i = b9
	goto aq
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if aV != 0 {
		goto b
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[66])))
	cc = m.Env.PyObject_GetOptionalAttr(m, c, cb, b+64)
	a = m.M
	if cc != 0 {
		goto as
	}
	cd = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < a0 {
		goto at
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = a0 + 1
at:
	cf = m.G5
	j = cf
	goto B
af:
	cj = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	k = cj
	goto ag
ah:
	a7 = Fn3460(m, j, k)
	a = m.M
	if a7 < 0 {
		g = k
		l = j
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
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
	if a7 == 0 {
		goto A
	}
	goto b
ad:
	cn = m.Env.PyObject_SetAttr(m, B, bc, d)
	a = m.M
	be = cn
	goto ae
}
func Fn5796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, Z, bp, C, aa, K, ab, L, ac, bq, br, N, ad, O, ae int32
	var D, bs, bt, bu, bv, bw, af, P, Q, ag, bx, ah, ai, R, o, p int32
	var by, bz, bA, bB, aj, bC, ak, q, i, bD, al, bE, bF, c, bG, t int32
	var bH, bI, S, bJ, bK, bL, am, j, bM, bN, bO, bP, bQ, T, an, ao int32
	var bR, u, ap, aq, ar, as, bS, bT, g, at, au, bU, bV, bW, bX, av int32
	var bY, aw, bZ, ax, b0, b1, d, b2, v, b3, b4, U, b5, b6, b7, ay int32
	var k, b8, b9, ca, cb, cc, V, az, aA, cd, w, aB, aC, aD, aE, aF int32
	var aG, ce, W, cf, x, aH, aI, cg, ch, ci, aJ, e, cj, aK, ck, aL int32
	var cl, cm, r, cn, co, X, Y, aM, aN, aO, aP, aQ, y, s, aR, E int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, l, n int32
	var a6, a7, a8, a9, f, ba, bb, bc, bd, cp, cq, z, be, h, F, bf int32
	var bg, G, bh, bi, A, H, cr, cs, ct, I, bj, bk, J, bl, bm, bn int32
	var B int32
	var cu int64
	_, _ = bu, ct
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	cu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto p
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 5598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 21106
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, D+104387, b)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bn = m.G1
	Fn5516(m, bn+5558, 1899, bn+2659)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 5598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21106
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, H+104387, b+32)
	a = m.M
	goto e
M:
	A = o + 2
	goto c
N:
	A = o + 3
	goto c
h:
	bC = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[70])))
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if al == 0 {
		goto O
	}
	bE = m.T0[al].(func(*base.Module, int32, int32) int32)(m, i, ak)
	a = m.M
	c = bE
P:
	if c != 0 {
		goto Q
	}
	f = 1908
a:
	ba = m.G1
	Fn5516(m, ba+5558, f, ba+2659)
	a = m.M
	h = 0
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		B = h
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		B = h
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		B = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	B = h
	goto g
r:
	af = (2 - l2) & 3
	if af == 0 {
		R = l2
		goto R
	}
	P = l2
	Q = b + 72 + l2<<2
	ag = af
S:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bx == 0 {
		A = P
		goto c
	}
	ah = P + 1
	ai = ag + -1
	if ai != 0 {
		P = ah
		Q = Q + 4
		ag = ai
		goto S
	}
	R = ah
R:
	if uint32(l2+1) < 3 {
		goto h
	}
	o = R
	p = b + 72 + R<<2
T:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if by == 0 {
		A = o
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bz != 0 {
		goto U
	}
	A = o + 1
	goto c
J:
	bv = m.G1
	bw = Fn5653(m, l3, aa, b+56, b+72, l2, C, bv+5598)
	a = m.M
	if bw < 0 {
		goto e
	}
	goto r
p:
	if l2 != 2 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto h
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	bq = m.G1
	br = Fn5653(m, l3, aa, b+56, b+72, l2, C, bq+5598)
	a = m.M
	if br < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
K:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto q
U:
	bA = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bA == 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bB == 0 {
		goto N
	}
	aj = o + 4
	if aj != 2 {
		o = aj
		p = p + 16
		goto T
	}
	goto h
O:
	bF = m.Env.PyObject_GetAttr(m, i, ak)
	a = m.M
	c = bF
	goto P
s:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cp = m.G12
	cq = m.G11
	if bb != 0 {
		goto Z
	}
	z = cp
aa:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		h = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
	h = z
	goto b
Q:
	bG = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[71])))
	bH = m.G5
	if t != bH {
		goto ab
	}
	bI = m.G5
	if c != bI {
		goto i
	}
	u = 1
j:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u == 0 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ad:
	as = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	g = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if g != 0 {
		goto ae
	}
	f = 1911
	goto a
w:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	f = a9
	goto a
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		f = n
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		f = n
		goto a
	}
	a8 = l
	a9 = n
	goto w
af:
	bR = m.Env.PyUnicode_Equal(m, c, t)
	a = m.M
	u = base.B2i32(bR != 0)
	goto j
i:
	am = 1908
	j = m.Env.PyObject_RichCompare(m, c, t, int32(2))
	a = m.M
	if j == 0 {
		l = c
		n = am
		goto d
	}
	bM = m.G12
	if j == bM {
		goto x
	}
	bN = m.G11
	if j == bN {
		goto x
	}
	bO = m.G5
	if j != bO {
		goto ag
	}
x:
	bP = m.G12
	T = base.B2i32(j == bP)
ah:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if 0 <= T {
		u = T
		goto j
	}
	l = c
	n = am
	goto d
ab:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = m.G23
	if S == bJ {
		goto i
	}
	bK = m.G24
	if S != bK {
		goto ai
	}
	if c != t {
		goto i
	}
	u = 1
	goto j
ai:
	bL = m.G25
	if S != bL {
		goto i
	}
	if c != t {
		goto af
	}
	u = 1
	goto j
ag:
	bQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	T = bQ
	goto ah
ac:
	bY = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[70])))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ax == 0 {
		goto aj
	}
	b0 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, i, aw)
	a = m.M
	d = b0
ak:
	if d != 0 {
		goto al
	}
	f = 1912
	goto a
ae:
	bU = m.G12
	if g == bU {
		goto z
	}
	bV = m.G11
	if g == bV {
		goto z
	}
	bW = m.G5
	if g != bW {
		goto am
	}
z:
	bX = m.G12
	bb = base.B2i32(g == bX)
	goto s
am:
	av = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= av {
		bb = av
		goto s
	}
	l = g
	n = 1911
	goto d
aj:
	b1 = m.Env.PyObject_GetAttr(m, i, aw)
	a = m.M
	d = b1
	goto ak
al:
	b2 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[74])))
	b3 = m.G5
	if v != b3 {
		goto an
	}
	b4 = m.G5
	if d != b4 {
		goto k
	}
	w = 1
l:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if w == 0 {
		goto ao
	}
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		h = aD
		goto b
	}
	aF = m.G12
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	h = aF
	goto b
ap:
	cd = m.Env.PyUnicode_Equal(m, d, v)
	a = m.M
	w = base.B2i32(cd != 0)
	goto l
k:
	ay = 1912
	k = m.Env.PyObject_RichCompare(m, d, v, int32(2))
	a = m.M
	if k == 0 {
		l = d
		n = ay
		goto d
	}
	b8 = m.G12
	if k == b8 {
		goto B
	}
	b9 = m.G11
	if k == b9 {
		goto B
	}
	ca = m.G5
	if k != ca {
		goto aq
	}
B:
	cb = m.G12
	V = base.B2i32(k == cb)
ar:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if V < 0 {
		l = d
		n = ay
		goto d
	}
	w = V
	goto l
an:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G23
	if U == b5 {
		goto k
	}
	b6 = m.G24
	if U != b6 {
		goto as
	}
	if d != v {
		goto k
	}
	w = 1
	goto l
as:
	b7 = m.G25
	if U != b7 {
		goto k
	}
	if d != v {
		goto ap
	}
	w = 1
	goto l
aq:
	cc = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	V = cc
	goto ar
ao:
	aG = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[75])))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[76])))
	cf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ce, W, cf)
	a = m.M
	if x == 0 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		e = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	e = x
D:
	cj = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aL == 0 {
		goto au
	}
	cl = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	r = cl
av:
	if r == 0 {
		goto aw
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = m.G22
	if cn == co {
		goto ax
	}
	aQ = b + 60
	y = e
	s = 0
	aR = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	E = Fn5509(m, y, aQ, aR)
	a = m.M
	if s == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if E != 0 {
		goto az
	}
	f = 1915
	goto a
at:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto G
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aI, ch)
	a = m.M
	if ci != 0 {
		goto aA
	}
	f = 1915
	goto a
G:
	aJ = Fn5519(m, W)
	a = m.M
	if aJ != 0 {
		e = aJ
		goto D
	}
	f = 1915
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
au:
	cm = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	r = cm
	goto av
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 <= 1073741823 {
		goto aB
	}
	f = 1915
	goto a
ax:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM + 1
aC:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + 1
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto H
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	aQ = b + 56
	y = X
	s = Y
	aR = 2
	goto ay
az:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		h = a0
		goto b
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	h = a2
	goto b
aB:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a5 = 1915
	if a4 != 0 {
		f = a5
		goto a
	}
	a8 = e
	a9 = a5
	goto w
Z:
	z = cq
	goto aa
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, ah, bH, F, ai, Q, aj, R, ak, bI, bJ, S, al, T, am int32
	var G, bK, bL, bM, bN, bO, an, U, V, ao, bP, ap, aq, W, p, q int32
	var bQ, bR, bS, bT, ar, as, X, r, bU, Y, bV, x, at, au, bW, bX int32
	var bY, av, e, aw, bZ, b0, ax, b1, b2, b3, s, ay, b4, b5, Z, aa int32
	var az, aA, aB, aC, aD, y, t, aE, g, aF, aG, aH, aI, aJ, aK, aL int32
	var b6, b7, c, aM, aN, aO, b8, b9, aP, aQ, H, aR, ca, aS, ab, aT int32
	var aU, z, cb, cc, cd, ce, aV, aW, cf, cg, ch, I, aX, ac, aY, aZ int32
	var ad, a0, A, B, a1, a2, d, a3, a4, ci, ae, f, k, cj, ck, J int32
	var a5, a6, a7, a8, u, h, a9, af, ba, bb, bc, bd, be, cl, bf, bg int32
	var cm, cn, co, C, v, l, i, bh, bi, bj, bk, bl, ag, bm, bn, bo int32
	var bp, bq, w, n, j, br, bs, bt, bu, bv, bw, o, K, bx, by, L int32
	var bz, bA, D, N, cp, cq, cr, O, bB, bC, P, bD, bE, bF, E int32
	var cs int64
	_, _, _, _, _ = bM, ce, ch, co, cr
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ah = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	cs = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto r
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto s
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 66906
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 21106
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+104387, b+48)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if P == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bF = m.G1
	Fn5516(m, bF+66866, 2311, bF+2659)
	a = m.M
	E = 0
d:
	m.G0 = b + 128
	return E
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 66906
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 21106
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, N+104387, b+80)
	a = m.M
	goto b
N:
	D = p + 2
	goto a
O:
	D = p + 3
	goto a
e:
	as = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Y, bV)
	a = m.M
	if x == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		e = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	e = x
t:
	aw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bZ = m.G10
	b0 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[80])))
	if aw == bZ {
		goto Q
	}
	b1 = m.G38
	if aw != b1 {
		goto R
	}
Q:
	b2 = Fn5674(m, X, ax)
	a = m.M
	s = b2
S:
	if s != 0 {
		goto T
	}
	ay = 0
	C = 2320
	v = ay
	l = e
	i = ay
f:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto u
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if i == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	bl = m.G1
	Fn5516(m, bl+66866, C, bl+2659)
	a = m.M
	ag = 0
	if v != 0 {
		w = v
		n = ag
		j = ag
		goto g
	}
	o = ag
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		E = o
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		E = o
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		E = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = o
	goto d
v:
	an = (2 - l2) & 3
	if an == 0 {
		W = l2
		goto U
	}
	U = l2
	V = b + 120 + l2<<2
	ao = an
V:
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if bP == 0 {
		D = U
		goto a
	}
	ap = U + 1
	aq = ao + -1
	if aq != 0 {
		U = ap
		V = V + 4
		ao = aq
		goto V
	}
	W = ap
U:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = W
	q = b + 120 + W<<2
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if bQ == 0 {
		D = p
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bR != 0 {
		goto X
	}
	D = p + 1
	goto a
K:
	bN = m.G1
	bO = Fn5653(m, l3, ai, b+104, b+120, l2, F, bN+66906)
	a = m.M
	if bO < 0 {
		goto b
	}
	goto v
r:
	if l2 != 2 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	goto e
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	bI = m.G1
	bJ = Fn5653(m, l3, ai, b+104, b+120, l2, F, bI+66906)
	a = m.M
	if bJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto s
X:
	bS = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bS == 0 {
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bT == 0 {
		goto O
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto W
	}
	goto e
g:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if n == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if j != 0 {
		goto ac
	}
	o = 0
	goto m
x:
	bq = 0
	w = g
	n = bq
	j = bq
	goto g
h:
	bp = m.G1
	Fn5516(m, bp+66866, 2321, bp+2659)
	a = m.M
	goto x
i:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
ad:
	bm = m.G1
	Fn5516(m, bm+66866, 2321, bm+2659)
	a = m.M
	goto x
y:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cl = Fn5676(m)
	a = m.M
	if cl != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bf = m.G1
	if f != 0 {
		goto af
	}
	bg = 21106
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf + bg
	cm = m.G26
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bf+41674, b+32)
	a = m.M
ae:
	if f == 0 {
		goto ad
	}
	C = 2321
	v = g
	l = f
	i = 0
	goto f
p:
	bb = m.G1
	Fn5516(m, bb+66866, 2320, bb+2659)
	a = m.M
	o = 0
	goto m
P:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ah
	}
	bW = m.G17
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, au, bX)
	a = m.M
	if bY == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	av = Fn5519(m, Y)
	a = m.M
	if av == 0 {
		goto p
	}
	e = av
	goto t
R:
	b3 = m.Env.PyObject_GetItem(m, X, ax)
	a = m.M
	s = b3
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G22
	if b4 == b5 {
		goto ai
	}
	aD = b + 108
	y = e
	t = 0
	aE = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	g = Fn5509(m, y, aD, aE)
	a = m.M
	if t == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if g == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	c = m.Env.PyObject_VectorcallMethod(m, b7, b+104, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if c == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G32
	if aO == b8 {
		goto al
	}
	b9 = m.G37
	if aO != b9 {
		goto am
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP != 2 {
		z = aP
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		aS = aQ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = ca
an:
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aT <= 1073741823 {
		aZ = H
		ad = ab
		a0 = aT
		goto E
	}
	A = H
	B = ab
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		u = A
		h = B
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		a6 = c
		a7 = A
		a8 = B
		goto G
	}
	u = A
	h = B
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		w = g
		n = u
		j = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a9 + 1
	w = g
	n = u
	j = h
	goto g
ai:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto H
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	aD = b + 104
	y = Z
	t = aa
	aE = 2
	goto aj
aq:
	af = 2321
	if 1073741823 < J {
		C = af
		v = g
		l = f
		i = k
		goto f
	}
	ba = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		C = af
		v = g
		l = f
		i = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = af
	v = g
	l = f
	i = k
	goto f
G:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	u = a7
	h = a8
	goto j
am:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	f = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if f != 0 {
		goto ar
	}
	bc = 0
	goto y
E:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
	A = aZ
	B = ad
	goto F
as:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
at:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aY {
		A = I
		B = ac
		goto F
	}
	aZ = I
	ad = ac
	a0 = aY
	goto E
D:
	if z < 3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cb = m.G1
	cc = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+104471, b)
	a = m.M
	goto i
al:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 2 {
		goto as
	}
	z = aU
	goto D
au:
	if z < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	aV = m.G1
	if z == 1 {
		goto av
	}
	aW = 21106
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cf = m.G26
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aV+41674, b+16)
	a = m.M
	goto i
av:
	aW = 104795
	goto aw
ar:
	k = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k == 0 {
		bc = 1
		goto y
	}
	cj = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ck = Fn5680(m, cj, 2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if ck < 0 {
		goto aq
	}
	if 1073741823 < J {
		u = f
		h = k
		goto j
	}
	a5 = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		u = f
		h = k
		goto j
	}
	a6 = d
	a7 = f
	a8 = k
	goto G
af:
	bg = 104795
	goto ag
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	o = j
	goto m
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn5905(m, bM+89804, 1247, bM+1278)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+104387, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[85])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1253
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn5905(m, bz+89804, p, bz+1278)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn5962(m, l3, ap, b+64, b+80, l2, F, bT+91764)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn5962(m, l3, ap, b+64, b+80, l2, F, bO+91764)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1253
	goto a
v:
	aC = Fn5908(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1253
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1254
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[84])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[88])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G22
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn5898(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G22
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[89])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1253
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1254
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn5908(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1254
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[89])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn5905(m, bM+91673, 1286, bM+1278)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+104387, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[85])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1292
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn5905(m, bz+91673, p, bz+1278)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn5962(m, l3, ap, b+64, b+80, l2, F, bT+91764)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn5962(m, l3, ap, b+64, b+80, l2, F, bO+91764)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1292
	goto a
v:
	aC = Fn5908(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1292
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1293
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[84])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[88])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G22
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn5898(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G22
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[89])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1292
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1293
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn5908(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1293
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[89])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn5905(m, bM+90990, 1327, bM+1278)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+104387, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[85])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1333
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn5905(m, bz+90990, p, bz+1278)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn5962(m, l3, ap, b+64, b+80, l2, F, bT+91764)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn5962(m, l3, ap, b+64, b+80, l2, F, bO+91764)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1333
	goto a
v:
	aC = Fn5908(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1333
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1334
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[84])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[88])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G22
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn5898(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G22
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[89])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1333
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1334
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G17
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn5908(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1334
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[89])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn6536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bw, b, af, w, ag, K, ah, L, ai, N, aj, bx, by, O, ak int32
	var P, al, Q, am, x, bz, bA, bB, bC, bD, an, ao, R, S, bE, T int32
	var U, o, p, bF, bG, bH, bI, ap, f, aq, bJ, V, bK, bL, W, X int32
	var ar, as, at, au, q, t, av, aw, c, ax, ay, az, aA, aB, bM, aC int32
	var bN, aD, bO, bP, e, bQ, aE, bR, aF, Y, bS, bT, Z, aG, bU, bV int32
	var bW, bX, aH, aI, y, aJ, aK, aL, aM, aN, bY, aO, bZ, aP, b0, b1 int32
	var d, aa, ab, b2, aQ, aR, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, z, ce, ac, A, aS, j, cf, cg, r, aT, aU, aV, ch, n, aW int32
	var ci, cj, B, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, k, g, h, i, bb, bc, bd, be, bf, bg, s, bh, ck, ad, C int32
	var bi, l, D, bj, bk, E, bl, bm, F, bn, bo, u, G, cl, cm, cn int32
	var H, bp, bq, I, br, bs, J, bt, bu, bv, v int32
	var co, cp int64
	_, _ = bB, cn
	ae = 0
	bw = m.G0
	b = bw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	af = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == ae {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto p
	}
	ag = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, x+104387, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bv = m.G1
	Fn6406(m, bv+88690, 1172, bv+1553)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+104387, b+32)
	a = m.M
	goto d
L:
	u = p + 2
	goto a
M:
	u = p + 3
	goto a
N:
	u = l2 + S
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G22
	if bK == bL {
		goto P
	}
	q = 0
	t = f
	av = b + 68
	aw = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c = Fn6392(m, t, av, aw)
	a = m.M
	if q == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if c != 0 {
		goto R
	}
	aB = m.G1
	Fn6406(m, aB+88690, 1175, aB+1553)
	a = m.M
	l = 0
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = l
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		v = l
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		v = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = l
	goto f
t:
	an = 3
	ao = l2 & an
	if ao == an {
		U = l2
		goto S
	}
	R = b + 80 + l2<<2
	S = 0
T:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE == 0 {
		goto N
	}
	T = S + 1
	if ao^T != 3 {
		R = R + 4
		S = T
		goto T
	}
	U = l2 + T
S:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + U<<2
	p = U
U:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if bF == 0 {
		u = p
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bG != 0 {
		goto V
	}
	u = p + 1
	goto a
I:
	bC = m.G1
	bD = Fn6510(m, l3, ag, b+64, b+80, l2, w, bC+89259)
	a = m.M
	if bD < 0 {
		goto d
	}
	goto t
p:
	if l2 != 3 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto g
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bx = m.G1
	by = Fn6510(m, l3, ag, b+64, b+80, l2, w, bx+89259)
	a = m.M
	if by < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto q
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto r
V:
	bH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bH == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bI == 0 {
		goto M
	}
	ap = p + 4
	if ap != 3 {
		o = o + 16
		p = ap
		goto U
	}
	goto g
P:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ac:
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ad:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	q = X
	t = W
	av = b + 64
	aw = 2
	goto Q
R:
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[92])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto ae
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	e = bO
af:
	if e != 0 {
		goto ag
	}
	s = 1176
b:
	bh = m.G1
	Fn6406(m, bh+88690, s, bh+1553)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ck
	C = 0
ah:
	if 1073741823 < ad {
		l = C
		goto h
	}
	bi = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		l = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = C
	goto h
ae:
	bP = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	e = bP
	goto af
ag:
	bQ = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aF == 0 {
		goto ai
	}
	Y = 1176
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+8445)
	a = m.M
	if bT != 0 {
		a8 = e
		a9 = Y
		goto v
	}
	Z = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, e, aE, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		y = aG
		goto w
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aj
	}
	k = e
	g = 0
	h = Z
	i = Y
c:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		s = i
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		s = i
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		s = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto b
v:
	ba = 0
	k = a8
	g = ba
	h = ba
	i = a9
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ak:
	bY = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[94])))
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aP == 0 {
		goto al
	}
	b0 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, V, aO)
	a = m.M
	d = b0
am:
	aa = 1177
	if d != 0 {
		goto an
	}
	a8 = c
	a9 = aa
	goto v
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, e, aE, aH)
	a = m.M
	if aI != 0 {
		y = aI
		goto w
	}
	k = e
	g = 0
	h = aH
	i = 1176
	goto c
aj:
	bV = m.G1
	bW = m.G18
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+40250)
	a = m.M
	k = e
	g = 0
	h = Z
	i = Y
	goto c
al:
	b1 = m.Env.PyObject_GetAttr(m, V, aO)
	a = m.M
	d = b1
	goto am
an:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G25
	if ab != b2 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ <= 1073741823 {
		goto ap
	}
	j = d
o:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[95])))
	r = m.Env.PyUnicode_Concat(m, cg, j)
	a = m.M
	if r != 0 {
		goto aq
	}
	k = c
	g = 0
	h = j
	i = aa
	goto c
A:
	k = c
	g = a7
	h = 0
	i = aa
	goto c
B:
	if 1073741823 < ac {
		j = A
		goto o
	}
	aS = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		j = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = A
	goto o
ao:
	b3 = m.G24
	if ab != b3 {
		goto ar
	}
	b4 = m.G24
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+44))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = b6
C:
	if z == 0 {
		a7 = d
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = ce
	A = z
	goto B
ap:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	ac = aR
	A = d
	goto B
ar:
	b7 = m.G23
	if ab == b7 {
		b8 = m.G23
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)+44))
		ca = m.T0[b9].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = ca
		goto C
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[96])))
	cd = m.Env.PyObject_Format(m, d, cc)
	a = m.M
	z = cd
	goto C
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aV = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	n = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[98])))
	if n == 0 {
		a7 = r
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
as:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[99])))
	B = m.Env.PyObject_VectorcallMethod(m, cj, b+64, int32(-2147483647), n)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if B == 0 {
		s = 1177
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a5 <= 1073741823) {
		l = c
		goto h
	}
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ad = a6
	C = c
	goto ah
}
func Fn6537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, by, b, ac, x, ad, J, ae, K, af, L, ag, bz, bA, N, ah int32
	var O, ai, P, aj, y, bB, bC, bD, bE, bF, ak, al, Q, R, bG, S int32
	var T, k, l, bH, bI, bJ, bK, am, g, an, bL, n, bM, bN, U, V int32
	var ao, ap, aq, ar, s, o, as, at, c, au, av, aw, ax, ay, bO, W int32
	var bP, t, az, aA, bQ, bR, bS, aB, aC, d, aD, bT, bU, aE, bV, bW int32
	var bX, e, X, bY, aF, bZ, aG, b0, b1, h, b2, aH, b3, aI, b4, b5 int32
	var p, q, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b6, b7, Y, Z int32
	var aT, aU, aV, aW, u, r, aX, aY, b8, b9, z, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, ca, a9, cb, ba, cc, cd, i, bb, ce, cf, cg int32
	var A, bc, bd, be, bf, bg, bh, bi, f, bj, ch, B, aa, bk, j, C int32
	var bl, bm, D, bn, bo, E, bp, bq, v, F, ci, cj, ck, G, br, bs int32
	var H, bt, bu, I, bv, bw, bx, w int32
	var cl, cm int64
	_, _ = bD, ck
	ab = 0
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	if l3 == ab {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	ad = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21106
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+104387, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bx = m.G1
	Fn6406(m, bx+90756, 1180, bx+1553)
	a = m.M
	w = 0
e:
	m.G0 = b + 96
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21106
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, F+104387, b+32)
	a = m.M
	goto c
J:
	v = l + 2
	goto b
K:
	v = l + 3
	goto b
L:
	v = l2 + R
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
M:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G22
	if bM == bN {
		goto N
	}
	s = g
	o = 0
	as = b + 84
	at = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn6392(m, s, as, at)
	a = m.M
	if o == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if c == 0 {
		goto P
	}
	ay = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	W = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, W, bP)
	a = m.M
	if t == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		d = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	d = t
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G10
	bU = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104])))
	if aD == bT {
		goto R
	}
	bV = m.G38
	if aD != bV {
		goto S
	}
R:
	bW = Fn6538(m, c, aE)
	a = m.M
	e = bW
T:
	X = 0
	if e == X {
		q = X
		goto t
	}
	bY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[105])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aG == 0 {
		goto U
	}
	b0 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, n, aF)
	a = m.M
	h = b0
V:
	if h == 0 {
		q = X
		goto t
	}
	b2 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[106])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aI == 0 {
		goto W
	}
	b4 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, aH)
	a = m.M
	p = b4
X:
	if p != 0 {
		goto Y
	}
	q = h
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if e == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aN = 1182
	if q == 0 {
		f = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		f = aN
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	aQ = 1182
	if aP == 0 {
		bh = aQ
		bi = q
		goto v
	}
	f = aQ
a:
	bj = m.G1
	Fn6406(m, bj+90756, f, bj+1553)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	B = 0
	aa = ch
Z:
	if 1073741823 < aa {
		j = B
		goto g
	}
	bk = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		j = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		w = j
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		w = j
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		w = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = j
	goto e
w:
	ak = 3
	al = l2 & ak
	if al == ak {
		T = l2
		goto aa
	}
	Q = b + 64 + l2<<2
	R = 0
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bG == 0 {
		goto L
	}
	S = R + 1
	if al^S != 3 {
		Q = Q + 4
		R = S
		goto ab
	}
	T = l2 + S
aa:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 64 + T<<2
	l = T
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if bH == 0 {
		v = l
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bI != 0 {
		goto ad
	}
	v = l + 1
	goto b
G:
	bE = m.G1
	bF = Fn6510(m, l3, ad, b+80, b+64, l2, x, bE+91764)
	a = m.M
	if bF < 0 {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bz = m.G1
	bA = Fn6510(m, l3, ad, b+80, b+64, l2, x, bz+91764)
	a = m.M
	if bA < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto q
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bJ == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bK == 0 {
		goto K
	}
	am = l + 4
	if am != 3 {
		k = k + 16
		l = am
		goto ac
	}
	goto f
N:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ak:
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
al:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	s = U
	o = V
	as = b + 80
	at = 2
	goto O
P:
	aC = m.G1
	Fn6406(m, aC+90756, 1181, aC+1553)
	a = m.M
	j = 0
	goto g
Q:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bQ = m.G17
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aA, bR)
	a = m.M
	if bS != 0 {
		goto am
	}
	f = 1182
	goto a
y:
	aB = Fn6409(m, W)
	a = m.M
	if aB != 0 {
		d = aB
		goto s
	}
	f = 1182
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	bX = m.Env.PyObject_GetItem(m, c, aE)
	a = m.M
	e = bX
	goto T
v:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	f = bh
	goto a
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G22
	if b6 == b7 {
		goto an
	}
	u = d
	r = 0
	aX = b + 80 | 4
	aY = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	z = Fn6392(m, u, aX, aY)
	a = m.M
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if z != 0 {
		goto ap
	}
	f = 1182
	goto a
U:
	b1 = m.Env.PyObject_GetAttr(m, n, aF)
	a = m.M
	h = b1
	goto V
W:
	b5 = m.Env.PyObject_GetAttr(m, h, aH)
	a = m.M
	p = b5
	goto X
an:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	u = Y
	r = Z
	aX = b + 80
	aY = 4
	goto ao
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	ca = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[94])))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ba == 0 {
		goto as
	}
	cc = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, a9)
	a = m.M
	i = cc
at:
	bb = 1183
	if i == 0 {
		f = bb
		goto a
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[107])))
	cg = m.Env.PyObject_SetItem(m, c, cf, i)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if cg < 0 {
		goto au
	}
	if 1073741823 < A {
		goto F
	}
	bc = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd <= 1073741823 {
		goto av
	}
	j = c
	goto g
as:
	cd = m.Env.PyObject_GetAttr(m, n, a9)
	a = m.M
	i = cd
	goto at
au:
	if 1073741823 < A {
		f = bb
		goto a
	}
	bf = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	bg = 1183
	if bf != 0 {
		f = bg
		goto a
	}
	bh = bg
	bi = i
	goto v
av:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	B = c
	aa = be
	goto Z
}
func Fn6652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aF, b, H, n, I, u, J, v, K, w, L, aG, aH, x, N int32
	var y, O, z, P, o, aI, aJ, aK, aL, aM, Q, R, A, B, aN, C int32
	var D, f, g, aO, aP, aQ, aR, S, aS, T, d, h, aT, U, aU, aV int32
	var c, V, W, X, aW, aX, i, Y, Z, aY, aZ, e, aa, ab, ac, ad int32
	var ae, af, ag, ah, a0, a1, ai, aj, E, ak, al, am, an, F, ao, ap int32
	var aq, ar, j, as, at, au, av, p, aw, ax, k, q, a2, a3, a4, r int32
	var ay, az, s, aA, aB, t, aC, aD, aE, l int32
	var a5, a6 int64
	_, _ = aK, a4
	G = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == G {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 21484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104387, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aE = m.G1
	Fn6406(m, aE+21458, 2702, aE+1553)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 21484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, q+104387, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
y:
	k = l2 + B
	goto b
f:
	aS = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[110])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if U == 0 {
		goto z
	}
	aU = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	c = aU
A:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if i == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
E:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ai = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), ah)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto i
	}
	E = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		al = E
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
F:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if ai == 0 {
		goto a
	}
	j = ai
G:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if d == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		l = j
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		l = j
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = j
	goto e
s:
	Q = 3
	R = l2 & Q
	if R == Q {
		D = l2
		goto H
	}
	A = b + 80 + l2<<2
	B = 0
I:
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if aN == 0 {
		goto y
	}
	C = B + 1
	if R^C != 3 {
		A = A + 4
		B = C
		goto I
	}
	D = l2 + C
H:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + D<<2
	g = D
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		k = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	k = g + 1
	goto b
t:
	aL = m.G1
	aM = Fn6510(m, l3, I, b+64, b+80, l2, n, aL+21484)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto s
k:
	if l2 != 3 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto f
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	aG = m.G1
	aH = Fn6510(m, l3, I, b+64, b+80, l2, n, aG+21484)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = g + 4
	if S != 3 {
		f = f + 16
		g = S
		goto J
	}
	goto f
z:
	aV = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	c = aV
	goto A
a:
	ar = m.G1
	Fn6406(m, ar+21458, 2711, ar+1553)
	a = m.M
	j = 0
	goto G
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		ap = F
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao
R:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bG, b, bH, R, S, ak, bI, bJ, q, F, bK, bL, bM, G, al int32
	var T, am, d, bN, U, bO, z, an, H, bP, bQ, bR, ao, ap, aq, bS int32
	var bT, bU, ar, g, bV, as, bW, bX, bY, V, bZ, b0, W, X, at, au int32
	var av, aw, ax, v, A, ay, b1, e, az, aA, aB, aC, aD, b2, Y, b3 int32
	var B, aE, aF, b4, b5, b6, aG, i, b7, aH, b8, b9, ca, aI, cb, Z int32
	var cc, C, aJ, aK, cd, ce, cf, aL, c, cg, aM, ch, aN, ci, cj, f int32
	var w, x, ck, aO, cl, cm, cn, co, aP, cp, cq, cr, cs, aQ, ct, cu int32
	var cv, cw, aR, cx, cy, cz, cA, cB, aa, ab, aS, aT, aU, aV, y, aW int32
	var r, aX, cC, cD, cE, cF, cG, s, aY, ac, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, ad, a7, a8, a9, k, ae, ba, cH, bb, cI, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, af, l, n, o, p int32
	var h, br, bs, bt, bu, I, J, K, L, N, bv, bw, t, D, u, O int32
	var bx, by, bz, bA, bB, ag, cJ, ah, P, ai, bC, j, Q, bD, bE, bF int32
	var E int32
	var cK int64
	_, _, _, _, _, _, _, _ = bM, bR, bY, ca, cn, cr, cv, cz
	aj = 0
	bG = m.G0
	b = bG - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	bH = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	if l3 == aj {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 104795
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, H+104387, b+96)
	a = m.M
b:
	bF = m.G1
	Fn6807(m, bF+58565, 92, bF+839)
	a = m.M
	E = 0
d:
	m.G0 = b + 192
	return E
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Q == 0 {
		E = j
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		E = j
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		E = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = j
	goto d
p:
	if 1073741823 < ah {
		j = P
		goto c
	}
	bC = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		j = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	j = P
	goto c
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cJ
	P = 0
	ai = ag
	goto p
e:
	if t == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	bB = m.G1
	Fn6807(m, bB+58565, O, bB+839)
	a = m.M
	if D != 0 {
		ag = D
		goto q
	}
	j = 0
	goto c
r:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		t = I
		D = K
		u = L
		O = N
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		t = I
		D = K
		u = L
		O = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = I
	D = K
	u = L
	O = N
	goto e
a:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if h == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if n == 0 {
		t = l
		D = e
		u = o
		O = p
		goto e
	}
	I = l
	J = n
	K = e
	L = o
	N = p
	goto r
t:
	af = 0
	l = bp
	n = af
	o = af
	p = bq
	h = af
	goto a
u:
	bp = 0
	bq = bo
	goto t
v:
	bo = 99
	goto u
w:
	bn = 0
	l = bk
	n = bl
	o = bn
	p = bm
	h = bn
	goto a
x:
	bj = m.G1
	Fn6807(m, bj+58565, 96, bj+839)
	a = m.M
	ag = e
	goto q
i:
	bi = m.G1
	Fn6807(m, bi+58565, 93, bi+839)
	a = m.M
	j = 0
	goto c
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV != 0 {
		goto K
	}
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 48454
	bW = m.G14
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, as+50000, b)
	a = m.M
	V = 0
	I = V
	J = g
	K = V
	L = V
	N = 93
	goto r
L:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto M
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aq, bT)
	a = m.M
	if bU == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ar = Fn6810(m, U)
	a = m.M
	if ar == 0 {
		goto i
	}
	g = ar
	goto j
N:
	if q == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	am = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[114])))
	U = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[115])))
	bO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, U, bO)
	a = m.M
	if z == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		g = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
	g = z
	goto j
n:
	if l2 != 1 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	T = G
	goto k
o:
	bI = m.G1
	bJ = Fn6927(m, l3, l1+l2<<2, b+160, b+156, l2, R, bI+58639)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bJ < 0 {
		goto N
	}
	if l2 != 0 {
		T = q
		goto k
	}
	if q != 0 {
		T = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F + 104795
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, F+104387, b+128)
	a = m.M
	goto b
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	goto o
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G22
	if bZ == b0 {
		goto Q
	}
	ax = b + 164
	v = 0
	A = g
	ay = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b1
	e = Fn6806(m, A, ax, ay)
	a = m.M
	if v == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if e == 0 {
		goto i
	}
	aD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[114])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[116])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if B == 0 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		i = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
	i = B
z:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b7 != 0 {
		goto T
	}
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH + 20680
	b8 = m.G14
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aH+50000, b+16)
	a = m.M
	bo = 98
	goto u
Q:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
U:
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	ax = b + 160
	v = X
	A = W
	ay = 3
	goto R
S:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto W
	}
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aF, b5)
	a = m.M
	if b6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aG = Fn6810(m, Y)
	a = m.M
	if aG == 0 {
		goto x
	}
	i = aG
	goto z
T:
	aI = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[114])))
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[117])))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cb, Z, cc)
	a = m.M
	if C == 0 {
		goto X
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		c = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ + 1
	c = C
B:
	cg = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[118])))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aN == 0 {
		goto Y
	}
	ci = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	f = ci
Z:
	w = 99
	x = 0
	if f == x {
		bk = c
		bl = x
		bm = w
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ck != 0 {
		goto aa
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 48902
	cl = m.G14
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aO+50000, b+32)
	a = m.M
	l = c
	n = x
	o = f
	p = w
	h = 0
	goto a
X:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ab
	}
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aK, ce)
	a = m.M
	if cf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aL = Fn6810(m, Z)
	a = m.M
	if aL == 0 {
		goto v
	}
	c = aL
	goto B
Y:
	cj = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	f = cj
	goto Z
aa:
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if co == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 39737
		cp = m.G14
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, aP+50000, b+48)
		a = m.M
		l = c
		n = x
		o = f
		p = w
		h = 0
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cs == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 9255
		ct = m.G14
		cu = *(*int32)(unsafe.Add(a, uint32(ct)))
		cv = m.Env.PyErr_Format(m, cu, aQ+50000, b+64)
		a = m.M
		l = c
		n = x
		o = f
		p = w
		h = 0
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cw == 0 {
		aR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR + 20337
		cx = m.G14
		cy = *(*int32)(unsafe.Add(a, uint32(cx)))
		cz = m.Env.PyErr_Format(m, cy, aR+50000, b+80)
		a = m.M
		l = c
		n = x
		o = f
		p = w
		h = 0
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G22
	if cA == cB {
		goto ac
	}
	y = c
	aW = b + 160 | 4
	r = 0
	aX = -2147483648
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cF
	cG = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[119])))
	if s == 0 {
		a7 = y
		a8 = f
		a9 = r
		goto ae
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + 1
af:
	ac = m.Env.PyObject_Vectorcall(m, y, aW, aX, s)
	a = m.M
	if r == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if ac != 0 {
		goto ag
	}
	ad = 0
	a7 = ad
	a8 = ad
	a9 = ad
ae:
	l = a7
	n = 0
	o = a8
	p = w
	h = a9
	goto a
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	y = aa
	aW = b + 160
	r = ab
	aX = 1
	goto ad
ag:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k == 0 {
		bk = 0
		bl = ac
		bm = 98
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ba {
		bb = ae
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba + 1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bb = cH
aj:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bb
	cI = m.Env.PyObject_SetAttr(m, e, i, k)
	a = m.M
	if cI == -1 {
		bp = k
		bq = 94
		goto t
	}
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
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(bg <= 1073741823) {
		j = e
		goto c
	}
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	ah = bh
	P = e
	ai = e
	goto p
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, aj, bs, A, ak, T, al, U, am, bt, bu, V, an, W, ao int32
	var B, bv, bw, bx, by, bz, ap, X, Y, aq, bA, ar, as, Z, q, r int32
	var bB, bC, bD, bE, at, j, d, au, aa, bF, bG, bH, bI, av, e, bJ int32
	var ab, l, bK, aw, ac, ax, ad, ay, bL, f, C, g, bM, bN, az, D int32
	var bO, bP, bQ, s, n, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, F int32
	var t, bR, o, k, bS, aJ, bT, bU, bV, bW, bX, ae, aK, af, aL, bY int32
	var aM, ag, aN, bZ, b0, ah, b1, G, aO, H, aP, aQ, b2, aR, b3, aS int32
	var I, aT, aU, aV, aW, b4, aX, b5, aY, b6, b7, b8, b9, ca, aZ, ai int32
	var cb, a0, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, J, i, a1 int32
	var cn, co, u, cp, a2, v, a3, a4, w, cq, cr, x, a5, a6, a7, a8 int32
	var p, h, K, a9, ba, L, bb, bc, N, bd, be, bf, bg, bh, c, O int32
	var bi, bj, P, bk, bl, y, Q, cs, ct, cu, R, bm, bn, S, bo, bp int32
	var bq, z int32
	var cv int64
	_, _ = bx, cu
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	cv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	if l3 == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto w
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto x
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 58351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+104387, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bq = m.G1
	Fn7535(m, bq+58324, 66, bq+2342)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 58351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21106
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+104387, b+32)
	a = m.M
	goto e
J:
	y = q + 2
	goto c
K:
	y = q + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	bG = m.G23
	if aa == bG {
		goto y
	}
	if bF&16777216 != 0 {
		goto y
	}
	bH = m.G23
	bI = m.Env.PyType_IsSubtype(m, aa, bH)
	a = m.M
	if bI == 0 {
		goto L
	}
y:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	c = d
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = c
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		z = c
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		z = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = c
	goto g
z:
	ap = (2 - l2) & 3
	if ap == 0 {
		Z = l2
		goto M
	}
	X = l2
	Y = b + 56 + l2<<2
	aq = ap
N:
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bA == 0 {
		y = X
		goto c
	}
	ar = X + 1
	as = aq + -1
	if as != 0 {
		X = ar
		Y = Y + 4
		aq = as
		goto N
	}
	Z = ar
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = Z
	r = b + 56 + Z<<2
O:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB == 0 {
		y = q
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bC != 0 {
		goto P
	}
	y = q + 1
	goto c
G:
	by = m.G1
	bz = Fn7582(m, l3, ak, b+72, b+56, l2, A, by+58351)
	a = m.M
	if bz < 0 {
		goto e
	}
	goto z
w:
	if l2 != 2 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto h
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bt = m.G1
	bu = Fn7582(m, l3, ak, b+72, b+56, l2, A, bt+58351)
	a = m.M
	if bu < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto x
P:
	bD = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bD == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bE == 0 {
		goto K
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto O
	}
	goto h
L:
	e = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ab = bJ
U:
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l == 0 {
		goto V
	}
	bK = m.G5
	if l != bK {
		goto W
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aw != 0 {
		ab = aw
		goto U
	}
	ac = 0
	f = ac
	C = ac
	g = ac
X:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G23
	if bM != bN {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		n = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	n = d
m:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	if E == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		c = n
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		c = n
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = n
	goto a
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
aa:
	bL = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	f = ad
	C = l
	g = bL
	goto X
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	t = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bR = m.G26
	if t == F {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	if o != k {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	H = t
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	b2 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aR {
		goto ad
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = C
	if I == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	b4 = m.G5
	if g == 0 {
		c = b4
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = m.G5
	if 1073741823 < aX {
		c = b5
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	b6 = m.G5
	if aY != 0 {
		c = b6
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b7 = m.G5
	c = b7
	goto a
ae:
	if s == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
Y:
	D = Fn7583(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if D == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bP = m.G23
	if bO == bP {
		n = D
		goto m
	}
	bQ = Fn7584(m, b+92)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bQ < 0 {
		goto ae
	}
	n = s
	goto m
i:
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = Fn7586(m, e, b9)
	a = m.M
	if ca != 0 {
		goto af
	}
	p = 70
	h = F
b:
	Fn7589(m, e, f, C, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto t
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bc
	if bc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bh = m.G1
	Fn7535(m, bh+58324, p, bh+2342)
	a = m.M
	c = 0
	goto a
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+84))
	if aJ&67108864 == 0 {
		goto ag
	}
	bT = Fn7585(m, o, k)
	a = m.M
	ah = bT
A:
	if ah == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	G = b1
B:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aO
	if G == aO {
		goto p
	}
	H = G
	goto ac
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+84))
	if -1 < bV {
		goto j
	}
	if -1 < aJ {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if bW&1073741824 == 0 {
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bX&64 == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ae == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aK < 1 {
		goto i
	}
	af = ae + 16
	aL = aK
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY == k {
		G = t
		goto B
	}
	aM = aL + -1
	if aM == 0 {
		goto i
	}
	af = af + 4
	aL = aM
	goto ai
j:
	b0 = m.Env.PyErr_GivenExceptionMatches(m, o, k)
	a = m.M
	ah = b0
	goto A
ah:
	ag = o
aj:
	if ag == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if aN != k {
		ag = aN
		goto aj
	}
	G = t
	goto B
ak:
	bZ = m.G19
	ah = base.B2i32(k == bZ)
	goto A
af:
	aZ = m.G1
	Fn7535(m, aZ+58324, 70, aZ+2342)
	a = m.M
	Fn7587(m, e, b+92, b+88, b+84)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = m.G25
	if ai != cb {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		i = j
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 + 1
	i = j
C:
	a1 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	u = 74
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = Fn7531(m, b+72, cp+52, a2<<25>>31+int32(uint32(a2)>>2)&7)
	a = m.M
	if v != 0 {
		goto am
	}
	p = u
	h = i
	goto b
al:
	cc = m.G24
	if ai != cc {
		goto an
	}
	cd = m.G24
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	J = cf
D:
	if J != 0 {
		i = J
		goto C
	}
	p = 74
	h = F
	goto b
an:
	cg = m.G23
	if ai == cg {
		ch = m.G23
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		J = cj
		goto D
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[124])))
	cm = m.Env.PyObject_Format(m, j, cl)
	a = m.M
	J = cm
	goto D
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	x = Fn7530(m, cr, b+68, -2147483647)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if x == 0 {
		p = u
		h = w
		goto b
	}
	Fn7588(m, x)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		p = u
		h = w
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		p = u
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = u
	h = w
	goto b
}
