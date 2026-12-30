//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p84"
	"unsafe"
)

func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bl, b, bm, S, ag, bn, bo, f, ah, bp, bq, br, bs, bt, T int32
	var bu, bv, bw, bx, ai, aj, by, ak, bz, al, bA, bB, k, bC, bD, bE int32
	var bF, am, an, C, bG, bH, bI, ao, ap, aq, bJ, ar, bK, as, bL, bM int32
	var l, at, au, bN, bO, av, aw, U, ax, ay, az, aA, aB, c, bP, aC int32
	var bQ, aD, bR, bS, e, bT, bU, bV, bW, aE, aF, r, aG, aH, n, t int32
	var V, d, aI, bX, bY, aJ, aK, aL, D, bZ, aM, b0, E, F, W, G int32
	var aN, h, H, u, j, i, b1, b2, aO, b3, X, aP, Y, aQ, Z, aR int32
	var aa, aS, aT, b4, b5, b6, aU, aV, aW, aX, s, g, aY, aZ, a0, b7 int32
	var b8, a1, I, a2, b9, ca, cb, cc, a3, J, a4, a5, a6, a7, a8, K int32
	var L, N, ab, a9, v, w, x, y, ba, bb, O, z, A, bc, bd, ac int32
	var cd, ad, P, Q, ae, be, o, p, bf, bg, bh, q, R, bi, bj, bk int32
	var B int32
	var ce int64
	_, _, _ = bt, bx, bI
	af = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	bm = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	if l3 == af {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	ag = 0
	bn = m.G1
	bo = Fn1731(m, l3, l1+l2<<2, b+72, b+68, ag, S, bn+22020)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo < ag {
		goto J
	}
	if f != 0 {
		goto K
	}
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 22020
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, ah+84514, b+48)
	a = m.M
a:
	bk = m.G1
	Fn1645(m, bk+21992, 76, bk+2171)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		B = q
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		B = q
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		B = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = q
	goto f
g:
	bh = m.G1
	Fn1645(m, bh+21992, 78, bh+2171)
	a = m.M
	q = 0
	goto d
e:
	if p == 0 {
		q = o
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		q = o
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		q = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto d
r:
	if 1073741823 < ad {
		o = P
		p = Q
		goto e
	}
	be = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = be
	if be != 0 {
		o = P
		p = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	o = P
	p = Q
	goto e
s:
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = cd
	P = 0
	Q = bd
	ae = ac
	goto r
h:
	bc = m.G1
	Fn1645(m, bc+21992, O, bc+2171)
	a = m.M
	if A != 0 {
		bd = z
		ac = A
		goto s
	}
	o = 0
	p = z
	goto e
j:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		O = v
		z = w
		A = y
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		O = v
		z = w
		A = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	O = v
	z = w
	A = y
	goto h
t:
	v = a9
	w = g
	x = h
	y = c
	goto j
k:
	a9 = 83
	goto t
l:
	ab = 0
	if L == ab {
		O = K
		z = ab
		A = N
		goto h
	}
	v = K
	w = ab
	x = L
	y = N
	goto j
u:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if ao == 0 {
		goto L
	}
	bJ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if as == 0 {
		goto M
	}
	bL = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	l = bL
N:
	if l == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
O:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	av = m.Env.PyObject_VectorcallMethod(m, bO, b+72, int32(-2147483647), au)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto m
	}
	U = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		ay = U
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax
P:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if av != 0 {
		c = av
		goto w
	}
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 22020
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 24961
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, C+94797, b+16)
	a = m.M
	goto a
K:
	by = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if al == 0 {
		goto Q
	}
	bA = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	k = bA
R:
	if k == 0 {
		goto g
	}
	bC = m.G12
	if k == bC {
		goto x
	}
	bD = m.G11
	if k == bD {
		goto x
	}
	bE = m.G5
	if k != bE {
		goto S
	}
x:
	bF = m.G12
	ao = base.B2i32(k == bF)
	goto u
J:
	if f == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
p:
	if l2 != 0 {
		goto q
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 22020
	bu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, T+84514, b)
	a = m.M
	goto a
Q:
	bB = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	k = bB
	goto R
S:
	am = 0
	an = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if am <= an {
		ao = an
		goto u
	}
	K = 78
	L = k
	N = am
	goto l
w:
	bP = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aD == 0 {
		goto T
	}
	bR = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	e = bR
U:
	if e == 0 {
		goto y
	}
	bT = m.G12
	if e == bT {
		goto z
	}
	bU = m.G11
	if e == bU {
		goto z
	}
	bV = m.G5
	if e != bV {
		goto V
	}
z:
	bW = m.G12
	aF = base.B2i32(e == bW)
W:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF != 0 {
		goto X
	}
	if 1073741823 < r {
		goto A
	}
	aG = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aH = 0
	n = m.Env.PyList_New(m, aH)
	a = m.M
	if n == aH {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	if t == 1073741823 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	if t == 0 {
		V = n
		goto B
	}
	d = n
b:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G30
	if aI == bX {
		goto Y
	}
	bY = m.G31
	if aI != bY {
		goto Z
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ <= 1073741823 {
		goto aa
	}
	h = d
	H = 0
	u = 0
n:
	j = H
	i = 0
c:
	if u != 0 {
		goto ab
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = m.G30
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b1 != b2 {
		goto ac
	}
	if aO <= j {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b3+j<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if aP < 1073741824 {
		Z = X
		aR = aP
		goto C
	}
	aa = X
D:
	s = j + 1
	g = aa
ad:
	if i == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = m.Env.PySequence_Contains(m, c, g)
	a = m.M
	if 0 <= a0 {
		goto ae
	}
	a9 = 82
	goto t
L:
	aA = 0
	aB = m.Env.PyList_New(m, aA)
	a = m.M
	if aB == aA {
		goto g
	}
	c = aB
	goto w
M:
	bM = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	l = bM
	goto N
T:
	bS = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	e = bS
	goto U
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	K = 81
	L = D
	N = c
	goto l
y:
	a6 = m.G1
	Fn1645(m, a6+21992, 81, a6+2171)
	a = m.M
	bd = 0
	ac = c
	goto s
V:
	aE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto W
	}
	K = 81
	L = e
	N = c
	goto l
B:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = V
	goto b
X:
	if 1073741823 < r {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		d = e
		goto b
	}
	V = e
	goto B
G:
	if 1073741823 < W {
		h = E
		H = F
		u = G
		goto n
	}
	aN = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		h = E
		H = F
		u = G
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = E
	H = F
	u = G
	goto n
Z:
	D = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if D == 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aM == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D
	F = -1
	W = b0
	G = aM
	goto G
aa:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	aL = 0
	E = d
	F = aL
	W = aK
	G = aL
	goto G
i:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto af
	}
	o = c
	p = i
	goto e
ab:
	aS = m.T0[u].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS != 0 {
		s = j
		g = aS
		goto ad
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto i
	}
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn1669(m, aT, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	v = 81
	w = i
	x = h
	y = c
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
	aa = Z
	goto D
ac:
	if aO <= j {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+16+j<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aQ {
		aa = Y
		goto D
	}
	Z = Y
	aR = aQ
	goto C
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
af:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	ad = aX
	P = c
	Q = i
	ae = c
	goto r
ae:
	if a0 != 0 {
		j = s
		i = g
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G30
	if b7 != b8 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 <= I {
		goto I
	}
	if I <= a1>>1 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b9+I<<2))) = g
	j = s
	i = g
	goto c
ah:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	a3 = 0
	J = m.Env.PyObject_VectorcallMethod(m, cc, b+72, int32(-2147483646), a3)
	a = m.M
	if J == a3 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		j = s
		i = g
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		j = s
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = s
	i = g
	goto c
I:
	ca = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= ca {
		j = s
		i = g
		goto c
	}
	goto k
	goto k
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b0, c, b1, s, t, ah, b2, b3, b4, ai, b5, b6, aj, ak, I, b7 int32
	var al, am, b, L, o, b8, b9, an, ca, N, ao, O, ap, P, aq, Q int32
	var ar, as, cb, cc, cd, at, au, av, aw, ax, ay, az, J, aA, aB, aC int32
	var ce, R, cf, C, aD, aE, cg, ch, ci, aF, i, cj, ck, aG, cl, cm int32
	var cn, aH, co, cp, S, T, aI, aJ, aK, aL, u, aM, p, aN, cq, cr int32
	var cs, ct, q, aO, j, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cu, cv int32
	var cw, cx, aY, aZ, a0, a1, a2, cy, a3, cz, a4, cA, a5, cB, cC, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, v, w, x, D, y, be, bf, bg, bh int32
	var bi, bj, bk, bl, r, cD, E, U, cE, d, cF, e, cG, cH, cI, cJ int32
	var bm, cK, bn, V, bo, W, X, bp, bq, Y, br, cL, F, bs, Z, aa int32
	var bt, cM, bu, ab, z, cN, cO, cP, K, ac, bv, ad, bw, cQ, bx, ae int32
	var by, cR, bz, G, af, cS, ag, cT, f, bA, bB, cU, bC, g, bD, h int32
	var bE, bF, bG, bH, H, bI, bJ, bK, bL, k, l, n, bM, bN, bO, bP int32
	var bQ, bR, bS, cV, cW, A, bT, bU, cX, cY, bV, bW, bX, bY, B, bZ int32
	_, _ = b4, cn
	b0 = m.G0
	c = b0 - 48
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b1 != 0 {
		bZ = 0
		goto L
	}
	if l2 != 0 {
		goto M
	}
	r = 121
a:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cD == 0 {
		goto N
	}
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if U != 0 {
		goto O
	}
	d = 0
P:
	cF = m.G25
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	if d == e {
		f = U
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+84))
	if -1 < cH {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cI&64 == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	if -1 < bm {
		goto q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if cK&64 == 0 {
		goto q
	}
	bn = 1
	if d == e {
		F = bn
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if V == 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if 1 <= bo {
		goto S
	}
	bs = 0
T:
	ag = bs
r:
	if ag == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)+88))
	f = cT
Q:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = bA
	if f != 0 {
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	k = bA
	l = cU
	n = bC
d:
	if l == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 42710
	cV = m.G6
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	A = m.Env.PyObject_CallFunction(m, cW, bS+24961, c)
	a = m.M
	if A != 0 {
		goto V
	}
	if f == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU == 0 {
		bX = f
		goto s
	}
b:
	bY = m.G1
	Fn1645(m, bY+31976, r, bY+2171)
	a = m.M
N:
	B = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1658(m, l0)
	a = m.M
	bZ = B
L:
	m.G0 = c + 48
	return bZ
M:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah + 85806
		b2 = m.G37
		b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
		b4 = m.Env.PyErr_Format(m, b3, ah+9457, c+16)
		a = m.M
		r = 122
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = m.G30
	if ai == b5 {
		goto W
	}
	b6 = m.G31
	if ai != b6 {
		goto X
	}
W:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		ak = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	ak = 0
Y:
	am = 0
	b = t
	L = ak
Z:
	o = am
aa:
	if L != 0 {
		goto ab
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b8 != b9 {
		goto ac
	}
	if an <= o {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(ca+o<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if ao < 1073741824 {
		P = N
		aq = ao
		goto t
	}
	Q = N
u:
	ay = Q
	az = o + 1
ad:
	J = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ay
	if J == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	aC = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6])))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ce, R, cf)
	a = m.M
	if C == 0 {
		goto ae
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		i = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
	i = C
v:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if ck != 0 {
		goto af
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 58963
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aG+55760, c+32)
	a = m.M
	aH = 0
	v = i
	w = aH
	x = 121
	D = b
	y = aH
w:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if w == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if v == 0 {
		r = x
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		r = x
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		r = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = x
	goto a
y:
	v = 0
	w = ba
	x = bb
	D = bc
	y = bd
	goto w
z:
	a9 = 0
	ba = a9
	bb = a7
	bc = a8
	bd = a9
	goto y
A:
	a7 = 122
	a8 = a6
	goto z
X:
	I = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if I == 0 {
		r = 122
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	if al == 0 {
		a6 = I
		goto A
	}
	am = -1
	b = I
	L = al
	goto Z
B:
	a7 = 121
	a8 = b
	goto z
ag:
	cy = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a3 {
		goto ah
	}
	cz = m.G12
	*(*int32)(unsafe.Add(a, uint32(cz))) = a3 + 1
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = m.G12
	if 1073741823 < a4 {
		B = cA
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	cB = m.G12
	if a5 != 0 {
		B = cB
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cC = m.G12
	B = cC
	goto e
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto C
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		B = av
		goto e
	}
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	B = ax
	goto e
ab:
	ar = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ar != 0 {
		ay = ar
		az = o
		goto ad
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto h
	}
	cb = m.G25
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn1669(m, as, cc)
	a = m.M
	if cd == 0 {
		a6 = b
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
	Q = P
	goto u
ac:
	if an <= o {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16+o<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		Q = O
		goto u
	}
	P = O
	aq = ap
	goto t
ae:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ai
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aE, ch)
	a = m.M
	if ci == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aF = Fn1648(m, R)
	a = m.M
	if aF == 0 {
		goto B
	}
	i = aF
	goto v
af:
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = m.G21
	if co == cp {
		goto aj
	}
	u = i
	aM = -2147483648
	p = 0
	aN = c + 40
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cs
	ct = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[8])))
	if q == 0 {
		aW = u
		aX = p
		goto al
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
am:
	j = m.Env.PyObject_Vectorcall(m, u, aN, aM, q)
	a = m.M
	if p == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if j != 0 {
		goto an
	}
	aV = 0
	aW = aV
	aX = aV
al:
	v = aW
	w = 0
	x = 121
	D = b
	y = aX
	goto w
aj:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto F
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	u = S
	aM = 1
	p = T
	aN = c + 36
	goto ak
an:
	cu = m.G12
	if j == cu {
		goto G
	}
	cv = m.G11
	if j == cv {
		goto G
	}
	cw = m.G5
	if j != cw {
		goto aq
	}
G:
	cx = m.G12
	a0 = base.B2i32(j == cx)
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if a0 == 0 {
		o = az
		goto aa
	}
	goto ag
aq:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto ar
	}
	ba = j
	bb = 121
	bc = b
	bd = aY
	goto y
O:
	cE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d = cE
	goto P
i:
	cS = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ag = cS
	goto r
q:
	if bm&67108864 == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= Z {
		goto as
	}
	af = 0
I:
	ag = af
	goto r
c:
	bs = F
	goto T
R:
	Y = d
at:
	if Y == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if br != e {
		Y = br
		goto at
	}
	F = bn
	goto c
S:
	W = V + 16
	X = bo + -1
av:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = base.B2i32(bp == e)
	if bp == e {
		F = bq
		goto c
	}
	if X != 0 {
		W = W + 4
		X = X + -1
		goto av
	}
	F = bq
	goto c
au:
	cL = m.G18
	F = base.B2i32(e == cL)
	goto c
as:
	aa = e + 16
	bt = Z
aw:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d == cM {
		goto ax
	}
	bu = bt + -1
	if bu != 0 {
		aa = aa + 4
		bt = bu
		goto aw
	}
	ab = 0
ay:
	z = *(*int32)(unsafe.Add(a, uint32(e+16+ab<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if -1 < cO {
		goto f
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if cP&64 == 0 {
		goto f
	}
	K = 1
	if d == z {
		G = K
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ac == 0 {
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bv < 1 {
		goto f
	}
	ad = ac + 16
	bw = bv
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cQ == z {
		G = K
		goto g
	}
	bx = bw + -1
	if bx == 0 {
		goto f
	}
	ad = ad + 4
	bw = bx
	goto aA
ax:
	af = 1
	goto I
g:
	af = G
	goto I
aB:
	G = 0
	goto g
f:
	bz = ab + 1
	if bz != Z {
		ab = bz
		goto ay
	}
	goto aB
az:
	ae = d
aC:
	if ae == 0 {
		goto aD
	}
	by = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if by != z {
		ae = by
		goto aC
	}
	G = K
	goto g
aD:
	cR = m.G18
	if z == cR {
		G = K
		goto g
	}
	goto f
U:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bD + 1
aE:
	h = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if h == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
J:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bF + 1
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if h == 0 {
		k = g
		l = H
		n = 0
		goto d
	}
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		k = g
		l = H
		n = h
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		k = g
		l = H
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	l = H
	n = h
	goto d
K:
	if h != 0 {
		goto aH
	}
	k = g
	l = H
	n = 0
	goto d
s:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto b
V:
	m.Env.PyException_SetCause(m, A, f)
	a = m.M
	cX = m.G6
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetObject(m, cY, A)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto b
	}
	bX = A
	goto s
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a7, b, a8, z, N, a9, ba, c, O, bb, bc, bd, be, bf, A int32
	var bg, bh, bi, bj, P, Q, bk, R, bl, S, bm, bn, g, bo, bp, bq int32
	var br, T, x, bs, bt, bu, U, V, W, bv, X, bw, Y, bx, by, B int32
	var Z, bz, C, bA, p, aa, ab, bB, bC, bD, ac, e, bE, ad, bF, ae int32
	var bG, bH, k, bI, bJ, D, E, af, ag, ah, ai, q, aj, l, ak, h int32
	var al, am, an, ao, ap, aq, r, bK, bL, bM, bN, ar, as, at, au, av int32
	var aw, ax, ay, bO, F, bP, s, az, aA, bQ, bR, bS, aB, f, bT, aC int32
	var bU, aD, bV, bW, n, bX, bY, G, H, aE, aF, aG, aH, aI, t, o int32
	var aJ, i, aK, aL, aM, aN, aO, aP, bZ, b0, b1, b2, aQ, u, v, aR int32
	var aS, aT, aU, aV, I, J, d, aW, aX, aY, aZ, a0, a1, a2, b3, K int32
	var a3, b4, b5, j, y, a4, a5, a6, w int32
	var b6 int64
	_, _, _ = bf, bj, bu
	L = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	a8 = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	if l3 == L {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	N = 0
	a9 = m.G1
	ba = Fn1731(m, l3, l1+l2<<2, b+72, b+68, N, z, a9+55740)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba < N {
		goto C
	}
	if c != 0 {
		goto D
	}
	O = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 55740
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, O+84514, b+48)
	a = m.M
b:
	a6 = m.G1
	Fn1645(m, a6+55712, 240, a6+2171)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		w = j
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		w = j
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = j
	goto d
k:
	b3 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[9])))
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[9])))
	j = b5
	goto c
l:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if aX != 0 {
		goto k
	}
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		j = a0
		goto c
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	j = a2
	goto c
a:
	aW = m.G1
	Fn1645(m, aW+55712, d, aW+2171)
	a = m.M
	j = 0
	goto c
e:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	goto a
E:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = 243
	if aU != 0 {
		d = aV
		goto a
	}
	I = aV
	J = f
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		d = u
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS == 0 {
		I = u
		J = v
		goto e
	}
	d = u
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if U == 0 {
		goto F
	}
	bv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[10])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if Y == 0 {
		goto G
	}
	bx = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	B = bx
H:
	if B != 0 {
		j = B
		goto c
	}
	d = 242
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 55740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 24961
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+94797, b+16)
	a = m.M
	goto b
D:
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[10])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if S == 0 {
		goto I
	}
	bm = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = bm
J:
	if g != 0 {
		goto K
	}
	d = 241
	goto a
C:
	if c == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto j
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 55740
	bg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+84514, b)
	a = m.M
	goto b
I:
	bn = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = bn
	goto J
K:
	bo = m.G12
	if g == bo {
		goto p
	}
	bp = m.G11
	if g == bp {
		goto p
	}
	bq = m.G5
	if g != bq {
		goto L
	}
p:
	br = m.G12
	U = base.B2i32(g == br)
	goto n
L:
	T = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= T {
		U = T
		goto n
	}
	u = 241
	v = g
	goto f
F:
	Z = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bz, C, bA)
	a = m.M
	if p == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		e = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
	e = p
q:
	bE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ae == 0 {
		goto N
	}
	bG = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	k = bG
O:
	if k == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G21
	if bI == bJ {
		goto Q
	}
	q = e
	aj = b + 76
	l = 0
	ak = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	h = Fn1643(m, q, aj, ak)
	a = m.M
	if l == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	r = 243
	if h == 0 {
		d = r
		goto a
	}
	bK = m.G12
	if h == bK {
		goto t
	}
	bL = m.G11
	if h == bL {
		goto t
	}
	bM = m.G5
	if h != bM {
		goto S
	}
t:
	bN = m.G12
	av = base.B2i32(h == bN)
T:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if av != 0 {
		goto k
	}
	ay = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[13])))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, F, bP)
	a = m.M
	if s == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		f = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	f = s
v:
	bT = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[12])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aD == 0 {
		goto V
	}
	bV = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	n = bV
W:
	if n == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = m.G21
	if bX == bY {
		goto X
	}
	aI = b + 76
	t = f
	o = 0
	aJ = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	i = Fn1643(m, t, aI, aJ)
	a = m.M
	if o == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if i == 0 {
		d = r
		goto a
	}
	bZ = m.G12
	if i == bZ {
		goto y
	}
	b0 = m.G11
	if i == b0 {
		goto y
	}
	b1 = m.G5
	if i != b1 {
		goto Z
	}
y:
	b2 = m.G12
	aX = base.B2i32(i == b2)
	goto l
G:
	by = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	B = by
	goto H
M:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto z
	}
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ab, bC)
	a = m.M
	if bD != 0 {
		goto aa
	}
	d = 243
	goto a
z:
	ac = Fn1648(m, C)
	a = m.M
	if ac != 0 {
		e = ac
		goto q
	}
	d = 243
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
N:
	bH = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	k = bH
	goto O
P:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto ab
	}
	d = 243
	goto a
Q:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto A
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	q = D
	aj = b + 72
	l = E
	ak = 2
	goto R
S:
	ar = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ar {
		av = ar
		goto T
	}
	u = 243
	v = h
	goto f
ab:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 243
	if at == 0 {
		I = au
		J = e
		goto e
	}
	d = au
	goto a
U:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ae
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aA, bR)
	a = m.M
	if bS == 0 {
		d = r
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aB = Fn1648(m, F)
	a = m.M
	if aB == 0 {
		d = r
		goto a
	}
	f = aB
	goto v
V:
	bW = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	n = bW
	goto W
X:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
af:
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aI = b + 72
	t = G
	o = H
	aJ = 2
	goto Y
Z:
	aQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aQ {
		aX = aQ
		goto l
	}
	u = 243
	v = i
	goto f
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a1, b, n, B, C, G, a2, a3, H, a4, I, a5, J, g, K int32
	var a6, o, L, d, N, a7, O, a8, P, h, Q, a9, R, ba, S, i int32
	var bb, j, k, D, bc, bd, be, bf, p, bg, bh, bi, q, bj, bk, bl int32
	var bm, T, c, bn, U, bo, bp, V, W, bq, X, br, Y, bs, bt, Z int32
	var bu, aa, bv, ab, bw, bx, ac, ad, ae, by, bz, f, af, ag, r, bA int32
	var ah, bB, ai, bC, bD, aj, s, ak, bE, al, bF, am, bG, bH, an, bI int32
	var ao, bJ, ap, bK, bL, aq, ar, as, at, au, e, av, l, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, bN, bO int32
	var bP, bQ, t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU int32
	var aV, y, aW, aX, z, aY, aZ, a0, A int32
	var E, bR, bS, bT, bU int64
	_, _, _, _ = bf, bi, bl, bQ
	F = 0
	a1 = m.G0
	b = a1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	n = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == F {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 95378
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+94797, b+16)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	a0 = m.G1
	Fn3629(m, a0+72628, 59, a0+4345)
	a = m.M
	A = 0
j:
	m.G0 = b + 160
	return A
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aK)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aL+84514, b+80)
	a = m.M
	goto b
y:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[19])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if U == 0 {
		goto z
	}
	bo = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = bo
A:
	W = 0
	if W <= V {
		goto B
	}
	e = 154
a:
	av = m.G1
	Fn3629(m, av+72628, e, av+4345)
	a = m.M
	l = W
n:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		A = l
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		A = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = l
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 95378
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, q+94797, b+48)
	a = m.M
	goto b
k:
	if l2 != 1 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 74495
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+84514, b)
	a = m.M
	goto b
l:
	a2 = m.G1
	a3 = Fn3734(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+74495)
	a = m.M
	if a3 < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H != 0 {
		g = H
		goto D
	}
	a4 = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < I {
		goto E
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = I + 1
E:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	g = J
D:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K != 0 {
		d = K
		goto F
	}
	a6 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	d = o
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != 0 {
		h = N
		goto H
	}
	a7 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < O {
		goto I
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = O + 1
I:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	h = P
H:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Q != 0 {
		i = Q
		goto J
	}
	a9 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < R {
		goto K
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = R + 1
K:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	i = S
J:
	if l2 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto C
	}
L:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j != 0 {
		goto M
	}
	aK = b + 96 | 4
	goto m
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	goto l
M:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k != 0 {
		goto y
	}
	aK = b + 96 | 8
	goto m
z:
	bp = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = bp
	goto A
B:
	bq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[18])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if Y == 0 {
		goto O
	}
	bs = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, j)
	a = m.M
	Z = bs
P:
	if 0 <= Z {
		goto Q
	}
	e = 155
	goto a
O:
	bt = m.Env.PyObject_SetAttr(m, c, X, j)
	a = m.M
	Z = bt
	goto P
Q:
	bu = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[21])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ab == 0 {
		goto R
	}
	bw = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, k)
	a = m.M
	ac = bw
S:
	if 0 <= ac {
		goto T
	}
	e = 156
	goto a
R:
	bx = m.Env.PyObject_SetAttr(m, c, aa, k)
	a = m.M
	ac = bx
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
U:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bz, b+96, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	r = 157
	if f == 0 {
		e = r
		goto a
	}
	bA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[23])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ai == 0 {
		goto V
	}
	bC = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, f)
	a = m.M
	aj = bC
W:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj < 0 {
		goto X
	}
	if 1073741823 < s {
		goto v
	}
	ak = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[24])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if am == 0 {
		goto Y
	}
	bG = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, h)
	a = m.M
	an = bG
Z:
	if 0 <= an {
		goto aa
	}
	e = 158
	goto a
V:
	bD = m.Env.PyObject_SetAttr(m, c, ah, f)
	a = m.M
	aj = bD
	goto W
X:
	if 1073741823 < s {
		e = r
		goto a
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = r
	goto a
Y:
	bH = m.Env.PyObject_SetAttr(m, c, al, h)
	a = m.M
	an = bH
	goto Z
aa:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[25])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if ap == 0 {
		goto ab
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = bK
ac:
	if 0 <= aq {
		goto ad
	}
	e = 159
	goto a
ab:
	bL = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = bL
	goto ac
ad:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		l = ar
		goto n
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	l = at
	goto n
}
func Fn4125(m *base.Module) int32 {
	a := m.M
	var ab, b, y, d, r, ac, ad, ae, af, ag, z, g, ah, ai, aj, ak int32
	var al, am, an, ao, ap, A, s, aq, ar, as, at, au, B, c, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, t, ba, bb, bc, bd int32
	var be, G, u, bf, bg, bh, bi, bj, H, h, bk, bl, bm, bn, bo, bp int32
	var bq, br, I, i, bs, bt, bu, bv, bw, bx, by, bz, J, l, bA, bB int32
	var bC, bD, bE, bF, K, n, bG, bH, bI, bJ, bK, bL, L, e, bM, bN int32
	var bO, bP, bQ, N, bR, bS, bT, bU, O, f, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, P, o, b5, b6, b7, b8, b9, ca, Q, j, cb, cc int32
	var cd, R, ce, cf, cg, ch, S, p, ci, cj, ck, cl, cm, cn, T, k int32
	var co, cp, cq, cr, cs, ct, cu, U, q, cv, cw, cx, cy, cz, cA, V int32
	var W, X, w, Y, x, Z, aa, v int32
	ab = m.G0
	b = ab - 256
	m.G0 = b
	y = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		v = y
		goto b
	}
	r = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	z = Fn4145(m, b+76, b+80, ae, af, ag, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	A = Fn4145(m, b+72, b+80, an, ao, ap, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	B = Fn4145(m, b+68, b+80, as, at, au, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	F = Fn4145(m, b+64, b+80, a8, a7, a6, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	G = Fn4145(m, b+60, b+80, bc, bd, be, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84]))) = G
	if G == 0 {
		goto a
	}
	u = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	H = Fn4145(m, b+56, b+80, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	I = Fn4145(m, b+52, b+80, bp, bq, br, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	J = Fn4145(m, b+48, b+80, bx, by, bz, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	K = Fn4145(m, b+44, b+80, bD, bE, bF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	L = Fn4145(m, b+40, b+80, bJ, bK, bL, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	O = Fn4145(m, b+36, b+80, bS, bT, bU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = O
	if O == 0 {
		goto a
	}
	f = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	P = Fn4145(m, b+32, b+80, b2, b3, b4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))) = P
	if P == 0 {
		goto a
	}
	o = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	Q = Fn4145(m, b+28, b+80, b8, b9, ca, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	S = Fn4145(m, b+24, b+80, cf, cg, ch, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	T = Fn4145(m, b+20, b+80, cl, cm, cn, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	U = Fn4145(m, b+16, b+80, cs, ct, cu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139]))) = U
	if U == 0 {
		goto a
	}
	q = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	V = Fn4145(m, b+12, b+80, cy, cz, cA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	w = 0
	if X == w {
		aa = w
		goto c
	}
	v = w
b:
	m.G0 = b + 256
	return v
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		v = y
		goto b
	}
	x = -1
	Z = Y + x
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		v = x
		goto b
	}
	aa = x
	goto c
}
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, a3, b, k, a4, a5, N, a6, a7, a8, z, a9, t, O, ba, bb int32
	var bc, bd, P, be, Q, bf, bg, e, R, S, T, bh, bi, i, U, A int32
	var V, W, X, bj, bk, bl, bm, Y, Z, aa, ab, ac, ad, u, ae, bn int32
	var bo, bp, bq, af, br, ag, bs, bt, f, B, ah, ai, bu, bv, n, aj int32
	var C, ak, al, am, an, ao, ap, D, aq, ar, v, w, as, at, au, bw int32
	var bx, by, av, x, aw, bz, bA, bB, bC, ax, bD, ay, bE, bF, g, E int32
	var az, aA, bG, bH, o, aB, F, aC, aD, aE, aF, aG, aH, bI, y, aI int32
	var aJ, l, aK, bJ, bK, aL, bL, bM, bN, d, aM, bO, p, bP, bQ, G int32
	var bR, bS, bT, j, bU, bV, bW, bX, bY, H, aN, aO, bZ, q, aP, aQ int32
	var I, aR, b0, b1, aS, b2, b3, b4, h, b5, b6, b7, b8, aT, J, r int32
	var s, aU, aV, c, b9, aW, aX, aY, aZ, ca, K, a0, cb, a1, cc, a2 int32
	_, _, _ = bc, bp, bB
	L = 0
	a3 = m.G0
	b = a3 - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		a2 = L
	}
F:
	m.G0 = b + 48
	return a2
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = cc
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = cb
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	goto b
o:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aX != 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = 1
	goto f
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	aW = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, aW+51982, c, aW+1187)
	a = m.M
	goto b
g:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		c = s
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = m.G9
	bK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[146])))
	if aK == bJ {
		goto H
	}
	bL = m.G32
	if aK != bL {
		goto I
	}
H:
	bM = Fn4655(m, l, aL)
	a = m.M
	d = bM
J:
	aM = 146
	if d == 0 {
		c = aM
		goto a
	}
	bO = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[147])))
	bP = m.G5
	if p != bP {
		goto K
	}
	bQ = m.G5
	if d != bQ {
		goto c
	}
	q = 1
d:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if q == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b0 = m.G9
	b1 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[148])))
	if aR == b0 {
		goto L
	}
	b2 = m.G32
	if aR != b2 {
		goto M
	}
L:
	b3 = Fn4655(m, I, aS)
	a = m.M
	h = b3
N:
	if h == 0 {
		c = aM
		goto a
	}
	b5 = m.G12
	if h == b5 {
		goto r
	}
	b6 = m.G11
	if h == b6 {
		goto r
	}
	b7 = m.G5
	if h != b7 {
		goto O
	}
r:
	b8 = m.G12
	aX = base.B2i32(h == b8)
	goto o
s:
	x = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if x != 0 {
		goto P
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 39571
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, aw+55760, b)
	a = m.M
	c = 145
	goto a
Q:
	au = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[146])))
	bx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	by = m.Env.PyDict_SetItem(m, v, bw, bx)
	a = m.M
	if 0 <= by {
		goto R
	}
	r = v
	s = 144
	goto g
S:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
t:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto Q
	}
	c = 144
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aa == 0 {
		av = ad
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if u != 0 {
		goto T
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 39571
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ae+55760, b+32)
	a = m.M
	c = 143
	goto a
E:
	if l2 != 0 {
		goto U
	}
	c = 145
	goto a
D:
	if l2 != 0 {
		goto t
	}
	c = 143
	goto a
C:
	a5 = m.G5
	if l2 == a5 {
		goto V
	}
	N = 140
	if l2 == 0 {
		c = N
		goto a
	}
	a6 = m.G1
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+56311)
	a = m.M
	c = N
	goto a
V:
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a9 == 0 {
		av = z
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if t == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 39571
		ba = m.G16
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, O+55760, b+16)
		a = m.M
		c = 142
		goto a
	}
	bd = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[144])))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if Q == 0 {
		goto W
	}
	bf = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, t, P)
	a = m.M
	e = bf
X:
	R = 142
	if e == 0 {
		c = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
Y:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	i = m.Env.PyObject_VectorcallMethod(m, bi, b+36, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto j
	}
	A = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		W = A
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto j
	}
	W = V
Z:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if i == 0 {
		c = R
		goto a
	}
	bj = m.G12
	if i == bj {
		goto w
	}
	bk = m.G11
	if i == bk {
		goto w
	}
	bl = m.G5
	if i != bl {
		goto aa
	}
w:
	bm = m.G12
	aa = base.B2i32(i == bm)
	goto u
W:
	bg = m.Env.PyObject_GetAttr(m, t, P)
	a = m.M
	e = bg
	goto X
aa:
	Y = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= Y {
		aa = Y
		goto u
	}
	r = i
	s = 142
	goto g
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		l = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
	l = l2
	goto h
T:
	bq = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[151])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ag == 0 {
		goto ab
	}
	bs = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, u, af)
	a = m.M
	f = bs
ac:
	B = 143
	if f == 0 {
		c = B
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
ad:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	n = m.Env.PyObject_VectorcallMethod(m, bv, b+36, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto k
	}
	C = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		al = C
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto k
	}
	al = ak
ae:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if n == 0 {
		c = B
		goto a
	}
	an = Fn4647(m, l0, n, b+44)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if an == 1 {
		goto S
	}
	if an != 0 {
		c = B
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto t
ab:
	bt = m.Env.PyObject_GetAttr(m, u, af)
	a = m.M
	f = bt
	goto ac
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	goto b
P:
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[144])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto af
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, x, ax)
	a = m.M
	g = bE
ag:
	E = 145
	if g == 0 {
		c = E
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ah:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	o = m.Env.PyObject_VectorcallMethod(m, bH, b+36, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto l
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		aD = F
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC
ai:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if o == 0 {
		c = E
		goto a
	}
	aF = Fn4647(m, l0, o, b+44)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aF == 1 {
		goto aj
	}
	if aF != 0 {
		c = E
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	l = bI
	goto h
af:
	bF = m.Env.PyObject_GetAttr(m, x, ax)
	a = m.M
	g = bF
	goto ag
aj:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
I:
	bN = m.Env.PyObject_GetItem(m, l, aL)
	a = m.M
	d = bN
	goto J
n:
	r = J
	s = 146
	goto g
ak:
	bZ = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(bZ != 0)
	goto d
c:
	j = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if j == 0 {
		J = d
		goto n
	}
	bU = m.G12
	if j == bU {
		goto A
	}
	bV = m.G11
	if j == bV {
		goto A
	}
	bW = m.G5
	if j != bW {
		goto al
	}
A:
	bX = m.G12
	H = base.B2i32(j == bX)
am:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if 0 <= H {
		q = H
		goto d
	}
	J = d
	goto n
K:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G33
	if G == bR {
		goto c
	}
	bS = m.G34
	if G != bS {
		goto an
	}
	if d != p {
		goto c
	}
	q = 1
	goto d
an:
	bT = m.G20
	if G != bT {
		goto c
	}
	if d != p {
		goto ak
	}
	q = 1
	goto d
al:
	bY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	H = bY
	goto am
M:
	b4 = m.Env.PyObject_GetItem(m, I, aS)
	a = m.M
	h = b4
	goto N
O:
	aT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aT {
		aX = aT
		goto o
	}
	J = h
	goto n
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, V, bi, z, W, J, X, K, Y, bj, bk, L, Z, N, aa int32
	var A, bl, bm, bn, bo, bp, ab, O, P, ac, bq, ad, ae, Q, j, k int32
	var br, bs, bt, bu, af, bv, ag, l, n, bw, ah, bx, by, d, bz, ai int32
	var bA, aj, bB, bC, f, ak, bD, R, bE, u, al, am, bF, bG, bH, an int32
	var c, bI, ao, bJ, ap, bK, bL, g, aq, ar, e, as, at, bM, au, bN int32
	var av, bO, bP, h, aw, o, ax, ay, p, az, aA, aB, aC, S, v, bQ int32
	var bR, T, U, aD, aE, aF, aG, w, q, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, B, C, r, s, t, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, D, a4, a5, a6, a7, i, E, a8, a9, F, ba int32
	var bb, x, G, bS, bT, bU, H, bc, bd, I, be, bf, bg, y int32
	var bV int64
	_, _ = bn, bU
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 61618
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, A+94797, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bg = m.G1
	Fn4859(m, bg+61599, 878, bg+1878)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 61618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24961
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, G+94797, b+32)
	a = m.M
	goto c
G:
	x = j + 2
	goto b
H:
	x = j + 3
	goto b
f:
	bv = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[155])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ah == 0 {
		goto I
	}
	bx = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, ag)
	a = m.M
	d = bx
J:
	if d == 0 {
		goto g
	}
	bz = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[155])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aj == 0 {
		goto K
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	f = bB
L:
	if f == 0 {
		goto M
	}
	ak = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[156])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[157])))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bD, R, bE)
	a = m.M
	if u == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		c = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	c = u
q:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[158])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ap == 0 {
		goto O
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, n, ao)
	a = m.M
	g = bK
P:
	if g != 0 {
		goto Q
	}
	aq = 0
	B = aq
	C = aq
i:
	r = B
	s = 0
	t = C
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if r == 0 {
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
	if t == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if s == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	a3 = m.G1
	Fn4859(m, a3+61599, 881, a3+1878)
	a = m.M
	D = 0
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		i = D
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		i = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = D
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		y = i
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		y = i
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = i
	goto e
u:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto S
	}
	O = l2
	P = b + 56 + l2<<2
	ac = ab
T:
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if bq == 0 {
		x = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto T
	}
	Q = ad
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 56 + Q<<2
U:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if br == 0 {
		x = j
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bs != 0 {
		goto V
	}
	x = j + 1
	goto b
D:
	bo = m.G1
	bp = Fn4959(m, l3, W, b+64, b+56, l2, z, bo+61618)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto f
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bj = m.G1
	bk = Fn4959(m, l3, W, b+64, b+56, l2, z, bj+61618)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto p
V:
	bt = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bt == 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bu == 0 {
		goto H
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto U
	}
	goto f
I:
	by = m.Env.PyObject_GetAttr(m, n, ag)
	a = m.M
	d = by
	goto J
g:
	aU = m.G1
	Fn4859(m, aU+61599, 880, aU+1878)
	a = m.M
	i = 0
	goto l
K:
	bC = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	f = bC
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto aa
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, am, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	an = Fn4855(m, R)
	a = m.M
	if an == 0 {
		goto a
	}
	c = an
	goto q
O:
	bL = m.Env.PyObject_GetAttr(m, n, ao)
	a = m.M
	g = bL
	goto P
Q:
	ar = 0
	e = Fn4975(m, g, f, ar)
	a = m.M
	if e == 0 {
		r = g
		s = ar
		t = 0
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[158])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if av == 0 {
		goto ab
	}
	bO = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l, au)
	a = m.M
	h = bO
ac:
	if h != 0 {
		goto ad
	}
	B = 0
	C = e
	goto i
ab:
	bP = m.Env.PyObject_GetAttr(m, l, au)
	a = m.M
	h = bP
	goto ac
ad:
	aw = 0
	o = Fn4975(m, h, d, aw)
	a = m.M
	if o == aw {
		B = h
		C = e
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	p = m.Env.PyNumber_Remainder(m, e, o)
	a = m.M
	if p == 0 {
		r = 0
		s = o
		t = e
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	S = 0
	v = Fn4975(m, d, f, S)
	a = m.M
	if v == S {
		B = p
		C = S
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G21
	if bQ == bR {
		goto ae
	}
	w = c
	q = 0
	aH = b + 68
	aI = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aJ = Fn4845(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if aJ != 0 {
		D = aJ
		goto R
	}
	goto a
ae:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	w = T
	q = U
	aH = b + 64
	aI = 3
	goto af
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var i, j, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, k int32
	var bz, bA, P, Q, aq, ar, as, at, l, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, bL, q, S, bM, aG, T, aH, aI, aJ, aK, r, aL, U int32
	var V, W, bN, bO, X, aM, aN, aO, aP, aQ, bP, bQ, s, aR, aS, bR int32
	var bS, n, aT, aU, aV, aW, e, aX, aY, aZ, h, y, a0, a1, z, a2 int32
	var a3, t, A, bT, bU, bV, B, a4, a5, C, a6, a7, a8, u int32
	var bW int64
	var o float64
	_, _, _ = bf, bp, bV
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bW = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	if l3 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto r
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 24961
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+94797, b+16)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn5134(m, a8+69065, 212, a8+2003)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+94797, b+48)
	a = m.M
	goto d
D:
	t = i + 2
	goto c
E:
	t = i + 3
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 39824
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+55760, b)
	a = m.M
a:
	aZ = m.G1
	Fn5134(m, aZ+69065, 213, aZ+2003)
	a = m.M
	h = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = h
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = h
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = h
	goto f
t:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		t = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto J
	}
	t = i + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn5294(m, l3, Z, b+80, I, b+72, l2, v, bg+69088, I)
	a = m.M
	if bh < I {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto g
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn5294(m, l3, Z, b+80, F, b+72, l2, v, bb+69088, F)
	a = m.M
	if bc < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto s
J:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	ai = i + 4
	if ai != 2 {
		i = ai
		j = j + 16
		goto I
	}
	goto g
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[161])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto u
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[161])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	k = bx
S:
	if k == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G21
	if bz == bA {
		goto T
	}
	l = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = Fn5122(m, p, au, av)
	a = m.M
	if l == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if c == 0 {
		goto a
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162])))
	bC = m.G5
	if g == bC {
		goto h
	}
	bD = m.G11
	if c == g {
		e = bD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G33
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G12
	if base.F64_lt(o, base.F64_convert_i32_s(bF*(1-R&3))) == 0 {
		goto i
	}
	e = bG
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		h = e
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		h = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto l
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
h:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(0))
	a = m.M
	if aU != 0 {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
o:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	e = n
	goto b
j:
	bS = m.G11
	n = bS
	goto o
y:
	bR = m.G12
	if aS < 0 {
		n = bR
		goto o
	}
	goto j
p:
	if s == 0 {
		goto j
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bP - bQ
	goto p
u:
	if d == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	k = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	l = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bL = m.G34
	if aE != bL {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	if r == 0 {
		goto j
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bN - bO
	if uint32(V) < 2 {
		s = X
		goto p
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto p
i:
	bK = m.G11
	e = bK
	goto b
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G12
	if base.F64_lt(o, float64(0)) == 0 {
		goto i
	}
	e = bH
	goto b
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aF) {
		goto i
	}
	bI = m.G12
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		e = bI
		goto b
	}
	goto h
ag:
	bJ = m.G12
	if aF == 0 {
		e = bJ
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto h
	}
	goto i
ac:
	bM = m.G12
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		n = bM
		goto o
	}
	if uint32(T) < uint32(aH) {
		goto j
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var i, j, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, k int32
	var bz, bA, P, Q, aq, ar, as, at, l, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, q, S, aG, T, aH, bL, aI, aJ, aK, r, aL, U, V int32
	var W, bM, bN, X, aM, aN, aO, aP, aQ, bO, bP, s, aR, aS, bQ, bR int32
	var n, aT, aU, aV, aW, aX, bS, e, aY, aZ, h, y, a0, a1, z, a2 int32
	var a3, t, A, bT, bU, bV, B, a4, a5, C, a6, a7, a8, u int32
	var bW int64
	var o float64
	_, _, _ = bf, bp, bV
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bW = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	if l3 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto r
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 24961
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+94797, b+16)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn5134(m, a8+74583, 214, a8+2003)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+94797, b+48)
	a = m.M
	goto d
D:
	t = i + 2
	goto c
E:
	t = i + 3
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 39824
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+55760, b)
	a = m.M
b:
	aX = m.G1
	Fn5134(m, aX+74583, 215, aX+2003)
	a = m.M
	h = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = h
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = h
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = h
	goto f
t:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		t = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto J
	}
	t = i + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn5294(m, l3, Z, b+80, I, b+72, l2, v, bg+74606, I)
	a = m.M
	if bh < I {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto g
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn5294(m, l3, Z, b+80, F, b+72, l2, v, bb+74606, F)
	a = m.M
	if bc < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto s
J:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	ai = i + 4
	if ai != 2 {
		i = ai
		j = j + 16
		goto I
	}
	goto g
a:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		h = e
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		h = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto l
h:
	bS = m.G11
	e = bS
	goto a
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[161])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto u
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[161])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	k = bx
S:
	if k == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G21
	if bz == bA {
		goto T
	}
	l = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = Fn5122(m, p, au, av)
	a = m.M
	if l == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if c == 0 {
		goto b
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162])))
	bC = m.G5
	if g == bC {
		goto i
	}
	bD = m.G11
	if c == g {
		e = bD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G33
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G12
	if base.F64_gt(o, base.F64_convert_i32_s(bF*(1-R&3))) != 0 {
		e = bG
		goto a
	}
	goto h
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
i:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(4))
	a = m.M
	if aU != 0 {
		e = aU
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
o:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	e = n
	goto a
j:
	bR = m.G11
	n = bR
	goto o
y:
	bQ = m.G12
	if 0 < aS {
		n = bQ
		goto o
	}
	goto j
p:
	if s == 0 {
		goto j
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bO - bP
	goto p
u:
	if d == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	k = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	l = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bK = m.G34
	if aE != bK {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	if r == 0 {
		goto j
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bM - bN
	if uint32(V) < 2 {
		s = X
		goto p
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto p
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G12
	if base.F64_gt(o, float64(0)) == 0 {
		goto h
	}
	e = bH
	goto a
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	bI = m.G12
	if 1 < uint32(aF) {
		e = bI
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto h
	}
	goto i
ag:
	if aF == 0 {
		goto h
	}
	bJ = m.G12
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto i
	}
	e = bJ
	goto a
ac:
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		goto j
	}
	bL = m.G12
	if uint32(T) < uint32(aH) {
		n = bL
		goto o
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var j, k, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, l int32
	var bz, bA, P, Q, aq, ar, as, at, n, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, bL, q, S, bM, aG, T, aH, aI, aJ, aK, r, bN, aL int32
	var U, V, W, bO, bP, X, aM, aN, aO, aP, aQ, bQ, bR, s, bS, aR int32
	var aS, bT, bU, h, aT, aU, aV, aW, e, aX, aY, aZ, i, y, a0, a1 int32
	var z, a2, a3, t, A, bV, bW, bX, B, a4, a5, C, a6, a7, a8, u int32
	var bY int64
	var o float64
	_, _, _ = bf, bp, bX
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto q
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto r
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 83260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 24961
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+94797, b+16)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn5134(m, a8+83237, 218, a8+2003)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 83260
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 24961
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+94797, b+48)
	a = m.M
	goto e
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 39824
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+55760, b)
	a = m.M
a:
	aZ = m.G1
	Fn5134(m, aZ+83237, 219, aZ+2003)
	a = m.M
	i = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = i
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = i
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto g
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = L
	k = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto J
	}
	t = j + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn5294(m, l3, Z, b+80, I, b+72, l2, v, bg+83260, I)
	a = m.M
	if bh < I {
		goto e
	}
	goto s
q:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn5294(m, l3, Z, b+80, F, b+72, l2, v, bb+83260, F)
	a = m.M
	if bc < F {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto r
J:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto I
	}
	goto h
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[161])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto t
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[161])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	l = bx
S:
	if l == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G21
	if bz == bA {
		goto T
	}
	n = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	c = Fn5122(m, p, au, av)
	a = m.M
	if n == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162])))
	bC = m.G5
	if g == bC {
		goto i
	}
	bD = m.G12
	if c == g {
		e = bD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G33
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G12
	if base.F64_le(o, base.F64_convert_i32_s(bF*(1-R&3))) == 0 {
		goto j
	}
	e = bG
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		i = e
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto l
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
i:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(1))
	a = m.M
	if aU != 0 {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
	e = h
	goto b
x:
	bU = m.G11
	h = bU
	goto d
y:
	bT = m.G12
	if aS < 1 {
		h = bT
		goto d
	}
	goto x
o:
	bS = m.G12
	if s == 0 {
		h = bS
		goto d
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bQ - bR
	goto o
t:
	if d == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	l = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	n = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bL = m.G34
	if aE != bL {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	bN = m.G12
	if r == 0 {
		h = bN
		goto d
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bO - bP
	if uint32(V) < 2 {
		s = X
		goto o
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto o
j:
	bK = m.G11
	e = bK
	goto b
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G12
	if base.F64_le(o, float64(0)) == 0 {
		goto j
	}
	e = bH
	goto b
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aF) {
		goto j
	}
	bI = m.G12
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		e = bI
		goto b
	}
	goto i
ag:
	bJ = m.G12
	if aF == 0 {
		e = bJ
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto i
	}
	goto j
ac:
	bM = m.G12
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		h = bM
		goto d
	}
	if uint32(T) < uint32(aH) {
		goto x
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var j, k, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, l int32
	var bz, bA, P, Q, aq, ar, as, at, n, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, q, S, aG, T, aH, bL, aI, aJ, aK, r, bM, aL, U int32
	var V, W, bN, bO, X, aM, aN, aO, aP, aQ, bP, bQ, s, bR, aR, aS int32
	var bS, bT, h, aT, aU, aV, aW, aX, bU, e, aY, aZ, i, y, a0, a1 int32
	var z, a2, a3, t, A, bV, bW, bX, B, a4, a5, C, a6, a7, a8, u int32
	var bY int64
	var o float64
	_, _, _ = bf, bp, bX
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto q
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto r
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 83328
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 24961
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+94797, b+16)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn5134(m, a8+83305, 220, a8+2003)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 83328
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 24961
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+94797, b+48)
	a = m.M
	goto e
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 39824
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+55760, b)
	a = m.M
b:
	aX = m.G1
	Fn5134(m, aX+83305, 221, aX+2003)
	a = m.M
	i = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = i
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = i
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto g
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = L
	k = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto J
	}
	t = j + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn5294(m, l3, Z, b+80, I, b+72, l2, v, bg+83328, I)
	a = m.M
	if bh < I {
		goto e
	}
	goto s
q:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn5294(m, l3, Z, b+80, F, b+72, l2, v, bb+83328, F)
	a = m.M
	if bc < F {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto r
J:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto I
	}
	goto h
a:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		i = e
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto l
i:
	bU = m.G11
	e = bU
	goto a
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[161])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto t
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[161])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	l = bx
S:
	if l == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G21
	if bz == bA {
		goto T
	}
	n = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	c = Fn5122(m, p, au, av)
	a = m.M
	if n == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if c == 0 {
		goto b
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162])))
	bC = m.G5
	if g == bC {
		goto j
	}
	bD = m.G12
	if c == g {
		e = bD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G33
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G12
	if base.F64_ge(o, base.F64_convert_i32_s(bF*(1-R&3))) != 0 {
		e = bG
		goto a
	}
	goto i
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
j:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(5))
	a = m.M
	if aU != 0 {
		e = aU
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
d:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
	e = h
	goto a
x:
	bT = m.G11
	h = bT
	goto d
y:
	bS = m.G12
	if -1 < aS {
		h = bS
		goto d
	}
	goto x
o:
	bR = m.G12
	if s == 0 {
		h = bR
		goto d
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bP - bQ
	goto o
t:
	if d == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if f == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	l = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	n = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bK = m.G34
	if aE != bK {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	bM = m.G12
	if r == 0 {
		h = bM
		goto d
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bN - bO
	if uint32(V) < 2 {
		s = X
		goto o
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto o
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G12
	if base.F64_ge(o, float64(0)) == 0 {
		goto i
	}
	e = bH
	goto a
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	bI = m.G12
	if 1 < uint32(aF) {
		e = bI
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto i
	}
	goto j
ag:
	if aF == 0 {
		goto i
	}
	bJ = m.G12
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto j
	}
	e = bJ
	goto a
ac:
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		goto x
	}
	bL = m.G12
	if uint32(T) < uint32(aH) {
		h = bL
		goto d
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, k, bi, E, F, ac, G, ad, H, ae, I, af, J, ag, K int32
	var ah, bj, bk, ai, bl, aj, bm, ak, f, bn, L, bo, N, bp, O, bq int32
	var P, br, l, al, Q, R, am, S, an, T, ao, U, ap, V, aq, bs int32
	var ar, bt, as, g, bu, at, au, bv, bw, bx, d, av, n, W, X, Y int32
	var Z, aa, aw, by, ax, ay, o, bz, bA, az, aA, aB, aC, c, aD, aE int32
	var aF, aG, aH, aI, bB, p, bC, bD, aJ, bE, q, aK, aL, h, aM, aN int32
	var aO, aP, aQ, aR, e, r, aS, aT, s, aU, aV, t, aW, aX, u, aY int32
	var aZ, v, a0, a1, w, a2, a3, i, x, bF, bG, bH, y, a4, a5, z int32
	var a6, a7, A, a8, a9, B, ba, bb, C, bc, bd, D, be, bf, bg, j int32
	var ab, bI, bJ, bK int64
	_, _, _, _ = bu, bx, bz, bH
	bh = m.G0
	b = bh - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	k = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	bI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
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
		goto x
	case 6:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66993
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bu = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto D
	}
	at = g + 7248
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 5 {
		goto F
	}
	au = 6
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, g+94797, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	bg = m.G1
	Fn5477(m, bg+66988, 90, bg+3391)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 66993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+94797, b+32)
	a = m.M
	goto f
a:
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[167])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[168])))
	if aw < 1 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if by != 76 {
		goto y
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[168]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+858884+ay<<2)+1520))
	base.MemoryFill(m, o, int32(0), int32(76))
	bz = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
N:
	bB = m.G2
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	q = Fn5639(m, bC, bB+2978, bD, c, aJ, aJ, bE)
	a = m.M
	if q == 0 {
		h = c
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		e = q
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = q
		goto z
	}
	e = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		j = e
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		j = e
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = e
	goto d
r:
	switch l2 + -5 {
	case 0:
		Q = 0
		goto A
	case 1:
		goto O
	default:
		goto C
	}
s:
	bj = m.G1
	bk = Fn5627(m, l3, l1+l2<<2, b+64, b+96, l2, E, bj+66993)
	a = m.M
	if bk < 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai != 0 {
		f = ai
		goto P
	}
	bl = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aj {
		goto Q
	}
	bm = m.G11
	*(*int32)(unsafe.Add(a, uint32(bm))) = aj + 1
Q:
	ak = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	f = ak
P:
	if 4 < uint32(l2) {
		d = f
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto R
	}
	i = l2
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto w
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	goto x
R:
	L = l2 + 1
	if L == 5 {
		d = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bo == 0 {
		i = L
		goto b
	}
	N = l2 + 2
	if N == 5 {
		d = f
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bp == 0 {
		i = N
		goto b
	}
	O = l2 + 3
	if O == 5 {
		d = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bq == 0 {
		i = O
		goto b
	}
	P = l2 + 4
	if P == 5 {
		d = f
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if br == 0 {
		i = P
		goto b
	}
	d = f
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if Q != 0 {
		d = Q
		goto a
	}
	bs = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ar {
		goto ad
	}
	bt = m.G11
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar + 1
ad:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	d = as
	goto a
O:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Q = l
	goto A
D:
	at = g + 7675
	goto E
F:
	au = 5
	goto G
z:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	e = aR
	goto e
l:
	aM = m.G1
	Fn5477(m, aM+66988, 90, aM+3391)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		e = 0
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = 0
	if aO != 0 {
		e = aP
		goto e
	}
	aQ = h
	aR = aP
	goto z
y:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+152))
	az = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if az != 0 {
		c = az
		goto H
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		h = aA
		goto l
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	h = aC
	goto l
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, ba, b, k, bb, bc, N, bd, be, bf, bg, bh, y, bi, bj, i int32
	var bk, bl, z, A, O, P, Q, R, S, o, B, T, bm, d, U, V int32
	var bn, bo, bp, bq, W, X, Y, Z, br, bs, aa, p, bt, bu, bv, bw int32
	var ab, ac, ad, bx, C, by, q, ae, af, bz, bA, bB, ag, g, bC, bD int32
	var D, E, ah, ai, aj, ak, al, r, n, am, e, an, ao, ap, aq, bE int32
	var bF, bG, bH, ar, as, at, au, av, bI, F, bJ, s, aw, ax, bK, bL int32
	var bM, ay, h, bN, bO, G, H, az, aA, aB, aC, aD, j, f, aE, bP int32
	var bQ, bR, l, aF, t, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, I int32
	var aQ, aR, aS, aT, bS, u, aU, aV, aW, aX, J, aY, aZ, a0, a1, a2 int32
	var a3, bT, bU, bV, bW, bX, bY, bZ, a4, v, a5, a6, w, x, a7, a8 int32
	var c, b0, a9, b1, K int32
	var b2, b3 int64
	_ = bX
	L = 0
	ba = m.G0
	b = ba - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bb {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		K = L
	}
i:
	m.G0 = b + 48
	return K
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = b1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5488(m, l0)
	a = m.M
	goto j
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b0 == 0 {
		goto b
	}
	a9 = m.G1
	Fn5644(m)
	a = m.M
	Fn5477(m, a9+85255, c, a9+3391)
	a = m.M
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		c = x
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = x
	goto a
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a2 == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 != 0 {
		goto K
	}
J:
	bT = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	bU = m.G1
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+58379, b)
	a = m.M
	c = 158
	goto a
L:
	if f == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	J = 159
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		c = J
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = J
	goto a
M:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
c:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aT + 1
	goto b
m:
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[175])))
	F = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[176])))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bI, F, bJ)
	a = m.M
	if s == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		h = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	h = s
n:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = m.G21
	if bN == bO {
		goto O
	}
	aD = b + 16 | 4
	j = h
	f = 0
	aE = -2147483645
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	b3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(b3, int64(32))
	bR = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[177])))
	if l == 0 {
		goto L
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
Q:
	t = m.Env.PyObject_Vectorcall(m, j, aD, aE, l)
	a = m.M
	if f == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aM = 159
	if t == 0 {
		c = aM
		goto a
	}
	aN = Fn5642(m, l0, t, b+44)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if aN == 1 {
		goto M
	}
	if aN != 0 {
		c = aM
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
r:
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = m.G12
	if p == bt {
		goto s
	}
	bu = m.G11
	if p == bu {
		goto s
	}
	bv = m.G5
	if p != bv {
		goto R
	}
s:
	bw = m.G12
	ac = base.B2i32(p == bw)
S:
	if ac == 0 {
		goto l
	}
	ad = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[175])))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
	by = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bx, C, by)
	a = m.M
	if q == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		g = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	g = q
t:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bD = m.G21
	if bC == bD {
		goto U
	}
	al = b + 20
	r = g
	n = 0
	am = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	b2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(b2, int64(32))
	e = Fn5470(m, r, al, am)
	a = m.M
	if n == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if e != 0 {
		goto W
	}
	c = 157
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto w
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if X != 0 {
		goto r
	}
	br = m.G51
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	aa = 0
	Fn5512(m, bs, aa, aa)
	a = m.M
	c = y
	goto a
I:
	if l2 != 0 {
		goto c
	}
	c = 159
	goto a
H:
	if l2 != 0 {
		goto m
	}
	c = 158
	goto a
G:
	bc = m.G5
	if l2 == bc {
		goto X
	}
	N = 155
	if l2 == 0 {
		c = N
		goto a
	}
	bd = m.G1
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+32934)
	a = m.M
	c = N
	goto a
X:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[173])))
	if bh == 0 {
		goto r
	}
	y = 156
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[179])))
	i = Fn5469(m, bj)
	a = m.M
	if i == 0 {
		c = y
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = m.G21
	if bk == bl {
		goto Y
	}
	S = b + 20
	o = i
	B = 0
	T = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	bm = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	d = Fn5470(m, o, S, T)
	a = m.M
	Fn5445(m, B)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto x
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if d == 0 {
		c = y
		goto a
	}
	bn = m.G12
	if d == bn {
		goto y
	}
	bo = m.G11
	if d == bo {
		goto y
	}
	bp = m.G5
	if d != bp {
		goto aa
	}
y:
	bq = m.G12
	X = base.B2i32(d == bq)
	goto v
Y:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
ab:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto z
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	S = b + 16
	o = z
	B = A
	T = 2
	goto Z
aa:
	W = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= W {
		X = W
		goto v
	}
	w = d
	x = 156
	goto k
R:
	ab = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto S
	}
	c = 157
	goto a
T:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto A
	}
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, af, bA)
	a = m.M
	if bB != 0 {
		goto ad
	}
	c = 157
	goto a
A:
	ag = Fn5484(m, C)
	a = m.M
	if ag != 0 {
		g = ag
		goto t
	}
	c = 157
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	al = b + 16
	r = D
	n = E
	am = 3
	goto V
W:
	bE = m.G12
	if e == bE {
		goto C
	}
	bF = m.G11
	if e == bF {
		goto C
	}
	bG = m.G5
	if e != bG {
		goto ag
	}
C:
	bH = m.G12
	as = base.B2i32(e == bH)
ah:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto D
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if as != 0 {
		goto l
	}
	goto m
ag:
	ar = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ar {
		as = ar
		goto ah
	}
	w = e
	x = 157
	goto k
N:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto E
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ax, bL)
	a = m.M
	if bM != 0 {
		goto ai
	}
	c = 159
	goto a
E:
	ay = Fn5484(m, F)
	a = m.M
	if ay != 0 {
		h = ay
		goto n
	}
	c = 159
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto F
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aD = b + 16
	j = G
	f = H
	aE = 4
	goto P
K:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[174])))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, a0, bZ)
	a = m.M
	if a4 == 0 {
		c = 158
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = a4
	goto i
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a4, b, Y, w, Z, G, aa, H, ab, I, ac, a5, a6, J, ad int32
	var K, ae, L, af, x, a7, a8, a9, ba, bb, ag, ah, N, O, bc, P int32
	var Q, j, k, bd, be, bf, bg, ai, aj, y, l, d, R, ak, bh, al int32
	var am, n, bi, bj, an, ao, ap, aq, ar, c, as, bk, at, bl, bm, bn int32
	var bo, q, S, au, av, bp, aw, bq, br, bs, bt, bu, ax, bv, ay, bw int32
	var r, bx, az, aA, aB, aC, o, aD, by, bz, aE, aF, aG, T, bA, bB int32
	var bC, bD, aH, U, aI, p, aJ, bE, bF, aK, aL, aM, s, bG, bH, bI int32
	var bJ, e, bK, V, aN, t, g, h, aO, i, f, aP, aQ, z, aR, aS int32
	var A, aT, aU, B, aV, aW, u, C, bL, bM, bN, D, aX, aY, E, aZ int32
	var a0, F, a1, a2, a3, v int32
	var bO, bP, W int64
	_, _, _ = a9, bi, bN
	X = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == X {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 32550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+94797, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	a3 = m.G1
	Fn5477(m, a3+32532, 433, a3+3391)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 32550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24961
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+94797, b+32)
	a = m.M
	goto c
C:
	u = k + 2
	goto b
D:
	u = k + 3
	goto b
E:
	u = l2 + O
	goto b
f:
	aj = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[182])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[183])))
	if ak < 1 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bh != 24 {
		goto q
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[183]))) = am
	n = *(*int32)(unsafe.Add(a, uint32(al+858884+am<<2)+1772))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(n))) = W
	bi = m.Env.PyObject_Init(m, n, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
G:
	bk = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[184])))
	if d == at {
		goto r
	}
	bl = m.G5
	if d == bl {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G20
	if bm != bn {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bo != 1 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = q & 32
	au = int32(uint32(q)>>2) & 7
	if au == 1 {
		goto I
	}
	if au != 2 {
		goto J
	}
	if S == 0 {
		goto K
	}
	if q&64 != 0 {
		goto L
	}
	av = 28
M:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+av))))
	r = bp
h:
	if r != 42 {
		goto g
	}
r:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		T = aA
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	T = aC
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	bA = m.G12
	if l == bA {
		goto t
	}
	bB = m.G11
	if l == bB {
		goto t
	}
	bC = m.G5
	if l != bC {
		goto N
	}
t:
	bD = m.G12
	U = base.B2i32(l == bD)
O:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(U != aI)
	if U == aI {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aK = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if aK != 0 {
		goto Q
	}
	g = c
	h = 441
a:
	aO = m.G1
	Fn5477(m, aO+32532, h, aO+3391)
	a = m.M
	i = g
	f = 0
i:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		v = f
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		v = f
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = f
	goto e
x:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		Q = l2
		goto R
	}
	N = b + 80 + l2<<2
	O = 0
S:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if bc == 0 {
		goto E
	}
	P = O + 1
	if ah^P != 3 {
		N = N + 4
		O = P
		goto S
	}
	Q = l2 + P
R:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
T:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if bd == 0 {
		u = k
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if be != 0 {
		goto U
	}
	u = k + 1
	goto b
z:
	ba = m.G1
	bb = Fn5627(m, l3, Z, b+64, b+80, l2, w, ba+32550)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
n:
	if l2 != 3 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a5 = m.G1
	a6 = Fn5627(m, l3, Z, b+64, b+80, l2, w, a5+32550)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto o
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto p
U:
	bf = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bg == 0 {
		goto D
	}
	ai = k + 4
	if ai != 3 {
		j = j + 16
		k = ai
		goto T
	}
	goto f
q:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+152))
	an = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if an != 0 {
		c = an
		goto F
	}
	ao = 433
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		g = ap
		h = ao
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	g = ar
	h = ao
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aE = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if aE != 0 {
		T = aE
		goto s
	}
	g = c
	h = 438
	goto a
H:
	bx = m.Env.PyObject_RichCompare(m, d, at, int32(2))
	a = m.M
	az = Fn5651(m, bx)
	a = m.M
	if 0 <= az {
		goto ac
	}
	g = c
	h = 438
	goto a
J:
	if S == 0 {
		goto ad
	}
	if q&64 != 0 {
		goto ae
	}
	ax = 28
af:
	ay = d + ax
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = bw
	goto h
K:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	r = bu
	goto h
I:
	if S == 0 {
		goto ah
	}
	if q&64 != 0 {
		goto ai
	}
	aw = 28
aj:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+aw))))
	r = bq
	goto h
L:
	av = 20
	goto M
ah:
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	r = bs
	goto h
ai:
	aw = 20
	goto aj
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = bv
	goto ag
ae:
	ax = 20
	goto af
ac:
	if az == 0 {
		goto g
	}
	goto r
N:
	aH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aH {
		U = aH
		goto O
	}
	g = c
	h = 439
	goto a
u:
	s = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	e = Fn5468(m, s+722028, 0, bG, c, bH, bI, bJ)
	a = m.M
	if e != 0 {
		goto ak
	}
	g = c
	h = 443
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	goto u
ak:
	bK = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = V
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
al:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= t {
		i = c
		f = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		i = c
		f = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		i = c
		f = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	f = e
	goto i
}
func Fn5962(m *base.Module) int32 {
	a := m.M
	var ag, b, D, c, v, ah, ai, aj, ak, al, E, w, am, an, ao, ap int32
	var aq, F, o, ar, as, at, au, av, aw, G, x, ax, ay, az, aA, aB int32
	var H, k, aC, aD, aE, aF, aG, aH, aI, I, p, aJ, A, aK, aL, aM int32
	var aN, J, f, aO, aP, aQ, aR, aS, aT, aU, aV, aW, K, g, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, L, h, a5, a6, a7, a8, a9, ba, bb, bc int32
	var N, i, bd, be, bf, bg, bh, bi, bj, bk, O, j, bl, bm, bn, bo int32
	var bp, bq, br, bs, P, d, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var Q, y, bD, bE, bF, bG, bH, R, l, bI, bJ, bK, bL, bM, bN, bO int32
	var S, q, bP, bQ, bR, bS, bT, bU, T, r, bV, bW, bX, bY, bZ, b0 int32
	var U, s, b1, b2, b3, b4, b5, b6, V, t, b7, b8, b9, ca, cb, cc int32
	var W, n, cd, ce, cf, cg, ch, ci, cj, X, u, ck, cl, Y, cm, cn int32
	var co, Z, e, cp, cq, cr, cs, ct, cu, cv, cw, cx, aa, ab, ac, B int32
	var ad, C, ae, af, z int32
	var cy int64
	ag = m.G0
	b = ag - 128
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = D
		goto b
	}
	v = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	E = Fn5981(m, b+92, b+96, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195]))) = E
	if E == 0 {
		goto a
	}
	w = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[192])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193])))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[194])))
	F = Fn5981(m, b+88, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	G = Fn5981(m, b+84, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203]))) = G
	if G == 0 {
		goto a
	}
	x = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	H = Fn5981(m, b+80, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[206]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	I = Fn5981(m, b+76, b+96, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213]))) = I
	if I == 0 {
		goto a
	}
	p = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	J = Fn5981(m, b+72, b+96, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	K = Fn5981(m, b+68, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	L = Fn5981(m, b+64, b+96, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	N = Fn5981(m, b+60, b+96, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	O = Fn5981(m, b+56, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	P = Fn5981(m, b+52, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	Q = Fn5981(m, b+48, b+96, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251]))) = Q
	if Q == 0 {
		goto a
	}
	y = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	R = Fn5981(m, b+44, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[254]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	S = Fn5981(m, b+40, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259]))) = S
	if S == 0 {
		goto a
	}
	q = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[263])))
	T = Fn5981(m, b+36, b+96, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[264]))) = T
	if T == 0 {
		goto a
	}
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[267])))
	U = Fn5981(m, b+32, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[268]))) = U
	if U == 0 {
		goto a
	}
	s = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[270])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	V = Fn5981(m, b+28, b+96, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272]))) = V
	if V == 0 {
		goto a
	}
	t = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[275])))
	W = Fn5981(m, b+24, b+96, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[276]))) = W
	if W == 0 {
		goto a
	}
	n = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[278])))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[279])))
	X = Fn5981(m, b+20, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280]))) = X
	if X == 0 {
		goto a
	}
	u = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[282])))
	Z = Fn5981(m, b+16, b+96, cn, Y, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[283]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	aa = Fn5981(m, b+12, b+96, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		z = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	B = 0
	if ac == B {
		af = B
		goto c
	}
	z = B
b:
	m.G0 = b + 128
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		z = D
		goto b
	}
	C = -1
	ae = ad + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		z = C
		goto b
	}
	af = C
	goto c
}
func Fn6543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a4, b, a5, A, B, L, C, a6, a7, i, s, a8, a9, ba, t int32
	var N, c, j, bb, bc, bd, u, be, bf, bg, O, P, Q, R, S, v int32
	var D, bh, bi, bj, T, U, bk, bl, e, V, W, X, Y, Z, bm, bn int32
	var w, aa, E, ab, ac, ad, ae, af, bo, ag, bp, ah, bq, br, f, bs int32
	var bt, bu, bv, ai, aj, ak, al, am, bw, x, bx, an, by, bz, F, bA int32
	var ao, bB, bC, G, n, bD, ap, bE, aq, bF, bG, d, ar, as, bH, at int32
	var bI, au, bJ, bK, g, bL, k, av, bM, bN, l, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, bO, aF, bP, aG, bQ, bR, aH, aI, aJ, aK, aL, aM int32
	var aN, H, aO, aP, aQ, aR, aS, aT, I, y, aU, aV, aW, aX, J, o int32
	var p, aY, aZ, a0, q, a1, h, z, a2, a3, r int32
	var bS int64
	_, _ = ba, bg
	K = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	a5 = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == K {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 12117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+94797, b)
	a = m.M
a:
	a0 = m.G1
	Fn6298(m, a0+12054, 1533, a0+1266)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = h
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		r = h
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto d
b:
	a1 = m.G1
	Fn6298(m, a1+12054, q, a1+1266)
	a = m.M
	h = 0
	goto c
C:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[291])))
	D = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[292])))
	if D != bh {
		goto E
	}
	T = 24
F:
	U = *(*int32)(unsafe.Add(a, uint32(v+T)))
	if U == 0 {
		goto l
	}
	bk = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, R, -2147483646, 0)
	a = m.M
	e = bk
G:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	X = 1536
	if e == 0 {
		q = X
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	w = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto f
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if w == 0 {
		q = X
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	bo = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[294])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ah == 0 {
		goto J
	}
	bq = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	f = bq
K:
	if f != 0 {
		goto L
	}
	q = 1538
	goto b
M:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto C
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+45664)
	a = m.M
	q = 1536
	goto b
j:
	if l2 != 1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto g
k:
	C = 0
	a6 = m.G1
	a7 = Fn6398(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, a6+12117, C)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 < C {
		goto M
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 12117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+94797, b+32)
	a = m.M
	goto a
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
l:
	bl = m.Env.PyObject_VectorcallDict(m, v, R, int32(-2147483646), int32(0))
	a = m.M
	e = bl
	goto G
E:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if bi&8 == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+28))
	T = bj
	goto F
J:
	br = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	f = br
	goto K
L:
	bs = m.G12
	if f == bs {
		goto o
	}
	bt = m.G11
	if f == bt {
		goto o
	}
	bu = m.G5
	if f != bu {
		goto P
	}
o:
	bv = m.G12
	ak = base.B2i32(f == bv)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto R
	}
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[294])))
	if x == 0 {
		goto S
	}
	by = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	F = by
T:
	if F != 0 {
		n = F
		goto q
	}
	q = 1539
	goto b
e:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		h = p
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		h = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto c
r:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	aX = m.G1
	Fn6298(m, aX+12054, aU, aX+1266)
	a = m.M
	J = 0
	if I == J {
		h = J
		goto c
	}
	o = I
	p = J
	goto e
P:
	ai = 0
	aj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ai <= aj {
		ak = aj
		goto Q
	}
	I = ai
	y = f
	aU = 1538
	goto r
q:
	bD = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[295])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto U
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bF
V:
	if d != 0 {
		goto W
	}
	ar = m.G1
	Fn6298(m, ar+12054, 1543, ar+1266)
	a = m.M
t:
	o = n
	p = 0
	goto e
R:
	bA = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[296])))
	if x == 0 {
		goto X
	}
	bB = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	G = bB
Y:
	if G != 0 {
		n = G
		goto q
	}
	q = 1541
	goto b
S:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	F = bz
	goto T
X:
	bC = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	G = bC
	goto Y
U:
	bG = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bG
	goto V
W:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
Z:
	bH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[297])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if au == 0 {
		goto aa
	}
	bJ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	g = bJ
ab:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bL = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[298])))
	if k == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
ac:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[299])))
	l = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), k)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if l != 0 {
		goto ad
	}
	aE = m.G1
	Fn6298(m, aE+12054, 1543, aE+1266)
	a = m.M
	goto t
aa:
	bK = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	g = bK
	goto ab
u:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto h
	}
	H = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aP = H
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
ae:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aT = m.G1
	Fn6298(m, aT+12054, 1543, aT+1266)
	a = m.M
	goto t
ad:
	bO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[297])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if aG == 0 {
		goto af
	}
	bQ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, l)
	a = m.M
	aH = bQ
ag:
	if 0 <= aH {
		goto ah
	}
	I = n
	y = l
	aU = 1543
	goto r
af:
	bR = m.Env.PyObject_SetAttr(m, c, aF, l)
	a = m.M
	aH = bR
	goto ag
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		o = n
		p = aK
		goto e
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	o = n
	p = aM
	goto e
}
func Fn7253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aR, b, aS, A, B, L, C, aT, aU, h, t, aV, aW, aX, u int32
	var N, d, O, aY, D, aZ, o, P, v, a0, a1, a2, Q, R, S, a3 int32
	var a4, a5, T, U, e, a6, V, a7, W, a8, a9, c, w, X, ba, bb int32
	var bc, bd, Y, Z, aa, be, E, ab, bf, bg, i, bh, bi, F, G, ac int32
	var ad, ae, af, p, ag, n, ah, ai, f, aj, ak, al, am, an, ao, ap int32
	var x, aq, bj, ar, as, j, bk, bl, at, au, av, aw, ax, ay, az, aA int32
	var aB, k, aC, bm, q, bn, bo, bp, bq, br, y, aD, aE, aF, aG, r int32
	var aH, aI, aJ, aK, aL, aM, aN, H, I, g, aO, l, z, aP, aQ, s int32
	var bs, J int64
	_, _, _ = aX, a2, bk
	K = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aS = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == K {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 6710
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 95378
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+94797, b)
	a = m.M
b:
	U = m.G1
	Fn7008(m, U+6679, 365, U+4278)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = l
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		s = l
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto c
a:
	aO = m.G1
	Fn7008(m, aO+6679, g, aO+4278)
	a = m.M
	l = 0
	goto d
e:
	a6 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[303])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if W == 0 {
		goto x
	}
	a8 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	c = a8
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < w {
		goto m
	}
	X = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ba = m.G12
	if d == ba {
		goto n
	}
	bb = m.G11
	if d == bb {
		goto n
	}
	bc = m.G5
	if d != bc {
		goto A
	}
n:
	bd = m.G12
	Z = base.B2i32(d == bd)
B:
	if Z == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		i = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	i = d
f:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G21
	if bh == bi {
		goto D
	}
	p = c
	ag = b + 60
	n = 0
	ah = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	ai = 0
	f = Fn7000(m, p, ag, ah, ai)
	a = m.M
	if n == ai {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if f != 0 {
		goto F
	}
	g = 369
	goto a
G:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto q
	}
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, S, a4)
	a = m.M
	if a5 != 0 {
		goto H
	}
	g = 369
	goto a
I:
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[301])))
	D = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[302])))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, D, aZ)
	a = m.M
	if o == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	e = o
	goto e
k:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto h
l:
	C = 0
	aT = m.G1
	aU = Fn7196(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aT+6710, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < C {
		goto I
	}
	if l2 != 0 {
		d = h
		goto h
	}
	if h != 0 {
		d = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 6710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+94797, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto l
q:
	T = Fn7015(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	g = 369
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	a9 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	c = a9
	goto y
i:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	g = I
	goto a
j:
	aH = 368
	aI = m.G1
	Fn7008(m, aI+29064, aH, aI+4278)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		g = aH
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = 368
	if aM != 0 {
		g = aN
		goto a
	}
	H = f
	I = aN
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
L:
	bm = m.G2
	q = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[307])))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[308])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[309])))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[310])))
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[311])))
	y = Fn7207(m, bn, bm+3798, bo, k, bp, bq, br)
	a = m.M
	if y == 0 {
		r = k
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		l = y
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		l = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = y
	goto d
M:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto N
	}
	g = 369
	goto a
z:
	if w <= 1073741823 {
		goto O
	}
	g = 369
	goto a
A:
	Y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Y < 0 {
		goto M
	}
	Z = Y
	goto B
C:
	be = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[304])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		i = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[304])))
	i = bg
	goto f
D:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = F
	ag = b + 56
	n = G
	ah = 2
	goto E
F:
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[305])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[306])))
	if aq < 1 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bj == 28 {
		ar = m.G1
		as = aq + -1
		*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[306]))) = as
		j = *(*int32)(unsafe.Add(a, uint32(ar+889188+as<<2)+3688))
		*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
		J = 0
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = J
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(j))) = J
		bk = m.Env.PyObject_Init(m, j, x)
		a = m.M
		m.Env.PyObject_GC_Track(m, j)
		a = m.M
		k = j
		goto s
	}
R:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if at != 0 {
		k = at
		goto s
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		r = au
		goto j
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	r = aw
	goto j
O:
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 369
	if ax == 0 {
		H = e
		I = ay
		goto i
	}
	g = ay
	goto a
N:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = 369
	if aA != 0 {
		g = aB
		goto a
	}
	H = c
	I = aB
	goto i
}
func Fn7610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bk, b, ab, ac, L, N, ad, O, ae, bl, bm, af, y, ag, z int32
	var bn, P, bo, Q, ah, R, ai, A, aj, B, bp, bq, br, l, ak, C int32
	var S, T, al, bs, am, an, n, bt, bu, ao, ap, aq, ar, as, c, at int32
	var au, av, aw, bv, U, bw, q, ax, ay, bx, by, bz, az, g, bA, aA int32
	var bB, aB, bC, bD, h, D, aC, bE, bF, V, W, aD, aE, aF, aG, o int32
	var r, aH, aI, bG, f, aJ, aK, aL, aM, s, t, bH, bI, bJ, bK, u int32
	var bL, bM, X, Y, aN, aO, aP, aQ, p, aR, v, aS, i, aT, aU, aV int32
	var aW, aX, aY, w, aZ, a0, Z, a1, d, e, a2, j, k, a3, a4, E int32
	var a5, a6, F, a7, a8, G, a9, ba, bb, H, bN, bO, bP, I, bc, bd int32
	var J, be, bf, K, bg, bh, bi, x int32
	var bQ, bR, bj int64
	_, _, _ = br, bt, bP
	aa = 0
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aa {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 21375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+94797, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bi = m.G1
	Fn7540(m, bi+21333, 72, bi+1033)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 21375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24961
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+94797, b+32)
	a = m.M
	goto f
d:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[314])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[315])))
	if al < 1 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bs != 20 {
		goto q
	}
	am = m.G1
	an = al + -1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[315]))) = an
	n = *(*int32)(unsafe.Add(a, uint32(am+894596+an<<2)+448))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(n))) = bj
	bt = m.Env.PyObject_Init(m, n, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
F:
	aw = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[316])))
	U = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[317])))
	bw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bv, U, bw)
	a = m.M
	if q == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		g = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	g = q
r:
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[318])))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto H
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	h = bC
I:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	aC = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = m.G21
	if bE == bF {
		goto K
	}
	o = 0
	r = h
	aH = b + 68
	aI = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	f = Fn7537(m, r, aH, aI)
	a = m.M
	if o == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	s = 91
	if f == 0 {
		d = c
		e = s
		goto a
	}
	t = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[319])))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[320])))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[321])))
	u = Fn7535(m, t+749984, bH, c, bI, bJ, bK)
	a = m.M
	if u == 0 {
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = m.G21
	if bL == bM {
		goto N
	}
	p = 0
	aR = b + 68
	v = f
	aS = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	i = Fn7537(m, v, aR, aS)
	a = m.M
	if p == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if i == 0 {
		d = c
		e = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= w {
		j = i
		k = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		j = i
		k = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		j = i
		k = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = c
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = j
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		x = j
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		x = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = j
	goto c
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	A = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	l = A
	goto d
n:
	bl = m.G1
	bm = Fn7595(m, l3, l1+l2<<2, b+64, b+80, l2, L, bl+21375)
	a = m.M
	if bm < 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		z = af
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	z = y
S:
	if 1 < uint32(l2) {
		l = z
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bn == 0 {
		bb = l2
		goto p
	}
	P = l2 + 1
	if P == 2 {
		l = z
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+80+P<<2)))
	if bo == 0 {
		bb = P
		goto p
	}
	l = z
	goto d
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	goto n
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto o
a:
	a2 = m.G1
	Fn7540(m, a2+21333, e, a2+1033)
	a = m.M
	j = 0
	k = d
	goto e
q:
	bu = *(*int32)(unsafe.Add(a, uint32(C)+152))
	ao = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if ao != 0 {
		c = ao
		goto C
	}
	ap = 72
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		d = aq
		e = ap
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	d = as
	e = ap
	goto a
G:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto x
	}
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ay, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	d = c
	e = 91
	goto a
x:
	az = Fn7549(m, U)
	a = m.M
	if az != 0 {
		g = az
		goto r
	}
	d = c
	e = 91
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
H:
	bD = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	h = bD
	goto I
J:
	Z = 91
	if 1073741823 < D {
		d = c
		e = Z
		goto a
	}
	a1 = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		d = c
		e = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = Z
	goto a
K:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
X:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	o = W
	r = V
	aH = b + 64
	aI = 2
	goto L
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		d = c
		e = s
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		d = c
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = s
	goto a
N:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	p = Y
	aR = b + 64
	v = X
	aS = 2
	goto O
}
func Fn7980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, P, aV, u, Q, z, R, A, S, aW, aX, B, T, C, U int32
	var v, aY, aZ, a0, a1, a2, V, D, E, W, a3, X, Y, F, i, j int32
	var a4, a5, a6, a7, Z, g, aa, f, ab, a8, a9, d, ac, ad, ae, af int32
	var ba, bb, c, ag, ah, o, bc, ai, bd, be, bf, G, bg, bh, bi, aj int32
	var bj, bk, bl, ak, bm, p, H, bn, al, I, am, an, ao, ap, q, aq int32
	var J, K, L, bo, bp, N, ar, bq, O, br, bs, bt, as, bu, bv, bw int32
	var bx, by, at, bz, bA, bB, au, bC, av, bD, bE, bF, bG, bH, aw, bI int32
	var bJ, bK, bL, bM, bN, ax, ay, bO, r, az, aA, bP, bQ, k, aB, e int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, s, w int32
	var bR, bS, bT, x, aP, aQ, y, aR, aS, aT, t int32
	var bU int64
	var bV, bW, l, n float64
	_, _ = a0, bT
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bU = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+94797, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aT = m.G1
	Fn7941(m, aT+68960, 67, aT+1111)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, w+94797, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
E:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G33
	if o != bc {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G33
	if ai != bd {
		goto G
	}
	bV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	be = m.G12
	if base.F64_lt(bW, bV) == 0 {
		goto b
	}
	e = be
a:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = e
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		t = h
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	V = (2 - l2) & 3
	if V == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	W = V
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 == 0 {
		s = D
		goto d
	}
	X = D + 1
	Y = W + -1
	if Y != 0 {
		D = X
		E = E + 4
		W = Y
		goto I
	}
	F = X
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = F
	j = b + 72 + F<<2
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == 0 {
		s = i
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	a1 = m.G1
	a2 = Fn7981(m, l3, Q, b+56, b+72, l2, u, a1+69088)
	a = m.M
	if a2 < 0 {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aW = m.G1
	aX = Fn7981(m, l3, Q, b+56, b+72, l2, u, aW+69088)
	a = m.M
	if aX < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a6 == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a7 == 0 {
		goto C
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto J
	}
	goto i
e:
	aK = m.G1
	Fn7941(m, aK+68960, 68, aK+1111)
	a = m.M
	h = 0
	goto m
l:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	e = k
	goto a
j:
	bQ = m.G11
	k = bQ
	goto n
x:
	bP = m.G12
	if aA < 0 {
		k = bP
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	az = r
Q:
	aA = az
	goto x
b:
	bO = m.G11
	e = bO
	goto a
c:
	ax = 0
	ay = m.Env.PyObject_RichCompare(m, d, c, ax)
	a = m.M
	if ay == ax {
		goto l
	}
	e = ay
	goto a
F:
	bl = m.G34
	if o != bl {
		goto R
	}
	if d == c {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G34
	if ak != bm {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != H {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	aq = q<<2 + 8
	J = q
	K = d + aq
	L = c + aq
W:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bo - bp
	if uint32(J) < 2 {
		r = N
		goto o
	}
	ar = -4
	if N == 0 {
		J = J + -1
		K = K + ar
		L = L + ar
		goto W
	}
	r = N
	goto o
G:
	bf = m.G34
	if ai != bf {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(G) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = m.G12
	if base.F64_lt(l, base.F64_convert_i32_s(bg*(1-G&3))) == 0 {
		goto b
	}
	e = bh
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bi = m.G12
	if base.F64_lt(l, float64(0)) == 0 {
		goto b
	}
	e = bi
	goto a
Y:
	aj = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(aj) {
		goto b
	}
	bj = m.G12
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bj
	goto a
Z:
	bk = m.G12
	if aj == 0 {
		e = bk
		goto a
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
V:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bM - bN
	goto o
R:
	bw = m.G20
	if o != bw {
		goto aa
	}
	if d == c {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G20
	if bx != by {
		goto c
	}
	at = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if at != -1 {
		goto ab
	}
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz != 0 {
		goto l
	}
ab:
	bA = m.G11
	bB = m.G12
	if at < 0 {
		goto ac
	}
	au = bA
ad:
	e = au
	goto a
S:
	bq = m.G33
	if ak != bq {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto ae
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = m.G12
	if base.F64_gt(n, base.F64_convert_i32_s(br*(1-O&3))) != 0 {
		e = bs
		goto a
	}
	goto b
T:
	bn = m.G12
	al = 3
	I = p & al
	am = H & al
	if uint32(am) < uint32(I) {
		k = bn
		goto n
	}
	if uint32(I) < uint32(am) {
		goto j
	}
	an = 3
	ao = int32(uint32(p) >> (uint(an) % 32))
	ap = (ao - int32(uint32(H)>>(uint(an)%32))) * (1 - I)
	if ap != 0 {
		aA = ap
		goto x
	}
	q = ao
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bt = m.G12
	if base.F64_gt(n, float64(0)) == 0 {
		goto b
	}
	e = bt
	goto a
af:
	as = O & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	bu = m.G12
	if 1 < uint32(as) {
		e = bu
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if as == 0 {
		goto b
	}
	bv = m.G12
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bv
	goto a
aa:
	bC = m.G35
	if o != bC {
		goto ah
	}
	if d == c {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G35
	if av != bD {
		goto ai
	}
	bE = Fn7982(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	au = bB
	goto ad
ah:
	bH = m.G36
	if o != bH {
		goto c
	}
	if d == c {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G36
	if aw != bI {
		goto aj
	}
	bJ = Fn7984(m, d, c)
	a = m.M
	e = bJ
	goto a
ai:
	bF = m.G36
	if av != bF {
		goto c
	}
	bG = Fn7983(m, d, c)
	a = m.M
	e = bG
	goto a
aj:
	bK = m.G35
	if aw != bK {
		goto c
	}
	bL = Fn7985(m, d, c)
	a = m.M
	e = bL
	goto a
P:
	az = 0 - r
	goto Q
}
func Fn8000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, s, P, y, Q, z, R, aU, aV, A, S, B, T int32
	var t, aW, aX, aY, aZ, a0, U, C, D, V, a1, W, X, E, j, k int32
	var a2, a3, a4, a5, Y, g, Z, f, aa, a6, a7, d, ab, ac, ad, ae int32
	var a8, a9, c, af, ag, l, ba, ah, bb, bc, bd, F, be, bf, bg, ai int32
	var aj, ak, bh, al, bi, u, G, bj, am, an, bk, ao, ap, n, aq, H int32
	var I, J, bl, bm, K, ar, bn, L, bo, bp, bq, as, at, au, br, bs int32
	var bt, bu, bv, bw, av, bx, aw, by, bz, bA, bB, bC, ax, bD, bE, bF int32
	var bG, bH, bI, ay, bJ, N, bK, bL, h, az, e, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, i, aJ, aK, aL, aM, o, v, bM, bN, bO, w, aN int32
	var aO, x, aP, aQ, aR, p int32
	var bP int64
	var bQ, bR, q, r float64
	_, _ = aY, bO
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 83103
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+94797, b)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	aR = m.G1
	Fn7941(m, aR+83067, 76, aR+1111)
	a = m.M
	p = 0
h:
	m.G0 = b + 80
	return p
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 83103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+94797, b+32)
	a = m.M
	goto f
A:
	o = j + 2
	goto d
B:
	o = j + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
D:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G33
	if l != ba {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G33
	if ah != bb {
		goto F
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bc = m.G12
	if base.F64_eq(bR, bQ) != 0 {
		goto c
	}
	e = bc
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		i = e
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if f == 0 {
		p = i
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		p = i
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		p = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = i
	goto h
u:
	U = (2 - l2) & 3
	if U == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	V = U
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a1 == 0 {
		o = C
		goto d
	}
	W = C + 1
	X = V + -1
	if X != 0 {
		C = W
		D = D + 4
		V = X
		goto H
	}
	E = W
G:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = E
	k = b + 72 + E<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2 == 0 {
		o = j
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a3 != 0 {
		goto J
	}
	o = j + 1
	goto d
x:
	aZ = m.G1
	a0 = Fn7981(m, l3, P, b+56, b+72, l2, s, aZ+83103)
	a = m.M
	if a0 < 0 {
		goto f
	}
	goto u
n:
	if l2 != 2 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aU = m.G1
	aV = Fn7981(m, l3, P, b+56, b+72, l2, s, aU+83103)
	a = m.M
	if aV < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto u
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto o
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a5 == 0 {
		goto B
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto I
	}
	goto i
e:
	aI = m.G1
	Fn7941(m, aI+83067, 77, aI+1111)
	a = m.M
	i = 0
	goto l
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
j:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
w:
	bL = m.G11
	h = bL
	goto j
m:
	bK = m.G12
	if N != 0 {
		h = bK
		goto j
	}
	goto w
c:
	bJ = m.G11
	e = bJ
	goto a
b:
	ay = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if ay == 0 {
		goto r
	}
	e = ay
	goto a
E:
	bh = m.G34
	if l != bh {
		goto O
	}
	if d == c {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G34
	if al != bi {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != G {
		goto Q
	}
	n = int32(uint32(u) >> 3)
R:
	if n == 0 {
		goto w
	}
	if n == 1 {
		goto S
	}
	aq = n<<2 + 8
	H = d + aq
	I = n
	J = c + aq
T:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bl - bm
	if uint32(I) < 2 {
		N = K
		goto m
	}
	ar = -4
	if K == 0 {
		H = H + ar
		I = I + -1
		J = J + ar
		goto T
	}
	N = K
	goto m
F:
	bd = m.G34
	if ah != bd {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(F) {
		goto U
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = m.G12
	if base.F64_eq(q, base.F64_convert_i32_s(be*(1-F&3))) != 0 {
		goto c
	}
	e = bf
	goto a
U:
	bg = m.G12
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		e = bg
		goto a
	}
	ai = F & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto V
	}
	aj = m.G12
	if 1 < uint32(ai) {
		e = aj
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = aj
	goto a
V:
	ak = m.G12
	if ai == 0 {
		e = ak
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = ak
	goto a
S:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bH - bI
	goto m
O:
	br = m.G20
	if l != br {
		goto W
	}
	if d == c {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G20
	if bs != bt {
		goto b
	}
	bu = m.G12
	bv = m.G11
	bw = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bw != 0 {
		goto X
	}
	av = bu
Y:
	e = av
	goto a
P:
	bn = m.G33
	if al != bn {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(L) {
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = m.G12
	if base.F64_ne(r, base.F64_convert_i32_s(bo*(1-L&3))) != 0 {
		e = bp
		goto a
	}
	goto c
Q:
	bj = m.G12
	am = 3
	an = u & am
	if an != G&am {
		h = bj
		goto j
	}
	bk = m.G12
	ao = 3
	ap = int32(uint32(u) >> (uint(ao) % 32))
	if base.B2i32(ap-int32(uint32(G)>>(uint(ao)%32)) != 0)&base.B2i32(an != 1) != 0 {
		h = bk
		goto j
	}
	n = ap
	goto R
Z:
	bq = m.G12
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		e = bq
		goto a
	}
	as = L & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	at = m.G12
	if 1 < uint32(as) {
		e = at
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = at
		goto a
	}
	goto b
aa:
	au = m.G12
	if as == 0 {
		e = au
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = au
	goto a
W:
	bx = m.G35
	if l != bx {
		goto ab
	}
	if d == c {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G35
	if aw != by {
		goto ac
	}
	bz = Fn8001(m, d, c)
	a = m.M
	e = bz
	goto a
X:
	av = bv
	goto Y
ab:
	bC = m.G36
	if l != bC {
		goto b
	}
	if d == c {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G36
	if ax != bD {
		goto ad
	}
	bE = Fn8003(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bA = m.G36
	if aw != bA {
		goto b
	}
	bB = Fn8002(m, d, c)
	a = m.M
	e = bB
	goto a
ad:
	bF = m.G35
	if ax != bF {
		goto b
	}
	bG = Fn8004(m, d, c)
	a = m.M
	e = bG
	goto a
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, ag, bf, B, ah, L, ai, N, aj, bg, bh, O, ak, P, al int32
	var C, bi, bj, bk, bl, bm, am, Q, R, an, bn, ao, ap, S, t, u int32
	var bo, bp, bq, br, aq, v, w, T, x, bs, U, j, bt, ar, V, as int32
	var W, at, bu, D, k, l, bv, au, bw, av, bx, by, g, E, X, aw int32
	var bz, ax, bA, ay, bB, bC, n, c, az, aA, aB, aC, bD, bE, bF, bG int32
	var aD, aE, aF, o, aG, bH, aH, bI, aI, bJ, bK, h, Y, Z, aJ, bL int32
	var aK, bM, aL, bN, bO, p, e, aM, aN, aO, aP, y, aa, d, aQ, F int32
	var aR, aS, aT, aU, aV, aW, q, r, s, i, bP, bQ, bR, ab, ac, aX int32
	var ad, aY, aZ, ae, a0, a1, af, a2, a3, a4, f, G, a5, a6, H, a7 int32
	var a8, z, I, bS, bT, bU, J, a9, ba, K, bb, bc, bd, A int32
	var bV int64
	_, _ = bk, bU
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	bV = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24961
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, C+94797, b)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bd = m.G1
	Fn8063(m, bd+78885, 569, bd+1558)
	a = m.M
	A = 0
g:
	m.G0 = b + 96
	return A
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24961
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, I+94797, b+32)
	a = m.M
	goto e
C:
	z = t + 2
	goto c
D:
	z = t + 3
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)+92))
	U = bs
E:
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	if j == 0 {
		goto F
	}
	bt = m.G5
	if j != bt {
		goto G
	}
F:
	ar = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ar != 0 {
		U = ar
		goto E
	}
	V = 0
	D = V
	k = V
	l = V
H:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[327])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto I
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, w, au)
	a = m.M
	g = bx
J:
	E = 571
	X = 0
	if g != 0 {
		goto K
	}
	aw = 0
	q = aw
	r = aw
	s = X
	i = E
b:
	Fn8022(m, q)
	a = m.M
	Fn8022(m, r)
	a = m.M
	Fn8022(m, s)
	a = m.M
	bP = m.G4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn8262(m, x, bQ)
	a = m.M
	if bR == 0 {
		goto L
	}
	ab = m.G1
	Fn8063(m, ab+78885, i, ab+1558)
	a = m.M
	Fn8261(m, x, b+64, b+92, b+88)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[328])))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	Fn8256(m, x, k, D, l)
	a = m.M
	f = ac
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		A = f
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		A = f
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		A = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = f
	goto g
r:
	am = (2 - l2) & 3
	if am == 0 {
		S = l2
		goto N
	}
	Q = l2
	R = b + 80 + l2<<2
	an = am
O:
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if bn == 0 {
		z = Q
		goto c
	}
	ao = Q + 1
	ap = an + -1
	if ap != 0 {
		Q = ao
		R = R + 4
		an = ap
		goto O
	}
	S = ao
N:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = S
	u = b + 80 + S<<2
P:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if bo == 0 {
		z = t
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bp != 0 {
		goto Q
	}
	z = t + 1
	goto c
z:
	bl = m.G1
	bm = Fn8248(m, l3, ah, b+64, b+80, l2, B, bl+79267)
	a = m.M
	if bm < 0 {
		goto e
	}
	goto r
m:
	if l2 != 2 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto h
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bg = m.G1
	bh = Fn8248(m, l3, ah, b+64, b+80, l2, B, bg+79267)
	a = m.M
	if bh < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto n
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bq == 0 {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if br == 0 {
		goto D
	}
	aq = t + 4
	if aq != 2 {
		t = aq
		u = u + 16
		goto P
	}
	goto h
G:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
V:
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
W:
	bu = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	D = j
	k = W
	l = bu
	goto H
I:
	by = m.Env.PyObject_GetAttr(m, w, au)
	a = m.M
	g = by
	goto J
K:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[327])))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ay == 0 {
		goto X
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, v, ax)
	a = m.M
	n = bB
Y:
	if n != 0 {
		goto Z
	}
	q = g
	r = 0
	s = X
	i = E
	goto b
X:
	bC = m.Env.PyObject_GetAttr(m, v, ax)
	a = m.M
	n = bC
	goto Y
Z:
	c = Fn8350(m, g, n)
	a = m.M
	if c == 0 {
		q = g
		r = n
		s = X
		i = E
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bD = m.G12
	if c == bD {
		goto u
	}
	bE = m.G11
	if c == bE {
		goto u
	}
	bF = m.G5
	if c != bF {
		goto aa
	}
u:
	bG = m.G12
	aF = base.B2i32(c == bG)
ab:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto ac
	}
	if 1073741823 < o {
		goto v
	}
	aG = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[329])))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aI == 0 {
		goto ad
	}
	bJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, w, aH)
	a = m.M
	h = bJ
ae:
	Y = 572
	Z = 0
	if h != 0 {
		goto af
	}
	aJ = 0
	q = Z
	r = aJ
	s = aJ
	i = Y
	goto b
aa:
	aD = 0
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aD <= aE {
		aF = aE
		goto ab
	}
	q = 0
	r = aD
	s = c
	i = E
	goto b
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	if F == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		f = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		f = d
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		f = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = d
	goto d
w:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = aa
	goto a
af:
	bL = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[329])))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aL == 0 {
		goto ag
	}
	bN = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, v, aK)
	a = m.M
	p = bN
ah:
	if p != 0 {
		goto ai
	}
	q = Z
	r = 0
	s = h
	i = Y
	goto b
ac:
	if 1073741823 < o {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		aa = c
		goto w
	}
	d = c
	goto a
ad:
	bK = m.Env.PyObject_GetAttr(m, w, aH)
	a = m.M
	h = bK
	goto ae
ag:
	bO = m.Env.PyObject_GetAttr(m, v, aK)
	a = m.M
	p = bO
	goto ah
ai:
	e = Fn8350(m, h, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e == 0 {
		q = Z
		r = p
		s = h
		i = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		d = e
		goto a
	}
	aa = e
	goto w
L:
	Fn8256(m, x, k, D, l)
	a = m.M
	a4 = m.G1
	Fn8063(m, a4+78885, i, a4+1558)
	a = m.M
	f = 0
	goto d
}
func Fn9688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, bc, b, S, T, h, U, E, F, V, G, W, H, X, Y, Z int32
	var bd, be, aa, ab, I, J, bf, K, L, n, o, bg, bh, bi, bj, ac int32
	var N, ad, O, ae, P, af, s, bk, bl, bm, bn, Q, c, ag, ah, ai int32
	var aj, ak, al, bo, bp, t, am, an, ao, ap, aq, bq, R, br, p, ar int32
	var as, bs, bt, bu, at, f, bv, au, bw, av, bx, by, d, aw, ax, k int32
	var ay, e, az, aA, bz, aB, bA, bB, aC, bC, bD, bE, bF, aD, aE, u int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, v, aO, aP, i, aQ, aR, w int32
	var aS, aT, g, aU, bG, j, l, aV, aW, x, aX, aY, y, aZ, a0, a1 int32
	var a2, q, z, bH, bI, bJ, A, a3, a4, B, a5, a6, C, a7, a8, a9 int32
	var ba, bb, r int32
	var bK, bL int64
	_, _ = bm, bJ
	D = 0
	bc = m.G0
	b = bc - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = 3
	if S < l2 {
		goto D
	}
	T = S
E:
	h = m.Env.PyTuple_FromArray(m, l1+12, T+-3)
	a = m.M
	if h == 0 {
		r = D
		goto b
	}
	U = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto o
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
H:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
F:
	Y = 3
	if l2 < Y {
		goto L
	}
	Z = Y
M:
	bd = m.G1
	be = Fn9680(m, l3, l1+l2<<2, b+64, b+80, Z, E, bd+60632)
	a = m.M
	if be < 0 {
		goto o
	}
	if 2 < l2 {
		goto c
	}
	aa = 3
	ab = l2 & aa
	if ab == aa {
		L = l2
		goto N
	}
	I = b + 80 + l2<<2
	J = 0
O:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if bf == 0 {
		goto P
	}
	K = J + 1
	if ab^K != 3 {
		I = I + 4
		J = K
		goto O
	}
	L = l2 + K
N:
	if uint32(l2) < 3 {
		goto c
	}
	n = L
	o = b + 80 + L<<2
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if bg == 0 {
		q = n
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bh != 0 {
		goto R
	}
	q = n + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 60632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24961
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, z+94797, b+32)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bb = m.G1
	Fn9582(m, bb+60598, 37, bb+3834)
	a = m.M
	r = D
b:
	m.G0 = b + 96
	return r
D:
	T = l2
	goto E
S:
	q = n + 2
	goto d
T:
	q = n + 3
	goto d
P:
	q = l2 + J
	goto d
c:
	bn = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bn == c {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = m.Env.PySequence_Contains(m, c, ag)
	a = m.M
	if 0 <= ah {
		goto U
	}
	g = 45
a:
	aU = m.G1
	Fn9582(m, aU+60598, g, aU+3834)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = bG
	l = 0
g:
	if j == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a1 {
		r = l
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = l
	goto b
n:
	if l2 < 3 {
		goto V
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto c
L:
	Z = l2
	goto M
R:
	bi = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bi == 0 {
		goto S
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bj == 0 {
		goto T
	}
	ac = n + 4
	if ac != 3 {
		n = ac
		o = o + 16
		goto Q
	}
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60632
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, s+94797, b)
	a = m.M
	goto e
f:
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[332])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[333])))
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bq, R, br)
	a = m.M
	if p == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		f = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	f = p
q:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[334])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto aa
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	d = bx
ab:
	if d == 0 {
		v = f
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	e = m.Env.PyNumber_Add(m, k, h)
	a = m.M
	if e == 0 {
		v = k
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aB == 0 {
		goto ad
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+12646)
	a = m.M
	if bB != 0 {
		i = e
		goto h
	}
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, e, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aC != 0 {
		u = aC
		goto v
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC != 0 {
		i = e
		goto h
	}
	bD = m.G1
	bE = m.G14
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+45831)
	a = m.M
	i = e
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	w = 48
	if i == 0 {
		g = w
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		g = w
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = w
	goto a
U:
	if ah != 1 {
		goto ae
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		j = c
		l = ai
		goto g
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	j = c
	l = ak
	goto g
ae:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if t == 0 {
		g = 47
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
Z:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto y
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, as, bt)
	a = m.M
	if bu != 0 {
		goto ag
	}
	g = 48
	goto a
y:
	at = Fn9585(m, R)
	a = m.M
	if at != 0 {
		f = at
		goto q
	}
	g = 48
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aa:
	by = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	d = by
	goto ab
ah:
	g = 48
	goto a
t:
	i = 0
	goto h
r:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if d == 0 {
		goto ah
	}
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		j = c
		l = aL
		goto g
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	j = c
	l = aN
	goto g
ad:
	aD = 0
	aE = m.Env.PyObject_Call(m, d, e, aD)
	a = m.M
	if aE == aD {
		i = e
		goto h
	}
	u = aE
	goto v
}
func Fn9719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, d, b, bF, bG, an, bH, bI, bJ, p, C, bK, bL, ao, ap, D int32
	var bM, aq, E, w, R, S, i, ar, bN, bO, q, T, as, at, au, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, av, aw, bX, r, U, V, ax, ay, az int32
	var aA, bY, k, W, j, bZ, aB, b0, X, aC, Y, aD, aE, Z, aa, aF int32
	var s, ab, aG, aH, b1, b2, b3, t, aI, aJ, aK, aL, aM, x, aN, y int32
	var z, F, aO, aP, b4, ac, aQ, b5, b6, aR, G, aS, aT, aU, aV, aW int32
	var aX, l, c, n, u, aY, b7, aZ, b8, b9, a0, a1, a2, H, a3, a4 int32
	var ca, v, a5, a6, cb, cc, cd, ce, cf, a7, ad, a8, a9, ae, af, cg int32
	var ag, ch, ba, A, ci, g, bb, bc, bd, be, cj, ck, bf, bg, ah, bh int32
	var bi, bj, I, bk, bl, bm, bn, ai, aj, cl, ak, cm, cn, co, B, cp int32
	var h, bo, bp, bq, br, cq, cr, bs, bt, al, bu, bv, bw, J, bx, by int32
	var K, L, cs, ct, cu, cv, cw, e, f, N, O, bz, bA, o, am, cx int32
	var bB, P, Q int32
	var cy, cz, bC, bD int64
	var cA, cB float64
	_ = cw
	bE = m.G0
	d = bE - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bF {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		Q = 0
	}
h:
	m.G0 = d + 16
	return Q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9593(m, l0)
	a = m.M
	Q = P
	goto h
b:
	am = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == am {
		P = am
		goto e
	}
	bB = m.G1
	Fn9693(m)
	a = m.M
	Fn9582(m, bB+22706, o, bB+3834)
	a = m.M
	P = am
	goto e
p:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		o = N
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		o = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	o = N
	goto b
a:
	if f == 0 {
		o = e
		goto b
	}
	N = e
	O = f
	goto p
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b7
	aZ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	a0 = m.Env.PyObject_VectorcallMethod(m, b9, d+4, int32(-2147483645), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if a0 != 0 {
		goto G
	}
	e = 224
	f = c
	goto a
r:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	l = aU
	c = aW
	n = aX
	goto c
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	if F == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	b4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[336])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		aR = ac
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[336])))
	aR = b6
H:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	if G == 0 {
		l = x
		c = y
		n = z
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		l = x
		c = y
		n = z
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		l = x
		c = y
		n = z
		goto c
	}
	aU = x
	aV = G
	aW = y
	aX = z
	goto r
f:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		P = aK
		goto e
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	P = aM
	goto e
u:
	aG = m.T0[ab].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aG != 0 {
		x = aF
		aN = aG
		y = s
		z = ab
		goto s
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		t = s
		goto f
	}
	b1 = m.G25
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn9604(m, aH, b2)
	a = m.M
	if b3 != 0 {
		goto I
	}
	e = 221
	f = s
	goto a
j:
	bZ = m.G30
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if W != bZ {
		goto J
	}
	if aB <= k {
		t = j
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b0+k<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if aC < 1073741824 {
		aE = aC
		Z = X
		goto v
	}
	aa = X
w:
	x = k + 1
	aN = aa
	y = j
	z = 0
	goto s
K:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aA != 0 {
		aF = az
		s = E
		ab = aA
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = az
	W = bY
	j = E
	goto j
E:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto L
	}
	e = 228
	f = w
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto K
	}
	e = 226
	f = E
	goto a
C:
	bG = m.G5
	if l2 == bG {
		goto M
	}
	an = 219
	if l2 == 0 {
		o = an
		goto b
	}
	bH = m.G1
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+32934)
	a = m.M
	o = an
	goto b
M:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = m.G30
	if C == bK {
		goto N
	}
	bL = m.G31
	if C != bL {
		goto O
	}
N:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		k = ao
		W = C
		j = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	k = ao
	W = C
	j = p
	goto j
O:
	D = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if D == 0 {
		o = 221
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	if aq != 0 {
		aF = -1
		s = D
		ab = aq
		goto u
	}
	N = 221
	O = D
	goto p
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = m.G34
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[340])))
	if ar != bN {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T&1 == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		U = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	U = q
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		l = S
		c = w
		n = R
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	if ay == 0 {
		aU = S
		aV = V
		aW = w
		aX = R
		goto r
	}
	l = S
	c = w
	n = R
	goto c
d:
	if r != 0 {
		U = r
		goto x
	}
	e = 229
	f = w
	goto a
R:
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if at != 0 {
		goto S
	}
	aw = av
T:
	bX = m.Env.PyLong_FromLong(m, aw+1)
	a = m.M
	r = bX
	goto d
P:
	bU = m.G33
	if ar != bU {
		goto U
	}
	cA = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bV = m.Env.PyFloat_FromDouble(m, base.F64_add(cA, float64(1)))
	a = m.M
	r = bV
	goto d
Q:
	at = T & 2
	au = int32(uint32(T) >> 3)
	if au == 1 {
		goto R
	}
	if au != 2 {
		goto V
	}
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	bC = cy<<30 | cz
	if at != 0 {
		goto W
	}
	bD = bC
X:
	bP = m.Env.PyLong_FromLongLong(m, bD+1)
	a = m.M
	r = bP
	goto d
V:
	bQ = m.G34
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, i, q)
	a = m.M
	r = bT
	goto d
W:
	bD = 0 - bC
	goto X
U:
	bW = m.Env.PyNumber_Add(m, i, q)
	a = m.M
	r = bW
	goto d
S:
	aw = 0 - av
	goto T
v:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
	aa = Z
	goto w
J:
	if aB <= k {
		t = j
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+k<<2+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		aa = Y
		goto w
	}
	aE = aD
	Z = Y
	goto v
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	t = s
	goto f
G:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	if H == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	ca = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[339])))
	if v == a5 {
		goto Y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cb = m.G34
	if a6 != cb {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cc&-6 != 10 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = base.B2i32(cd == 1)
z:
	if ad == 0 {
		goto y
	}
Y:
	a8 = 226
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if af == 0 {
		K = ae
		L = a8
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cg == 0 {
		K = ae
		L = a8
		goto g
	}
	ag = 226
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = m.G5
	A = m.Env.PySlice_New(m, ch, ba, ba)
	a = m.M
	if A == 0 {
		e = ag
		f = c
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)+4))
	g = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, a9, A)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if g == 0 {
		e = ag
		f = c
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
aa:
	be = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bf = m.Env.PyObject_VectorcallMethod(m, ck, d+4, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto l
	}
	ah = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		bi = ah
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh
ab:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if bf == 0 {
		e = ag
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = bf
	goto h
g:
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	ct = m.G1
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+58379, d)
	a = m.M
	e = L
	f = c
	goto a
y:
	bm = 228
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aj == 0 {
		K = ai
		L = bm
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cl == 0 {
		K = ai
		L = bm
		goto g
	}
	ak = 228
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = m.G5
	B = m.Env.PySlice_New(m, cm, cn, co)
	a = m.M
	if B == 0 {
		e = ak
		f = c
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, bn, B)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if h == 0 {
		e = ak
		f = c
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
ac:
	br = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	bs = m.Env.PyObject_VectorcallMethod(m, cr, d+4, int32(-2147483646), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto n
	}
	al = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		bv = al
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu
ad:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if bs == 0 {
		e = ak
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Q = bs
	goto h
Z:
	ce = m.G33
	if a6 == ce {
		cB = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ad = base.F64_eq(cB, float64(-1))
		goto z
	}
	cf = m.Env.PyObject_RichCompare(m, v, a5, int32(2))
	a = m.M
	a7 = Fn9682(m, cf)
	a = m.M
	if 0 <= a7 {
		ad = a7
		goto z
	}
	e = 225
	f = c
	goto a
}
func Fn9790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, bg, b, T, D, E, U, F, V, G, W, bh, bi, X, bj, Y int32
	var bk, Z, r, bl, H, bm, s, aa, I, J, ab, K, ac, bn, ad, bo int32
	var ae, j, bp, af, ag, bq, br, bs, f, bt, bu, ah, bv, ai, bw, L int32
	var bx, k, aj, ak, by, bz, bA, bB, bC, al, d, bD, bE, N, O, am int32
	var an, ao, ap, g, l, aq, ar, as, t, at, au, av, aw, bF, bG, ax int32
	var bH, ay, bI, c, az, aA, bJ, bK, h, aB, aC, bL, aD, bM, P, bN int32
	var n, aE, aF, bO, bP, bQ, aG, e, bR, bS, Q, R, aH, aI, aJ, aK int32
	var aL, o, i, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX int32
	var aY, aZ, u, p, a0, a1, v, a2, a3, w, a4, a5, x, a6, a7, a8 int32
	var y, bT, bU, bV, z, a9, ba, A, bb, bc, B, bd, be, bf, q int32
	var bW, bX int64
	_, _, _ = bp, bs, bV
	C = 0
	bg = m.G0
	b = bg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 52012
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24961
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	af = j + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto G
	}
	ag = 3
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, j+94797, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	bf = m.G1
	Fn9738(m, bf+51990, 74, bf+3532)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 52012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+94797, b+32)
	a = m.M
	goto d
a:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
I:
	bv = m.G5
	if f != bv {
		c = f
		goto g
	}
	ai = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[346])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[348])))
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bw, L, bx)
	a = m.M
	if k == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	d = k
r:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G21
	if bD == bE {
		goto K
	}
	g = 0
	l = d
	aq = b + 68
	ar = -2147483648
L:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = Fn9735(m, l, aq, ar)
	a = m.M
	if g == as {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bF = m.G5
	if t == 0 {
		S = bF
		goto i
	}
	bG = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ax {
		c = t
		goto g
	}
	bH = m.G5
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ay
	if ay != 0 {
		c = t
		goto g
	}
	bI = m.G5
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	c = t
g:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
M:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h != 0 {
		goto N
	}
	aX = c
	aY = 90
O:
	aZ = m.G1
	Fn9738(m, aZ+51990, aY, aZ+3532)
	a = m.M
	u = aX
	p = 0
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = p
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		q = p
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto c
m:
	switch l2 + -2 {
	case 0:
		I = C
		goto v
	case 1:
		goto Q
	default:
		goto D
	}
n:
	bh = m.G1
	bi = Fn9784(m, l3, l1+l2<<2, b+64, b+80, l2, D, bh+52012)
	a = m.M
	if bi < 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		r = X
		goto R
	}
	bj = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Y {
		goto S
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y + 1
S:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	r = Z
R:
	if 1 < uint32(l2) {
		f = r
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bl == 0 {
		a8 = l2
		goto q
	}
	H = l2 + 1
	if H == 2 {
		f = r
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if bm == 0 {
		a8 = H
		goto q
	}
	f = r
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		f = I
		goto a
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto Y
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = ae
	goto a
Q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	I = s
	goto v
E:
	af = j + 7675
	goto F
G:
	ag = 2
	goto H
i:
	aX = S
	aY = 89
	goto O
J:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto aa
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.G5
	bB = m.Env.PyErr_GivenExceptionMatches(m, ak, bz)
	a = m.M
	if bB == 0 {
		S = bA
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	bC = m.G5
	al = Fn9740(m, L)
	a = m.M
	if al == 0 {
		S = bC
		goto i
	}
	d = al
	goto r
K:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g = O
	l = N
	aq = b + 64
	ar = 1
	goto L
N:
	bL = m.Env.PyObject_SetItem(m, h, bu, bt)
	a = m.M
	if 0 <= bL {
		goto ad
	}
	aS = 91
ae:
	aT = m.G1
	Fn9738(m, aT+51990, aS, aT+3532)
	a = m.M
	aU = 0
af:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	u = c
	p = aU
	goto P
ad:
	aD = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[346])))
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[347])))
	bN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bM, P, bN)
	a = m.M
	if n == 0 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		e = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
	e = n
y:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G21
	if bR == bS {
		goto ah
	}
	aL = b + 68
	o = e
	i = 0
	aM = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aN = Fn9735(m, o, aL, aM)
	a = m.M
	if i == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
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
	if aN != 0 {
		aU = aN
		goto af
	}
A:
	aS = 92
	goto ae
ag:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aj
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aF, bP)
	a = m.M
	if bQ == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aG = Fn9740(m, P)
	a = m.M
	if aG == 0 {
		goto A
	}
	e = aG
	goto y
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aL = b + 64
	o = Q
	i = R
	aM = 2
	goto ai
}
func Fn10151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, i, ba, j, C, Z, D, aa, E, ab, F, ac, bb, bc, G int32
	var ad, H, I, J, ae, af, K, L, ag, bd, ah, ai, be, bf, N, aj int32
	var O, ak, bg, al, bh, bi, am, bj, k, an, l, bk, bl, P, ao, bm int32
	var bn, ap, bo, bp, bq, br, aq, bs, bt, ar, Q, as, R, bu, at, au int32
	var S, c, d, bv, bw, bx, by, av, aw, T, ax, ay, n, az, aA, U int32
	var V, aB, W, aC, bz, o, aD, aE, bA, X, aF, bB, p, bC, aG, bD int32
	var bE, e, bF, aH, bG, q, aI, aJ, r, aK, aL, aM, aN, s, aO, aP int32
	var t, aQ, aR, bH, u, aS, bI, aT, bJ, bK, f, bL, aU, aV, bM, bN int32
	var bO, g, v, bP, bQ, bR, w, aW, aX, x, aY, aZ, y, a0, a1, z int32
	var a2, a3, A, a4, a5, B, a6, a7, a8, h int32
	var Y, bS, bT, bU int64
	_, _, _ = bL, bO, bR
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	i = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bS = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 45041
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	bL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aU = f + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto C
	}
	aV = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, f+94797, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a8 = m.G1
	Fn10076(m, a8+45003, 478, a8+4010)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 45041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, v+94797, b+32)
	a = m.M
	goto b
E:
	g = c + 2
	goto a
F:
	g = c + 3
	goto a
e:
	bF = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aH {
		goto G
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH + 1
G:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bH = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		h = bH
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	bI = m.G5
	if 1073741823 < aS {
		h = bI
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	bJ = m.G5
	if aT != 0 {
		h = bJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bK = m.G5
	h = bK
	goto d
o:
	aw = 1
	switch l2 + -2 {
	case 0:
		aA = aw
		U = 0
		goto u
	case 1:
		ay = aw
		goto v
	case 2:
		goto H
	default:
		goto z
	}
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto I
	}
	G = l2 << 2
	ad = l1 + G
	H = b + 64 + G
	I = 0
J:
	J = I << 2
	ae = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af == 0 {
		goto K
	}
	K = H + 4
	L = b + 96 + G
	ag = af
L:
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bd == ae {
		goto M
	}
	ah = 4
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if ai != 0 {
		K = K + ah
		L = L + ah
		ag = ai
		goto L
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = m.G1
	bf = Fn10123(m, ae, b+64, H, b+124, be+45041)
	a = m.M
	switch bf + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto N
	}
w:
	al = I + 1
	if al != j {
		I = al
		goto J
	}
O:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		l = am
		goto P
	}
	bj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[353])))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	l = k
P:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk != 0 {
		goto R
	}
	bl = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[353])))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
R:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto T
	}
	bn = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ap {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ap + 1
U:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq != 0 {
		goto V
	}
	br = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aq {
		goto W
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aq + 1
W:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
V:
	if 1 < l2 {
		e = l
		goto e
	}
	ar = (2 - l2) & 3
	if ar == 0 {
		S = l2
		goto X
	}
	Q = l2
	as = ar
	R = b + 96 + l2<<2
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if bu == 0 {
		g = Q
		goto a
	}
	at = Q + 1
	au = as + -1
	if au != 0 {
		Q = at
		as = au
		R = R + 4
		goto Y
	}
	S = at
X:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv == 0 {
		g = c
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bw != 0 {
		goto aa
	}
	g = c + 1
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto q
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto r
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto s
I:
	bh = m.G1
	bi = Fn10124(m, l3, b+64, b+96, l2, j, bh+45041, 1)
	a = m.M
	if bi < 0 {
		goto b
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
af:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bg<<2))) = O
	goto w
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto w
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if by == 0 {
		goto F
	}
	av = c + 4
	if av != 2 {
		c = av
		d = d + 16
		goto Z
	}
	e = l
	goto e
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if U != 0 {
		aE = U
		goto aj
	}
	bz = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[353])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	aE = o
aj:
	if aA == 0 {
		goto al
	}
	bA = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[353])))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
al:
	bB = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(bB)))
	if p < 1073741824 {
		goto an
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
x:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	e = aE
	goto e
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = ay
	U = n
	goto u
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	ay = 0
	goto v
an:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if p == 1073741823 {
		goto x
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = p + 2
	goto x
A:
	aU = f + 7675
	goto B
C:
	aV = 2
	goto D
}
func Fn11968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, at, bC, I, au, X, av, Y, aw, Z, bD, bE, aa, ax, ab int32
	var ay, J, bF, bG, bH, ac, bI, bJ, az, ad, ae, aA, bK, aB, aC, af int32
	var s, t, bL, bM, bN, bO, aD, bP, aE, w, ag, aF, bQ, bR, ah, aG int32
	var bS, bT, aH, aI, K, bU, aJ, aK, aL, d, ai, aM, g, aj, c, ak int32
	var e, al, f, am, bV, bW, aN, bX, an, aO, ao, aP, ap, aQ, aq, aR int32
	var aS, bY, bZ, b0, aT, aU, L, b1, b2, N, b3, b4, x, y, aV, aW int32
	var h, aX, aY, aZ, a0, a1, a2, a3, b5, b6, u, ar, a4, a5, a6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, a7, a8, cf, v, i, a9, ba, bb, bc int32
	var bd, be, bf, bg, j, k, l, n, o, z, A, B, C, D, bh, bi int32
	var p, E, F, O, bj, bk, bl, as, P, Q, R, bm, bn, q, r, bo int32
	var bp, S, bq, br, T, bs, bt, G, U, cg, ch, ci, V, bu, bv, W int32
	var bw, bx, by, H int32
	var cj, ck, cl, bz, bA int64
	var cm float64
	_, _ = bH, ci
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	at = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	cj = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto s
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto t
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 51108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24961
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, J+94797, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	by = m.G1
	Fn11778(m, by+51099, 181, by+2537)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 51108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 24961
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, U+94797, b+32)
	a = m.M
	goto d
F:
	G = s + 2
	goto b
G:
	G = s + 3
	goto b
g:
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[356])))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		ah = ag
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[356])))
	ah = bR
H:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = m.G30
	if aG == bS {
		goto I
	}
	bT = m.G31
	if aG != bT {
		goto J
	}
I:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		aI = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
	aI = 0
K:
	aL = 0
	d = w
	ai = aI
L:
	aM = 0
	aj = aL
	ak = ah
	al = aM
	am = aM
	g = aj
	c = ak
	e = al
	f = am
M:
	if ai != 0 {
		goto N
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV != bW {
		goto O
	}
	if aN <= g {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bX+g<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if aO < 1073741824 {
		ap = an
		aQ = aO
		goto u
	}
	aq = an
v:
	h = aq
	aX = g + 1
P:
	if e == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
Q:
	if f == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G34
	b6 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[357])))
	if a3 != b5 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		i = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
	i = u
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if h == aE {
		goto l
	}
	bb = Fn11955(m, h, aE)
	a = m.M
	if 0 <= bb {
		goto T
	}
	z = i
	A = d
	B = h
	C = c
	D = 184
y:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		p = A
		E = B
		F = C
		O = D
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		p = A
		E = B
		F = C
		O = D
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = A
	E = B
	F = C
	O = D
m:
	if p == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bl = m.G1
	Fn11778(m, bl+51099, O, bl+2537)
	a = m.M
	as = 0
	if F == as {
		q = as
		r = E
		goto o
	}
	P = as
	Q = E
	R = F
U:
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		q = P
		r = Q
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		q = P
		r = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	q = P
	r = Q
o:
	if r == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		H = q
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		H = q
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		H = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = q
	goto f
z:
	az = (2 - l2) & 3
	if az == 0 {
		af = l2
		goto V
	}
	ad = l2
	ae = b + 72 + l2<<2
	aA = az
W:
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bK == 0 {
		G = ad
		goto b
	}
	aB = ad + 1
	aC = aA + -1
	if aC != 0 {
		ad = aB
		ae = ae + 4
		aA = aC
		goto W
	}
	af = aB
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = af
	t = b + 72 + af<<2
X:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if bL == 0 {
		G = s
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bM != 0 {
		goto Y
	}
	G = s + 1
	goto b
C:
	ac = 0
	bI = m.G1
	bJ = Fn11892(m, l3, au, b+56, ac, b+72, l2, I, bI+51108, ac)
	a = m.M
	if bJ < ac {
		goto d
	}
	goto z
s:
	if l2 != 2 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto g
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = 0
	bD = m.G1
	bE = Fn11892(m, l3, au, b+56, Z, b+72, l2, I, bD+51108, Z)
	a = m.M
	if bE < Z {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
D:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto t
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bO == 0 {
		goto G
	}
	aD = s + 4
	if aD != 2 {
		s = aD
		t = t + 16
		goto X
	}
	goto g
r:
	P = c
	Q = h
	R = c
	goto U
a:
	if j == 0 {
		p = k
		E = l
		F = n
		O = o
		goto m
	}
	z = j
	A = k
	B = l
	C = n
	D = o
	goto y
J:
	K = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if K != 0 {
		goto ad
	}
	aK = 0
ae:
	j = ah
	k = aK
	l = 0
	n = 0
	o = 183
	goto a
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	if aJ != 0 {
		aL = -1
		d = K
		ai = aJ
		goto L
	}
	aK = K
	goto ae
af:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto r
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	N = 187
	b3 = m.G24
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	x = Fn11805(m, b4, b+60, -2147483647, L)
	a = m.M
	if x == L {
		j = c
		k = L
		l = e
		n = f
		o = N
		goto a
	}
	y = 0
	Fn11813(m, x, y, y)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		j = c
		k = y
		l = e
		n = f
		o = N
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		j = c
		k = y
		l = e
		n = f
		o = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = c
	k = y
	l = e
	n = f
	o = N
	goto a
N:
	aR = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aR != 0 {
		h = aR
		aX = g
		goto P
	}
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto h
	}
	bY = m.G25
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = Fn11803(m, aS, bZ)
	a = m.M
	if b0 != 0 {
		goto ah
	}
	j = c
	k = d
	l = e
	n = f
	o = 183
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
	aq = ap
	goto v
O:
	if aN <= g {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		aq = ao
		goto v
	}
	ap = ao
	aQ = aP
	goto u
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
c:
	if v != 0 {
		i = v
		goto w
	}
	z = c
	A = d
	B = h
	C = c
	D = 183
	goto y
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 != 0 {
		goto aj
	}
	a8 = a7
ak:
	cf = m.Env.PyLong_FromLong(m, a8+1)
	a = m.M
	v = cf
	goto c
R:
	cc = m.G33
	if a3 != cc {
		goto al
	}
	cm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cd = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	v = cd
	goto c
S:
	a5 = ar & 2
	a6 = int32(uint32(ar) >> 3)
	if a6 == 1 {
		goto ai
	}
	if a6 != 2 {
		goto am
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bz = ck<<30 | cl
	if a5 != 0 {
		goto an
	}
	bA = bz
ao:
	b7 = m.Env.PyLong_FromLongLong(m, bA+1)
	a = m.M
	v = b7
	goto c
am:
	b8 = m.G34
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	v = cb
	goto c
an:
	bA = 0 - bz
	goto ao
al:
	ce = m.Env.PyNumber_Add(m, c, u)
	a = m.M
	v = ce
	goto c
aj:
	a8 = 0 - a7
	goto ak
l:
	goto af
T:
	if bb == 0 {
		aj = aX
		ak = i
		al = h
		am = c
		g = aj
		c = ak
		e = al
		f = am
		goto M
	}
	goto l
	goto l
}
