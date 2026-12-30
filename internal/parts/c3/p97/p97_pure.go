//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p96"
	"unsafe"
)

func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21592
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+102398, b)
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
	Fn1309(m, bL+51427, 1167, bL+1774)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21592
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, R+102398, b+32)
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
	c = Fn1298(m, u, aL, aM, ae)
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
	cb = m.G22
	if v != cb {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G22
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
	k = Fn1296(m, cM)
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
	A = Fn1298(m, z, br, bq, bs)
	a = m.M
	Fn1261(m, ao)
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
	Fn1350(m, A, bv, bv)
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
	Fn1309(m, bC+51427, f, bC+1774)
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
	bU = Fn1520(m, l3, aq, b+56, b+72, l2, D, bT+51538)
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
	bP = Fn1520(m, l3, aq, b+56, b+72, l2, D, bO+51538)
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
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aC, b3)
	a = m.M
	if b4 != 0 {
		goto ah
	}
	f = 1169
	goto b
B:
	aD = Fn1312(m, ab)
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
	cE = m.G23
	if j == cE {
		goto D
	}
	cF = m.G24
	if j == cF {
		goto D
	}
	cG = m.G5
	if j != cG {
		goto an
	}
D:
	cH = m.G23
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
	cf = m.G25
	if v != cf {
		goto ap
	}
	G = 1
	if d == c {
		e = G
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G25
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
	cd = m.G25
	if aS != cd {
		goto d
	}
	ce = Fn1596(m, d, c)
	a = m.M
	n = ce
	goto c
ap:
	cq = m.G11
	if v != cq {
		goto au
	}
	if d != c {
		goto av
	}
	e = 1
	goto a
aq:
	cj = m.G22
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
	cl = m.G23
	if i == cl {
		goto E
	}
	cm = m.G24
	if i == cm {
		goto E
	}
	cn = m.G5
	if i != cn {
		goto aA
	}
E:
	co = m.G23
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
	cu = m.G10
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
	cs = m.G11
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
	cz = m.G26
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
	cv = m.G10
	if a7 == cv {
		cw = Fn1677(m, d, c)
		a = m.M
		e = cw
		goto a
	}
	cx = m.G26
	if a7 != cx {
		goto d
	}
	cy = Fn1678(m, d, c)
	a = m.M
	e = cy
	goto a
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = m.G26
	if a8 == cA {
		cB = Fn1679(m, d, c)
		a = m.M
		e = cB
		goto a
	}
	cC = m.G10
	if a8 != cC {
		goto d
	}
	cD = Fn1680(m, d, c)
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
func Fn2064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, cs, b, aD, aE, d, ct, aj, ak, aF, aG, aH, cu, aI, cv, h int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, P, aR, i, aS, aT, aU, cw, cx int32
	var c, aV, aW, Q, R, cy, cz, cA, aX, aY, al, aZ, a0, cB, am, S int32
	var G, an, ao, ap, e, a1, a2, a3, cC, a4, cD, cE, cF, a5, cG, cH int32
	var a6, cI, a7, a8, a9, t, ba, bb, cJ, cK, aq, ar, bc, bd, cL, T int32
	var U, H, as, at, k, be, bf, bg, V, W, X, l, n, cM, f, bh int32
	var bi, bj, j, bk, bl, I, bm, bn, bo, bp, bq, br, cN, cO, cP, cQ int32
	var o, cR, cS, bs, bt, bu, cT, cU, bv, bw, cV, au, cW, J, bx, by int32
	var cX, cY, cZ, bz, g, bA, bB, bC, bD, c0, c1, c2, c3, u, av, c4 int32
	var c5, Y, aw, bE, bF, bG, bH, bI, bJ, K, bK, bL, c6, Z, bM, bN int32
	var bO, bP, bQ, bR, L, bS, c7, ax, bT, bU, bV, c8, bW, bX, c9, da int32
	var ay, az, aA, aB, bY, bZ, b0, B, C, b1, b2, v, w, x, y, z int32
	var b3, b4, b5, b6, D, E, p, F, N, aa, b7, b8, ab, b9, ca, cb int32
	var cc, cd, db, ac, ad, ae, af, aC, ce, q, r, A, s, cf, cg, ch int32
	var ci, cj, ck, ag, cl, cm, cn, co, ah, dc, dd, de, cp, cq, cr, O int32
	var df int64
	_, _, _ = cA, cF, de
	ai = 0
	cs = m.G0
	b = cs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aD = 1
	if aD < l2 {
		goto R
	}
	aE = aD
S:
	d = m.Env.PyTuple_FromArray(m, l1+4, aE+-1)
	a = m.M
	if d == 0 {
		O = ai
		goto c
	}
	ct = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	if l3 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto a
	}
	if aj == 0 {
		goto v
	}
	if l2 == 0 {
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
T:
	aG = 1
	if l2 < aG {
		goto V
	}
	aH = aG
W:
	cu = m.G1
	aI = 0
	cv = Fn2040(m, l3, l1+l2<<2, b+72, 0, b+68, aH, aj, cu+50641, aI)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cv < aI {
		goto X
	}
	if 0 < l2 {
		i = h
		goto h
	}
	aJ = (1 - l2) & 7
	if aJ == 0 {
		aO = l2
		goto Y
	}
	aK = l2
	aL = aJ
Z:
	if h == 0 {
		goto w
	}
	aM = aK + 1
	aN = aL + -1
	if aN != 0 {
		aK = aM
		aL = aN
		goto Z
	}
	aO = aM
Y:
	if uint32(l2+6) < 7 {
		i = h
		goto h
	}
	aP = aO + -1
aa:
	if h == 0 {
		goto w
	}
	aQ = aP + 8
	if aQ != 0 {
		aP = aQ
		goto aa
	}
	i = h
h:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
ab:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = m.Env.PyObject_VectorcallMethod(m, cx, b+72, int32(-2147483647), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if c != 0 {
		goto ac
	}
	Q = 0
	D = Q
	E = Q
	p = Q
	F = Q
	N = 215
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8
	if b8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	cd = m.G1
	Fn1902(m, cd+50623, N, cd+1577)
	a = m.M
	if c != 0 {
		goto ad
	}
	q = D
	r = E
	A = 0
	s = F
e:
	if q == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		O = A
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		O = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = A
c:
	m.G0 = b + 96
	return O
R:
	aE = l2
	goto S
a:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cr = m.G1
	Fn1902(m, cr+50623, 214, cr+1577)
	a = m.M
	O = ai
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 50641
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah + 102944
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ah+102398, b+48)
	a = m.M
	goto a
z:
	if 1073741823 < aC {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	ce = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = ac
	r = ad
	A = ae
	s = af
	goto e
ac:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		a0 = al
		goto ae
	}
	aZ = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	a0 = aZ
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= cB {
		goto af
	}
	am = 0
	ay = am
	az = am
	aA = a0
	aB = am
ag:
	if 1073741823 < aA {
		goto A
	}
	bY = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ <= 1073741823 {
		goto ah
	}
	q = ay
	r = az
	A = c
	s = aB
	goto e
X:
	if h == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 50641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 102944
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, R+102398, b)
	a = m.M
	goto a
v:
	if l2 < 1 {
		goto ai
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	i = P
	goto h
V:
	aH = l2
	goto W
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if y == 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = e
	E = v
	p = w
	F = x
	N = z
	goto d
C:
	v = an
	w = 0
	x = ao
	y = b1
	z = b2
	goto f
b:
	v = j
	w = B
	x = f
	y = k
	z = C
	goto f
D:
	B = I
	C = 219
	goto b
af:
	S = 0
	G = S
	an = S
	ao = S
	ap = S
ak:
	e = *(*int32)(unsafe.Add(a, uint32(d+16+ap<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
al:
	if G == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = m.G5
	if e != cC {
		goto am
	}
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 16104
	cD = m.G4
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, a4+102649, b+32)
	a = m.M
an:
	b1 = 0
	b2 = 217
	goto C
ao:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = e
	az = l
	aA = da
	aB = n
	goto ag
E:
	bg = ap + 1
	V = an
	W = b + 88
	X = ao
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	l = V
	n = X
ap:
	cM = Fn2065(m, k, be, b+92, b+88, b+84, bf)
	a = m.M
	switch cM + 1 {
	case 0:
		v = l
		w = 0
		x = n
		y = k
		z = 217
		goto f
	case 1:
		goto aq
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == bj {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	bm = 218
	bn = m.Env.PySequence_Contains(m, c, f)
	a = m.M
	if bn < I {
		B = I
		C = bm
		goto b
	}
	if bn != 1 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	if bq == 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto F
	}
	cN = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	o = cN
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o == 0 {
		B = I
		C = bm
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	if cS&536870912 == bu {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+87)))
	if cU&32 == 0 {
		goto t
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[9])))
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[10])))
	cW = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cV, au, cW)
	a = m.M
	if J == bv {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		g = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	g = J
I:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bC == 0 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD == 0 {
		goto J
	}
	c0 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	u = c0
K:
	av = 219
	if u != 0 {
		goto as
	}
	v = j
	w = g
	x = f
	y = k
	z = av
	goto f
L:
	k = t
	be = 0
	bf = 0
	goto E
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G9
	cH = m.G1
	if a5 == cG {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[11])))
	cI = m.G33
	if a5 != cI {
		goto au
	}
at:
	a7 = m.Env.PyDict_Size(m, e)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8 <= 1073741823 {
		goto av
	}
	H = e
	as = a7
	at = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H != 0 {
		k = H
		be = as
		bf = at
		goto E
	}
	goto an
au:
	if a6 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+72, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto ax
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	b1 = ba
	b2 = 217
	goto C
av:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + a9
	H = e
	as = a7
	at = a9
	goto M
g:
	H = T
	as = U
	at = 0
	goto M
aw:
	cL = m.Env.PyObject_GetIter(m, e)
	a = m.M
	T = cL
	U = 0
	goto g
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cJ = m.G29
	if bb == cJ {
		goto L
	}
	cK = m.G12
	if bb == cK {
		goto L
	}
	aq = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ar = 0
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		T = aq
		U = ar
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		T = aq
		U = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	T = aq
	U = ar
	goto g
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg < c9 {
		G = e
		an = l
		ao = n
		ap = bg
		goto ak
	}
	goto ao
ay:
	B = bV
	C = 221
	goto b
t:
	bV = 0
	c8 = m.Env.PyObject_SetItem(m, c, f, j)
	a = m.M
	if bV <= c8 {
		l = j
		n = f
		goto ap
	}
	goto ay
F:
	if bp == 0 {
		goto az
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if cO != 0 {
		cP = Fn1906(m, c, f)
		a = m.M
		o = cP
		goto G
	}
az:
	cQ = Fn1907(m, c, f)
	a = m.M
	o = cQ
	goto G
ar:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aA
	}
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, by, cY)
	a = m.M
	if cZ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bz = Fn1905(m, au)
	a = m.M
	if bz == 0 {
		goto D
	}
	g = bz
	goto I
J:
	if bB == 0 {
		goto aB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if c1 != 0 {
		c2 = Fn1906(m, c, f)
		a = m.M
		u = c2
		goto K
	}
aB:
	c3 = Fn1907(m, c, f)
	a = m.M
	u = c3
	goto K
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G28
	if c4 == c5 {
		goto aC
	}
	bI = -2147483646
	bJ = 0
	K = g
	bK = b + 76
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bL = 0
	c6 = Fn1895(m, K, bK, bI, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L != 0 {
		goto aE
	}
	B = 0
	C = av
	goto b
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE + 1
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bF + 1
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bI = 3
	bJ = Y
	K = aw
	bK = b + 72
	goto aD
aE:
	bS = 0
	c7 = m.Env.PyObject_SetItem(m, c, f, L)
	a = m.M
	if c7 < bS {
		B = bS
		C = av
		goto b
	}
	ax = b + 84
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		V = j
		W = ax
		X = f
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		V = j
		W = ax
		X = f
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	V = j
	W = ax
	X = f
	goto q
ah:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	ac = ay
	ad = az
	ae = c
	af = aB
	aC = b0
	goto z
ad:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = D
	ad = E
	ae = 0
	af = F
	aC = db
	goto z
}
func Fn3320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cU = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 43235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 102944
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, A+102398, b)
	a = m.M
c:
	bN = m.G1
	Fn3161(m, bN+43203, 505, bN+811)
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
	b2 = m.G23
	if e == b2 {
		goto n
	}
	b3 = m.G24
	if e == b3 {
		goto n
	}
	b4 = m.G5
	if e != b4 {
		goto K
	}
n:
	b5 = m.G23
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
	ag = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[15])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[17])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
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
	bR = Fn3268(m, l3, l1+l2<<2, b+64, b+60, l2, L, bQ+43235)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, y+102398, b+32)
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
	Fn3161(m, bF+43203, n, bF+811)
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
	Fn3161(m, bE+43203, bB, bE+811)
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
	Fn3161(m, bz+43203, l, bz+811)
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
	at = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[14])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[20])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[23])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[14])))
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
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aJ, cm)
	a = m.M
	if cn == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aK = Fn3164(m, Q)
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
	G = Fn3151(m, u, aU, aV, aW)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[24])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[19])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[14])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[14])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[13])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bl == 0 {
		goto ay
	}
	cO = m.G24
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
	cQ = m.G24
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[25])))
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
func Fn4654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	do = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 56833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 102944
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, W+102398, b)
	a = m.M
a:
	ci = m.G1
	Fn4423(m, ci+56826, 865, ci+2220)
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
	Fn4423(m, cd+56826, au, cd+2220)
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
	aH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[29])))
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
	Fn4423(m, ca+56826, af, ca+2220)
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
	cv = m.G17
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aF, cw)
	a = m.M
	if cx == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aG = Fn4447(m, aj)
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
	cq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27])))
	aj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[28])))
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
	cm = Fn4566(m, l3, l1+l2<<2, b+56, b+52, l2, ah, cl+56833, ay)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 56833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 102944
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, U+102398, b+32)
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
	d = Fn4448(m, y, aQ, aR, aS)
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
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[27])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[28])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[30])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[31])))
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
	cG = m.G17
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
	a2 = Fn4447(m, am)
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
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[27])))
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[28])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[30])))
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
	cT = m.G17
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
	be = Fn4447(m, an)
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
	ap = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[32])))
	bu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bu {
		h = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bu + 1
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[32])))
	h = da
c:
	bv = 0
	v = Fn4586(m, f, h, bv)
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
	bj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33])))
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
	c4 = m.G23
	if c == c4 {
		goto K
	}
	c5 = m.G24
	if c == c5 {
		goto K
	}
	c6 = m.G5
	if c != c6 {
		goto aA
	}
K:
	c7 = m.G23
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
	db = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[27])))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[28])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[30])))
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
	Fn4423(m, bT+56826, 881, bT+2220)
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
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bC, de)
	a = m.M
	if df == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bD = Fn4447(m, aq)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[34])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[35])))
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
func Fn4671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	dd = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 11274
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aZ = x + 4913
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 2 {
		goto S
	}
	a0 = 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, x+102398, b)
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
	Fn4423(m, cd+11267, 1171, cd+2220)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 11274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 21592
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Z+102398, b+32)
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
	Fn4423(m, bR+11267, e, bR+2220)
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
	ci = Fn4566(m, l3, l1+l2<<2, b+64, b+96, l2, af, ch+11274, aL)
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
	I = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[32])))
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
	N = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[32])))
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
	aZ = x + 5666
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
	as = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[39])))
	cD = m.G5
	if as == cD {
		goto an
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	cF = m.G11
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
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	y = Fn4448(m, cJ, b+68, -2147483647, a6)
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
	Fn4477(m, y, O, O, O)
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	bc = 1185
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	z = Fn4448(m, cO, b+68, -2147483647, P)
	a = m.M
	if z == P {
		d = P
		e = bc
		f = c
		goto a
	}
	Q = 0
	Fn4477(m, z, Q, Q, Q)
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
	cP = m.G12
	if aw == cP {
		goto aq
	}
	cQ = m.G29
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
	cT = m.G12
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	U = 1188
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	C = Fn4448(m, c9, b+68, -2147483647, T)
	a = m.M
	if C == T {
		D = T
		E = U
		goto f
	}
	u = 0
	Fn4477(m, C, u, u, u)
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
	cV = m.G30
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn4467(m, bq, cW)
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
	cY = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[27])))
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[42])))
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
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, by, c1)
	a = m.M
	if c2 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bz = Fn4447(m, aD)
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
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, al, b6, I, am, R, an, S, ao, b7, b8, T, ap, U, aq int32
	var J, b9, ca, cb, cc, cd, ar, V, W, as, ce, at, au, X, l, n int32
	var cf, cg, ch, ci, av, c, aw, cj, ax, ck, Y, cl, v, ay, az, cm int32
	var cn, co, aA, f, cp, aB, cq, aC, cr, cs, d, aD, aE, aF, ct, Z int32
	var cu, w, aG, aH, cv, cw, cx, aI, g, cy, cz, aa, ab, aJ, aK, aL int32
	var aM, x, aN, o, aO, k, aP, aQ, aR, aS, aT, cA, ac, cB, y, aU int32
	var aV, cC, cD, cE, aW, h, cF, cG, ad, ae, aX, aY, aZ, a0, z, p int32
	var a1, a2, A, a3, a4, a5, a6, cH, cI, af, ag, a7, a8, a9, ba, q int32
	var B, bb, bc, r, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, cJ int32
	var ah, cK, C, bo, bp, cL, cM, cN, bq, e, br, cO, ai, cP, D, bs int32
	var bt, cQ, cR, cS, bu, s, cT, cU, aj, ak, bv, bw, bx, by, t, bz int32
	var E, bA, bB, bC, bD, bE, bF, bG, bH, u, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, i, j, bT, K, F, bU, bV, L, bW, bX, N int32
	var bY, bZ, G, O, cV, cW, cX, P, b0, b1, Q, b2, b3, b4, H int32
	var cY int64
	_, _ = cb, cX
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	cY = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto p
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 43051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+102398, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	b4 = m.G1
	Fn4721(m, b4+43032, 56, b4+2237)
	a = m.M
	H = 0
e:
	m.G0 = b + 80
	return H
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 43051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21592
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, O+102398, b+32)
	a = m.M
	goto c
S:
	G = l + 2
	goto b
T:
	G = l + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
U:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[45])))
	Y = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ck, Y, cl)
	a = m.M
	if v == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		f = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	f = v
r:
	cp = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[47])))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aC == 0 {
		goto W
	}
	cr = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	d = cr
X:
	if d == 0 {
		u = f
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aF = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[45])))
	Z = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ct, Z, cu)
	a = m.M
	if w == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
t:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = m.G28
	if cy == cz {
		goto Z
	}
	x = g
	aN = b + 68
	o = 0
	aO = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	k = Fn4720(m, x, aN, aO)
	a = m.M
	if o == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if k == 0 {
		goto h
	}
	aT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[45])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[48])))
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ac, cB)
	a = m.M
	if y == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		h = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	h = y
v:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = m.G28
	if cF == cG {
		goto ac
	}
	z = h
	p = 0
	a1 = b + 68
	a2 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	A = Fn4720(m, z, a1, a2)
	a = m.M
	if p == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if A == 0 {
		u = k
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G28
	if cH == cI {
		goto ae
	}
	q = 0
	B = d
	bb = b + 68
	bc = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	r = Fn4720(m, B, bb, bc)
	a = m.M
	if q == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != 0 {
		goto ag
	}
	i = c
	j = 58
a:
	bT = m.G1
	Fn4721(m, bT+43032, j, bT+2237)
	a = m.M
	K = i
	F = 0
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		H = F
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		H = F
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		H = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	H = F
	goto e
B:
	ar = (2 - l2) & 3
	if ar == 0 {
		X = l2
		goto ai
	}
	V = l2
	W = b + 56 + l2<<2
	as = ar
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if ce == 0 {
		G = V
		goto b
	}
	at = V + 1
	au = as + -1
	if au != 0 {
		V = at
		W = W + 4
		as = au
		goto aj
	}
	X = at
ai:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = X
	n = b + 56 + X<<2
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if cf == 0 {
		G = l
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cg != 0 {
		goto al
	}
	G = l + 1
	goto b
P:
	cc = m.G1
	cd = Fn4805(m, l3, am, b+64, b+56, l2, I, cc+43051)
	a = m.M
	if cd < 0 {
		goto c
	}
	goto B
p:
	if l2 != 2 {
		goto R
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	b7 = m.G1
	b8 = Fn4805(m, l3, am, b+64, b+56, l2, I, b7+43051)
	a = m.M
	if b8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto q
al:
	ch = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ch == 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ci == 0 {
		goto T
	}
	av = l + 4
	if av != 2 {
		l = av
		n = n + 16
		goto ak
	}
	goto f
V:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto C
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, az, cn)
	a = m.M
	if co != 0 {
		goto aq
	}
	i = c
	j = 58
	goto a
C:
	aA = Fn4724(m, Y)
	a = m.M
	if aA != 0 {
		f = aA
		goto r
	}
	i = c
	j = 58
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	cs = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	d = cs
	goto X
i:
	i = r
	j = 59
	goto a
D:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	i = bQ
	j = bR
	goto a
E:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	bP = 59
	if bO != 0 {
		i = r
		j = bP
		goto a
	}
	bQ = r
	bR = bP
	bS = e
	goto D
h:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK <= 1073741823 {
		goto ar
	}
	i = c
	j = 58
	goto a
g:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if d != 0 {
		goto h
	}
	i = c
	j = 58
	goto a
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto as
	}
	cv = m.G17
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aH, cw)
	a = m.M
	if cx == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aI = Fn4724(m, Z)
	a = m.M
	if aI == 0 {
		goto h
	}
	g = aI
	goto t
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
at:
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
au:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto G
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	x = aa
	aN = b + 64
	o = ab
	aO = 2
	goto aa
ab:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto av
	}
	cC = m.G17
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aV, cD)
	a = m.M
	if cE == 0 {
		u = k
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aW = Fn4724(m, ac)
	a = m.M
	if aW == 0 {
		u = k
		goto g
	}
	h = aW
	goto v
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	z = ad
	p = ae
	a1 = b + 64
	a2 = 2
	goto ad
ae:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	q = ag
	B = af
	bb = b + 64
	bc = 3
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bn = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[45])))
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ah, cK)
	a = m.M
	if C == 0 {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		e = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bo + 1
	e = C
K:
	br = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[45])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ai, cP)
	a = m.M
	if D == 0 {
		goto aB
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		s = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
	s = D
L:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G28
	if cT == cU {
		goto aC
	}
	t = 0
	bz = b + 68
	E = e
	bA = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bB = Fn4720(m, E, bz, bA)
	a = m.M
	if t == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if bB == 0 {
		goto i
	}
	K = r
	F = bB
	goto ah
aA:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aE
	}
	cL = m.G17
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bp, cM)
	a = m.M
	if cN == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bq = Fn4724(m, ah)
	a = m.M
	if bq == 0 {
		goto i
	}
	e = bq
	goto K
aB:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aF
	}
	cQ = m.G17
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bt, cR)
	a = m.M
	if cS == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bu = Fn4724(m, ai)
	a = m.M
	if bu == 0 {
		goto E
	}
	s = bu
	goto L
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	t = ak
	bz = b + 64
	E = aj
	bA = 3
	goto aD
ar:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	bM = 58
	if bL == 0 {
		bQ = c
		bR = bM
		bS = d
		goto D
	}
	i = c
	j = bM
	goto a
}
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21592
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, y+102398, b)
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
	Fn5790(m, bF+77725, 439, bF+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21592
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+102398, b+32)
	a = m.M
	goto f
e:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[54])))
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
	Fn5790(m, bj+77725, d, bj+1713)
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
	bJ = Fn5908(m, l3, l1+l2<<2, b+64, T, b+96, l2, Q, bI+78734, T)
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
	aw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[55])))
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
	az = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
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
	cb = m.G23
	if e == cb {
		goto v
	}
	cc = m.G24
	if e == cc {
		goto v
	}
	cd = m.G5
	if e != cd {
		goto ac
	}
v:
	ce = m.G23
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
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[57])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[58])))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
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
	h = Fn5785(m, r, aN, aO, aa)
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
	ch = m.G17
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aH, ci)
	a = m.M
	if cj != 0 {
		goto ao
	}
	d = 450
	goto a
y:
	aI = Fn5793(m, X)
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
	aY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[55])))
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
	z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[60])))
	cu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[61])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[62])))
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
func Fn6019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, bY, b, e, bZ, b0, Z, K, b1, b2, b3, aa, b4, ab, A, b5 int32
	var b6, ac, b7, b8, ad, b9, ae, L, ca, af, cb, cc, s, ag, ah, cd int32
	var ce, ai, N, cf, aj, cg, ch, c, ak, ci, d, cj, al, ck, am, an int32
	var cl, cm, cn, co, ao, ap, cp, cq, aq, cr, ar, cs, as, ct, cu, cv int32
	var cw, at, cx, au, av, aw, cy, ax, ay, cz, cA, az, cB, aA, aB, cC int32
	var cD, aC, aD, cE, aE, cF, aF, cG, aG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, o, cR, B, C, O, aH, f, aI, cS, aJ, P, cT, aK int32
	var cU, cV, aL, aM, aN, aO, r, aP, cW, cX, cY, i, aQ, aR, cZ, c0 int32
	var c1, c2, aS, aT, aU, aV, aW, aX, aY, c3, Q, c4, x, aZ, a0, c5 int32
	var c6, c7, a1, g, c8, a2, R, c9, a3, da, db, p, D, a4, dc, a5 int32
	var dd, a6, de, df, t, a7, a8, dg, dh, E, S, a9, ba, bb, bc, bd int32
	var be, y, bf, di, bg, z, F, bh, bi, bj, bk, bl, bm, T, bn, bo int32
	var bp, bq, U, br, bs, G, bt, bu, dj, bv, V, dk, bw, dl, dm, h int32
	var bx, by, dn, do, dp, bz, H, bA, W, bB, bC, bD, X, bE, bF, bG int32
	var bH, bI, dq, bJ, bK, bL, bM, u, v, w, j, k, l, n, I, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, q, dr, bV, ds, bW int32
	var bX, Y, dt float64
	_ = cP
	J = 0
	bY = m.G0
	b = bY - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bZ {
	case 0:
		goto M
	case 1:
		goto N
	default:
		bW = J
	}
O:
	m.G0 = b + 32
	return bW
v:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = ds
	goto O
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5803(m, l0)
	a = m.M
	goto v
a:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dr == 0 {
		goto g
	}
	bV = m.G1
	Fn5972(m)
	a = m.M
	Fn5790(m, bV+50120, q, bV+1713)
	a = m.M
	goto g
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if j == 0 {
		q = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		q = l
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		q = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = l
	goto a
d:
	j = u
	k = 0
	l = v
	n = w
	goto c
w:
	u = 0
	v = bL
	w = bM
	goto d
x:
	bK = 0
	u = bK
	v = bJ
	w = bK
	goto d
o:
	bJ = 481
	goto x
e:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		goto g
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = bI + 1
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aP + 1
P:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+12, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if i != 0 {
		goto Q
	}
	q = 480
	goto a
f:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	cS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[56])))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if aK == aI {
		goto R
	}
	cU = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, P, aJ, f)
	a = m.M
	aL = cU
S:
	aM = 0
	if aM <= aL {
		goto T
	}
	j = 0
	k = f
	l = 478
	n = aM
	goto c
z:
	if 1073741823 < O {
		f = C
		goto f
	}
	aH = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		f = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = C
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = c
	O = B
	goto z
i:
	u = 0
	v = 478
	w = aa
	goto d
N:
	if l2 == 0 {
		goto o
	}
	goto e
M:
	b0 = m.G5
	if l2 == b0 {
		goto U
	}
	Z = 475
	K = 0
	if l2 == K {
		bL = Z
		bM = K
		goto w
	}
	b1 = m.G1
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetString(m, b3, b1+56199)
	a = m.M
	u = 0
	v = Z
	w = K
	goto d
U:
	aa = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = m.Env.PyObject_Size(m, b4)
	a = m.M
	if ab == -1 {
		u = 0
		v = 476
		w = aa
		goto d
	}
	A = m.Env.PyLong_FromSsize_t(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if A == 0 {
		q = 476
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b6 = m.G25
	if b5 == b6 {
		ad = A
		goto A
	}
	ac = 0
	b7 = Fn6020(m, b+24)
	a = m.M
	if ac <= b7 {
		goto V
	}
	u = ac
	v = 476
	w = 0
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	b9 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[56])))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if af == 0 {
		goto W
	}
	cb = m.T0[af].(func(*base.Module, int32, int32) int32)(m, L, ae)
	a = m.M
	s = cb
X:
	if s != 0 {
		goto Y
	}
	q = 477
	goto a
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = b8
	goto A
W:
	cc = m.Env.PyObject_GetAttr(m, L, ae)
	a = m.M
	s = cc
	goto X
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto B
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	cd = m.G5
	if s == cd {
		goto h
	}
	ce = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[56])))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aj == 0 {
		goto Z
	}
	cg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, N, ai)
	a = m.M
	c = cg
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto ab
	}
	q = 478
	goto a
Z:
	ch = m.Env.PyObject_GetAttr(m, N, ai)
	a = m.M
	c = ch
	goto aa
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G22
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != ci {
		goto ac
	}
	cj = m.G5
	if d == cj {
		goto ad
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(al) {
		goto ae
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = ck * (1 - al&3)
	if am != 0 {
		goto af
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto ag
	}
	f = c
	goto f
b:
	if o == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	C = o
	O = cR
	goto z
ac:
	cv = m.G25
	if ak != cv {
		goto ah
	}
	cw = m.G5
	if d == cw {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(at) {
		goto ai
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = cx * (1 - at&3)
	if au != 0 {
		goto aj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= 1073741823 {
		goto ak
	}
	o = d
	goto b
ad:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(co)+48))
	if ao == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto j
	}
	cp = m.G42
	cq = m.G5
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	if cp != aq {
		o = aq
		goto b
	}
	cr = m.G42
	ar = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ar {
		goto j
	}
	cs = m.G42
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = as
	if as != 0 {
		goto j
	}
	ct = m.G42
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
j:
	cu = m.G5
	Fn5976(m, c, cu, 1)
	a = m.M
	goto i
r:
	dt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cm = m.Env.PyFloat_FromDouble(m, base.F64_add(Y, dt))
	a = m.M
	o = cm
	goto b
af:
	Y = base.F64_convert_i32_s(am)
	goto r
ae:
	bX = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bX, float64(-1)) != 0 {
		Y = bX
		goto r
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		Y = float64(-1)
		goto r
	}
	goto i
ag:
	B = an + 1
	goto p
ah:
	cQ = m.Env.PyNumber_InPlaceAdd(m, c, d)
	a = m.M
	o = cQ
	goto b
q:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+48))
	if aC == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto k
	}
	cE = m.G42
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cE != aE {
		o = aE
		goto b
	}
	cF = m.G42
	aF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aF {
		goto k
	}
	cG = m.G42
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = aG
	if aG != 0 {
		goto k
	}
	cH = m.G42
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15659
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, cM+102789, b)
	a = m.M
	goto i
C:
	cB = m.G25
	aA = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	if aA == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 0 {
		goto q
	}
	cC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	o = cC
	goto b
ai:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cA&1 == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto al
	}
	f = c
	goto f
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aw) {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = cy * (1 - aw&3)
	if ax != 0 {
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto an
	}
	f = c
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	o = d
	goto b
am:
	cz = m.Env.PyLong_FromSsize_t(m, ax+au)
	a = m.M
	o = cz
	goto b
an:
	B = ay + 1
	goto p
al:
	B = az + 1
	goto p
R:
	cV = m.Env.PyObject_SetAttr(m, P, aJ, f)
	a = m.M
	aL = cV
	goto S
T:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
Q:
	cZ = m.G23
	if i == cZ {
		goto D
	}
	c0 = m.G24
	if i == c0 {
		goto D
	}
	c1 = m.G5
	if i != c1 {
		goto ao
	}
D:
	c2 = m.G23
	aU = base.B2i32(i == c2)
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if aU == 0 {
		goto aq
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[58])))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[65])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c3, Q, c4)
	a = m.M
	if x == aX {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		g = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
	g = x
F:
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[55])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto as
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, R, a2)
	a = m.M
	p = da
at:
	D = 481
	a4 = 0
	if p != 0 {
		goto au
	}
	j = 0
	k = a4
	l = D
	n = g
	goto c
ao:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ap
	}
	j = 0
	k = i
	l = 480
	n = aS
	goto c
G:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto e
aq:
	dj = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[55])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bw == 0 {
		goto av
	}
	dl = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, V, bv)
	a = m.M
	h = dl
aw:
	bx = 483
	if h == 0 {
		bJ = bx
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	bz = 0
	H = m.Env.PyObject_VectorcallMethod(m, dp, b+12, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto s
	}
	W = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		bC = W
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB
ay:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	X = 0
	if H == X {
		j = X
		k = X
		l = bx
		n = bz
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto e
	}
	bG = H
	goto G
ar:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto az
	}
	c5 = m.G17
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a0, c6)
	a = m.M
	if c7 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a1 = Fn5793(m, Q)
	a = m.M
	if a1 == 0 {
		goto o
	}
	g = a1
	goto F
as:
	db = m.Env.PyObject_GetAttr(m, R, a2)
	a = m.M
	p = db
	goto at
au:
	dc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[64])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a6 == 0 {
		goto aA
	}
	de = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, p, a5)
	a = m.M
	t = de
aB:
	if t == 0 {
		j = p
		k = a4
		l = D
		n = g
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dh = m.G28
	if dg == dh {
		goto aC
	}
	bd = b + 16
	be = 0
	y = g
	bf = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	di = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	bg = 0
	z = Fn5785(m, y, bd, bf, bg)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == bg {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	T = 0
	if z == T {
		bL = D
		bM = T
		goto w
	}
	bn = Fn6021(m, l0, z, b+28)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	if bn == 1 {
		goto aE
	}
	bq = 0
	if bn != 0 {
		j = bq
		k = bq
		l = D
		n = T
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	if bs == 0 {
		bG = U
		goto G
	}
	goto e
aA:
	df = m.Env.PyObject_GetAttr(m, p, a5)
	a = m.M
	t = df
	goto aB
aC:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
aG:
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
	bd = b + 12
	be = E
	y = S
	bf = 3
	goto aD
aE:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
av:
	dm = m.Env.PyObject_GetAttr(m, V, bv)
	a = m.M
	h = dm
	goto aw
}
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	ds = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 21592
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, L+102398, b+48)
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
	Fn5790(m, cw+82744, 575, cw+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab + 21592
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ab+102398, b+80)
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[68])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[70])))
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
	Fn5790(m, a5+82744, 576, a5+1713)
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
	cF = Fn5908(m, l3, aL, b+104, aj, b+120, l2, K, cE+82777, aj)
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
	cA = Fn5908(m, l3, aL, b+104, ag, b+120, l2, K, cz+82777, ag)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[71])))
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
	Fn5790(m, a8+82744, 577, a8+1713)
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
	cT = m.G12
	if a9 == cT {
		goto aj
	}
	cU = m.G29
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
	cY = m.G12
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
	c3 = m.G29
	if bv == c3 {
		goto aq
	}
	c4 = m.G12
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
	bV = Fn5916(m, j, C)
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
	Fn5790(m, ch+82744, ce, ch+1713)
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
	dl = Fn5917(m)
	a = m.M
	if dl != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	b2 = m.G1
	if k != 0 {
		goto az
	}
	b3 = 21592
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2 + b3
	dm = m.G35
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, b2+44210, b+32)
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
	dg = m.G23
	bW = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bW {
		goto aC
	}
	dh = m.G23
	*(*int32)(unsafe.Add(a, uint32(dh))) = bW + 1
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	di = m.G23
	if 1073741823 < bX {
		n = di
		o = j
		p = l
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	dj = m.G23
	if bY != 0 {
		n = dj
		o = j
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dk = m.G23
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
	bq = m.G24
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		bt = bq
		goto aD
	}
	bs = m.G24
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
	c0 = m.G30
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn5825(m, bn, c1)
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
	c7 = m.G35
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, c6+102482, b)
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
	bD = 21592
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC + bD
	da = m.G35
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, bC+44210, b+16)
	a = m.M
	y = c
	q = d
	z = e
	A = f
	goto a
aJ:
	bD = 102944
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
	df = Fn5914(m, de, 2)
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
	b3 = 102944
	goto aA
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, cF, b, g, cG, cH, aO, cI, cJ, cK, cL, aP, av, cM, aQ, cN int32
	var cO, i, aR, N, aS, aT, cP, cQ, B, aU, aV, aW, aX, aY, aZ, cR int32
	var cS, a0, a1, a2, a3, a4, cT, aw, cU, O, a5, a6, cV, cW, cX, a7 int32
	var j, a8, cY, cZ, a9, ba, bb, bc, bd, Y, be, bf, bg, bh, c0, bi int32
	var c1, ax, Z, aa, ab, bj, c, ac, P, p, c2, c3, bk, c4, ay, bl int32
	var az, bm, aA, bn, aB, bo, bp, c5, c6, c7, bq, br, bs, w, bt, ad int32
	var l, aC, bu, bv, c8, c9, da, bw, db, dc, dd, de, bx, df, dg, dh int32
	var di, dj, dk, Q, by, bz, bA, bB, bC, bD, aD, bE, bF, bG, ae, af int32
	var bH, bI, dl, bJ, aE, dm, bK, dn, do, n, bL, bM, bN, dp, dq, dr int32
	var k, bO, aF, bP, bQ, bR, bS, ds, dt, bT, bU, bV, bW, bX, ag, du int32
	var bY, dv, aG, ah, ai, aj, bZ, ak, d, R, q, dw, dx, b0, dy, aH int32
	var b1, aI, b2, aJ, b3, aK, b4, b5, dz, dA, dB, b6, b7, b8, b9, al int32
	var am, ca, cb, C, cc, cd, dC, dD, an, ce, cf, cg, D, ch, ci, dE int32
	var dF, aL, cj, ck, cl, o, S, cm, ao, cn, dG, dH, co, cp, cq, cr int32
	var dI, x, E, F, G, H, cs, ct, ap, aq, ar, as, at, r, s, t int32
	var u, v, cu, cv, T, U, V, W, I, J, K, L, cw, cx, y, z int32
	var A, cy, cz, cA, cB, e, f, h, dJ, cC, X, au, aM, dK, cD, cE int32
	aN = 0
	cF = m.G0
	b = cF - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cG {
	case 0:
		goto O
	case 1:
		goto P
	default:
		cD = b
		cE = aN
	}
Q:
	m.G0 = cD + 16
	return cE
u:
	dK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	cD = aM
	cE = dK
	goto Q
e:
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = -1
	Fn7481(m, X)
	a = m.M
	aM = au
	goto u
a:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dJ == 0 {
		X = e
		au = f
		goto e
	}
	Fn7673(m, 0)
	a = m.M
	cC = m.G1
	Fn7453(m, cC+54035, h, cC+996)
	a = m.M
	X = e
	au = f
	goto e
f:
	if A == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if y == 0 {
		e = l0
		f = b
		h = z
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		e = l0
		f = b
		h = z
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		e = l0
		f = b
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = l0
	f = b
	h = z
	goto a
g:
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		y = I
		z = J
		A = L
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		y = I
		z = J
		A = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = I
	z = J
	A = L
	goto f
h:
	if V == 0 {
		y = T
		z = U
		A = W
		goto f
	}
	I = T
	J = U
	K = V
	L = W
	goto g
b:
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		T = r
		U = s
		V = t
		W = u
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		T = r
		U = s
		V = t
		W = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	T = r
	U = s
	V = t
	W = u
	goto h
m:
	if at == 0 {
		T = ap
		U = aq
		V = ar
		W = as
		goto h
	}
	r = ap
	s = aq
	t = ar
	u = as
	v = at
	goto b
c:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cs {
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ct
	if ct != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	ap = 0
	aq = E
	ar = F
	as = G
	at = H
	goto m
d:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		X = l0
		au = b
		goto e
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = cr + 1
	X = l0
	au = b
	goto e
i:
	p = ac
n:
	if P != 0 {
		goto R
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G12
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c2 != c3 {
		goto S
	}
	if bk <= p {
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c4+p<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bl < 1073741824 {
		aA = ay
		bn = bl
		goto w
	}
	aB = ay
x:
	bG = aB
	ae = p + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bG
	if af == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	dl = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[72])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bK == 0 {
		goto U
	}
	dn = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, aE, bJ)
	a = m.M
	n = dn
V:
	bL = 352
	bM = 0
	if n != 0 {
		goto W
	}
	I = 0
	J = bL
	K = c
	L = bM
	goto g
y:
	if 1073741823 < ax {
		c = Z
		ac = aa
		P = ab
		goto i
	}
	bj = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		c = Z
		ac = aa
		P = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = Z
	ac = aa
	P = ab
	goto i
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	if bi != 0 {
		goto Y
	}
	x = j
	E = bd
	F = Y
	G = bc
	H = 0
	goto c
z:
	bh = 0
	x = be
	E = bf
	F = bh
	G = bg
	H = bh
	goto c
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cY = m.G12
	if a8 == cY {
		goto Z
	}
	cZ = m.G29
	if a8 != cZ {
		goto aa
	}
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 <= 1073741823 {
		goto ab
	}
	c = j
	ac = 0
	P = 0
	goto i
P:
	if l2 != 0 {
		goto d
	}
	e = l0
	f = b
	h = 354
	goto a
O:
	cH = m.G5
	if l2 == cH {
		goto ac
	}
	aO = 348
	if l2 == 0 {
		e = l0
		f = b
		h = aO
		goto a
	}
	cI = m.G1
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetString(m, cK, cI+56199)
	a = m.M
	e = l0
	f = b
	h = aO
	goto a
ac:
	cL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[73])))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aQ == 0 {
		goto ad
	}
	cN = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, av, aP)
	a = m.M
	i = cN
ae:
	if i != 0 {
		goto af
	}
	e = l0
	f = b
	h = 349
	goto a
ad:
	cO = m.Env.PyObject_GetAttr(m, av, aP)
	a = m.M
	i = cO
	goto ae
af:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
ag:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		aS = 0
		r = aS
		s = 349
		t = i
		u = aS
		v = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	aT = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	B = m.Env.PyObject_VectorcallMethod(m, cQ, b, int32(-2147483645), int32(0))
	a = m.M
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
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if B == 0 {
		e = l0
		f = b
		h = 349
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[76])))
	a0 = m.Env.PySequence_Contains(m, B, cS)
	a = m.M
	if !(0 <= a0) {
		be = B
		bf = 349
		bg = 0
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if a0 != 1 {
		goto d
	}
	a3 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if a3 == 0 {
		e = l0
		f = b
		h = 350
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a3
	a4 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[77])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[78])))
	cU = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, cT, aw, cU)
	a = m.M
	if O == 0 {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a5 {
		j = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a5 + 1
	j = O
	goto p
ah:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto E
	}
	cV = m.G17
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a6, cW)
	a = m.M
	if cX != 0 {
		goto ai
	}
	e = l0
	f = b
	h = 351
	goto a
E:
	a7 = Fn7469(m, aw)
	a = m.M
	if a7 != 0 {
		j = a7
		goto p
	}
	e = l0
	f = b
	h = 351
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aa:
	bc = 0
	bd = 351
	Y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if Y != 0 {
		goto X
	}
	be = j
	bf = bd
	bg = bc
	goto z
ab:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	bb = 0
	ax = ba
	Z = j
	aa = bb
	ab = bb
	goto y
Y:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = c1
	Z = Y
	aa = -1
	ab = bi
	goto y
j:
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
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bt + 1
aj:
	ad = 354
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ak
	}
	aC = 0
	r = aC
	s = ad
	t = aC
	u = aC
	v = w
	goto b
R:
	bo = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bo != 0 {
		bG = bo
		ae = p
		goto T
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto j
	}
	c5 = m.G30
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = Fn7504(m, bp, c6)
	a = m.M
	if c7 != 0 {
		goto al
	}
	bq = 0
	I = bq
	J = 351
	K = c
	L = bq
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bn + 1
	aB = aA
	goto x
S:
	if bk <= p {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+16+p<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bm {
		aB = az
		goto x
	}
	aA = az
	bn = bm
	goto w
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ak:
	bu = 0
	bv = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[79])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[76])))
	da = m.Env.PyDict_SetItem(m, l, c8, c9)
	a = m.M
	if !(bu <= da) {
		r = l
		s = ad
		t = 0
		u = bu
		v = w
		goto b
	}
	bw = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[80])))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = m.Env.PyDict_SetItem(m, l, dc, dd)
	a = m.M
	if !(bw <= de) {
		r = l
		s = ad
		t = 0
		u = bw
		v = w
		goto b
	}
	bx = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[72])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	di = m.Env.PyDict_SetItem(m, l, dg, dh)
	a = m.M
	if !(bx <= di) {
		r = l
		s = ad
		t = 0
		u = bx
		v = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Q = m.Env.PyObject_VectorcallMethod(m, dk, b, int32(-2147483646), int32(0))
	a = m.M
	Fn7430(m, w)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bA = 354
	if Q == 0 {
		e = l0
		f = b
		h = bA
		goto a
	}
	bB = Fn7681(m, l0, Q, b+12)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if bB == 1 {
		goto am
	}
	if bB != 0 {
		e = l0
		f = b
		h = bA
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto d
am:
	Fn7492(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aM = b
	goto u
U:
	do = m.Env.PyObject_GetAttr(m, aE, bJ)
	a = m.M
	n = do
	goto V
W:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bN + 1
an:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	k = m.Env.PyObject_VectorcallMethod(m, dr, b, int32(-2147483646), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto q
	}
	aF = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		bQ = aF
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP
ao:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if k == 0 {
		I = 0
		J = bL
		K = c
		L = bM
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ds = m.G12
	if bS == ds {
		goto ap
	}
	dt = m.G29
	if bS != dt {
		goto aq
	}
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if bT <= 1073741823 {
		goto ar
	}
	ak = 0
	d = k
	R = 0
r:
	q = ak
s:
	if R != 0 {
		goto as
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw != dx {
		goto at
	}
	if b0 <= q {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dy+q<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if b1 < 1073741824 {
		aJ = aH
		b3 = b1
		goto I
	}
	aK = aH
J:
	b9 = aK
	al = q + 1
au:
	am = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b9
	if am == 0 {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ca {
		goto t
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cb
	if cb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cc + 1
av:
	cd = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	an = m.Env.PyObject_VectorcallMethod(m, dD, b, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if an != 0 {
		goto aw
	}
	cg = 0
	ap = cg
	aq = 353
	ar = c
	as = cg
	at = d
	goto m
L:
	if 1073741823 < aG {
		ak = ah
		d = ai
		R = aj
		goto r
	}
	bZ = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		ak = ah
		d = ai
		R = aj
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ak = ah
	d = ai
	R = aj
	goto r
aq:
	bW = 0
	bX = 352
	ag = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if ag != 0 {
		goto ax
	}
	x = k
	E = bX
	F = c
	G = bW
	H = 0
	goto c
ar:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	bV = 0
	aG = bU
	ah = bV
	ai = k
	aj = bV
	goto L
ax:
	du = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(du)+112))
	if bY == 0 {
		x = k
		E = bX
		F = c
		G = bW
		H = ag
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = dv
	ah = -1
	ai = ag
	aj = bY
	goto L
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		p = ae
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		p = ae
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = ae
	goto n
as:
	b4 = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b4 != 0 {
		b9 = b4
		al = q
		goto au
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto k
	}
	dz = m.G30
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = Fn7504(m, b5, dA)
	a = m.M
	if dB != 0 {
		goto ay
	}
	b6 = 0
	r = b6
	s = 352
	t = c
	u = b6
	v = d
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b3 + 1
	aK = aJ
	goto J
at:
	if b0 <= q {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b2 {
		aK = aI
		goto J
	}
	aJ = aI
	b3 = b2
	goto I
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aw:
	D = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ch {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ch + 1
az:
	ci = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	aL = m.Env.PyObject_VectorcallMethod(m, dF, b, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	cl = 353
	if aL == 0 {
		x = an
		E = cl
		F = c
		G = 0
		H = d
		goto c
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		x = an
		E = cl
		F = c
		G = aL
		H = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = an
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if cm <= ao {
		goto N
	}
	if ao <= cm>>1 {
		goto N
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ao + 1
	dG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(dG+ao<<2))) = o
aB:
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		q = al
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		q = al
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = al
	goto s
N:
	dH = m.Env.PyList_Append(m, S, o)
	a = m.M
	if dH != -1 {
		goto aB
	}
	ap = o
	aq = 353
	ar = c
	as = 0
	at = d
	goto m
}
func Fn7985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bX, b, d, bY, bZ, ae, b0, b1, b2, J, af, b3, b4, ag, b5 int32
	var b6, b7, e, F, b8, x, b9, ca, K, cb, cc, cd, ce, n, cf, cg int32
	var ch, ci, cj, L, ah, ai, y, aj, ak, s, al, ck, cl, cm, am, an int32
	var ao, N, ap, aq, O, ar, cn, f, g, P, as, co, cp, cq, cr, at int32
	var Q, cs, au, ct, cu, p, cv, cw, cx, av, aw, cy, ax, R, cz, ay int32
	var cA, cB, q, cC, cD, cE, az, aA, cF, cG, S, T, aB, aC, aD, aE int32
	var z, aF, t, aG, A, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, U int32
	var aR, aS, G, aT, aU, aV, aW, V, aX, cH, h, aY, i, W, aZ, cI int32
	var cJ, cK, cL, a0, X, cM, a1, cN, cO, r, cP, cQ, cR, B, a2, a3 int32
	var a4, a5, a6, cS, cT, Y, Z, a7, a8, a9, ba, C, bb, u, bc, D int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, aa, bn, bo, cU, bp, ab int32
	var cV, bq, cW, H, br, bs, cX, v, bt, bu, cY, w, bv, bw, cZ, c0 int32
	var E, bx, by, bz, bA, bB, bC, ac, bD, bE, bF, bG, c1, I, bH, bI int32
	var o, bJ, bK, bL, bM, bN, bO, bP, bQ, j, k, l, bR, bS, bT, bU int32
	var c, c2, bV, c3, bW int32
	ad = 0
	bX = m.G0
	b = bX - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bY {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	default:
		bW = ad
	}
U:
	m.G0 = b + 16
	return bW
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bW = c3
	goto U
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7754(m, l0)
	a = m.M
	goto e
a:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c2 == 0 {
		goto f
	}
	Fn7981(m, 0)
	a = m.M
	bV = m.G1
	Fn7741(m, bV+92072, c, bV+1683)
	a = m.M
	goto f
b:
	if j == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if l == 0 {
		c = k
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		c = k
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = k
	goto a
p:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	j = bO
	k = bP
	l = bQ
	goto b
c:
	bJ = 171
	if f == 0 {
		j = g
		k = bJ
		l = o
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		j = g
		k = bJ
		l = o
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	bM = 171
	if bL != 0 {
		j = g
		k = bM
		l = o
		goto b
	}
	bN = f
	bO = g
	bP = bM
	bQ = o
	goto p
q:
	o = 0
	goto c
V:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
d:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		goto f
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = bG + 1
	goto f
r:
	if v != 0 {
		goto W
	}
	c = 174
	goto a
X:
	cX = m.Env.PyObject_GetAttr(m, ab, bp)
	a = m.M
	v = cX
	goto r
Y:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
s:
	cU = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[86])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bq == 0 {
		goto X
	}
	cW = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, ab, bp)
	a = m.M
	v = cW
	goto r
t:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aX {
		h = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aX + 1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = cH
Z:
	aY = 172
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aa
	}
	j = h
	k = aY
	l = 0
	goto b
u:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		c = F
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = F
	goto a
T:
	if l2 != 0 {
		goto d
	}
	c = 175
	goto a
S:
	if l2 != 0 {
		goto s
	}
	c = 172
	goto a
R:
	if l2 != 0 {
		goto t
	}
	c = 171
	goto a
Q:
	bZ = m.G5
	if l2 == bZ {
		goto ab
	}
	ae = 168
	if l2 == 0 {
		c = ae
		goto a
	}
	b0 = m.G1
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+56199)
	a = m.M
	c = ae
	goto a
ab:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b3 = m.G9
	b4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[85])))
	if af == b3 {
		goto ac
	}
	b5 = m.G33
	if af != b5 {
		goto ad
	}
ac:
	b6 = Fn7979(m, J, ag)
	a = m.M
	e = b6
ae:
	F = 169
	if e == 0 {
		c = F
		goto a
	}
	b8 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[87])))
	b9 = m.G5
	if x != b9 {
		goto af
	}
	ca = m.G5
	if e != ca {
		goto g
	}
	y = 1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if y == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	am = m.Env.PyObject_VectorcallMethod(m, cm, b+4, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if am != 0 {
		goto ah
	}
	c = 170
	goto a
ad:
	b7 = m.Env.PyObject_GetItem(m, J, ag)
	a = m.M
	e = b7
	goto ae
g:
	n = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if n == 0 {
		goto u
	}
	cf = m.G23
	if n == cf {
		goto x
	}
	cg = m.G24
	if n == cg {
		goto x
	}
	ch = m.G5
	if n != ch {
		goto ai
	}
x:
	ci = m.G23
	L = base.B2i32(n == ci)
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto y
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if L < 0 {
		goto u
	}
	y = L
	goto h
af:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = m.G22
	if K == cb {
		goto g
	}
	cc = m.G25
	if K != cc {
		goto ak
	}
	if e != x {
		goto g
	}
	y = 1
	goto h
ak:
	cd = m.G11
	if K != cd {
		goto g
	}
	if e == x {
		y = 1
		goto h
	}
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto h
ai:
	cj = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	L = cj
	goto aj
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		f = O
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = cn
al:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto q
	}
	P = 0
	as = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[85])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[89])))
	cq = m.Env.PyDict_SetItem(m, g, co, cp)
	a = m.M
	if cq < P {
		o = P
		goto c
	}
	cr = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[90])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if au == 0 {
		goto am
	}
	ct = m.T0[au].(func(*base.Module, int32, int32) int32)(m, Q, at)
	a = m.M
	p = ct
an:
	if p == 0 {
		o = P
		goto c
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[91])))
	cx = m.Env.PyDict_SetItem(m, g, cw, p)
	a = m.M
	if 0 <= cx {
		goto ao
	}
	o = p
	goto c
ah:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = am
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto i
am:
	cu = m.Env.PyObject_GetAttr(m, Q, at)
	a = m.M
	p = cu
	goto an
ao:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	cy = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if ay == 0 {
		goto ap
	}
	cA = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, R, ax)
	a = m.M
	q = cA
aq:
	if q == 0 {
		goto q
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[93])))
	cE = m.Env.PyDict_SetItem(m, g, cD, q)
	a = m.M
	if cE < 0 {
		o = q
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cG = m.G28
	if cF == cG {
		goto ar
	}
	z = f
	aF = b + 8
	t = 0
	aG = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	A = Fn7732(m, z, aF, aG)
	a = m.M
	if t == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	aN = 171
	if A == 0 {
		c = aN
		goto a
	}
	aO = Fn7980(m, l0, A, b+12)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if aO == 1 {
		goto at
	}
	if aO != 0 {
		c = aN
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto t
ap:
	cB = m.Env.PyObject_GetAttr(m, R, ax)
	a = m.M
	q = cB
	goto aq
ar:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
au:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
av:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto F
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	z = S
	aF = b + 4
	t = T
	aG = 2
	goto as
at:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
aa:
	W = 0
	aZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[85])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[94])))
	cK = m.Env.PyDict_SetItem(m, i, cI, cJ)
	a = m.M
	if cK < W {
		B = W
		goto G
	}
	cL = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[95])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a1 == 0 {
		goto aw
	}
	cN = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, X, a0)
	a = m.M
	r = cN
ax:
	if r == 0 {
		B = W
		goto G
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[95])))
	cR = m.Env.PyDict_SetItem(m, i, cQ, r)
	a = m.M
	if 0 <= cR {
		goto ay
	}
	B = r
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		j = h
		k = aY
		l = B
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	a4 = 172
	if a3 != 0 {
		j = h
		k = a4
		l = B
		goto b
	}
	bN = i
	bO = h
	bP = a4
	bQ = B
	goto p
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = m.G28
	if cS == cT {
		goto az
	}
	C = h
	bb = b + 8
	u = 0
	bc = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	D = Fn7732(m, C, bb, bc)
	a = m.M
	if u == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bj = 172
	if D == 0 {
		c = bj
		goto a
	}
	bk = Fn7980(m, l0, D, b+12)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if bk == 1 {
		goto Y
	}
	if bk != 0 {
		c = bj
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto s
aw:
	cO = m.Env.PyObject_GetAttr(m, X, a0)
	a = m.M
	r = cO
	goto ax
az:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto M
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	C = Y
	bb = b + 4
	u = Z
	bc = 2
	goto aA
W:
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	cY = m.G5
	if v == cY {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
aD:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	E = m.Env.PyObject_VectorcallMethod(m, c0, b+4, int32(-2147483647), bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	bz = 175
	if E == 0 {
		c = bz
		goto a
	}
	bA = Fn7980(m, l0, E, b+12)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if bA == 1 {
		goto V
	}
	if bA != 0 {
		c = bz
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bE
	if bE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cu, d, cv, r, y, aP, cw, cx, cy, aQ, cz, cA, aR, aS, R, cB int32
	var aT, e, an, aU, s, cC, cD, aV, cE, ao, aW, ap, aX, aq, aY, ar int32
	var aZ, a0, cF, cG, cH, a1, a2, a3, a4, a5, g, a6, a7, cI, cJ, a8 int32
	var a9, S, ba, cK, bb, as, bc, bd, C, cL, cM, cN, cO, at, be, bf int32
	var cP, cQ, cR, T, bg, au, bh, av, bi, bj, D, E, bk, bl, h, bm int32
	var bn, cS, aw, l, F, bo, cT, cU, bp, bq, br, bs, bt, G, H, U int32
	var bu, bv, V, bw, bx, c, I, cV, b, by, cW, cX, ax, cY, bz, i int32
	var cZ, c0, c1, c2, c3, W, bA, bB, c4, bC, c5, J, ay, bD, az, bE int32
	var bF, bG, bH, K, bI, bJ, aA, aB, aC, c6, c7, aD, bK, c8, aE, c9 int32
	var bL, j, da, db, dc, dd, de, X, bM, bN, df, dg, dh, bO, di, dj int32
	var bP, dk, Y, aF, Z, dl, dm, aG, bQ, dn, aa, bR, do, ab, aH, ac int32
	var dp, bS, dq, aI, dr, ad, bT, ds, bU, dt, ae, aJ, af, bV, du, bW int32
	var dv, aK, dw, ag, bX, dx, ah, aL, ai, bY, dy, dz, aM, dA, aj, bZ int32
	var k, dB, dC, dD, dE, dF, ak, b0, b1, aN, aO, n, b2, dG, dH, L int32
	var b3, al, f, dI, b4, dJ, b5, dK, b6, dL, dM, b7, b8, b9, ca, dN int32
	var cb, cc, dO, dP, dQ, cd, z, ce, t, u, v, cf, N, am, O, P int32
	var Q, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, o, p, dR, cq, cr int32
	var q, w, x, cs, ct int32
	var dS, dT, A, B float64
	_, _, _, _ = cy, cO, cR, dQ
	cu = m.G0
	d = cu - 64
	m.G0 = d
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cv != 0 {
		cs = d
		ct = 0
		goto N
	}
	if l2 == 0 {
		o = l0
		p = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if y != 0 {
		goto O
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 95682
	cw = m.G43
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, aP+7274, d)
	a = m.M
	o = l0
	p = d
e:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dR != 0 {
		goto P
	}
	q = o
	w = p
	x = 0
f:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	Fn7754(m, q)
	a = m.M
	cs = w
	ct = x
N:
	m.G0 = cs + 64
	return ct
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = m.G12
	if aQ == cz {
		goto Q
	}
	cA = m.G29
	if aQ != cA {
		goto R
	}
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		aS = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	aS = 0
S:
	e = y
	an = aS
	aU = 0
T:
	s = aU
U:
	if an != 0 {
		goto V
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cD = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cC != cD {
		goto W
	}
	if aV <= s {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cE+s<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aW < 1073741824 {
		aq = ao
		aY = aW
		goto s
	}
	ar = ao
t:
	g = ar
	a6 = s + 1
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G29
	if a7 == cI {
		goto Y
	}
	cJ = m.G12
	if a7 != cJ {
		goto Z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a8 != 2 {
		C = a8
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		bb = a9
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	cK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = cK
aa:
	as = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if bc <= 1073741823 {
		av = as
		bi = S
		bj = bc
		goto v
	}
	D = as
	E = S
w:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		G = D
		H = E
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl == 0 {
		br = g
		bs = D
		bt = E
		goto x
	}
	G = D
	H = E
j:
	U = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	if V == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	c = *(*int32)(unsafe.Add(a, uint32(r)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G22
	b = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if I != cV {
		goto ab
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cW = m.G22
	if by != cW {
		goto ac
	}
	dS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(dS, dT) != 0 {
		goto a
	}
	f = 0
b:
	if f == 0 {
		s = a6
		goto U
	}
a:
	dI = m.G23
	b4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < b4 {
		goto ad
	}
	dJ = m.G23
	*(*int32)(unsafe.Add(a, uint32(dJ))) = b4 + 1
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = m.G23
	if 1073741823 < b5 {
		q = l0
		w = d
		x = dK
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	dL = m.G23
	if b6 != 0 {
		q = l0
		w = d
		x = dL
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dM = m.G23
	q = l0
	w = d
	x = dM
	goto f
y:
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if N == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cn
	if cn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if Q == 0 {
		o = l0
		p = d
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < co {
		o = l0
		p = d
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp
	if cp != 0 {
		o = l0
		p = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	o = l0
	p = d
	goto e
c:
	cf = 0
	N = t
	am = u
	O = cf
	P = v
	Q = cf
	goto y
g:
	ce = 0
	t = ce
	u = z
	v = ce
	goto c
R:
	R = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if R == 0 {
		o = l0
		p = d
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	if aT == 0 {
		z = R
		goto g
	}
	e = R
	an = aT
	aU = -1
	goto T
A:
	t = cd
	u = e
	v = 0
	goto c
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto C
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	ca = 0
	dN = Fn7958(m)
	a = m.M
	if dN != 0 {
		t = ca
		u = e
		v = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b7
	cb = m.G1
	if l != 0 {
		goto ae
	}
	cc = 21592
af:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cb + cc
	dO = m.G35
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, cb+44210, d+48)
	a = m.M
	t = ca
	u = e
	v = l
	goto c
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a3 = m.G24
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		q = l0
		w = d
		x = a3
		goto f
	}
	a5 = m.G24
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 + 1
	q = l0
	w = d
	x = a5
	goto f
V:
	aZ = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aZ != 0 {
		g = aZ
		a6 = s
		goto X
	}
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto i
	}
	cF = m.G30
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn7778(m, a0, cG)
	a = m.M
	if cH == 0 {
		z = e
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
	ar = aq
	goto t
W:
	if aV <= s {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+16+s<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		ar = ap
		goto t
	}
	aq = ap
	aY = aX
	goto s
x:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	G = bs
	H = bt
	goto j
Z:
	h = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if h == 0 {
		cd = g
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	l = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l != 0 {
		goto ag
	}
	b7 = 0
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	D = av
	E = bi
	goto w
ah:
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
ai:
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= bh {
		D = au
		E = T
		goto w
	}
	av = au
	bi = T
	bj = bh
	goto v
u:
	if C < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	cL = m.G1
	cM = m.G35
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+102482, d+16)
	a = m.M
	t = g
	u = e
	v = 0
	goto c
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bd == 2 {
		goto ah
	}
	C = bd
	goto u
aj:
	at = 0
	if C < at {
		t = g
		u = e
		v = at
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	be = m.G1
	if C == 1 {
		goto ak
	}
	bf = 21592
al:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = be + bf
	cP = m.G35
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, be+44210, d+32)
	a = m.M
	t = g
	u = e
	v = at
	goto c
ak:
	bf = 102944
	goto al
ag:
	F = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if F == 0 {
		b7 = 1
		goto B
	}
	bo = 0
	cT = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn7969(m, cT)
	a = m.M
	if cU < bo {
		N = bo
		am = e
		O = F
		P = l
		Q = h
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		G = F
		H = l
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		G = F
		H = l
		goto j
	}
	br = h
	bs = F
	bt = l
	goto x
k:
	f = int32(uint32(al^-1) >> 31)
	goto b
q:
	if L == 0 {
		goto a
	}
	if J&2 != 0 {
		goto am
	}
	b3 = L
an:
	al = b3
	goto k
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = dG - dH
	goto q
d:
	b2 = 0
	if n < b2 {
		cd = b2
		goto A
	}
	f = n
	goto b
r:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	n = aO
	goto d
h:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(5))
	a = m.M
	if k == 0 {
		z = e
		goto g
	}
	dB = m.G23
	if k == dB {
		goto F
	}
	dC = m.G24
	if k == dC {
		goto F
	}
	dD = m.G5
	if k != dD {
		goto ap
	}
F:
	dE = m.G23
	ak = base.B2i32(k == dE)
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		n = ak
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		n = ak
		goto d
	}
	aN = k
	aO = ak
	goto r
ab:
	c4 = m.G25
	if I != c4 {
		goto ar
	}
	if c == b {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = m.G25
	if bC != c5 {
		goto as
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != ay {
		goto at
	}
	K = int32(uint32(J) >> 3)
au:
	if K == 0 {
		goto a
	}
	if K == 1 {
		goto ao
	}
	bI = K << 2
	bJ = 8
	aA = b + bI + bJ
	aB = K
	aC = c + bI + bJ
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aD = c6 - c7
	if uint32(aB) < 2 {
		L = aD
		goto q
	}
	bK = -4
	if aD == 0 {
		aA = aA + bK
		aB = aB + -1
		aC = aC + bK
		goto av
	}
	L = aD
	goto q
ac:
	cX = m.G25
	if by != cX {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ax) {
		goto aw
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ge(A, base.F64_convert_i32_s(cY*(1-ax&3))) != 0 {
		goto a
	}
	f = 0
	goto b
aw:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto ax
	}
	if base.F64_ge(A, float64(0)) != 0 {
		goto a
	}
	f = 0
	goto b
ax:
	bz = ax & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto ay
	}
	if 1 < uint32(bz) {
		goto a
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		f = 0
		goto b
	}
az:
	i = m.Env.PyObject_RichCompare(m, c, b, int32(5))
	a = m.M
	if i == 0 {
		z = e
		goto g
	}
	cZ = m.G23
	if i == cZ {
		goto G
	}
	c0 = m.G24
	if i == c0 {
		goto G
	}
	c1 = m.G5
	if i != c1 {
		goto aA
	}
G:
	c2 = m.G23
	W = base.B2i32(i == c2)
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		n = W
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB == 0 {
		aN = i
		aO = W
		goto r
	}
	n = W
	goto d
ay:
	if bz == 0 {
		f = 0
		goto b
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto az
aA:
	c3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	W = c3
	goto aB
ar:
	df = m.G11
	if I != df {
		goto aC
	}
	if c == b {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = m.G11
	if dg != dh {
		goto h
	}
	bO = m.Env.PyUnicode_Compare(m, c, b)
	a = m.M
	if bO != -1 {
		goto aD
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		z = e
		goto g
	}
aD:
	f = int32(uint32(bO^-1) >> 31)
	goto b
as:
	c8 = m.G22
	if bC != c8 {
		goto h
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aE) {
		goto aE
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(B, base.F64_convert_i32_s(c9*(1-aE&3))) != 0 {
		goto a
	}
	f = 0
	goto b
at:
	bD = 3
	az = J & bD
	bE = ay & bD
	if !(uint32(az) <= uint32(bE)) {
		al = -1
		goto k
	}
	if !(uint32(bE) <= uint32(az)) {
		al = 1
		goto k
	}
	bF = 3
	bG = int32(uint32(J) >> (uint(bF) % 32))
	bH = (bG - int32(uint32(ay)>>(uint(bF)%32))) * (1 - az)
	if bH != 0 {
		al = bH
		goto k
	}
	K = bG
	goto au
aE:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto aF
	}
	if base.F64_le(B, float64(0)) != 0 {
		goto a
	}
	f = 0
	goto b
aF:
	bL = aE & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aG
	}
	if uint32(bL) <= 1 {
		goto aH
	}
	f = 0
	goto b
H:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(5))
	a = m.M
	if j == 0 {
		z = e
		goto g
	}
	da = m.G23
	if j == da {
		goto I
	}
	db = m.G24
	if j == db {
		goto I
	}
	dc = m.G5
	if j != dc {
		goto aI
	}
I:
	dd = m.G23
	X = base.B2i32(j == dd)
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		n = X
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN == 0 {
		aN = j
		aO = X
		goto r
	}
	n = X
	goto d
aH:
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto H
aG:
	if bL == 0 {
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) == 0 {
		goto H
	}
	f = 0
	goto b
aI:
	de = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	X = de
	goto aJ
aC:
	dj = m.G10
	if I != dj {
		goto aK
	}
	if c == b {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = m.G10
	if bP != dk {
		goto aL
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y < aF {
		goto aM
	}
	Z = aF
aN:
	if Z != 0 {
		goto aO
	}
	if Y != 0 {
		goto a
	}
	f = 0
	goto b
aK:
	ds = m.G26
	if I != ds {
		goto h
	}
	if c == b {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G26
	if bU != dt {
		goto aP
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae < aJ {
		goto aQ
	}
	af = aJ
aR:
	if af != 0 {
		goto aS
	}
	if ae != 0 {
		goto a
	}
	f = 0
	goto b
aL:
	do = m.G26
	if bP != do {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab < aH {
		goto aT
	}
	ac = aH
aU:
	if ac != 0 {
		goto aV
	}
	if ab != 0 {
		goto a
	}
	f = 0
	goto b
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aG = dl - dm
	if Z < 2 {
		aa = aG
		goto J
	}
	if aG != 0 {
		aa = aG
		goto J
	}
	bQ = 16
	dn = m.Env.Memcmp(m, c+bQ, b+bQ, Z)
	a = m.M
	aa = dn
J:
	if aa != 0 {
		goto aW
	}
	bR = Y - aF
aX:
	if -1 < bR {
		goto a
	}
	f = 0
	goto b
aM:
	Z = Y
	goto aN
aW:
	bR = aa
	goto aX
aV:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	aI = dp - dq
	if ac < 2 {
		ad = aI
		goto K
	}
	if aI != 0 {
		ad = aI
		goto K
	}
	dr = m.Env.Memcmp(m, c+16, bS, ac)
	a = m.M
	ad = dr
K:
	if ad != 0 {
		goto aY
	}
	bT = ab - aH
aZ:
	if -1 < bT {
		goto a
	}
	f = 0
	goto b
aT:
	ac = ab
	goto aU
aY:
	bT = ad
	goto aZ
aP:
	dx = m.G10
	if bU != dx {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah < aL {
		goto a0
	}
	ai = aL
a1:
	if ai != 0 {
		goto a2
	}
	if ah != 0 {
		goto a
	}
	f = 0
	goto b
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	aK = du - dv
	if af < 2 {
		ag = aK
		goto L
	}
	if aK != 0 {
		ag = aK
		goto L
	}
	dw = m.Env.Memcmp(m, bV, bW, af)
	a = m.M
	ag = dw
L:
	if ag != 0 {
		goto a3
	}
	bX = ae - aJ
a4:
	if -1 < bX {
		goto a
	}
	f = 0
	goto b
aQ:
	af = ae
	goto aR
a3:
	bX = ag
	goto a4
a2:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aM = dy - dz
	if ai < 2 {
		aj = aM
		goto M
	}
	if aM != 0 {
		aj = aM
		goto M
	}
	dA = m.Env.Memcmp(m, bY, b+16, ai)
	a = m.M
	aj = dA
M:
	if aj != 0 {
		goto a5
	}
	bZ = ah - aL
a6:
	if -1 < bZ {
		goto a
	}
	f = 0
	goto b
a0:
	ai = ah
	goto a1
a5:
	bZ = aj
	goto a6
ap:
	dF = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ak = dF
	goto aq
am:
	b3 = 0 - L
	goto an
ae:
	cc = 102944
	goto af
P:
	cq = 0
	Fn7981(m, cq)
	a = m.M
	cr = m.G1
	Fn7741(m, cr+26275, 565, cr+1683)
	a = m.M
	q = o
	w = p
	x = cq
	goto f
}
func Fn8333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 16508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21592
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, H+102398, b)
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
	Fn8113(m, bQ+16490, 93, bQ+2298)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 16508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 21592
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, V+102398, b+32)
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
	b4 = m.G23
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b4 == c {
		goto v
	}
	b5 = m.G24
	if c == b5 {
		goto v
	}
	b6 = m.G5
	if c != b6 {
		goto U
	}
v:
	b7 = m.G23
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
	Fn8113(m, br+16490, l, br+2298)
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
	bY = Fn8310(m, l3, at, b+64, ag, b+80, l2, G, bX+16508, ag)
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
	bT = Fn8310(m, l3, at, b+64, ac, b+80, l2, G, bS+16508, ac)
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
	Fn8113(m, bz+16490, h, bz+2298)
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
	Fn8113(m, bu+16490, R, bu+2298)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[98])))
	al = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[99])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[100])))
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
	j = Fn8111(m, A, aS, aT, aU)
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
	ca = m.G17
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aJ, cb)
	a = m.M
	if cc != 0 {
		goto ar
	}
	l = 100
	goto b
D:
	aK = Fn8120(m, al)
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
	d = Fn8334(m, j, B, 1)
	a = m.M
	if d != 0 {
		goto av
	}
	g = q
	h = 102
	goto a
F:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[102])))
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
		cl = Fn8121(m, I, d)
		a = m.M
		e = cl
		goto H
	}
aB:
	cm = Fn8122(m, I, d)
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[103])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[104])))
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
	cr = Fn8335(m, j, B, r)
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
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[105])))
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
	cw = Fn8335(m, j, B, t)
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
func Fn9462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	c4 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21592
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, L+102398, b)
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
	Fn9284(m, bZ+83273, 564, bZ+2460)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21592
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, W+102398, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	if aB < 1 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ce != 12 {
		goto q
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109]))) = aD
	C = *(*int32)(unsafe.Add(a, uint32(aC+941972+aD<<2)+2348))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	cf = m.Env.PyObject_Init(m, C, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	g = C
P:
	ch = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[110])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[111])))
	if aL == cl {
		goto S
	}
	cn = m.G33
	if aL != cn {
		goto T
	}
S:
	co = Fn9461(m, j, aM)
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
	Fn9284(m, bH+83273, f, bH+2460)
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
	b8 = Fn9409(m, l3, aq, b+56, b+72, l2, K, b7+83425)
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
	b3 = Fn9409(m, l3, aq, b+56, b+72, l2, K, b2+83425)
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
	Fn9284(m, bO+83273, B, bO+2460)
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
	Fn9284(m, bC+83273, 572, bC+2460)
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
	aW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[112])))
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
	i = Fn9278(m, E, a3, a4)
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[113])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[114])))
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[115])))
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
	cA = m.G17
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
	aU = Fn9297(m, ag)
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
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[114])))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
	G = Fn9279(m, F+819348, ak, cK, g, cL, cM, cN)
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
	h = Fn9278(m, H, bd, be)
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
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[119])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[119])))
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
func Fn9827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c1 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54522
	cc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aC = o + 4913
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
	aE = o + 21592
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, o+102398, b)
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
	Fn9710(m, aJ+54477, 175, aJ+2355)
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
	Fn9710(m, bK+54477, t, bK+2355)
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
	Fn9710(m, bH+54477, w, bH+2355)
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
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[125])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[126])))
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bA {
		i = ah
		j = bz
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bA + 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[126])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[127])))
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
	Fn9710(m, bi+54477, 201, bi+2355)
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
	l = Fn9722(m, v, aQ, aR)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[127])))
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
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aK, ch)
	a = m.M
	if ci == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aL = Fn9729(m, ac)
	a = m.M
	if aL == 0 {
		goto o
	}
	g = aL
	goto p
h:
	aA = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	ac = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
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
	bZ = Fn9802(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, bY+54522, V)
	a = m.M
	if bZ < V {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 0 {
		W = am
		goto ag
	}
	b0 = m.G23
	an = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < an {
		goto ah
	}
	b1 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b1))) = an + 1
ah:
	ao = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	W = ao
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		X = ap
		goto ai
	}
	b2 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 54522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 102944
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, A+102398, b+32)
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
	b7 = m.G23
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ax {
		goto ap
	}
	b8 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax + 1
ap:
	ay = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	ab = ay
ao:
	if Y != 0 {
		F = Y
		G = ab
		goto h
	}
	b9 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[122])))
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
	aC = o + 5666
	goto N
O:
	aD = 1
	goto P
Q:
	aE = o + 102944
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
	aZ = Fn9828(m, n, l)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[125])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[128])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[129])))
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
	cI = m.G23
	if e == cI {
		goto J
	}
	cJ = m.G24
	if e == cJ {
		goto J
	}
	cK = m.G5
	if e != cK {
		goto aG
	}
J:
	cL = m.G23
	bj = base.B2i32(e == cL)
	goto C
aw:
	cs = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	d = cs
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G25
	cu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[126])))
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
	cA = m.G22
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
	cw = m.G25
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[126])))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[125])))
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
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	c7 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	ck = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	aE = o + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 2 {
		goto L
	}
	aF = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, o+102398, b)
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
	Fn9710(m, b4+74979, 689, b4+2355)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21592
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, I+102398, b+32)
	a = m.M
	goto e
b:
	co = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aG = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[126])))
	aH = Fn9874(m, ac, cp)
	a = m.M
	if aG <= aH {
		goto N
	}
	d = 698
a:
	bM = m.G1
	Fn9710(m, bM+74979, d, bM+2355)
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
	b9 = Fn9802(m, l3, l1+l2<<2, b+64, U, b+96, l2, P, b8+78734, U)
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
	aE = o + 5666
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	aJ = 699
	cs = m.G35
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	p = Fn9722(m, ct, b+68, -2147483647)
	a = m.M
	if p == aI {
		d = aJ
		goto a
	}
	Fn9836(m, p, 0)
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
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[133])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123])))
	ae = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[134])))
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
	t = Fn9722(m, s, aZ, a0)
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
	h = Fn9722(m, i, B, C)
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
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[136])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[137])))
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
	cw = m.G17
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aP, cx)
	a = m.M
	if cy != 0 {
		goto aq
	}
	d = 700
	goto a
F:
	aQ = Fn9729(m, ad)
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
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aT, cC)
	a = m.M
	if cD == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aU = Fn9729(m, ae)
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
	bo = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[138])))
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
	br = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[139])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[140])))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[141])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[140])))
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[125])))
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
func Fn9919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	dn = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 60819
	cz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto P
	}
	aO = r + 4913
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
	aQ = r + 21592
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, r+102398, b)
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
	Fn9710(m, aT+60809, 937, aT+2355)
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
	Fn9710(m, b9+60809, I, b9+2355)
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	aU = 950
	cF = m.G35
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	z = Fn9722(m, cG, b+60, -2147483647)
	a = m.M
	if z == an {
		G = aU
		H = an
		goto c
	}
	Z = 0
	Fn9836(m, z, Z)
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
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[140])))
	aN = Fn9874(m, c, cy)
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
	cp = Fn9802(m, l3, l1+l2<<2, b+56, aj, b+72, l2, ag, co+60819, aj)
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
	T = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[145])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 60819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 102944
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, U+102398, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[145])))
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
	aO = r + 5666
	goto Q
R:
	aP = 1
	goto S
T:
	aQ = r + 102944
	goto U
W:
	cH = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[140])))
	if c == aY {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G25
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
	ap = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[146])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a2 {
		g = b
		l = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2 + 1
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[146])))
	g = b
	l = cO
	goto a
aj:
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[123])))
	aq = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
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
	e = Fn9722(m, B, bb, bc)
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
	cK = m.G22
	if aZ == cK {
		dq = *(*float64)(unsafe.Add(a, uint32(c)+8))
		ao = base.F64_eq(dq, float64(0))
		goto x
	}
	a0 = 0
	cL = m.Env.PyObject_RichCompare(m, c, aY, int32(2))
	a = m.M
	a1 = Fn9833(m, cL)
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
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a6 = Fn9729(m, aq)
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
	cX = m.G25
	cY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[126])))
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
	c9 = m.G51
	n = Fn9722(m, c9, b+60, -2147483647)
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
	dk = m.G30
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = Fn9799(m, bT, dl)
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
	c5 = m.G22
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
	c1 = m.G25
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
	db = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[123])))
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[147])))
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
	k = Fn9722(m, E, bH, bG)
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
	dd = m.G17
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
	bB = Fn9729(m, az)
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
func Fn10589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	di = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11819
	cH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	aY = q + 4913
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
	a0 = q + 21592
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, q+102398, b)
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
	Fn10340(m, a7+11806, 1074, a7+2409)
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
	Fn10340(m, b8+11806, E, b8+2409)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[153])))
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= br {
		d = ap
		goto A
	}
	bu = br
	bv = ap
	bw = bq + 953080
Y:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	cY = *(*int32)(unsafe.Add(a, uint32(bw)))
	d = cY
A:
	bx = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[154])))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[155])))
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
	y = Fn10501(m, p, d)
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
	f = Fn10330(m, z, bF, bG)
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
	bP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[156])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[157])))
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(db)+64))
	if bT == 0 {
		goto af
	}
	dc = m.G1
	dd = m.Env.Py_EnterRecursiveCall(m, dc+10679)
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
	m.Env.PyErr_SetString(m, dh, df+42561)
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
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[154])))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[155])))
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
	bl = Fn10330(m, w, bj, bk)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[152])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[153])))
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
	cp = Fn10470(m, l3, l1+l2<<2, b+80, ac, b+64, l2, X, co+11819, ac)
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
	G = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 11819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 102944
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, H+102398, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[151])))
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
	aY = q + 5666
	goto S
T:
	aZ = 1
	goto U
V:
	a0 = q + 102944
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
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bd, cS)
	a = m.M
	if cT == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	be = Fn10347(m, am)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[152])))
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bt {
		d = aq
		goto A
	}
	bu = bt
	bv = aq
	bw = bs + 954876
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
	c1 = m.G17
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bz, c2)
	a = m.M
	if c3 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bA = Fn10347(m, ar)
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
func Fn11786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cI = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 19131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 102944
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, G+102398, b)
	a = m.M
a:
	bU = m.G1
	Fn11657(m, bU+19112, 385, bU+2701)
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
	Fn11657(m, bP+19112, 386, bP+2701)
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
	as = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[159])))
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
	c = Fn11651(m, B, aB, aC)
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
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[160])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[161])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[163])))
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
	al = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[164])))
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
	bY = Fn11740(m, l3, l1+l2<<2, b+56, V, b+52, l2, T, bX+19131, V)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 19131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 102944
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+102398, b+32)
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
	cz = m.Env.Py_EnterRecursiveCall(m, cy+10679)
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
	m.Env.PyErr_SetString(m, cD, cB+42561)
	a = m.M
I:
	A = 0
	goto E
ad:
	a3 = m.G1
	Fn11657(m, a3+19112, 387, a3+2701)
	a = m.M
	Fn11752(m, C, b+68, b+76, b+72)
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
	cs = m.G23
	if g == cs {
		goto M
	}
	ct = m.G24
	if g == ct {
		goto M
	}
	cu = m.G5
	if g != cu {
		goto aq
	}
M:
	cv = m.G23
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
	Fn11680(m, cx, j, x, y)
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
	cn = m.Env.Py_EnterRecursiveCall(m, cm+10679)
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
	m.Env.PyErr_SetString(m, cr, cp+42561)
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
