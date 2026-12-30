//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p92"
	"unsafe"
)

func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, D, b, E, j, k, n, F, G, d, e, H, I, J, f, o int32
	var c, K, p, q, L, N, r, s, t, g, O, P, Q, u, v, w int32
	var R, S, T, x, y, z, h, A, B, C, i int32
	var U int64
	_, _, _ = J, Q, T
	l = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	E = m.G1
	U = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	if l3 == l {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 70003
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b+16)
	a = m.M
a:
	C = m.G1
	Fn942(m, C+69950, 524, C+1742)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		i = h
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		i = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = h
	goto d
b:
	z = m.G1
	Fn942(m, z+69950, 524, z+1742)
	a = m.M
	h = 0
	goto g
k:
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 60489
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, w+54049, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
l:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
m:
	q = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	r = m.Env.PyObject_VectorcallMethod(m, N, b+72, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto h
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if r == 0 {
		goto b
	}
	h = r
	goto g
e:
	if l2 != 1 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto c
f:
	F = m.G1
	G = Fn1153(m, l3, l1+l2<<2, b+72, b+68, l2, j, F+70003)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + 70003
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, e+99579, b+48)
	a = m.M
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	goto f
}
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+99579, b)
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
	Fn942(m, bL+49875, 1167, bL+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 20997
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, R+99579, b+32)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[6])))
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
	ca = m.G23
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
	c = Fn931(m, u, aL, aM, ae)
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
	cb = m.G34
	if v != cb {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G34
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[7])))
	k = Fn929(m, cM)
	a = m.M
	if k == 0 {
		f = K
		goto b
	}
	cN = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[8])))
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
	cS = m.G23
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
	A = Fn931(m, z, br, bq, bs)
	a = m.M
	Fn894(m, ao)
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
	Fn983(m, A, bv, bv)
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
	Fn942(m, bC+49875, f, bC+1742)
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
	bU = Fn1153(m, l3, aq, b+56, b+72, l2, D, bT+49986)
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
	bP = Fn1153(m, l3, aq, b+56, b+72, l2, D, bO+49986)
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
	b2 = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aC, b3)
	a = m.M
	if b4 != 0 {
		goto ah
	}
	f = 1169
	goto b
B:
	aD = Fn945(m, ab)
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
	cE = m.G9
	if j == cE {
		goto D
	}
	cF = m.G10
	if j == cF {
		goto D
	}
	cG = m.G5
	if j != cG {
		goto an
	}
D:
	cH = m.G9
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
	cf = m.G12
	if v != cf {
		goto ap
	}
	G = 1
	if d == c {
		e = G
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G12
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
	cd = m.G12
	if aS != cd {
		goto d
	}
	ce = Fn1229(m, d, c)
	a = m.M
	n = ce
	goto c
ap:
	cq = m.G14
	if v != cq {
		goto au
	}
	if d != c {
		goto av
	}
	e = 1
	goto a
aq:
	cj = m.G34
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
	cl = m.G9
	if i == cl {
		goto E
	}
	cm = m.G10
	if i == cm {
		goto E
	}
	cn = m.G5
	if i != cn {
		goto aA
	}
E:
	co = m.G9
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
	cu = m.G13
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
	cs = m.G14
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
	cz = m.G36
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
	cv = m.G13
	if a7 == cv {
		cw = Fn1310(m, d, c)
		a = m.M
		e = cw
		goto a
	}
	cx = m.G36
	if a7 != cx {
		goto d
	}
	cy = Fn1311(m, d, c)
	a = m.M
	e = cy
	goto a
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = m.G36
	if a8 == cA {
		cB = Fn1312(m, d, c)
		a = m.M
		e = cB
		goto a
	}
	cC = m.G13
	if a8 != cC {
		goto d
	}
	cD = Fn1313(m, d, c)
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
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	df = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[9])))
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
	cv = Fn1673(m, l3, l1+l2<<2, b+72, 0, b+68, aH, aj, cu+49125, aI)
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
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
	Fn1535(m, cd+49107, N, cd+1545)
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
	Fn1535(m, cr+49107, 214, cr+1545)
	a = m.M
	O = ai
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah + 100125
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ah+99579, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 100125
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, R+99579, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 15672
	cD = m.G4
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, a4+99830, b+32)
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
	cM = Fn1698(m, k, be, b+92, b+88, b+84, bf)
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
	cV = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[11])))
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[12])))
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
	cG = m.G11
	cH = m.G1
	if a5 == cG {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[13])))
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
	cJ = m.G32
	if bb == cJ {
		goto L
	}
	cK = m.G31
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
		cP = Fn1539(m, c, f)
		a = m.M
		o = cP
		goto G
	}
az:
	cQ = Fn1540(m, c, f)
	a = m.M
	o = cQ
	goto G
ar:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aA
	}
	cX = m.G18
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, by, cY)
	a = m.M
	if cZ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bz = Fn1538(m, au)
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
		c2 = Fn1539(m, c, f)
		a = m.M
		u = c2
		goto K
	}
aB:
	c3 = Fn1540(m, c, f)
	a = m.M
	u = c3
	goto K
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G23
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
	c6 = Fn1528(m, K, bK, bI, bL)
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
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 67073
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
	Fn2362(m, bL+67047, 2187, bL+2486)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
m:
	bN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[19])))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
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
	di = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	f = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[22])))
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
	cv = Fn2467(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+67073, ak)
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
	Fn2362(m, ca+67047, 2223, ca+2486)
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
func Fn2538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 66894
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
	Fn2362(m, bL+66868, 2250, bL+2486)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
m:
	bN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[19])))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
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
	di = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	f = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[22])))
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
	cv = Fn2467(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+66894, ak)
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
	Fn2362(m, ca+66868, 2291, ca+2486)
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
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bN, b, bO, R, S, ab, bP, bQ, n, C, bR, bS, bT, D, ac int32
	var f, T, bU, ad, bV, ae, bW, E, bX, bY, bZ, af, ag, b0, i, b1 int32
	var ah, ai, o, b2, aj, ak, al, c, b3, am, an, p, ao, ap, aq, F int32
	var b4, q, ar, b5, G, U, as, at, au, av, y, t, aw, ax, ay, z int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, A, b6, V, r, b7, aI, W int32
	var aJ, X, aK, b8, H, d, e, aL, aM, b9, ca, I, aN, aO, aP, aQ int32
	var J, aR, aS, aT, aU, aV, aW, aX, cb, aY, cc, aZ, cd, a0, u, v int32
	var j, w, ce, a1, cf, cg, ch, a2, ci, cj, ck, cl, g, a3, a4, a5 int32
	var a6, cm, cn, co, cp, cq, Y, a7, a8, cr, K, s, a9, L, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, N, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, cs, ct, bw, cu, cv, cw, cx, x, bx, by, bz int32
	var bA, cy, cz, Z, bB, bC, cA, cB, h, O, bD, bE, l, P, bF, bG int32
	var bH, bI, bJ, k, Q, bK, bL, bM, B int32
	var cC int64
	_, _ = bT, bZ
	aa = 0
	bN = m.G0
	b = bN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bO = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == aa {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 45444
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 100125
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, E+99579, b)
	a = m.M
b:
	bM = m.G1
	Fn3082(m, bM+45432, 107, bM+2307)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto R
	}
	l = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bJ = m.G1
	Fn3082(m, bJ+45432, 109, bJ+2307)
	a = m.M
	k = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		B = k
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		B = k
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		B = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = k
	goto d
S:
	b0 = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	i = b0
	goto z
T:
	if n == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	bU = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[25])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ae == T {
		goto S
	}
	bW = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	i = bW
	goto z
x:
	if l2 != 1 {
		goto Q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	f = D
	goto h
y:
	bP = m.G1
	bQ = Fn3137(m, l3, l1+l2<<2, b+56, b+52, l2, R, bP+45444)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bQ < 0 {
		goto T
	}
	if l2 != 0 {
		f = n
		goto h
	}
	if n != 0 {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 45444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 100125
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+99579, b+32)
	a = m.M
	goto b
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto y
R:
	b1 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[26])))
	o = m.Env.X_PyType_Lookup(m, ah, ai)
	a = m.M
	if o == 0 {
		goto W
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b2)+136))
	if aj != 0 {
		goto X
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		c = o
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	c = o
A:
	b3 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[27])))
	p = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if p == 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+136))
	if ap != 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = p
	ar = ao
ab:
	b5 = m.G23
	if ar == b5 {
		goto ac
	}
	y = q
	t = 0
	aw = b + 60
	ax = -2147483648
ad:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	z = Fn3096(m, y, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if t == ay {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	if z == aD {
		goto j
	}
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
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	V = b6
ae:
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if r == 0 {
		goto af
	}
	b7 = m.G5
	if r != b7 {
		goto ag
	}
af:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aI != 0 {
		V = aI
		goto ae
	}
	W = 0
	H = W
	d = W
	e = W
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
ai:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	I = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	if I == aP {
		goto aj
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	J = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	if J == aR {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	cb = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[29])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+64))
	if aZ != 0 {
		goto ak
	}
	cd = m.Env.PyObject_Call(m, c, aY, int32(0))
	a = m.M
	x = cd
F:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if x == 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		k = I
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		k = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = I
	goto c
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		l = h
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		l = h
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = h
	goto e
n:
	h = 0
	goto a
W:
	cA = m.G4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetObject(m, cB, ai)
	a = m.M
	goto n
X:
	al = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, o, i, ah)
	a = m.M
	if al == 0 {
		goto n
	}
	c = al
	goto A
j:
	Z = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		h = Z
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		h = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = Z
	goto a
Y:
	cy = m.G4
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetObject(m, cz, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
Z:
	F = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, p, i, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	if F == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = F
	ar = b4
	goto ab
ac:
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto H
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	y = G
	t = U
	aw = b + 56
	ax = 1
	goto ad
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ + 1
an:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
ao:
	b8 = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	H = r
	d = X
	e = b8
	goto ah
ak:
	cs = m.G1
	ct = m.Env.Py_EnterRecursiveCall(m, cs+10430)
	a = m.M
	if ct != 0 {
		goto I
	}
	bw = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		x = bw
		goto F
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu != 0 {
		goto I
	}
	cv = m.G1
	cw = m.G19
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+41256)
	a = m.M
I:
	x = 0
	goto F
aj:
	a0 = m.G1
	Fn3082(m, a0+45432, 110, a0+2307)
	a = m.M
	Fn3083(m, A, b+76, b+72, b+68)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	w = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if w == 0 {
		s = j
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if a1 != 0 {
		goto ap
	}
	cf = m.Env.PyObject_Call(m, c, w, int32(0))
	a = m.M
	g = cf
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if g == 0 {
		s = j
		goto o
	}
	cm = m.G9
	if g == cm {
		goto M
	}
	cn = m.G10
	if g == cn {
		goto M
	}
	co = m.G5
	if g != co {
		goto aq
	}
M:
	cp = m.G9
	Y = base.B2i32(g == cp)
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto N
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if Y < 0 {
		s = j
		goto o
	}
	if Y != 0 {
		goto as
	}
	cr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3135(m, cr, u, v, j)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	s = K
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = H
	if L == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		h = s
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		h = s
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = s
	goto a
as:
	if u == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if v == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(A)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = H
	if N == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		k = bt
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	k = bv
	goto c
ap:
	cg = m.G1
	ch = m.Env.Py_EnterRecursiveCall(m, cg+10430)
	a = m.M
	if ch != 0 {
		goto O
	}
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, w, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		g = a2
		goto J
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
	g = 0
	goto J
aq:
	cq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	Y = cq
	goto ar
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bE, b, bF, W, X, al, bG, bH, j, F, bI, bJ, bK, G, am int32
	var H, o, g, bL, bM, Y, x, an, bN, Z, bO, y, ao, I, bP, bQ int32
	var bR, ap, aq, ar, bS, bT, bU, as, at, au, d, bV, bW, z, A, av int32
	var aw, aa, ab, ax, ay, h, k, J, K, az, ac, aA, aB, aC, aD, c int32
	var L, aE, bX, bY, bZ, b0, b1, b2, b3, aF, aG, aH, aI, b4, N, aJ int32
	var b5, b6, b7, aK, aL, b8, b9, ad, aM, ca, cb, cc, cd, aN, ce, cf int32
	var cg, ch, O, aO, ci, cj, ck, aP, cl, i, cm, cn, ae, af, aQ, aR int32
	var aS, aT, B, aU, aV, p, q, aW, aX, aY, aZ, P, a0, co, cp, cq int32
	var cr, a1, cs, ct, cu, cv, cw, a2, r, a3, e, ag, cx, a4, a5, ah int32
	var a6, C, a7, ai, a8, s, t, aj, Q, a9, cy, cz, cA, cB, ba, cC int32
	var cD, cE, cF, cG, bb, R, bc, bd, be, bf, bg, bh, u, S, T, cH int32
	var cI, U, bi, bj, bk, bl, bm, bn, bo, cJ, bp, cK, cL, bq, br, v int32
	var w, bs, l, n, bt, bu, bv, bw, D, bx, by, bz, bA, bB, f, V int32
	var bC, bD, E int32
	var cM int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bK, bR, bZ, b7, cc, cg, ck, cq, cu, cA, cE, cI
	ak = 0
	bE = m.G0
	b = bE - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ak
	bF = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	if l3 == ak {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto a
	}
	if W == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I + 31097
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I + 100125
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, I+99579, b+144)
	a = m.M
a:
	au = m.G1
	Fn3569(m, au+31054, 15, au+2468)
	a = m.M
	E = 0
d:
	m.G0 = b + 224
	return E
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if V == 0 {
		E = f
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bC {
		E = f
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		E = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = f
	goto d
v:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if D == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	bB = m.G1
	Fn3569(m, bB+31054, 16, bB+2468)
	a = m.M
	f = 0
	goto b
f:
	D = 0
	goto v
g:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G23
	if bV == bW {
		goto J
	}
	h = 0
	k = d
	J = -2147483648
	K = Y
h:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	ac = Fn3568(m, k, K, J)
	a = m.M
	if h == az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if ac == 0 {
		goto f
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		D = ac
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != 0 {
		goto K
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 44618
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aE+54049, b)
	a = m.M
L:
	v = 17
	w = 0
c:
	bs = m.G1
	Fn3569(m, bs+31054, v, bs+2468)
	a = m.M
	l = 0
	n = w
j:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if n == 0 {
		f = l
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		f = l
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto b
M:
	at = m.G1
	Fn3569(m, at+31054, 16, at+2468)
	a = m.M
	f = o
	goto b
N:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto O
	}
	bS = m.G18
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ar, bT)
	a = m.M
	if bU == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	as = Fn3576(m, Z)
	a = m.M
	if as != 0 {
		d = as
		goto g
	}
	goto f
P:
	if j == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
k:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[31])))
	Y = b + 204
	x = Fn3568(m, bM, Y, -2147483647)
	a = m.M
	if x == o {
		goto M
	}
	an = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[32])))
	Z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[33])))
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bN, Z, bO)
	a = m.M
	if y == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		d = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
	d = y
	goto g
t:
	if l2 != 1 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = G
	H = G
	goto k
u:
	bG = m.G1
	bH = Fn3624(m, l3, l1+l2<<2, b+200, b+196, l2, W, bG+31097)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bH < 0 {
		goto P
	}
	if l2 != 0 {
		H = j
		goto k
	}
	if j != 0 {
		H = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F + 31097
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = F + 100125
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+99579, b+176)
	a = m.M
	goto a
H:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	goto u
J:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = av + 1
S:
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aw + 1
T:
	aa = 1
	ab = b + 200
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		h = A
		k = z
		J = aa
		K = ab
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		h = A
		k = z
		J = aa
		K = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = A
	k = z
	J = aa
	K = ab
	goto h
U:
	aF = m.Env.PySet_Contains(m, L, c)
	a = m.M
	if -1 < aF {
		aI = aF
		goto z
	}
	aG = 0
	aH = Fn3631(m, L, c)
	a = m.M
	if aG <= aH {
		aI = aH
		goto z
	}
	v = 17
	w = aG
	goto c
K:
	b0 = m.G5
	if L != b0 {
		goto U
	}
	b1 = m.G1
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetString(m, b3, b1+58224)
	a = m.M
	goto L
z:
	if aI != 1 {
		goto V
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if N != 0 {
		goto W
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + 46832
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aJ+54049, b+16)
	a = m.M
	v = 18
	w = 0
	goto c
V:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != 0 {
		goto X
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 44618
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aM+54049, b+32)
	a = m.M
A:
	v = 19
	w = 0
	goto c
W:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		l = N
		n = aK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	l = b9
	n = aK
	goto j
Y:
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if O != 0 {
		goto Z
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO + 37149
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, aO+54049, b+96)
	a = m.M
aa:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = ag
	if e == ag {
		goto ab
	}
	cx = m.G5
	if e != cx {
		goto ac
	}
ab:
	if e == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a8 = 0
	s = a8
	t = a8
	aj = ag
ad:
	Fn3633(m, r, b+220, b+216, b+212)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto ae
	}
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9 + 44618
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, a9+54049, b+64)
	a = m.M
B:
	Fn3634(m, r, t, aj, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn3552(m, cJ)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bp
	cK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn3552(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	cL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn3552(m, cL)
	a = m.M
	bq = 23
af:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	v = bq
	w = br
	goto c
X:
	cd = m.G5
	if ad == cd {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 64782
		ce = m.G4
		cf = *(*int32)(unsafe.Add(a, uint32(ce)))
		cg = m.Env.PyErr_Format(m, cf, aN+99830, b+48)
		a = m.M
		goto A
	}
	ch = m.Env.PySet_Add(m, ad, c)
	a = m.M
	if ch != -1 {
		goto Y
	}
	goto A
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		i = O
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = cl
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = m.G23
	if cm == cn {
		goto ah
	}
	B = i
	aU = -2147483647
	aV = Y
	p = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	q = Fn3568(m, B, aV, aU)
	a = m.M
	if p == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if q == 0 {
		goto aa
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P != 0 {
		goto aj
	}
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + 44618
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a0+54049, b+112)
	a = m.M
D:
	v = 23
	w = q
	goto c
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + 1
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR + 1
al:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	B = ae
	aU = 2
	aV = b + 200
	p = af
	goto ai
aj:
	cr = m.G5
	if P == cr {
		a1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1 + 60953
		cs = m.G4
		ct = *(*int32)(unsafe.Add(a, uint32(cs)))
		cu = m.Env.PyErr_Format(m, ct, a1+99830, b+128)
		a = m.M
		goto D
	}
	cv = m.Env.PySet_Discard(m, P, c)
	a = m.M
	if -1 < cv {
		goto am
	}
	cw = Fn3632(m, P, c)
	a = m.M
	if cw == -1 {
		goto D
	}
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a2 + 1
an:
	l = q
	n = q
	goto j
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
ao:
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if C != 0 {
		goto ap
	}
	ai = 0
F:
	s = ai
	t = ah
	aj = e
	goto ad
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		ai = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
	ai = C
	goto F
ae:
	cB = m.G5
	if Q == cB {
		ba = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 60953
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, ba+99830, b+80)
		a = m.M
		goto B
	}
	cF = m.Env.PySet_Discard(m, Q, c)
	a = m.M
	if -1 < cF {
		goto aq
	}
	cG = Fn3632(m, Q, c)
	a = m.M
	if cG == -1 {
		goto B
	}
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(r)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aj
	if R == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+212))
	S = *(*int32)(unsafe.Add(a, uint32(b)+220))
	T = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if T == 0 {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cH == u {
		goto G
	}
	cI = m.Env.PyException_SetTraceback(m, T, u)
	a = m.M
G:
	U = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = T
	if U == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if S == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	bq = 21
	goto af
}
func Fn4304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	dd = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 10961
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 20997
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aZ = x + 4790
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
	cu = m.Env.PyErr_Format(m, ct, x+99579, b)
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
	Fn4056(m, cd+10954, 1171, cd+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 10961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 20997
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Z+99579, b+32)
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
	Fn4056(m, bR+10954, e, bR+2134)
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
	ci = Fn4199(m, l3, l1+l2<<2, b+64, b+96, l2, af, ch+10961, aL)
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
	I = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[37])))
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
	N = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[37])))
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
	aZ = x + 5543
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
	as = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[38])))
	cD = m.G5
	if as == cD {
		goto an
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	cF = m.G14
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
	y = Fn4081(m, cJ, b+68, -2147483647, a6)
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
	Fn4110(m, y, O, O, O)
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	bc = 1185
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	z = Fn4081(m, cO, b+68, -2147483647, P)
	a = m.M
	if z == P {
		d = P
		e = bc
		f = c
		goto a
	}
	Q = 0
	Fn4110(m, z, Q, Q, Q)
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
	cP = m.G31
	if aw == cP {
		goto aq
	}
	cQ = m.G32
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
	cT = m.G31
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	U = 1188
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	C = Fn4081(m, c9, b+68, -2147483647, T)
	a = m.M
	if C == T {
		D = T
		E = U
		goto f
	}
	u = 0
	Fn4110(m, C, u, u, u)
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
	cV = m.G27
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn4100(m, bq, cW)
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
	cY = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[41])))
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
	c0 = m.G18
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, by, c1)
	a = m.M
	if c2 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bz = Fn4080(m, aD)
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
func Fn5596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, b, ay, ch, N, az, ab, aA, ac, aB, ad, ci, cj, ae, aC, af int32
	var aD, O, ck, cl, cm, ag, cn, co, aE, ah, ai, aF, cp, aG, aH, aj int32
	var y, z, cq, cr, cs, ct, aI, A, P, cu, cv, aJ, cw, ak, cx, E int32
	var aK, aL, cy, cz, cA, aM, h, cB, cC, F, r, aN, aO, aP, aQ, cD int32
	var cE, aR, cF, al, cG, aS, G, H, s, aT, aU, aV, c, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, cH, a5, cI, cJ, a6, cK, a7, cL, a8, cM int32
	var cN, cO, cP, a9, d, ba, cQ, cR, bb, bc, bd, be, bf, Q, cS, bg int32
	var am, e, R, q, f, cT, cU, bh, cV, an, bi, ao, bj, ap, bk, aq int32
	var bl, bm, cW, cX, cY, bn, bo, bp, bq, cZ, br, c0, bs, c1, c2, bt int32
	var bu, ar, bv, bw, as, g, bx, by, bz, bA, c3, c4, t, bB, bC, c5 int32
	var at, c6, c7, bD, bE, I, J, au, bF, bG, bH, bI, bJ, bK, av, aw int32
	var ax, u, c8, bL, c9, bM, da, db, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var B, bV, bW, bX, i, j, k, l, n, bY, bZ, S, T, U, V, b0 int32
	var b1, v, w, x, b2, b3, o, p, b4, C, D, b5, b6, W, b7, b8 int32
	var X, b9, ca, K, Y, dc, dd, de, Z, cb, cc, aa, cd, ce, cf, L int32
	var df int64
	_, _ = cm, de
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	df = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	if l3 == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto s
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 20997
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, O+99579, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	cf = m.G1
	Fn5423(m, cf+72029, 250, cf+1681)
	a = m.M
	L = 0
g:
	m.G0 = b + 80
	return L
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 20997
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Y+99579, b+32)
	a = m.M
	goto e
P:
	K = y + 2
	goto c
Q:
	K = y + 3
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	if cv&16 == 0 {
		goto R
	}
	aJ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	ak = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ak, cx)
	a = m.M
	if E == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		h = E
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aK + 1
	h = E
u:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G23
	if cB != cC {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aN + 1
U:
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
V:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	cD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	cE = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47])))
	if aR == 0 {
		goto W
	}
	G = F
	H = r
	s = aR
	aT = b + 64
	aU = 2
X:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
Y:
	c = m.Env.PyObject_Vectorcall(m, G, aT, aU, s)
	a = m.M
	if H == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if c == 0 {
		goto m
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[48])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[49])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if a5 == 0 {
		goto Z
	}
	cI = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, a3)
	a = m.M
	a6 = cI
aa:
	if 0 <= a6 {
		goto ab
	}
	o = 253
	p = c
a:
	b4 = m.G1
	Fn5423(m, b4+72029, o, b4+1681)
	a = m.M
	C = 0
	D = p
y:
	if D == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		L = C
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b9 {
		L = C
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ca
	if ca != 0 {
		L = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = C
	goto g
z:
	aE = (2 - l2) & 3
	if aE == 0 {
		aj = l2
		goto ac
	}
	ah = l2
	ai = b + 56 + l2<<2
	aF = aE
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cp == 0 {
		K = ah
		goto c
	}
	aG = ah + 1
	aH = aF + -1
	if aH != 0 {
		ah = aG
		ai = ai + 4
		aF = aH
		goto ad
	}
	aj = aG
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	y = aj
	z = b + 56 + aj<<2
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if cq == 0 {
		K = y
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cr != 0 {
		goto af
	}
	K = y + 1
	goto c
M:
	ag = 0
	cn = m.G1
	co = Fn5541(m, l3, az, b+64, ag, b+56, l2, N, cn+76841, ag)
	a = m.M
	if co < ag {
		goto e
	}
	goto z
s:
	if l2 != 2 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto h
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = 0
	ci = m.G1
	cj = Fn5541(m, l3, az, b+64, ad, b+56, l2, N, ci+76841, ad)
	a = m.M
	if cj < ad {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto t
af:
	cs = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cs == 0 {
		goto P
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ct == 0 {
		goto Q
	}
	aI = y + 4
	if aI != 2 {
		y = aI
		z = z + 16
		goto ae
	}
	goto h
m:
	o = 252
	p = 0
	goto a
i:
	if v == 0 {
		o = w
		p = x
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		o = w
		p = x
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		o = w
		p = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	p = x
	goto a
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		v = T
		w = U
		x = V
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		v = T
		w = U
		x = V
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	v = T
	w = U
	x = V
	goto i
b:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if j == 0 {
		v = k
		w = l
		x = n
		goto i
	}
	S = j
	T = k
	U = l
	V = n
	goto A
d:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		C = bV
		D = B
		goto y
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	C = bX
	D = B
	goto y
C:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	B = bU
	goto d
R:
	u = m.Env.PySequence_List(m, P)
	a = m.M
	if u != 0 {
		goto ak
	}
	o = 257
	p = 0
	goto a
S:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto al
	}
	cy = m.G18
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aL, cz)
	a = m.M
	if cA == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aM = Fn5426(m, ak)
	a = m.M
	if aM == 0 {
		goto m
	}
	h = aM
	goto u
p:
	S = av
	T = 0
	U = aw
	V = ax
	goto A
W:
	bH = 252
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	av = F
	aw = bH
	ax = bI
	goto p
am:
	av = h
	aw = 252
	ax = 0
	goto p
T:
	cF = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	cG = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[47])))
	if aS == al {
		goto am
	}
	G = h
	H = al
	s = aS
	aT = b + 68
	aU = -2147483647
	goto X
Z:
	cJ = m.Env.PyObject_SetAttr(m, c, a4, a3)
	a = m.M
	a6 = cJ
	goto aa
ab:
	cK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[50])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if a8 == 0 {
		goto an
	}
	cM = m.G9
	cN = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, cM)
	a = m.M
	a9 = cN
ao:
	if 0 <= a9 {
		goto ap
	}
	o = 254
	p = c
	goto a
an:
	cO = m.G9
	cP = m.Env.PyObject_SetAttr(m, c, a7, cO)
	a = m.M
	a9 = cP
	goto ao
ap:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d == 0 {
		o = 255
		p = c
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G31
	if ba == cQ {
		goto aq
	}
	cR = m.G32
	if ba != cR {
		goto ar
	}
aq:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		am = bb
		e = c
		R = bb
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
	bd = 0
	am = bd
	e = c
	R = bd
E:
	q = am
	f = 0
F:
	if R != 0 {
		goto as
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G31
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cT != cU {
		goto at
	}
	if bh <= q {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cV+q<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if bi < 1073741824 {
		ap = an
		bk = bi
		goto G
	}
	aq = an
H:
	as = q + 1
	g = aq
au:
	if f == 0 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bz + 1
av:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483647), bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if t != 0 {
		goto aw
	}
	I = g
	J = 0
J:
	au = 255
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		i = d
		j = e
		k = J
		l = au
		n = c
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		i = d
		j = e
		k = J
		l = au
		n = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	i = d
	j = e
	k = J
	l = au
	n = c
	goto b
ar:
	be = 255
	bf = 0
	Q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if Q == 0 {
		i = d
		j = 0
		k = bf
		l = be
		n = c
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	if bg == 0 {
		i = d
		j = Q
		k = bf
		l = be
		n = c
		goto b
	}
	am = -1
	e = Q
	R = bg
	goto E
ax:
	I = g
	J = t
	goto J
ay:
	i = d
	j = e
	k = ar
	l = 255
	n = c
	goto b
az:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		B = c
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw == 0 {
		bT = d
		bU = c
		goto C
	}
	B = c
	goto d
aA:
	ar = 0
	if f == ar {
		goto ay
	}
	I = f
	J = ar
	goto J
j:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if f == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	cZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[52])))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bs == 0 {
		goto aB
	}
	c1 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, A, br, d)
	a = m.M
	bt = c1
aC:
	bu = 0
	if bu <= bt {
		goto az
	}
	i = d
	j = bu
	k = 0
	l = 255
	n = c
	goto b
as:
	bl = m.T0[R].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bl != 0 {
		as = q
		g = bl
		goto au
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto j
	}
	cW = m.G27
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn5458(m, bm, cX)
	a = m.M
	if cY == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bk + 1
	aq = ap
	goto H
at:
	if bh <= q {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+16+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bj {
		aq = ao
		goto H
	}
	ap = ao
	bk = bj
	goto G
aB:
	c2 = m.Env.PyObject_SetAttr(m, A, br, d)
	a = m.M
	bt = c2
	goto aC
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(c5 <= at) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = at + 1
		c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(c6+at<<2))) = t
		q = as
		f = g
		goto F
	}
	c7 = m.Env.PyList_Append(m, d, t)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if c7 == 0 {
		q = as
		f = g
		goto F
	}
	goto ax
D:
	av = F
	aw = bH
	ax = bI
	goto p
ak:
	c8 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[52])))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bM == 0 {
		goto aD
	}
	da = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, A, bL, u)
	a = m.M
	bN = da
aE:
	bO = 0
	if bO <= bN {
		goto aF
	}
	bP = 0
	i = u
	j = bP
	k = bP
	l = 257
	n = bO
	goto b
aD:
	db = m.Env.PyObject_SetAttr(m, A, bL, u)
	a = m.M
	bN = db
	goto aE
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		B = 0
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	bS = 0
	if bR != 0 {
		B = bS
		goto d
	}
	bT = u
	bU = bS
	goto C
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, bN, b, d, bO, bP, am, bQ, bR, bS, f, bT, an, V, bU, ao int32
	var bV, bW, r, D, bX, bY, bZ, ap, aq, b0, ar, W, b1, as, b2, b3 int32
	var s, b4, b5, b6, at, au, b7, av, X, b8, aw, b9, ca, t, cb, cc int32
	var cd, ax, ay, ce, az, Y, cf, aA, cg, ch, u, ci, cj, ck, aB, aC int32
	var aD, cl, Z, cm, E, aE, aF, cn, co, cp, aG, q, F, aH, G, cq int32
	var aI, cr, cs, ct, cu, cv, aJ, h, cw, aK, cx, aL, cy, cz, n, L int32
	var aM, cA, cB, aa, ab, aN, aO, aP, aQ, H, aR, x, aS, cC, aT, aU int32
	var aV, aW, aX, cD, aY, ac, cE, aZ, cF, cG, o, a0, a1, a2, cH, cI int32
	var cJ, cK, cL, ad, a3, a4, ae, a5, af, ag, e, a6, N, O, a7, a8 int32
	var a9, cM, cN, cO, cP, cQ, y, I, ba, bb, bc, cR, P, bd, be, cS int32
	var z, bf, cT, cU, cV, A, bg, bh, bi, J, cW, bj, cX, cY, cZ, c0 int32
	var c1, bk, bl, ah, v, w, i, j, bm, bn, B, bo, bp, Q, bq, br int32
	var c2, c3, R, bs, bt, c4, c5, p, c6, bu, ai, c7, bv, c8, c9, C int32
	var da, db, aj, ak, bw, bx, by, bz, bA, al, K, bB, bC, bD, bE, bF int32
	var bG, dc, k, l, g, bH, bI, S, T, bJ, bK, c, dd, bL, de, bM int32
	_, _ = cL, cQ
	U = 0
	bN = m.G0
	b = bN - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bM = U
	}
H:
	m.G0 = b + 32
	return bM
m:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = de
	goto H
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5805(m, l0)
	a = m.M
	goto m
a:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dd == 0 {
		goto f
	}
	bL = m.G1
	Fn5914(m)
	a = m.M
	Fn5784(m, bL+50387, c, bL+1243)
	a = m.M
	goto f
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		c = T
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		c = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = T
	goto a
b:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if k == 0 {
		c = l
		goto a
	}
	S = k
	T = l
	goto n
e:
	m.Env.PyErr_Clear(m)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bq + 1
I:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[53])))
	R = m.Env.PyObject_VectorcallMethod(m, c3, b+20, int32(-2147483647), br)
	a = m.M
	Fn5770(m, Q)
	a = m.M
	if R != 0 {
		goto J
	}
	c = 128
	goto a
c:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		c = i
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	goto a
d:
	if w == 0 {
		c = v
		goto a
	}
	i = v
	j = w
	goto c
g:
	a6 = l2
	N = af
	O = ag
h:
	switch N {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	Fn5770(m, cS)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
M:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = m.Env.PyObject_VectorcallMethod(m, cV, b+20, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if A != 0 {
		goto N
	}
	v = 127
	w = e
	goto d
i:
	cw = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[55])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aL == 0 {
		goto O
	}
	cy = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, h, aK)
	a = m.M
	n = cy
P:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto Q
	}
	if 1073741823 < L {
		goto r
	}
	aM = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = m.G23
	if cA == cB {
		goto R
	}
	H = n
	aR = -2147483647
	x = 0
	aS = b + 24
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	aT = Fn5791(m, H, aS, aR)
	a = m.M
	if x == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if aT != 0 {
		goto T
	}
	c = 124
	goto a
G:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	if l2 != 0 {
		goto U
	}
	F = 126
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == 0 {
		v = F
		w = q
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if G == 0 {
		v = F
		w = q
		goto d
	}
	cq = m.G74
	aI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if G == aI {
		B = q
		goto e
	}
	cr = m.G27
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.G28
	if G == cs {
		v = F
		w = q
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if G == cu {
		v = F
		w = q
		goto d
	}
	cv = Fn5826(m, G, aI)
	a = m.M
	if cv == 0 {
		v = F
		w = q
		goto d
	}
	B = q
	goto e
F:
	bP = m.G5
	if l2 == bP {
		goto V
	}
	am = 117
	if l2 == 0 {
		c = am
		goto a
	}
	bQ = m.G1
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+54604)
	a = m.M
	c = am
	goto a
V:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = 119
		goto a
	}
	bT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[56])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ao == 0 {
		goto W
	}
	bV = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, V, an)
	a = m.M
	r = bV
X:
	D = 119
	if r != 0 {
		goto Y
	}
	k = 0
	l = D
	g = f
	goto b
W:
	bW = m.Env.PyObject_GetAttr(m, V, an)
	a = m.M
	r = bW
	goto X
Y:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[56])))
	bZ = m.Env.PyDict_SetItem(m, f, bY, r)
	a = m.M
	if bZ < 0 {
		k = r
		l = D
		g = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[57])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == 0 {
		goto Z
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, W, ar)
	a = m.M
	s = b2
aa:
	if s != 0 {
		goto ab
	}
	k = 0
	l = 120
	g = f
	goto b
Z:
	b3 = m.Env.PyObject_GetAttr(m, W, ar)
	a = m.M
	s = b3
	goto aa
ab:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[57])))
	b6 = m.Env.PyDict_SetItem(m, f, b5, s)
	a = m.M
	if b6 < 0 {
		k = s
		l = D
		g = f
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	b7 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[58])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aw == 0 {
		goto ac
	}
	b9 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, X, av)
	a = m.M
	t = b9
ad:
	if t != 0 {
		goto ae
	}
	k = 0
	l = 121
	g = f
	goto b
ac:
	ca = m.Env.PyObject_GetAttr(m, X, av)
	a = m.M
	t = ca
	goto ad
ae:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[58])))
	cd = m.Env.PyDict_SetItem(m, f, cc, t)
	a = m.M
	if cd < 0 {
		k = t
		l = D
		g = f
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	ce = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[59])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aA == 0 {
		goto af
	}
	cg = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, Y, az)
	a = m.M
	u = cg
ag:
	if u != 0 {
		goto ah
	}
	k = 0
	l = 122
	g = f
	goto b
af:
	ch = m.Env.PyObject_GetAttr(m, Y, az)
	a = m.M
	u = ch
	goto ag
ah:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[59])))
	ck = m.Env.PyDict_SetItem(m, f, cj, u)
	a = m.M
	if ck < 0 {
		k = u
		l = D
		g = f
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	aD = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[60])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[61])))
	cm = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cl, Z, cm)
	a = m.M
	if E == 0 {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		h = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
	h = E
	goto i
ai:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto x
	}
	cn = m.G18
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aF, co)
	a = m.M
	if cp != 0 {
		goto aj
	}
	c = 124
	goto a
x:
	aG = Fn5795(m, Z)
	a = m.M
	if aG != 0 {
		h = aG
		goto i
	}
	c = 124
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + 1
ak:
	af = 2
	ag = U
	e = q
	goto g
O:
	cz = m.Env.PyObject_GetAttr(m, h, aK)
	a = m.M
	n = cz
	goto P
y:
	af = 1
	ag = o
	e = ad
	goto g
Q:
	ae = 124
	if 1073741823 < L {
		c = ae
		goto a
	}
	a5 = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		c = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = ae
	goto a
R:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	H = aa
	aR = 2
	x = ab
	aS = b + 20
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	cD = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aZ == 0 {
		goto an
	}
	cF = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, ac, aY)
	a = m.M
	o = cF
ao:
	if o != 0 {
		goto ap
	}
	c = 126
	goto a
an:
	cG = m.Env.PyObject_GetAttr(m, ac, aY)
	a = m.M
	o = cG
	goto ao
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+40))
	if a1 == 0 {
		goto aq
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 != 0 {
		goto ar
	}
aq:
	cH = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = m.G1
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+20860, b)
	a = m.M
as:
	k = 0
	l = 126
	g = o
	goto b
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto y
	}
	af = 0
	ag = o
	e = ad
	goto g
ar:
	ad = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ad != 0 {
		goto at
	}
	goto as
au:
	a6 = cR
	N = 2
	goto h
av:
	N = 0
	O = A
	goto h
k:
	N = 1
	O = ah
	goto h
N:
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		ah = A
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl == 0 {
		goto av
	}
	ah = A
	goto k
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bi == 0 {
		i = y
		j = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if J == 0 {
		i = y
		j = e
		goto c
	}
	cW = m.G74
	bj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if J == bj {
		B = e
		goto e
	}
	cX = m.G27
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.G28
	if J == cY {
		i = y
		j = e
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if J == c0 {
		i = y
		j = e
		goto c
	}
	c1 = Fn5826(m, J, bj)
	a = m.M
	if c1 != 0 {
		B = e
		goto e
	}
	i = y
	j = e
	goto c
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+40))
	if a8 == 0 {
		goto ax
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if a9 != 0 {
		goto ay
	}
ax:
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = m.G1
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+20795, b+16)
	a = m.M
	i = 126
	j = e
	goto c
K:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ah = O
	goto k
ay:
	y = 126
	I = m.T0[a9].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if I == 0 {
		i = y
		j = e
		goto c
	}
	ba = Fn5913(m, l0, I, b+28)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if ba == 1 {
		goto az
	}
	if ba != 0 {
		goto aw
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto au
az:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
J:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[63])))
	p = Fn5780(m, c5)
	a = m.M
	if p == 0 {
		c = 130
		goto a
	}
	c6 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[64])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bv == 0 {
		goto aA
	}
	c8 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, ai, bu)
	a = m.M
	C = c8
aB:
	if C != 0 {
		goto aC
	}
	S = p
	T = 130
	goto n
aA:
	c9 = m.Env.PyObject_GetAttr(m, ai, bu)
	a = m.M
	C = c9
	goto aB
aC:
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = m.G23
	if da == db {
		goto aD
	}
	bA = b + 24
	al = 0
	K = p
	bB = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	bC = Fn5791(m, K, bA, bB)
	a = m.M
	Fn5770(m, al)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto C
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if bC != 0 {
		goto aF
	}
	c = 130
	goto a
aD:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx + 1
aH:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bA = b + 20
	al = ak
	K = aj
	bB = 2
	goto aE
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC
	Fn5770(m, dc)
	a = m.M
	goto f
}
func Fn7331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7114(m, X)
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
	Fn7306(m, 0)
	a = m.M
	cC = m.G1
	Fn7086(m, cC+52483, h, cC+964)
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
	c3 = m.G31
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[65])))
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
	cY = m.G31
	if a8 == cY {
		goto Z
	}
	cZ = m.G32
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
	m.Env.PyErr_SetString(m, cK, cI+54604)
	a = m.M
	e = l0
	f = b
	h = aO
	goto a
ac:
	cL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[66])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[69])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[70])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[71])))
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
	cV = m.G18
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
	a7 = Fn7102(m, aw)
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
	c5 = m.G27
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = Fn7137(m, bp, c6)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[72])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[69])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[73])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[65])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Q = m.Env.PyObject_VectorcallMethod(m, dk, b, int32(-2147483646), int32(0))
	a = m.M
	Fn7063(m, w)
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
	bB = Fn7314(m, l0, Q, b+12)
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
	Fn7125(m, l0+16)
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[75])))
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
	ds = m.G31
	if bS == ds {
		goto ap
	}
	dt = m.G32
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
	dx = m.G31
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
	dC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[77])))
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
	dz = m.G27
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = Fn7137(m, b5, dA)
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
	dE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[77])))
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
func Fn7618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7387(m, l0)
	a = m.M
	goto e
a:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c2 == 0 {
		goto f
	}
	Fn7614(m, 0)
	a = m.M
	bV = m.G1
	Fn7374(m, bV+89794, c, bV+1651)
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
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[79])))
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
	m.Env.PyErr_SetString(m, b2, b0+54604)
	a = m.M
	c = ae
	goto a
ab:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b3 = m.G11
	b4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[78])))
	if af == b3 {
		goto ac
	}
	b5 = m.G33
	if af != b5 {
		goto ad
	}
ac:
	b6 = Fn7612(m, J, ag)
	a = m.M
	e = b6
ae:
	F = 169
	if e == 0 {
		c = F
		goto a
	}
	b8 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[80])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[81])))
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
	cf = m.G9
	if n == cf {
		goto x
	}
	cg = m.G10
	if n == cg {
		goto x
	}
	ch = m.G5
	if n != ch {
		goto ai
	}
x:
	ci = m.G9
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
	cb = m.G34
	if K == cb {
		goto g
	}
	cc = m.G12
	if K != cc {
		goto ak
	}
	if e != x {
		goto g
	}
	y = 1
	goto h
ak:
	cd = m.G14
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
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[82])))
	cq = m.Env.PyDict_SetItem(m, g, co, cp)
	a = m.M
	if cq < P {
		o = P
		goto c
	}
	cr = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[83])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[84])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[85])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[86])))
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
	cG = m.G23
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
	A = Fn7365(m, z, aF, aG)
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
	aO = Fn7613(m, l0, A, b+12)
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
	cI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[87])))
	cK = m.Env.PyDict_SetItem(m, i, cI, cJ)
	a = m.M
	if cK < W {
		B = W
		goto G
	}
	cL = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[88])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[88])))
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
	cT = m.G23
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
	D = Fn7365(m, C, bb, bc)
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
	bk = Fn7613(m, l0, D, b+12)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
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
	bA = Fn7613(m, l0, E, b+12)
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
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 47609
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	cg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto R
	}
	aR = r + 4790
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 3 {
		goto T
	}
	aS = 6
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, r+99579, b)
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
	Fn7746(m, bW+47541, 762, bW+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 47609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 20997
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, H+99579, b+32)
	a = m.M
	goto g
a:
	aT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[93])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[94])))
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
	cs = m.G23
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
	i = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[95])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[96])))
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
	cz = m.G31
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
	b0 = Fn7943(m, l3, l1+l2<<2, b+64, W, b+96, l2, P, bZ+47609, W)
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
	b5 = m.G9
	aA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aA {
		goto al
	}
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b6))) = aA + 1
al:
	aB = m.G9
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
	ce = m.G9
	aP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aP {
		goto aA
	}
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(cf))) = aP + 1
aA:
	aQ = m.G9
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
	aR = r + 5543
	goto S
T:
	aS = 3
	goto U
K:
	t = 0
	goto G
ac:
	bq = m.G1
	Fn7746(m, bq+47541, 777, bq+2212)
	a = m.M
	goto K
L:
	bp = m.G1
	Fn7746(m, bp+47541, 770, bp+2212)
	a = m.M
	h = 0
	goto f
V:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aE
	}
	co = m.G18
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aV, cp)
	a = m.M
	if cq == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	aW = Fn7753(m, ai)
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
	Fn7746(m, bo+47541, 770, bo+2212)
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
	Fn7746(m, bj+47541, 777, bj+2212)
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[97])))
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
func Fn8851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cg, b, ch, ah, ai, aB, ci, cj, p, L, ck, cl, cm, N, aC int32
	var d, cn, y, co, aD, O, cp, cq, cr, aE, aF, aj, cs, ct, cu, cv int32
	var aG, aH, g, cw, cx, cy, cz, cA, ak, aI, aJ, aK, P, aL, cB, al int32
	var cC, z, aM, aN, cD, cE, cF, aO, h, cG, aP, cH, aQ, cI, cJ, l int32
	var aR, aS, aT, aU, aV, cK, am, cL, A, aW, aX, cM, cN, cO, aY, i int32
	var cP, aZ, cQ, a0, cR, cS, q, a1, a2, a3, a4, a5, a6, a7, a8, cT int32
	var an, a9, cU, cV, B, ba, cW, ao, cX, C, bb, bc, cY, cZ, c0, bd int32
	var j, c1, c2, ap, aq, be, bf, bg, bh, v, bi, D, bj, bk, k, bl int32
	var bm, bn, bo, bp, bq, br, bs, c3, c4, c5, c6, c, bt, bu, bv, bw int32
	var c7, ar, c8, E, bx, by, c9, da, db, bz, r, bA, bB, Q, F, R int32
	var S, bC, bD, bE, bF, dc, bG, T, dd, de, df, bH, f, dg, as, U int32
	var V, dh, di, dj, bI, n, bJ, dk, dl, bK, dm, dn, bL, bM, bN, bO int32
	var bP, G, bQ, bR, bS, bT, do, dp, H, bU, bV, W, bW, bX, o, bY int32
	var bZ, b0, at, au, av, aw, b1, b2, b3, b4, I, X, Y, Z, aa, b5 int32
	var b6, ab, ac, ad, ae, b7, b8, s, t, u, b9, ca, w, J, cb, ax int32
	var dq, ay, af, az, cc, x, cd, e, ag, ce, cf, K int32
	var dr int64
	_, _ = cm, cr
	aA = 0
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	ch = m.G1
	dr = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == aA {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 54962
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 100125
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, O+99579, b)
	a = m.M
c:
	aG = m.G1
	Fn8768(m, aG+54952, 299, aG+2674)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag == 0 {
		K = e
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		K = e
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cf
	if cf != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	K = e
	goto f
d:
	cd = m.G1
	Fn8768(m, cd+54952, x, cd+2674)
	a = m.M
	e = 0
	goto a
q:
	x = 300
	goto d
r:
	if 1073741823 < ay {
		e = af
		goto a
	}
	cc = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cc
	if cc != 0 {
		e = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = af
	goto a
s:
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = dq
	af = 0
	az = ax
	goto r
e:
	cb = m.G1
	Fn8768(m, cb+54952, J, cb+2674)
	a = m.M
	if w != 0 {
		ax = w
		goto s
	}
	e = 0
	goto a
g:
	if t == 0 {
		w = s
		J = u
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		w = s
		J = u
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		w = s
		J = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	w = s
	J = u
	goto e
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		s = ac
		t = ad
		u = ae
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		s = ac
		t = ad
		u = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	s = ac
	t = ad
	u = ae
	goto g
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if X == 0 {
		s = Y
		t = Z
		u = aa
		goto g
	}
	ab = X
	ac = Y
	ad = Z
	ae = aa
	goto t
v:
	I = l
	X = b2
	Y = 0
	Z = b3
	aa = b4
	goto j
w:
	b1 = 0
	b2 = b1
	b3 = b1
	b4 = 300
	goto v
k:
	I = at
	X = au
	Y = av
	Z = 0
	aa = aw
	goto j
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ <= 1073741823 {
		goto Y
	}
	e = c
	goto a
b:
	bY = m.G1
	Fn8768(m, bY+54952, o, bY+2674)
	a = m.M
	ax = c
	goto s
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if bB != 0 {
		goto X
	}
	dc = m.G1
	bG = 305
	T = m.Env.PyObject_Repr(m, B)
	a = m.M
	if T == 0 {
		o = bG
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[100])))
	de = *(*int32)(unsafe.Add(a, uint32(T)+4))
	df = m.G14
	if de == df {
		f = T
		goto aa
	}
	bH = Fn8853(m, T, dd)
	a = m.M
	if bH == 0 {
		o = bG
		goto b
	}
	f = bH
aa:
	dg = m.G1
	as = 305
	U = 0
	V = m.Env.PyObject_Repr(m, c)
	a = m.M
	if V == U {
		at = f
		au = U
		av = c
		aw = as
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[100])))
	di = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dj = m.G14
	if di == dj {
		n = V
		goto ab
	}
	bI = Fn8853(m, V, dh)
	a = m.M
	if bI == 0 {
		at = f
		au = U
		av = c
		aw = as
		goto k
	}
	n = bI
ab:
	bJ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	dm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bM = 25
	bN = 31
	bO = 2
	bP = 7
	G = Fn8762(m, b+64, 4, dm+dn+56, bL<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bL)>>(uint(bO)%32))&bP|(bK<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bK)>>(uint(bO)%32))&bP))
	a = m.M
	if G == 0 {
		I = f
		X = U
		Y = c
		Z = n
		aa = as
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	do = m.G26
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	H = Fn8760(m, dp, b+60, -2147483647)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	W = 304
	if H == 0 {
		o = W
		goto b
	}
	Fn8841(m, H, 0)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		o = W
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		o = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = W
	goto b
l:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if Q == 0 {
		w = R
		J = S
		goto e
	}
	at = Q
	au = 0
	av = R
	aw = S
	goto k
C:
	ba = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[103])))
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	cX = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ao, cX)
	a = m.M
	if C == 0 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		j = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bb + 1
	j = C
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c2 = m.G23
	if c1 == c2 {
		goto ad
	}
	v = 0
	bi = b + 68
	D = j
	bj = -2147483648
ae:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	k = Fn8760(m, D, bi, bj)
	a = m.M
	if v == bk {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if k != 0 {
		goto af
	}
	x = 302
	goto d
h:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[103])))
	al = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[105])))
	cC = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cB, al, cC)
	a = m.M
	if z == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		h = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	h = z
F:
	cG = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[99])))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aQ == 0 {
		goto ah
	}
	cI = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, h, aP)
	a = m.M
	l = cI
ai:
	aR = 300
	aS = 0
	if l != 0 {
		goto aj
	}
	Q = 0
	F = h
	R = aS
	S = aR
	goto l
G:
	if aK == 0 {
		B = d
		goto C
	}
	P = d
	goto h
i:
	aH = 300
	g = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if g == 0 {
		x = aH
		goto d
	}
	cw = m.G9
	if g == cw {
		goto H
	}
	cx = m.G10
	if g == cx {
		goto H
	}
	cy = m.G5
	if g != cy {
		goto ak
	}
H:
	cz = m.G9
	ak = base.B2i32(g == cz)
al:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto I
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if ak < 0 {
		x = aH
		goto d
	}
	aK = ak
	goto G
am:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G34
	if aj == cs {
		goto i
	}
	ct = m.G12
	if aj != ct {
		goto an
	}
	if d != y {
		goto i
	}
	P = d
	goto h
ao:
	if p == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
n:
	cn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[99])))
	co = m.G5
	if y != co {
		goto am
	}
	aD = m.G5
	if d == aD {
		P = aD
		goto h
	}
	goto i
o:
	if l2 != 1 {
		goto W
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	d = N
	goto n
p:
	ci = m.G1
	cj = Fn8824(m, l3, l1+l2<<2, b+64, b+52, l2, ah, ci+54962)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cj < 0 {
		goto ao
	}
	if l2 != 0 {
		d = p
		goto n
	}
	if p != 0 {
		d = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 54962
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 100125
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, L+99579, b+32)
	a = m.M
	goto c
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	goto p
an:
	cu = m.G14
	if aj != cu {
		goto i
	}
	if d == y {
		P = d
		goto h
	}
	cv = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	aK = base.B2i32(cv != 0)
	goto G
ak:
	cA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ak = cA
	goto al
ag:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ar
	}
	cD = m.G18
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aN, cE)
	a = m.M
	if cF == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aO = Fn8770(m, al)
	a = m.M
	if aO == 0 {
		goto q
	}
	h = aO
	goto F
ah:
	cJ = m.Env.PyObject_GetAttr(m, h, aP)
	a = m.M
	l = cJ
	goto ai
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto J
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	aV = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[103])))
	am = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[105])))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cK, am, cL)
	a = m.M
	if A == 0 {
		goto as
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		i = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	i = A
K:
	cP = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[106])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a0 == 0 {
		goto at
	}
	cR = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, i, aZ)
	a = m.M
	q = cR
au:
	if q == 0 {
		Q = l
		F = i
		R = aS
		S = aR
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto L
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	a3 = 0
	a4 = Fn8852(m, l, q)
	a = m.M
	if a3 <= a4 {
		goto av
	}
	b2 = q
	b3 = a3
	b4 = 300
	goto v
as:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto aw
	}
	cM = m.G18
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aX, cN)
	a = m.M
	if cO == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aY = Fn8770(m, am)
	a = m.M
	if aY == 0 {
		goto w
	}
	i = aY
	goto K
at:
	cS = m.Env.PyObject_GetAttr(m, i, aZ)
	a = m.M
	q = cS
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto M
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto N
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if a4 == 0 {
		B = P
		goto C
	}
	cT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[107])))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		e = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
	e = cV
	goto a
ac:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto O
	}
	cY = m.G18
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bc, cZ)
	a = m.M
	if c0 != 0 {
		goto ax
	}
	x = 302
	goto d
O:
	bd = Fn8770(m, ao)
	a = m.M
	if bd != 0 {
		j = bd
		goto D
	}
	x = 302
	goto d
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = be + 1
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	v = aq
	bi = b + 64
	D = ap
	bj = 1
	goto ae
af:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+52))
	br = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	if br == 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if bs == 0 {
		goto Q
	}
	c3 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, B)
	a = m.M
	c = c3
R:
	if c != 0 {
		goto aA
	}
	bt = 0
	ab = k
	ac = bt
	ad = bt
	ae = 302
	goto t
Q:
	if bq == 0 {
		goto aB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if c4 != 0 {
		c5 = Fn8778(m, k, B)
		a = m.M
		c = c5
		goto R
	}
aB:
	c6 = Fn8779(m, k, B)
	a = m.M
	c = c6
	goto R
aA:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto S
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	bw = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[103])))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[108])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ar, c8)
	a = m.M
	if E == 0 {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		r = E
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bx + 1
	r = E
T:
	bA = 0
	bB = m.Env.PySequence_Contains(m, r, c)
	a = m.M
	if bA <= bB {
		goto Z
	}
	Q = bA
	F = r
	R = c
	S = 303
	goto l
aC:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto U
	}
	c9 = m.G18
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, by, da)
	a = m.M
	if db != 0 {
		goto aD
	}
	o = 303
	goto b
U:
	bz = Fn8770(m, ar)
	a = m.M
	if bz != 0 {
		r = bz
		goto T
	}
	o = 303
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
Y:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	ay = b0
	af = c
	az = c
	goto r
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c1 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 52970
	cc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aC = o + 4790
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
	aE = o + 20997
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, o+99579, b)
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
	Fn9343(m, aJ+52925, 175, aJ+2269)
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
	Fn9343(m, bK+52925, t, bK+2269)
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
	Fn9343(m, bH+52925, w, bH+2269)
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
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[114])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[115])))
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bA {
		i = ah
		j = bz
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bA + 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[115])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[116])))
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
	Fn9343(m, bi+52925, 201, bi+2269)
	a = m.M
	k = 0
	goto b
p:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G23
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
	l = Fn9355(m, v, aQ, aR)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[116])))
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
	cg = m.G18
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aK, ch)
	a = m.M
	if ci == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aL = Fn9362(m, ac)
	a = m.M
	if aL == 0 {
		goto o
	}
	g = aL
	goto p
h:
	aA = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	ac = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[113])))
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
	bZ = Fn9435(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, bY+52970, V)
	a = m.M
	if bZ < V {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 0 {
		W = am
		goto ag
	}
	b0 = m.G9
	an = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < an {
		goto ah
	}
	b1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b1))) = an + 1
ah:
	ao = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	W = ao
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		X = ap
		goto ai
	}
	b2 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 52970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 100125
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, A+99579, b+32)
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
	b7 = m.G9
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ax {
		goto ap
	}
	b8 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax + 1
ap:
	ay = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	ab = ay
ao:
	if Y != 0 {
		F = Y
		G = ab
		goto h
	}
	b9 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[111])))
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
	aC = o + 5543
	goto N
O:
	aD = 1
	goto P
Q:
	aE = o + 100125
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
	aZ = Fn9461(m, n, l)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[114])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[117])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[118])))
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
	cI = m.G9
	if e == cI {
		goto J
	}
	cJ = m.G10
	if e == cJ {
		goto J
	}
	cK = m.G5
	if e != cK {
		goto aG
	}
J:
	cL = m.G9
	bj = base.B2i32(e == cL)
	goto C
aw:
	cs = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	d = cs
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G12
	cu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[115])))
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
	cA = m.G34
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
	cw = m.G12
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[115])))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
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
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	c7 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	ck = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	aE = o + 4790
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
	cn = m.Env.PyErr_Format(m, cm, o+99579, b)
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
	Fn9343(m, b4+73122, 689, b4+2269)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 20997
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, I+99579, b+32)
	a = m.M
	goto e
b:
	co = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aG = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[115])))
	aH = Fn9507(m, ac, cp)
	a = m.M
	if aG <= aH {
		goto N
	}
	d = 698
a:
	bM = m.G1
	Fn9343(m, bM+73122, d, bM+2269)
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
	b9 = Fn9435(m, l3, l1+l2<<2, b+64, U, b+96, l2, P, b8+76841, U)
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
	aE = o + 5543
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	aJ = 699
	cs = m.G26
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	p = Fn9355(m, ct, b+68, -2147483647)
	a = m.M
	if p == aI {
		d = aJ
		goto a
	}
	Fn9469(m, p, 0)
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
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[112])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[122])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[112])))
	ae = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123])))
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
	cF = m.G23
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
	t = Fn9355(m, s, aZ, a0)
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
	cH = m.G23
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
	h = Fn9355(m, i, B, C)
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
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[125])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[126])))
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
	cw = m.G18
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aP, cx)
	a = m.M
	if cy != 0 {
		goto aq
	}
	d = 700
	goto a
F:
	aQ = Fn9362(m, ad)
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
	cB = m.G18
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aT, cC)
	a = m.M
	if cD == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aU = Fn9362(m, ae)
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
	bo = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[127])))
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
	br = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[128])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[129])))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[130])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[129])))
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[114])))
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
func Fn9538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bP, b, bQ, Q, R, ab, S, bR, bS, l, C, bT, bU, bV, D int32
	var ac, f, T, bW, ad, bX, ae, bY, E, bZ, b0, b1, af, ag, b2, i int32
	var b3, ah, ai, n, b4, aj, ak, al, c, b5, am, an, o, ao, ap, aq int32
	var F, b6, p, ar, b7, G, U, as, at, au, av, z, t, aw, ax, ay int32
	var A, az, aA, aB, aC, aD, aE, aF, aG, aH, H, b8, V, q, b9, aI int32
	var W, aJ, X, aK, ca, r, d, e, aL, aM, cb, cc, I, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, cd, aZ, ce, a0, cf, a1, u int32
	var v, j, w, cg, a2, ch, ci, cj, a3, ck, cl, cm, cn, g, a4, a5 int32
	var a6, a7, co, cp, cq, cr, cs, Y, a8, a9, ct, J, s, ba, K, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, L, bo, bp, bq int32
	var br, bs, bt, cu, cv, bu, cw, cx, cy, cz, x, bv, bw, bx, by, bz int32
	var cA, cB, Z, bA, bB, cC, cD, h, N, bC, bD, k, O, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, y, P, bM, bN, bO, B int32
	var cE int64
	_, _ = bV, b1
	aa = 0
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bQ = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cE
	if l3 == aa {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 5857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 100125
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+99579, b)
	a = m.M
b:
	bO = m.G1
	Fn9343(m, bO+5839, 807, bO+2269)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto S
	}
	k = 0
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	bI = m.G1
	Fn9343(m, bI+5839, 814, bI+2269)
	a = m.M
	y = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		B = y
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		B = y
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		B = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = y
	goto d
T:
	b2 = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	i = b2
	goto y
U:
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	bW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[125])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if ae == T {
		goto T
	}
	bY = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	i = bY
	goto y
w:
	if l2 != 1 {
		goto R
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	f = D
	goto h
x:
	S = 0
	bR = m.G1
	bS = Fn9435(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bR+5857, S)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS < S {
		goto U
	}
	if l2 != 0 {
		f = l
		goto h
	}
	if l != 0 {
		f = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, C+99579, b+32)
	a = m.M
	goto b
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto x
c:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		y = bJ
		goto z
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	y = bL
	goto z
S:
	b3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[132])))
	n = m.Env.X_PyType_Lookup(m, ah, ai)
	a = m.M
	if n == 0 {
		goto X
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)+136))
	if aj != 0 {
		goto Y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		c = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	c = n
A:
	b5 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[133])))
	o = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if o == 0 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+136))
	if ap != 0 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = o
	ar = ao
ac:
	b7 = m.G23
	if ar == b7 {
		goto ad
	}
	z = p
	t = 0
	aw = b + 60
	ax = -2147483648
ae:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	A = Fn9355(m, z, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if t == ay {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	if A == aD {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	V = b8
af:
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	if q == 0 {
		goto ag
	}
	b9 = m.G5
	if q != b9 {
		goto ah
	}
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aI != 0 {
		V = aI
		goto af
	}
	W = 0
	r = W
	d = W
	e = W
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
aj:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	I = m.Env.PyObject_VectorcallMethod(m, cc, b+56, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	if I == aP {
		goto ak
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if e == aS {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	cd = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[135])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if a0 != 0 {
		goto al
	}
	cf = m.Env.PyObject_Call(m, c, aZ, int32(0))
	a = m.M
	x = cf
G:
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
	if x == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto c
	}
	bz = x
am:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto c
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		k = h
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		k = h
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		k = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	k = h
	goto e
n:
	h = 0
	goto a
X:
	cC = m.G4
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetObject(m, cD, ai)
	a = m.M
	goto n
Y:
	al = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, n, i, ah)
	a = m.M
	if al == 0 {
		goto n
	}
	c = al
	goto A
j:
	Z = 0
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		h = Z
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		h = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = Z
	goto a
Z:
	cA = m.G4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetObject(m, cB, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
aa:
	F = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, o, i, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	if F == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = F
	ar = b6
	goto ac
ad:
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
an:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto I
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	z = G
	t = U
	aw = b + 56
	ax = 1
	goto ae
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
ap:
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
aq:
	ca = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	d = ca
	e = X
	goto ai
al:
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+10430)
	a = m.M
	if cv != 0 {
		goto J
	}
	bu = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		x = bu
		goto G
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto J
	}
	cx = m.G1
	cy = m.G19
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+41256)
	a = m.M
J:
	x = 0
	goto G
ak:
	a1 = m.G1
	Fn9343(m, a1+5839, 815, a1+2269)
	a = m.M
	Fn9344(m, H, b+76, b+72, b+68)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	w = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if w == 0 {
		s = j
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if a2 != 0 {
		goto ar
	}
	ch = m.Env.PyObject_Call(m, c, w, int32(0))
	a = m.M
	g = ch
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if g == 0 {
		s = j
		goto o
	}
	co = m.G9
	if g == co {
		goto N
	}
	cp = m.G10
	if g == cp {
		goto N
	}
	cq = m.G5
	if g != cq {
		goto as
	}
N:
	cr = m.G9
	Y = base.B2i32(g == cr)
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if Y < 0 {
		s = j
		goto o
	}
	if Y != 0 {
		goto au
	}
	ct = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, ct, u, v, j)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	s = J
o:
	ba = *(*int32)(unsafe.Add(a, uint32(H)+92))
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = r
	if K == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if d == 0 {
		h = s
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		h = s
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = s
	goto a
au:
	if u == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if v == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bn = *(*int32)(unsafe.Add(a, uint32(H)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = r
	if L == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if d == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt == 0 {
		bz = d
		goto am
	}
	goto c
ar:
	ci = m.G1
	cj = m.Env.Py_EnterRecursiveCall(m, ci+10430)
	a = m.M
	if cj != 0 {
		goto P
	}
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, w, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a3 != 0 {
		g = a3
		goto K
	}
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck != 0 {
		goto P
	}
	cl = m.G1
	cm = m.G19
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+41256)
	a = m.M
P:
	g = 0
	goto K
as:
	cs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	Y = cs
	goto at
}
func Fn9853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, b4, aa, ab, au, av, b5, b6, aw, b7, N, ax, ac, ay, b8 int32
	var O, az, P, b9, ca, cb, Q, aA, aB, R, aC, aD, aE, z, l, cc int32
	var A, cd, f, ce, ad, cf, cg, ch, ci, aF, h, cj, ck, cl, cm, cn int32
	var ae, aG, aH, aI, aJ, co, af, cp, B, aK, aL, cq, cr, cs, aM, aN int32
	var ct, ag, cu, C, aO, aP, cv, cw, cx, aQ, i, cy, cz, ah, ai, aR int32
	var aS, aT, aU, s, n, aV, aW, cA, cB, o, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, j, cC, a8, cD, a9, cE, cF, e, ba, bb, bc int32
	var cG, aj, cH, D, bd, be, cI, cJ, cK, bf, k, cL, cM, ak, al, bg int32
	var bh, bi, bj, t, E, bk, bl, F, bm, bn, bo, bp, cN, cO, am, an int32
	var bq, br, bs, bt, bu, u, G, bv, g, bw, bx, by, bz, bA, bB, cP int32
	var cQ, cR, cS, bC, bD, ao, ap, aq, bE, bF, bG, bH, cT, bI, cU, bJ int32
	var cV, cW, v, cX, bK, cY, bL, cZ, c0, c, ar, bM, c1, c2, c3, bN int32
	var bO, bP, c4, S, as, bQ, H, T, at, U, bR, w, I, J, K, bS int32
	var bT, V, W, X, bU, bV, x, y, p, q, bW, bX, d, bY, r, Y int32
	var bZ, b0, Z, b1, b2, L int32
	var c5 int64
	_ = cb
	b3 = m.G0
	b = b3 - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	b4 = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	if l3 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa <= -1 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	if l2 != 1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	av = 0
	b5 = m.G1
	b6 = Fn9813(m, l3, l1+l2<<2, b+32, b+24|4, av, aa, b5+63945)
	a = m.M
	if b6 < av {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw != 0 {
		l = aw
		goto T
	}
	b7 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[137])))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		z = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
	z = N
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	l = z
T:
	cc = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[138])))
	cd = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != cd {
		goto U
	}
	ce = m.G5
	if l != ce {
		goto c
	}
i:
	aJ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[139])))
	af = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	cp = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, co, af, cp)
	a = m.M
	if B == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		j = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aK + 1
	j = B
s:
	cC = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[141])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a9 == 0 {
		goto W
	}
	cE = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	e = cE
X:
	if e != 0 {
		goto Y
	}
	V = j
	W = 0
	X = 599
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		x = W
		y = X
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		x = W
		y = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	x = W
	y = X
d:
	if x == 0 {
		d = y
		goto a
	}
	p = x
	q = y
e:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		d = q
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = q
a:
	bY = m.G1
	Fn9711(m, bY+63913, d, bY+1923)
	a = m.M
	r = 0
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z == 0 {
		L = r
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		L = r
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b2
	if b2 != 0 {
		L = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = r
f:
	m.G0 = b + 48
	return L
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	aE = m.G1
	Fn9711(m, aE+63913, 595, aE+1923)
	a = m.M
	L = 0
	goto f
S:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 63945
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 100125
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, P+99579, b)
	a = m.M
	goto b
q:
	if l2 != 1 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	b8 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[137])))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		z = O
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	z = O
	goto h
g:
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if I == 0 {
		x = J
		y = K
		goto d
	}
	V = I
	W = J
	X = K
	goto Z
u:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if bF == 0 {
		goto ab
	}
	cT = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[142])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bJ == 0 {
		goto ac
	}
	cV = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, f, bI)
	a = m.M
	v = cV
ad:
	if v != 0 {
		goto ae
	}
	d = 600
	goto a
w:
	bE = 0
	if ao == bE {
		x = ap
		y = aq
		goto d
	}
	w = ao
	I = bE
	J = ap
	K = aq
	goto g
af:
	aN = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[139])))
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[143])))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ag, cu)
	a = m.M
	if C == 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		i = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	i = C
x:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cz = m.G23
	if cy == cz {
		goto ah
	}
	s = i
	n = 0
	aV = b + 32 | 4
	aW = -2147483647
ai:
	cA = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	cB = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[144])))
	if o == 0 {
		a6 = s
		a7 = n
		goto aj
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
ak:
	aY = m.Env.PyObject_Vectorcall(m, s, aV, aW, o)
	a = m.M
	if n == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if aY != 0 {
		r = aY
		goto j
	}
	a5 = 0
	a6 = a5
	a7 = a5
aj:
	ao = a6
	ap = a7
	aq = 604
	goto w
A:
	if aI == 0 {
		goto af
	}
	goto i
c:
	aF = 598
	h = m.Env.PyObject_RichCompare(m, l, A, int32(2))
	a = m.M
	if h == 0 {
		d = aF
		goto a
	}
	cj = m.G9
	if h == cj {
		goto B
	}
	ck = m.G10
	if h == ck {
		goto B
	}
	cl = m.G5
	if h != cl {
		goto al
	}
B:
	cm = m.G9
	ae = base.B2i32(h == cm)
am:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if ae < 0 {
		d = aF
		goto a
	}
	aI = ae
	goto A
U:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cf = m.G34
	if ad == cf {
		goto c
	}
	cg = m.G12
	if ad != cg {
		goto an
	}
	if l == A {
		goto i
	}
	goto c
an:
	ch = m.G14
	if ad != ch {
		goto c
	}
	if l == A {
		goto i
	}
	ci = m.Env.PyUnicode_Equal(m, l, A)
	a = m.M
	aI = base.B2i32(ci != 0)
	goto A
al:
	cn = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ae = cn
	goto am
V:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto D
	}
	cq = m.G18
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aL, cr)
	a = m.M
	if cs != 0 {
		goto ao
	}
	d = 599
	goto a
D:
	aM = Fn9714(m, af)
	a = m.M
	if aM != 0 {
		j = aM
		goto s
	}
	d = 599
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ag:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto E
	}
	cv = m.G18
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aP, cw)
	a = m.M
	if cx != 0 {
		goto ap
	}
	d = 604
	goto a
E:
	aQ = Fn9714(m, ag)
	a = m.M
	if aQ != 0 {
		i = aQ
		goto x
	}
	d = 604
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	s = ah
	n = ai
	aV = b + 32
	aW = 2
	goto ai
W:
	cF = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	e = cF
	goto X
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bc = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[139])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[145])))
	cH = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cG, aj, cH)
	a = m.M
	if D == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		k = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd + 1
	k = D
H:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cM = m.G23
	if cL == cM {
		goto at
	}
	t = 0
	E = k
	bk = b + 36
	bl = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	F = Fn9706(m, E, bk, bl)
	a = m.M
	if t == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if F != 0 {
		goto av
	}
	p = e
	q = 599
	goto e
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto J
	}
	cI = m.G18
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, be, cJ)
	a = m.M
	if cK != 0 {
		goto aw
	}
	p = e
	q = 599
	goto e
J:
	bf = Fn9714(m, aj)
	a = m.M
	if bf != 0 {
		k = bf
		goto H
	}
	p = e
	q = 599
	goto e
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
at:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bg + 1
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bh + 1
ay:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	t = al
	E = ak
	bk = b + 32
	bl = 2
	goto au
av:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G23
	if cN == cO {
		goto az
	}
	bu = b + 36
	u = 0
	G = e
	bv = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	g = Fn9706(m, G, bu, bv)
	a = m.M
	if u == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if g != 0 {
		goto aB
	}
	d = 599
	goto a
az:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bq + 1
aC:
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	bu = b + 32
	u = an
	G = am
	bv = 2
	goto aA
aB:
	cP = m.G9
	if g == cP {
		goto O
	}
	cQ = m.G10
	if g == cQ {
		goto O
	}
	cR = m.G5
	if g != cR {
		goto aE
	}
O:
	cS = m.G9
	bF = base.B2i32(g == cS)
	goto u
aE:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bC <= bD {
		bF = bD
		goto u
	}
	ao = g
	ap = bC
	aq = 599
	goto w
ab:
	at = m.Env.PyList_New(m, int32(0))
	a = m.M
	if at != 0 {
		goto aF
	}
	d = 602
	goto a
ac:
	cW = m.Env.PyObject_GetAttr(m, f, bI)
	a = m.M
	v = cW
	goto ad
ae:
	cX = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[146])))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bL == 0 {
		goto aG
	}
	cZ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	c = cZ
aH:
	ar = 600
	bM = 0
	if c != 0 {
		goto aI
	}
	w = v
	I = 0
	J = bM
	K = ar
	goto g
aG:
	c0 = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	c = c0
	goto aH
aI:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G31
	if c1 != c2 {
		goto P
	}
	c3 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if c3 == 0 {
		goto P
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN <= 1073741823 {
		goto aJ
	}
	H = c
p:
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T == 0 {
		w = v
		I = H
		J = bM
		K = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = v
	r = T
	goto j
Q:
	if 1073741823 < as {
		H = S
		goto p
	}
	bQ = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		H = S
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = S
	goto p
P:
	bP = m.Env.PySequence_List(m, c)
	a = m.M
	if bP != 0 {
		goto aK
	}
	w = v
	I = 0
	J = c
	K = ar
	goto g
aJ:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	S = c
	as = bO
	goto Q
aK:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	S = bP
	as = c4
	goto Q
aF:
	U = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if U == 0 {
		p = at
		q = 602
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = f
	r = U
	goto j
}
func Fn10461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, ct, c, cu, ai, aj, aB, cv, cw, v, T, cx, cy, cz, U, aC int32
	var b, cA, aD, cB, aE, cC, V, cD, cE, cF, aF, aG, cG, h, aH, ak int32
	var cH, aI, aJ, cI, cJ, cK, aK, cL, aL, cM, N, aM, aN, cN, W, cO int32
	var aO, cP, cQ, w, aP, cR, cS, e, aQ, aR, cT, aS, cU, aT, cV, cW int32
	var x, al, cX, cY, f, aU, aV, cZ, c0, aW, aX, aY, aZ, a0, c1, c2 int32
	var c3, c4, am, c5, an, X, a1, i, O, c6, c7, t, c8, a2, c9, a3 int32
	var da, db, y, dc, dd, F, a4, a5, ao, G, a6, a7, a8, a9, ba, Y int32
	var bb, bc, de, bd, df, dg, j, be, dh, bf, bg, di, dj, dk, bh, dl int32
	var bi, dm, P, bj, bk, dn, Z, do, aa, dp, dq, z, bl, dr, ds, ab int32
	var bm, bn, dt, du, A, ap, dv, dw, g, bo, bp, bq, br, bs, dx, dy int32
	var bt, bu, bv, bw, bx, dz, dA, dB, dC, aq, dD, ar, ac, by, d, dE int32
	var bz, dF, bA, dG, dH, B, bB, dI, dJ, n, bC, bD, Q, dK, dL, u int32
	var dM, bE, dN, bF, dO, dP, C, bG, dQ, dR, H, bH, bI, as, I, bJ int32
	var bK, bL, bM, bN, ad, bO, bP, bQ, bR, bS, bT, at, au, av, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, R, ch, ae, af, ag, aw, ax, ay, az, ci, o int32
	var p, q, k, r, l, cj, J, K, L, ck, cl, D, E, cm, cn, co int32
	var cp, s, ah, cq, cr, cs, S int32
	var dS int64
	var dT, dU float64
	_, _ = cz, cF
	aA = 0
	ct = m.G0
	c = ct - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aA
	cu = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dS
	if l3 == aA {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 54918
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 100125
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, V+99579, c)
	a = m.M
b:
	cs = m.G1
	Fn10278(m, cs+54908, 370, cs+2424)
	a = m.M
	S = 0
e:
	m.G0 = c + 80
	return S
r:
	aH = 372
	ak = 0
	if h == ak {
		R = aH
		goto c
	}
	cH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[149])))
	if h != aI {
		goto T
	}
	N = 1
f:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if N == 0 {
		goto U
	}
	cO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[150])))
	if W == 0 {
		goto V
	}
	cP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	w = cP
W:
	aP = 374
	if w == 0 {
		R = aP
		goto c
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[151])))
	e = m.Env.PyNumber_Rshift(m, w, cS)
	a = m.M
	if e == 0 {
		bo = w
		bp = aP
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[150])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aT == 0 {
		goto X
	}
	cV = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	x = cV
Y:
	al = 375
	if x == 0 {
		b6 = al
		b7 = e
		goto v
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[152])))
	f = m.Env.PyNumber_Rshift(m, x, cY)
	a = m.M
	if f == 0 {
		b8 = x
		b9 = al
		ca = e
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = m.G12
	if cZ != c0 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aW&1 == 0 {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX <= 1073741823 {
		goto ab
	}
	i = f
i:
	O = 376
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[153])))
	t = Fn10391(m, e, c7, 28)
	a = m.M
	if t == 0 {
		bU = i
		bV = O
		bW = e
		goto y
	}
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[154])))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto ac
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, b, a2)
	a = m.M
	y = da
ad:
	if y == 0 {
		bX = t
		bY = i
		bZ = O
		b0 = e
		goto z
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[155])))
	F = Fn10391(m, y, dd, 12)
	a = m.M
	if F != 0 {
		goto ae
	}
	o = t
	p = y
	q = 0
	k = i
	r = O
	l = e
a:
	Fn10253(m, p)
	a = m.M
	Fn10253(m, o)
	a = m.M
	Fn10253(m, q)
	a = m.M
	cj = m.G1
	Fn10278(m, cj+54908, r, cj+2424)
	a = m.M
	if l == 0 {
		D = k
		E = ak
		goto j
	}
	J = k
	K = ak
	L = l
k:
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		D = J
		E = K
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if cl != 0 {
		D = J
		E = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = J
	E = K
j:
	if D != 0 {
		goto af
	}
	s = E
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ah == 0 {
		S = s
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		S = s
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		S = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	S = s
	goto e
ag:
	cG = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	h = cG
	goto r
ah:
	if v == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
l:
	cA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[148])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aE == 0 {
		goto ag
	}
	cC = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	h = cC
	goto r
p:
	if l2 != 1 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	b = U
	goto l
q:
	cv = m.G1
	cw = Fn10378(m, l3, l1+l2<<2, c+64, c+76, l2, ai, cv+54918)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cw < 0 {
		goto ah
	}
	if l2 != 0 {
		b = v
		goto l
	}
	if v != 0 {
		b = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T + 54918
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T + 100125
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, T+99579, c+32)
	a = m.M
	goto b
R:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aj
	goto q
A:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	s = co
	goto d
m:
	ci = 0
	o = aw
	p = ax
	q = ay
	k = ci
	r = az
	l = ci
	goto a
g:
	aw = ae
	ax = 0
	ay = af
	az = ag
	goto m
c:
	ch = 0
	ae = ch
	af = ch
	ag = R
	goto g
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = m.G12
	if aJ != cI {
		goto ak
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cJ&-6 != 8 {
		N = 0
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = base.B2i32(cM == 6)
	goto f
ak:
	cK = m.G34
	if aJ == cK {
		dT = *(*float64)(unsafe.Add(a, uint32(h)+8))
		N = base.F64_eq(dT, float64(6))
		goto f
	}
	aK = 0
	cL = m.Env.PyObject_RichCompare(m, h, aI, int32(2))
	a = m.M
	aL = Fn10376(m, cL)
	a = m.M
	if aK <= aL {
		N = aL
		goto f
	}
	aw = aK
	ax = h
	ay = 0
	az = aH
	goto m
B:
	o = cc
	p = cd
	q = ce
	k = 0
	r = cf
	l = cg
	goto a
w:
	cb = 0
	cc = b8
	cd = cb
	ce = cb
	cf = b9
	cg = ca
	goto B
v:
	b8 = 0
	b9 = b6
	ca = b7
	goto w
C:
	b5 = 0
	cc = b5
	cd = b2
	ce = b5
	cf = b3
	cg = b4
	goto B
z:
	b1 = 0
	o = bX
	p = b1
	q = b1
	k = bY
	r = bZ
	l = b0
	goto a
y:
	bX = 0
	bY = bU
	bZ = bV
	b0 = bW
	goto z
n:
	J = au
	K = at
	L = av
	goto k
D:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	at = bR
	au = bS
	av = bT
	goto n
al:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G12
	if dx != dy {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt&1 == 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if bu <= 1073741823 {
		goto ao
	}
	d = g
o:
	dE = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[150])))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bA == 0 {
		goto ap
	}
	dG = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, b, bz)
	a = m.M
	B = dG
aq:
	bB = 386
	if B == 0 {
		b6 = bB
		b7 = d
		goto v
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[151])))
	n = m.Env.PyNumber_Rshift(m, B, dJ)
	a = m.M
	if n == 0 {
		b2 = B
		b3 = bB
		b4 = d
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	Q = 387
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[156])))
	u = Fn10391(m, d, dL, 48)
	a = m.M
	if u == 0 {
		bU = n
		bV = Q
		bW = d
		goto y
	}
	dM = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[154])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bF == 0 {
		goto ar
	}
	dO = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, b, bE)
	a = m.M
	C = dO
as:
	if C != 0 {
		goto at
	}
	bG = 0
	o = bG
	p = bG
	q = u
	k = n
	r = Q
	l = d
	goto a
t:
	bq = 0
	aw = bq
	ax = bo
	ay = bq
	az = bp
	goto m
U:
	de = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[148])))
	if W == 0 {
		goto au
	}
	df = m.T0[W].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	j = df
av:
	be = 377
	if j == 0 {
		R = be
		goto c
	}
	dh = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[157])))
	if j != bf {
		goto aw
	}
	P = 1
h:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	dn = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[150])))
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if P == 0 {
		goto ax
	}
	if aa == 0 {
		goto ay
	}
	dp = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, b, Z)
	a = m.M
	z = dp
az:
	bl = 379
	if z == 0 {
		R = bl
		goto c
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[158])))
	ab = m.Env.PyNumber_Rshift(m, z, ds)
	a = m.M
	if ab != 0 {
		goto aA
	}
	ae = 0
	af = z
	ag = bl
	goto g
V:
	cQ = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	w = cQ
	goto W
X:
	cW = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	x = cW
	goto Y
H:
	if 1073741823 < an {
		i = X
		goto i
	}
	a1 = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		i = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = X
	goto i
I:
	if am == 0 {
		b2 = f
		b3 = al
		b4 = e
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	an = c5
	X = am
	goto H
Z:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[159])))
	c4 = m.Env.PyNumber_And(m, f, c3)
	a = m.M
	am = c4
	goto I
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aW&2 == 0 {
		a0 = aZ
		goto aB
	}
	a0 = 1073741824 - aZ
aB:
	c1 = m.Env.PyLong_FromLong(m, a0&4095)
	a = m.M
	am = c1
	goto I
ab:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	an = aY
	X = f
	goto H
ac:
	db = m.Env.PyObject_GetAttr(m, b, a2)
	a = m.M
	y = db
	goto ad
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	ao = 0
	G = Fn10392(m, t, F, ao)
	a = m.M
	if G == ao {
		o = t
		p = ao
		q = F
		k = i
		r = O
		l = e
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	ba = 0
	Y = Fn10392(m, G, i, ba)
	a = m.M
	if Y == 0 {
		o = ba
		p = G
		q = 0
		k = i
		r = O
		l = e
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		at = Y
		au = i
		av = e
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc == 0 {
		bQ = G
		bR = Y
		bS = i
		bT = e
		goto D
	}
	J = i
	K = Y
	L = e
	goto k
au:
	dg = m.Env.PyObject_GetAttr(m, b, bd)
	a = m.M
	j = dg
	goto av
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	di = m.G12
	if bg != di {
		goto aC
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dj&-6 != 8 {
		P = 0
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = base.B2i32(dm == 7)
	goto h
aC:
	dk = m.G34
	if bg == dk {
		dU = *(*float64)(unsafe.Add(a, uint32(j)+8))
		P = base.F64_eq(dU, float64(7))
		goto h
	}
	bh = 0
	dl = m.Env.PyObject_RichCompare(m, j, bf, int32(2))
	a = m.M
	bi = Fn10376(m, dl)
	a = m.M
	if bh <= bi {
		P = bi
		goto h
	}
	ae = bh
	af = j
	ag = be
	goto g
ax:
	if aa == 0 {
		goto aD
	}
	dt = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, b, Z)
	a = m.M
	A = dt
aE:
	ap = 385
	if A == 0 {
		R = ap
		goto c
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[152])))
	g = m.Env.PyNumber_Rshift(m, A, dw)
	a = m.M
	if g != 0 {
		goto al
	}
	bo = A
	bp = ap
	goto t
ay:
	dq = m.Env.PyObject_GetAttr(m, b, Z)
	a = m.M
	z = dq
	goto az
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		s = ab
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn == 0 {
		co = ab
		cp = z
		goto A
	}
	s = ab
	goto d
aD:
	du = m.Env.PyObject_GetAttr(m, b, Z)
	a = m.M
	A = du
	goto aE
M:
	if 1073741823 < ar {
		d = ac
		goto o
	}
	by = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		d = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = ac
	goto o
N:
	if aq != 0 {
		goto aF
	}
	ae = 0
	af = g
	ag = ap
	goto g
am:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[159])))
	dC = m.Env.PyNumber_And(m, g, dB)
	a = m.M
	aq = dC
	goto N
an:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bt&2 == 0 {
		bx = bw
		goto aG
	}
	bx = 1073741824 - bw
aG:
	dz = m.Env.PyLong_FromLong(m, bx&4095)
	a = m.M
	aq = dz
	goto N
ao:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	ar = bv
	ac = g
	goto M
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = dD
	ac = aq
	goto M
ap:
	dH = m.Env.PyObject_GetAttr(m, b, bz)
	a = m.M
	B = dH
	goto aq
ar:
	dP = m.Env.PyObject_GetAttr(m, b, bE)
	a = m.M
	C = dP
	goto as
at:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[160])))
	H = Fn10391(m, C, dR, 32)
	a = m.M
	if H == 0 {
		o = 0
		p = C
		q = u
		k = n
		r = Q
		l = d
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	as = 0
	I = Fn10392(m, u, H, as)
	a = m.M
	if I == as {
		o = H
		p = as
		q = u
		k = n
		r = Q
		l = d
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	bN = 0
	ad = Fn10392(m, I, n, bN)
	a = m.M
	if ad == 0 {
		o = 0
		p = I
		q = bN
		k = n
		r = Q
		l = d
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		at = ad
		au = n
		av = d
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		J = n
		K = ad
		L = d
		goto k
	}
	bQ = I
	bR = ad
	bS = n
	bT = d
	goto D
af:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(cm <= 1073741823) {
		s = E
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		s = E
		goto d
	}
	co = E
	cp = D
	goto A
}
func Fn11420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	cT = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[162])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 62885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 20997
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+99579, b)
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
	Fn11290(m, bB+62866, 389, bB+2615)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 62885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 20997
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, G+99579, b+32)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[163])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[164])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[165])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[166])))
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
	Fn11290(m, bs+62866, 390, bs+2615)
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
	bK = Fn11373(m, l3, aj, b+56, P, b+72, l2, z, bJ+62885, P)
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
	bF = Fn11373(m, l3, aj, b+56, L, b+72, l2, z, bE+62885, L)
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
	bS = m.G18
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, av, bT)
	a = m.M
	if bU == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aw = Fn11297(m, V)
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
	cP = m.G10
	o = cP
	goto n
p:
	cO = m.G9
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[168])))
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
	b6 = m.G23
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
	d = Fn11284(m, r, aM, aN)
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
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[166])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[168])))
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
	cd = m.G34
	if s != cd {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G34
	if a3 != ce {
		goto an
	}
	cU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cf = m.G9
	if base.F64_ne(cV, cU) != 0 {
		goto b
	}
	e = cf
	goto a
ao:
	ct = m.G14
	if s != ct {
		goto ap
	}
	cu = m.G9
	if d == c {
		e = cu
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G14
	if cv != cw {
		goto c
	}
	cx = m.G10
	cy = m.G9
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
	cs = m.G10
	e = cs
	goto a
am:
	cj = m.G12
	if s != cj {
		goto ao
	}
	ck = m.G9
	if d == c {
		e = ck
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G12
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
	cm = m.G9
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
	cg = m.G12
	if a3 != cg {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = m.G9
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
	cp = m.G34
	if a5 != cp {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ag) {
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = m.G9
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
	cA = m.G13
	if s != cA {
		goto aA
	}
	cB = m.G9
	if d == c {
		e = cB
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G13
	if be != cC {
		goto aB
	}
	cD = Fn11421(m, d, c)
	a = m.M
	e = cD
	goto a
aq:
	bd = cy
	goto ar
aA:
	cG = m.G36
	if s != cG {
		goto c
	}
	cH = m.G9
	if d == c {
		e = cH
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G36
	if bf != cI {
		goto aC
	}
	cJ = Fn11423(m, d, c)
	a = m.M
	e = cJ
	goto a
aB:
	cE = m.G36
	if be != cE {
		goto c
	}
	cF = Fn11422(m, d, c)
	a = m.M
	e = cF
	goto a
aC:
	cK = m.G13
	if bf != cK {
		goto c
	}
	cL = Fn11424(m, d, c)
	a = m.M
	e = cL
	goto a
}
