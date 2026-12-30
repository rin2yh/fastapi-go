//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p80"
	"unsafe"
)

func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, ap, bN, D, aq, U, ar, V, as, bO, bP, W, at, X, au int32
	var E, bQ, bR, bS, bT, bU, av, Y, Z, aw, bV, ax, ay, aa, o, p int32
	var bW, bX, bY, bZ, az, aA, d, b0, ab, b1, t, aB, aC, b2, b3, b4 int32
	var aD, g, b5, aE, b6, aF, b7, b8, h, F, aG, b9, ca, ac, ad, aH int32
	var aI, aJ, aK, u, q, aL, aM, ae, c, aN, aO, aP, aQ, aR, v, cb int32
	var aS, cc, cd, ce, cf, G, aT, cg, w, af, aU, ag, aV, aW, aX, aY int32
	var x, aZ, ah, ai, aj, ch, ci, ak, a0, cj, al, a1, ck, a2, a3, i int32
	var cl, cm, cn, co, cp, H, a4, a5, cq, cr, cs, a6, ct, cu, a7, cv int32
	var cw, cx, cy, cz, a8, cA, cB, cC, cD, j, cE, cF, cG, cH, cI, I int32
	var a9, ba, n, bb, bc, bd, be, bf, cJ, cK, y, bg, J, e, bh, bi int32
	var K, cL, cM, k, cN, bj, cO, bk, cP, cQ, l, L, bl, cR, cS, am int32
	var an, bm, bn, bo, bp, z, bq, br, ao, bs, A, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, N, O, f, bC, r, P, bD, bE, Q, bF, bG, B int32
	var R, cT, cU, cV, S, bH, bI, T, bJ, bK, bL, C int32
	var cW int64
	var cX, cY, s float64
	_, _ = bS, cV
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto r
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+88888, b)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto n
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	bL = m.G1
	Fn363(m, bL+44535, 1167, bL+1587)
	a = m.M
	C = 0
i:
	m.G0 = b + 80
	return C
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 18628
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, R+88888, b+32)
	a = m.M
	goto g
J:
	B = o + 2
	goto e
K:
	B = o + 3
	goto e
j:
	aA = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b0, ab, b1)
	a = m.M
	if t == 0 {
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		g = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
	g = t
t:
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto M
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	h = b7
N:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto O
	}
	if 1073741823 < F {
		goto u
	}
	aG = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = m.G28
	if b9 == ca {
		goto P
	}
	u = h
	q = 0
	aL = b + 60
	aM = -2147483648
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	c = Fn352(m, u, aL, aM, ae)
	a = m.M
	if q == ae {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aR = 1169
	if c == 0 {
		f = aR
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G27
	if v != cb {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G27
	if aS != cc {
		goto S
	}
	cX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(cX, cY) == 0 {
		goto f
	}
	e = 1
a:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if e == 0 {
		goto T
	}
	K = 1170
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[5])))
	k = Fn350(m, cM)
	a = m.M
	if k == 0 {
		f = K
		goto b
	}
	cN = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[6])))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bk == 0 {
		goto U
	}
	cP = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	l = cP
V:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto W
	}
	if 1073741823 < L {
		goto x
	}
	bl = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cS = m.G28
	if cR == cS {
		goto X
	}
	z = l
	bq = -2147483648
	br = b + 60
	ao = 0
Y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	A = Fn352(m, z, br, bq, bs)
	a = m.M
	Fn315(m, ao)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		f = K
		goto b
	}
	bv = 0
	Fn404(m, A, bv, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		f = K
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	by = 1170
	if bx == 0 {
		N = A
		O = by
		goto k
	}
	f = by
b:
	bC = m.G1
	Fn363(m, bC+44535, f, bC+1587)
	a = m.M
	r = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		C = r
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		C = r
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		C = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = r
	goto i
A:
	av = (2 - l2) & 3
	if av == 0 {
		aa = l2
		goto Z
	}
	Y = l2
	Z = b + 72 + l2<<2
	aw = av
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bV == 0 {
		B = Y
		goto e
	}
	ax = Y + 1
	ay = aw + -1
	if ay != 0 {
		Y = ax
		Z = Z + 4
		aw = ay
		goto aa
	}
	aa = ax
Z:
	if uint32(l2+1) < 3 {
		goto j
	}
	o = aa
	p = b + 72 + aa<<2
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if bW == 0 {
		B = o
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bX != 0 {
		goto ac
	}
	B = o + 1
	goto e
G:
	bT = m.G1
	bU = Fn574(m, l3, aq, b+56, b+72, l2, D, bT+44600)
	a = m.M
	if bU < 0 {
		goto g
	}
	goto A
r:
	if l2 != 2 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto j
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bO = m.G1
	bP = Fn574(m, l3, aq, b+56, b+72, l2, D, bO+44600)
	a = m.M
	if bP < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto A
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto s
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bY == 0 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bZ == 0 {
		goto K
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto ab
	}
	goto j
L:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto B
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aC, b3)
	a = m.M
	if b4 != 0 {
		goto ah
	}
	f = 1169
	goto b
B:
	aD = Fn366(m, ab)
	a = m.M
	if aD != 0 {
		g = aD
		goto t
	}
	f = 1169
	goto b
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
M:
	b8 = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	h = b8
	goto N
k:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = O
	goto b
l:
	e = int32(uint32(J^-1) >> 31)
	goto a
q:
	if y != 0 {
		goto ai
	}
	e = 1
	goto a
f:
	e = 0
	goto a
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = cJ - cK
	goto q
O:
	if F <= 1073741823 {
		goto ak
	}
	f = 1169
	goto b
P:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
al:
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
am:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	u = ac
	q = ad
	aL = b + 56
	aM = 1
	goto Q
m:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		f = aR
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	bd = 1169
	if bc == 0 {
		N = c
		O = bd
		goto k
	}
	f = bd
	goto b
c:
	if 0 <= n {
		e = n
		goto a
	}
	goto m
d:
	j = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if j == 0 {
		goto m
	}
	cE = m.G11
	if j == cE {
		goto D
	}
	cF = m.G12
	if j == cF {
		goto D
	}
	cG = m.G5
	if j != cG {
		goto an
	}
D:
	cH = m.G11
	I = base.B2i32(j == cH)
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		n = I
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		n = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = I
	goto c
R:
	cf = m.G26
	if v != cf {
		goto ap
	}
	G = 1
	if d == c {
		e = G
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G26
	if aT != cg {
		goto aq
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != af {
		goto ar
	}
	x = int32(uint32(w) >> 3)
as:
	if x == 0 {
		e = G
		goto a
	}
	if x == 1 {
		goto aj
	}
	aZ = x<<2 + 8
	ah = d + aZ
	ai = x
	aj = c + aZ
at:
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = ch - ci
	if uint32(ai) < 2 {
		y = ak
		goto q
	}
	a0 = -4
	if ak == 0 {
		ah = ah + a0
		ai = ai + -1
		aj = aj + a0
		goto at
	}
	y = ak
	goto q
S:
	cd = m.G26
	if aS != cd {
		goto d
	}
	ce = Fn650(m, d, c)
	a = m.M
	n = ce
	goto c
ap:
	cq = m.G10
	if v != cq {
		goto au
	}
	if d != c {
		goto av
	}
	e = 1
	goto a
aq:
	cj = m.G27
	if aT != cj {
		goto d
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(al) {
		goto aw
	}
	a1 = 1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(s, base.F64_convert_i32_s(ck*(a1-al&3))) != 0 {
		e = a1
		goto a
	}
	goto f
ar:
	aU = 3
	ag = w & aU
	aV = af & aU
	if !(uint32(ag) <= uint32(aV)) {
		J = -1
		goto l
	}
	if !(uint32(aV) <= uint32(ag)) {
		J = 1
		goto l
	}
	aW = 3
	aX = int32(uint32(w) >> (uint(aW) % 32))
	aY = (aX - int32(uint32(af)>>(uint(aW)%32))) * (1 - ag)
	if aY != 0 {
		J = aY
		goto l
	}
	x = aX
	goto as
aw:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto ax
	}
	if base.F64_le(s, float64(0)) == 0 {
		goto f
	}
	e = G
	goto a
ax:
	a2 = al & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto ay
	}
	a3 = 1
	if uint32(a3) < uint32(a2) {
		goto f
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		e = a3
		goto a
	}
az:
	i = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if i == 0 {
		goto m
	}
	cl = m.G11
	if i == cl {
		goto E
	}
	cm = m.G12
	if i == cm {
		goto E
	}
	cn = m.G5
	if i != cn {
		goto aA
	}
E:
	co = m.G11
	H = base.B2i32(i == co)
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		n = H
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		n = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = H
	goto c
ay:
	if a2 == 0 {
		e = G
		goto a
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) != 0 {
		goto f
	}
	goto az
aA:
	cp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	H = cp
	goto aB
au:
	cu = m.G32
	if v != cu {
		goto aC
	}
	if d != c {
		goto aD
	}
	e = 1
	goto a
av:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G10
	if cr != cs {
		goto d
	}
	a6 = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if a6 != -1 {
		goto aE
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct != 0 {
		goto m
	}
aE:
	e = int32(uint32(a6^-1) >> 31)
	goto a
aC:
	cz = m.G41
	if v != cz {
		goto d
	}
	if d != c {
		goto aF
	}
	e = 1
	goto a
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G32
	if a7 == cv {
		cw = Fn731(m, d, c)
		a = m.M
		e = cw
		goto a
	}
	cx = m.G41
	if a7 != cx {
		goto d
	}
	cy = Fn732(m, d, c)
	a = m.M
	e = cy
	goto a
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = m.G41
	if a8 == cA {
		cB = Fn733(m, d, c)
		a = m.M
		e = cB
		goto a
	}
	cC = m.G32
	if a8 != cC {
		goto d
	}
	cD = Fn734(m, d, c)
	a = m.M
	e = cD
	goto a
an:
	cI = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	I = cI
	goto ao
ak:
	be = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 1169
	if be != 0 {
		f = bf
		goto b
	}
	N = g
	O = bf
	goto k
ai:
	if w&2 != 0 {
		goto aG
	}
	bg = y
aH:
	J = bg
	goto l
aG:
	bg = 0 - y
	goto aH
W:
	if 1073741823 < L {
		f = K
		goto b
	}
	bA = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	bB = 1170
	if bA != 0 {
		f = bB
		goto b
	}
	N = k
	O = bB
	goto k
T:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		r = d
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
	r = d
	goto z
U:
	cQ = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	l = cQ
	goto V
X:
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bm {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bm + 1
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bn + 1
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	z = am
	bq = 1
	br = b + 56
	ao = an
	goto Y
}
func Fn1669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cp, b, az, cq, aj, cr, K, aA, aB, cs, ct, cu, aC, q, cv, cw int32
	var ak, al, aD, aE, aF, aG, aH, L, aI, y, aJ, k, aK, aL, aM, aN int32
	var cx, cy, cz, cA, aO, aP, aQ, aR, aS, aT, aU, cB, am, cC, N, aV int32
	var aW, cD, cE, cF, aX, r, cG, aY, cH, aZ, cI, cJ, t, a0, a1, a2 int32
	var cK, cL, s, cM, cN, cO, cP, cQ, an, a3, a4, a5, a6, a7, a8, a9 int32
	var cR, ao, cS, z, cT, cU, c, O, ba, bb, bc, cV, cW, P, Q, bd int32
	var be, ap, aq, bf, bg, u, w, V, W, cX, cY, i, bh, bi, bj, bk int32
	var cZ, bl, c0, bm, c1, c2, x, bn, c3, c4, c5, c6, bo, c7, c8, bp int32
	var v, bq, br, c9, da, db, dc, bs, dd, de, bt, l, bu, bv, df, dg int32
	var dh, di, bw, bx, by, bz, bA, bB, bC, n, o, dj, dk, g, ar, dl int32
	var bD, bE, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, X, dx, as int32
	var Y, bF, j, dy, dz, h, at, dA, bG, bH, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, Z, dM, aa, au, bI, p, av, dN, dO, dP, bJ int32
	var dQ, dR, bK, bL, bM, bN, bO, R, bP, bQ, bR, bS, dS, dT, S, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, A, B, C, D, b3, b4, b5 int32
	var b6, b7, b8, T, ab, ac, ad, ae, b9, ca, E, F, G, H, U, cb int32
	var cc, cd, ce, af, ag, ah, ai, aw, ax, cf, cg, ch, ci, cj, d, e int32
	var f, ck, ay, I, J, cl, cm, cn, co int32
	cp = m.G0
	b = cp - 48
	m.G0 = b
	az = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	aj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aj, cr)
	a = m.M
	if K == 0 {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		q = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
	q = K
m:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = m.G28
	if cv == cw {
		goto S
	}
	aH = b + 20
	L = q
	aI = -2147483648
	y = 0
T:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = Fn1601(m, L, aH, aI)
	a = m.M
	if y == aJ {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if k == 0 {
		goto c
	}
	cx = m.G11
	if k == cx {
		goto o
	}
	cy = m.G12
	if k == cy {
		goto o
	}
	cz = m.G5
	if k != cz {
		goto U
	}
o:
	cA = m.G11
	aQ = base.B2i32(k == cA)
V:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aT = 0
	if aQ != 0 {
		aw = aT
		ax = aT
		goto q
	}
	aU = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[9])))
	cC = *(*int32)(unsafe.Add(a, uint32(am)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cB, am, cC)
	a = m.M
	if N == 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		r = N
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
	r = N
r:
	cG = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[10])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aZ == 0 {
		goto X
	}
	cI = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, r, aY)
	a = m.M
	t = cI
Y:
	if t != 0 {
		goto Z
	}
	b5 = r
	b6 = 0
	b7 = 86
aa:
	b8 = 0
	T = b5
	ab = b6
	ac = b8
	ad = b7
	ae = b8
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	if ae == 0 {
		d = ab
		e = ac
		f = ad
		goto a
	}
	E = ab
	F = 0
	G = ac
	H = ad
	U = ae
u:
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if F == 0 {
		d = E
		e = G
		f = H
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		d = E
		e = G
		f = H
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		d = E
		e = G
		f = H
		goto a
	}
	af = E
	ag = F
	ah = G
	ai = H
d:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = af
	e = ah
	f = ai
a:
	ck = m.G1
	Fn1578(m, ck+34209, f, ck+1875)
	a = m.M
	ay = 0
	I = d
	J = e
w:
	if I == 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cl {
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cm
	if cm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	if J == 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	m.G0 = b + 48
	return ay
x:
	cj = 0
	d = cj
	e = cj
	f = ci
	goto a
c:
	ci = 83
	goto x
R:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ab
	}
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aC = Fn1602(m, aj)
	a = m.M
	if aC == 0 {
		goto c
	}
	q = aC
	goto m
S:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aH = b + 16
	L = ak
	aI = 1
	y = al
	goto T
q:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		ay = cf
		I = aw
		J = ax
		goto w
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	ay = ch
	I = aw
	J = ax
	goto w
U:
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aO <= aP {
		aQ = aP
		goto V
	}
	b5 = k
	b6 = aO
	b7 = 83
	goto aa
z:
	ci = 86
	goto x
W:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ae
	}
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aW, cE)
	a = m.M
	if cF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aX = Fn1602(m, am)
	a = m.M
	if aX == 0 {
		goto z
	}
	r = aX
	goto r
X:
	cJ = m.Env.PyObject_GetAttr(m, r, aY)
	a = m.M
	t = cJ
	goto Y
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	a2 = 86
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[11])))
	s = m.Env.PyObject_RichCompare(m, t, cL, int32(5))
	a = m.M
	if s != 0 {
		goto af
	}
	b0 = t
	b1 = 0
	b2 = a2
ag:
	A = 0
	B = b0
	C = b1
	D = b2
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		d = A
		e = C
		f = D
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 == 0 {
		af = A
		ag = B
		ah = C
		ai = D
		goto d
	}
	d = A
	e = C
	f = D
	goto a
af:
	cM = m.G11
	if s == cM {
		goto B
	}
	cN = m.G12
	if s == cN {
		goto B
	}
	cO = m.G5
	if s != cO {
		goto ah
	}
B:
	cP = m.G11
	an = base.B2i32(s == cP)
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	a5 = 0
	if a5 <= an {
		goto aj
	}
	A = a5
	B = t
	C = 0
	D = a2
	goto g
ah:
	cQ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	an = cQ
	goto ai
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if an != 0 {
		goto ak
	}
	a8 = 0
	n = a8
	o = a8
al:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[12])))
	g = Fn1654(m, dk)
	a = m.M
	if g != 0 {
		goto am
	}
	d = n
	e = o
	f = 95
	goto a
ak:
	a9 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	ao = 0
	cS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[14])))
	z = Fn1575(m, cS, b+16, 1, ao, ao)
	a = m.M
	if z == 0 {
		d = ao
		e = 0
		f = 87
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[13])))
	c = Fn1576(m, z, cU)
	a = m.M
	if c == 0 {
		b0 = z
		b1 = 0
		b2 = 87
		goto ag
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	if O == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
an:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G28
	if cV == cW {
		goto ao
	}
	u = 0
	w = c
	V = b + 20
	W = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY
	i = Fn1601(m, w, V, W)
	a = m.M
	if u == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if i != 0 {
		goto ap
	}
	d = c
	e = 0
	f = 89
	goto a
ao:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = be + 1
ar:
	ap = 2
	aq = b + 16
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		u = Q
		w = P
		V = aq
		W = ap
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		u = Q
		w = P
		V = aq
		W = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = Q
	w = P
	V = aq
	W = ap
	goto i
ap:
	cZ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[16])))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bm == 0 {
		goto as
	}
	c1 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, i, bl)
	a = m.M
	x = c1
at:
	bn = 90
	if x == 0 {
		d = c
		e = i
		f = bn
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[17])))
	c5 = m.Env.PyObject_GetOptionalAttr(m, x, c4, b+16)
	a = m.M
	if c5 != 0 {
		goto au
	}
	c6 = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bo {
		goto av
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = bo + 1
av:
	c8 = m.G5
	v = c8
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[18])))
	db = m.Env.PyObject_GetOptionalAttr(m, v, da, b+16)
	a = m.M
	if db != 0 {
		goto ax
	}
	dc = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bs {
		goto ay
	}
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(dd))) = bs + 1
ay:
	de = m.G12
	l = de
az:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	df = m.G11
	if l == df {
		goto I
	}
	dg = m.G12
	if l == dg {
		goto I
	}
	dh = m.G5
	if l != dh {
		goto aA
	}
I:
	di = m.G11
	bA = base.B2i32(l == di)
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bA != 0 {
		aw = c
		ax = i
		goto q
	}
	n = c
	o = i
	goto al
as:
	c2 = m.Env.PyObject_GetAttr(m, i, bl)
	a = m.M
	x = c2
	goto at
au:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp != 0 {
		v = bp
		goto aw
	}
	A = c
	B = x
	C = i
	D = 90
	goto g
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		d = c
		e = i
		f = bn
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	bz = 90
	if by != 0 {
		d = c
		e = i
		f = bz
		goto a
	}
	af = c
	ag = v
	ah = i
	ai = bz
	goto d
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bt == 0 {
		goto aC
	}
	l = bt
	goto az
aA:
	bw = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bw {
		bA = bw
		goto aB
	}
	A = c
	B = l
	C = i
	D = 90
	goto g
am:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G10
	if ar != dl {
		goto aD
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD <= 1073741823 {
		goto aE
	}
	j = g
k:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[19])))
	h = Fn1654(m, dz)
	a = m.M
	if h != 0 {
		goto aF
	}
	E = n
	F = 0
	G = o
	H = 96
	U = j
	goto u
K:
	if 1073741823 < as {
		j = Y
		goto k
	}
	bF = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		j = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = Y
	goto k
aD:
	dm = m.G26
	if ar != dm {
		goto aG
	}
	dn = m.G26
	do = *(*int32)(unsafe.Add(a, uint32(dn)+44))
	dp = m.T0[do].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	X = dp
L:
	if X != 0 {
		goto aH
	}
	T = g
	ab = n
	ac = o
	ad = 95
	ae = 0
	goto s
aE:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	as = bE
	Y = g
	goto K
aG:
	dq = m.G27
	if ar == dq {
		dr = m.G27
		ds = *(*int32)(unsafe.Add(a, uint32(dr)+44))
		dt = m.T0[ds].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		X = dt
		goto L
	}
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[20])))
	dw = m.Env.PyObject_Format(m, g, dv)
	a = m.M
	X = dw
	goto L
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	as = dx
	Y = X
	goto K
aF:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G10
	if at != dA {
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG <= 1073741823 {
		goto aJ
	}
	p = h
l:
	av = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bL = 25
	bM = 31
	bN = 2
	bO = 7
	R = Fn1661(m, b+16, 5, dQ+dR+195, bK<<(uint(bL)%32)>>(uint(bM)%32)+int32(uint32(bK)>>(uint(bN)%32))&bO|(bJ<<(uint(bL)%32)>>(uint(bM)%32)+int32(uint32(bJ)>>(uint(bN)%32))&bO))
	a = m.M
	if R != 0 {
		goto aK
	}
	E = n
	F = p
	G = o
	H = 95
	U = j
	goto u
M:
	if 1073741823 < au {
		p = aa
		goto l
	}
	bI = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		p = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aa
	goto l
aI:
	dB = m.G26
	if at != dB {
		goto aL
	}
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	dE = m.T0[dD].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	Z = dE
N:
	if Z != 0 {
		goto aM
	}
	T = h
	ab = n
	ac = o
	ad = 96
	ae = j
	goto s
aJ:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	aa = h
	au = bH
	goto M
aL:
	dF = m.G27
	if at == dF {
		dG = m.G27
		dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
		dI = m.T0[dH].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		Z = dI
		goto N
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[20])))
	dL = m.Env.PyObject_Format(m, h, dK)
	a = m.M
	Z = dL
	goto N
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = Z
	au = dM
	goto M
aK:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	S = Fn1601(m, dT, b+12, -2147483647)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bV = 94
	if S == 0 {
		d = n
		e = o
		f = bV
		goto a
	}
	bW = 0
	Fn1611(m, S, bW, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		d = n
		e = o
		f = bV
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	bZ = 94
	if bY == 0 {
		af = n
		ag = S
		ah = o
		ai = bZ
		goto d
	}
	d = n
	e = o
	f = bZ
	goto a
}
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bO, b, bP, L, N, W, bQ, bR, p, y, bS, bT, bU, z, X int32
	var c, bV, Y, bW, Z, bX, A, bY, bZ, b0, aa, ab, b1, e, B, b2 int32
	var b3, b4, b5, ac, ad, ae, af, b6, C, b7, ag, b8, b9, g, ah, ai int32
	var aj, ca, cb, D, ak, O, al, am, an, ao, ap, aq, ar, as, cc, at int32
	var cd, ce, h, au, av, aw, cf, cg, E, ax, P, ay, az, aA, aB, aC int32
	var aD, aE, ch, ci, d, aF, aG, aH, cj, Q, ck, t, aI, aJ, cl, cm int32
	var cn, aK, i, co, aL, cp, aM, cq, cr, j, F, aN, cs, aO, ct, aP int32
	var cu, cv, q, cw, cx, R, S, aQ, aR, aS, aT, u, r, aU, aV, aW int32
	var G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cy, a6, cz, a7, cA, cB int32
	var s, cC, cD, H, a8, a9, ba, bb, bc, bd, be, cE, bf, cF, bg, cG int32
	var cH, f, cI, bh, cJ, bi, cK, cL, bj, cM, bk, cN, bl, cO, cP, cQ int32
	var cR, bm, bn, bo, cS, cT, I, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, l, bz, T, U, bA, bB, J, bC, bD, bE, n, o, bF, bG, v int32
	var w, bH, bI, bJ, bK, k, K, bL, bM, bN, x int32
	var cU int64
	_, _ = bU, b0
	V = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bP = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	if l3 == V {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 37017
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 89434
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, A+88888, b)
	a = m.M
c:
	bN = m.G1
	Fn2215(m, bN+36985, 505, bN+741)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
m:
	B = 513
	if e == 0 {
		l = B
		goto a
	}
	b2 = m.G11
	if e == b2 {
		goto n
	}
	b3 = m.G12
	if e == b3 {
		goto n
	}
	b4 = m.G5
	if e != b4 {
		goto K
	}
n:
	b5 = m.G11
	ad = base.B2i32(e == b5)
L:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ad != 0 {
		goto M
	}
	b7 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	if C == 0 {
		goto N
	}
	b8 = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = b8
O:
	ah = 514
	if g == 0 {
		l = ah
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
P:
	aj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	D = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto f
	}
	O = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		am = O
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto f
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if D == 0 {
		l = ah
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		k = aq
		goto d
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	k = as
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = k
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		x = k
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		x = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = k
	goto e
R:
	b1 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	e = b1
	goto m
S:
	if p == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
g:
	bV = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[25])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if Z == 0 {
		goto R
	}
	bX = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	e = bX
	goto m
k:
	if l2 != 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto g
l:
	bQ = m.G1
	bR = Fn2322(m, l3, l1+l2<<2, b+64, b+60, l2, L, bQ+37017)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR < 0 {
		goto S
	}
	if l2 != 0 {
		c = p
		goto g
	}
	if p != 0 {
		c = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 37017
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 89434
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, y+88888, b+32)
	a = m.M
	goto c
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
q:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if w == 0 {
		k = v
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		k = v
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		k = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = v
	goto d
s:
	v = 0
	w = bG
	goto q
b:
	bF = m.G1
	Fn2215(m, bF+36985, n, bF+741)
	a = m.M
	bG = o
	goto s
h:
	n = 524
	o = 0
	goto b
t:
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bE = m.G1
	Fn2215(m, bE+36985, bB, bE+741)
	a = m.M
	bG = 0
	goto s
V:
	T = 524
	U = 0
	if 1073741823 < F {
		n = T
		o = U
		goto b
	}
	bA = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		n = T
		o = U
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = T
	o = U
	goto b
a:
	bz = m.G1
	Fn2215(m, bz+36985, l, bz+741)
	a = m.M
	k = 0
	goto d
W:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		l = B
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		l = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = B
	goto a
K:
	ac = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ac < 0 {
		goto W
	}
	ad = ac
	goto L
M:
	cc = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[26])))
	if C == 0 {
		goto X
	}
	cd = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	h = cd
Y:
	au = 518
	if h == 0 {
		l = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
Z:
	aw = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto i
	}
	P = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		az = P
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto i
	}
	az = ay
aa:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if E == 0 {
		l = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ab:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d != 0 {
		goto ac
	}
	l = 521
	goto a
N:
	b9 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = b9
	goto O
X:
	ce = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	h = ce
	goto Y
ac:
	aH = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[33])))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, Q, ck)
	a = m.M
	if t == 0 {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		i = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aI + 1
	i = t
x:
	co = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[35])))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aM == 0 {
		goto ae
	}
	cq = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	j = cq
af:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto V
	}
	if 1073741823 < F {
		goto y
	}
	aN = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[26])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aP == 0 {
		goto ag
	}
	cu = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	q = cu
ah:
	if q != 0 {
		goto ai
	}
	bB = 524
	J = j
	goto t
ad:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aj
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aJ, cm)
	a = m.M
	if cn == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aK = Fn2218(m, Q)
	a = m.M
	if aK == 0 {
		goto h
	}
	i = aK
	goto x
ae:
	cr = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	j = cr
	goto af
ag:
	cv = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	q = cv
	goto ah
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = m.G28
	if cw == cx {
		goto ak
	}
	u = j
	r = 0
	aU = b + 68
	aV = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aW = 0
	G = Fn2205(m, u, aU, aV, aW)
	a = m.M
	if r == aW {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if G == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
am:
	cy = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[36])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a7 == 0 {
		goto an
	}
	cA = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	s = cA
ao:
	if s != 0 {
		goto ap
	}
	bB = 527
	J = d
	goto t
ak:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	u = R
	r = S
	aU = b + 64
	aV = 3
	goto al
an:
	cB = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	s = cB
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	H = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bc = 0
	if H == 0 {
		n = 527
		o = bc
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	cE = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[26])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bg == 0 {
		goto as
	}
	cG = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	f = cG
at:
	if f != 0 {
		goto au
	}
	n = 530
	o = bc
	goto b
as:
	cH = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	f = cH
	goto at
au:
	cI = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[26])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if bi == 0 {
		goto av
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, d)
	a = m.M
	bj = cK
aw:
	if 0 <= bj {
		goto ax
	}
	n = 531
	o = f
	goto b
av:
	cL = m.Env.PyObject_SetAttr(m, c, bh, d)
	a = m.M
	bj = cL
	goto aw
ax:
	cM = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[25])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bl == 0 {
		goto ay
	}
	cO = m.G12
	cP = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, cO)
	a = m.M
	bm = cP
az:
	if 0 <= bm {
		goto aA
	}
	n = 534
	o = f
	goto b
ay:
	cQ = m.G12
	cR = m.Env.PyObject_SetAttr(m, c, bk, cQ)
	a = m.M
	bm = cR
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + 1
aB:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	I = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483647), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if I == 0 {
		n = 537
		o = f
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		bw = bt
		goto aC
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	bw = bv
aC:
	v = bw
	w = f
	goto q
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cj, b, ck, ah, ai, ax, cl, ay, cm, r, U, cn, co, cp, V int32
	var az, g, aA, aB, cq, aj, cr, x, aC, W, cs, ct, cu, aD, aE, aF int32
	var cv, cw, cx, aG, i, cy, aH, cz, aI, cA, cB, j, aJ, aK, aL, cC int32
	var cD, ak, al, aM, aN, aO, aP, y, u, aQ, aR, aS, d, aT, aU, aV int32
	var aW, aX, aY, aZ, cE, am, cF, z, a0, a1, cG, cH, cI, a2, k, cJ int32
	var a3, cK, a4, cL, cM, l, a5, a6, cN, a7, cO, a8, cP, cQ, f, a9 int32
	var ba, bb, cR, an, cS, A, bc, bd, cT, cU, cV, be, n, cW, bf, cX int32
	var bg, cY, cZ, o, ao, bh, bi, c0, bj, c1, bk, c2, c3, c, bl, bm int32
	var c4, c5, c6, c7, bn, bo, bp, bq, br, bs, s, bt, c8, ap, bu, c9 int32
	var da, h, bv, v, bw, bx, by, bz, bA, db, aq, dc, B, bB, bC, dd int32
	var de, df, bD, p, dg, bE, dh, bF, di, dj, e, ar, bG, bH, bI, bJ int32
	var dk, dl, C, bK, bL, dm, dn, bM, bN, bO, bP, bQ, bR, bS, bT, as int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, D, w, X, Y, Z, aa, b2, b3 int32
	var b4, b5, E, F, G, H, I, b6, b7, J, K, L, N, ab, ac, ad int32
	var ae, b8, b9, O, P, af, ca, at, Q, R, S, cb, cc, au, av, cd int32
	var q, t, ce, cf, ag, cg, ch, ci, T int32
	var do int64
	_, _ = cp, cu
	aw = 0
	cj = m.G0
	b = cj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ck = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	if l3 == aw {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto a
	}
	if ah == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 49451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 89434
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, W+88888, b)
	a = m.M
a:
	ci = m.G1
	Fn3477(m, ci+49444, 865, ci+1979)
	a = m.M
	T = 0
d:
	m.G0 = b + 64
	return T
b:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag == 0 {
		T = q
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		T = q
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		T = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = q
	goto d
f:
	cd = m.G1
	Fn3477(m, cd+49444, au, cd+1979)
	a = m.M
	q = 0
	t = av
	goto b
g:
	au = 879
	av = g
	goto f
h:
	cy = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[41])))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aI == 0 {
		goto V
	}
	cA = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	j = cA
W:
	if j != 0 {
		goto X
	}
	aJ = 0
	E = i
	F = aJ
	G = g
	H = aJ
	I = 879
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b6 {
		J = F
		K = G
		L = H
		N = I
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b7
	if b7 != 0 {
		J = F
		K = G
		L = H
		N = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	J = F
	K = G
	L = H
	N = I
i:
	if J == 0 {
		O = K
		P = L
		af = N
		goto j
	}
	ab = J
	ac = K
	ad = L
	ae = N
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		O = ac
		P = ad
		af = ae
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		O = ac
		P = ad
		af = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = ac
	P = ad
	af = ae
j:
	ca = m.G1
	Fn3477(m, ca+49444, af, ca+1979)
	a = m.M
	at = 0
	if P == at {
		q = at
		t = O
		goto b
	}
	Q = at
	R = O
	S = P
t:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		q = Q
		t = R
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		q = Q
		t = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	q = Q
	t = R
	goto b
Z:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aa
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aF, cw)
	a = m.M
	if cx == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aG = Fn3501(m, aj)
	a = m.M
	if aG == 0 {
		goto g
	}
	i = aG
	goto h
ab:
	if r == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
ac:
	aB = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	aj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[40])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aj, cr)
	a = m.M
	if x == 0 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		i = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	i = x
	goto h
p:
	if l2 != 1 {
		goto U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	g = V
	goto k
q:
	cl = m.G1
	ay = 0
	cm = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, ah, cl+49451, ay)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cm < ay {
		goto ab
	}
	if l2 != 0 {
		g = r
		goto k
	}
	if r != 0 {
		g = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 49451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 89434
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, U+88888, b+32)
	a = m.M
	goto a
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	goto q
V:
	cB = m.Env.PyObject_GetAttr(m, i, aH)
	a = m.M
	j = cB
	goto W
X:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = m.G28
	if cC == cD {
		goto af
	}
	y = j
	u = 0
	aQ = b + 60
	aR = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aS = 0
	d = Fn3502(m, y, aQ, aR, aS)
	a = m.M
	if u == aS {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if d == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cE, am, cF)
	a = m.M
	if z == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		k = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
	k = z
x:
	cJ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[42])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a4 == 0 {
		goto ai
	}
	cL = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	l = cL
aj:
	if l == 0 {
		as = k
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	cN = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[43])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a8 == 0 {
		goto ak
	}
	cP = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	f = cP
al:
	if f != 0 {
		goto am
	}
	ab = l
	ac = d
	ad = 0
	ae = 880
	goto Y
af:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	y = ak
	u = al
	aQ = b + 56
	aR = 2
	goto ag
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, a1, cH)
	a = m.M
	if cI != 0 {
		goto ap
	}
	au = 880
	av = d
	goto f
A:
	a2 = Fn3501(m, am)
	a = m.M
	if a2 != 0 {
		k = a2
		goto x
	}
	au = 880
	av = d
	goto f
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	cM = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	l = cM
	goto aj
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if w == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if X == 0 {
		J = Y
		K = d
		L = Z
		N = aa
		goto i
	}
	E = X
	F = Y
	G = d
	H = Z
	I = aa
	goto s
C:
	b1 = 0
	D = bX
	w = b1
	X = bY
	Y = bZ
	Z = b1
	aa = b0
	goto n
D:
	bX = bU
	bY = bV
	bZ = 0
	b0 = bW
	goto C
m:
	bU = as
	bV = 0
	bW = 880
	goto D
ak:
	cQ = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	f = cQ
	goto al
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bb = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[39])))
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[40])))
	cS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cR, an, cS)
	a = m.M
	if A == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		n = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc + 1
	n = A
F:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[42])))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ar
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, n, bf)
	a = m.M
	o = cY
as:
	ao = 880
	if o != 0 {
		goto at
	}
	bp = n
	bq = 0
au:
	br = 0
	D = f
	w = bp
	X = bq
	Y = br
	Z = br
	aa = ao
	goto n
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto av
	}
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bd, cU)
	a = m.M
	if cV == 0 {
		as = f
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	be = Fn3501(m, an)
	a = m.M
	if be == 0 {
		as = f
		goto m
	}
	n = be
	goto F
ar:
	cZ = m.Env.PyObject_GetAttr(m, n, bf)
	a = m.M
	o = cZ
	goto as
G:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs != 0 {
		goto aw
	}
	if 1073741823 < s {
		goto H
	}
	bt = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	c8 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[44])))
	bu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bu {
		h = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bu + 1
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[44])))
	h = da
c:
	bv = 0
	v = Fn3640(m, f, h, bv)
	a = m.M
	if v != 0 {
		goto ax
	}
	bX = f
	bY = bv
	bZ = h
	b0 = ao
	goto C
at:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	c0 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[45])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bk == 0 {
		goto ay
	}
	c2 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, o, bj)
	a = m.M
	c = c2
az:
	if c == 0 {
		bU = f
		bV = o
		bW = ao
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	c4 = m.G11
	if c == c4 {
		goto K
	}
	c5 = m.G12
	if c == c5 {
		goto K
	}
	c6 = m.G5
	if c != c6 {
		goto aA
	}
K:
	c7 = m.G11
	bs = base.B2i32(c == c7)
	goto G
ay:
	c3 = m.Env.PyObject_GetAttr(m, o, bj)
	a = m.M
	c = c3
	goto az
aA:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bn <= bo {
		bs = bo
		goto G
	}
	bp = c
	bq = bn
	goto au
aw:
	if 1073741823 < s {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = c
	goto c
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bA = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[39])))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[40])))
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, db, aq, dc)
	a = m.M
	if B == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		p = B
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bB + 1
	p = B
N:
	dg = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[42])))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bF == 0 {
		goto aC
	}
	di = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, p, bE)
	a = m.M
	e = di
aD:
	if e != 0 {
		goto aE
	}
	ar = 0
	D = p
	w = ar
	X = ar
	Y = ar
	Z = v
	aa = 881
	goto n
e:
	bT = m.G1
	Fn3477(m, bT+49444, 881, bT+1979)
	a = m.M
	Q = 0
	R = d
	S = v
	goto t
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aF
	}
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bC, de)
	a = m.M
	if df == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bD = Fn3501(m, aq)
	a = m.M
	if bD == 0 {
		goto e
	}
	p = bD
	goto N
aC:
	dj = m.Env.PyObject_GetAttr(m, p, bE)
	a = m.M
	e = dj
	goto aD
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	C = m.Env.PyObject_VectorcallMethod(m, dl, b+56, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if C == 0 {
		E = e
		F = e
		G = d
		H = v
		I = 881
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bM = m.Env.PyObject_VectorcallMethod(m, dn, b+56, int32(-2147483646), int32(0))
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if bM != 0 {
		Q = bM
		R = d
		S = v
		goto t
	}
	goto e
	goto e
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, b, ae, cg, af, ag, aH, ah, aI, ai, aJ, aj, aK, ch, aL, ci int32
	var aM, cj, aN, ck, aO, H, aP, cl, I, aQ, J, cm, ak, cn, al, K int32
	var aR, aS, L, aT, am, an, ao, aU, ap, aV, co, aW, cp, aX, aq, cq int32
	var N, aY, x, cr, aZ, a0, cs, ct, cu, j, o, s, cv, a1, cw, cx int32
	var a2, a3, cy, a4, cz, a5, cA, c, ar, cB, cC, as, cD, cE, cF, cG int32
	var cH, t, at, au, a6, cI, cJ, y, a7, a8, O, a9, ba, av, bb, aw int32
	var cK, P, cL, cM, bc, cN, cO, z, Q, bd, be, ax, bf, cP, cQ, bg int32
	var bh, bi, R, cR, bj, bk, ay, g, S, p, h, cS, cT, bl, cU, az int32
	var bm, aA, bn, aB, bo, aC, bp, bq, cV, cW, cX, br, bs, i, bt, bu int32
	var bv, bw, cY, aD, cZ, A, bx, by, c0, c1, c2, bz, q, c3, bA, bB int32
	var bC, bD, bE, bF, bG, bH, B, bI, bJ, c4, c5, bK, T, c6, c7, U int32
	var c8, c9, C, u, bL, bM, D, E, k, l, r, n, bN, bO, bP, bQ int32
	var aE, aF, aG, d, e, f, bR, v, w, F, bS, bT, bU, bV, V, bW int32
	var bX, W, bY, bZ, X, b0, b1, Y, b2, b3, b4, Z, da, db, dc, aa int32
	var b5, b6, ab, b7, b8, ac, b9, ca, ad, cb, cc, cd, G int32
	var ce, dd, de int64
	_, _, _ = cr, cu, dc
	cf = m.G0
	b = cf - 112
	m.G0 = b
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	ae = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	dd = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = de
	if l3 == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto h
	}
	if af == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 10051
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 18628
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aZ = x + 4318
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 2 {
		goto S
	}
	a0 = 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, x+88888, b)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	cd = m.G1
	Fn3477(m, cd+10044, 1171, cd+1979)
	a = m.M
	G = 0
d:
	m.G0 = b + 112
	return G
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b5 {
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	if b6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 10051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 18628
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Z+88888, b+32)
	a = m.M
	goto h
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
U:
	cw = m.G5
	if j != cw {
		c = j
		goto x
	}
	cx = m.G5
	a2 = 0
	a3 = m.Env.PyList_New(m, a2)
	a = m.M
	if a3 != 0 {
		goto V
	}
	d = a2
	e = 1181
	f = cx
a:
	bR = m.G1
	Fn3477(m, bR+10044, e, bR+1979)
	a = m.M
	v = 0
	w = d
	F = f
y:
	if w == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		G = v
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		G = v
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		G = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	G = v
	goto d
r:
	al = 0
	switch l2 + -2 {
	case 0:
		am = al
		an = al
		goto A
	case 1:
		aS = al
		goto B
	case 2:
		goto W
	default:
		goto P
	}
s:
	ch = m.G1
	aL = 0
	ci = Fn3620(m, l3, l1+l2<<2, b+64, b+96, l2, af, ch+10051, aL)
	a = m.M
	if ci < aL {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		H = aM
		goto X
	}
	cj = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aN {
		goto Y
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = aN + 1
Y:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	H = aO
X:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP != 0 {
		J = aP
		goto Z
	}
	cl = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	J = I
Z:
	if 1 < uint32(l2) {
		j = H
		o = J
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cm == 0 {
		b4 = l2
		goto w
	}
	ak = l2 + 1
	if ak == 2 {
		j = H
		o = J
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+96+ak<<2)))
	if cn == 0 {
		b4 = ak
		goto w
	}
	j = H
	o = J
	goto b
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	goto s
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	goto t
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	goto u
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto v
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	if am != 0 {
		aq = am
		goto ah
	}
	co = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aW {
		goto ai
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aW + 1
ai:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aq = aX
ah:
	if an != 0 {
		j = aq
		o = an
		goto b
	}
	cq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	j = aq
	o = N
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	am = L
	an = aS
	goto A
W:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aR + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	aS = K
	goto B
Q:
	aZ = x + 5029
	goto R
S:
	a0 = 2
	goto T
x:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	if cB != 0 {
		goto am
	}
	cC = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[51])))
	cD = m.G5
	if as == cD {
		goto an
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	cF = m.G10
	if ar == cF {
		goto C
	}
	if cE&268435456 == 0 {
		goto C
	}
an:
	cG = m.Env.PyNumber_Remainder(m, as, s)
	a = m.M
	t = cG
ao:
	at = 1183
	au = 0
	if t == au {
		d = au
		e = at
		f = c
		goto a
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	y = Fn3502(m, cJ, b+68, -2147483647, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if y == 0 {
		d = au
		e = at
		f = c
		goto a
	}
	O = 0
	Fn3531(m, y, O, O, O)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		d = O
		e = at
		f = c
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	av = 0
	bb = 1183
	if ba == av {
		aE = y
		aF = av
		aG = bb
		goto p
	}
	d = av
	e = bb
	f = c
	goto a
V:
	cy = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a4 {
		goto E
	}
	cz = m.G5
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = a5
	if a5 != 0 {
		goto E
	}
	cA = m.G5
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
E:
	c = a3
	goto x
p:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	d = aF
	e = aG
	f = c
	goto a
am:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if cK&6 != 0 {
		goto ap
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	bc = 1185
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	z = Fn3502(m, cO, b+68, -2147483647, P)
	a = m.M
	if z == P {
		d = P
		e = bc
		f = c
		goto a
	}
	Q = 0
	Fn3531(m, z, Q, Q, Q)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		d = Q
		e = bc
		f = c
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	ax = 0
	bf = 1185
	if be == ax {
		aE = z
		aF = ax
		aG = bf
		goto p
	}
	d = ax
	e = bf
	f = c
	goto a
C:
	cH = m.Env.PyUnicode_Format(m, as, s)
	a = m.M
	t = cH
	goto ao
ap:
	cP = m.G20
	if aw == cP {
		goto aq
	}
	cQ = m.G21
	if aw != cQ {
		goto ar
	}
aq:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		ay = bg
		g = c
		S = bg
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
	bi = 0
	ay = bi
	g = c
	S = bi
F:
	p = ay
	h = 0
as:
	if S != 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = m.G20
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cS != cT {
		goto au
	}
	if bl <= p {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(cU+p<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(az)))
	if bm < 1073741824 {
		aB = az
		bo = bm
		goto G
	}
	aC = az
H:
	bH = p + 1
	B = aC
av:
	if h == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+87)))
	if c5&6 == 0 {
		goto aw
	}
	bK = m.Env.PyObject_Size(m, B)
	a = m.M
	if bK == 2 {
		p = bH
		h = B
		goto as
	}
	if bK == -1 {
		goto ax
	}
aw:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	U = 1188
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	C = Fn3502(m, c9, b+68, -2147483647, T)
	a = m.M
	if C == T {
		D = T
		E = U
		goto f
	}
	u = 0
	Fn3531(m, C, u, u, u)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		D = u
		E = U
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		D = u
		E = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	D = u
	E = U
f:
	k = D
	l = B
	r = g
	n = E
g:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if k == 0 {
		d = l
		e = n
		f = c
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		d = l
		e = n
		f = c
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		d = l
		e = n
		f = c
		goto a
	}
	aE = k
	aF = l
	aG = n
	goto p
ar:
	R = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if R == 0 {
		d = 0
		e = 1186
		f = c
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	if bj != 0 {
		ay = -1
		g = R
		S = bj
		goto F
	}
	bk = 0
	k = bk
	l = bk
	r = R
	n = 1186
	goto g
ax:
	D = 0
	E = 1187
	goto f
e:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	i = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if i != 0 {
		goto ay
	}
	d = h
	e = 1190
	f = c
	goto a
at:
	bp = m.T0[S].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bp != 0 {
		bH = p
		B = bp
		goto av
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto e
	}
	cV = m.G37
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn3521(m, bq, cW)
	a = m.M
	if cX != 0 {
		goto az
	}
	k = 0
	l = h
	r = g
	n = 1186
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo + 1
	aC = aB
	goto H
au:
	if bl <= p {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+16+p<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bn {
		aC = aA
		goto H
	}
	aB = aA
	bo = bn
	goto G
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = o
	bw = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[39])))
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[54])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aD, cZ)
	a = m.M
	if A == 0 {
		goto aD
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		q = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bx + 1
	q = A
K:
	c3 = m.Env.PyObject_SetItem(m, q, cv, i)
	a = m.M
	if 0 <= c3 {
		goto aE
	}
	k = q
	l = h
	r = i
	n = 1190
	goto g
L:
	k = 0
	l = h
	r = i
	n = 1190
	goto g
aD:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aF
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, by, c1)
	a = m.M
	if c2 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bz = Fn3501(m, aD)
	a = m.M
	if bz == 0 {
		goto L
	}
	q = bz
	goto K
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		v = bE
		w = h
		F = c
		goto y
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	v = bG
	w = h
	F = c
	goto y
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, aK, cy, K, aL, ae, aM, af, aN, ag, cz, cA, ah, aO, ai int32
	var aP, L, cB, cC, cD, aj, cE, cF, aQ, ak, al, aR, cG, aS, aT, am int32
	var v, w, cH, cI, cJ, cK, aU, x, aV, an, aW, cL, cM, i, aX, aY int32
	var aZ, a0, cN, cO, C, a1, ao, a2, a3, a4, a5, cP, a6, cQ, a7, cR int32
	var cS, g, a8, ap, a9, cT, cU, ba, bb, bc, bd, N, be, cV, bf, cW int32
	var O, P, aq, Q, bg, R, c, D, bh, s, e, f, cX, cY, bi, cZ int32
	var ar, bj, as, bk, at, bl, au, bm, bn, c0, c1, c2, bo, bp, bq, br int32
	var bs, bt, bu, d, bv, c3, c4, bw, bx, S, by, c5, bz, av, bA, bB int32
	var E, c6, c7, c8, c9, bC, bD, da, db, dc, T, bE, aw, bF, bG, ax int32
	var bH, F, G, bI, bJ, h, bK, bL, dd, ay, k, H, de, df, bM, bN int32
	var bO, bP, bQ, j, l, bR, bS, bT, bU, bV, dg, bW, dh, bX, di, bY int32
	var dj, dk, bZ, b0, b1, dl, b2, b3, dm, dn, do, az, U, V, aA, b4 int32
	var b5, y, q, z, A, b6, b7, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var W, B, t, X, Y, u, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var n, o, p, ci, cj, ck, cl, cm, cn, r, Z, co, cp, aa, cq, cr int32
	var I, ab, dp, dq, dr, ac, cs, ct, ad, cu, cv, cw, J int32
	var ds int64
	_, _, _, _, _ = cD, c9, dc, do, dr
	cx = m.G0
	b = cx - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	ds = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	if l3 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto u
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto v
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 18628
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, L+88888, b+48)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	cw = m.G1
	Fn4649(m, cw+71476, 575, cw+1526)
	a = m.M
	J = 0
f:
	m.G0 = b + 128
	return J
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ac == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab + 18628
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ab+88888, b+80)
	a = m.M
	goto d
R:
	I = v + 2
	goto b
S:
	I = v + 3
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
T:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	i = m.Env.PyObject_VectorcallMethod(m, cM, b+104, int32(-2147483647), aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if i == 0 {
		goto U
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
V:
	a0 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	C = m.Env.PyObject_VectorcallMethod(m, cO, b+104, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto l
	}
	ao = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		a3 = ao
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2
W:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if C != 0 {
		goto X
	}
U:
	a5 = m.G1
	Fn4649(m, a5+71476, 576, a5+1526)
	a = m.M
	r = 0
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aa == 0 {
		J = r
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cq {
		J = r
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cr
	if cr != 0 {
		J = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	J = r
	goto f
x:
	aQ = (2 - l2) & 3
	if aQ == 0 {
		am = l2
		goto Y
	}
	ak = l2
	al = b + 120 + l2<<2
	aR = aQ
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if cG == 0 {
		I = ak
		goto b
	}
	aS = ak + 1
	aT = aR + -1
	if aT != 0 {
		ak = aS
		al = al + 4
		aR = aT
		goto Z
	}
	am = aS
Y:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = am
	w = b + 120 + am<<2
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if cH == 0 {
		I = v
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cI != 0 {
		goto ab
	}
	I = v + 1
	goto b
O:
	aj = 0
	cE = m.G1
	cF = Fn4767(m, l3, aL, b+104, aj, b+120, l2, K, cE+71509, aj)
	a = m.M
	if cF < aj {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto g
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	ag = 0
	cz = m.G1
	cA = Fn4767(m, l3, aL, b+104, ag, b+120, l2, K, cz+71509, ag)
	a = m.M
	if cA < ag {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
P:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	goto v
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cJ == 0 {
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cK == 0 {
		goto S
	}
	aU = v + 4
	if aU != 2 {
		v = aU
		w = w + 16
		goto aa
	}
	goto g
X:
	cP = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[60])))
	cQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a7 == 0 {
		goto ag
	}
	cR = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, an, a6)
	a = m.M
	g = cR
ah:
	if g != 0 {
		goto ai
	}
	a8 = m.G1
	Fn4649(m, a8+71476, 577, a8+1526)
	a = m.M
	ap = 0
	n = ap
	o = ap
	p = ap
c:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if o == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		r = n
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		r = n
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		r = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = n
	goto h
ag:
	cS = m.Env.PyObject_GetAttr(m, an, a6)
	a = m.M
	g = cS
	goto ah
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = m.G20
	if a9 == cT {
		goto aj
	}
	cU = m.G21
	if a9 != cU {
		goto ak
	}
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba <= 1073741823 {
		goto al
	}
	R = 0
	c = g
	D = 0
o:
	bh = 0
	s = R
	e = bh
	f = bh
am:
	if D != 0 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G20
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX != cY {
		goto ao
	}
	if bi <= s {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cZ+s<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bj < 1073741824 {
		at = ar
		bl = bj
		goto z
	}
	au = ar
A:
	bu = s + 1
	d = au
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = m.G21
	if bv == c3 {
		goto aq
	}
	c4 = m.G20
	if bv != c4 {
		goto ar
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bw != 2 {
		E = bw
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		bz = bx
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = by + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = c5
as:
	av = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if bA <= 1073741823 {
		bG = S
		ax = av
		bH = bA
		goto C
	}
	F = S
	G = av
D:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		j = F
		l = G
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ == 0 {
		bO = d
		bP = F
		bQ = G
		goto E
	}
	j = F
	l = G
j:
	if e == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bV = Fn4775(m, j, C)
	a = m.M
	if 0 <= bV {
		goto at
	}
	aB = 578
	aC = c
	aD = j
	aE = l
au:
	if aC == 0 {
		ce = aB
		cf = aD
		cg = aE
		goto av
	}
	aF = aB
	aG = aC
	aH = 0
	aI = aD
	aJ = aE
F:
	W = aF
	B = aG
	t = aH
	X = aI
	Y = aJ
	u = 0
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if t == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto s
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ce = W
	cf = X
	cg = Y
av:
	ch = m.G1
	Fn4649(m, ch+71476, ce, ch+1526)
	a = m.M
	n = 0
	o = cf
	p = cg
	goto c
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto H
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	aB = 577
	aC = y
	aD = z
	aE = A
	goto au
I:
	if 1073741823 < aq {
		R = O
		c = P
		D = Q
		goto o
	}
	bg = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		R = O
		c = P
		D = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = O
	c = P
	D = Q
	goto o
ak:
	bd = 0
	N = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if N != 0 {
		goto aw
	}
	be = 0
	y = be
	q = g
	z = bd
	A = be
	goto a
al:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	bc = 0
	O = bc
	P = g
	aq = bb
	Q = bc
	goto I
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cV)+112))
	if bf == 0 {
		y = N
		q = g
		z = bd
		A = 0
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	O = -1
	P = N
	aq = cW
	Q = bf
	goto I
ax:
	aF = 577
	aG = c
	aH = az
	aI = e
	aJ = f
	goto F
J:
	aA = 577
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		W = aA
		B = c
		t = U
		X = e
		Y = f
		u = V
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		W = aA
		B = c
		t = U
		X = e
		Y = f
		u = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	W = aA
	B = c
	t = U
	X = e
	Y = f
	u = V
	goto r
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dl = Fn4776(m)
	a = m.M
	if dl != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	b2 = m.G1
	if k != 0 {
		goto az
	}
	b3 = 18628
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2 + b3
	dm = m.G38
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, b2+37992, b+32)
	a = m.M
ay:
	az = 0
	if k == az {
		goto ax
	}
	U = az
	V = 0
	goto J
aB:
	dg = m.G11
	bW = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bW {
		goto aC
	}
	dh = m.G11
	*(*int32)(unsafe.Add(a, uint32(dh))) = bW + 1
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	di = m.G11
	if 1073741823 < bX {
		n = di
		o = j
		p = l
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	dj = m.G11
	if bY != 0 {
		n = dj
		o = j
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dk = m.G11
	n = dk
	o = j
	p = l
	goto c
i:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bq = m.G12
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		bt = bq
		goto aD
	}
	bs = m.G12
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	bt = bs
aD:
	n = bt
	o = e
	p = f
	goto c
an:
	bm = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bm != 0 {
		bu = s
		d = bm
		goto ap
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto i
	}
	c0 = m.G37
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn4684(m, bn, c1)
	a = m.M
	if c2 != 0 {
		goto aE
	}
	aF = 577
	aG = c
	aH = 0
	aI = e
	aJ = f
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(at))) = bl + 1
	au = at
	goto A
ao:
	if bi <= s {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bk {
		au = as
		goto A
	}
	at = as
	bl = bk
	goto z
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
E:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	j = bP
	l = bQ
	goto j
ar:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		y = c
		q = d
		z = e
		A = f
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dd)+112))
	k = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bZ = 0
	goto K
C:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
	F = bG
	G = ax
	goto D
aG:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bE + 1
aH:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bF {
		F = T
		G = aw
		goto D
	}
	bG = T
	ax = aw
	bH = bF
	goto C
B:
	if E < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c6 = m.G1
	c7 = m.G38
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, c6+88972, b)
	a = m.M
	y = c
	q = d
	z = e
	A = f
	goto a
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB == 2 {
		goto aG
	}
	E = bB
	goto B
aI:
	if E < 0 {
		y = c
		q = d
		z = e
		A = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	bC = m.G1
	if E == 1 {
		goto aJ
	}
	bD = 18628
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC + bD
	da = m.G38
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, bC+37992, b+16)
	a = m.M
	y = c
	q = d
	z = e
	A = f
	goto a
aJ:
	bD = 89434
	goto aK
aF:
	H = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if H == 0 {
		bZ = 1
		goto K
	}
	de = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	df = Fn4773(m, de, 2)
	a = m.M
	if !(0 <= df) {
		U = H
		V = h
		goto J
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		j = k
		l = H
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		j = k
		l = H
		goto j
	}
	bO = h
	bP = k
	bQ = H
	goto E
at:
	if bV == 0 {
		s = bu
		e = j
		f = l
		goto am
	}
	goto aB
az:
	b3 = 89434
	goto aA
}
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bR, b, as, G, at, Z, au, aa, av, ab, aw, ac, bS, bT, ad int32
	var ax, ae, ay, af, az, H, bU, bV, bW, ag, bX, bY, aA, aB, ah, ai int32
	var bZ, aj, ak, n, o, b0, b1, b2, b3, aC, b4, I, J, c, b5, b6 int32
	var b7, aD, aE, K, aF, aG, aH, b8, al, b9, z, aI, aJ, ca, cb, cc int32
	var aK, f, cd, aL, ce, aM, cf, cg, i, L, aN, ch, ci, am, an, aO int32
	var aP, aQ, aR, p, A, aS, aT, aU, j, aV, aW, aX, aY, ao, q, B int32
	var d, aZ, a0, a1, a2, a3, a4, a5, cj, ck, cl, cm, e, a6, a7, cn int32
	var co, C, a8, a9, cp, cq, r, ba, bb, bc, bd, be, bf, cr, bg, bh int32
	var cs, ct, s, cu, cv, t, bi, bj, bk, cw, bl, bm, bn, bo, N, cx int32
	var cy, ap, O, bp, aq, bq, l, br, P, Q, bs, bt, R, bu, u, v int32
	var w, D, bv, bw, bx, by, g, h, bz, x, y, bA, bB, bC, bD, k int32
	var S, bE, bF, T, bG, bH, U, bI, bJ, E, V, cz, cA, cB, W, bK int32
	var bL, X, bM, bN, Y, bO, bP, bQ, F int32
	var cC, cD int64
	_, _ = bW, cB
	ar = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ar {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto s
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 14119
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 18628
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, H+88888, b)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	bQ = m.G1
	Fn6328(m, bQ+14101, 93, bQ+2057)
	a = m.M
	F = 0
h:
	m.G0 = b + 96
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 14119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 18628
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, V+88888, b+32)
	a = m.M
	goto f
R:
	E = o + 2
	goto c
S:
	E = o + 3
	goto c
T:
	E = l2 + ai
	goto c
i:
	b4 = m.G11
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b4 == c {
		goto v
	}
	b5 = m.G12
	if c == b5 {
		goto v
	}
	b6 = m.G5
	if c != b6 {
		goto U
	}
v:
	b7 = m.G11
	aE = base.B2i32(c == b7)
V:
	if aE != 0 {
		goto W
	}
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto X
	}
	l = 99
b:
	br = m.G1
	Fn6328(m, br+14101, l, br+2057)
	a = m.M
	k = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		F = k
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		F = k
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		F = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	F = k
	goto h
w:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ak = l2
		goto Y
	}
	ah = b + 80 + l2<<2
	ai = 0
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bZ == 0 {
		goto T
	}
	aj = ai + 1
	if aB^aj != 3 {
		ah = ah + 4
		ai = aj
		goto Z
	}
	ak = l2 + aj
Y:
	if uint32(l2) < 3 {
		goto i
	}
	n = b + 80 + ak<<2
	o = ak
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b0 == 0 {
		E = o
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b1 != 0 {
		goto ab
	}
	E = o + 1
	goto c
O:
	ag = 0
	bX = m.G1
	bY = Fn6525(m, l3, at, b+64, ag, b+80, l2, G, bX+14119, ag)
	a = m.M
	if bY < ag {
		goto f
	}
	goto w
s:
	if l2 != 3 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto i
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = 0
	bS = m.G1
	bT = Fn6525(m, l3, at, b+64, ac, b+80, l2, G, bS+14119, ac)
	a = m.M
	if bT < ac {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto w
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	goto t
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto u
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b2 == 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b3 == 0 {
		goto S
	}
	aC = o + 4
	if aC != 3 {
		n = n + 16
		o = aC
		goto aa
	}
	goto i
o:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if x == 0 {
		k = y
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		k = y
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		k = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = y
	goto d
a:
	bz = m.G1
	Fn6328(m, bz+14101, h, bz+2057)
	a = m.M
	x = g
	y = 0
	goto o
p:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if v == 0 {
		g = u
		h = w
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = u
		h = w
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = u
		h = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = u
	h = w
	goto a
j:
	bu = m.G1
	Fn6328(m, bu+14101, R, bu+2057)
	a = m.M
	x = d
	y = 0
	goto o
z:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		R = P
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		R = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	R = P
	goto j
U:
	aD = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto V
	}
	l = 98
	goto b
W:
	aH = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[63])))
	al = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64])))
	b9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b8, al, b9)
	a = m.M
	if z == 0 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		f = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
	f = z
A:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[65])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto aj
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, aL)
	a = m.M
	i = cf
ak:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto al
	}
	if 1073741823 < L {
		goto B
	}
	aN = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = m.G28
	if ch == ci {
		goto am
	}
	p = 0
	A = i
	aS = b + 68
	aT = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aU = 0
	j = Fn6326(m, A, aS, aT, aU)
	a = m.M
	if p == aU {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if j != 0 {
		goto ao
	}
	l = 100
	goto b
X:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = J
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c
	k = K
	goto d
ai:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto D
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aJ, cb)
	a = m.M
	if cc != 0 {
		goto ar
	}
	l = 100
	goto b
D:
	aK = Fn6335(m, al)
	a = m.M
	if aK != 0 {
		f = aK
		goto A
	}
	l = 100
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aj:
	cg = m.Env.PyObject_GetAttr(m, f, aL)
	a = m.M
	i = cg
	goto ak
al:
	aq = 100
	if 1073741823 < L {
		l = aq
		goto b
	}
	bq = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		l = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = aq
	goto b
am:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
as:
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	p = an
	A = am
	aS = b + 64
	aT = 2
	goto an
ao:
	ao = m.Env.PyObject_Size(m, j)
	a = m.M
	if ao == -1 {
		g = 0
		h = 101
		goto a
	}
	if ao < 2 {
		N = 0
		goto F
	}
	q = 0
	B = 1
au:
	d = Fn6549(m, j, B, 1)
	a = m.M
	if d != 0 {
		goto av
	}
	g = q
	h = 102
	goto a
F:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[66])))
	ap = m.Env.PyUnicode_Join(m, cy, j)
	a = m.M
	if ap != 0 {
		goto aw
	}
	g = N
	h = 107
	goto a
ax:
	N = d
	goto F
av:
	if q == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	a1 = m.Env.PySequence_Contains(m, c, d)
	a = m.M
	if !(0 <= a1) {
		g = d
		h = 103
		goto a
	}
	if a1 != 1 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if a4 == 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto G
	}
	cj = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, I, d)
	a = m.M
	e = cj
H:
	if e != 0 {
		goto az
	}
	g = d
	h = 104
	goto a
e:
	bo = B + 2
	if bo < ao {
		q = d
		B = bo
		goto au
	}
	goto ax
I:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto e
ay:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[67])))
	s = m.Env.PyNumber_Add(m, ct, d)
	a = m.M
	if s != 0 {
		goto aA
	}
	R = 106
	goto j
G:
	if a3 == 0 {
		goto aB
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if ck != 0 {
		cl = Fn6336(m, I, d)
		a = m.M
		e = cl
		goto H
	}
aB:
	cm = Fn6337(m, I, d)
	a = m.M
	e = cm
	goto H
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a6 + 1
aC:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if C == 0 {
		u = d
		v = e
		w = 104
		D = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	r = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto M
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if r == 0 {
		g = d
		h = 104
		goto a
	}
	cr = Fn6550(m, j, B, r)
	a = m.M
	if !(0 <= cr) {
		P = 104
		Q = r
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh == 0 {
		bn = r
		goto I
	}
	goto e
aA:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[70])))
	t = m.Env.PyNumber_Add(m, s, cv)
	a = m.M
	if t == 0 {
		P = 106
		Q = s
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bk = 0
	cw = Fn6550(m, j, B, t)
	a = m.M
	if !(bk <= cw) {
		u = d
		v = bk
		w = 106
		D = t
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto e
	}
	bn = t
	goto I
aw:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O == 0 {
		u = N
		v = 0
		w = 107
		D = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ap
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = c
	x = N
	y = O
	goto o
}
func Fn6653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 42513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	cg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto R
	}
	aR = r + 4318
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 3 {
		goto T
	}
	aS = 6
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, r+88888, b)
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
	Fn6328(m, bW+42445, 762, bW+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 42513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 18628
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, H+88888, b+32)
	a = m.M
	goto g
a:
	aT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[63])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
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
	i = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[76])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[77])))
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
	cz = m.G20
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
	b0 = Fn6525(m, l3, l1+l2<<2, b+64, W, b+96, l2, P, bZ+42513, W)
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
	b5 = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto al
	}
	b6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
al:
	aB = m.G11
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
	ce = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aP {
		goto aA
	}
	cf = m.G11
	*(*int32)(unsafe.Add(a, uint32(cf))) = aP + 1
aA:
	aQ = m.G11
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
	aR = r + 5029
	goto S
T:
	aS = 3
	goto U
K:
	t = 0
	goto G
ac:
	bq = m.G1
	Fn6328(m, bq+42445, 777, bq+2057)
	a = m.M
	goto K
L:
	bp = m.G1
	Fn6328(m, bp+42445, 770, bp+2057)
	a = m.M
	h = 0
	goto f
V:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aE
	}
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aV, cp)
	a = m.M
	if cq == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	aW = Fn6335(m, ai)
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
	Fn6328(m, bo+42445, 770, bo+2057)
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
	Fn6328(m, bj+42445, 777, bj+2057)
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[78])))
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
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, j, U, an, V, W, ao, X, ap, aq, bP, bQ, ar, F, as int32
	var G, at, Y, Z, au, H, av, q, bR, aw, ax, ay, bS, bT, bU, I int32
	var az, aA, J, aB, aC, aD, aE, aF, t, u, aG, K, aa, aH, bV, aI int32
	var aJ, v, bW, ab, bX, aK, aL, aM, aN, aO, c, aP, aQ, aR, bY, ac int32
	var bZ, w, aS, b0, aT, aU, b1, b2, b3, ad, b4, ae, x, aV, aW, aX int32
	var af, aY, aZ, ag, a0, b5, a1, b6, L, N, b7, n, b8, b9, d, y int32
	var a2, a3, a4, ca, cb, z, A, a5, a6, ah, ai, a7, a8, O, p, o int32
	var P, cc, a9, ba, bb, bc, bd, aj, be, bf, bg, bh, k, B, cd, ce int32
	var cf, cg, l, ch, bi, ak, ci, bj, cj, ck, e, r, bk, cl, bl, al int32
	var cm, bm, cn, co, s, cp, cq, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, am, bx, by, bz, f, g, h, i, bA, C, Q, D, R, bB, bC int32
	var bD, bE, bF, bG, S, bH, bI, T, bJ, bK, bL, bM, E int32
	var bN int64
	_, _, _ = bR, bU, bW
	bO = m.G0
	b = bO - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto F
	}
	E = 0
d:
	m.G0 = b + 48
	return E
F:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == U {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V <= -1 {
		goto b
	}
	if V == 0 {
		goto p
	}
	switch l2 + -1 {
	case 0:
		goto q
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 42389
	bR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = q + 4318
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto K
	}
	ax = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto M
	}
	ay = q + 18628
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, q+88888, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	aF = m.G1
	Fn7211(m, aF+42373, 128, aF+2436)
	a = m.M
	E = 0
	goto d
g:
	aG = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[79])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	if aH < 1 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bV != 16 {
		goto s
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[80]))) = aJ
	v = *(*int32)(unsafe.Add(a, uint32(aI+814148+aJ<<2)+1048))
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(v))) = bN
	bW = m.Env.PyObject_Init(m, v, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
Q:
	aR = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[81])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[82])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, ac, bZ)
	a = m.M
	if w == 0 {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS < 1073741824 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 == w {
		goto h
	}
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b5 != 0 {
		goto T
	}
	k = 0
c:
	B = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	l = Fn7203(m, B+706016, 0, cd, c, ce, cf, cg)
	a = m.M
	if l != 0 {
		goto U
	}
	f = 0
	g = k
	h = c
	i = 135
a:
	bA = m.G1
	Fn7211(m, bA+42373, i, bA+2436)
	a = m.M
	C = f
	Q = 0
	D = g
	R = h
V:
	if D == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= bL {
		E = Q
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		E = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	E = Q
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = t
	goto g
W:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
p:
	switch l2 + -1 {
	case 0:
		Y = U
		goto v
	case 1:
		goto X
	default:
		goto H
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aq = 0
	bP = m.G1
	bQ = Fn7273(m, l3, l1+l2<<2, b+36, j, b+24, aq, V, bP+42389, 1)
	a = m.M
	if bQ < aq {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar != 0 {
		u = ar
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(an)+8))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		t = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = as + 1
	t = F
	goto e
G:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	goto q
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	if Y != 0 {
		u = Y
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(an)+8))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		t = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
	t = H
	goto e
X:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	Y = G
	goto v
I:
	aw = q + 5029
	goto J
K:
	ax = 1
	goto L
M:
	ay = q + 89434
	goto N
s:
	ab = 0
	bX = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aK = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, K, ab)
	a = m.M
	if aK != 0 {
		c = aK
		goto O
	}
	aL = 128
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(aN <= 1073741823) {
		f = 0
		g = ab
		h = aM
		i = aL
		goto a
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	f = 0
	g = ab
	h = aO
	i = aL
	goto a
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	am = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		by = am
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	by = bx
ad:
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = l
	g = k
	h = c
	i = r
	goto a
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu <= 1073741823 {
		goto af
	}
	f = N
	g = 0
	h = c
	i = L
	goto a
w:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	k = bg
	goto c
x:
	a0 = 0
	f = a0
	g = a0
	h = c
	i = 129
	goto a
h:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
ag:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	if aY <= 1073741823 {
		goto ah
	}
	k = 0
	goto c
y:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1073741823 < ae {
		goto z
	}
	aW = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if aV != x {
		goto t
	}
	goto h
R:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ai
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aU, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ad = Fn7214(m, ac)
	a = m.M
	if ad == 0 {
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b4
	x = ad
	goto y
S:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	ae = aT
	x = w
	goto y
z:
	if aV != x {
		goto t
	}
	goto h
ah:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ
	ag = 0
	if aZ == ag {
		bg = ag
		bh = af
		goto w
	}
	k = ag
	goto c
T:
	a1 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b6
	L = 132
	N = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[84])))
	n = Fn7200(m, b7, b+36, 1)
	a = m.M
	if n == 0 {
		f = N
		g = 0
		h = c
		i = L
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[83])))
	d = Fn7288(m, n, b9)
	a = m.M
	if d == 0 {
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	if y == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G28
	if ca == cb {
		goto ak
	}
	O = b + 40
	p = d
	o = 0
	P = -2147483646
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cc
	a9 = Fn7206(m, p, O, P)
	a = m.M
	if o == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if a9 != 0 {
		goto al
	}
	f = 0
	g = d
	h = c
	i = 133
	goto a
ak:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
an:
	ah = 3
	ai = b + 36
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		O = ai
		p = z
		o = A
		P = ah
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		O = ai
		p = z
		o = A
		P = ah
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = ai
	p = z
	o = A
	P = ah
	goto n
al:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		k = d
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf
	if bf != 0 {
		k = d
		goto c
	}
	bg = d
	bh = aj
	goto w
U:
	ch = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[88])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if bj == 0 {
		goto ao
	}
	cj = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ak, bi)
	a = m.M
	e = cj
ap:
	r = 146
	if e == 0 {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
aq:
	cl = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[89])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if bm == 0 {
		goto ar
	}
	cn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, al, bl)
	a = m.M
	s = cn
as:
	if s == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	bn = m.Env.PyObject_VectorcallMethod(m, cq, b+36, int32(-2147483645), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if bn == 0 {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	C = l
	Q = bn
	D = k
	R = c
	goto V
ao:
	ck = m.Env.PyObject_GetAttr(m, ak, bi)
	a = m.M
	e = ck
	goto ap
ar:
	co = m.Env.PyObject_GetAttr(m, al, bl)
	a = m.M
	s = co
	goto as
af:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		f = N
		g = 0
		h = c
		i = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = N
	g = 0
	h = c
	i = L
	goto a
}
func Fn7677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, b, ap, b1, K, aq, Z, ar, aa, as, b2, b3, ab, at, ac, au int32
	var L, b4, b5, b6, b7, b8, av, ad, ae, aw, b9, ax, ay, af, t, u int32
	var ca, cb, cc, cd, az, aA, N, O, r, aB, ce, aC, aD, C, cf, cg int32
	var aE, aF, aG, aH, aI, g, ch, aJ, ci, aK, cj, ck, j, P, aL, cl int32
	var cm, aM, cn, co, cp, o, Q, aN, cq, cr, cs, aO, ct, cu, c, aP int32
	var R, cv, cw, cx, aQ, aR, cy, ag, cz, D, aS, aT, cA, cB, cC, aU int32
	var aV, k, cD, aW, cE, aX, cF, cG, l, S, aY, cH, cI, ah, ai, aZ int32
	var a0, a1, a2, E, a3, v, a4, cJ, i, a5, a6, a7, a8, aj, ak, F int32
	var cK, cL, cM, cN, G, cO, cP, al, am, a9, ba, bb, bc, bd, H, w int32
	var be, h, bf, bg, bh, bi, bj, bk, cQ, bl, cR, bm, cS, cT, n, bn int32
	var cU, bo, cV, bp, cW, cX, bq, T, br, bs, bt, bu, an, p, cY, cZ int32
	var c0, bv, bw, bx, by, bz, ao, bA, bB, bC, bD, bE, bF, bG, d, e int32
	var f, bH, x, y, z, bI, bJ, bK, bL, bM, bN, A, B, bO, s, q int32
	var bP, bQ, U, bR, bS, V, bT, bU, I, W, c1, c2, c3, X, bV, bW int32
	var Y, bX, bY, bZ, J int32
	var c4 int64
	_, _, _ = b6, cf, c3
	b0 = m.G0
	b = b0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	c4 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto p
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 72022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 18628
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, L+88888, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bZ = m.G1
	Fn7499(m, bZ+71870, 564, bZ+2191)
	a = m.M
	J = 0
f:
	m.G0 = b + 80
	return J
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 72022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 18628
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, W+88888, b+32)
	a = m.M
	goto d
N:
	I = t + 2
	goto c
O:
	I = t + 3
	goto c
g:
	aA = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[93])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	if aB < 1 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ce != 12 {
		goto q
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[94]))) = aD
	C = *(*int32)(unsafe.Add(a, uint32(aC+817380+aD<<2)+2348))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	cf = m.Env.PyObject_Init(m, C, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	g = C
P:
	ch = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[95])))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aK == 0 {
		goto Q
	}
	cj = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, r, aJ)
	a = m.M
	j = cj
R:
	P = 568
	if j == 0 {
		A = g
		B = P
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G9
	cm = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[96])))
	if aL == cl {
		goto S
	}
	cn = m.G22
	if aL != cn {
		goto T
	}
S:
	co = Fn7676(m, j, aM)
	a = m.M
	o = co
U:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		goto V
	}
	if 1073741823 < Q {
		goto r
	}
	aN = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+87)))
	if cr&16 == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aO == 0 {
		goto s
	}
	ct = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, O)
	a = m.M
	c = ct
W:
	if c != 0 {
		goto X
	}
	aP = 0
	d = aP
	e = aP
	f = 569
a:
	bH = m.G1
	Fn7499(m, bH+71870, f, bH+2191)
	a = m.M
	x = d
	y = e
	z = 0
t:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if y == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if x == 0 {
		s = g
		q = z
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		s = g
		q = z
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		s = g
		q = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = g
	q = z
h:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		J = q
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		J = q
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		J = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	J = q
	goto f
w:
	av = (2 - l2) & 3
	if av == 0 {
		af = l2
		goto Y
	}
	ad = l2
	ae = b + 72 + l2<<2
	aw = av
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b9 == 0 {
		I = ad
		goto c
	}
	ax = ad + 1
	ay = aw + -1
	if ay != 0 {
		ad = ax
		ae = ae + 4
		aw = ay
		goto Z
	}
	af = ax
Y:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = af
	u = b + 72 + af<<2
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if ca == 0 {
		I = t
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cb != 0 {
		goto ab
	}
	I = t + 1
	goto c
K:
	b7 = m.G1
	b8 = Fn7624(m, l3, aq, b+56, b+72, l2, K, b7+72022)
	a = m.M
	if b8 < 0 {
		goto d
	}
	goto w
o:
	if l2 != 2 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto g
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	b2 = m.G1
	b3 = Fn7624(m, l3, aq, b+56, b+72, l2, K, b2+72022)
	a = m.M
	if b3 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
L:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto p
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cc == 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cd == 0 {
		goto O
	}
	az = t + 4
	if az != 2 {
		t = az
		u = u + 16
		goto aa
	}
	goto g
b:
	bO = m.G1
	Fn7499(m, bO+71870, B, bO+2191)
	a = m.M
	s = A
	q = 0
	goto h
q:
	cg = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aE = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aE != 0 {
		g = aE
		goto P
	}
	aF = 564
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		B = aF
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	B = aF
	goto b
Q:
	ck = m.Env.PyObject_GetAttr(m, r, aJ)
	a = m.M
	j = ck
	goto R
T:
	cp = m.Env.PyObject_GetItem(m, j, aM)
	a = m.M
	o = cp
	goto U
x:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	d = bE
	e = c
	f = bG
	goto a
ag:
	if 1073741823 < S {
		goto y
	}
	bB = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bC = m.G1
	Fn7499(m, bC+71870, 572, bC+2191)
	a = m.M
	bD = 0
	x = bD
	y = c
	z = bD
	goto t
ah:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if by <= 1073741823 {
		goto ai
	}
	d = 0
	e = c
	f = aj
	goto a
aj:
	if 1073741823 < T {
		d = h
		e = c
		f = bn
		goto a
	}
	bw = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	bx = 577
	if bw != 0 {
		d = h
		e = c
		f = bx
		goto a
	}
	bE = h
	bF = n
	bG = bx
	goto x
z:
	cY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+87)))
	if cZ&1 != 0 {
		goto A
	}
	c0 = m.Env.PyObject_SetAttr(m, r, O, p)
	a = m.M
	if c0 != -1 {
		goto A
	}
	d = an
	e = p
	f = 580
	goto a
l:
	cD = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[97])))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aX == 0 {
		goto ak
	}
	cF = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, k, aW)
	a = m.M
	l = cF
al:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto ag
	}
	if 1073741823 < S {
		goto B
	}
	aY = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cI = m.G28
	if cH == cI {
		goto am
	}
	E = l
	a3 = b + 60
	v = 0
	a4 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	i = Fn7493(m, E, a3, a4)
	a = m.M
	if v == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aj = 572
	if i != 0 {
		goto ao
	}
	d = 0
	e = c
	f = aj
	goto a
V:
	if 1073741823 < Q {
		A = g
		B = P
		goto b
	}
	aV = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		A = g
		B = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = g
	B = P
	goto b
s:
	cu = m.Env.PyObject_GetAttr(m, o, O)
	a = m.M
	c = cu
	goto W
X:
	R = 0
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[98])))
	cx = m.Env.PyObject_HasAttrWithError(m, c, cw)
	a = m.M
	switch cx + 1 {
	case 0:
		d = R
		e = c
		f = 570
		goto a
	case 1:
		an = R
		p = c
		goto z
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aR = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[99])))
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[100])))
	cz = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ag, cz)
	a = m.M
	if D == 0 {
		goto aq
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		k = D
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS + 1
	k = D
	goto l
aq:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto D
	}
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aT, cB)
	a = m.M
	if cC != 0 {
		goto ar
	}
	d = R
	e = c
	f = 572
	goto a
D:
	aU = Fn7512(m, ag)
	a = m.M
	if aU != 0 {
		k = aU
		goto l
	}
	d = R
	e = c
	f = 572
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ak:
	cG = m.Env.PyObject_GetAttr(m, k, aW)
	a = m.M
	l = cG
	goto al
am:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
at:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	E = ah
	a3 = b + 56
	v = ai
	a4 = 2
	goto an
ao:
	ak = 0
	F = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	G = Fn7494(m, F+712244, ak, cK, g, cL, cM, cN)
	a = m.M
	if G == ak {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cP = m.G28
	if cO == cP {
		goto au
	}
	bd = b + 60
	H = i
	w = ak
	be = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	h = Fn7493(m, H, bd, be)
	a = m.M
	if w == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if h != 0 {
		goto aw
	}
	d = 0
	e = c
	f = aj
	goto a
au:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
ax:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bd = b + 56
	H = al
	w = am
	be = 2
	goto av
aw:
	cQ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[104])))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bm == 0 {
		goto az
	}
	cS = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, r, bl)
	a = m.M
	n = cS
aA:
	bn = 577
	if n == 0 {
		d = h
		e = c
		f = bn
		goto a
	}
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[104])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto aB
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, h, bo, n)
	a = m.M
	bq = cW
aC:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if bq < 0 {
		goto aj
	}
	if 1073741823 < T {
		goto I
	}
	br = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	an = h
	p = h
	goto z
az:
	cT = m.Env.PyObject_GetAttr(m, r, bl)
	a = m.M
	n = cT
	goto aA
aB:
	cX = m.Env.PyObject_SetAttr(m, h, bo, n)
	a = m.M
	bq = cX
	goto aC
A:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bv + 1
aE:
	x = an
	y = p
	z = p
	goto t
ai:
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	ao = 0
	bA = 572
	if bz == ao {
		bE = ao
		bF = i
		bG = bA
		goto x
	}
	d = ao
	e = c
	f = bA
	goto a
}
func Fn8042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bX, b, ai, R, S, aj, T, ak, U, al, V, bY, bZ, am, b0 int32
	var an, b1, ao, W, ap, b2, z, aq, X, b3, A, b4, b5, b6, B, ar int32
	var as, C, at, au, D, av, Y, Z, aa, aw, b7, ax, b8, ay, ab, b9 int32
	var E, az, F, G, aA, c, ca, ac, cb, u, aB, o, cc, aC, aD, aE int32
	var cd, ce, cf, H, aF, aG, I, aH, aI, aJ, aK, cg, ch, ci, aL, g int32
	var cj, ck, ad, ae, aM, aN, aO, aP, p, v, aQ, aR, aS, l, aT, aU int32
	var aV, aW, cl, aX, cm, aY, cn, co, n, aZ, a0, a1, cp, J, cq, a2 int32
	var cr, cs, d, a3, ct, cu, q, af, a4, a5, a6, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, a7, cE, cF, f, a8, a9, cG, cH, ba, e, bb, ag int32
	var bc, bd, be, cI, cJ, cK, cL, bf, bg, bh, cM, bi, bj, cN, bk, cO int32
	var bl, cP, cQ, bm, bn, bo, bp, cR, bq, cS, cT, br, bs, r, h, bt int32
	var bu, cU, bv, cV, bw, cW, cX, bx, K, by, bz, cY, ah, bA, cZ, c0 int32
	var bB, bC, L, N, bD, bE, bF, bG, w, bH, bI, bJ, s, t, bK, i int32
	var j, bL, bM, bN, bO, k, O, bP, bQ, P, bR, bS, Q, bT, bU, x int32
	var c1, c2, c3, c4, bV, bW int64
	var c5 float64
	_, _, _ = b6, cc, cf
	y = 0
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ai = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == y {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto i
	}
	if R == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 47183
	cc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aC = o + 4318
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 1 {
		goto O
	}
	aD = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if l2 < 1 {
		goto Q
	}
	aE = o + 18628
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, o+88888, b)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	aJ = m.G1
	Fn7925(m, aJ+47138, 175, aJ+2114)
	a = m.M
	x = 0
g:
	m.G0 = b + 96
	return x
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		x = k
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		x = k
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		x = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = k
	goto g
c:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto w
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if j == 0 {
		k = i
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		k = i
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto b
a:
	bK = m.G1
	Fn7925(m, bK+47138, t, bK+2114)
	a = m.M
	i = 0
	j = s
	goto c
x:
	s = 0
	t = bJ
	goto a
d:
	bH = m.G1
	Fn7925(m, bH+47138, w, bH+2114)
	a = m.M
	bI = 0
	i = bI
	j = bI
	goto c
y:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	w = bF
	goto d
z:
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		w = L
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bE
	if bE != 0 {
		w = L
		goto d
	}
	bF = L
	bG = N
	goto y
n:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	cU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[110])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bw == 0 {
		goto S
	}
	cW = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, h)
	a = m.M
	bx = cW
T:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if bx < 0 {
		goto U
	}
	if 1073741823 < K {
		goto B
	}
	by = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bz = 0
	cY = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[111])))
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bA {
		i = ah
		j = bz
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bA + 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[111])))
	i = c0
	j = bz
	goto c
e:
	if r != 0 {
		h = r
		goto n
	}
	L = 203
	N = d
	goto z
C:
	if bj == 0 {
		goto D
	}
	cN = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[112])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bl == 0 {
		goto V
	}
	cP = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, l)
	a = m.M
	bm = cP
W:
	if 0 <= bm {
		goto X
	}
	s = e
	t = 207
	goto a
o:
	bi = m.G1
	Fn7925(m, bi+47138, 201, bi+2114)
	a = m.M
	k = 0
	goto b
p:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G28
	if cj == ck {
		goto Y
	}
	p = 0
	v = g
	aQ = b + 68
	aR = -2147483648
Z:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	l = Fn7937(m, v, aQ, aR)
	a = m.M
	if p == aS {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if l == 0 {
		goto o
	}
	cl = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[112])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aY == 0 {
		goto aa
	}
	cn = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	n = cn
ab:
	if n != 0 {
		goto ac
	}
	bJ = 202
	goto x
ad:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ae
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aK, ch)
	a = m.M
	if ci == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aL = Fn7944(m, ac)
	a = m.M
	if aL == 0 {
		goto o
	}
	g = aL
	goto p
h:
	aA = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	ac = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	cb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ac, cb)
	a = m.M
	if u == 0 {
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		g = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	g = u
	goto p
s:
	switch l2 + -1 {
	case 0:
		Y = y
		Z = 0
		goto F
	case 1:
		au = y
		goto G
	case 2:
		goto af
	default:
		goto L
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
t:
	V = 0
	bY = m.G1
	bZ = Fn8017(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, bY+47183, V)
	a = m.M
	if bZ < V {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 0 {
		W = am
		goto ag
	}
	b0 = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < an {
		goto ah
	}
	b1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b1))) = an + 1
ah:
	ao = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	W = ao
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		X = ap
		goto ai
	}
	b2 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[107])))
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	X = z
ai:
	if l2 != 0 {
		F = X
		G = W
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b3 != 0 {
		F = X
		G = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 47183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, A+88888, b+32)
	a = m.M
	goto i
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto t
v:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto u
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto v
F:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	if Z != 0 {
		ab = Z
		goto ao
	}
	b7 = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ax {
		goto ap
	}
	b8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax + 1
ap:
	ay = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	ab = ay
ao:
	if Y != 0 {
		F = Y
		G = ab
		goto h
	}
	b9 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[107])))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = az + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = E
	G = ab
	goto h
G:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	Y = au
	Z = D
	goto F
af:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	au = C
	goto G
M:
	aC = o + 5029
	goto N
O:
	aD = 1
	goto P
Q:
	aE = o + 89434
	goto R
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
at:
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
au:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto H
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	p = ae
	v = ad
	aQ = b + 64
	aR = 1
	goto Z
aa:
	co = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	n = co
	goto ab
ac:
	aZ = Fn8043(m, n, l)
	a = m.M
	if !(0 <= aZ) {
		L = 202
		N = n
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aZ == 0 {
		goto av
	}
	cq = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[110])))
	if J == 0 {
		goto aw
	}
	cr = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	d = cr
ax:
	if d != 0 {
		goto ay
	}
	s = 0
	t = 203
	goto a
az:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 != 0 {
		goto aA
	}
	bh = bg
aB:
	cM = m.Env.PyLong_FromLong(m, bh+1)
	a = m.M
	r = cM
	goto e
av:
	cD = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[113])))
	if J == 0 {
		goto aC
	}
	cE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	f = cE
aD:
	a8 = 205
	if f == 0 {
		bJ = a8
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ba = 0
	e = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483645), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto r
	}
	ag = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		bd = ag
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc
aF:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		s = ba
		t = a8
		goto a
	}
	cI = m.G11
	if e == cI {
		goto J
	}
	cJ = m.G12
	if e == cJ {
		goto J
	}
	cK = m.G5
	if e != cK {
		goto aG
	}
J:
	cL = m.G11
	bj = base.B2i32(e == cL)
	goto C
aw:
	cs = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	d = cs
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G26
	cu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[111])))
	if a3 != ct {
		goto aH
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af&1 == 0 {
		goto aI
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		h = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a4 + 1
	h = q
	goto n
aH:
	cA = m.G27
	if a3 != cA {
		goto aJ
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cB = m.Env.PyFloat_FromDouble(m, base.F64_add(c5, float64(1)))
	a = m.M
	r = cB
	goto e
aI:
	a5 = af & 2
	a6 = int32(uint32(af) >> 3)
	if a6 == 1 {
		goto az
	}
	if a6 != 2 {
		goto aK
	}
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bV = c3<<30 | c4
	if a5 != 0 {
		goto aL
	}
	bW = bV
aM:
	cv = m.Env.PyLong_FromLongLong(m, bW+1)
	a = m.M
	r = cv
	goto e
aK:
	cw = m.G26
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	r = cz
	goto e
aL:
	bW = 0 - bV
	goto aM
aJ:
	cC = m.Env.PyNumber_InPlaceAdd(m, d, q)
	a = m.M
	r = cC
	goto e
aC:
	cF = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	f = cF
	goto aD
aG:
	bf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bf {
		bj = bf
		goto C
	}
	s = e
	t = 206
	goto a
aA:
	bh = 0 - bg
	goto aB
D:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bs + 1
aN:
	i = e
	j = e
	goto c
V:
	cQ = m.Env.PyObject_SetAttr(m, c, bk, l)
	a = m.M
	bm = cQ
	goto W
X:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[111])))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[110])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if bq == 0 {
		goto aO
	}
	cS = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, bo)
	a = m.M
	br = cS
aP:
	if 0 <= br {
		goto D
	}
	s = e
	t = 208
	goto a
aO:
	cT = m.Env.PyObject_SetAttr(m, c, bp, bo)
	a = m.M
	br = cT
	goto aP
S:
	cX = m.Env.PyObject_SetAttr(m, c, bv, h)
	a = m.M
	bx = cX
	goto T
U:
	if 1073741823 < K {
		w = 203
		goto d
	}
	bB = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	bC = 203
	if bB != 0 {
		w = bC
		goto d
	}
	bF = bC
	bG = h
	goto y
}
func Fn8111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, O, b7, P, Q, al, R, am, S, an, T, ao, U, b8, b9 int32
	var ap, ca, aq, cb, ar, x, as, cc, at, cd, au, y, ce, V, cf, W int32
	var z, av, aw, A, ax, X, Y, Z, ay, aa, az, cg, aA, ch, aB, ab int32
	var ci, aC, cj, aD, o, ck, aE, aF, cl, cm, cn, j, k, co, c, aG int32
	var ac, cp, aH, aI, cq, cr, aJ, cs, ct, p, aK, aL, aM, aN, cu, ad int32
	var cv, q, aO, aP, cw, cx, cy, aQ, e, aR, cz, ae, cA, r, aS, aT int32
	var cB, cC, cD, aU, f, cE, cF, af, ag, aV, aW, aX, aY, s, aZ, l int32
	var a0, a1, t, a2, a3, a4, a5, cG, cH, u, v, a6, a7, ah, ai, a8 int32
	var a9, g, i, B, C, h, ba, bb, bc, bd, be, bf, bg, cI, bh, cJ int32
	var bi, cK, cL, bj, D, bk, cM, bl, cN, bm, cO, cP, bn, cQ, bo, cR int32
	var bp, cS, cT, bq, cU, br, cV, bs, cW, cX, bt, bu, bv, bw, cY, bx int32
	var cZ, c0, by, bz, bA, bB, c1, bC, c2, c3, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, aj, ak, d, bM, n, E, bN, bO, F, bP, bQ, G, bR int32
	var bS, H, bT, bU, bV, I, c4, c5, c6, J, bW, bX, K, bY, bZ, L int32
	var b0, b1, N, b2, b3, b4, w int32
	var b5, c7, c8 int64
	_, _, _ = ck, cn, c6
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	O = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	c7 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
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
		goto u
	case 4:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	ck = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	aE = o + 4318
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 2 {
		goto L
	}
	aF = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, o+88888, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto h
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	b4 = m.G1
	Fn7925(m, b4+65215, 689, b4+2114)
	a = m.M
	w = 0
d:
	m.G0 = b + 112
	return w
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, I+88888, b+32)
	a = m.M
	goto e
b:
	co = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aG = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[111])))
	aH = Fn8089(m, ac, cp)
	a = m.M
	if aG <= aH {
		goto N
	}
	d = 698
a:
	bM = m.G1
	Fn7925(m, bM+65215, d, bM+2114)
	a = m.M
	n = aG
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		w = n
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		w = n
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		w = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = n
	goto d
q:
	W = 0
	switch l2 + -2 {
	case 0:
		X = W
		Y = W
		goto x
	case 1:
		aw = W
		goto y
	case 2:
		goto O
	default:
		goto I
	}
r:
	U = 0
	b8 = m.G1
	b9 = Fn8017(m, l3, l1+l2<<2, b+64, U, b+96, l2, P, b8+68419, U)
	a = m.M
	if b9 < U {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		x = ap
		goto P
	}
	ca = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aq {
		goto Q
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aq + 1
Q:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	x = ar
P:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		y = as
		goto R
	}
	cc = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < at {
		goto S
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = at + 1
S:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	y = au
R:
	if 1 < uint32(l2) {
		j = x
		k = y
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ce == 0 {
		bV = l2
		goto v
	}
	V = l2 + 1
	if V == 2 {
		j = x
		k = y
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if cf == 0 {
		bV = V
		goto v
	}
	j = x
	k = y
	goto b
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto t
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto u
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		ab = X
		goto Z
	}
	cg = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aA {
		goto aa
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
aa:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	ab = aB
Z:
	if Y != 0 {
		j = ab
		k = Y
		goto b
	}
	ci = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aC {
		goto ab
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC + 1
ab:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	j = ab
	k = aD
	goto b
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	X = A
	Y = aw
	goto x
O:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	aw = z
	goto y
J:
	aE = o + 5029
	goto K
L:
	aF = 2
	goto M
N:
	if aH == 0 {
		goto ae
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	aJ = 699
	cs = m.G38
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	p = Fn7937(m, ct, b+68, -2147483647)
	a = m.M
	if p == aI {
		d = aJ
		goto a
	}
	Fn8051(m, p, 0)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		d = aJ
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	aM = 699
	if aL == 0 {
		aj = aM
		ak = p
		goto l
	}
	d = aM
	goto a
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto a
ae:
	aN = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[108])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[118])))
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ad, cv)
	a = m.M
	if q == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		e = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	e = q
z:
	aR = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[108])))
	ae = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[119])))
	cA = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ae, cA)
	a = m.M
	if r == 0 {
		goto ag
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		f = r
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
	f = r
A:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = m.G28
	if cE == cF {
		goto ah
	}
	s = f
	aZ = b + 68
	l = 0
	a0 = -2147483648
ai:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	t = Fn7937(m, s, aZ, a0)
	a = m.M
	if l == a1 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if t == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G28
	if cG == cH {
		goto aj
	}
	g = 0
	i = e
	B = b + 68
	C = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	h = Fn7937(m, i, B, C)
	a = m.M
	if g == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bg = 700
	if h == 0 {
		d = bg
		goto a
	}
	cI = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[121])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if bi == 0 {
		goto ak
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, h)
	a = m.M
	bj = cK
al:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj < 0 {
		goto am
	}
	if 1073741823 < D {
		goto E
	}
	bk = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cM = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[122])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bm == 0 {
		goto an
	}
	cO = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, j)
	a = m.M
	bn = cO
ao:
	if 0 <= bn {
		goto ap
	}
	d = 701
	goto a
af:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto F
	}
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aP, cx)
	a = m.M
	if cy != 0 {
		goto aq
	}
	d = 700
	goto a
F:
	aQ = Fn7944(m, ad)
	a = m.M
	if aQ != 0 {
		e = aQ
		goto z
	}
	d = 700
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bJ <= 1073741823 {
		goto ar
	}
	d = 700
	goto a
ag:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto as
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aT, cC)
	a = m.M
	if cD == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aU = Fn7944(m, ae)
	a = m.M
	if aU == 0 {
		goto n
	}
	f = aU
	goto A
ah:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
at:
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aW + 1
au:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	s = af
	aZ = b + 64
	l = ag
	a0 = 1
	goto ai
aj:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
aw:
	ah = 2
	ai = b + 64
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		g = v
		i = u
		B = ai
		C = ah
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		g = v
		i = u
		B = ai
		C = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	i = u
	B = ai
	C = ah
	goto o
ak:
	cL = m.Env.PyObject_SetAttr(m, c, bh, h)
	a = m.M
	bj = cL
	goto al
am:
	if 1073741823 < D {
		d = bg
		goto a
	}
	bH = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	bI = 700
	if bH == 0 {
		aj = bI
		ak = h
		goto l
	}
	d = bI
	goto a
an:
	cP = m.Env.PyObject_SetAttr(m, c, bl, j)
	a = m.M
	bn = cP
	goto ao
ap:
	cQ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[123])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if bp == 0 {
		goto ax
	}
	cS = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, k)
	a = m.M
	bq = cS
ay:
	if 0 <= bq {
		goto az
	}
	d = 702
	goto a
ax:
	cT = m.Env.PyObject_SetAttr(m, c, bo, k)
	a = m.M
	bq = cT
	goto ay
az:
	cU = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[124])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bs == 0 {
		goto aA
	}
	cW = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, ac)
	a = m.M
	bt = cW
aB:
	if 0 <= bt {
		goto aC
	}
	d = 703
	goto a
aA:
	cX = m.Env.PyObject_SetAttr(m, c, br, ac)
	a = m.M
	bt = cX
	goto aB
aC:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[125])))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[126])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bx == 0 {
		goto aD
	}
	cZ = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, bv)
	a = m.M
	by = cZ
aE:
	if 0 <= by {
		goto aF
	}
	d = 704
	goto a
aD:
	c0 = m.Env.PyObject_SetAttr(m, c, bw, bv)
	a = m.M
	by = c0
	goto aE
aF:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[125])))
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[110])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bC == 0 {
		goto aG
	}
	c2 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, bA)
	a = m.M
	bD = c2
aH:
	if 0 <= bD {
		goto aI
	}
	d = 705
	goto a
aG:
	c3 = m.Env.PyObject_SetAttr(m, c, bB, bA)
	a = m.M
	bD = c3
	goto aH
aI:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		n = bE
		goto w
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	n = bG
	goto w
ar:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	bL = 700
	if bK != 0 {
		d = bL
		goto a
	}
	aj = bL
	ak = e
	goto l
}
func Fn8129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, aa, ab, ac, bZ, b0, b1, ad, ae, b2, b3, D, af, b4, z int32
	var ag, b5, b6, b7, R, ah, ai, f, aj, t, ak, S, b8, al, b9, am int32
	var ca, E, cb, cc, cd, an, ce, j, cf, ao, ap, o, cg, aq, ar, as int32
	var c, ch, at, au, p, av, aw, ax, F, ci, q, ay, cj, G, T, az int32
	var aA, aB, aC, A, u, aD, aE, aF, B, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, C, ck, U, r, cl, aP, V, aQ, W, aR, cm, H, d, e int32
	var cn, aS, co, aT, cp, cq, g, aU, cr, cs, I, aV, X, aW, aX, aY int32
	var aZ, a0, J, a1, a2, a3, a4, a5, a6, a7, ct, a8, cu, a9, cv, ba int32
	var v, k, w, x, cw, bb, cx, cy, cz, bc, cA, cB, cC, cD, h, bd int32
	var be, bf, bg, cE, cF, cG, cH, cI, Y, bh, bi, cJ, K, s, bj, L int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, cK, cL, bG, cM, cN, cO, cP, y, bH int32
	var bI, bJ, bK, cQ, cR, Z, bL, bM, cS, cT, i, O, bN, bO, l, P int32
	var bP, bQ, bR, bS, bT, n, bU, bV, bW, bX, Q int32
	_, _ = b7, cd
	bY = m.G0
	b = bY - 64
	m.G0 = b
	if l3 == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto y
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if bZ&4 == ab {
		goto Q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ad = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	z = ad
e:
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 55317
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, ag+89390, b+32)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b:
	an = m.G1
	Fn7925(m, an+55179, 879, an+2114)
	a = m.M
	Q = 0
f:
	m.G0 = b + 64
	return Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j != 0 {
		goto R
	}
	l = 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bT = m.G1
	Fn7925(m, bT+55179, 884, bT+2114)
	a = m.M
	n = 0
c:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		Q = n
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		Q = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Q = n
	goto f
S:
	ce = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	j = ce
	goto z
y:
	if l2 != 2 {
		goto T
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
U:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
V:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	b8 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[127])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if am == S {
		goto S
	}
	ca = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	j = ca
	goto z
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	b2 = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if b2 == ae {
		goto b
	}
	b3 = m.Env.PyDict_Next(m, l3, b+60, b+40, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b3 != 1 {
		z = D
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		z = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = b4
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 55317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, E+88888, b)
	a = m.M
	goto b
R:
	cf = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[128])))
	o = m.Env.X_PyType_Lookup(m, ao, ap)
	a = m.M
	if o == 0 {
		goto W
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+136))
	if aq != 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
	c = o
B:
	ch = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[129])))
	p = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if p == 0 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+136))
	if aw != 0 {
		goto Z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = p
	ay = av
ab:
	cj = m.G28
	if ay == cj {
		goto ac
	}
	A = q
	u = 0
	aD = b + 44
	aE = -2147483648
ad:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	B = Fn7937(m, A, aD, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if u == aF {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	if B == aK {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	U = ck
ae:
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	if r == 0 {
		goto af
	}
	cl = m.G5
	if r != cl {
		goto ag
	}
af:
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aP != 0 {
		U = aP
		goto ae
	}
	V = 0
	H = V
	d = V
	e = V
ah:
	cn = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[130])))
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aT == 0 {
		goto ai
	}
	cp = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, f, aS)
	a = m.M
	g = cp
aj:
	if g == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	I = m.Env.PyObject_VectorcallMethod(m, cs, b+40, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
k:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	if I == aZ {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = H
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if J == a1 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ct = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[132])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a9 != 0 {
		goto am
	}
	cv = m.Env.PyObject_Call(m, c, a8, int32(0))
	a = m.M
	y = cv
G:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		n = I
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		n = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = I
	goto c
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		l = i
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		l = i
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = i
	goto d
o:
	i = 0
	goto a
W:
	cS = m.G4
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetObject(m, cT, ap)
	a = m.M
	goto o
X:
	as = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, o, j, ao)
	a = m.M
	if as == 0 {
		goto o
	}
	c = as
	goto B
j:
	Z = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		i = Z
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		i = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = Z
	goto a
Y:
	cQ = m.G4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetObject(m, cR, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
Z:
	F = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, p, j, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	if F == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = F
	ay = ci
	goto ab
ac:
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
an:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto I
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	A = G
	u = T
	aD = b + 40
	aE = 1
	goto ad
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ + 1
ap:
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
aq:
	cm = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	H = r
	d = W
	e = cm
	goto ah
ai:
	cq = m.Env.PyObject_GetAttr(m, f, aS)
	a = m.M
	g = cq
	goto aj
am:
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+9520)
	a = m.M
	if cL != 0 {
		goto J
	}
	bG = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		y = bG
		goto G
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM != 0 {
		goto J
	}
	cN = m.G1
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+36487)
	a = m.M
J:
	y = 0
	goto G
F:
	ba = m.G1
	Fn7925(m, ba+55179, 885, ba+2114)
	a = m.M
	Fn7926(m, C, b+60, b+52, b+56)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	x = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if x == 0 {
		s = k
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if bb != 0 {
		goto ar
	}
	cx = m.Env.PyObject_Call(m, c, x, int32(0))
	a = m.M
	h = cx
K:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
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
	if h == 0 {
		s = k
		goto p
	}
	cE = m.G11
	if h == cE {
		goto N
	}
	cF = m.G12
	if h == cF {
		goto N
	}
	cG = m.G5
	if h != cG {
		goto as
	}
N:
	cH = m.G11
	Y = base.B2i32(h == cH)
at:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto O
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	if Y < 0 {
		s = k
		goto p
	}
	if Y != 0 {
		goto au
	}
	cJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, cJ, v, k, w)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	s = K
p:
	bj = *(*int32)(unsafe.Add(a, uint32(C)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = H
	if L == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		i = s
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		i = s
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = s
	goto a
al:
	X = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aX = X
aw:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW
	goto aw
au:
	if v == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = H
	if N == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto w
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		n = bD
		goto c
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	n = bF
	goto c
ar:
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+9520)
	a = m.M
	if cz != 0 {
		goto P
	}
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, x, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bc != 0 {
		h = bc
		goto K
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto P
	}
	cB = m.G1
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+36487)
	a = m.M
P:
	h = 0
	goto K
as:
	cI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Y = cI
	goto at
}
func Fn8131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bU, b, bV, S, T, ae, U, bW, bX, o, D, bY, bZ, b0, E int32
	var af, l, V, b1, ag, b2, ah, b3, F, b4, b5, b6, ai, aj, b7, i int32
	var b8, ak, al, p, b9, am, an, ao, c, ca, ap, aq, q, ar, as, at int32
	var G, cb, r, au, cc, H, W, av, aw, ax, ay, z, u, az, aA, aB int32
	var A, aC, aD, aE, aF, aG, aH, aI, aJ, aK, B, cd, X, s, ce, aL int32
	var Y, aM, Z, aN, cf, I, d, e, cg, aO, ch, aP, ci, cj, f, aQ int32
	var aR, ck, cl, J, aS, aa, aT, aU, aV, aW, aX, K, aY, aZ, a0, a1 int32
	var a2, a3, a4, cm, a5, cn, a6, co, a7, v, j, w, x, cp, a8, cq int32
	var cr, cs, a9, ct, cu, cv, cw, g, ba, bb, bc, bd, cx, cy, cz, cA int32
	var cB, ab, be, bf, cC, L, t, bg, N, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, O, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var cD, cE, bD, cF, cG, cH, cI, y, bE, bF, bG, bH, cJ, cK, ac, bI int32
	var bJ, cL, cM, h, P, bK, bL, n, Q, bM, bN, bO, bP, bQ, k, R int32
	var bR, bS, bT, C int32
	var cN int64
	_, _ = b0, b6
	ad = 0
	bU = m.G0
	b = bU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bV = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == ad {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+88888, b)
	a = m.M
b:
	bT = m.G1
	Fn7925(m, bT+45374, 895, bT+2114)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto S
	}
	n = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	bQ = m.G1
	Fn7925(m, bQ+45374, 900, bQ+2114)
	a = m.M
	k = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		C = k
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		C = k
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		C = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = k
	goto d
T:
	b7 = m.Env.PyObject_GetAttr(m, l, ag)
	a = m.M
	i = b7
	goto A
U:
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	b1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[127])))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if ah == V {
		goto T
	}
	b3 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l, ag)
	a = m.M
	i = b3
	goto A
y:
	if l2 != 1 {
		goto R
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	l = E
	goto h
z:
	U = 0
	bW = m.G1
	bX = Fn8017(m, l3, l1+l2<<2, b+56, U, b+52, l2, S, bW+46041, U)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bX < U {
		goto U
	}
	if l2 != 0 {
		l = o
		goto h
	}
	if o != 0 {
		l = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 89434
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, D+88888, b+32)
	a = m.M
	goto b
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
S:
	b8 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[128])))
	p = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if p == 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	if am != 0 {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		c = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	c = p
B:
	ca = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[129])))
	q = m.Env.X_PyType_Lookup(m, ap, aq)
	a = m.M
	if q == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+136))
	if as != 0 {
		goto aa
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	au = ar
ac:
	cc = m.G28
	if au == cc {
		goto ad
	}
	z = r
	u = 0
	az = b + 60
	aA = -2147483648
ae:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	A = Fn7937(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if u == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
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
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if A == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(B)+92))
	X = cd
af:
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	if s == 0 {
		goto ag
	}
	ce = m.G5
	if s != ce {
		goto ah
	}
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aL != 0 {
		X = aL
		goto af
	}
	Y = 0
	I = Y
	d = Y
	e = Y
ai:
	cg = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[130])))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aP == 0 {
		goto aj
	}
	ci = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, aO)
	a = m.M
	f = ci
ak:
	if f == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
al:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	J = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483647), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS < 1073741824 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
k:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	if J == aW {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = I
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	if K == aY {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	cm = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[132])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if a6 != 0 {
		goto an
	}
	co = m.Env.PyObject_Call(m, c, a5, int32(0))
	a = m.M
	y = co
G:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		k = J
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		k = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = J
	goto c
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		n = h
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		n = h
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = h
	goto e
o:
	h = 0
	goto a
X:
	cL = m.G4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetObject(m, cM, al)
	a = m.M
	goto o
Y:
	ao = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, p, i, ak)
	a = m.M
	if ao == 0 {
		goto o
	}
	c = ao
	goto B
j:
	ac = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		h = ac
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = ac
	goto a
Z:
	cJ = m.G4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetObject(m, cK, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
aa:
	G = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, i, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	if G == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = G
	au = cb
	goto ac
ad:
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto I
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	z = H
	u = W
	az = b + 56
	aA = 1
	goto ae
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aM + 1
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ar:
	cf = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	I = s
	d = Z
	e = cf
	goto ai
aj:
	cj = m.Env.PyObject_GetAttr(m, l, aO)
	a = m.M
	f = cj
	goto ak
an:
	cD = m.G1
	cE = m.Env.Py_EnterRecursiveCall(m, cD+9520)
	a = m.M
	if cE != 0 {
		goto J
	}
	bD = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		y = bD
		goto G
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF != 0 {
		goto J
	}
	cG = m.G1
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+36487)
	a = m.M
J:
	y = 0
	goto G
F:
	a7 = m.G1
	Fn7925(m, a7+45374, 901, a7+2114)
	a = m.M
	Fn7926(m, B, b+76, b+68, b+72)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if x == 0 {
		t = j
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+64))
	if a8 != 0 {
		goto as
	}
	cq = m.Env.PyObject_Call(m, c, x, int32(0))
	a = m.M
	g = cq
K:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if g == 0 {
		t = j
		goto p
	}
	cx = m.G11
	if g == cx {
		goto N
	}
	cy = m.G12
	if g == cy {
		goto N
	}
	cz = m.G5
	if g != cz {
		goto at
	}
N:
	cA = m.G11
	ab = base.B2i32(g == cA)
au:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if ab < 0 {
		t = j
		goto p
	}
	if ab != 0 {
		goto av
	}
	cC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, cC, v, j, w)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	t = L
p:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = I
	if N == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		h = t
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		h = t
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = t
	goto a
am:
	aa = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = aa
ax:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
aw:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT
	goto ax
av:
	if v == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bt = *(*int32)(unsafe.Add(a, uint32(B)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = I
	if O == 0 {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		k = bA
		goto c
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	k = bC
	goto c
as:
	cr = m.G1
	cs = m.Env.Py_EnterRecursiveCall(m, cr+9520)
	a = m.M
	if cs != 0 {
		goto P
	}
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, x, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		g = a9
		goto K
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct != 0 {
		goto P
	}
	cu = m.G1
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+36487)
	a = m.M
P:
	g = 0
	goto K
at:
	cB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ab = cB
	goto au
}
func Fn8134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, aC, cn, ag, ah, aD, ai, aE, aj, co, cp, aF, cq, T, aG int32
	var ak, cr, U, cs, ct, cu, V, aH, aI, W, aJ, al, am, aK, cv, X int32
	var aL, c, cw, cx, aM, cy, aN, r, cz, aO, aP, aQ, cA, cB, cC, Y int32
	var aR, aS, aT, an, cD, cE, aU, cF, cG, z, Z, aV, aW, s, aX, cH int32
	var aY, aZ, cI, cJ, cK, a0, cL, a1, ao, cM, ap, a2, cN, cO, a3, cP int32
	var aq, cQ, A, a4, a5, cR, cS, cT, a6, i, cU, cV, ar, as, a7, a8 int32
	var a9, ba, B, t, bb, bc, e, bd, be, bf, bg, at, d, bh, cW, bi int32
	var cX, cY, bj, au, cZ, bk, bl, c0, c1, c2, c3, c4, c5, c6, c7, bm int32
	var bn, c8, h, bo, bp, c9, n, bq, br, av, bs, f, da, aw, bt, bu int32
	var bv, o, ax, C, ay, bw, bx, by, db, az, dc, D, bz, bA, dd, de int32
	var df, bB, j, dg, dh, aA, aB, bC, bD, bE, bF, u, bG, E, bH, k int32
	var bI, bJ, bK, bL, bM, aa, bN, di, dj, bO, bP, bQ, ab, F, ac, bR int32
	var bS, ad, bT, dk, dl, dm, p, q, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, v, w, x, y, b4, b5, b6, b7, G, H, b8, I, J, K int32
	var L, b9, N, O, P, Q, ca, cb, cc, cd, ce, cf, g, l, ae, cg int32
	var ch, af, ci, cj, R, S int32
	var dn, do, dp, ck, cl int64
	var dq, dr float64
	_, _, _ = cu, cz, cC
	cm = m.G0
	b = cm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	dn = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	if l3 == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto j
	}
	if ag == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 52655
	cz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto P
	}
	aO = r + 4318
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto R
	}
	aP = 2
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto T
	}
	aQ = r + 18628
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, r+88888, b)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	aT = m.G1
	Fn7925(m, aT+52645, 937, aT+2114)
	a = m.M
	R = b
	S = 0
g:
	m.G0 = R + 80
	return S
a:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if ae == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if af == 0 {
		R = g
		S = l
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		R = g
		S = l
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		R = g
		S = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	R = g
	S = l
	goto g
v:
	if N == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if P == 0 {
		g = b
		l = Q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		g = b
		l = Q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		g = b
		l = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = b
	l = Q
	goto a
b:
	b9 = m.G1
	Fn7925(m, b9+52645, I, b9+2114)
	a = m.M
	N = J
	O = K
	P = L
	Q = aM
	goto v
c:
	b8 = 0
	I = G
	J = b8
	K = b8
	L = H
	goto b
V:
	if aN == 0 {
		goto W
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	aU = 950
	cF = m.G38
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	z = Fn7937(m, cG, b+60, -2147483647)
	a = m.M
	if z == an {
		G = aU
		H = an
		goto c
	}
	Z = 0
	Fn8051(m, z, Z)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		I = aU
		J = Z
		K = Z
		L = Z
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	s = 0
	aX = 950
	if aW != 0 {
		I = aX
		J = s
		K = s
		L = s
		goto b
	}
	bZ = aX
	b0 = s
	b1 = s
	b2 = z
	b3 = s
X:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	v = bZ
	w = b0
	x = b1
	y = b3
d:
	b4 = v
	b5 = w
	b6 = x
	b7 = y
Y:
	I = b4
	J = b7
	K = b5
	L = b6
	goto b
h:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = 0
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[125])))
	aN = Fn8089(m, c, cy)
	a = m.M
	if aM <= aN {
		goto V
	}
	G = 949
	H = 0
	goto c
s:
	switch l2 + -1 {
	case 0:
		al = 0
		goto w
	case 1:
		goto Z
	default:
		goto O
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
t:
	aj = 0
	co = m.G1
	cp = Fn8017(m, l3, l1+l2<<2, b+56, aj, b+72, l2, ag, co+52655, aj)
	a = m.M
	if cp < aj {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF != 0 {
		ak = aF
		goto aa
	}
	cq = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[138])))
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	ak = T
aa:
	if l2 != 0 {
		c = ak
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cr != 0 {
		c = ak
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 52655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 89434
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, U+88888, b+32)
	a = m.M
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	goto t
N:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if al != 0 {
		c = al
		goto h
	}
	cv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[138])))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	c = X
	goto h
Z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	al = W
	goto w
P:
	aO = r + 5029
	goto Q
R:
	aP = 1
	goto S
T:
	aQ = r + 89434
	goto U
W:
	cH = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[125])))
	if c == aY {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G26
	if aZ != cI {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = cJ & 1
x:
	if ao == 0 {
		goto aj
	}
ah:
	cM = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[139])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a2 {
		g = b
		l = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2 + 1
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[139])))
	g = b
	l = cO
	goto a
aj:
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[108])))
	aq = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[140])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, aq, cQ)
	a = m.M
	if A == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		i = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
	i = A
y:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G28
	if cU == cV {
		goto al
	}
	B = i
	t = 0
	bb = b + 60
	bc = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	e = Fn7937(m, B, bb, bc)
	a = m.M
	if t == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	at = 0
	if e != 0 {
		goto an
	}
	G = 953
	H = at
	goto c
ai:
	cK = m.G27
	if aZ == cK {
		dq = *(*float64)(unsafe.Add(a, uint32(c)+8))
		ao = base.F64_eq(dq, float64(0))
		goto x
	}
	a0 = 0
	cL = m.Env.PyObject_RichCompare(m, c, aY, int32(2))
	a = m.M
	a1 = Fn8048(m, cL)
	a = m.M
	if a0 <= a1 {
		ao = a1
		goto x
	}
	G = 951
	H = a0
	goto c
A:
	G = 953
	H = 0
	goto c
ak:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ao
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a6 = Fn7944(m, aq)
	a = m.M
	if a6 == 0 {
		goto A
	}
	i = a6
	goto y
al:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a8 + 1
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	B = ar
	t = as
	bb = b + 56
	bc = 2
	goto am
an:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		b4 = 954
		b5 = 0
		b6 = at
		b7 = e
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G26
	cY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[111])))
	if bi != cX {
		goto as
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au&1 == 0 {
		goto at
	}
	cZ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = cZ
e:
	bo = 955
	if h == 0 {
		v = bo
		w = d
		x = at
		y = e
		goto d
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	c9 = m.G45
	n = Fn7937(m, c9, b+60, -2147483647)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if n == 0 {
		v = bo
		w = d
		x = bp
		y = e
		goto d
	}
	av = 0
	bs = 955
	f = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if f == av {
		ab = bs
		F = n
		ac = av
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(da)+112))
	if aw == 0 {
		ab = bs
		F = n
		ac = av
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bv = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bv != 0 {
		goto au
	}
	ad = 0
av:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto E
	}
	dk = m.G37
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = Fn8014(m, bT, dl)
	a = m.M
	if dm != 0 {
		goto aw
	}
	p = 955
	q = ad
i:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		v = p
		w = d
		x = q
		y = e
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV == 0 {
		bZ = p
		b0 = d
		b1 = q
		b2 = f
		b3 = e
		goto X
	}
	I = p
	J = e
	K = d
	L = q
	goto b
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bk != 0 {
		goto ay
	}
	bn = bm
az:
	c8 = m.Env.PyLong_FromLong(m, bn+-1)
	a = m.M
	h = c8
	goto e
as:
	c5 = m.G27
	if bi != c5 {
		goto aA
	}
	dr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c6 = m.Env.PyFloat_FromDouble(m, base.F64_add(dr, float64(-1)))
	a = m.M
	h = c6
	goto e
at:
	bk = au & 2
	bl = int32(uint32(au) >> 3)
	if bl == 1 {
		goto ax
	}
	if bl != 2 {
		goto aB
	}
	do = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ck = do<<30 | dp
	if bk != 0 {
		goto aC
	}
	cl = ck
aD:
	c0 = m.Env.PyLong_FromLongLong(m, cl+-1)
	a = m.M
	h = c0
	goto e
aB:
	c1 = m.G26
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+48))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	c4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	h = c4
	goto e
aC:
	cl = 0 - ck
	goto aD
aA:
	c7 = m.Env.PyNumber_Subtract(m, c, bj)
	a = m.M
	h = c7
	goto e
ay:
	bn = 0 - bm
	goto az
E:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bY = m.Env.PyList_AsTuple(m, d)
	a = m.M
	if bY == 0 {
		goto aE
	}
	N = e
	O = d
	P = ad
	Q = bY
	goto v
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
p:
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto G
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if f == 0 {
		v = ab
		w = d
		x = ac
		y = e
		goto d
	}
	p = ab
	q = ac
	goto i
au:
	ax = bv
	ay = 0
	o = ax
	C = ay
aF:
	if C == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	by = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[108])))
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[140])))
	dc = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, db, az, dc)
	a = m.M
	if D == 0 {
		goto aG
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		j = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	j = D
H:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dh = m.G28
	if dg == dh {
		goto aH
	}
	u = 0
	bG = -2147483647
	E = j
	bH = b + 60
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	k = Fn7937(m, E, bH, bG)
	a = m.M
	if u == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if k != 0 {
		goto aJ
	}
	p = 956
	q = o
	goto i
aG:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto J
	}
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bA, de)
	a = m.M
	if df != 0 {
		goto aK
	}
	p = 956
	q = o
	goto i
J:
	bB = Fn7944(m, az)
	a = m.M
	if bB != 0 {
		j = bB
		goto H
	}
	p = 956
	q = o
	goto i
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aH:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bC {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bC + 1
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	u = aB
	bG = 2
	E = aA
	bH = b + 56
	goto aI
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM <= aa {
		goto L
	}
	if aa <= bM>>1 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa + 1
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(di+aa<<2))) = k
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bQ = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bQ == 0 {
		ad = o
		goto av
	}
	ax = bQ
	ay = o
	o = ax
	C = ay
	goto aF
L:
	dj = m.Env.PyList_Append(m, d, k)
	a = m.M
	if dj != -1 {
		goto aO
	}
	ab = 956
	F = k
	ac = o
	goto p
aE:
	v = 957
	w = d
	x = ad
	y = e
	goto d
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, W, cn, X, Y, au, Z, av, aa, aw, ab, ax, ac, co, cp int32
	var ay, cq, G, az, ad, aA, cr, aB, cs, aC, ae, aD, ct, aE, cu, aF int32
	var af, cv, H, cw, cx, cy, I, aG, aH, o, J, aI, aJ, K, aK, aL int32
	var aM, L, aN, ag, ah, ai, aj, aO, cz, N, aP, ak, cA, aQ, cB, aR int32
	var al, cC, aS, cD, aT, p, t, u, c, aU, cE, aV, aW, cF, cG, aX int32
	var q, cH, aY, aZ, a0, cI, cJ, cK, O, a1, a2, P, a3, a4, Q, a5 int32
	var a6, a7, cL, cM, a8, a9, cN, cO, ba, bb, cP, am, cQ, v, bc, bd int32
	var cR, cS, cT, be, h, cU, cV, an, ao, bf, bg, bh, bi, w, r, bj int32
	var bk, bl, bm, bn, bo, bp, cW, cX, bq, ap, br, bs, aq, bt, bu, bv int32
	var bw, cY, d, bx, cZ, ar, c0, x, by, bz, c1, c2, c3, bA, e, y int32
	var c4, c5, as, at, bB, bC, bD, bE, z, bF, s, bG, f, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, c6, bP, c7, bQ, c8, c9, g, bR, da, bS, db int32
	var bT, dc, dd, bU, de, df, dg, dh, bV, bW, R, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, A, B, C, D, E, b8, j, k, l, b9 int32
	var ca, n, i, cb, cc, S, cd, ce, T, cf, cg, U, ch, ci, V, cj int32
	var ck, F int32
	var cl, di, dj int64
	_, _, _ = cy, cH, cK
	cm = m.G0
	b = cm - 112
	m.G0 = b
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	W = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	di = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	if l3 == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto i
	}
	if X == 0 {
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
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 10553
	cH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	aY = q + 4318
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 1 {
		goto T
	}
	aZ = 4
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if l2 < 1 {
		goto V
	}
	a0 = q + 18628
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, q+88888, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	a7 = m.G1
	Fn8555(m, a7+10540, 1074, a7+2168)
	a = m.M
	F = 0
e:
	m.G0 = b + 112
	return F
a:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		F = i
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		F = i
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		F = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = i
	goto e
f:
	if j == 0 {
		n = k
		i = l
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		n = k
		i = l
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		n = k
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = k
	i = l
	goto a
b:
	b8 = m.G1
	Fn8555(m, b8+10540, E, b8+2168)
	a = m.M
	j = C
	k = D
	l = 0
	goto f
c:
	C = A
	D = c
	E = B
	goto b
p:
	A = 0
	B = 1083
	goto c
z:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+87)))
	if cX&16 == 0 {
		goto X
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[146])))
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= br {
		d = ap
		goto A
	}
	bu = br
	bv = ap
	bw = bq + 828488
Y:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	cY = *(*int32)(unsafe.Add(a, uint32(bw)))
	d = cY
A:
	bx = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[147])))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[148])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ar, c0)
	a = m.M
	if x == 0 {
		goto Z
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		e = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = by + 1
	e = x
B:
	y = Fn8716(m, p, d)
	a = m.M
	if y == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G28
	if c4 == c5 {
		goto ab
	}
	z = e
	bF = b + 80 | 4
	s = 0
	bG = -2147483644
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	f = Fn8545(m, z, bF, bG)
	a = m.M
	if s == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto C
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if f == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto E
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	c6 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[149])))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bQ == 0 {
		goto ad
	}
	c8 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, f, bP)
	a = m.M
	g = c8
ae:
	bR = 1089
	if g == 0 {
		C = d
		D = f
		E = bR
		goto b
	}
	da = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[150])))
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(db)+64))
	if bT == 0 {
		goto af
	}
	dc = m.G1
	dd = m.Env.Py_EnterRecursiveCall(m, dc+9520)
	a = m.M
	if dd != 0 {
		goto r
	}
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, g, bS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		R = bU
		goto F
	}
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de != 0 {
		goto r
	}
	df = m.G1
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetString(m, dh, df+36487)
	a = m.M
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		C = d
		D = f
		E = bR
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 1089
	if b3 != 0 {
		C = d
		D = f
		E = b4
		goto b
	}
	b5 = g
	b6 = f
	b7 = b4
ag:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	C = d
	D = b6
	E = b7
	goto b
G:
	bb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[147])))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[148])))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cP, am, cQ)
	a = m.M
	if v == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		h = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bc + 1
	h = v
H:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cV = m.G28
	if cU == cV {
		goto ai
	}
	w = h
	r = 0
	bj = b + 80 | 4
	bk = -2147483644
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bl = Fn8545(m, w, bj, bk)
	a = m.M
	if r == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bl == 0 {
		goto p
	}
	n = c
	i = bl
	goto a
J:
	if a8&134217728 == 0 {
		goto z
	}
	a9 = 0
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[145])))
	ba = m.Env.PySequence_Contains(m, c, cO)
	a = m.M
	if a9 <= ba {
		goto ak
	}
	A = a9
	B = 1082
	goto c
al:
	if aX == 0 {
		goto G
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+84))
	a8 = cM
	goto J
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
am:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cE)+84))
	if aV&268435456 == 0 {
		a8 = aV
		goto J
	}
	aW = 0
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[146])))
	aX = m.Env.PySequence_Contains(m, c, cG)
	a = m.M
	if aW <= aX {
		goto al
	}
	A = aW
	B = 1081
	goto c
t:
	o = 0
	switch l2 + -1 {
	case 0:
		ag = o
		ah = o
		ai = o
		goto K
	case 1:
		aL = o
		aM = o
		goto L
	case 2:
		aJ = o
		goto M
	case 3:
		goto an
	default:
		goto Q
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
u:
	ac = 0
	co = m.G1
	cp = Fn8685(m, l3, l1+l2<<2, b+80, ac, b+64, l2, X, co+10553, ac)
	a = m.M
	if cp < ac {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay != 0 {
		ad = ay
		goto ao
	}
	cq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[144])))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ad = G
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		ae = aA
		goto aq
	}
	cr = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aB {
		goto ar
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aB + 1
ar:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	ae = aC
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD != 0 {
		af = aD
		goto as
	}
	ct = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aE {
		goto at
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	af = aF
as:
	if l2 != 0 {
		p = ad
		t = ae
		u = af
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cv != 0 {
		p = ad
		t = ae
		u = af
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 10553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 89434
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, H+88888, b+32)
	a = m.M
	goto i
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto u
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto w
P:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto x
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if ag != 0 {
		ak = ag
		goto az
	}
	cz = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[144])))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	ak = N
az:
	if ah != 0 {
		al = ah
		goto aB
	}
	cA = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aQ {
		goto aC
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aQ + 1
aC:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	al = aR
aB:
	if ai != 0 {
		p = ak
		t = al
		u = ai
		goto h
	}
	cC = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aS {
		goto aD
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS + 1
aD:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	p = ak
	t = al
	u = aT
	goto h
L:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	ag = L
	ah = aL
	ai = aM
	goto K
M:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	aL = K
	aM = aJ
	goto L
an:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aJ = J
	goto M
R:
	aY = q + 5029
	goto S
T:
	aZ = 1
	goto U
V:
	a0 = q + 89434
	goto W
ak:
	if ba != 0 {
		goto z
	}
	goto G
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aH
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bd, cS)
	a = m.M
	if cT == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	be = Fn8562(m, am)
	a = m.M
	if be == 0 {
		goto p
	}
	h = be
	goto H
ai:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	w = an
	r = ao
	bj = b + 80
	bk = 5
	goto aj
X:
	bs = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[145])))
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bt {
		d = aq
		goto A
	}
	bu = bt
	bv = aq
	bw = bs + 830284
	goto Y
g:
	A = d
	B = 1088
	goto c
Z:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aK
	}
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bz, c2)
	a = m.M
	if c3 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bA = Fn8562(m, ar)
	a = m.M
	if bA == 0 {
		goto g
	}
	e = bA
	goto B
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 1088
	if b0 == 0 {
		b5 = e
		b6 = c
		b7 = b1
		goto ag
	}
	A = d
	B = b1
	goto c
ab:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bC + 1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	z = as
	bF = b + 80
	s = at
	bG = 5
	goto ac
ad:
	c9 = m.Env.PyObject_GetAttr(m, f, bP)
	a = m.M
	g = c9
	goto ae
F:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		j = d
		k = f
		l = R
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		j = d
		k = f
		l = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = d
	k = f
	l = R
	goto f
af:
	bV = 0
	bW = m.Env.PyObject_Call(m, g, bS, bV)
	a = m.M
	if bW == bV {
		goto r
	}
	R = bW
	goto F
}
func Fn9807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, az, cn, N, aA, ad, aB, ae, aC, co, cp, af, aD, ag, aE int32
	var O, cq, cr, cs, ct, cu, aF, ah, ai, aG, cv, aH, aI, aj, q, r int32
	var cw, cx, cy, cz, aJ, c, aK, P, cA, cB, aL, cC, aM, cD, cE, h int32
	var cF, ak, cG, aN, cH, cI, cJ, cK, s, aO, aP, aQ, aR, cL, cM, z int32
	var aS, aT, aU, Q, aV, aW, aX, al, t, aY, aZ, a0, k, a1, cN, am int32
	var cO, A, a2, a3, cP, cQ, cR, a4, l, a5, a6, a7, a8, a9, ba, bb int32
	var cS, cT, R, d, bc, bd, cU, an, cV, B, be, bf, cW, cX, cY, bg int32
	var i, cZ, ao, c0, bh, c1, c2, c3, c4, n, bi, bj, bk, c5, o, bl int32
	var c6, c7, S, bm, bn, bo, bp, bq, br, bs, bt, bu, c8, ap, c9, C int32
	var bv, bw, da, db, dc, bx, j, by, aq, dd, bz, bA, D, de, bB, bC int32
	var bD, bE, bF, bG, bH, df, dg, dh, di, dj, bI, ar, as, at, p, E int32
	var dk, bJ, dl, bK, dm, dn, bL, do, bM, dp, bN, dq, dr, ds, dt, bO int32
	var bP, bQ, bR, au, bS, bT, bU, bV, bW, F, av, aw, T, ax, ay, bX int32
	var bY, bZ, b0, U, V, W, X, b1, b2, G, H, I, u, v, w, b3 int32
	var b4, b5, b6, b7, e, f, g, b8, J, x, y, b9, ca, cb, cc, Y int32
	var cd, ce, Z, cf, cg, K, aa, du, dv, dw, ab, ch, ci, ac, cj, ck int32
	var cl, L int32
	var dx int64
	_, _, _ = cs, dj, dw
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	az = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	dx = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto n
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto o
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 6505
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 18628
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, O+88888, b+16)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	cl = m.G1
	Fn9467(m, cl+6489, 1699, cl+2593)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 6505
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa + 18628
	du = m.G13
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, aa+88888, b+48)
	a = m.M
	goto c
U:
	K = q + 2
	goto b
V:
	K = q + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
W:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if cA&8 != 0 {
		goto X
	}
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[153])))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto Y
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, P, aL)
	a = m.M
	h = cD
Z:
	if h != 0 {
		goto aa
	}
	e = c
	f = 0
	g = 1702
a:
	b8 = m.G1
	Fn9467(m, b8+6489, g, b8+2593)
	a = m.M
	J = e
	x = 0
	y = f
p:
	if y == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		L = x
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		L = x
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		L = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = x
	goto e
r:
	aF = (2 - l2) & 3
	if aF == 0 {
		aj = l2
		goto ab
	}
	ah = l2
	ai = b + 72 + l2<<2
	aG = aF
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cv == 0 {
		K = ah
		goto b
	}
	aH = ah + 1
	aI = aG + -1
	if aI != 0 {
		ah = aH
		ai = ai + 4
		aG = aI
		goto ac
	}
	aj = aH
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = aj
	r = b + 72 + aj<<2
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if cw == 0 {
		K = q
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cx != 0 {
		goto ae
	}
	K = q + 1
	goto b
R:
	ct = m.G1
	cu = Fn9620(m, l3, aA, b+80, b+72, l2, N, ct+6505)
	a = m.M
	if cu < 0 {
		goto c
	}
	goto r
n:
	if l2 != 2 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto f
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	co = m.G1
	cp = Fn9620(m, l3, aA, b+80, b+72, l2, N, co+6505)
	a = m.M
	if cp < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto o
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cy == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cz == 0 {
		goto V
	}
	aJ = q + 4
	if aJ != 2 {
		q = aJ
		r = r + 16
		goto ad
	}
	goto f
s:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = c
	f = b6
	g = b7
	goto a
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		e = c
		f = v
		g = w
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		e = c
		f = v
		g = w
		goto a
	}
	b5 = u
	b6 = v
	b7 = w
	goto s
h:
	if G == 0 {
		e = c
		f = H
		g = I
		goto a
	}
	u = G
	v = H
	w = I
	goto g
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		G = U
		H = V
		I = X
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		G = U
		H = V
		I = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = U
	H = V
	I = X
	goto h
X:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = 1704
	aZ = 0
	a0 = m.Env.PyObject_Size(m, c)
	a = m.M
	if a0 == -1 {
		e = c
		f = aZ
		g = aY
		goto a
	}
	k = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if k == 0 {
		e = c
		f = aZ
		g = aY
		goto a
	}
	a1 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[154])))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[155])))
	cO = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cN, am, cO)
	a = m.M
	if A == 0 {
		goto aj
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		l = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	l = A
u:
	a5 = 0
	a6 = Fn9693(m, k, l)
	a = m.M
	if a5 <= a6 {
		goto ak
	}
	a7 = 0
	F = a7
	av = l
	aw = a5
	T = k
	ax = a7
	ay = 1704
al:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if F == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if ax == 0 {
		G = av
		H = aw
		I = ay
		goto h
	}
	U = av
	V = aw
	W = ax
	X = ay
	goto t
Y:
	cE = m.Env.PyObject_GetAttr(m, P, aL)
	a = m.M
	h = cE
	goto Z
aa:
	cF = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[156])))
	cG = m.G5
	if ak == cG {
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	cI = m.G10
	if aN == cI {
		goto w
	}
	if cH&268435456 == 0 {
		goto w
	}
am:
	cJ = m.Env.PyNumber_Remainder(m, ak, h)
	a = m.M
	s = cJ
an:
	if s != 0 {
		goto ao
	}
	aO = 0
	U = aO
	V = aO
	W = h
	X = 1702
	goto t
w:
	cK = m.Env.PyUnicode_Format(m, ak, h)
	a = m.M
	s = cK
	goto an
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	z = Fn9476(m, cM, b+84, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	aU = 1702
	if z == 0 {
		e = c
		f = aR
		g = aU
		goto a
	}
	Q = 0
	Fn9517(m, z, Q, Q, Q)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		e = c
		f = Q
		g = aU
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	aX = 1702
	al = 0
	if aW == al {
		b5 = z
		b6 = al
		b7 = aX
		goto s
	}
	e = c
	f = al
	g = aX
	goto a
z:
	F = bS
	av = 0
	aw = bT
	T = bU
	ax = bV
	ay = bW
	goto al
A:
	au = 0
	bS = au
	bT = au
	bU = k
	bV = au
	bW = 1704
	goto z
aj:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto ap
	}
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a3, cQ)
	a = m.M
	if cR == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a4 = Fn9486(m, am)
	a = m.M
	if a4 == 0 {
		goto A
	}
	l = a4
	goto u
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if a6 != 0 {
		goto aq
	}
	p = c
	E = 0
ar:
	dk = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[157])))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bK == 0 {
		goto as
	}
	dm = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, t, bJ, p)
	a = m.M
	bL = dm
at:
	if 0 <= bL {
		goto au
	}
	e = p
	f = E
	g = 1709
	goto a
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[158])))
	R = 0
	d = Fn9463(m, cT, R, R, R, R)
	a = m.M
	if d == 0 {
		e = c
		f = 0
		g = 1705
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
av:
	bd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[154])))
	an = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[155])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cU, an, cV)
	a = m.M
	if B == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		i = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = be + 1
	i = B
D:
	cZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[159])))
	c0 = m.G5
	if ao == c0 {
		goto ax
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	c2 = m.G10
	if bh == c2 {
		goto E
	}
	if c1&268435456 == 0 {
		goto E
	}
ax:
	c3 = m.Env.PyNumber_Remainder(m, ao, i)
	a = m.M
	n = c3
ay:
	if n != 0 {
		goto az
	}
	ar = i
	as = 0
	at = 1707
F:
	bS = ar
	bT = d
	bU = d
	bV = as
	bW = at
	goto z
G:
	bI = 0
	ar = bI
	as = bI
	at = 1707
	goto F
aw:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aA
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bf, cX)
	a = m.M
	if cY == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bg = Fn9486(m, an)
	a = m.M
	if bg == 0 {
		goto G
	}
	i = bg
	goto D
E:
	c4 = m.Env.PyUnicode_Format(m, ao, i)
	a = m.M
	n = c4
	goto ay
az:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	o = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[161])))
	if o == 0 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bl + 1
aC:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[162])))
	S = m.Env.PyObject_VectorcallMethod(m, c7, b+80, int32(-2147483646), o)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if S != 0 {
		goto aD
	}
	e = c
	f = d
	g = 1706
	goto a
m:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+56))
	if aq == 0 {
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if dd == 0 {
		goto L
	}
	bz = 1708
	bA = m.G5
	D = m.Env.PySlice_New(m, bA, j, bA)
	a = m.M
	if D == 0 {
		u = j
		v = d
		w = bz
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bB = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if bB == 0 {
		u = j
		v = d
		w = bz
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	p = bB
	E = d
	goto ar
aB:
	ar = 0
	as = n
	at = 1706
	goto F
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bu = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[154])))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[155])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ap, c9)
	a = m.M
	if C == 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		j = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bv + 1
	j = C
	goto m
aE:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto Q
	}
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bw, db)
	a = m.M
	if dc != 0 {
		goto aF
	}
	e = c
	f = d
	g = 1708
	goto a
Q:
	bx = Fn9486(m, ap)
	a = m.M
	if bx != 0 {
		j = bx
		goto m
	}
	e = c
	f = d
	g = 1708
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
L:
	df = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = m.G1
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+52105, b)
	a = m.M
	u = j
	v = d
	w = 1708
	goto g
as:
	dn = m.Env.PyObject_SetAttr(m, t, bJ, p)
	a = m.M
	bL = dn
	goto at
au:
	do = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[163])))
	dp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bN == 0 {
		goto aG
	}
	dq = m.G11
	dr = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, t, bM, dq)
	a = m.M
	bO = dr
aH:
	if 0 <= bO {
		goto aI
	}
	e = p
	f = E
	g = 1710
	goto a
aG:
	ds = m.G11
	dt = m.Env.PyObject_SetAttr(m, t, bM, ds)
	a = m.M
	bO = dt
	goto aH
aI:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		J = p
		x = bP
		y = E
		goto p
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	J = p
	x = bR
	y = E
	goto p
}
func Fn10001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bV, b, bW, T, U, ae, V, bX, bY, o, E, bZ, b0, b1, F int32
	var af, h, ag, ah, b2, b3, i, ai, aj, W, b4, ak, al, p, b5, am int32
	var an, G, b6, b7, b8, ao, ap, aq, d, b9, ar, as, q, at, au, av int32
	var H, ca, aw, r, cb, I, X, ax, ay, az, aA, B, w, aB, aC, aD int32
	var c, aE, aF, aG, aH, aI, aJ, aK, C, cc, Y, s, cd, aL, Z, aM int32
	var aa, aN, ce, J, e, f, aO, aP, cf, cg, K, aQ, aR, aS, aT, L int32
	var aU, aV, aW, aX, aY, aZ, a0, ch, a1, ci, a2, cj, a3, j, x, y int32
	var z, ck, a4, cl, cm, cn, a5, co, cp, cq, cr, g, a6, a7, a8, a9 int32
	var cs, ct, cu, cv, cw, ab, ba, bb, cx, N, t, bc, O, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, P, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, cy, cz, bC, cA, cB, cC, cD, A, bD int32
	var bE, bF, bG, cE, cF, bH, bI, cG, cH, u, k, Q, bJ, bK, R, bL int32
	var bM, bN, bO, bP, ac, l, n, bQ, bR, v, S, bS, bT, bU, D int32
	var cI int64
	_, _ = b1, b8
	ad = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bW = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == ad {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 16519
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 89434
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, G+88888, b)
	a = m.M
a:
	bU = m.G1
	Fn9872(m, bU+16500, 385, bU+2403)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		D = v
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		D = v
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		D = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = v
	goto e
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		v = n
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		v = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = n
	goto f
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	bP = m.G1
	Fn9872(m, bP+16500, 386, bP+2403)
	a = m.M
	ac = 0
	if u == ac {
		v = ac
		goto f
	}
	l = u
	n = ac
	goto b
d:
	u = 0
	k = W
	goto c
R:
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetObject(m, cH, al)
	a = m.M
	goto d
j:
	b9 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[165])))
	q = m.Env.X_PyType_Lookup(m, ar, as)
	a = m.M
	if q == 0 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+136))
	if au != 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aw = at
	r = q
V:
	cb = m.G28
	if aw == cb {
		goto W
	}
	B = r
	w = 0
	aB = b + 60
	aC = -2147483648
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	c = Fn9866(m, B, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if w == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if c == aI {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Y = cc
Y:
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	if s == 0 {
		goto Z
	}
	cd = m.G5
	if s != cd {
		goto aa
	}
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aL != 0 {
		Y = aL
		goto Y
	}
	Z = 0
	J = Z
	e = Z
	f = Z
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ac:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cg, b+56, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if K == aS {
		goto ad
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	if L == aU {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ch = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[167])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ci)+64))
	if a2 != 0 {
		goto ae
	}
	cj = m.Env.PyObject_Call(m, d, a1, int32(0))
	a = m.M
	A = cj
E:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if A != 0 {
		goto af
	}
	u = c
	k = 0
	goto c
ag:
	aq = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, p, i, ak)
	a = m.M
	if aq == 0 {
		goto d
	}
	d = aq
	goto j
ah:
	if o == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
ai:
	ah = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto G
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if i == W {
		goto d
	}
	b4 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[170])))
	p = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if p == 0 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	if am != 0 {
		goto ag
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		d = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	d = p
	goto j
z:
	if l2 != 1 {
		goto Q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	h = F
	goto p
A:
	V = 0
	bX = m.G1
	bY = Fn9955(m, l3, l1+l2<<2, b+56, V, b+52, l2, T, bX+16519, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < V {
		goto ah
	}
	if l2 != 0 {
		h = o
		goto p
	}
	if o != 0 {
		h = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 16519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+88888, b+32)
	a = m.M
	goto a
P:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ae {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ae + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto A
l:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
S:
	cE = m.G4
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetObject(m, cF, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto l
T:
	H = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, q, i, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	if H == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aw = ca
	r = H
	goto V
W:
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
al:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto H
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	B = I
	w = X
	aB = b + 56
	aC = 1
	goto X
aa:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aM + 1
an:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
ao:
	ce = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	J = s
	e = aa
	f = ce
	goto ab
ae:
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+9520)
	a = m.M
	if cz != 0 {
		goto I
	}
	bC = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, d, a1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bC != 0 {
		A = bC
		goto E
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto I
	}
	cB = m.G1
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+36487)
	a = m.M
I:
	A = 0
	goto E
ad:
	a3 = m.G1
	Fn9872(m, a3+16500, 387, a3+2403)
	a = m.M
	Fn9967(m, C, b+68, b+76, b+72)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if z == 0 {
		t = j
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+64))
	if a4 != 0 {
		goto ap
	}
	cl = m.Env.PyObject_Call(m, d, z, int32(0))
	a = m.M
	g = cl
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if g == 0 {
		t = j
		goto q
	}
	cs = m.G11
	if g == cs {
		goto M
	}
	ct = m.G12
	if g == ct {
		goto M
	}
	cu = m.G5
	if g != cu {
		goto aq
	}
M:
	cv = m.G11
	ab = base.B2i32(g == cv)
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto N
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if ab < 0 {
		t = j
		goto q
	}
	if ab != 0 {
		goto as
	}
	cx = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9895(m, cx, j, x, y)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	t = N
q:
	bc = *(*int32)(unsafe.Add(a, uint32(C)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = J
	if O == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		u = c
		k = t
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		u = c
		k = t
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		u = c
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = c
	k = t
	goto c
as:
	if j == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	if x == bl {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	if y == bo {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	br = *(*int32)(unsafe.Add(a, uint32(C)+92))
	P = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = J
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	if P == bs {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		l = c
		n = bz
		goto b
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	l = c
	n = bB
	goto b
ap:
	cm = m.G1
	cn = m.Env.Py_EnterRecursiveCall(m, cm+9520)
	a = m.M
	if cn != 0 {
		goto O
	}
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, d, z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 != 0 {
		g = a5
		goto J
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co != 0 {
		goto O
	}
	cp = m.G1
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+36487)
	a = m.M
O:
	g = 0
	goto J
aq:
	cw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ab = cw
	goto ar
af:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		l = c
		n = K
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		l = c
		n = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = c
	n = K
	goto b
}
func Fn10002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	cT = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 56080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 18628
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+88888, b)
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
	Fn9872(m, bB+56061, 389, bB+2403)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 56080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 18628
	cQ = m.G13
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, G+88888, b+32)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[173])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[174])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[175])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[176])))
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
	Fn9872(m, bs+56061, 390, bs+2403)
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
	bK = Fn9955(m, l3, aj, b+56, P, b+72, l2, z, bJ+56080, P)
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
	bF = Fn9955(m, l3, aj, b+56, L, b+72, l2, z, bE+56080, L)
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
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, av, bT)
	a = m.M
	if bU == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aw = Fn9879(m, V)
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
	cP = m.G12
	o = cP
	goto n
p:
	cO = m.G11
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[178])))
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
	d = Fn9866(m, r, aM, aN)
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
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[176])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[178])))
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
	cd = m.G27
	if s != cd {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G27
	if a3 != ce {
		goto an
	}
	cU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cf = m.G11
	if base.F64_ne(cV, cU) != 0 {
		goto b
	}
	e = cf
	goto a
ao:
	ct = m.G10
	if s != ct {
		goto ap
	}
	cu = m.G11
	if d == c {
		e = cu
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G10
	if cv != cw {
		goto c
	}
	cx = m.G12
	cy = m.G11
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
	cs = m.G12
	e = cs
	goto a
am:
	cj = m.G26
	if s != cj {
		goto ao
	}
	ck = m.G11
	if d == c {
		e = ck
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G26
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
	cm = m.G11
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
	cg = m.G26
	if a3 != cg {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = m.G11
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
	cp = m.G27
	if a5 != cp {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ag) {
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = m.G11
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
	cA = m.G32
	if s != cA {
		goto aA
	}
	cB = m.G11
	if d == c {
		e = cB
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G32
	if be != cC {
		goto aB
	}
	cD = Fn10003(m, d, c)
	a = m.M
	e = cD
	goto a
aq:
	bd = cy
	goto ar
aA:
	cG = m.G41
	if s != cG {
		goto c
	}
	cH = m.G11
	if d == c {
		e = cH
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G41
	if bf != cI {
		goto aC
	}
	cJ = Fn10005(m, d, c)
	a = m.M
	e = cJ
	goto a
aB:
	cE = m.G41
	if be != cE {
		goto c
	}
	cF = Fn10004(m, d, c)
	a = m.M
	e = cF
	goto a
aC:
	cK = m.G32
	if bf != cK {
		goto c
	}
	cL = Fn10006(m, d, c)
	a = m.M
	e = cL
	goto a
}
