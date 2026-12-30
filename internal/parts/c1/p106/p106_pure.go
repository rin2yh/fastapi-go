//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p105"
	"unsafe"
)

func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, t, b, u, j, k, o, l, v, w, d, g, x, y, z, h int32
	var p, c, e, i, A, B, C, q, r, s, f int32
	var D int64
	_, _ = z, C
	n = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	u = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 61050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106664
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, i+106044, b)
	a = m.M
a:
	s = m.G1
	Fn780(m, s+60717, 963, s+2244)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
e:
	l = 0
	v = m.G1
	w = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, v+61050, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < l {
		goto h
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 61050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106664
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, g+106044, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, al, bH, B, am, U, an, V, ao, W, bI, bJ, X, ap, Y int32
	var aq, C, bK, bL, bM, Z, bN, bO, ar, aa, ab, as, bP, at, au, ac int32
	var r, s, bQ, bR, bS, bT, av, bU, f, u, bV, bW, bX, aw, ax, ay int32
	var az, aA, bY, aB, bZ, aC, b0, b1, c, aD, b2, ad, b3, v, aE, aF int32
	var b4, b5, b6, aG, h, b7, aH, b8, aI, b9, ca, i, D, aJ, aK, cb int32
	var cc, ae, af, aL, aM, aN, aO, aP, t, w, aQ, cd, ce, e, aR, aS int32
	var aT, aU, cf, cg, aV, E, aW, ch, aX, ci, cj, ck, ag, F, aY, aZ int32
	var a0, a1, a2, a3, a4, cl, ah, cm, x, a5, a6, cn, co, cp, a7, d int32
	var cq, a8, cr, a9, ai, cs, ct, aj, ba, cu, cv, cw, cx, bb, bc, g int32
	var bd, be, cy, cz, bf, G, bg, cA, bh, cB, cC, cD, ak, H, bi, bj int32
	var bk, bl, bm, bn, bo, bp, I, J, K, L, y, N, O, bq, br, l int32
	var n, o, bs, bt, p, q, bu, bv, j, bw, k, P, bx, by, Q, bz int32
	var bA, z, R, cE, cF, cG, S, bB, bC, T, bD, bE, bF, A int32
	var cH int64
	_, _ = bM, cG
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	cH = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	if l3 == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto p
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto q
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 74985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29040
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, C+106044, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	bF = m.G1
	Fn780(m, bF+74958, 1601, bF+2244)
	a = m.M
	A = 0
e:
	m.G0 = b + 80
	return A
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 74985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29040
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+106044, b+32)
	a = m.M
	goto c
N:
	z = r + 2
	goto b
O:
	z = r + 3
	goto b
f:
	bU = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bU == u {
		goto r
	}
	bV = m.G14
	if u == bV {
		goto r
	}
	bW = m.G5
	if u != bW {
		goto P
	}
r:
	bX = m.G26
	ax = base.B2i32(u == bX)
Q:
	if ax == 0 {
		goto R
	}
	ay = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		k = ay
		goto g
	}
	aA = m.G14
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	k = aA
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		A = k
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		A = k
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	A = k
	goto e
s:
	ar = (2 - l2) & 3
	if ar == 0 {
		ac = l2
		goto S
	}
	aa = l2
	ab = b + 72 + l2<<2
	as = ar
T:
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bP == 0 {
		z = aa
		goto b
	}
	at = aa + 1
	au = as + -1
	if au != 0 {
		aa = at
		ab = ab + 4
		as = au
		goto T
	}
	ac = at
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = ac
	s = b + 72 + ac<<2
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if bQ == 0 {
		z = r
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bR != 0 {
		goto V
	}
	z = r + 1
	goto b
K:
	Z = 0
	bN = m.G1
	bO = Fn927(m, l3, am, b+56, Z, b+72, l2, B, bN+74985, Z)
	a = m.M
	if bO < Z {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = 0
	bI = m.G1
	bJ = Fn927(m, l3, am, b+56, W, b+72, l2, B, bI+74985, W)
	a = m.M
	if bJ < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto q
V:
	bS = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bS == 0 {
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bT == 0 {
		goto O
	}
	av = r + 4
	if av != 2 {
		r = av
		s = s + 16
		goto U
	}
	goto f
a:
	bw = m.G1
	Fn780(m, bw+74958, j, bw+2244)
	a = m.M
	k = 0
	goto g
P:
	aw = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto Q
	}
	j = 1602
	goto a
R:
	bY = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[3])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aC == 0 {
		goto aa
	}
	b0 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	c = b0
ab:
	if c != 0 {
		goto ac
	}
	j = 1604
	goto a
aa:
	b1 = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	c = b1
	goto ab
ac:
	aD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
	ad = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[5])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ad, b3)
	a = m.M
	if v == 0 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		h = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
	h = v
t:
	b7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[6])))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aI == 0 {
		goto ae
	}
	b9 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, aH)
	a = m.M
	i = b9
af:
	D = 1604
	if i == 0 {
		I = c
		J = h
		K = D
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G32
	if cb == cc {
		goto ag
	}
	aP = b + 60
	t = 0
	w = i
	aQ = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	e = Fn772(m, w, aP, aQ)
	a = m.M
	if t == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if e != 0 {
		goto ai
	}
	I = c
	J = 0
	K = D
m:
	L = 0
	y = I
	N = J
	O = K
w:
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if L == 0 {
		p = N
		q = O
		goto o
	}
	l = L
	n = N
	o = O
h:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		p = n
		q = o
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		p = n
		q = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = n
	q = o
o:
	if p == 0 {
		j = q
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		j = q
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		j = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto a
y:
	I = c
	J = 0
	K = 1604
	goto m
ad:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aj
	}
	b4 = m.G20
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aF, b5)
	a = m.M
	if b6 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aG = Fn783(m, ad)
	a = m.M
	if aG == 0 {
		goto y
	}
	h = aG
	goto t
ae:
	ca = m.Env.PyObject_GetAttr(m, h, aH)
	a = m.M
	i = ca
	goto af
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
al:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aP = b + 56
	t = af
	w = ae
	aQ = 2
	goto ah
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G11
	if cf != cg {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV <= E {
		goto A
	}
	if E <= aV>>1 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ch+E<<2))) = e
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a4 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[8])))
	cm = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ah, cm)
	a = m.M
	if x == 0 {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		d = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	d = x
D:
	cq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[9])))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+64))
	if a9 == 0 {
		goto ap
	}
	ai = 1606
	cs = m.G1
	ct = m.Env.Py_EnterRecursiveCall(m, cs+14034)
	a = m.M
	if ct == 0 {
		goto aq
	}
	l = d
	n = 0
	o = ai
	goto h
am:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = 0
	F = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483646), ag)
	a = m.M
	if F == ag {
		L = e
		y = c
		N = ag
		O = D
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto i
A:
	aX = 0
	ci = m.Env.PyList_Append(m, c, e)
	a = m.M
	if ci < aX {
		L = e
		y = c
		N = aX
		O = D
		goto w
	}
	goto i
ao:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto E
	}
	cn = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, a6, co)
	a = m.M
	if cp != 0 {
		goto ar
	}
	j = 1606
	goto a
E:
	a7 = Fn783(m, ah)
	a = m.M
	if a7 != 0 {
		d = a7
		goto D
	}
	j = 1606
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
F:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = m.G11
	if cy != cz {
		goto as
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bf <= G {
		goto H
	}
	if G <= bf>>1 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
at:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G + 1
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cA+G<<2))) = g
j:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	bm = m.G26
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		k = bm
		goto g
	}
	bo = m.G26
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	k = bo
	goto g
ap:
	bb = 0
	bc = m.Env.PyObject_Call(m, d, a8, bb)
	a = m.M
	if bc != 0 {
		g = bc
		goto F
	}
	l = d
	n = bb
	o = 1606
	goto h
aq:
	aj = 0
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, aj)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ba != 0 {
		g = ba
		goto F
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu != 0 {
		l = d
		n = aj
		o = ai
		goto h
	}
	cv = m.G1
	cw = m.G24
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+52899)
	a = m.M
	l = d
	n = aj
	o = ai
	goto h
J:
	I = g
	J = bp
	K = 1606
	goto m
as:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = 0
	H = m.Env.PyObject_VectorcallMethod(m, cD, b+56, int32(-2147483646), ak)
	a = m.M
	if H == ak {
		bp = ak
		goto J
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto j
H:
	bh = 0
	cB = m.Env.PyList_Append(m, f, g)
	a = m.M
	if bh <= cB {
		goto j
	}
	bp = bh
	goto J
}
func Fn1183(m *base.Module) int32 {
	a := m.M
	var am, b, G, c, p, an, ao, ap, aq, ar, as, H, d, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, I, q, aH, aI, aJ int32
	var aK, aL, aM, J, j, aN, aO, aP, aQ, aR, aS, aT, K, x, aU, aV int32
	var aW, aX, aY, L, r, aZ, a0, a1, a2, a3, a4, N, s, a5, a6, a7 int32
	var a8, a9, ba, O, k, bb, bc, bd, be, bf, bg, bh, P, e, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, Q, l, bu, bv, bw, bx int32
	var by, bz, bA, R, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ, S, y int32
	var bK, bL, bM, bN, T, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var U, z, bY, bZ, b0, b1, b2, V, A, b3, b4, b5, b6, b7, W, B int32
	var b8, b9, ca, cb, cc, X, t, cd, ce, cf, cg, ch, Y, u, ci, cj int32
	var ck, cl, cm, cn, Z, v, co, cp, cq, cr, cs, ct, aa, C, cu, cv int32
	var cw, cx, cy, ab, h, cz, cA, cB, cC, cD, cE, cF, cG, ac, n, cH int32
	var cI, cJ, cK, cL, cM, cN, ad, i, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var ae, o, cW, cX, cY, cZ, c0, c1, c2, af, w, c3, c4, c5, c6, c7 int32
	var c8, ag, ah, ai, E, aj, F, ak, al, D int32
	var c9, da, db, dc int64
	am = m.G0
	b = am - 176
	m.G0 = b
	G = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		D = G
		goto b
	}
	p = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	H = Fn1194(m, b+108, b+112, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	I = Fn1194(m, b+104, b+112, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	J = Fn1194(m, b+100, b+112, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	K = Fn1194(m, b+96, b+112, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = K
	if K == 0 {
		goto a
	}
	x = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	L = Fn1194(m, b+92, b+112, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	N = Fn1194(m, b+88, b+112, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	O = Fn1194(m, b+84, b+112, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	P = Fn1194(m, b+80, b+112, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64]))) = P
	if P == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	Q = Fn1194(m, b+76, b+112, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = Q
	if Q == 0 {
		goto a
	}
	l = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	R = Fn1194(m, b+72, b+112, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	S = Fn1194(m, b+68, b+112, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	db = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(db, int64(32))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	T = Fn1194(m, b+64, b+112, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94]))) = T
	if T == 0 {
		goto a
	}
	f = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	U = Fn1194(m, b+60, b+112, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = U
	if U == 0 {
		goto a
	}
	z = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	V = Fn1194(m, b+56, b+112, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106]))) = V
	if V == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	W = Fn1194(m, b+52, b+112, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109]))) = W
	if W == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112])))
	X = Fn1194(m, b+48, b+112, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	dc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dc
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	Y = Fn1194(m, b+44, b+112, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	Z = Fn1194(m, b+40, b+112, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	aa = Fn1194(m, b+36, b+112, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	ab = Fn1194(m, b+32, b+112, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))) = ab
	if ab == 0 {
		goto a
	}
	h = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	ac = Fn1194(m, b+28, b+112, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136]))) = ac
	if ac == 0 {
		goto a
	}
	n = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	ad = Fn1194(m, b+24, b+112, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	ae = Fn1194(m, b+20, b+112, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144]))) = ae
	if ae == 0 {
		goto a
	}
	o = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	af = Fn1194(m, b+16, b+112, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = af
	if af == 0 {
		goto a
	}
	w = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	ag = Fn1194(m, b+12, b+112, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		D = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	E = 0
	if ai == E {
		al = E
		goto c
	}
	D = E
b:
	m.G0 = b + 176
	return D
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		D = G
		goto b
	}
	F = -1
	ak = aj + F
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		D = F
		goto b
	}
	al = F
	goto c
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bg, b, bh, C, D, N, bi, bj, k, w, bk, bl, bm, x, O int32
	var l, q, y, bn, bo, bp, P, Q, R, S, bq, T, br, E, bs, r int32
	var U, V, bt, bu, bv, W, bw, bx, f, X, by, bz, c, Y, Z, d int32
	var aa, bA, z, bB, bC, bD, ab, bE, ac, ad, bF, bG, bH, bI, ae, af int32
	var bJ, ag, ah, bK, ai, bL, aj, bM, ak, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, F, bX, al, am, bY, an, ao, bZ, b0, b1, ap, b2, aq int32
	var ar, b3, b4, as, b5, b6, b7, at, au, b8, av, b9, aw, ca, ax, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, g, ay, az, aA, G, n, aB int32
	var aC, aD, aE, j, aF, aG, aH, aI, h, cl, aJ, cm, aK, cn, co, e int32
	var aL, aM, aN, aO, aP, cp, cq, cr, cs, ct, cu, cv, o, cw, cx, s int32
	var aQ, aR, cy, cz, H, I, aS, aT, aU, aV, t, p, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, A, a5, a6, a7, a8, a9, ba, u, bb, i, B int32
	var bc, bd, v int32
	var cA int64
	var cB, cC, be, J, cD, bf, K, cE float64
	_, _, _, _, _ = bm, bp, bV, cj, ct
	L = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	bh = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	if l3 == L {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 78
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 106664
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+106044, b+48)
	a = m.M
b:
	ba = m.G1
	Fn1193(m, ba+61, 192, ba+2429)
	a = m.M
	v = 0
f:
	m.G0 = b + 112
	return v
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		v = i
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		v = i
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = i
	goto f
t:
	i = 0
	goto c
d:
	bb = m.G1
	Fn1193(m, bb+61, u, bb+2429)
	a = m.M
	goto t
M:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto u
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bq = m.G5
	if q != bq {
		goto N
	}
	T = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[156])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if r == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		h = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	h = r
v:
	cl = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[158])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aK == 0 {
		goto P
	}
	cn = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, h, aJ)
	a = m.M
	e = cn
Q:
	if e == 0 {
		A = h
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aO == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP != 0 {
		goto S
	}
R:
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = m.G1
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+71107, b)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a9 = m.G1
	Fn1193(m, a9+61, 196, a9+2429)
	a = m.M
	goto t
T:
	if k == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	q = Fn1235(m, l, 9, 0)
	a = m.M
	if q != 0 {
		goto M
	}
	u = 194
	goto d
r:
	if l2 != 1 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	l = x
	goto l
s:
	bi = m.G1
	bj = Fn1234(m, l3, l1+l2<<2, b+104, b+100, l2, C, bi+78)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj < 0 {
		goto T
	}
	if l2 != 0 {
		l = k
		goto l
	}
	if k != 0 {
		l = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w + 78
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w + 106664
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+106044, b+80)
	a = m.M
	goto b
K:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto s
N:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[38])))
	f = Fn1186(m, bx)
	a = m.M
	if f != 0 {
		goto W
	}
	u = 199
	goto d
O:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto z
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, V, bu)
	a = m.M
	if bv != 0 {
		goto X
	}
	u = 196
	goto d
z:
	W = Fn1199(m, E)
	a = m.M
	if W != 0 {
		h = W
		goto v
	}
	u = 196
	goto d
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
W:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+104, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if c != 0 {
		goto Z
	}
	aD = 201
aa:
	aE = m.G1
	Fn1193(m, aE+61, aD, aE+2429)
	a = m.M
	j = 0
g:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if c == 0 {
		i = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		i = j
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = j
	goto c
Z:
	d = Fn1235(m, l, 9, 0)
	a = m.M
	if d == 0 {
		aD = 202
		goto aa
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G25
	if aa != bA {
		goto ab
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = m.G25
	if z != bB {
		goto ac
	}
	cB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.Env.PyFloat_FromDouble(m, base.F64_sub(cB, cC))
	a = m.M
	g = bC
a:
	if g != 0 {
		n = g
		goto e
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aA = m.G1
	Fn1193(m, aA+61, 202, aA+2429)
	a = m.M
	j = 0
	goto g
e:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		j = n
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		j = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = n
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	n = c
	goto e
ab:
	bW = m.G27
	if aa != bW {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G27
	if F != bX {
		goto ae
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(al) {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(am) {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bY * (1 - am&3)
	if an != 0 {
		goto ag
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ao {
		n = c
		goto e
	}
	G = ao
	goto m
ac:
	bD = m.G27
	if z != bD {
		goto ah
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = bE * (1 - ab&3)
	if ac != 0 {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad < 1073741824 {
		G = ad
		goto m
	}
	n = c
	goto e
ah:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bH&1 == 0 {
		goto n
	}
	bI = m.G25
	ae = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto n
	}
	bJ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = bJ
	goto a
o:
	cD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_sub(cD, J))
	a = m.M
	g = bG
	goto a
ai:
	be = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(be, float64(-1)) != 0 {
		J = be
		goto o
	}
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		goto h
	}
	J = float64(-1)
	goto o
aj:
	J = base.F64_convert_i32_s(ac)
	goto o
n:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if ag == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto i
	}
	bK = m.G39
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if bK != ai {
		g = ai
		goto a
	}
	bL = m.G39
	aj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aj {
		goto i
	}
	bM = m.G39
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak
	if ak != 0 {
		goto i
	}
	bN = m.G39
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 104
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+106444, b+16)
	a = m.M
	goto h
ad:
	ck = m.Env.PyNumber_Subtract(m, c, d)
	a = m.M
	g = ck
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if at == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto j
	}
	b8 = m.G39
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b8 != av {
		g = av
		goto a
	}
	b9 = m.G39
	aw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aw {
		goto j
	}
	ca = m.G39
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ax
	if ax != 0 {
		goto j
	}
	cb = m.G39
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 45
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 104
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, cg+106444, b+32)
	a = m.M
	goto h
ae:
	b4 = m.G25
	if F != b4 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(as) {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.F64_convert_i32_s(b5 * (1 - as&3))
E:
	cE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_sub(K, cE))
	a = m.M
	g = b7
	goto a
D:
	b2 = m.G27
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aq == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto p
	}
	b3 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = b3
	goto a
af:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b1&1 == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap < 1073741824 {
		G = ap
		goto m
	}
	n = c
	goto e
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.Env.PyLong_FromSsize_t(m, bZ*(1-al&3)-an)
	a = m.M
	g = b0
	goto a
ak:
	bf = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bf, float64(-1)) != 0 {
		K = bf
		goto E
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		goto h
	}
	K = float64(-1)
	goto E
P:
	co = m.Env.PyObject_GetAttr(m, h, aJ)
	a = m.M
	e = co
	goto Q
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if e == 0 {
		goto k
	}
	goto y
S:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[159])))
	o = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	if o == 0 {
		goto y
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[160])))
	s = m.Env.PyNumber_Add(m, o, cx)
	a = m.M
	if s == 0 {
		A = o
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto G
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G32
	if cy == cz {
		goto al
	}
	t = e
	p = 0
	aW = b + 108
	aX = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	aY = Fn1200(m, t, aW, aX)
	a = m.M
	if p == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	if aY != 0 {
		i = aY
		goto c
	}
	u = 196
	goto d
al:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	t = H
	p = I
	aW = b + 104
	aX = 2
	goto am
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bP, b, bQ, S, T, ao, bR, bS, s, J, bT, bU, bV, K, ap int32
	var e, aq, bW, bX, t, L, bY, bZ, b0, ar, as, at, b1, b2, c, au int32
	var av, aw, ax, ay, b3, az, b4, aA, b5, b6, b7, aB, b8, aC, aD, U int32
	var aE, n, b9, V, u, ca, aF, W, aG, X, aH, cb, v, d, f, aI int32
	var aJ, cc, cd, x, aK, aL, ce, aM, aN, aO, Y, cf, cg, ch, aP, aQ int32
	var aR, aS, aT, aU, aV, ci, aW, cj, Z, aa, ab, w, o, ck, aX, cl int32
	var cm, cn, co, cp, ac, cq, aY, ad, aZ, cr, a0, ae, a1, cs, ct, af int32
	var cu, h, a2, a3, cv, a4, g, a5, i, a6, a7, a8, a9, E, ba, bb int32
	var bc, bd, j, k, l, be, bf, ag, cw, cx, cy, bg, bh, bi, bj, bk int32
	var bl, bm, N, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ah, ai, aj int32
	var bx, y, z, A, B, C, by, O, bz, bA, bB, bC, bD, bE, bF, bG int32
	var p, D, q, F, G, bH, bI, bJ, bK, cz, ak, P, H, cA, al, Q int32
	var am, bL, r, R, bM, bN, bO, I int32
	var cB int64
	_, _ = bV, b0
	an = 0
	bP = m.G0
	b = bP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bQ = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == an {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 12228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 106664
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, L+106044, b)
	a = m.M
b:
	bO = m.G1
	Fn1773(m, bO+12213, 47, bO+1457)
	a = m.M
	I = 0
f:
	m.G0 = b + 64
	return I
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		I = r
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		I = r
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		I = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	I = r
	goto f
A:
	if 1073741823 < al {
		r = Q
		goto c
	}
	bL = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bL
	if bL != 0 {
		r = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	r = Q
	goto c
g:
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	al = cA
	Q = P
	am = H
	goto A
d:
	if q == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cz = m.G1
	Fn1773(m, cz+12213, G, F)
	a = m.M
	ak = 0
	if D == ak {
		r = ak
		goto c
	}
	P = ak
	H = D
	goto g
O:
	b4 = m.G5
	if c != b4 {
		goto P
	}
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[162])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[163])))
	b7 = m.Env.PyObject_SetItem(m, e, b5, b6)
	a = m.M
	if -1 < b7 {
		goto Q
	}
	aB = m.G1
	Fn1773(m, aB+12213, 52, aB+1457)
	a = m.M
	b8 = m.G5
	P = 0
	H = b8
	goto g
B:
	b3 = m.G1
	az = 0
	p = az
	D = az
	q = ay
	F = b3 + 1457
	G = 49
	goto d
R:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
S:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[164])))
	c = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), t)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto D
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c != 0 {
		goto O
	}
	ay = 0
	goto B
T:
	if s == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
k:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	bW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bX = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[165])))
	if t != 0 {
		goto R
	}
	ay = e
	goto B
y:
	if l2 != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	e = K
	goto k
z:
	bR = m.G1
	bS = Fn1813(m, l3, l1+l2<<2, b+56, b+52, l2, S, bR+12228)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS < 0 {
		goto T
	}
	if l2 != 0 {
		e = s
		goto k
	}
	if s != 0 {
		e = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 12228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 106664
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+106044, b+32)
	a = m.M
	goto b
M:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
P:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	V = b9
X:
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	if u == 0 {
		goto Y
	}
	ca = m.G5
	if u != ca {
		goto Z
	}
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aF != 0 {
		V = aF
		goto X
	}
	W = 0
	v = W
	d = W
	f = W
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ab:
	aJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, cd, b+56, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	ce = m.G1
	if x == 0 {
		goto ac
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	aO = 0
	Y = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[162])))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[163])))
	ch = m.Env.PyObject_SetItem(m, e, cf, cg)
	a = m.M
	if aO <= ch {
		goto ad
	}
	ah = Y + 1457
	ai = 61
	aj = aO
G:
	bx = 0
	y = bx
	z = bx
	A = ah
	B = ai
	C = aj
H:
	by = *(*int32)(unsafe.Add(a, uint32(n)+92))
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = v
	if O == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if C == 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		p = y
		D = c
		q = z
		F = A
		G = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = y
	D = c
	q = z
	F = A
	G = B
	goto d
Q:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		r = aC
		goto c
	}
	U = m.G5
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	al = aE
	Q = U
	am = U
	goto A
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
ae:
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
af:
	cb = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	d = X
	f = cb
	goto aa
I:
	bw = 0
	y = bw
	z = bw
	A = ab
	B = aa
	C = Z
	goto H
a:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		P = bt
		H = c
		goto g
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	P = bv
	H = c
	goto g
o:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
ac:
	aV = 57
	ci = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+88))
	cj = m.G56
	Z = 0
	if aW != 0 {
		goto ag
	}
	ah = ci + 1457
	ai = aV
	aj = Z
	goto G
ad:
	if d == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		goto o
	}
	goto a
ag:
	if x != 0 {
		goto ah
	}
	aa = 57
ai:
	if x != 0 {
		goto aj
	}
	ab = ce + 1457
ak:
	w = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	if w == o {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	if aX&67108864 == 0 {
		goto al
	}
	cl = Fn1822(m, w, o)
	a = m.M
	af = cl
J:
	if af == 0 {
		goto I
	}
r:
	cu = m.G1
	Fn1773(m, cu+12213, aa, ab)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(n)+88))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a2
	if h != 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	j = a4
	k = a2
	l = cv
e:
	if l == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ag = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[162])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[168])))
	cy = m.Env.PyObject_SetItem(m, e, cw, cx)
	a = m.M
	if 0 <= cy {
		goto an
	}
	y = h
	z = j
	A = ag + 1457
	B = 59
	C = k
	goto H
ah:
	aa = 0
	goto ai
aj:
	ab = 0
	goto ak
al:
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+84))
	if -1 < cn {
		goto h
	}
	if -1 < aX {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if co&1073741824 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cp&64 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if ac == 0 {
		goto ao
	}
	cq = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 1 <= aY {
		goto ap
	}
	ah = cq + 1457
	ai = aV
	aj = Z
	goto G
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, w, o)
	a = m.M
	af = ct
	goto J
ao:
	ae = w
aq:
	if ae == 0 {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a1 != o {
		ae = a1
		goto aq
	}
	goto r
ap:
	ad = ac + 16
	aZ = aY
as:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cr == o {
		goto r
	}
	a0 = aZ + -1
	if a0 != 0 {
		ad = ad + 4
		aZ = a0
		goto as
	}
	goto I
ar:
	cs = m.G23
	af = base.B2i32(o == cs)
	goto J
am:
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
at:
	i = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if i == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = h
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		j = 0
		k = g
		l = E
		goto e
	}
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		j = i
		k = g
		l = E
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		j = i
		k = g
		l = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = g
	l = E
	goto e
L:
	if i != 0 {
		goto aw
	}
	j = 0
	k = g
	l = E
	goto e
an:
	if k == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	if N == 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto w
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cj, b, ck, af, ag, aI, ah, cl, cm, v, O, cn, co, cp, P int32
	var aJ, n, aK, k, Q, cq, cr, cs, aL, aM, ct, aN, cu, aO, cv, cw int32
	var e, aP, aQ, cx, cy, aR, aS, aT, R, cz, aU, ai, aj, aV, cA, ak int32
	var S, T, U, aW, V, d, y, aX, g, w, h, cB, cC, aY, cD, al int32
	var aZ, am, a0, a1, an, ao, a2, a3, cE, cF, cG, ap, a4, a5, a6, a7 int32
	var a8, a9, c, ba, bb, cH, cI, bc, bd, W, be, cJ, bf, aq, bg, bh int32
	var z, cK, cL, cM, cN, ar, bi, bj, cO, cP, cQ, X, bk, as, bl, bm int32
	var bn, at, A, B, bo, bp, f, bq, br, cR, au, x, C, bs, cS, cT int32
	var bt, bu, bv, bw, bx, i, o, by, bz, bA, bB, cU, bC, cV, bD, cW int32
	var cX, j, bE, av, bF, cY, cZ, aw, bG, ax, bH, bI, bJ, l, bK, c0 int32
	var ay, c1, az, bL, bM, Y, aA, bN, bO, bP, bQ, bR, c2, bS, bT, c3 int32
	var c4, c5, Z, bU, bV, bW, bX, aa, ab, ac, ad, bY, D, aB, aC, aD int32
	var aE, aF, aG, bZ, b0, E, F, G, H, I, J, b1, b2, p, q, r int32
	var s, t, u, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, K int32
	var cf, L, ae, cg, ch, ci, N int32
	var c6 int64
	_, _, _, _, _ = cp, cs, cN, cQ, c5
	aH = 0
	cj = m.G0
	b = cj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ck = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	if l3 == aH {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto a
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 21148
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 106664
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+106044, b+48)
	a = m.M
a:
	ci = m.G1
	Fn2591(m, ci+21126, 495, ci+2886)
	a = m.M
	N = 0
c:
	m.G0 = b + 128
	return N
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = L
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		N = L
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		N = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = L
	goto c
b:
	cf = m.G1
	Fn2591(m, cf+21126, K, cf+2886)
	a = m.M
	L = aK
	goto w
R:
	ct = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[170])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aO == 0 {
		goto S
	}
	cv = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, n, aN)
	a = m.M
	e = cv
T:
	if e != 0 {
		goto U
	}
	aP = 0
	ai = aP
	aj = aP
x:
	aV = 0
	p = 0
	q = ai
	r = 504
	s = aj
	t = aV
	u = aV
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if q == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if t == 0 {
		K = r
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		K = r
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		K = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	K = r
	goto b
V:
	if v == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
m:
	aK = 0
	k = m.Env.PyList_New(m, aK)
	a = m.M
	if k != 0 {
		goto R
	}
	K = 503
	goto b
u:
	if l2 != 1 {
		goto Q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	n = P
	goto m
v:
	ah = 0
	cl = m.G1
	cm = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, cl+21148, ah)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cm < ah {
		goto V
	}
	if l2 != 0 {
		n = v
		goto m
	}
	if v != 0 {
		n = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 21148
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 106664
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, O+106044, b+80)
	a = m.M
	goto a
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto v
S:
	cw = m.Env.PyObject_GetAttr(m, n, aN)
	a = m.M
	e = cw
	goto T
e:
	aX = 0
	g = aX
	w = V
	h = aX
Y:
	if y != 0 {
		goto Z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cB != cC {
		goto aa
	}
	if aY <= w {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cD+w<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		a1 = aZ
		an = al
		goto z
	}
	ao = al
A:
	c = ao
	ba = w + 1
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G13
	if bb == cH {
		goto ac
	}
	cI = m.G11
	if bb != cI {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc != 2 {
		z = bc
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < be {
		bf = bd
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = be + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = cJ
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bg <= 1073741823 {
		bm = W
		bn = bg
		at = aq
		goto C
	}
	A = W
	B = aq
D:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		i = A
		o = B
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp == 0 {
		bv = A
		bw = c
		bx = B
		goto E
	}
	i = A
	o = B
g:
	if g == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	cU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[171])))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bD == 0 {
		goto af
	}
	cW = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, n, bC)
	a = m.M
	j = cW
ag:
	bE = 503
	av = 0
	if j == av {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bF + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	aw = m.Env.PyObject_VectorcallMethod(m, cZ, b+112, int32(-2147483645), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto p
	}
	ax = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		bI = ax
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH
ai:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if aw == 0 {
		goto F
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bN = aw
		goto G
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 <= ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ay + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c1+ay<<2))) = l
	Y = 0
q:
	aA = 0
	if Y == aA {
		g = i
		w = ba
		h = o
		goto Y
	}
	D = i
	aB = l
	aC = aA
	aD = o
	aE = bE
	aF = av
	aG = aA
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	E = aB
	F = aC
	G = aE
	H = aF
	I = aG
	J = aD
al:
	if J == 0 {
		p = E
		q = F
		r = G
		s = d
		t = H
		u = I
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		p = E
		q = F
		r = G
		s = d
		t = H
		u = I
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		p = E
		q = F
		r = G
		s = d
		t = H
		u = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = E
	q = F
	r = G
	s = d
	t = H
	u = I
	goto d
J:
	if 1073741823 < ak {
		V = S
		d = T
		y = U
		goto e
	}
	aW = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		V = S
		d = T
		y = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = S
	d = T
	y = U
	goto e
am:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = cA
	S = -1
	T = R
	U = aU
	goto J
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G11
	if aQ == cx {
		goto an
	}
	cy = m.G13
	if aQ != cy {
		goto ao
	}
an:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ap
	}
	V = 0
	d = e
	y = 0
	goto e
ao:
	R = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if R != 0 {
		goto aq
	}
	ai = e
	aj = 0
	goto x
ap:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	ak = aS
	S = aT
	T = e
	U = aT
	goto J
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	if aU != 0 {
		goto am
	}
	ai = e
	aj = R
	goto x
r:
	bY = 504
	if g == 0 {
		E = aa
		F = ab
		G = bY
		H = ac
		I = ad
		J = h
		goto al
	}
	D = g
	aB = aa
	aC = ab
	aD = h
	aE = bY
	aF = ac
	aG = ad
	goto H
K:
	aa = bV
	ab = 0
	ac = bW
	ad = bX
	goto r
h:
	bU = 0
	aa = bU
	ab = c
	ac = bU
	ad = Z
	goto r
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	c2 = Fn2729(m)
	a = m.M
	if c2 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP
	bS = m.G1
	if x != 0 {
		goto as
	}
	bT = 29040
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + bT
	c3 = m.G34
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bS+55209, b+32)
	a = m.M
ar:
	bV = x
	bW = 0
	bX = 0
	goto K
G:
	bO = 0
	D = i
	aB = bO
	aC = bN
	aD = o
	aE = bE
	aF = av
	aG = bO
	goto H
au:
	bN = 0
	goto G
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto N
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if g == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	L = k
	goto w
Z:
	a2 = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		c = a2
		ba = w
		goto ab
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn2615(m, a3, cF)
	a = m.M
	if cG != 0 {
		goto av
	}
	ap = 0
	bV = ap
	bW = ap
	bX = ap
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto A
aa:
	if aY <= w {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+w<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto A
	}
	a1 = a0
	an = am
	goto z
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	i = bv
	o = bx
	goto g
ad:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aw
	}
	Z = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bn + 1
	A = bm
	B = at
	goto D
ax:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bk + 1
ay:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bl {
		A = X
		B = as
		goto D
	}
	bm = X
	bn = bl
	at = as
	goto C
B:
	if z < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cK = m.G1
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, cK+106128, b)
	a = m.M
	Z = 0
	goto h
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh == 2 {
		goto ax
	}
	z = bh
	goto B
az:
	ar = 0
	if z < ar {
		Z = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	bi = m.G1
	if z == 1 {
		goto aA
	}
	bj = 29040
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cO = m.G34
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, bi+55209, b+16)
	a = m.M
	Z = ar
	goto h
aA:
	bj = 106664
	goto aB
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	x = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		bP = 0
		goto L
	}
	C = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		bP = 1
		goto L
	}
	bs = 0
	cS = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cT = Fn2728(m, cS, 2)
	a = m.M
	if !(bs <= cT) {
		aa = x
		ab = bs
		ac = f
		ad = C
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		i = x
		o = C
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		i = x
		o = C
		goto g
	}
	bv = x
	bw = f
	bx = C
	goto E
af:
	cX = m.Env.PyObject_GetAttr(m, n, bC)
	a = m.M
	j = cX
	goto ag
F:
	goto au
ak:
	az = m.Env.PyList_Append(m, k, l)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		Y = az
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		Y = az
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	Y = az
	goto q
as:
	bT = 106664
	goto at
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bU, b, e, U, V, al, W, am, bV, bW, an, bX, p, ao, q int32
	var ap, bY, aq, bZ, ar, r, as, b0, at, b1, au, s, av, b2, aw, b3 int32
	var ax, t, ay, b4, az, b5, aA, u, aB, b6, aC, b7, aD, v, aE, b8 int32
	var aF, b9, aG, w, ca, X, cb, Y, aH, Z, aI, aJ, cc, x, aK, aa int32
	var aL, cd, aM, ce, aN, ab, aO, cf, aP, cg, aQ, ac, aR, ch, aS, ci int32
	var aT, ad, aU, cj, aV, ck, aW, ae, aX, cl, aY, cm, aZ, af, a0, cn int32
	var a1, co, a2, y, cp, cq, cr, f, g, h, i, j, k, l, cs, a3 int32
	var ct, ag, cu, a4, cv, cw, c, ah, a5, ai, cx, d, a6, cy, cz, a7 int32
	var a8, a9, ba, bb, bc, bd, aj, be, bf, bg, bh, n, z, bi, bj, A int32
	var bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, F, bu int32
	var bv, G, bw, bx, H, by, bz, bA, I, cA, cB, cC, J, bB, bC, K int32
	var bD, bE, L, bF, bG, N, bH, bI, O, bJ, bK, P, bL, bM, Q, bN int32
	var bO, R, bP, bQ, S, bR, bS, bT, o int32
	var T, cD, cE, cF, cG, cH int64
	_, _ = cr, cC
	ak = 0
	bU = m.G0
	b = bU - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	e = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == ak {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 59261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29040
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, y+106044, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if N == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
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
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if S == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	bT = m.G1
	Fn3552(m, bT+59231, 193, bT+3459)
	a = m.M
	o = 0
d:
	m.G0 = b + 160
	return o
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 59261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29040
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+106044, b+32)
	a = m.M
	goto e
b:
	cs = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[179])))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a4 == 0 {
		goto E
	}
	cv = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, ag, a3)
	a = m.M
	c = cv
F:
	if c == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		ai = ah
		goto G
	}
	a5 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ai = a5
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cx = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[180])))
	if d == 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
I:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[181])))
	a7 = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), d)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if a7 == 0 {
		goto a
	}
	n = a7
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if E == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if F == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto t
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if G == 0 {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	H = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if H == 0 {
		o = n
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		o = n
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = n
	goto d
v:
	if l2 != 2 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ != 0 {
		aa = aJ
		goto M
	}
	cc = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[178])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	aa = x
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aL != 0 {
		ab = aL
		goto O
	}
	cd = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aM {
		goto P
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aM + 1
P:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	ab = aN
O:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO != 0 {
		ac = aO
		goto Q
	}
	cf = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aP {
		goto R
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aP + 1
R:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	ac = aQ
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aR != 0 {
		ad = aR
		goto S
	}
	ch = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aS {
		goto T
	}
	ci = m.G26
	*(*int32)(unsafe.Add(a, uint32(ci))) = aS + 1
T:
	aT = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	ad = aT
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU != 0 {
		ae = aU
		goto U
	}
	cj = m.G14
	aV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aV {
		goto V
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV + 1
V:
	aW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	ae = aW
U:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX != 0 {
		af = aX
		goto W
	}
	cl = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aY {
		goto X
	}
	cm = m.G14
	*(*int32)(unsafe.Add(a, uint32(cm))) = aY + 1
X:
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	af = aZ
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a0 != 0 {
		f = ab
		g = aa
		h = ac
		i = ad
		j = ae
		k = af
		l = a0
		goto b
	}
	cn = m.G14
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a1 {
		goto Y
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = a1 + 1
Y:
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	f = ab
	g = aa
	h = ac
	i = ad
	j = ae
	k = af
	l = a2
	goto b
w:
	bV = m.G1
	bW = Fn3650(m, l3, l1+l2<<2, b+64, b+112, l2, U, bV+59261)
	a = m.M
	if bW < 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an != 0 {
		q = an
		goto Z
	}
	bX = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[178])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	q = p
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap != 0 {
		r = ap
		goto ab
	}
	bY = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aq {
		goto ac
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	r = ar
ab:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as != 0 {
		s = as
		goto ad
	}
	b0 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto ae
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
ae:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	s = au
ad:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		t = av
		goto af
	}
	b2 = m.G26
	aw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aw {
		goto ag
	}
	b3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b3))) = aw + 1
ag:
	ax = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	t = ax
af:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		u = ay
		goto ah
	}
	b4 = m.G14
	az = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < az {
		goto ai
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = az + 1
ai:
	aA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	u = aA
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aB != 0 {
		v = aB
		goto aj
	}
	b6 = m.G14
	aC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aC {
		goto ak
	}
	b7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC + 1
ak:
	aD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	v = aD
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE != 0 {
		w = aE
		goto al
	}
	b8 = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aF {
		goto am
	}
	b9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b9))) = aF + 1
am:
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aG
	w = aG
al:
	if 1 < uint32(l2) {
		f = r
		g = q
		h = s
		i = t
		j = u
		k = v
		l = w
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if ca == 0 {
		bA = l2
		goto y
	}
	X = l2 + 1
	if X == 2 {
		f = r
		g = q
		h = s
		i = t
		j = u
		k = v
		l = w
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+112+X<<2)))
	if cb == 0 {
		bA = X
		goto y
	}
	f = r
	g = q
	h = s
	i = t
	j = u
	k = v
	l = w
	goto b
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	goto w
C:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	goto x
E:
	cw = m.Env.PyObject_GetAttr(m, ag, a3)
	a = m.M
	c = cw
	goto F
a:
	bh = m.G1
	Fn3552(m, bh+59231, 207, bh+3459)
	a = m.M
	n = 0
	goto J
H:
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		bf = aj
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto a
	}
	bf = be
ap:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5706(m *base.Module) int32 {
	a := m.M
	var S, b, u, f, o, T, U, V, W, X, v, p, Y, Z, aa, ab int32
	var ac, w, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, x, ao int32
	var ap, aq, ar, y, h, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, z, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, A int32
	var i, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, B, l, bi int32
	var bj, bk, bl, bm, bn, bo, C, n, bp, bq, br, bs, bt, bu, D, k int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, E, c, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl, cm, cn, co, cp, G, H, cq, cr int32
	var cs, ct, I, q, cu, cv, cw, cx, cy, J, j, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, K, d, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, L int32
	var N, O, s, P, t, Q, R, r int32
	var dn, do int64
	S = m.G0
	b = S - 288
	m.G0 = b
	u = -1
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		r = u
		goto b
	}
	o = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	v = Fn5721(m, b+60, b+64, V, W, X, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187]))) = v
	if v == 0 {
		goto a
	}
	p = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	w = Fn5721(m, b+56, b+64, aa, ab, ac, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	y = Fn5721(m, b+52, b+64, ap, aq, ar, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	z = Fn5721(m, b+48, b+64, aF, aG, aH, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	A = Fn5721(m, b+44, b+64, a4, a3, a2, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	dn = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	B = Fn5721(m, b+40, b+64, bf, bg, bh, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	C = Fn5721(m, b+36, b+64, bm, bn, bo, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[261])))
	D = Fn5721(m, b+32, b+64, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	E = Fn5721(m, b+28, b+64, bD, bE, bF, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[272]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	do = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = do
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ci
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct
	I = Fn5721(m, b+24, b+64, cs, cr, cq, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[184])))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[313])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[314])))
	J = Fn5721(m, b+20, b+64, cw, cx, cy, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[315]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[325])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	K = Fn5721(m, b+16, b+64, cJ, cK, cL, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[327]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	L = Fn5721(m, b+12, b+64, dl, dk, dj, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[352]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		r = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	s = 0
	if O == s {
		R = s
		goto c
	}
	r = s
b:
	m.G0 = b + 288
	return r
c:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		r = u
		goto b
	}
	t = -1
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		r = t
		goto b
	}
	R = t
	goto c
}
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, u, bL, K, L, ak, N, al, O, am, P, an, Q, ao, R int32
	var ap, S, bM, bN, aq, bO, ar, bP, as, n, at, bQ, au, bR, av, o int32
	var aw, bS, ax, bT, ay, p, bU, T, bV, U, bW, i, v, az, aA, w int32
	var aB, aC, aD, x, aE, V, W, X, Y, aF, Z, aG, aa, aH, bX, aI int32
	var bY, aJ, ab, bZ, aK, b0, aL, ac, b1, aM, b2, aN, q, b3, aO, aP int32
	var b4, b5, b6, e, j, k, r, s, d, f, b7, b8, b9, aQ, aR, aS int32
	var y, ad, ca, cb, cc, aT, aU, cd, ce, c, aV, aW, ae, aX, af, cf int32
	var g, aY, cg, ch, z, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, ci int32
	var cj, A, a9, ba, bb, bc, bd, be, bf, bg, ag, bh, bi, bj, bk, ah int32
	var l, bl, bm, h, bn, bo, bp, bq, br, bs, B, bt, bu, C, bv, bw int32
	var ai, D, ck, cl, cm, E, bx, by, F, bz, bA, G, bB, bC, H, bD int32
	var bE, I, bF, bG, J, bH, bI, bJ, t int32
	var aj, cn, co, cp int64
	_, _, _ = b3, b6, cm
	bK = m.G0
	b = bK - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	u = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto v
	case 5:
		goto w
	case 6:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 61991
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	b3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto L
	}
	aO = q + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 3 {
		goto N
	}
	aP = 6
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, q+106044, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bJ = m.G1
	Fn6255(m, bJ+61965, 3063, bJ+2714)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 61991
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29040
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, D+106044, b+32)
	a = m.M
	goto e
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto P
	}
	b7 = m.G1
	b8 = m.G6
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+52746)
	a = m.M
b:
	bk = m.G1
	Fn6255(m, bk+61965, 3071, bk+2714)
	a = m.M
	ah = 0
	if d == ah {
		h = ah
		goto l
	}
	l = ah
m:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		h = l
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		h = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
l:
	if s == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		t = h
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		t = h
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		t = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = h
	goto d
q:
	i = 0
	switch l2 + -3 {
	case 0:
		V = i
		W = i
		X = i
		goto y
	case 1:
		aC = i
		aD = i
		goto z
	case 2:
		aA = i
		goto A
	case 3:
		goto Q
	default:
		goto K
	}
r:
	S = 0
	bM = m.G1
	bN = Fn6687(m, l3, l1+l2<<2, b+64, S, b+96, l2, K, bM+61991, S)
	a = m.M
	if bN < S {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq != 0 {
		n = aq
		goto R
	}
	bO = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ar {
		goto S
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ar + 1
S:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	n = as
R:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		o = at
		goto T
	}
	bQ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < au {
		goto U
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = au + 1
U:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	o = av
T:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		p = aw
		goto V
	}
	bS = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto W
	}
	bT = m.G26
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
W:
	ay = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	p = ay
V:
	if 2 < uint32(l2) {
		e = n
		j = o
		k = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU != 0 {
		goto X
	}
	ai = l2
	goto k
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto v
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	goto w
X:
	T = l2 + 1
	if T == 3 {
		e = n
		j = o
		k = p
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bV == 0 {
		ai = T
		goto k
	}
	U = l2 + 2
	if U == 3 {
		e = n
		j = o
		k = p
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bW == 0 {
		ai = U
		goto k
	}
	e = n
	j = o
	k = p
	goto a
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if V != 0 {
		ab = V
		goto ah
	}
	bX = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aI {
		goto ai
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aI + 1
ai:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	ab = aJ
ah:
	if W != 0 {
		ac = W
		goto aj
	}
	bZ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aK {
		goto ak
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aK + 1
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	ac = aL
aj:
	if X != 0 {
		e = ab
		j = ac
		k = X
		goto a
	}
	b1 = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aM {
		goto al
	}
	b2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
al:
	aN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	e = ab
	j = ac
	k = aN
	goto a
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	V = x
	W = aC
	X = aD
	goto y
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aC = w
	aD = aA
	goto z
Q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	aA = v
	goto A
L:
	aO = q + 8377
	goto M
N:
	aP = 3
	goto O
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aR = b + 68
	aS = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[357])))
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[358])))
	if ad != ca {
		goto aq
	}
	aT = 24
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(y+aT)))
	if aU == 0 {
		goto B
	}
	cd = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aR, -2147483646, 0)
	a = m.M
	c = cd
as:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if c == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		af = ae
		goto at
	}
	aX = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	af = aX
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cf = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[359])))
	if g == 0 {
		goto au
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
av:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[360])))
	z = m.Env.PyObject_VectorcallMethod(m, ch, b+64, int32(-2147483645), g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if z == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aw:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	A = m.Env.PyObject_VectorcallMethod(m, cj, b+64, int32(-2147483647), a8)
	a = m.M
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
	if A != 0 {
		goto ax
	}
	bb = m.G1
	Fn6255(m, bb+61965, 3078, bb+2714)
	a = m.M
	l = 0
	goto m
B:
	ce = m.Env.PyObject_VectorcallDict(m, y, aR, int32(-2147483646), int32(0))
	a = m.M
	c = ce
	goto as
aq:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cb&8 == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aT = cc
	goto ar
au:
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		bi = ag
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh
ay:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		l = be
		goto m
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	l = bg
	goto m
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bH, b, L, N, O, aa, bI, bJ, ab, bK, ac, bL, ad, P, ae int32
	var bM, af, bN, ag, Q, ah, bO, ai, bP, aj, R, ak, bQ, al, bR, am int32
	var S, bS, t, bT, bU, bV, u, an, ao, T, ap, bW, n, bX, aq, bY int32
	var ar, bZ, b0, b1, as, b2, at, U, V, e, v, w, au, c, b3, W int32
	var b4, q, av, x, b5, b6, b7, y, aw, ax, z, ay, az, A, aA, aB int32
	var B, aC, aD, aE, aF, b8, b9, ca, aG, i, cb, cc, X, Y, aH, aI int32
	var aJ, aK, o, g, aL, aM, aN, cd, k, aO, l, aP, aQ, aR, aS, aT int32
	var aU, ce, aV, cf, aW, cg, ch, aX, aY, aZ, ci, cj, ck, cl, a0, a1 int32
	var a2, a3, a4, cm, a5, cn, a6, co, cp, j, cq, a7, cr, a8, cs, ct int32
	var h, a9, ba, r, f, cu, bb, cv, bc, cw, cx, bd, be, bf, cy, bg int32
	var cz, bh, cA, cB, bi, cC, bj, cD, bk, cE, cF, bl, bm, bn, bo, C int32
	var D, bp, bq, E, F, br, bs, bt, bu, d, bv, p, G, bw, bx, H int32
	var by, bz, I, bA, bB, J, bC, bD, K, bE, bF, s int32
	var bG, cG, cH, cI int64
	_, _ = bV, b7
	Z = 0
	bH = m.G0
	b = bH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	L = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == Z {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 106664
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, x+106044, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aE = m.G1
	Fn7155(m, aE+86360, 142, aE+2472)
	a = m.M
	s = 0
d:
	m.G0 = b + 128
	return s
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		s = p
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		s = p
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		s = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	s = p
	goto d
a:
	bv = m.G1
	Fn7155(m, bv+86360, d, bv+2472)
	a = m.M
	p = 0
	goto j
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G32
	if cb == cc {
		goto J
	}
	o = i
	g = 0
	aL = b + 68
	aM = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aN = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[366])))
	if k == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
M:
	l = m.Env.PyObject_Vectorcall(m, o, aL, aM, k)
	a = m.M
	if g == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if l != 0 {
		goto N
	}
	d = 194
	goto a
O:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto w
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aF, b9)
	a = m.M
	if ca != 0 {
		goto P
	}
	d = 194
	goto a
q:
	au = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[367])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[368])))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b3, W, b4)
	a = m.M
	if q == 0 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		i = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
	i = q
	goto o
s:
	if l2 != 1 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	bW = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bW)))
	if n < 1073741824 {
		goto R
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
S:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
x:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	b1 = m.G26
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < as {
		goto T
	}
	b2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b2))) = as + 1
T:
	at = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	U = m.G5
	V = U
	e = U
	v = U
	w = at
	goto q
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
t:
	bI = m.G1
	bJ = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, N, bI+86521)
	a = m.M
	if bJ < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab != 0 {
		P = ab
		goto U
	}
	bK = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ac {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac + 1
V:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	P = ad
U:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae != 0 {
		Q = ae
		goto W
	}
	bM = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < af {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = af + 1
X:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	Q = ag
W:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		R = ah
		goto Y
	}
	bO = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ai {
		goto Z
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai + 1
Z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	R = aj
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		S = ak
		goto aa
	}
	bQ = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < al {
		goto ab
	}
	bR = m.G26
	*(*int32)(unsafe.Add(a, uint32(bR))) = al + 1
ab:
	am = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	S = am
aa:
	if l2 != 0 {
		V = R
		e = P
		v = Q
		w = S
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bS != 0 {
		V = R
		e = P
		v = Q
		w = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106664
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, t+106044, b+32)
	a = m.M
	goto e
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto t
ad:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if 1073741821 < n {
		goto x
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n + 3
	goto x
R:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if n != 1073741823 {
		goto ad
	}
	goto S
w:
	aG = Fn7158(m, W)
	a = m.M
	if aG != 0 {
		i = aG
		goto o
	}
	d = 194
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
J:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aI + 1
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	o = X
	g = Y
	aL = b + 64
	aM = 1
	goto K
z:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	d = bt
	goto a
A:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		d = E
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		d = E
		goto a
	}
	bt = E
	bu = F
	goto z
B:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		d = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		d = C
		goto a
	}
	bt = C
	bu = D
	goto z
C:
	if a3 == 0 {
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a4 + 1
	f = e
b:
	cu = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[369])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if bc == 0 {
		goto ah
	}
	cw = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, f)
	a = m.M
	bd = cw
ai:
	if 0 <= bd {
		goto aj
	}
	E = 195
	F = f
	goto A
L:
	if g == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	C = 194
	D = o
	goto B
N:
	ce = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[370])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aW == 0 {
		goto ak
	}
	cg = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, l)
	a = m.M
	aX = cg
al:
	if 0 <= aX {
		goto am
	}
	E = 194
	F = l
	goto A
ak:
	ch = m.Env.PyObject_SetAttr(m, c, aV, l)
	a = m.M
	aX = ch
	goto al
am:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ci = m.G26
	if e == ci {
		goto E
	}
	cj = m.G14
	if e == cj {
		goto E
	}
	ck = m.G5
	if e != ck {
		goto an
	}
E:
	cl = m.G26
	a3 = base.B2i32(e == cl)
	goto C
an:
	a0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a0 {
		a3 = a0
		goto C
	}
	d = 195
	goto a
ag:
	cm = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[371])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a6 == 0 {
		goto ao
	}
	co = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = co
ap:
	if j != 0 {
		goto aq
	}
	d = 195
	goto a
ao:
	cp = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = cp
	goto ap
aq:
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[372])))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a8 == 0 {
		goto ar
	}
	cs = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, j, a7)
	a = m.M
	h = cs
as:
	if h != 0 {
		goto at
	}
	C = 195
	D = j
	goto B
ar:
	ct = m.Env.PyObject_GetAttr(m, j, a7)
	a = m.M
	h = ct
	goto as
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = h
	goto b
ah:
	cx = m.Env.PyObject_SetAttr(m, c, bb, f)
	a = m.M
	bd = cx
	goto ai
aj:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cy = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[373])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bh == 0 {
		goto au
	}
	cA = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, v)
	a = m.M
	bi = cA
av:
	if 0 <= bi {
		goto aw
	}
	d = 196
	goto a
au:
	cB = m.Env.PyObject_SetAttr(m, c, bg, v)
	a = m.M
	bi = cB
	goto av
aw:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[374])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+76))
	if bk == 0 {
		goto ax
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, w)
	a = m.M
	bl = cE
ay:
	if 0 <= bl {
		goto az
	}
	d = 197
	goto a
ax:
	cF = m.Env.PyObject_SetAttr(m, c, bj, w)
	a = m.M
	bl = cF
	goto ay
az:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		p = bm
		goto j
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	p = bo
	goto j
}
func Fn7282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bG, b, P, Q, R, ab, bH, bI, ac, bJ, ad, bK, ae, S, af int32
	var bL, ag, bM, ah, T, ai, bN, aj, bO, ak, U, al, bP, am, bQ, an int32
	var V, bR, w, bS, bT, bU, x, ao, ap, W, aq, bV, n, bW, ar, bX int32
	var as, bY, bZ, b0, at, b1, au, X, y, d, z, A, av, c, b2, Y int32
	var b3, p, aw, B, b4, b5, b6, C, ax, ay, D, az, aA, E, aB, aC int32
	var F, aD, aE, aF, aG, b7, b8, b9, aH, g, ca, cb, G, j, aI, aJ int32
	var aK, aL, cc, aM, Z, cd, aN, k, q, r, aO, aP, aQ, l, aR, aS int32
	var aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, aZ, a0, a1, ci, cj, ck int32
	var cl, a2, a3, a4, a5, a6, cm, a7, cn, a8, co, cp, i, cq, a9, cr int32
	var ba, cs, ct, h, bb, bc, s, e, cu, bd, cv, be, cw, cx, bf, bg int32
	var bh, cy, bi, cz, bj, cA, cB, bk, bl, bm, bn, t, u, bo, bp, H int32
	var I, bq, br, bs, bt, f, bu, o, J, bv, bw, K, bx, by, L, bz int32
	var bA, N, bB, bC, O, bD, bE, v int32
	var bF, cC, cD, cE int64
	_, _ = bU, b6
	aa = 0
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	P = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	if l3 == aa {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 106664
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+106044, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aF = m.G1
	Fn7155(m, aF+84002, 256, aF+2472)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		v = o
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		v = o
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		v = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	v = o
	goto d
a:
	bu = m.G1
	Fn7155(m, bu+84002, f, bu+2472)
	a = m.M
	o = 0
	goto j
o:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cb = m.G32
	if ca != cb {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
L:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[378])))
	if aM == 0 {
		goto M
	}
	k = aM
	q = G
	r = j
	aO = b + 64
	aP = 1
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
O:
	l = m.Env.PyObject_Vectorcall(m, q, aO, aP, k)
	a = m.M
	if r == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if l != 0 {
		goto P
	}
	f = 301
	goto a
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	b7 = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aG, b8)
	a = m.M
	if b9 != 0 {
		goto R
	}
	f = 301
	goto a
q:
	av = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[367])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[379])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if p == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		g = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
	g = p
	goto o
s:
	if l2 != 1 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bV = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	if n < 1073741824 {
		goto T
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
U:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
y:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	b0 = m.G26
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto V
	}
	b1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
V:
	au = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	X = m.G5
	y = X
	d = X
	z = X
	A = au
	goto q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
t:
	bH = m.G1
	bI = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bH+86521)
	a = m.M
	if bI < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac != 0 {
		S = ac
		goto W
	}
	bJ = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ad {
		goto X
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	S = ae
W:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af != 0 {
		T = af
		goto Y
	}
	bL = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ag {
		goto Z
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ag + 1
Z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	T = ah
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		U = ai
		goto aa
	}
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto ab
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
ab:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	U = ak
aa:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		V = al
		goto ac
	}
	bP = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < am {
		goto ad
	}
	bQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am + 1
ad:
	an = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	V = an
ac:
	if l2 != 0 {
		y = S
		d = T
		z = U
		A = V
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR != 0 {
		y = S
		d = T
		z = U
		A = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106664
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, w+106044, b+32)
	a = m.M
	goto e
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto t
af:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	if 1073741821 < n {
		goto y
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = n + 3
	goto y
T:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	if n != 1073741823 {
		goto af
	}
	goto U
x:
	aH = Fn7158(m, Y)
	a = m.M
	if aH != 0 {
		g = aH
		goto o
	}
	f = 301
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
z:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	f = bs
	goto a
A:
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		f = H
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		f = H
		goto a
	}
	bs = H
	bt = I
	goto z
r:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		f = t
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		f = t
		goto a
	}
	bs = t
	bt = u
	goto z
B:
	if a5 == 0 {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
	e = d
b:
	cu = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[369])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if be == 0 {
		goto ah
	}
	cw = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, e)
	a = m.M
	bf = cw
ai:
	if 0 <= bf {
		goto aj
	}
	H = 302
	I = e
	goto A
ak:
	t = 301
	u = g
	goto r
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	t = 301
	u = G
	goto r
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cd = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[378])))
	if aN == Z {
		goto ak
	}
	k = aN
	q = g
	r = Z
	aO = b + 68
	aP = -2147483648
	goto N
P:
	ce = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[370])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aY == 0 {
		goto al
	}
	cg = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cg
am:
	if 0 <= aZ {
		goto an
	}
	H = 301
	I = l
	goto A
al:
	ch = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = ch
	goto am
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ci = m.G26
	if d == ci {
		goto E
	}
	cj = m.G14
	if d == cj {
		goto E
	}
	ck = m.G5
	if d != ck {
		goto ao
	}
E:
	cl = m.G26
	a5 = base.B2i32(d == cl)
	goto B
ao:
	a2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a2 {
		a5 = a2
		goto B
	}
	f = 302
	goto a
ag:
	cm = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[371])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a8 == 0 {
		goto ap
	}
	co = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	i = co
aq:
	if i != 0 {
		goto ar
	}
	f = 302
	goto a
ap:
	cp = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	i = cp
	goto aq
ar:
	cq = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[372])))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if ba == 0 {
		goto as
	}
	cs = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, i, a9)
	a = m.M
	h = cs
at:
	if h != 0 {
		goto au
	}
	t = 302
	u = i
	goto r
as:
	ct = m.Env.PyObject_GetAttr(m, i, a9)
	a = m.M
	h = ct
	goto at
au:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	if s == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
ah:
	cx = m.Env.PyObject_SetAttr(m, c, bd, e)
	a = m.M
	bf = cx
	goto ai
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cy = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[374])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bj == 0 {
		goto av
	}
	cA = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, A)
	a = m.M
	bk = cA
aw:
	if 0 <= bk {
		goto ax
	}
	f = 303
	goto a
av:
	cB = m.Env.PyObject_SetAttr(m, c, bi, A)
	a = m.M
	bk = cB
	goto aw
ax:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		o = bl
		goto j
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	o = bn
	goto j
}
func Fn7423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, bL, b, u, O, P, ao, Q, ap, R, aq, S, ar, T, as, U int32
	var at, V, au, bM, bN, av, bO, v, aw, i, ax, bP, ay, bQ, az, j int32
	var aA, bR, aB, bS, aC, k, bT, W, bU, X, bV, Y, bW, Z, w, aD int32
	var aE, x, aF, aG, aH, y, aI, aa, ab, ac, ad, aJ, ae, aK, af, aL int32
	var ag, aM, bX, z, aN, ah, bY, aO, bZ, aP, ai, b0, aQ, b1, aR, o int32
	var b2, aS, aT, b3, b4, b5, e, d, f, p, q, r, s, g, b6, b7 int32
	var b8, aU, aV, aW, A, aj, b9, ca, cb, aX, aY, cc, cd, c, aZ, a0 int32
	var ak, a1, al, ce, h, a2, cf, cg, B, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, am, be, bf, bg, bh, l, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, C, bs, bt, D, bu, bv, E, F, ch, ci, cj, G int32
	var bw, bx, H, by, bz, I, bA, bB, J, bC, bD, K, bE, bF, L, bG int32
	var bH, N, bI, bJ, bK, t int32
	var an, ck, cl, cm, cn int64
	_, _, _ = b2, b5, cj
	n = 0
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	u = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == n {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto y
	case 7:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	b2 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto M
	}
	aS = o + 7696
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 4 {
		goto O
	}
	aT = 7
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, o+106044, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bK = m.G1
	Fn7312(m, bK+82886, 226, bK+3488)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, F+106044, b+32)
	a = m.M
	goto f
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto Q
	}
	b6 = m.G1
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+52746)
	a = m.M
b:
	bh = m.G1
	Fn7312(m, bh+82886, 320, bh+3488)
	a = m.M
	l = 0
z:
	if s == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if D == 0 {
		t = l
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		t = l
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		t = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = l
	goto d
r:
	Z = 0
	switch l2 + -4 {
	case 0:
		aa = n
		ab = Z
		ac = Z
		goto B
	case 1:
		aG = Z
		aH = n
		goto C
	case 2:
		aE = n
		goto D
	case 3:
		goto R
	default:
		goto L
	}
s:
	bM = m.G1
	bN = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, O, bM+86521)
	a = m.M
	if bN < 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		i = av
		goto S
	}
	bO = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[384])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	i = v
S:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax != 0 {
		j = ax
		goto U
	}
	bP = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ay {
		goto V
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay + 1
V:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	j = az
U:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA != 0 {
		k = aA
		goto W
	}
	bR = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aB {
		goto X
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aB + 1
X:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	k = aC
W:
	if 3 < uint32(l2) {
		e = k
		d = i
		f = j
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT != 0 {
		goto Y
	}
	E = l2
	goto e
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	goto s
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto t
v:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto u
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto v
x:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto w
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto x
K:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto y
Y:
	W = l2 + 1
	if W == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bU == 0 {
		E = W
		goto e
	}
	X = l2 + 2
	if X == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+X<<2)))
	if bV == 0 {
		E = X
		goto e
	}
	Y = l2 + 3
	if Y == 4 {
		e = k
		d = i
		f = j
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bW == 0 {
		E = Y
		goto e
	}
	e = k
	d = i
	f = j
	goto a
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ab != 0 {
		ah = ab
		goto ak
	}
	bX = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[384])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aN + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	ah = z
ak:
	if ac != 0 {
		ai = ac
		goto am
	}
	bY = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aO {
		goto an
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aO + 1
an:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	ai = aP
am:
	if aa != 0 {
		e = aa
		d = ah
		f = ai
		goto a
	}
	b0 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aQ {
		goto ao
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	e = aR
	d = ah
	f = ai
	goto a
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aa = aH
	ab = y
	ac = aG
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	aG = x
	aH = aE
	goto C
R:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	aE = w
	goto D
M:
	aS = o + 8377
	goto N
O:
	aT = 4
	goto P
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aV = b + 68
	aW = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[385])))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[386])))
	if aj != b9 {
		goto at
	}
	aX = 24
au:
	aY = *(*int32)(unsafe.Add(a, uint32(A+aX)))
	if aY == 0 {
		goto E
	}
	cc = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aV, -2147483646, 0)
	a = m.M
	c = cc
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if c == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		al = ak
		goto aw
	}
	a1 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	al = a1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[387])))
	if h == 0 {
		goto ax
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a2 + 1
ay:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[388])))
	B = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483647), h)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if B == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		l = bb
		goto z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	l = bd
	goto z
E:
	cd = m.Env.PyObject_VectorcallDict(m, A, aV, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto av
at:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if ca&8 == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aX = cb
	goto au
ax:
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		bf = am
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto b
	}
	bf = be
az:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, b, D, T, bB, bC, bD, U, V, s, W, c, E, X, bE, bF int32
	var bG, Y, bH, e, bI, bJ, bK, I, J, Z, aa, ab, ac, B, ad, t int32
	var ae, bL, u, af, ag, ah, ai, F, aj, bM, bN, bO, ak, bP, f, bQ int32
	var bR, bS, K, L, al, am, an, ao, C, v, ap, aq, bT, d, ar, as int32
	var at, au, av, aw, bU, bV, bW, g, ax, bX, bY, bZ, ay, b0, b1, w int32
	var N, az, aA, aB, aC, b2, b3, b4, aD, b5, aE, aF, h, aG, b6, b7 int32
	var b8, aH, b9, ca, x, O, aI, aJ, aK, cb, cc, cd, ce, cf, cg, ch int32
	var ci, aL, cj, ck, cl, P, aM, aN, aO, aP, aQ, aR, cm, cn, co, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, cp, y, Q, G, a0, a1, cq, a2, cr int32
	var cs, ct, i, R, cu, a3, cv, cw, a4, cx, cy, cz, cA, a5, l, a6 int32
	var a7, a8, a9, S, ba, cB, cC, cD, cE, cF, cG, cH, cI, bb, bc, bd int32
	var be, bf, bg, bh, z, A, bi, n, H, bj, bk, bl, j, k, bm, o int32
	var p, bn, bo, bp, bq, br, q, bs, bt, bu, bv, r int32
	var cJ, cK, bw, bx, cL, cM, by, bz int64
	var cN, cO float64
	_, _, _, _, _, _, _, _, _ = bG, bO, bW, bZ, b8, cl, co, ct, cD
	bA = m.G0
	b = bA - 160
	m.G0 = b
	if l2 == 0 {
		goto q
	}
	D = 0
	T = m.Env.PyDict_Size(m, l2)
	a = m.M
	if T < D {
		r = D
		goto c
	}
	if T == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if bC&4 != 0 {
		goto B
	}
	bD = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if bD == 0 {
		r = D
		goto c
	}
B:
	U = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if U == 0 {
		r = D
		goto c
	}
	s = U
C:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
D:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if E != 0 {
		goto E
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 3895
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, X+67147, b)
	a = m.M
F:
	br = m.G1
	Fn8824(m, br+41576, 638, br+1770)
	a = m.M
G:
	q = 0
g:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		r = q
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = q
c:
	m.G0 = b + 160
	return r
q:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		s = V
		goto C
	}
	r = 0
	goto c
E:
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		e = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e = bH
H:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bI == 0 {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G32
	if bJ == bK {
		goto J
	}
	B = e
	ad = -2147483645
	t = 0
	ae = b + 144 | 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	bL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bL
	u = Fn8812(m, B, ae, ad)
	a = m.M
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if u == 0 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F != 0 {
		goto L
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 13204
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aj+67147, b+32)
	a = m.M
M:
	j = 639
	k = 0
a:
	bm = m.G1
	Fn8824(m, bm+41576, j, bm+1770)
	a = m.M
	o = 0
	p = k
i:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if p == 0 {
		q = o
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		q = o
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		q = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto g
d:
	j = 641
	k = d
	goto a
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	if H == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
N:
	o = d
	p = d
	goto i
e:
	bi = m.G1
	Fn8824(m, bi+41576, z, bi+1770)
	a = m.M
	o = 0
	p = A
	goto i
u:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	z = bg
	A = bh
	goto e
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	if G == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cq != 0 {
		goto O
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 48271
	cr = m.G17
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a2+67147, b+96)
	a = m.M
	j = 644
	k = d
	goto a
f:
	if y != 0 {
		Q = y
		goto k
	}
	j = 643
	k = d
	goto a
P:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aJ != 0 {
		goto Q
	}
	aZ = aY
R:
	cp = m.Env.PyLong_FromLong(m, aZ+1)
	a = m.M
	y = cp
	goto f
S:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA != 0 {
		goto T
	}
	aW = aV
U:
	aX = m.Env.PyLong_FromLong(m, aW+1)
	a = m.M
	if aX == 0 {
		goto d
	}
	n = aX
	goto b
I:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 77004
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, aR+67147, b+16)
	a = m.M
	if e == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aU = m.G1
	Fn8824(m, aU+41576, 638, aU+1770)
	a = m.M
	goto G
J:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	B = I
	ad = 4
	t = J
	ae = b + 144
	goto K
X:
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 53105
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, aL+67147, b+48)
	a = m.M
	P = 0
	aM = 639
	if f == P {
		z = aM
		A = P
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		z = aM
		A = P
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	aP = 0
	aQ = 639
	if aO != 0 {
		z = aQ
		A = aP
		goto e
	}
	bf = f
	bg = aQ
	bh = aP
	goto u
Y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if av != 0 {
		goto Z
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw + 53105
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, aw+67147, b+64)
	a = m.M
	j = 640
	k = d
	goto a
L:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		f = F
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = bP
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bQ == 0 {
		goto X
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = m.G32
	if bR == bS {
		goto ab
	}
	C = f
	v = 0
	ap = b + 148
	aq = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	bT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	d = Fn8812(m, C, ap, aq)
	a = m.M
	if v == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d != 0 {
		goto Y
	}
	goto M
ab:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ad:
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ae:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	C = K
	v = L
	ap = b + 144
	aq = 3
	goto ac
Z:
	if d == av {
		goto af
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if g != 0 {
		goto ag
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax + 17747
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, ax+67147, b+128)
	a = m.M
	goto d
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 24859
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+67147, b+80)
	a = m.M
	j = 643
	k = d
	goto a
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G27
	b1 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[389])))
	if ay != b0 {
		goto ai
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if N&1 == 0 {
		goto aj
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		n = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
	n = w
	goto b
ai:
	b5 = m.G25
	if ay != b5 {
		goto ak
	}
	cN = *(*float64)(unsafe.Add(a, uint32(g)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_add(cN, float64(1)))
	a = m.M
	if aE == 0 {
		goto d
	}
	n = aE
	goto b
aj:
	aA = N & 2
	aB = int32(uint32(N) >> 3)
	if aB == 1 {
		goto S
	}
	if aB != 2 {
		goto al
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bw = cJ<<30 | cK
	if aA != 0 {
		goto am
	}
	bx = bw
an:
	aC = m.Env.PyLong_FromLongLong(m, bx+1)
	a = m.M
	if aC == 0 {
		goto d
	}
	n = aC
	goto b
al:
	b2 = m.G27
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, g, w)
	a = m.M
	if aD == 0 {
		goto d
	}
	n = aD
	goto b
am:
	bx = 0 - bw
	goto an
ak:
	aF = m.Env.PyNumber_InPlaceAdd(m, g, w)
	a = m.M
	if aF == 0 {
		goto d
	}
	n = aF
	goto b
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G27
	ca = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[389])))
	if aH != b9 {
		goto ao
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if O&1 == 0 {
		goto ap
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		Q = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	Q = x
	goto k
ao:
	cg = m.G25
	if aH != cg {
		goto aq
	}
	cO = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ch = m.Env.PyFloat_FromDouble(m, base.F64_add(cO, float64(1)))
	a = m.M
	y = ch
	goto f
ap:
	aJ = O & 2
	aK = int32(uint32(O) >> 3)
	if aK == 1 {
		goto P
	}
	if aK != 2 {
		goto ar
	}
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	by = cL<<30 | cM
	if aJ != 0 {
		goto as
	}
	bz = by
at:
	cb = m.Env.PyLong_FromLongLong(m, bz+1)
	a = m.M
	y = cb
	goto f
ar:
	cc = m.G27
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, h, x)
	a = m.M
	y = cf
	goto f
as:
	bz = 0 - by
	goto at
aq:
	ci = m.Env.PyNumber_InPlaceAdd(m, h, x)
	a = m.M
	y = ci
	goto f
T:
	aW = 0 - aV
	goto U
Q:
	aZ = 0 - aY
	goto R
O:
	i = m.Env.PyDict_Copy(m, s)
	a = m.M
	if i == 0 {
		j = 644
		k = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a3 == 0 {
		goto au
	}
	cv = m.G1
	cw = m.Env.Py_EnterRecursiveCall(m, cv+14034)
	a = m.M
	if cw != 0 {
		goto o
	}
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, R, l1, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		l = a4
		goto y
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx != 0 {
		goto o
	}
	cy = m.G1
	cz = m.G24
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+52899)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		z = 644
		A = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	be = 644
	if bd != 0 {
		z = be
		A = d
		goto e
	}
	bf = i
	bg = be
	bh = d
	goto u
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S != 0 {
		goto av
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba + 71584
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, ba+67147, b+112)
	a = m.M
p:
	j = 645
	k = l
	goto a
au:
	a5 = m.Env.PyObject_Call(m, R, l1, i)
	a = m.M
	if a5 == 0 {
		goto o
	}
	l = a5
	goto y
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 1
ax:
	o = l
	p = l
	goto i
av:
	cE = m.G5
	if S == cE {
		cF = m.G1
		cG = m.G16
		cH = *(*int32)(unsafe.Add(a, uint32(cG)))
		m.Env.PyErr_SetString(m, cH, cF+70734)
		a = m.M
		goto p
	}
	cI = m.Env.PyDict_SetItem(m, S, u, l)
	a = m.M
	if 0 <= cI {
		goto aw
	}
	goto p
	goto p
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bq, b, br, Q, R, af, S, bs, bt, g, E, bu, bv, bw, F int32
	var ag, d, s, y, bx, T, h, by, ah, U, G, bz, bA, bB, ai, aj int32
	var ak, V, al, bC, i, j, k, bD, am, bE, an, bF, bG, t, bH, bI int32
	var bJ, ao, ap, aq, ar, as, at, W, u, au, bK, av, bL, bM, X, bN int32
	var bO, bP, H, aw, ax, ay, bQ, Y, az, bR, bS, aA, bT, bU, bV, bW int32
	var Z, bX, bY, aB, bZ, aC, b0, b1, b2, b3, b4, aD, c, b5, aE, b6 int32
	var aF, b7, b8, l, aG, aH, b9, v, ca, aI, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, z, cm, aJ, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, A, n, aK, cy, cz, cA, aL, aM, aN, aO, aP, aQ, aR int32
	var o, cB, aS, cC, aT, cD, cE, p, aU, cF, B, cG, cH, cI, aa, I int32
	var aV, aW, ab, cJ, cK, cL, aX, cM, cN, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, ac, a6, a7, a8, a9, ba, bb, bc, w, C, bd, cO, e, f, J int32
	var be, bf, q, x, K, bg, bh, L, bi, bj, bk, ad, N, O, bl, bm int32
	var r, P, bn, bo, bp, D int32
	var cP int64
	_, _ = bw, bB
	ae = 0
	bq = m.G0
	b = bq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	br = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == ae {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 89999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 106664
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, G+106044, b)
	a = m.M
a:
	bp = m.G1
	Fn8824(m, bp+89363, 1077, bp+1770)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
p:
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[391])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if an == 0 {
		goto y
	}
	bF = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	t = bF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if t != 0 {
		goto A
	}
	bH = m.G4
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn8814(m, y, bI)
	a = m.M
	if bJ != 0 {
		goto B
	}
	aD = 1079
C:
	Fn8815(m, y, j, i, k)
	a = m.M
	e = 0
	f = aD
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		q = e
		x = f
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		q = e
		x = f
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		q = e
		x = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = e
	x = f
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bk = m.G1
	Fn8824(m, bk+89363, x, bk+1770)
	a = m.M
	ad = 0
	if q == ad {
		r = ad
		goto i
	}
	N = ad
	O = q
D:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		r = N
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	if bm != 0 {
		r = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	r = N
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		D = r
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		D = r
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = r
	goto f
E:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
G:
	bC = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	i = h
	j = V
	k = bC
	goto p
H:
	if g == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(y)+92))
	T = bx
I:
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	if h == 0 {
		goto J
	}
	by = m.G5
	if h != by {
		goto E
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ah != 0 {
		T = ah
		goto I
	}
	U = 0
	i = U
	j = U
	k = U
	goto p
n:
	if l2 != 1 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	d = F
	goto j
o:
	S = 0
	bs = m.G1
	bt = Fn8985(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bs+89999, S)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bt < S {
		goto H
	}
	if l2 != 0 {
		d = g
		goto j
	}
	if g != 0 {
		d = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 89999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 106664
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, E+106044, b+32)
	a = m.M
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto o
y:
	bG = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	t = bG
	goto z
d:
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[392])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto M
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	l = b7
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	if l != 0 {
		goto O
	}
	e = c
	f = 1085
	goto b
B:
	W = m.G1
	Fn8824(m, W+89363, 1079, W+1770)
	a = m.M
	Fn9036(m, y, b+108, b+104, b+100)
	a = m.M
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8813(m, u, b+96, b+92, b+88)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[393])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if av == 0 {
		goto P
	}
	bL = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	X = bL
Q:
	if X != 0 {
		goto R
	}
	bN = m.G4
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn8814(m, u, bO)
	a = m.M
	if bP == 0 {
		goto S
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+88))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = aw
	if H == aw {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[394])))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		aA = Y
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[394])))
	aA = bS
T:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8815(m, u, bT, bU, bV)
	a = m.M
	aB = aA
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8783(m, bZ)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8783(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8783(m, b1)
	a = m.M
	Fn8815(m, y, j, i, k)
	a = m.M
	c = aB
	goto d
A:
	if j == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if k == 0 {
		c = t
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		c = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		c = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = t
	goto d
P:
	bM = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	X = bM
	goto Q
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8815(m, u, b2, b3, b4)
	a = m.M
	aD = 1082
	goto C
R:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8783(m, bW)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8783(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8783(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	aB = X
	goto U
M:
	b8 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	l = b8
	goto N
O:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b9 = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == b9 {
		goto V
	}
	ca = m.G33
	if v != ca {
		goto W
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	o = c
Y:
	cB = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[392])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aT == 0 {
		goto Z
	}
	cD = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	p = cD
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	aU = 1086
	if p == 0 {
		e = c
		f = aU
		goto b
	}
	cF = m.G1
	B = m.Env.PyObject_Repr(m, p)
	a = m.M
	if B != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
ac:
	q = c
	x = 1086
	goto c
e:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	N = cO
	O = c
	goto D
r:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	w = ba
	C = bc
	goto e
V:
	cm = m.G33
	if v != cm {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = c
af:
	aK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = 25
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = Fn9039(m, b+64, 3, cA+aL, aM<<(uint(aL)%32)>>31+int32(uint32(aM)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	if aN != 0 {
		goto ag
	}
	q = c
	x = 1088
	goto c
W:
	cb = m.G27
	if v != cb {
		goto ah
	}
	cc = m.G27
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = ce
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	if z != 0 {
		o = z
		goto Y
	}
	e = c
	f = 1086
	goto b
ah:
	cf = m.G25
	if v == cf {
		cg = m.G25
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		z = ci
		goto s
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[397])))
	cl = m.Env.PyObject_Format(m, c, ck)
	a = m.M
	z = cl
	goto s
ad:
	cn = m.G27
	if v != cn {
		goto ai
	}
	co = m.G27
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = cq
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A != 0 {
		n = A
		goto af
	}
	e = c
	f = 1088
	goto b
ai:
	cr = m.G25
	if v == cr {
		cs = m.G25
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = cu
		goto t
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[397])))
	cx = m.Env.PyObject_Format(m, c, cw)
	a = m.M
	A = cx
	goto t
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(aO <= 1073741823) {
		w = b + 108
		C = b + 104
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	aQ = b + 108
	aR = b + 104
	if aP != 0 {
		w = aQ
		C = aR
		goto e
	}
	ba = aQ
	bb = n
	bc = aR
	goto r
Z:
	cE = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	p = cE
	goto aa
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[397])))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cI = m.G33
	if cH != cI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	I = B
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	ab = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aX = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aY = 25
	aZ = 31
	a0 = 2
	a1 = 7
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a3 = Fn9039(m, b+64, 5, cM+cN+35, aX<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(aX)>>(uint(a0)%32))&a1|(a2<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(a2)>>(uint(a0)%32))&a1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	if a3 == 0 {
		e = c
		f = aU
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a6 <= 1073741823 {
		goto al
	}
	w = b + 104
	C = b + 108
	goto e
aj:
	aa = Fn9047(m, B, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	if aa == 0 {
		goto ac
	}
	I = aa
	goto ak
al:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7
	a8 = b + 104
	a9 = b + 108
	if a7 != 0 {
		w = a8
		C = a9
		goto e
	}
	ba = a8
	bb = ac
	bc = a9
	goto r
}
func Fn10187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ag, bF, z, ah, J, ai, K, aj, L, bG, bH, N, ak, O int32
	var al, A, bI, bJ, bK, P, bL, bM, am, Q, R, an, bN, ao, ap, S int32
	var p, q, bO, bP, bQ, bR, aq, i, e, ar, as, at, bS, bT, j, au int32
	var av, bU, bV, aw, ax, bW, bX, bY, ay, bZ, az, aA, T, b0, U, aB int32
	var b1, b2, aC, V, aD, b3, b4, aE, aF, aG, aH, aI, d, b5, aJ, b6 int32
	var aK, b7, b8, k, aL, aM, b9, ca, c, aN, W, aO, aP, aQ, cb, aR int32
	var cc, aS, cd, ce, l, B, aT, aU, r, n, s, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, cf, a4, cg, a5, ch, ci, a6, C, a7, cj, ck, cl int32
	var cm, a8, a9, ba, bb, X, cn, co, o, cp, cq, Y, Z, bc, bd, be int32
	var bf, aa, u, bg, bh, cr, cs, v, bi, bj, ab, bk, bl, bm, bn, ac int32
	var ad, f, g, h, bo, t, ae, af, bp, bq, br, bs, D, w, bt, bu int32
	var E, bv, bw, F, bx, by, x, G, ct, cu, cv, H, bz, bA, I, bB int32
	var bC, bD, y int32
	var cw int64
	var cx float64
	_, _ = bK, cv
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	cw = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto m
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 77567
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106044, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	bD = m.G1
	Fn9992(m, bD+77542, 750, bD+1036)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 77567
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29040
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, G+106044, b+32)
	a = m.M
	goto c
H:
	x = p + 2
	goto b
I:
	x = p + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
J:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
K:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto L
	}
	bU = m.G5
	if j == bU {
		goto p
	}
	bV = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[403])))
	if e == aw {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G27
	if ax != bW {
		goto M
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = bX & 1
q:
	if T == 0 {
		goto N
	}
p:
	b0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[404])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[404])))
	aC = b2
O:
	t = 0
	ae = aC
	af = e
r:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if t == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	D = af
	w = ae
P:
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		y = w
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		y = w
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		y = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = w
	goto e
u:
	am = (2 - l2) & 3
	if am == 0 {
		S = l2
		goto Q
	}
	Q = l2
	R = b + 72 + l2<<2
	an = am
R:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if bN == 0 {
		x = Q
		goto b
	}
	ao = Q + 1
	ap = an + -1
	if ap != 0 {
		Q = ao
		R = R + 4
		an = ap
		goto R
	}
	S = ao
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = S
	q = b + 72 + S<<2
S:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO == 0 {
		x = p
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bP != 0 {
		goto T
	}
	x = p + 1
	goto b
E:
	P = 0
	bL = m.G1
	bM = Fn10093(m, l3, ah, b+56, P, b+72, l2, z, bL+77567, P)
	a = m.M
	if bM < P {
		goto c
	}
	goto u
m:
	if l2 != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto f
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = 0
	bG = m.G1
	bH = Fn10093(m, l3, ah, b+56, L, b+72, l2, z, bG+77567, L)
	a = m.M
	if bH < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bQ == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bR == 0 {
		goto I
	}
	aq = p + 4
	if aq != 2 {
		p = aq
		q = q + 16
		goto S
	}
	goto f
a:
	bo = m.G1
	Fn9992(m, bo+77542, h, bo+1036)
	a = m.M
	t = f
	ae = 0
	af = g
	goto r
N:
	V = 0
	aD = 756
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[403])))
	aE = Fn10131(m, b4, e)
	a = m.M
	if V <= aE {
		goto Y
	}
	f = V
	g = e
	h = aD
	goto a
L:
	aA = m.G1
	Fn9992(m, aA+77542, 753, aA+1036)
	a = m.M
	D = e
	w = 0
	goto P
M:
	bY = m.G25
	if ax == bY {
		cx = *(*float64)(unsafe.Add(a, uint32(e)+8))
		T = base.F64_eq(cx, float64(0))
		goto q
	}
	ay = 0
	bZ = m.Env.PyObject_RichCompare(m, e, aw, int32(2))
	a = m.M
	az = Fn10112(m, bZ)
	a = m.M
	if ay <= az {
		T = az
		goto q
	}
	f = ay
	g = e
	h = 754
	goto a
Y:
	if aE == 0 {
		goto v
	}
	aF = Fn10162(m, e, j)
	a = m.M
	if 0 <= aF {
		goto Z
	}
	f = 0
	g = e
	h = aD
	goto a
g:
	b5 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[405])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aK == 0 {
		goto aa
	}
	b7 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	k = b7
ab:
	aL = 758
	if k == 0 {
		f = V
		g = d
		h = aL
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto k
	}
	W = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		aP = W
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO
ad:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if c != 0 {
		goto ae
	}
	f = 0
	g = d
	h = aL
	goto a
v:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		d = j
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		d = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = j
	goto g
Z:
	if aF == 0 {
		goto v
	}
	d = e
	goto g
aa:
	b8 = m.Env.PyObject_GetAttr(m, i, aJ)
	a = m.M
	k = b8
	goto ab
ae:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[407])))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto ag
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	l = cd
ah:
	B = 759
	if l == 0 {
		f = c
		g = d
		h = B
		goto a
	}
	aT = 0
	aU = m.Env.PyObject_Size(m, c)
	a = m.M
	if aU == -1 {
		s = aT
		goto w
	}
	r = m.Env.PyLong_FromSsize_t(m, aU)
	a = m.M
	if r == 0 {
		s = aT
		goto w
	}
	n = Fn10147(m, l, r, 1)
	a = m.M
	if n != 0 {
		goto ai
	}
	s = r
w:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if s == 0 {
		f = c
		g = d
		h = B
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		f = c
		g = d
		h = B
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	aZ = 759
	if aY == 0 {
		ac = aZ
		ad = s
		goto l
	}
	f = c
	g = d
	h = aZ
	goto a
ag:
	ce = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	l = ce
	goto ah
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = c
	g = d
	h = ac
	goto a
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	cf = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[407])))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if a5 == 0 {
		goto aj
	}
	ch = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, i, a4, n)
	a = m.M
	a6 = ch
ak:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if a6 < 0 {
		goto al
	}
	if 1073741823 < C {
		goto A
	}
	a7 = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cj = m.G26
	if c == cj {
		goto B
	}
	ck = m.G14
	if c == ck {
		goto B
	}
	cl = m.G5
	if c != cl {
		goto am
	}
B:
	cm = m.G26
	bb = base.B2i32(c == cm)
an:
	if bb != 0 {
		goto ao
	}
	X = 761
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[408])))
	o = Fn9973(m, co)
	a = m.M
	if o == 0 {
		f = c
		g = d
		h = X
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G32
	if cp == cq {
		goto ap
	}
	aa = 0
	u = o
	bg = b + 60
	bh = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	v = Fn9976(m, u, bg, bh, 0)
	a = m.M
	Fn9959(m, aa)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if v == 0 {
		f = c
		g = d
		h = X
		goto a
	}
	ab = 0
	Fn10029(m, v, ab, ab, ab)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		f = c
		g = d
		h = X
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	bm = 761
	if bl == 0 {
		ac = bm
		ad = v
		goto l
	}
	f = c
	g = d
	h = bm
	goto a
aj:
	ci = m.Env.PyObject_SetAttr(m, i, a4, n)
	a = m.M
	a6 = ci
	goto ak
al:
	if 1073741823 < C {
		f = c
		g = d
		h = B
		goto a
	}
	a9 = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	ba = 759
	if a9 != 0 {
		f = c
		g = d
		h = ba
		goto a
	}
	ac = ba
	ad = n
	goto l
am:
	a8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a8 {
		bb = a8
		goto an
	}
	f = c
	g = d
	h = 760
	goto a
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ar:
	t = c
	ae = c
	af = d
	goto r
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc + 1
as:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	aa = Z
	u = Y
	bg = b + 56
	bh = 2
	goto aq
}
func Fn10226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, ap, bW, H, aq, W, ar, X, as, Y, bX, bY, Z, at, aa int32
	var au, I, bZ, b0, b1, ab, b2, b3, av, ac, ad, aw, b4, ax, ay, ae int32
	var q, r, b5, b6, b7, b8, az, aA, aB, b9, af, ca, A, aC, aD, cb int32
	var cc, cd, aE, h, ce, aF, cf, aG, cg, ch, i, ag, aH, aI, ci, cj int32
	var ah, ai, aJ, aK, aL, aM, s, aN, B, aO, aP, c, aQ, aR, aS, aT int32
	var ck, cl, cm, cn, aU, aV, co, cp, d, cq, aW, aj, J, cr, cs, ct int32
	var aX, e, cu, aY, cv, aZ, cw, cx, k, a0, t, a1, a2, cy, K, cz int32
	var cA, cB, a3, j, a4, a5, ak, cC, cD, cE, a6, cF, cG, a7, a8, a9 int32
	var ba, bb, C, bc, bd, be, bf, cH, cI, al, am, bg, bh, bi, bj, an int32
	var bk, bl, D, E, bm, bn, bo, bp, bq, ao, br, bs, bt, bu, bv, bw int32
	var bx, u, v, w, x, by, bz, L, N, O, P, Q, bA, bB, l, n int32
	var o, p, bC, bD, bE, bF, bG, bH, bI, f, g, bJ, y, z, bK, bL int32
	var R, bM, bN, S, bO, bP, F, T, cJ, cK, cL, U, bQ, bR, V, bS int32
	var bT, bU, G int32
	var cM int64
	_, _ = b1, cL
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 56518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29040
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+106044, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bU = m.G1
	Fn9992(m, bU+56491, 1338, bU+1036)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 56518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29040
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+106044, b+32)
	a = m.M
	goto d
K:
	F = q + 2
	goto b
L:
	F = q + 3
	goto b
g:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[411])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[412])))
	ca = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b9, af, ca)
	a = m.M
	if A == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		h = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	h = A
q:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[413])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto N
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, h, aF)
	a = m.M
	i = cg
O:
	if i != 0 {
		goto P
	}
	ag = 0
	L = h
	N = ag
	O = ag
	P = 1341
	Q = ag
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
i:
	if p == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if l == 0 {
		f = n
		g = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		f = n
		g = o
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		f = n
		g = o
		goto a
	}
	bG = l
	bH = n
	bI = o
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	g = bI
a:
	bJ = m.G1
	Fn9992(m, bJ+56491, g, bJ+1036)
	a = m.M
	y = 0
	z = f
r:
	if z == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		G = y
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		G = y
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		G = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = y
	goto f
s:
	av = (2 - l2) & 3
	if av == 0 {
		ae = l2
		goto S
	}
	ac = l2
	ad = b + 64 + l2<<2
	aw = av
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b4 == 0 {
		F = ac
		goto b
	}
	ax = ac + 1
	ay = aw + -1
	if ay != 0 {
		ac = ax
		ad = ad + 4
		aw = ay
		goto T
	}
	ae = ax
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ae
	r = b + 64 + ae<<2
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		F = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto V
	}
	F = q + 1
	goto b
H:
	ab = 0
	b2 = m.G1
	b3 = Fn10093(m, l3, aq, b+80, ab, b+64, l2, H, b2+56518, ab)
	a = m.M
	if b3 < ab {
		goto d
	}
	goto s
o:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	bX = m.G1
	bY = Fn10093(m, l3, aq, b+80, Y, b+64, l2, H, bX+56518, Y)
	a = m.M
	if bY < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto p
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	az = q + 4
	if az != 2 {
		q = az
		r = r + 16
		goto U
	}
	goto g
m:
	f = 0
	g = 1341
	goto a
M:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aa
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aE = Fn9995(m, af)
	a = m.M
	if aE == 0 {
		goto m
	}
	h = aE
	goto q
N:
	ch = m.Env.PyObject_GetAttr(m, h, aF)
	a = m.M
	i = ch
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G32
	if ci == cj {
		goto ab
	}
	s = 0
	aN = b + 84
	B = i
	aO = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	aP = 0
	c = Fn9976(m, B, aN, aO, aP)
	a = m.M
	if s == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if c == 0 {
		goto m
	}
	ck = m.G26
	if c == ck {
		goto v
	}
	cl = m.G14
	if c == cl {
		goto v
	}
	cm = m.G5
	if c != cm {
		goto ad
	}
v:
	cn = m.G26
	aV = base.B2i32(c == cn)
ae:
	if aV == 0 {
		goto af
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[414])))
	d = Fn9973(m, cp)
	a = m.M
	if d != 0 {
		goto ag
	}
	f = c
	g = 1343
	goto a
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	s = ai
	aN = b + 80
	B = ah
	aO = 2
	goto ac
ad:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto ae
	}
	f = c
	g = 1342
	goto a
c:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if u == 0 {
		l = v
		n = c
		o = w
		p = x
		goto i
	}
	L = u
	N = v
	O = c
	P = w
	Q = x
	goto Q
y:
	bx = 0
	u = bx
	v = bx
	w = aW
	x = aj
	goto c
z:
	u = e
	v = t
	w = 1344
	x = 0
	goto c
af:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		y = bu
		z = c
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	y = bw
	z = c
	goto r
ag:
	cq = m.G1
	aW = 1343
	aj = 0
	J = m.Env.PyObject_Repr(m, aB)
	a = m.M
	if J == aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[415])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G33
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn10095(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[416])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aZ == 0 {
		goto ak
	}
	cw = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	k = cw
al:
	if k != 0 {
		goto am
	}
	u = e
	v = 0
	w = 1344
	x = aj
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	k = cx
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = 0
	t = Fn9976(m, k, b+80|4, -2147483648, a0)
	a = m.M
	if t == 0 {
		u = e
		v = a0
		w = 1344
		x = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cy = m.G1
	K = m.Env.PyObject_Repr(m, t)
	a = m.M
	if K == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[415])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G33
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn10095(m, K, cz)
	a = m.M
	if a3 == 0 {
		goto z
	}
	j = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = 25
	a9 = 31
	ba = 2
	bb = 7
	C = Fn10096(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
	a = m.M
	if C == 0 {
		u = e
		v = 0
		w = aW
		x = j
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G32
	if cH == cI {
		goto ao
	}
	an = 0
	bk = -2147483647
	bl = b + 76
	D = d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn9976(m, D, bl, bk, 0)
	a = m.M
	Fn9959(m, an)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bq = 1343
	if E == 0 {
		f = c
		g = bq
		goto a
	}
	ao = 0
	Fn10029(m, E, ao, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = c
		g = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = 1343
	if bs != 0 {
		f = c
		g = bt
		goto a
	}
	bG = E
	bH = c
	bI = bt
	goto R
ao:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	an = am
	bk = 2
	bl = b + 72
	D = al
	goto ap
}
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, ap, bW, H, aq, W, ar, X, as, Y, bX, bY, Z, at, aa int32
	var au, I, bZ, b0, b1, ab, b2, b3, av, ac, ad, aw, b4, ax, ay, ae int32
	var q, r, b5, b6, b7, b8, az, aA, aB, b9, af, ca, A, aC, aD, cb int32
	var cc, cd, aE, h, ce, aF, cf, aG, cg, ch, i, ag, aH, aI, ci, cj int32
	var ah, ai, aJ, aK, aL, aM, s, aN, B, aO, aP, c, aQ, aR, aS, aT int32
	var ck, cl, cm, cn, aU, aV, co, cp, d, cq, aW, aj, J, cr, cs, ct int32
	var aX, e, cu, aY, cv, aZ, cw, cx, k, a0, t, a1, a2, cy, K, cz int32
	var cA, cB, a3, j, a4, a5, ak, cC, cD, cE, a6, cF, cG, a7, a8, a9 int32
	var ba, bb, C, bc, bd, be, bf, cH, cI, al, am, bg, bh, bi, bj, an int32
	var bk, bl, D, E, bm, bn, bo, bp, bq, ao, br, bs, bt, bu, bv, bw int32
	var bx, u, v, w, x, by, bz, L, N, O, P, Q, bA, bB, l, n int32
	var o, p, bC, bD, bE, bF, bG, bH, bI, f, g, bJ, y, z, bK, bL int32
	var R, bM, bN, S, bO, bP, F, T, cJ, cK, cL, U, bQ, bR, V, bS int32
	var bT, bU, G int32
	var cM int64
	_, _ = b1, cL
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto o
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 7767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29040
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+106044, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bU = m.G1
	Fn9992(m, bU+7740, 1346, bU+1036)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 7767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29040
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+106044, b+32)
	a = m.M
	goto d
K:
	F = q + 2
	goto b
L:
	F = q + 3
	goto b
g:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[411])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[412])))
	ca = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b9, af, ca)
	a = m.M
	if A == 0 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		h = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	h = A
q:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[413])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto N
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, h, aF)
	a = m.M
	i = cg
O:
	if i != 0 {
		goto P
	}
	ag = 0
	L = h
	N = ag
	O = ag
	P = 1349
	Q = ag
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		l = N
		n = O
		o = P
		p = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
i:
	if p == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if l == 0 {
		f = n
		g = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		f = n
		g = o
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		f = n
		g = o
		goto a
	}
	bG = l
	bH = n
	bI = o
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	g = bI
a:
	bJ = m.G1
	Fn9992(m, bJ+7740, g, bJ+1036)
	a = m.M
	y = 0
	z = f
r:
	if z == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		G = y
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		G = y
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		G = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = y
	goto f
s:
	av = (2 - l2) & 3
	if av == 0 {
		ae = l2
		goto S
	}
	ac = l2
	ad = b + 64 + l2<<2
	aw = av
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b4 == 0 {
		F = ac
		goto b
	}
	ax = ac + 1
	ay = aw + -1
	if ay != 0 {
		ac = ax
		ad = ad + 4
		aw = ay
		goto T
	}
	ae = ax
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ae
	r = b + 64 + ae<<2
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		F = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto V
	}
	F = q + 1
	goto b
H:
	ab = 0
	b2 = m.G1
	b3 = Fn10093(m, l3, aq, b+80, ab, b+64, l2, H, b2+7767, ab)
	a = m.M
	if b3 < ab {
		goto d
	}
	goto s
o:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = 0
	bX = m.G1
	bY = Fn10093(m, l3, aq, b+80, Y, b+64, l2, H, bX+7767, Y)
	a = m.M
	if bY < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto p
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	az = q + 4
	if az != 2 {
		q = az
		r = r + 16
		goto U
	}
	goto g
m:
	f = 0
	g = 1349
	goto a
M:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aa
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aE = Fn9995(m, af)
	a = m.M
	if aE == 0 {
		goto m
	}
	h = aE
	goto q
N:
	ch = m.Env.PyObject_GetAttr(m, h, aF)
	a = m.M
	i = ch
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = m.G32
	if ci == cj {
		goto ab
	}
	s = 0
	aN = b + 84
	B = i
	aO = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	aP = 0
	c = Fn9976(m, B, aN, aO, aP)
	a = m.M
	if s == aP {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if c == 0 {
		goto m
	}
	ck = m.G26
	if c == ck {
		goto v
	}
	cl = m.G14
	if c == cl {
		goto v
	}
	cm = m.G5
	if c != cm {
		goto ad
	}
v:
	cn = m.G26
	aV = base.B2i32(c == cn)
ae:
	if aV == 0 {
		goto af
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[414])))
	d = Fn9973(m, cp)
	a = m.M
	if d != 0 {
		goto ag
	}
	f = c
	g = 1351
	goto a
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	s = ai
	aN = b + 80
	B = ah
	aO = 2
	goto ac
ad:
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aU {
		aV = aU
		goto ae
	}
	f = c
	g = 1350
	goto a
c:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if u == 0 {
		l = v
		n = c
		o = w
		p = x
		goto i
	}
	L = u
	N = v
	O = c
	P = w
	Q = x
	goto Q
y:
	bx = 0
	u = bx
	v = bx
	w = aW
	x = aj
	goto c
z:
	u = e
	v = t
	w = 1352
	x = 0
	goto c
af:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		y = bu
		z = c
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	y = bw
	z = c
	goto r
ag:
	cq = m.G1
	aW = 1351
	aj = 0
	J = m.Env.PyObject_Repr(m, aB)
	a = m.M
	if J == aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[415])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G33
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn10095(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[416])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aZ == 0 {
		goto ak
	}
	cw = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	k = cw
al:
	if k != 0 {
		goto am
	}
	u = e
	v = 0
	w = 1352
	x = aj
	goto c
ak:
	cx = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	k = cx
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = 0
	t = Fn9976(m, k, b+80|4, -2147483648, a0)
	a = m.M
	if t == 0 {
		u = e
		v = a0
		w = 1352
		x = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cy = m.G1
	K = m.Env.PyObject_Repr(m, t)
	a = m.M
	if K == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[415])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G33
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn10095(m, K, cz)
	a = m.M
	if a3 == 0 {
		goto z
	}
	j = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = 25
	a9 = 31
	ba = 2
	bb = 7
	C = Fn10096(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
	a = m.M
	if C == 0 {
		u = e
		v = 0
		w = aW
		x = j
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G32
	if cH == cI {
		goto ao
	}
	an = 0
	bk = -2147483647
	bl = b + 76
	D = d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn9976(m, D, bl, bk, 0)
	a = m.M
	Fn9959(m, an)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bq = 1351
	if E == 0 {
		f = c
		g = bq
		goto a
	}
	ao = 0
	Fn10029(m, E, ao, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = c
		g = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = 1351
	if bs != 0 {
		f = c
		g = bt
		goto a
	}
	bG = E
	bH = c
	bI = bt
	goto R
ao:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	an = am
	bk = 2
	bl = b + 72
	D = al
	goto ap
}
func Fn10908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bO, b, c, bP, bQ, an, bR, bS, bT, bU, ao, bV, bW, ap, bX, bY int32
	var bZ, b0, g, v, w, aq, ar, b1, b2, B, as, at, au, av, J, W int32
	var b3, b4, b5, aw, ax, b6, b7, x, ay, az, aA, aB, b8, aC, aD, K int32
	var X, b9, ca, cb, aE, aF, cc, cd, n, aG, aH, ce, aI, cf, cg, aJ int32
	var ch, ci, aK, aL, L, cj, aM, aN, Y, ck, cl, aO, aP, Z, d, C int32
	var h, cm, cn, aQ, co, aa, aR, ab, aS, aT, ac, ad, aU, aV, cp, cq int32
	var cr, aW, aX, aY, aZ, a0, D, a1, N, a2, a3, y, a4, a5, cs, ct int32
	var e, a6, a7, ae, af, cu, cv, cw, cx, a8, a9, q, ba, z, bb, bc int32
	var cy, cz, o, bd, be, E, ag, r, O, bf, bg, F, cA, cB, cC, cD int32
	var bh, bi, bj, A, bk, bl, cE, cF, bm, bn, bo, ah, bp, bq, br, cG int32
	var ai, cH, G, bs, bt, cI, cJ, cK, bu, i, cL, cM, H, I, bv, bw int32
	var aj, ak, bx, by, p, s, P, Q, cN, cO, bz, bA, bB, bC, bD, bE int32
	var bF, bG, R, bH, bI, j, k, l, S, T, U, bJ, bK, t, u, bL int32
	var bM, f, al, cP, bN, V, am int32
	bO = m.G0
	b = bO - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bP {
	case 0:
		goto J
	case 1:
		goto K
	default:
		am = 0
	}
n:
	m.G0 = b + 16
	return am
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10715(m, l0)
	a = m.M
	am = V
	goto n
a:
	al = 0
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cP == al {
		V = al
		goto d
	}
	bN = m.G1
	Fn10905(m)
	a = m.M
	Fn10704(m, bN+78761, f, bN+3421)
	a = m.M
	V = al
	goto d
e:
	if u == 0 {
		f = t
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		f = t
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
	goto a
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		t = S
		u = U
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		t = S
		u = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = S
	u = U
	goto e
b:
	if k == 0 {
		t = j
		u = l
		goto e
	}
	S = j
	T = k
	U = l
	goto o
p:
	j = 133
	k = d
	l = 0
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	am = bA
	goto n
q:
	j = 133
	k = bF
	l = bG
	goto b
h:
	h = Z
i:
	if C != 0 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != cn {
		goto N
	}
	if aQ <= h {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(co+h<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR < 1073741824 {
		aT = aR
		ac = aa
		goto r
	}
	ad = aa
s:
	D = h + 1
	a1 = ad
O:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	if N == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a4 + 1
P:
	a5 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	e = m.Env.PyObject_VectorcallMethod(m, ct, b+4, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ae = 0
	af = 129
	if e == ae {
		j = af
		k = d
		l = ae
		goto b
	}
	cu = m.G26
	if e == cu {
		goto u
	}
	cv = m.G14
	if e == cv {
		goto u
	}
	cw = m.G5
	if e != cw {
		goto Q
	}
u:
	cx = m.G26
	a9 = base.B2i32(e == cx)
R:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9 == 0 {
		goto S
	}
	if 1073741823 < q {
		goto v
	}
	ba = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
T:
	bc = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	o = m.Env.PyObject_VectorcallMethod(m, cz, b+4, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if o == 0 {
		j = af
		k = d
		l = ae
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		r = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
	if E == 1073741823 {
		r = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E == 0 {
		ag = o
		goto x
	}
	r = o
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if O == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cA = m.G26
	if F == cA {
		goto y
	}
	cB = m.G14
	if F == cB {
		goto y
	}
	cC = m.G5
	if F != cC {
		goto U
	}
y:
	cD = m.G26
	bj = base.B2i32(F == cD)
V:
	if bj == 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bk + 1
X:
	bl = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bm = m.Env.PyObject_VectorcallMethod(m, cF, b+4, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if bm != 0 {
		goto Y
	}
	j = 131
	k = d
	l = 0
	goto b
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		f = v
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = v
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	if l2 == Y {
		bF = aN
		bG = Y
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = cl
	d = aN
	C = ck
	goto h
J:
	bQ = m.G5
	if l2 == bQ {
		goto aa
	}
	an = 124
	if l2 == 0 {
		f = an
		goto a
	}
	bR = m.G1
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.Env.PyErr_SetString(m, bT, bR+38697)
	a = m.M
	f = an
	goto a
aa:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[427])))
	bV = m.G33
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == 0 {
		goto ab
	}
	bX = m.G33
	bY = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, bX, ao)
	a = m.M
	g = bY
ac:
	v = 126
	if g == 0 {
		f = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
ad:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+4, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if B == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	au = b + 8
	av = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[429])))
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[430])))
	if W != b3 {
		goto ae
	}
	aw = 24
af:
	ax = *(*int32)(unsafe.Add(a, uint32(J+aw)))
	if ax == 0 {
		goto B
	}
	b6 = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, au, -2147483646, 0)
	a = m.M
	x = b6
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto C
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto D
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if x == 0 {
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	aC = b + 8
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[431])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[430])))
	if X != b9 {
		goto ah
	}
	aE = 24
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(K+aE)))
	if aF == 0 {
		goto E
	}
	cc = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aC, -2147483646, 0)
	a = m.M
	n = cc
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if n == 0 {
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	ce = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aI {
		goto ak
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aI + 1
ak:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = m.G11
	if aJ == ch {
		goto al
	}
	ci = m.G13
	if aJ != ci {
		goto am
	}
al:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		aL = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
	aL = 0
an:
	Z = aL
	d = n
	C = 0
	goto h
ab:
	bZ = m.G33
	b0 = m.Env.PyObject_GetAttr(m, bZ, ao)
	a = m.M
	g = b0
	goto ac
B:
	b7 = m.Env.PyObject_VectorcallDict(m, J, au, int32(-2147483646), int32(0))
	a = m.M
	x = b7
	goto ag
ae:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if b4&8 == 0 {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aw = b5
	goto af
E:
	cd = m.Env.PyObject_VectorcallDict(m, K, aC, int32(-2147483646), int32(0))
	a = m.M
	n = cd
	goto aj
ah:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if ca&8 == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aE = cb
	goto ai
am:
	L = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if L == 0 {
		f = 128
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	if aM != 0 {
		Z = -1
		d = L
		C = aM
		goto h
	}
	S = 128
	T = L
	U = 0
	goto o
W:
	br = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[432])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[433])))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ai, cH)
	a = m.M
	if G == 0 {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		i = G
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
	i = G
G:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ap
	}
	p = 0
	s = i
	P = -2147483646
	Q = b + 8
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	bz = 0
	bA = Fn10696(m, s, Q, P, bz)
	a = m.M
	if p == bz {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if bA != 0 {
		goto L
	}
	bF = d
	bG = 0
	goto q
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		V = aY
		goto d
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	V = a0
	goto d
M:
	aU = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aU != 0 {
		D = h
		a1 = aU
		goto O
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto f
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn10727(m, aV, cq)
	a = m.M
	if cr != 0 {
		goto aq
	}
	j = 128
	k = d
	l = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
	ad = ac
	goto s
N:
	if aQ <= h {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		ad = ab
		goto s
	}
	aT = aS
	ac = ab
	goto r
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
Q:
	a8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto R
	}
	j = af
	k = d
	l = e
	goto b
x:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	r = ag
	goto c
S:
	if 1073741823 < q {
		r = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		r = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		r = e
		goto c
	}
	ag = e
	goto x
U:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if bh <= bi {
		bj = bi
		goto V
	}
	j = 130
	k = d
	l = bh
	goto b
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		h = D
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq
	if bq != 0 {
		h = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = D
	goto i
ao:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto ar
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bt, cJ)
	a = m.M
	if cK == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bu = Fn10711(m, ai)
	a = m.M
	if bu == 0 {
		goto p
	}
	i = bu
	goto G
ap:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
at:
	aj = 3
	ak = b + 4
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		p = I
		s = H
		P = aj
		Q = ak
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		p = I
		s = H
		P = aj
		Q = ak
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = I
	s = H
	P = aj
	Q = ak
	goto l
}
func Fn10911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bK, b, bL, O, P, ag, Q, bM, bN, n, F, bO, bP, bQ, G int32
	var ah, k, ai, bR, R, bS, u, aj, H, bT, bU, bV, ak, al, am, bW int32
	var bX, bY, an, i, bZ, ao, b0, ap, b1, b2, r, aq, b3, b4, S, T int32
	var ar, as, at, au, v, s, av, aw, ax, w, ay, az, aA, aB, aC, aD int32
	var b5, aE, b6, aF, b7, b8, c, I, b9, ca, cb, cc, aG, aH, aI, o int32
	var aJ, cd, U, aK, ce, cf, aL, J, aM, aN, V, e, aO, cg, ch, aP int32
	var x, aQ, W, aR, aS, aT, ci, aU, aV, K, X, cj, ck, cl, aW, aX int32
	var cm, cn, f, aY, aZ, a0, co, Y, cp, y, a1, a2, cq, cr, cs, a3 int32
	var a4, a5, Z, a6, a7, j, ct, a8, cu, a9, cv, cw, d, ba, bb, bc int32
	var cx, bd, cy, z, cz, cA, cB, cC, cD, be, cE, cF, aa, ab, bf, bg int32
	var bh, bi, t, A, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, g, h, by, ac, L, bz, ad, bA, bB, bC, ae, B, C int32
	var D, bD, bE, p, q, bF, bG, l, N, bH, bI, bJ, E int32
	var cG int64
	_, _, _, _ = bQ, bV, cy, cD
	af = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	bL = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	if l3 == af {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 78473
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 106664
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, H+106044, b+16)
	a = m.M
b:
	bJ = m.G1
	Fn10704(m, bJ+78404, 218, bJ+3421)
	a = m.M
	E = 0
d:
	m.G0 = b + 96
	return E
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		E = l
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		E = l
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		E = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = l
	goto d
e:
	if p == 0 {
		l = q
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		l = q
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = q
	goto c
g:
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		p = B
		q = C
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		p = B
		q = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = B
	q = C
	goto e
q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	bC = m.G1
	Fn10704(m, bC+78404, bz, bC+3421)
	a = m.M
	ae = 0
	if ad == ae {
		p = ac
		q = ae
		goto e
	}
	B = ac
	C = ae
	D = ad
	goto g
a:
	by = m.G1
	Fn10704(m, by+78404, h, by+3421)
	a = m.M
	B = g
	C = 0
	D = w
	goto g
s:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	g = bv
	h = bx
	goto a
h:
	ct = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[437])))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a9 == 0 {
		goto H
	}
	cv = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	d = cv
I:
	if d != 0 {
		goto J
	}
	ac = f
	L = j
	bz = 225
	ad = w
	goto q
i:
	a7 = m.G1
	Fn10704(m, a7+78404, 223, a7+3421)
	a = m.M
	l = 0
	goto c
j:
	bZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[436])))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ap == 0 {
		goto K
	}
	b1 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	r = b1
L:
	if r != 0 {
		goto M
	}
	aq = 0
	ac = aq
	L = i
	bz = 223
	ad = aq
	goto q
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto O
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, am, bX)
	a = m.M
	if bY == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	an = Fn10711(m, R)
	a = m.M
	if an == 0 {
		goto i
	}
	i = an
	goto j
P:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	ai = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[432])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[435])))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bR, R, bS)
	a = m.M
	if u == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		i = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	i = u
	goto j
o:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	k = G
	goto k
p:
	Q = 0
	bM = m.G1
	bN = Fn10893(m, l3, l1+l2<<2, b+80, Q, b+76, l2, O, bM+78473, Q)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bN < Q {
		goto P
	}
	if l2 != 0 {
		k = n
		goto k
	}
	if n != 0 {
		k = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 78473
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 106664
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+106044, b+48)
	a = m.M
	goto b
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto p
K:
	b2 = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	r = b2
	goto L
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G32
	if b3 == b4 {
		goto S
	}
	v = i
	s = 0
	av = b + 84
	aw = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ax = 0
	w = Fn10696(m, v, av, aw, ax)
	a = m.M
	if s == ax {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if w == 0 {
		goto i
	}
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[438])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto U
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, k, aE)
	a = m.M
	c = b7
V:
	I = 224
	if c != 0 {
		goto W
	}
	g = 0
	h = I
	goto a
S:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
X:
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
Y:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	v = S
	s = T
	av = b + 80
	aw = 2
	goto T
U:
	b8 = m.Env.PyObject_GetAttr(m, k, aE)
	a = m.M
	c = b8
	goto V
W:
	b9 = m.G26
	if c == b9 {
		goto w
	}
	ca = m.G14
	if c == ca {
		goto w
	}
	cb = m.G5
	if c != cb {
		goto Z
	}
w:
	cc = m.G26
	aI = base.B2i32(c == cc)
aa:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 0 {
		goto ab
	}
	if 1073741823 < o {
		goto x
	}
	aJ = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	cd = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[439])))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		e = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[439])))
	J = cf
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aM {
		e = J
		goto f
	}
	aN = aM + 1
	V = J
ad:
	*(*int32)(unsafe.Add(a, uint32(V))) = aN
	e = V
f:
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aP = 0
	x = m.Env.PyObject_VectorcallMethod(m, ch, b+80, int32(-2147483646), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto m
	}
	W = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		aS = W
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR
ae:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if x == 0 {
		g = aP
		h = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aU = b + 84
	aV = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[431])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[430])))
	if X != cj {
		goto af
	}
	aW = 24
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(K+aW)))
	if aX == 0 {
		goto y
	}
	cm = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aU, -2147483646, 0)
	a = m.M
	f = cm
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if f != 0 {
		goto ai
	}
	g = 0
	h = I
	goto a
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		g = aG
		h = I
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	Z = 0
	a6 = 224
	if a5 == Z {
		bv = Z
		bw = c
		bx = a6
		goto s
	}
	g = Z
	h = a6
	goto a
Z:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aH < aG {
		goto aj
	}
	aI = aH
	goto aa
ab:
	if 1073741823 < o {
		e = c
		goto f
	}
	aL = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if o == 1073741823 {
		e = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		aN = aL
		V = c
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = c
	goto ac
y:
	cn = m.Env.PyObject_VectorcallDict(m, K, aU, int32(-2147483646), int32(0))
	a = m.M
	f = cn
	goto ah
af:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if ck&8 == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aW = cl
	goto ag
ai:
	a0 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[432])))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[442])))
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, co, Y, cp)
	a = m.M
	if y == 0 {
		goto ak
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		j = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1 + 1
	j = y
	goto h
ak:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto A
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a2, cr)
	a = m.M
	if cs != 0 {
		goto al
	}
	g = f
	h = 225
	goto a
A:
	a3 = Fn10711(m, Y)
	a = m.M
	if a3 != 0 {
		j = a3
		goto h
	}
	g = f
	h = 225
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
H:
	cw = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	d = cw
	goto I
J:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	bc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[443])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[444])))
	cy = m.Env.PyObject_GetOptionalAttr(m, cx, bd, b+80)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z != 0 {
		goto am
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	cA = m.G1
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+77078, b)
	a = m.M
an:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(be <= 1073741823) {
		g = f
		h = 225
		goto a
	}
	bt = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	bu = 225
	if bt != 0 {
		g = f
		h = bu
		goto a
	}
	bv = f
	bw = d
	bx = bu
	goto s
am:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G32
	if cE == cF {
		goto ao
	}
	t = 0
	A = d
	bj = b + 80 | 4
	bk = -2147483645
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bl = 0
	bm = Fn10696(m, A, bj, bk, bl)
	a = m.M
	if t == bl {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if bm == 0 {
		goto aq
	}
	B = f
	C = bm
	D = w
	goto g
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
as:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	t = ab
	A = aa
	bj = b + 80
	bk = 4
	goto ap
aq:
	g = f
	h = 225
	goto a
}
func Fn10979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bM, b, ad, H, I, ae, J, af, K, ag, L, bN, bO, ah, bP int32
	var ai, bQ, aj, N, ak, bR, al, bS, am, O, bT, v, bU, bV, bW, w int32
	var an, ao, x, ap, aq, y, ar, P, Q, R, as, bX, at, bY, au, S int32
	var bZ, av, b0, aw, f, d, ax, b1, b2, b3, T, b4, p, ay, l, b5 int32
	var az, aA, aB, b6, b7, b8, z, aC, aD, A, aE, aF, aG, aH, b9, ca int32
	var cb, aI, g, cc, cd, U, V, aJ, aK, aL, aM, aN, aO, q, n, aP int32
	var c, aQ, aR, aS, aT, ce, cf, cg, ch, aU, aV, aW, aX, ci, W, cj int32
	var r, aY, aZ, ck, cl, cm, a0, a1, a2, a3, h, cn, co, X, Y, a4 int32
	var a5, a6, a7, o, a8, s, a9, ba, bb, bc, bd, be, bf, j, cp, bg int32
	var cq, bh, cr, cs, bi, bj, bk, ct, cu, cv, cw, bl, bm, cx, cy, bn int32
	var bo, Z, bp, bq, aa, i, cz, br, cA, bs, cB, cC, bt, bu, bv, ab int32
	var bw, cD, cE, cF, cG, bx, cH, by, cI, cJ, bz, bA, bB, B, C, bC int32
	var bD, e, bE, cK, D, ac, bF, k, E, bG, bH, F, bI, bJ, G, bK int32
	var bL, t int32
	var cL, cM int64
	_, _, _, _ = bW, b5, b8, cF
	u = 0
	bM = m.G0
	b = bM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ad = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == u {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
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
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70158
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	az = l + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto N
	}
	aA = 3
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto P
	}
	aB = l + 29040
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+106044, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aG = m.G1
	Fn10704(m, aG+70120, 599, aG+3421)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		t = k
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		t = k
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = k
	goto d
u:
	if 1073741823 < ac {
		k = D
		goto b
	}
	bF = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		k = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = D
	goto b
a:
	bE = m.G1
	Fn10704(m, bE+70120, e, bE+3421)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	D = 0
	ac = cK
	goto u
v:
	if aW == 0 {
		goto R
	}
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[432])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[448])))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ci, W, cj)
	a = m.M
	if r == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		h = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	h = r
w:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = m.G32
	if cn == co {
		goto T
	}
	o = 0
	a8 = b + 84
	s = h
	a9 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	ba = 0
	bb = Fn10696(m, s, a8, a9, ba)
	a = m.M
	if o == ba {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if bb != 0 {
		j = bb
		goto l
	}
	e = 601
	goto a
m:
	aV = m.G1
	Fn10704(m, aV+70120, 600, aV+3421)
	a = m.M
	k = 0
	goto b
n:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto V
	}
	aN = -2147483647
	aO = b + 84
	q = g
	n = 0
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aP = 0
	c = Fn10696(m, q, aO, aN, aP)
	a = m.M
	if n == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if c == 0 {
		goto m
	}
	ce = m.G26
	if f == ce {
		goto z
	}
	cf = m.G14
	if f == cf {
		goto z
	}
	cg = m.G5
	if f != cg {
		goto X
	}
z:
	ch = m.G26
	aW = base.B2i32(f == ch)
	goto v
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Z
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aH, ca)
	a = m.M
	if cb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn10711(m, T)
	a = m.M
	if aI == 0 {
		goto m
	}
	g = aI
	goto n
e:
	ax = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[432])))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[447])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b3, T, b4)
	a = m.M
	if p == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		g = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	g = p
	goto n
q:
	switch l2 + -1 {
	case 0:
		P = 0
		Q = u
		goto A
	case 1:
		aq = u
		goto B
	case 2:
		goto aa
	default:
		goto K
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	L = 0
	bN = m.G1
	bO = Fn10893(m, l3, l1+l2<<2, b+80, L, b+96, l2, H, bN+70158, L)
	a = m.M
	if bO < L {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		N = ah
		goto ab
	}
	bP = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ai {
		goto ac
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ai + 1
ac:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	N = aj
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		O = ak
		goto ad
	}
	bR = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < al {
		goto ae
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = al + 1
ae:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	O = am
ad:
	if l2 != 0 {
		f = N
		d = O
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bT != 0 {
		f = N
		d = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 70158
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 106664
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, v+106044, b+48)
	a = m.M
	goto f
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto r
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto s
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto t
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto aj
	}
	bX = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < at {
		goto ak
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	S = au
aj:
	if Q != 0 {
		f = S
		d = Q
		goto e
	}
	bZ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto al
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
al:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	f = S
	d = aw
	goto e
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	P = y
	Q = aq
	goto A
aa:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aq = x
	goto B
L:
	az = l + 8377
	goto M
N:
	aA = 1
	goto O
P:
	aB = l + 106664
	goto Q
V:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aN = 2
	aO = b + 80
	q = U
	n = V
	goto W
X:
	aU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aU {
		aW = aU
		goto v
	}
	e = 601
	goto a
l:
	cp = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[449])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if bh == 0 {
		goto aq
	}
	cr = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, j)
	a = m.M
	bi = cr
ar:
	if 0 <= bi {
		goto as
	}
	B = j
	C = 601
at:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		e = C
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = C
	goto a
R:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		j = a1
		goto l
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	j = a3
	goto l
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto D
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto au
	}
	e = 601
	goto a
D:
	a0 = Fn10711(m, W)
	a = m.M
	if a0 != 0 {
		h = a0
		goto w
	}
	e = 601
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
T:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a5 + 1
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	o = Y
	a8 = b + 80
	s = X
	a9 = 2
	goto U
aq:
	cs = m.Env.PyObject_SetAttr(m, c, bg, j)
	a = m.M
	bi = cs
	goto ar
as:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ct = m.G26
	if d == ct {
		goto G
	}
	cu = m.G14
	if d == cu {
		goto G
	}
	cv = m.G5
	if d != cv {
		goto ax
	}
G:
	cw = m.G26
	bm = base.B2i32(d == cw)
ay:
	if bm == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G27
	if cx != cy {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn < 1073741824 {
		bq = bn
		aa = d
		goto H
	}
	i = d
p:
	cz = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[450])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bs == 0 {
		goto aB
	}
	cB = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, i)
	a = m.M
	bt = cB
aC:
	if 0 <= bt {
		goto aD
	}
	B = i
	C = 602
	goto at
ax:
	bl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto ay
	}
	e = 602
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
	i = aa
	goto p
az:
	Z = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		i = Z
		goto p
	}
	bq = bp
	aa = Z
	goto H
aA:
	bo = m.Env.PyNumber_Long(m, d)
	a = m.M
	if bo != 0 {
		i = bo
		goto p
	}
	e = 602
	goto a
aB:
	cC = m.Env.PyObject_SetAttr(m, c, br, i)
	a = m.M
	bt = cC
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ab != 0 {
		goto aE
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 58888
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bw+67147, b+32)
	a = m.M
aF:
	e = 603
	goto a
aE:
	cG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[451])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if by == 0 {
		goto aG
	}
	cI = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, ab)
	a = m.M
	bz = cI
aH:
	if bz < 0 {
		goto aF
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA <= 1073741823 {
		goto aI
	}
	k = c
	goto b
aG:
	cJ = m.Env.PyObject_SetAttr(m, c, bx, ab)
	a = m.M
	bz = cJ
	goto aH
aI:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	D = c
	ac = bB
	goto u
}
func Fn12168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, at, bU, X, Y, au, Z, av, bV, bW, aw, bX, ax, bY, ay int32
	var aa, bZ, F, b0, b1, b2, G, az, aA, H, aB, ab, ac, aC, b3, aD int32
	var b4, aE, l, f, aF, b5, b6, aG, b7, aH, b8, v, b9, aI, aJ, aK int32
	var ca, cb, cc, I, aL, aM, aN, cd, g, ce, aO, cf, cg, aP, aQ, ch int32
	var aR, aS, ci, J, ad, aT, K, cj, aU, ck, aV, cl, c, cm, aW, cn int32
	var aX, co, cp, n, aY, aZ, a0, a1, a2, ae, cq, cr, a3, cs, ct, x int32
	var L, a4, a5, a6, af, cu, ag, cv, a7, cw, cx, cy, cz, d, a8, a9 int32
	var e, ba, ah, N, O, P, Q, cA, ai, bb, bc, aj, bd, be, cB, bf int32
	var bg, bh, ak, bi, o, bj, cC, cD, cE, al, cF, cG, bk, cH, bl, cI int32
	var cJ, cK, cL, p, bm, bn, cM, cN, q, bo, bp, cO, am, cP, an, bq int32
	var br, R, bs, cQ, cR, S, bt, bu, bv, bw, cS, cT, bx, T, ao, ap int32
	var aq, ar, by, bz, as, r, w, s, t, u, bA, bB, bC, bD, bE, bF int32
	var bG, bH, y, z, A, h, i, j, k, bI, B, C, U, D, bJ, bK int32
	var bL, bM, bN, bO, V, bP, bQ, W, bR, bS, E int32
	var cU int64
	_, _, _ = b2, b9, cc
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	cU = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	if l3 == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto g
	}
	if X == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 9421
	b9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aI = v + 7696
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 1 {
		goto P
	}
	aJ = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	if l2 < 1 {
		goto R
	}
	aK = v + 29040
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+106044, b)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	aN = m.G1
	Fn11761(m, aN+9365, 1835, aN+1278)
	a = m.M
	E = 0
d:
	m.G0 = b + 80
	return E
r:
	if D == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		E = C
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		E = C
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		E = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = C
	goto d
a:
	bI = m.G1
	Fn11761(m, bI+9365, i, bI+1278)
	a = m.M
	B = h
	C = 0
	U = j
	D = k
	goto r
b:
	h = 0
	i = y
	j = z
	k = A
	goto a
t:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	y = bF
	z = bG
	A = bH
	goto b
e:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if r == 0 {
		y = s
		z = t
		A = u
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		y = s
		z = t
		A = u
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		h = 0
		i = s
		j = t
		k = u
		goto a
	}
	bE = r
	bF = s
	bG = t
	bH = u
	goto t
v:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	as = 0
	if ao == as {
		h = as
		i = ap
		j = aq
		k = ar
		goto a
	}
	r = as
	w = ao
	s = ap
	t = aq
	u = ar
	goto e
x:
	cm = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[454])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aX == 0 {
		goto T
	}
	co = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, aW)
	a = m.M
	n = co
U:
	if n != 0 {
		goto V
	}
	aY = 0
	h = aY
	i = 1852
	j = c
	k = aY
	goto a
y:
	ce = m.G5
	if g != 0 {
		goto W
	}
	aO = 0
	h = aO
	i = 1850
	j = ce
	k = aO
	goto a
X:
	cd = m.Env.PyObject_GetAttr(m, f, aG)
	a = m.M
	g = cd
	goto y
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
Y:
	b5 = m.G5
	if l != b5 {
		c = l
		goto x
	}
	b6 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[455])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aH == 0 {
		goto X
	}
	b8 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	g = b8
	goto y
o:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto z
	case 1:
		goto Z
	default:
		goto M
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
p:
	bV = m.G1
	bW = Fn11947(m, l3, l1+l2<<2, b+64, b+56, l2, X, bV+9421)
	a = m.M
	if bW < 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw != 0 {
		aa = aw
		goto aa
	}
	bX = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ax {
		goto ab
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ax + 1
ab:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	aa = ay
aa:
	if l2 != 0 {
		l = aa
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bZ != 0 {
		l = aa
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 9421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 106664
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, F+106044, b+32)
	a = m.M
	goto g
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	goto p
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto q
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ab != 0 {
		l = ab
		goto f
	}
	b3 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aD {
		goto af
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aD + 1
af:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	l = aE
	goto f
Z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	ab = H
	goto z
N:
	aI = v + 8377
	goto O
P:
	aJ = 1
	goto Q
R:
	aK = v + 106664
	goto S
W:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G27
	if cf != cg {
		goto ah
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP <= 1073741823 {
		goto ai
	}
	K = g
l:
	cj = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aU {
		goto A
	}
	ck = m.G5
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV
	if aV != 0 {
		goto A
	}
	cl = m.G5
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	c = K
	goto x
B:
	if 1073741823 < ad {
		K = J
		goto l
	}
	aT = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		K = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	K = J
	goto l
ah:
	ch = m.G5
	aR = m.Env.PyNumber_Long(m, g)
	a = m.M
	if aR != 0 {
		goto aj
	}
	aS = 0
	T = g
	ao = aS
	ap = 1850
	aq = ch
	ar = aS
	goto v
ai:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	J = g
	ad = aQ
	goto B
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aR
	ad = ci
	goto B
T:
	cp = m.Env.PyObject_GetAttr(m, f, aW)
	a = m.M
	n = cp
	goto U
V:
	aZ = 0
	a0 = Fn11992(m, c, n)
	a = m.M
	if !(aZ <= a0) {
		r = aZ
		w = n
		s = 1852
		t = c
		u = 0
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if a0 == 0 {
		goto ak
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	a3 = 1853
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	x = Fn11754(m, ct, b+68, -2147483647)
	a = m.M
	if x == ae {
		y = a3
		z = c
		A = ae
		goto b
	}
	L = 0
	Fn11795(m, x, L, L, L)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		y = a3
		z = c
		A = L
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	a6 = 1853
	af = 0
	if a5 != 0 {
		h = af
		i = a6
		j = c
		k = af
		goto a
	}
	bE = x
	bF = a6
	bG = c
	bH = af
	goto t
ak:
	cu = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[457])))
	cv = m.G5
	if ag == cv {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	cx = m.G33
	if a7 == cx {
		goto D
	}
	if cw&268435456 == 0 {
		goto D
	}
al:
	cy = m.Env.PyNumber_Remainder(m, ag, c)
	a = m.M
	d = cy
am:
	if d != 0 {
		goto an
	}
	a8 = 0
	h = a8
	i = 1855
	j = c
	k = a8
	goto a
D:
	cz = m.Env.PyUnicode_Format(m, ag, c)
	a = m.M
	d = cz
	goto am
an:
	a9 = 0
	e = m.Env.PyList_New(m, a9)
	a = m.M
	if e == 0 {
		h = a9
		i = 1856
		j = c
		k = d
		goto a
	}
	ba = b + 68
	ah = -4
	N = 0
	O = 4
ao:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = ah + 4
	if Q < P {
		goto ap
	}
	cA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[458])))
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= bb {
		o = ai
		goto m
	}
	ak = ai
	bi = bb
aq:
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
	o = ak
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bj = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[460])))
	cE = m.G27
	al = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if cD != al {
		goto ar
	}
	bk = 24
as:
	cH = m.G27
	bl = *(*int32)(unsafe.Add(a, uint32(cH+bk)))
	if bl == 0 {
		goto E
	}
	cI = m.G27
	cJ = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, cI, ba, -2147483646, 0)
	a = m.M
	p = cJ
at:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if p == 0 {
		goto G
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[461])))
	q = m.Env.PyUnicode_Format(m, cN, p)
	a = m.M
	if q != 0 {
		goto au
	}
	T = p
	ao = e
	ap = 1856
	aq = c
	ar = d
	goto v
G:
	r = 0
	w = e
	s = 1856
	t = c
	u = d
	goto e
av:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bs + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	S = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if S != 0 {
		goto ax
	}
	h = e
	i = 1858
	j = c
	k = d
	goto a
ay:
	r = q
	w = e
	s = 1856
	t = c
	u = d
	goto e
ap:
	if N != 0 {
		goto I
	}
	if uint32(ah+8) < uint32(P) {
		goto I
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc < 1073741824 {
		ak = d
		bi = bc
		goto aq
	}
	o = d
	goto m
I:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = int32(uint32(aj)>>2) & 7
	if aj&32 == 0 {
		goto az
	}
	if aj&64 != 0 {
		goto aA
	}
	be = 28
aB:
	bf = d + be
aC:
	if P < O {
		goto aD
	}
	bg = O
aE:
	bh = m.Env.PyUnicode_FromKindAndData(m, bd, bf+bd*Q, bg+N)
	a = m.M
	if bh != 0 {
		o = bh
		goto m
	}
	goto G
az:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = cB
	goto aC
aA:
	be = 20
	goto aB
aD:
	bg = P
	goto aE
E:
	cK = m.G27
	cL = m.Env.PyObject_VectorcallDict(m, cK, ba, int32(-2147483646), int32(0))
	a = m.M
	p = cL
	goto at
ar:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al)+85)))
	if cF&8 == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)+28))
	bk = cG
	goto as
au:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cO <= am {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am + 1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cP+am<<2))) = q
	R = 0
n:
	if R != 0 {
		goto ay
	}
	if 27 < uint32(Q) {
		goto av
	}
	ah = Q
	N = N + -4
	O = O + 4
	goto ao
aF:
	an = m.Env.PyList_Append(m, e, q)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		R = an
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		R = an
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	R = an
	goto n
ax:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[463])))
	bx = m.Env.PyUnicode_Join(m, cT, S)
	a = m.M
	if bx != 0 {
		B = S
		C = bx
		U = c
		D = d
		goto r
	}
	h = S
	i = 1859
	j = c
	k = d
	goto a
}
func Fn12292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b7, b, b8, af, ag, aE, ah, b9, ca, q, U, cb, cc, cd, V int32
	var aF, g, ce, u, cf, cg, W, ch, ci, cj, aG, aH, ai, ck, cl, cm int32
	var cn, aI, h, co, cp, cq, cr, cs, aj, aJ, aK, aL, aM, ct, aN, cu int32
	var ak, l, cv, cw, c, v, aO, aP, aQ, cx, cy, w, x, aR, aS, al int32
	var am, aT, aU, n, X, Y, i, an, cz, cA, r, aV, Z, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, cB, ao, a7, cC, cD, a8, cE, ap int32
	var cF, y, a9, ba, cG, cH, cI, bb, bc, bd, be, o, cJ, aq, bf, aa int32
	var cK, cL, cM, bg, f, bh, bi, cN, bj, ar, ab, cO, cP, cQ, bk, j int32
	var as, cR, cS, bl, cT, cU, at, bm, bn, bo, bp, bq, br, bs, au, cV int32
	var d, ac, bt, bu, cW, bv, bw, bx, t, av, z, A, aw, by, cX, bz int32
	var bA, bB, cY, bC, bD, bE, bF, bG, bH, bI, cZ, c0, B, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, c1, c2, c3, bR, bS, e, bT, bU, ax, ay, az int32
	var aA, aB, C, D, E, F, G, bV, bW, s, H, I, J, bX, bY, K int32
	var L, N, bZ, b0, O, ad, b1, aC, P, Q, R, b2, b3, p, k, ae int32
	var b4, b5, b6, S, T int32
	var c4 int64
	_, _ = cd, cj
	aD = 0
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	b8 = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	if l3 == aD {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 88386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 106664
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, W+106044, b)
	a = m.M
b:
	b6 = m.G1
	Fn12229(m, b6+88381, 389, b6+3254)
	a = m.M
	S = 0
	T = b
d:
	m.G0 = T + 80
	return S
c:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if ae == 0 {
		S = p
		T = k
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		S = p
		T = k
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5
	if b5 != 0 {
		S = p
		T = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = p
	T = k
	goto d
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		p = Q
		k = R
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		p = Q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	p = Q
	k = R
	goto c
e:
	b1 = m.G1
	Fn12229(m, b1+88381, ad, b1+3254)
	a = m.M
	aC = 0
	if O == aC {
		p = aC
		k = b
		goto c
	}
	P = O
	Q = aC
	R = b
	goto i
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		O = K
		ad = L
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		O = K
		ad = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	ad = L
	goto e
f:
	if s == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if J == 0 {
		O = H
		ad = I
		goto e
	}
	K = H
	L = I
	N = J
	goto j
l:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		s = C
		H = D
		I = E
		J = G
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		s = C
		H = D
		I = E
		J = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = C
	H = D
	I = E
	J = G
	goto f
u:
	if aA == 0 {
		s = ax
		H = ay
		I = az
		J = aB
		goto f
	}
	C = ax
	D = ay
	E = az
	F = aA
	G = aB
	goto l
v:
	bU = 0
	C = bU
	D = ar
	E = bj
	F = f
	G = bU
	goto l
a:
	bT = m.G1
	Fn12229(m, bT+88381, e, bT+3254)
	a = m.M
	p = 0
	k = b
	goto c
w:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ax = 0
	ay = 0
	az = 395
	aA = f
	aB = j
	goto u
y:
	c1 = m.G1
	c2 = m.G40
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+58366)
	a = m.M
	goto w
z:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	e = bP
	goto a
m:
	cJ = m.G1
	aq = 0
	bf = 395
	aa = m.Env.PyObject_Repr(m, o)
	a = m.M
	if aa == aq {
		K = aq
		L = bf
		N = o
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[465])))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cM = m.G33
	if cL == cM {
		f = aa
		goto O
	}
	bg = Fn12293(m, aa, cK)
	a = m.M
	if bg == 0 {
		K = aq
		L = bf
		N = o
		goto j
	}
	f = bg
O:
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
	cN = m.G1
	bj = 395
	ar = 0
	ab = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ab == ar {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[465])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cQ = m.G33
	if cP == cQ {
		j = ab
		goto P
	}
	bk = Fn12293(m, ab, cO)
	a = m.M
	if bk == 0 {
		goto v
	}
	j = bk
P:
	as = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = 25
	bm = cT + cU + at
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = 31
	bp = 2
	bq = 7
	br = bn<<(uint(at)%32)>>(uint(bo)%32) + int32(uint32(bn)>>(uint(bp)%32))&bq | (bl<<(uint(at)%32)>>(uint(bo)%32) + int32(uint32(bl)>>(uint(bp)%32))&bq)
	bs = 4
	if br < bs {
		goto Q
	}
	au = bs
R:
	cV = *(*int32)(unsafe.Add(a, uint32(as+694624+au<<2)))
	d = m.Env.PyUnicode_New(m, bm, cV)
	a = m.M
	if d != 0 {
		goto S
	}
	C = 0
	D = ar
	E = bj
	F = f
	G = j
	goto l
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		e = aN
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	be = 391
	if bd == 0 {
		bP = be
		bQ = l
		goto z
	}
	e = be
	goto a
U:
	a8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[468])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[469])))
	cF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cE, ap, cF)
	a = m.M
	if y == 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		o = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a9 + 1
	o = y
	goto m
g:
	aM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	aN = 391
	cu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[471])))
	ak = 0
	l = Fn12224(m, cu, b+64, 1, ak, ak)
	a = m.M
	if l == ak {
		e = aN
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[470])))
	c = Fn12225(m, l, cw)
	a = m.M
	if c == 0 {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
W:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G32
	if cx == cy {
		goto X
	}
	n = c
	X = b + 68
	Y = -2147483647
	i = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	an = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[474])))
	if r == 0 {
		a3 = n
		a4 = i
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
Z:
	Z = m.Env.PyObject_Vectorcall(m, n, X, Y, r)
	a = m.M
	if i == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if Z != 0 {
		goto aa
	}
	a2 = 0
	a3 = a2
	a4 = a2
Y:
	ax = a3
	ay = c
	az = 393
	aA = a4
	aB = 0
	goto u
E:
	if aL == 0 {
		goto U
	}
	goto g
h:
	aI = 390
	h = m.Env.PyObject_RichCompare(m, g, u, int32(2))
	a = m.M
	if h == 0 {
		e = aI
		goto a
	}
	co = m.G26
	if h == co {
		goto F
	}
	cp = m.G14
	if h == cp {
		goto F
	}
	cq = m.G5
	if h != cq {
		goto ab
	}
F:
	cr = m.G26
	aj = base.B2i32(h == cr)
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if aj < 0 {
		e = aI
		goto a
	}
	aL = aj
	goto E
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G25
	if ai == ck {
		goto h
	}
	cl = m.G27
	if ai != cl {
		goto ae
	}
	if g == u {
		goto g
	}
	goto h
af:
	if q == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	ce = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[472])))
	cf = m.G5
	if u != cf {
		goto ad
	}
	cg = m.G5
	if g != cg {
		goto h
	}
	goto g
s:
	if l2 != 1 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	g = V
	goto q
t:
	ah = 0
	b9 = m.G1
	ca = Fn12269(m, l3, l1+l2<<2, b+64, ah, b+52, l2, af, b9+88386, ah)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca < ah {
		goto af
	}
	if l2 != 0 {
		g = q
		goto q
	}
	if q != 0 {
		g = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 88386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 106664
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, U+106044, b+32)
	a = m.M
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	goto t
ae:
	cm = m.G33
	if ai != cm {
		goto h
	}
	if g == u {
		goto g
	}
	cn = m.Env.PyUnicode_Equal(m, g, u)
	a = m.M
	aL = base.B2i32(cn != 0)
	goto E
ab:
	cs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aj = cs
	goto ac
X:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
aj:
	al = 2
	am = b + 64
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		n = w
		X = am
		Y = al
		i = x
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		n = w
		X = am
		Y = al
		i = x
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = w
	X = am
	Y = al
	i = x
	goto o
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	cB = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[475])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		P = c
		Q = ao
		R = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[475])))
	P = c
	Q = cD
	R = b
	goto i
V:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	cG = m.G20
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, ba, cH)
	a = m.M
	if cI != 0 {
		goto ak
	}
	e = 395
	goto a
I:
	bb = Fn12231(m, ap)
	a = m.M
	if bb != 0 {
		o = bb
		goto m
	}
	e = 395
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
S:
	ac = au >> 1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bt&32 == 0 {
		goto al
	}
	if bt&64 != 0 {
		goto am
	}
	bu = 28
an:
	bv = d + bu
ao:
	bw = int32(base.Ui32(int32(2147483647)) >> (uint(ac) % 32))
	if bw < bm {
		goto y
	}
	bx = 0
	t = bx
	av = bx
ap:
	z = *(*int32)(unsafe.Add(a, uint32(b+64+av)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		bC = t
		goto aq
	}
	if bw-A < t {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aw&32 == 0 {
		goto ar
	}
	if aw&64 != 0 {
		goto as
	}
	by = 28
at:
	bz = z + by
au:
	if int32(uint32(aw)>>2)&7 != int32(1)<<(uint(ac)%32) {
		goto av
	}
	bA = A << (uint(ac) % 32)
	if bA == 0 {
		goto r
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(t<<(uint(ac)%32))), bz, bA)
r:
	bC = A + t
aq:
	bD = av + 4
	if bD != 16 {
		t = bC
		av = bD
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cZ = m.G4
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	B = Fn12228(m, c0, b+60, -2147483647, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bL = 395
	if B == 0 {
		e = bL
		goto a
	}
	Fn12291(m, B)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		e = bL
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	bO = 395
	if bN != 0 {
		e = bO
		goto a
	}
	bP = bO
	bQ = B
	goto z
Q:
	au = br
	goto R
al:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = cW
	goto ao
am:
	bu = 20
	goto an
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bz = cX
	goto au
as:
	by = 20
	goto at
av:
	bB = 0
	cY = m.Env.PyUnicode_CopyCharacters(m, d, t, z, bB, A)
	a = m.M
	if cY < bB {
		goto w
	}
	goto r
	goto r
}
