//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p106"
	"unsafe"
)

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
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	cH = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 75744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29060
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, C+106803, b)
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
	Fn780(m, bF+75717, 1601, bF+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 75744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29060
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+106803, b+32)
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
	bO = Fn927(m, l3, am, b+56, Z, b+72, l2, B, bN+75744, Z)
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
	bJ = Fn927(m, l3, am, b+56, W, b+72, l2, B, bI+75744, W)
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
	Fn780(m, bw+75717, j, bw+2244)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	ad = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[5])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[6])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3])))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[8])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[9])))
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
	m.Env.PyErr_SetString(m, cx, cv+53319)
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[9])))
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
	an = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	H = Fn1194(m, b+108, b+112, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	I = Fn1194(m, b+104, b+112, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	J = Fn1194(m, b+100, b+112, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	K = Fn1194(m, b+96, b+112, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = K
	if K == 0 {
		goto a
	}
	x = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	L = Fn1194(m, b+92, b+112, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	N = Fn1194(m, b+88, b+112, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	O = Fn1194(m, b+84, b+112, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	P = Fn1194(m, b+80, b+112, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63]))) = P
	if P == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	Q = Fn1194(m, b+76, b+112, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = Q
	if Q == 0 {
		goto a
	}
	l = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	R = Fn1194(m, b+72, b+112, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	S = Fn1194(m, b+68, b+112, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	db = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(db, int64(32))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	T = Fn1194(m, b+64, b+112, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93]))) = T
	if T == 0 {
		goto a
	}
	f = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	U = Fn1194(m, b+60, b+112, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = U
	if U == 0 {
		goto a
	}
	z = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	V = Fn1194(m, b+56, b+112, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105]))) = V
	if V == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	W = Fn1194(m, b+52, b+112, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108]))) = W
	if W == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[110])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	X = Fn1194(m, b+48, b+112, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	dc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dc
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	Y = Fn1194(m, b+44, b+112, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	Z = Fn1194(m, b+40, b+112, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	aa = Fn1194(m, b+36, b+112, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124]))) = aa
	if aa == 0 {
		goto a
	}
	C = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	ab = Fn1194(m, b+32, b+112, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128]))) = ab
	if ab == 0 {
		goto a
	}
	h = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	ac = Fn1194(m, b+28, b+112, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))) = ac
	if ac == 0 {
		goto a
	}
	n = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	ad = Fn1194(m, b+24, b+112, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	ae = Fn1194(m, b+20, b+112, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143]))) = ae
	if ae == 0 {
		goto a
	}
	o = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	af = Fn1194(m, b+16, b+112, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))) = af
	if af == 0 {
		goto a
	}
	w = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	ag = Fn1194(m, b+12, b+112, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152]))) = ag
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
	cB = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107423
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, L+106803, b)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[154])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[155])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[156])))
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
	t = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107423
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+106803, b+32)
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
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154])))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[155])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[154])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[160])))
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
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cg, b, ch, af, ag, aI, ah, ci, cj, u, O, ck, cl, cm, P int32
	var aJ, k, aK, j, Q, cn, co, cp, aL, aM, cq, aN, cr, aO, cs, ct int32
	var e, aP, aQ, cu, cv, aR, aS, aT, R, cw, aU, ai, aj, aV, cx, S int32
	var ak, T, U, aW, V, d, y, aX, v, g, h, cy, cz, aY, cA, al int32
	var aZ, am, a0, an, a1, ao, a2, a3, cB, cC, cD, ap, a4, a5, a6, a7 int32
	var a8, a9, ba, c, bb, cE, cF, bc, bd, W, be, cG, bf, aq, bg, bh int32
	var z, cH, cI, cJ, cK, ar, bi, bj, cL, cM, cN, X, bk, as, bl, bm int32
	var at, bn, A, B, bo, bp, f, bq, br, cO, au, w, C, bs, cP, cQ int32
	var bt, bu, bv, bw, bx, l, n, by, bz, bA, bB, cR, bC, cS, bD, cT int32
	var cU, i, bE, av, bF, cV, cW, x, bG, aw, bH, bI, bJ, cX, ax, cY int32
	var ay, bK, bL, Y, az, aA, bM, bN, bO, cZ, bP, bQ, c0, c1, c2, Z int32
	var bR, bS, bT, bU, aa, ab, ac, ad, bV, aB, D, aC, aD, aE, aF, aG int32
	var bW, bX, E, F, G, H, I, J, bY, bZ, o, p, q, r, s, t int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, K, cc, L, ae int32
	var cd, ce, cf, N int32
	var c3 int64
	_, _, _, _, _ = cm, cp, cK, cN, c2
	aH = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ch = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 23998
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 107423
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+106803, b+48)
	a = m.M
a:
	cf = m.G1
	Fn2591(m, cf+23976, 484, cf+2886)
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
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		N = L
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		N = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = L
	goto c
b:
	cc = m.G1
	Fn2591(m, cc+23976, K, cc+2886)
	a = m.M
	L = aK
	goto w
Q:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[162])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto R
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, k, aN)
	a = m.M
	e = cs
S:
	if e != 0 {
		goto T
	}
	aP = 0
	ai = aP
	aj = aP
x:
	aV = 0
	o = ai
	p = 493
	q = 0
	r = aj
	s = aV
	t = aV
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if o == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		K = p
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		K = p
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		K = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	K = p
	goto b
U:
	if u == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
m:
	aK = 0
	j = m.Env.PyList_New(m, aK)
	a = m.M
	if j != 0 {
		goto Q
	}
	K = 492
	goto b
u:
	if l2 != 1 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	k = P
	goto m
v:
	ah = 0
	ci = m.G1
	cj = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, ci+23998, ah)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cj < ah {
		goto U
	}
	if l2 != 0 {
		k = u
		goto m
	}
	if u != 0 {
		k = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 23998
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 107423
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, O+106803, b+80)
	a = m.M
	goto a
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto v
R:
	ct = m.Env.PyObject_GetAttr(m, k, aN)
	a = m.M
	e = ct
	goto S
e:
	aX = 0
	v = V
	g = aX
	h = aX
X:
	if y != 0 {
		goto Y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cy != cz {
		goto Z
	}
	if aY <= v {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cA+v<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		an = al
		a1 = aZ
		goto z
	}
	ao = al
A:
	ba = v + 1
	c = ao
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G13
	if bb == cE {
		goto ab
	}
	cF = m.G11
	if bb != cF {
		goto ac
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
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = be + 1
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = cG
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bg <= 1073741823 {
		bm = W
		at = aq
		bn = bg
		goto C
	}
	A = W
	B = aq
D:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		l = A
		n = B
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp == 0 {
		bv = c
		bw = A
		bx = B
		goto E
	}
	l = A
	n = B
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
	cR = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[163])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bD == 0 {
		goto ae
	}
	cT = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, k, bC)
	a = m.M
	i = cT
af:
	bE = 492
	av = 0
	if i == av {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	x = m.Env.PyObject_VectorcallMethod(m, cW, b+112, int32(-2147483645), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto p
	}
	aw = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		bI = aw
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH
ah:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if x == 0 {
		goto F
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cX <= ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax + 1
	cY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cY+ax<<2))) = x
	Y = 0
q:
	az = 0
	if Y == az {
		v = ba
		g = l
		h = n
		goto X
	}
	aB = x
	D = l
	aC = n
	aD = bE
	aE = av
	aF = az
	aG = az
G:
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	E = aC
	F = aB
	G = aD
	H = aE
	I = aF
	J = aG
aj:
	if E == 0 {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		o = F
		p = G
		q = H
		r = d
		s = I
		t = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = F
	p = G
	q = H
	r = d
	s = I
	t = J
	goto d
I:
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
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	S = -1
	ak = cx
	T = R
	U = aU
	goto I
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G11
	if aQ == cu {
		goto al
	}
	cv = m.G13
	if aQ != cv {
		goto am
	}
al:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto an
	}
	V = 0
	d = e
	y = 0
	goto e
am:
	R = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if R != 0 {
		goto ao
	}
	ai = e
	aj = 0
	goto x
an:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	S = aT
	ak = aS
	T = e
	U = aT
	goto I
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cw)+112))
	if aU != 0 {
		goto ak
	}
	ai = e
	aj = R
	goto x
r:
	bV = 493
	if g == 0 {
		E = h
		F = aa
		G = bV
		H = ab
		I = ac
		J = ad
		goto aj
	}
	aB = aa
	D = g
	aC = h
	aD = bV
	aE = ab
	aF = ac
	aG = ad
	goto G
J:
	aa = 0
	ab = bS
	ac = bT
	ad = bU
	goto r
h:
	bR = 0
	aa = c
	ab = bR
	ac = bR
	ad = Z
	goto r
K:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	cZ = Fn2729(m)
	a = m.M
	if cZ != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = m.G1
	if w != 0 {
		goto aq
	}
	bQ = 29060
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	c0 = m.G34
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bP+55889, b+32)
	a = m.M
ap:
	bS = w
	bT = 0
	bU = 0
	goto J
as:
	aA = 0
	aB = aA
	D = l
	aC = n
	aD = bE
	aE = av
	aF = aA
	aG = aA
	goto G
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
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
	L = j
	goto w
Y:
	a2 = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		ba = v
		c = a2
		goto aa
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = Fn2615(m, a3, cC)
	a = m.M
	if cD != 0 {
		goto at
	}
	ap = 0
	bS = ap
	bT = ap
	bU = ap
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto A
Z:
	if aY <= v {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto A
	}
	an = am
	a1 = a0
	goto z
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	l = bw
	n = bx
	goto g
ac:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto au
	}
	Z = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bn + 1
	A = bm
	B = at
	goto D
av:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bk + 1
aw:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bl {
		A = X
		B = as
		goto D
	}
	bm = X
	at = as
	bn = bl
	goto C
B:
	if z < 3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+106887, b)
	a = m.M
	Z = 0
	goto h
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh == 2 {
		goto av
	}
	z = bh
	goto B
ax:
	ar = 0
	if z < ar {
		Z = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	bi = m.G1
	if z == 1 {
		goto ay
	}
	bj = 29060
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bi+55889, b+16)
	a = m.M
	Z = ar
	goto h
ay:
	bj = 107423
	goto az
au:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	w = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w == 0 {
		bM = 0
		goto K
	}
	C = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		bM = 1
		goto K
	}
	bs = 0
	cP = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn2728(m, cP, 2)
	a = m.M
	if !(bs <= cQ) {
		aa = bs
		ab = w
		ac = f
		ad = C
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		l = w
		n = C
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		l = w
		n = C
		goto g
	}
	bv = f
	bw = w
	bx = C
	goto E
ae:
	cU = m.Env.PyObject_GetAttr(m, k, bC)
	a = m.M
	i = cU
	goto af
F:
	goto as
ai:
	ay = m.Env.PyList_Append(m, j, x)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		Y = ay
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		Y = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	Y = ay
	goto q
aq:
	bQ = 107423
	goto ar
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
	c6 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[161])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 21168
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 107423
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+106803, b+48)
	a = m.M
a:
	ci = m.G1
	Fn2591(m, ci+21146, 495, ci+2886)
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
	Fn2591(m, cf+21146, K, cf+2886)
	a = m.M
	L = aK
	goto w
R:
	ct = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[162])))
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
	cm = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, cl+21168, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 21168
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 107423
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, O+106803, b+80)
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
	bC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[163])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[164])))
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
	bT = 29060
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + bT
	c3 = m.G34
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bS+55889, b+32)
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
	cN = m.Env.PyErr_Format(m, cM, cK+106887, b)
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
	bj = 29060
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cO = m.G34
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, bi+55889, b+16)
	a = m.M
	Z = ar
	goto h
aA:
	bj = 107423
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
	bT = 107423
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
	cD = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 59941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29060
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, y+106803, b)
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
	Fn3552(m, bT+59911, 193, bT+3459)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 59941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29060
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+106803, b+32)
	a = m.M
	goto e
b:
	cs = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[171])))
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
	d = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[172])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[173])))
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
	x = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[170])))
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
	bW = Fn3650(m, l3, l1+l2<<2, b+64, b+112, l2, U, bV+59941)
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
	p = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[170])))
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
	Fn3552(m, bh+59911, 207, bh+3459)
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
func Fn5009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 23219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29060
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106803, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn4659(m, aa+23192, 1004, aa+1823)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 23219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29060
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+106803, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn5010(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn4926(m, l3, D, b+64, b+80, l2, j, ah+23219)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn4926(m, l3, D, b+64, b+80, l2, j, ac+23219)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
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
	cC = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[178])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107423
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+106803, b)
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
	Fn7155(m, aF+84761, 256, aF+2472)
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
	Fn7155(m, bu+84761, f, bu+2472)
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
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[179])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[181])))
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
	bI = Fn7261(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bH+87280)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107423
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, w+106803, b+32)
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
	bd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[182])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[179])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[183])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[184])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[185])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[186])))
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
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bG = m.Env.PyErr_Format(m, bF, X+67870, b)
	a = m.M
F:
	br = m.G1
	Fn8882(m, br+41688, 638, br+1770)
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
	u = Fn8870(m, B, ae, ad)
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
	bO = m.Env.PyErr_Format(m, bN, aj+67870, b+32)
	a = m.M
M:
	j = 639
	k = 0
a:
	bm = m.G1
	Fn8882(m, bm+41688, j, bm+1770)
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
	Fn8882(m, bi+41688, z, bi+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 48632
	cr = m.G17
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a2+67870, b+96)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 77763
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, aR+67870, b+16)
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
	Fn8882(m, aU+41688, 638, aU+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 53525
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, aL+67870, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw + 53525
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, aw+67870, b+64)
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
	d = Fn8870(m, C, ap, aq)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax + 17767
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, ax+67870, b+128)
	a = m.M
	goto d
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 24879
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+67870, b+80)
	a = m.M
	j = 643
	k = d
	goto a
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G27
	b1 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[187])))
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
	x = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[187])))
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
	m.Env.PyErr_SetString(m, cA, cy+53319)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba + 72334
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, ba+67870, b+112)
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
		m.Env.PyErr_SetString(m, cH, cF+71457)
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
func Fn9182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 90758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 107423
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, G+106803, b)
	a = m.M
a:
	bp = m.G1
	Fn8882(m, bp+90122, 1077, bp+1770)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
p:
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[189])))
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
	bJ = Fn8872(m, y, bI)
	a = m.M
	if bJ != 0 {
		goto B
	}
	aD = 1079
C:
	Fn8873(m, y, j, i, k)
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
	Fn8882(m, bk+90122, x, bk+1770)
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
	bt = Fn9043(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bs+90758, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 90758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107423
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, E+106803, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[190])))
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
	Fn8882(m, W+90122, 1079, W+1770)
	a = m.M
	Fn9094(m, y, b+108, b+104, b+100)
	a = m.M
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8871(m, u, b+96, b+92, b+88)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[191])))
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
	bP = Fn8872(m, u, bO)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[192])))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		aA = Y
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[192])))
	aA = bS
T:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8873(m, u, bT, bU, bV)
	a = m.M
	aB = aA
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8841(m, bZ)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8841(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8841(m, b1)
	a = m.M
	Fn8873(m, y, j, i, k)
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
	Fn8873(m, u, b2, b3, b4)
	a = m.M
	aD = 1082
	goto C
R:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8841(m, bW)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8841(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8841(m, bY)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[190])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = 25
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = Fn9097(m, b+64, 3, cA+aL, aM<<(uint(aL)%32)>>31+int32(uint32(aM)>>2)&7)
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[195])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[195])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[195])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197])))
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
	a3 = Fn9097(m, b+64, 5, cM+cN+35, aX<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(aX)>>(uint(a0)%32))&a1|(a2<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(a2)>>(uint(a0)%32))&a1))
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
	aa = Fn9105(m, B, cG)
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
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, c, ai, bh, D, aj, K, ak, L, al, N, bi, bj, O, am, P int32
	var an, E, bk, bl, bm, Q, bn, bo, ao, R, S, ap, bp, aq, ar, T int32
	var p, q, bq, br, bs, bt, as, b, at, r, bu, u, bv, bw, U, bx int32
	var by, bz, bA, au, g, bB, bC, bD, bE, bF, V, av, aw, ax, ay, bG int32
	var v, bH, bI, W, bJ, bK, bL, bM, az, h, bN, bO, bP, bQ, bR, X int32
	var aA, aB, aC, aD, bS, w, bT, bU, Y, bV, bW, bX, bY, aE, i, bZ int32
	var b0, b1, b2, b3, Z, aF, aG, aH, aI, b4, x, b5, b6, aa, b7, b8 int32
	var b9, ca, aJ, j, cb, cc, cd, ce, cf, ab, aK, aL, aM, aN, cg, y int32
	var ch, ci, ac, cj, ck, cl, aO, k, cm, cn, co, cp, cq, ad, aP, aQ int32
	var aR, cr, z, aS, aT, F, cs, ct, aU, aV, cu, aW, cv, aX, cw, cx int32
	var l, ae, cy, aY, cz, aZ, cA, cB, n, a0, a1, cC, cD, cE, a2, cF int32
	var cG, A, a3, a4, af, ag, d, e, f, a5, ah, a6, s, t, a7, a8 int32
	var o, G, a9, ba, B, H, cH, cI, cJ, I, bb, bc, J, bd, be, bf int32
	var C int32
	var cK int64
	_, _ = bm, cJ
	bg = m.G0
	c = bg - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ai = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bh
	cK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cK
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto r
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto s
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 89145
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 29060
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, E+106803, c)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if J == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bf = m.G1
	Fn8882(m, bf+89070, 1114, bf+1770)
	a = m.M
	C = 0
f:
	m.G0 = c + 80
	return C
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if I == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 89145
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 29060
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, H+106803, c+32)
	a = m.M
	goto d
P:
	B = p + 2
	goto c
Q:
	B = p + 3
	goto c
g:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
R:
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bu = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[191])))
	bv = m.G5
	if u != bv {
		goto S
	}
	bw = m.G5
	if b != bw {
		goto h
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[200])))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto T
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, r, aW)
	a = m.M
	l = cw
U:
	ae = 1120
	if l != 0 {
		goto V
	}
	af = 0
	ag = ae
t:
	d = af
	e = 0
	f = ag
b:
	Fn8841(m, e)
	a = m.M
	Fn8841(m, d)
	a = m.M
	a5 = m.G1
	Fn8882(m, a5+89070, f, a5+1770)
	a = m.M
	ah = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if a6 == ah {
		o = ah
		goto m
	}
	s = a6
	t = ah
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		o = t
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		o = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		C = o
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		C = o
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		C = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	C = o
	goto f
u:
	ao = (2 - l2) & 3
	if ao == 0 {
		T = l2
		goto W
	}
	R = l2
	S = c + 72 + l2<<2
	ap = ao
X:
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if bp == 0 {
		B = R
		goto c
	}
	aq = R + 1
	ar = ap + -1
	if ar != 0 {
		R = aq
		S = S + 4
		ap = ar
		goto X
	}
	T = aq
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = T
	q = c + 72 + T<<2
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if bq == 0 {
		B = p
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if br != 0 {
		goto Z
	}
	B = p + 1
	goto c
M:
	Q = 0
	bn = m.G1
	bo = Fn9043(m, l3, aj, c+56, Q, c+72, l2, D, bn+89145, Q)
	a = m.M
	if bo < Q {
		goto d
	}
	goto u
r:
	if l2 != 2 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	N = 0
	bi = m.G1
	bj = Fn9043(m, l3, aj, c+56, N, c+72, l2, D, bi+89145, N)
	a = m.M
	if bj < N {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	goto s
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bs == 0 {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bt == 0 {
		goto Q
	}
	as = p + 4
	if as != 2 {
		p = as
		q = q + 16
		goto Y
	}
	goto g
v:
	if ay == 0 {
		goto a
	}
	bG = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[189])))
	bH = m.G5
	if v != bH {
		goto ae
	}
	bI = m.G5
	if b == bI {
		goto a
	}
o:
	az = 1117
	h = m.Env.PyObject_RichCompare(m, b, v, int32(3))
	a = m.M
	if h != 0 {
		goto af
	}
	d = 0
	e = b
	f = az
	goto b
h:
	au = 1117
	g = m.Env.PyObject_RichCompare(m, b, u, int32(3))
	a = m.M
	if g != 0 {
		goto ag
	}
	d = 0
	e = b
	f = au
	goto b
S:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = m.G25
	if U == bx {
		goto h
	}
	by = m.G27
	if U != by {
		goto ah
	}
	if b == u {
		goto a
	}
	goto h
ah:
	bz = m.G33
	if U != bz {
		goto h
	}
	if b == u {
		goto a
	}
	bA = m.Env.PyUnicode_Equal(m, b, u)
	a = m.M
	ay = base.B2i32(bA == 0)
	goto v
ag:
	bB = m.G26
	if g == bB {
		goto w
	}
	bC = m.G14
	if g == bC {
		goto w
	}
	bD = m.G5
	if g != bD {
		goto ai
	}
w:
	bE = m.G26
	V = base.B2i32(g == bE)
aj:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ax = 0
	if V < ax {
		d = ax
		e = b
		f = au
		goto b
	}
	ay = V
	goto v
ai:
	bF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	V = bF
	goto aj
y:
	if aD == 0 {
		goto a
	}
	bS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[201])))
	bT = m.G5
	if w != bT {
		goto ak
	}
	bU = m.G5
	if b == bU {
		goto a
	}
p:
	aE = 1117
	i = m.Env.PyObject_RichCompare(m, b, w, int32(3))
	a = m.M
	if i != 0 {
		goto al
	}
	d = 0
	e = b
	f = aE
	goto b
ae:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = m.G25
	if W == bJ {
		goto o
	}
	bK = m.G27
	if W != bK {
		goto am
	}
	if b == v {
		goto a
	}
	goto o
am:
	bL = m.G33
	if W != bL {
		goto o
	}
	if b == v {
		goto a
	}
	bM = m.Env.PyUnicode_Equal(m, b, v)
	a = m.M
	aD = base.B2i32(bM == 0)
	goto y
af:
	bN = m.G26
	if h == bN {
		goto z
	}
	bO = m.G14
	if h == bO {
		goto z
	}
	bP = m.G5
	if h != bP {
		goto an
	}
z:
	bQ = m.G26
	X = base.B2i32(h == bQ)
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aC = 0
	if X < aC {
		d = aC
		e = b
		f = az
		goto b
	}
	aD = X
	goto y
an:
	bR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	X = bR
	goto ao
B:
	if aI == 0 {
		goto a
	}
	b4 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[202])))
	b5 = m.G5
	if x != b5 {
		goto ap
	}
	b6 = m.G5
	if b == b6 {
		goto a
	}
q:
	aJ = 1117
	j = m.Env.PyObject_RichCompare(m, b, x, int32(3))
	a = m.M
	if j != 0 {
		goto aq
	}
	d = 0
	e = b
	f = aJ
	goto b
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = m.G25
	if Y == bV {
		goto p
	}
	bW = m.G27
	if Y != bW {
		goto ar
	}
	if b == w {
		goto a
	}
	goto p
ar:
	bX = m.G33
	if Y != bX {
		goto p
	}
	if b == w {
		goto a
	}
	bY = m.Env.PyUnicode_Equal(m, b, w)
	a = m.M
	aI = base.B2i32(bY == 0)
	goto B
al:
	bZ = m.G26
	if i == bZ {
		goto C
	}
	b0 = m.G14
	if i == b0 {
		goto C
	}
	b1 = m.G5
	if i != b1 {
		goto as
	}
C:
	b2 = m.G26
	Z = base.B2i32(i == b2)
at:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto D
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aH = 0
	if Z < aH {
		d = aH
		e = b
		f = aE
		goto b
	}
	aI = Z
	goto B
as:
	b3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Z = b3
	goto at
E:
	if aN == 0 {
		goto a
	}
	cg = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[203])))
	ch = m.G5
	if y != ch {
		goto au
	}
	ci = m.G5
	if b != ci {
		goto i
	}
	z = 0
j:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	if z == 0 {
		goto l
	}
	F = 0
	cs = m.G4
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	Fn8915(m, ct, F, F, F)
	a = m.M
	af = F
	ag = 1119
	goto t
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = m.G25
	if aa == b7 {
		goto q
	}
	b8 = m.G27
	if aa != b8 {
		goto av
	}
	if b == x {
		goto a
	}
	goto q
av:
	b9 = m.G33
	if aa != b9 {
		goto q
	}
	if b == x {
		goto a
	}
	ca = m.Env.PyUnicode_Equal(m, b, x)
	a = m.M
	aN = base.B2i32(ca == 0)
	goto E
aq:
	cb = m.G26
	if j == cb {
		goto G
	}
	cc = m.G14
	if j == cc {
		goto G
	}
	cd = m.G5
	if j != cd {
		goto aw
	}
G:
	ce = m.G26
	ab = base.B2i32(j == ce)
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto H
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	aM = 0
	if ab < aM {
		d = aM
		e = b
		f = aJ
		goto b
	}
	aN = ab
	goto E
aw:
	cf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = cf
	goto ax
ay:
	cr = m.Env.PyUnicode_Equal(m, b, y)
	a = m.M
	z = base.B2i32(cr == 0)
	goto j
i:
	aO = 1117
	k = m.Env.PyObject_RichCompare(m, b, y, int32(3))
	a = m.M
	if k != 0 {
		goto az
	}
	d = 0
	e = b
	f = aO
	goto b
au:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = m.G25
	if ac == cj {
		goto i
	}
	ck = m.G27
	if ac != ck {
		goto aA
	}
	if b != y {
		goto i
	}
	z = 0
	goto j
aA:
	cl = m.G33
	if ac != cl {
		goto i
	}
	if b != y {
		goto ay
	}
	z = 0
	goto j
az:
	cm = m.G26
	if k == cm {
		goto I
	}
	cn = m.G14
	if k == cn {
		goto I
	}
	co = m.G5
	if k != co {
		goto aB
	}
I:
	cp = m.G26
	ad = base.B2i32(k == cp)
aC:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aR = 0
	if aR <= ad {
		z = ad
		goto j
	}
	d = aR
	e = b
	f = aO
	goto b
aB:
	cq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ad = cq
	goto aC
T:
	cx = m.Env.PyObject_GetAttr(m, r, aW)
	a = m.M
	l = cx
	goto U
V:
	cy = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[204])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aZ == 0 {
		goto aD
	}
	cA = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l, aY)
	a = m.M
	n = cA
aE:
	if n != 0 {
		goto aF
	}
	d = 0
	e = l
	f = ae
	goto b
aD:
	cB = m.Env.PyObject_GetAttr(m, l, aY)
	a = m.M
	n = cB
	goto aE
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+87)))
	if cD&16 == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if a2 == 0 {
		goto L
	}
	cF = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, n, b)
	a = m.M
	A = cF
aG:
	if A == 0 {
		af = n
		ag = ae
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		s = r
		t = A
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		s = r
		t = A
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = r
	t = A
	goto n
L:
	cG = m.Env.PyObject_GetAttr(m, n, b)
	a = m.M
	A = cG
	goto aG
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bB, b, bC, K, L, aa, N, bD, bE, k, t, bF, bG, bH, u int32
	var ab, c, O, l, bI, bJ, bK, v, bL, bM, bN, ac, ad, ae, af, ag int32
	var w, P, bO, bP, bQ, ah, ai, bR, bS, d, aj, ak, al, am, bT, bU int32
	var x, an, Q, ao, ap, aq, ar, as, bV, at, bW, au, bX, bY, e, bZ int32
	var b0, b1, b2, av, aw, ax, ay, az, aA, b3, b4, y, aB, aC, aD, aE int32
	var b5, aF, b6, b7, aG, n, aH, g, R, b8, aI, aJ, S, aK, p, aL int32
	var T, aM, h, i, U, b9, aN, ca, aO, cb, cc, f, aP, cd, ce, cf int32
	var cg, aQ, aR, aS, aT, aU, V, ch, ci, z, aV, aW, aX, aY, aZ, A int32
	var a0, a1, a2, a3, a4, a5, o, B, C, cj, ck, D, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, W, X, be, E, bf, bg, bh, bi, bj, bk, F, bl int32
	var bm, bn, G, bo, bp, bq, H, br, bs, q, r, bt, bu, bv, bw, j int32
	var bx, Y, by, I, J, bz, bA, s int32
	var cl int64
	_, _, _ = bH, bN, ck
	Z = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bC = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == Z {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 65432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107423
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+106803, b)
	a = m.M
b:
	aG = m.G1
	Fn10050(m, aG+65328, 454, aG+1036)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
w:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		s = J
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		s = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = J
	goto c
a:
	bx = m.G1
	Fn10050(m, bx+65328, j, bx+1036)
	a = m.M
	Y = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if by == Y {
		s = Y
		goto c
	}
	I = by
	J = Y
	goto w
x:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	j = bw
	goto a
y:
	if q == 0 {
		j = r
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		j = r
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		j = r
		goto a
	}
	bv = q
	bw = r
	goto x
f:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)+92))
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	if g == R {
		goto N
	}
	b8 = m.G5
	if g != b8 {
		goto O
	}
N:
	if g == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aM = 0
	h = aM
	i = aM
	U = R
P:
	Fn10152(m, n, b+76, b+72, b+68)
	a = m.M
	b9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[208])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aO == 0 {
		goto Q
	}
	cb = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	f = cb
R:
	aP = 458
	if f != 0 {
		goto S
	}
	W = 0
	X = aP
z:
	be = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = U
	if E == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == bn {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == bq {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	q = W
	r = X
	goto y
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	af = b + 60
	ag = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[206])))
	P = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[207])))
	if P != bO {
		goto V
	}
	ah = 24
W:
	ai = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	if ai == 0 {
		goto A
	}
	bR = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, af, -2147483646, 0)
	a = m.M
	d = bR
X:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if d == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
Y:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bU, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto n
	}
	Q = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		ap = Q
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao
Z:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto C
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	bV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[208])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if au == 0 {
		goto aa
	}
	bX = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = bX
ab:
	if e != 0 {
		goto ac
	}
	j = 458
	goto a
ad:
	if k == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
o:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto T
	}
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+53166)
	a = m.M
	goto f
u:
	if l2 != 1 {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto o
v:
	N = 0
	bD = m.G1
	bE = Fn10151(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, bD+65432, N)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < N {
		goto ad
	}
	if l2 != 0 {
		c = k
		goto o
	}
	if k != 0 {
		c = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 65432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107423
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, t+106803, b+32)
	a = m.M
	goto b
L:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto v
A:
	bS = m.Env.PyObject_VectorcallDict(m, w, af, int32(-2147483646), int32(0))
	a = m.M
	d = bS
	goto X
V:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+85)))
	if bP&8 == 0 {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ah = bQ
	goto W
aa:
	bY = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = bY
	goto ab
ac:
	bZ = m.G26
	if e == bZ {
		goto D
	}
	b0 = m.G14
	if e == b0 {
		goto D
	}
	b1 = m.G5
	if e != b1 {
		goto ag
	}
D:
	b2 = m.G26
	aw = base.B2i32(e == b2)
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto E
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if aw == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ai:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto F
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if y != 0 {
		goto aj
	}
	j = 459
	goto a
ag:
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= av {
		aw = av
		goto ah
	}
	q = e
	r = 458
	goto y
d:
	b5 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aF {
		goto ak
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aF + 1
ak:
	b7 = m.G5
	I = c
	J = b7
	goto w
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
O:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
al:
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p != 0 {
		goto am
	}
	T = 0
G:
	h = T
	i = S
	U = g
	goto P
am:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		T = p
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	T = p
	goto G
Q:
	cc = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	f = cc
	goto R
S:
	cd = m.G26
	if f == cd {
		goto H
	}
	ce = m.G14
	if f == ce {
		goto H
	}
	cf = m.G5
	if f != cf {
		goto an
	}
H:
	cg = m.G26
	aR = base.B2i32(f == cg)
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto I
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if aR == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ap:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483647), V)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if z != 0 {
		goto aq
	}
	W = V
	X = 459
	goto z
an:
	aQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aQ < 0 {
		W = f
		X = aP
		goto z
	}
	aR = aQ
	goto ao
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = U
	if A == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cj == o {
		goto K
	}
	ck = m.Env.PyException_SetTraceback(m, C, o)
	a = m.M
K:
	D = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = C
	if D == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	ba = 456
	if o == 0 {
		j = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		j = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	bd = 456
	if bc != 0 {
		j = bd
		goto a
	}
	bv = o
	bw = bd
	goto x
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn10245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	cw = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[212])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 78326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29060
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106803, b)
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
	Fn10050(m, bD+78301, 750, bD+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 78326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, G+106803, b+32)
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
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[213])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[214])))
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
	U = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[215])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[215])))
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
	bM = Fn10151(m, l3, ah, b+56, P, b+72, l2, z, bL+78326, P)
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
	bH = Fn10151(m, l3, ah, b+56, L, b+72, l2, z, bG+78326, L)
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
	Fn10050(m, bo+78301, h, bo+1036)
	a = m.M
	t = f
	ae = 0
	af = g
	goto r
N:
	V = 0
	aD = 756
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[214])))
	aE = Fn10189(m, b4, e)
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
	Fn10050(m, aA+78301, 753, aA+1036)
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
	az = Fn10170(m, bZ)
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
	aF = Fn10220(m, e, j)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[208])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[216])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[217])))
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
	n = Fn10205(m, l, r, 1)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[217])))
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[218])))
	o = Fn10031(m, co)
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	v = Fn10034(m, u, bg, bh, 0)
	a = m.M
	Fn10017(m, aa)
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
	Fn10087(m, v, ab, ab, ab)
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
func Fn10284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[220])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 57198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29060
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+106803, b)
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
	Fn10050(m, bU+57171, 1338, bU+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 57198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29060
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+106803, b+32)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[221])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[222])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[223])))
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
	Fn10050(m, bJ+57171, g, bJ+1036)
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
	b3 = Fn10151(m, l3, aq, b+80, ab, b+64, l2, H, b2+57198, ab)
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
	bY = Fn10151(m, l3, aq, b+80, Y, b+64, l2, H, bX+57198, Y)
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
	aE = Fn10053(m, af)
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
	c = Fn10034(m, B, aN, aO, aP)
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[224])))
	d = Fn10031(m, cp)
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[225])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G33
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn10153(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[226])))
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
	t = Fn10034(m, k, b+80|4, -2147483648, a0)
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[225])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G33
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn10153(m, K, cz)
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
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[229])))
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
	C = Fn10154(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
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
	E = Fn10034(m, D, bl, bk, 0)
	a = m.M
	Fn10017(m, an)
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
	Fn10087(m, E, ao, ao, ao)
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
func Fn10285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cM = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[231])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29060
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, I+106803, b)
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
	Fn10050(m, bU+7740, 1346, bU+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29060
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, T+106803, b+32)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[221])))
	af = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[222])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[223])))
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
	Fn10050(m, bJ+7740, g, bJ+1036)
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
	b3 = Fn10151(m, l3, aq, b+80, ab, b+64, l2, H, b2+7767, ab)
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
	bY = Fn10151(m, l3, aq, b+80, Y, b+64, l2, H, bX+7767, Y)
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
	aE = Fn10053(m, af)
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
	c = Fn10034(m, B, aN, aO, aP)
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[224])))
	d = Fn10031(m, cp)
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[225])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ct = m.G33
	if cs == ct {
		e = J
		goto aj
	}
	aX = Fn10153(m, J, cr)
	a = m.M
	if aX == 0 {
		goto y
	}
	e = aX
aj:
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[226])))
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
	t = Fn10034(m, k, b+80|4, -2147483648, a0)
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[225])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = m.G33
	if cA == cB {
		j = K
		goto an
	}
	a3 = Fn10153(m, K, cz)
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
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[229])))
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
	C = Fn10154(m, b+80, 5, cF+cG+56, a7<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a7)>>(uint(ba)%32))&bb|(a6<<(uint(a8)%32)>>(uint(a9)%32)+int32(uint32(a6)>>(uint(ba)%32))&bb))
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
	E = Fn10034(m, D, bl, bk, 0)
	a = m.M
	Fn10017(m, an)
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
	Fn10087(m, E, ao, ao, ao)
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
func Fn10573(m *base.Module, l0 int32) int32 {
	a := m.M
	var bA, d, bB, ac, bC, bD, bE, ad, ae, z, K, af, ag, ah, ai, aj int32
	var ak, L, bF, bG, bH, bI, N, al, O, am, bJ, an, P, bK, ao, bL int32
	var ap, aq, ar, as, Q, at, au, R, A, S, T, av, bM, aw, ax, B int32
	var bN, C, bO, ay, az, aA, aB, U, aC, V, bP, bQ, bR, aD, bS, aE int32
	var x, aF, aG, aH, aI, bT, bU, aJ, bV, bW, bX, bY, W, bZ, b0, b1 int32
	var b2, X, b3, b4, aK, b5, b6, l, Y, b7, b8, Z, b9, n, ca, cb int32
	var s, aL, cc, aM, u, aN, aO, cd, ce, cf, aP, aQ, aR, aS, p, cg int32
	var ch, v, aT, ci, cj, ck, aU, aV, e, y, cl, cm, q, aW, aX, aY int32
	var cn, aZ, co, a0, cp, cq, f, a1, a2, D, cr, a3, cs, ct, g, E int32
	var cu, cv, cw, cx, r, cy, cz, cA, cB, a4, cC, cD, a5, a6, a7, a8 int32
	var cE, cF, t, cG, a9, cH, cI, cJ, ba, bb, bc, bd, be, bf, bg, bh int32
	var w, bi, bj, cK, cL, cM, bk, bl, F, G, H, I, o, h, i, j int32
	var k, bm, bn, bo, bp, bq, br, bs, bt, bu, b, c, cN, bv, cO, cP int32
	var aa, bw, J, cQ, bx, by, cR, cS, cT, cU, cV, cW, bz, ab int32
	_, _, _ = bJ, cy, cG
	bA = m.G0
	d = bA - 256
	m.G0 = d
	bB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[232])))
	if ac == 0 {
		goto u
	}
	if ac != l0 {
		goto v
	}
	ab = 0
h:
	m.G0 = d + 256
	return ab
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
w:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[232]))) = l0
	z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[233]))) = z
	K = 0
	if z != 0 {
		goto x
	}
	b = K
	c = 1
a:
	cN = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[232])))
	if bv == 0 {
		goto y
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[233])))
	if b^1|base.B2i32(cP == 0) != 0 {
		J = bv
		goto z
	}
	aa = m.G1
	Fn10583(m, aa+80250, c, aa+2990)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232])))
	if bw == 0 {
		goto b
	}
	J = bw
z:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[232]))) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[232])))
	if cW != 0 {
		goto A
	}
	bz = -1
B:
	ab = bz
	goto h
v:
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+105933)
	a = m.M
	ab = -1
	goto h
x:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
C:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[234]))) = ah
	if ah == 0 {
		b = K
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[235]))) = aj
	if aj == 0 {
		b = K
		c = 1
		goto a
	}
	ak = 0
	L = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[232])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	bH = m.Env.PyObject_SetAttrString(m, bF, L+88571, bG)
	a = m.M
	if !(ak <= bH) {
		b = ak
		c = 1
		goto a
	}
	bI = m.G7
	N = *(*int32)(unsafe.Add(a, uint32(bI)))
	if N&-65536 == 51314688 {
		goto D
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(N) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(N)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O + 80255
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O + 58132
	am = d + 48
	bJ = m.Env.PyOS_snprintf(m, am, int32(200), O+79590, d+al)
	a = m.M
	an = 1
	P = 0
	bK = m.Env.PyErr_WarnEx(m, P, am, an)
	a = m.M
	if bK < P {
		b = P
		c = an
		goto a
	}
D:
	ao = 0
	bL = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[236]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+107423, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[237]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	Q = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+107423, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[238]))) = au
	if au == Q {
		b = Q
		c = 1
		goto a
	}
	R = 0
	A = R
	S = R
	T = R
E:
	av = m.G1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(av+596128+A))))
	aw = bM & 63
	ax = 0
	B = m.Env.PyUnicode_DecodeUTF8(m, av+596272+S, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	if B == ax {
		C = B
		goto i
	}
	if uint32(T) < 5 {
		C = B
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = bN
i:
	if C != 0 {
		goto F
	}
	b = 0
	c = 1
	goto a
G:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+596272+ay, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[239]))) = aB
	U = 0
	aC = 1
	if aB == U {
		b = U
		c = aC
		goto a
	}
	V = 88
H:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+1018356+V)))
	bR = m.Env.PyObject_Hash(m, bQ)
	a = m.M
	if bR == -1 {
		b = U
		c = aC
		goto a
	}
	aD = V + 4
	if aD != 224 {
		V = aD
		goto H
	}
	bS = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	aE = 1
	x = m.Env.PyTuple_Pack(m, aE, d)
	a = m.M
	if x == 0 {
		goto I
	}
	aF = m.G1
	aG = Fn10574(m, 0, aF+876112, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[240]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		aJ = aG
		goto J
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[240])))
	aJ = bU
J:
	if aJ != 0 {
		goto j
	}
I:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto j
	}
	b = 1
	c = aE
	goto a
F:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO+1018356+A+88))) = C
	ay = S + aw
	az = T + 1
	if az != 33 {
		A = A + 4
		S = ay
		T = az
		goto E
	}
	goto G
j:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		goto c
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[241])))
	if bY == 0 {
		goto L
	}
	W = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[232])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[242])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[243])))
	b2 = m.Env.PyObject_SetAttr(m, bZ, b0, b1)
	a = m.M
	if b2 < 0 {
		goto c
	}
L:
	X = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if X == 0 {
		goto c
	}
	b3 = m.G1
	b4 = m.Env.PyDict_GetItemString(m, X, b3+80255)
	a = m.M
	if b4 != 0 {
		goto M
	}
	aK = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[232])))
	b6 = m.Env.PyDict_SetItemString(m, X, aK+80255, b5)
	a = m.M
	if b6 < 0 {
		goto c
	}
M:
	l = m.G1
	Y = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247]))) = l + 1018572
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248]))) = l + 1018556
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249]))) = l + 1018552
	b7 = Fn10575(m)
	a = m.M
	if b7 < 0 {
		goto c
	}
	b8 = Fn10576(m)
	a = m.M
	if b8 < 0 {
		goto c
	}
	Z = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b9
	n = 1
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[251])))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[252])))
	s = Fn10577(m, ca, d+48, n, cb, n)
	a = m.M
	if s != 0 {
		goto N
	}
	b = n
	c = 2
	goto a
c:
	bu = 1
	b = bu
	c = bu
	goto a
N:
	aL = 2
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[250])))
	u = Fn10578(m, s, aM)
	a = m.M
	if u != 0 {
		goto O
	}
	aN = 0
	F = s
	G = aL
	H = aN
	I = aN
e:
	o = F
	h = G
	i = H
	j = I
	k = 0
d:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if i == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if k == 0 {
		b = n
		c = h
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		b = n
		c = h
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		b = n
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = n
	c = h
	goto a
O:
	aO = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[233])))
	cf = m.Env.PyDict_SetItem(m, ce, aM, u)
	a = m.M
	if cf < aO {
		F = s
		G = aL
		H = u
		I = aO
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	p = 0
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[253])))
	v = Fn10577(m, ch, p, p, p, p)
	a = m.M
	if v == 0 {
		b = n
		c = 3
		goto a
	}
	aT = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[233])))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[253])))
	ck = m.Env.PyDict_SetItem(m, ci, cj, v)
	a = m.M
	if 0 <= ck {
		goto P
	}
	aW = v
	aX = 3
Q:
	aY = 0
	o = aW
	h = aX
	i = aY
	j = aY
	k = p
	goto d
R:
	cn = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[254])))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a0 == 0 {
		goto S
	}
	cp = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, q, aZ)
	a = m.M
	f = cp
T:
	if f != 0 {
		goto U
	}
	o = e
	h = y
	i = q
	j = 0
	k = p
	goto d
P:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		b = n
		c = 6
		goto a
	}
	y = 6
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[253])))
	q = Fn10579(m, cm)
	a = m.M
	if q != 0 {
		goto R
	}
	aW = e
	aX = y
	goto Q
S:
	cq = m.Env.PyObject_GetAttr(m, q, aZ)
	a = m.M
	f = cq
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	D = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[255])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	g = Fn10580(m, f, cr, a3, a3, e, cs, ct)
	a = m.M
	if g == 0 {
		o = e
		h = y
		i = 0
		j = f
		k = p
		goto d
	}
	E = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[258])))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[256])))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[233])))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[259])))
	r = Fn10581(m, cu, cv, cw, cx)
	a = m.M
	if r == 0 {
		o = e
		h = 10
		i = g
		j = f
		k = p
		goto d
	}
	cy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = m.G9
	cB = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[260])))
	if cz != cA {
		goto V
	}
	cC = m.Env.PyDict_SetItem(m, g, a4, r)
	a = m.M
	a5 = cC
W:
	if 0 <= a5 {
		goto X
	}
	o = e
	h = 10
	i = g
	j = f
	k = r
	goto d
V:
	cD = m.Env.PyObject_SetItem(m, g, a4, r)
	a = m.M
	a5 = cD
	goto W
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[255])))
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[236])))
	t = Fn10582(m, f, cE, cF, g, e)
	a = m.M
	if t == 0 {
		F = e
		G = y
		H = g
		I = f
		goto e
	}
	cG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	a9 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[233])))
	cI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[255])))
	cJ = m.Env.PyDict_SetItem(m, cH, cI, t)
	a = m.M
	if cJ < 0 {
		o = e
		h = y
		i = g
		j = f
		k = t
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto c
	}
	bi = 0
	bj = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[233])))
	cL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[261])))
	cM = m.Env.PyDict_SetItem(m, cK, cL, w)
	a = m.M
	if !(bi <= cM) {
		F = w
		G = 1
		H = bi
		I = 0
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
y:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto b
	}
	cS = m.G1
	cT = m.G3
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+80250)
	a = m.M
	goto b
A:
	bz = 0
	goto B
}
func Fn10966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10773(m, l0)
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
	Fn10963(m)
	a = m.M
	Fn10762(m, bN+79520, f, bN+3421)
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
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[263])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[265])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[267])))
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
	m.Env.PyErr_SetString(m, bT, bR+38801)
	a = m.M
	f = an
	goto a
aa:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[267])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[268])))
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
	J = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[269])))
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[270])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[271])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[270])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[272])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[273])))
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
	bA = Fn10754(m, s, Q, P, bz)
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
	cr = Fn10785(m, aV, cq)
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
	bu = Fn10769(m, ai)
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
func Fn11197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bx, b, by, O, P, X, bz, Y, bA, r, C, bB, bC, bD, D int32
	var Z, c, aa, E, ab, bE, bF, bG, F, bH, bI, bJ, ac, ad, bK, ae int32
	var bL, af, bM, bN, p, ag, G, ah, d, ai, bO, bP, bQ, aj, bR, bS int32
	var ak, al, am, an, bT, bU, bV, ao, ap, aq, ar, bW, bX, bY, bZ, H int32
	var e, b0, v, b1, as, Q, b2, b3, b4, b5, at, au, i, b6, b7, b8 int32
	var b9, ca, R, av, aw, ax, ay, S, az, cb, T, cc, w, aA, aB, cd int32
	var ce, cf, aC, h, cg, aD, ch, aE, ci, cj, j, I, aF, ck, cl, U int32
	var V, aG, aH, aI, aJ, x, t, aK, aL, cm, cn, aM, aN, aO, aP, aQ int32
	var aR, aS, s, f, aT, y, co, cp, k, aU, aV, aW, cq, aX, cr, aY int32
	var cs, ct, g, J, aZ, cu, a0, cv, a1, cw, cx, a2, cy, cz, cA, cB int32
	var a3, a4, u, a5, a6, K, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, l, n, o, bm, bn, bo, z, L, A, bp, bq int32
	var br, bs, bt, q, N, bu, bv, bw, B int32
	var cC int64
	_, _, _, _, _ = bD, bG, bJ, bQ, bV
	W = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	by = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	if l3 == W {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 51416
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 107423
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, F+106803, b+48)
	a = m.M
c:
	bw = m.G1
	Fn11130(m, bw+51374, 129, bw+1381)
	a = m.M
	B = 0
e:
	m.G0 = b + 128
	return B
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		B = q
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		B = q
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		B = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = q
	goto e
a:
	bt = m.G1
	Fn11130(m, bt+51374, 130, bt+1381)
	a = m.M
	q = 0
	goto d
N:
	bK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[275])))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if af == 0 {
		goto O
	}
	bM = m.T0[af].(func(*base.Module, int32, int32) int32)(m, E, ae)
	a = m.M
	p = bM
P:
	if p == 0 {
		goto a
	}
	ag = m.Env.PySequence_Contains(m, p, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto n
	}
	ah = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	d = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ag != 1 {
		goto R
	}
	if d != 0 {
		goto S
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 59568
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, ai+67870, b+16)
	a = m.M
	goto a
T:
	if r == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if E != 0 {
		goto N
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 59568
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ab+67870, b)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	c = D
	goto h
m:
	bz = m.G1
	Y = 0
	bA = Fn11176(m, l3, l1+l2<<2, b+112, b+108, l2, O, bz+51416, Y)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA < Y {
		goto T
	}
	if l2 != 0 {
		c = r
		goto h
	}
	if r != 0 {
		c = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C + 51416
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C + 107423
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+106803, b+80)
	a = m.M
	goto c
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto m
O:
	bN = m.Env.PyObject_GetAttr(m, E, ae)
	a = m.M
	p = bN
	goto P
o:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if z == 0 {
		q = A
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		q = A
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		q = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto d
q:
	z = bn
	L = bo
	A = 0
	goto o
b:
	bm = m.G1
	Fn11130(m, bm+51374, o, bm+1381)
	a = m.M
	bn = l
	bo = n
	goto q
i:
	l = 0
	n = e
	o = 132
	goto b
f:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bl = m.G1
	Fn11130(m, bl+51374, 133, bl+1381)
	a = m.M
	bn = 0
	bo = f
	goto q
s:
	l = 0
	n = bh
	o = bi
	goto b
t:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bh = be
	bi = bg
	goto s
W:
	bb = 0
	if I <= 1073741823 {
		goto X
	}
	l = bb
	n = e
	o = 132
	goto b
u:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aT + 1
Y:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	k = m.Env.PyObject_VectorcallMethod(m, cp, b+112, int32(-2147483647), y)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aW = 133
	if k == 0 {
		l = y
		n = f
		o = aW
		goto b
	}
	cq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[277])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aY == 0 {
		goto Z
	}
	cs = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	g = cs
aa:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto ab
	}
	if 1073741823 < J {
		goto w
	}
	aZ = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[278])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)+64))
	if a1 == 0 {
		goto ac
	}
	cw = m.G1
	cx = m.Env.Py_EnterRecursiveCall(m, cw+14034)
	a = m.M
	if cx != 0 {
		goto f
	}
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, g, a0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		u = a2
		goto x
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto f
	}
	cz = m.G1
	cA = m.G24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+53319)
	a = m.M
	goto f
j:
	az = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[279])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[280])))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cb, T, cc)
	a = m.M
	if w == 0 {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		h = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
	h = w
y:
	cg = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[281])))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aE == 0 {
		goto ae
	}
	ci = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, aD)
	a = m.M
	j = ci
af:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto W
	}
	if 1073741823 < I {
		goto z
	}
	aF = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G32
	if ck == cl {
		goto ag
	}
	x = j
	t = 0
	aK = b + 116
	aL = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	aM = Fn11127(m, x, aK, aL)
	a = m.M
	if t == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if aM == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	s = S
	f = aM
	goto u
C:
	if ay != 0 {
		S = c
		goto j
	}
	s = c
	f = e
	goto u
g:
	au = 131
	i = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if i == 0 {
		bh = e
		bi = au
		goto s
	}
	b6 = m.G26
	if i == b6 {
		goto D
	}
	b7 = m.G14
	if i == b7 {
		goto D
	}
	b8 = m.G5
	if i != b8 {
		goto ai
	}
D:
	b9 = m.G26
	R = base.B2i32(i == b9)
aj:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto E
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	ax = 0
	if R < ax {
		l = ax
		n = e
		o = au
		goto b
	}
	ay = R
	goto C
Q:
	if 1073741823 < G {
		goto a
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
F:
	b0 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[283])))
	b1 = m.G5
	if v != b1 {
		goto ak
	}
	as = m.G5
	if c == as {
		S = as
		goto j
	}
	goto g
R:
	if d != 0 {
		goto al
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 59568
	bT = m.G17
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, an+67870, b+32)
	a = m.M
	goto a
S:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, bS, b+112, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto G
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if ak == 0 {
		goto a
	}
	e = ak
	goto F
al:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aq == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto H
	}
	bW = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	H = bW
I:
	if H == 0 {
		goto a
	}
	e = H
	goto F
H:
	if ap == 0 {
		goto an
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bX != 0 {
		bY = Fn11198(m, d, c)
		a = m.M
		H = bY
		goto I
	}
an:
	bZ = Fn11199(m, d, c)
	a = m.M
	H = bZ
	goto I
ak:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G25
	if Q == b2 {
		goto g
	}
	b3 = m.G27
	if Q != b3 {
		goto ao
	}
	if c != v {
		goto g
	}
ap:
	S = c
	goto j
aq:
	b5 = m.Env.PyUnicode_Equal(m, c, v)
	a = m.M
	ay = base.B2i32(b5 != 0)
	goto C
ao:
	b4 = m.G33
	if Q != b4 {
		goto g
	}
	if c != v {
		goto aq
	}
	goto ap
ai:
	ca = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	R = ca
	goto aj
ad:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ar
	}
	cd = m.G20
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aB, ce)
	a = m.M
	if cf == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aC = Fn11132(m, T)
	a = m.M
	if aC == 0 {
		goto i
	}
	h = aC
	goto y
ae:
	cj = m.Env.PyObject_GetAttr(m, h, aD)
	a = m.M
	j = cj
	goto af
ag:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
as:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
at:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto J
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	x = U
	t = V
	aK = b + 112
	aL = 3
	goto ah
Z:
	ct = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	g = ct
	goto aa
ab:
	if 1073741823 < J {
		l = y
		n = f
		o = aW
		goto b
	}
	a9 = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	ba = 133
	if a9 == 0 {
		be = f
		bf = k
		bg = ba
		goto t
	}
	l = y
	n = f
	o = ba
	goto b
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto au
	}
	l = u
	n = f
	o = 134
	goto b
ac:
	a3 = 0
	a4 = m.Env.PyObject_Call(m, g, a0, a3)
	a = m.M
	if a4 == a3 {
		goto f
	}
	u = a4
	goto x
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = u
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = f
	z = u
	L = f
	A = K
	goto o
X:
	bc = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	bd = 132
	if bc != 0 {
		l = bb
		n = e
		o = bd
		goto b
	}
	be = e
	bf = h
	bg = bd
	goto t
}
func Fn11587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, I, bz, J, K, aa, L, ab, N, ac, O, ad, bA, bB, ae int32
	var bC, af, bD, ag, o, bE, P, bF, Q, bG, y, ah, R, S, ai, T int32
	var aj, U, ak, bH, al, bI, am, p, bJ, an, ao, bK, bL, bM, c, ap int32
	var d, bN, i, bO, aq, bP, ar, bQ, bR, as, at, au, bS, av, bT, aw int32
	var bU, bV, ax, ay, bW, V, bX, q, az, aA, bY, bZ, b0, aB, e, aC int32
	var b1, W, b2, r, aD, aE, b3, b4, b5, aF, k, b6, b7, X, Y, aG int32
	var aH, aI, aJ, s, l, aK, aL, j, aM, aN, aO, aP, aQ, aR, b8, aS int32
	var b9, aT, ca, cb, aU, aV, aW, cc, cd, ce, cf, aX, aY, aZ, a0, a1 int32
	var a2, t, cg, ch, ci, cj, h, u, g, ck, a3, cl, a4, cm, cn, a5 int32
	var a6, a7, a8, a9, ba, v, w, bb, bc, bd, be, f, bf, n, z, bg int32
	var bh, A, bi, bj, B, bk, bl, C, bm, bn, Z, D, co, cp, cq, E int32
	var bo, bp, F, bq, br, G, bs, bt, H, bu, bv, bw, x int32
	var bx, cr, cs int64
	_, _, _ = bJ, bM, cq
	by = m.G0
	b = by - 112
	m.G0 = b
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	I = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	cr = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	bJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto K
	}
	an = p + 7696
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 3 {
		goto M
	}
	ao = 4
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, p+106803, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bw = m.G1
	Fn11477(m, bw+83554, 114, bw+1690)
	a = m.M
	x = 0
e:
	m.G0 = b + 112
	return x
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, D+106803, b+32)
	a = m.M
	goto f
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = m.Env.PyObject_GetIter(m, bN)
	a = m.M
	if i != 0 {
		goto O
	}
	f = 115
a:
	bf = m.G1
	Fn11477(m, bf+83554, f, bf+1690)
	a = m.M
	n = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		x = n
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		x = n
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		x = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = n
	goto e
o:
	switch l2 + -3 {
	case 0:
		R = 0
		goto u
	case 1:
		goto P
	default:
		goto J
	}
p:
	bA = m.G1
	bB = Fn11573(m, l3, l1+l2<<2, b+64, b+96, l2, J, bA+87280)
	a = m.M
	if bB < 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae != 0 {
		o = ae
		goto Q
	}
	bC = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < af {
		goto R
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	o = ag
Q:
	if 2 < uint32(l2) {
		c = o
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto S
	}
	Z = l2
	goto j
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
S:
	P = l2 + 1
	if P == 3 {
		c = o
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bF == 0 {
		Z = P
		goto j
	}
	Q = l2 + 2
	if Q == 3 {
		c = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bG == 0 {
		Z = Q
		goto j
	}
	c = o
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if R != 0 {
		c = R
		goto b
	}
	bH = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < al {
		goto aa
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	c = am
	goto b
P:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	R = y
	goto u
K:
	an = p + 8377
	goto L
M:
	ao = 3
	goto N
O:
	bO = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[288])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if ar == 0 {
		goto ac
	}
	bQ = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, d, aq, i)
	a = m.M
	as = bQ
ad:
	if 0 <= as {
		goto ae
	}
	v = i
	w = 115
v:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		f = w
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		f = w
		goto a
	}
	bd = v
	be = w
af:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	f = be
	goto a
ac:
	bR = m.Env.PyObject_SetAttr(m, d, aq, i)
	a = m.M
	as = bR
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bS = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[289])))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aw == 0 {
		goto ag
	}
	bU = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, d, av, ap)
	a = m.M
	ax = bU
ah:
	if 0 <= ax {
		goto ai
	}
	f = 116
	goto a
ag:
	bV = m.Env.PyObject_SetAttr(m, d, av, ap)
	a = m.M
	ax = bV
	goto ah
ai:
	ay = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[290])))
	V = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[291])))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bW, V, bX)
	a = m.M
	if q == 0 {
		goto aj
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		e = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	e = q
x:
	aC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[290])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[292])))
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b1, W, b2)
	a = m.M
	if r == 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		k = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	k = r
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G32
	if b6 == b7 {
		goto al
	}
	s = e
	l = 0
	aK = b + 68
	aL = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	j = Fn11499(m, s, aK, aL)
	a = m.M
	if l == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if j != 0 {
		goto an
	}
	f = 117
	goto a
aj:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto B
	}
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aA, bZ)
	a = m.M
	if b0 != 0 {
		goto ao
	}
	f = 117
	goto a
B:
	aB = Fn11500(m, V)
	a = m.M
	if aB != 0 {
		e = aB
		goto x
	}
	f = 117
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
C:
	if a1 == 0 {
		goto ap
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	g = c
c:
	ck = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[297])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if a4 == 0 {
		goto aq
	}
	cm = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, d, a3, g)
	a = m.M
	a5 = cm
ar:
	if 0 <= a5 {
		goto as
	}
	v = g
	w = 118
	goto v
D:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY <= 1073741823 {
		goto at
	}
	f = 117
	goto a
ak:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto au
	}
	b3 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aE, b4)
	a = m.M
	if b5 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aF = Fn11500(m, W)
	a = m.M
	if aF == 0 {
		goto D
	}
	k = aF
	goto y
al:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
av:
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto E
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	s = X
	l = Y
	aK = b + 64
	aL = 2
	goto am
an:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[293])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aT == 0 {
		goto ax
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, d, aS, j)
	a = m.M
	aU = ca
ay:
	if 0 <= aU {
		goto az
	}
	v = j
	w = 117
	goto v
ax:
	cb = m.Env.PyObject_SetAttr(m, d, aS, j)
	a = m.M
	aU = cb
	goto ay
az:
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
	cc = m.G26
	if c == cc {
		goto G
	}
	cd = m.G14
	if c == cd {
		goto G
	}
	ce = m.G5
	if c != ce {
		goto aA
	}
G:
	cf = m.G26
	a1 = base.B2i32(c == cf)
	goto C
aA:
	aX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aX {
		a1 = aX
		goto C
	}
	f = 118
	goto a
at:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	a0 = 117
	if aZ != 0 {
		f = a0
		goto a
	}
	bd = e
	be = a0
	goto af
ap:
	t = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[294])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[295])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[290])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	h = Fn11473(m, t+893428, cg, ch, ci, cj)
	a = m.M
	if h == 0 {
		f = 118
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	if u == 1073741823 {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = h
	goto c
aq:
	cn = m.Env.PyObject_SetAttr(m, d, a3, g)
	a = m.M
	a5 = cn
	goto ar
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto t
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto t
}
func Fn12088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, aG, ca, R, aH, ac, aI, ad, aJ, cb, cc, ae, aK, af, aL int32
	var S, cd, ce, cf, cg, ch, aM, ag, ah, aN, ci, aO, aP, ai, p, q int32
	var cj, ck, cl, cm, aQ, cn, c, B, k, co, aR, cp, aj, aS, cq, cr int32
	var g, r, cs, ct, e, cu, aT, cv, aU, cw, cx, T, l, aV, C, aW int32
	var aX, aY, cy, cz, ak, al, aZ, a0, a1, a2, a3, am, D, a4, E, a5 int32
	var a6, a7, a8, F, a9, ba, bb, G, cA, bc, cB, bd, cC, cD, n, be int32
	var bf, o, bg, bh, H, bi, bj, cE, an, bk, cF, cG, f, s, I, cH int32
	var cI, d, bl, bm, bn, cJ, bo, cK, bp, cL, cM, J, bq, br, bs, bt int32
	var cN, bu, cO, bv, cP, cQ, U, h, bw, K, ao, bx, by, cR, cS, ap int32
	var aq, bz, bA, bB, bC, bD, ar, bE, L, N, bF, bG, bH, bI, O, bJ int32
	var bK, bL, t, bM, bN, bO, bP, bQ, bR, V, W, as, at, au, bS, bT int32
	var bU, bV, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, bW, u, v int32
	var i, w, x, y, z, A, bX, bY, bZ, j, X, b0, b1, Y, b2, b3 int32
	var P, Z, cT, cU, cV, aa, b4, b5, ab, b6, b7, b8, Q int32
	var cW int64
	_, _ = cf, cV
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	cW = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto n
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 18317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 29060
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, S+106803, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	b8 = m.G1
	Fn11819(m, b8+18292, 407, b8+1278)
	a = m.M
	Q = 0
f:
	m.G0 = b + 80
	return Q
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 18317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29060
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Z+106803, b+32)
	a = m.M
	goto d
G:
	P = p + 2
	goto a
H:
	P = p + 3
	goto a
g:
	cn = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[300])))
	aR = Fn12089(m, k, co)
	a = m.M
	if B <= aR {
		goto I
	}
	bf = 408
J:
	o = 0
	u = o
	v = o
	i = o
	w = o
	x = bf
	y = o
	z = o
	A = o
b:
	Fn11778(m, u)
	a = m.M
	Fn11778(m, z)
	a = m.M
	Fn11778(m, w)
	a = m.M
	Fn11778(m, y)
	a = m.M
	Fn11778(m, v)
	a = m.M
	Fn11778(m, A)
	a = m.M
	bX = m.G1
	Fn11819(m, bX+18292, x, bX+1278)
	a = m.M
	if i == 0 {
		j = B
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		j = B
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		j = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = B
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		Q = j
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		Q = j
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		Q = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = j
	goto f
p:
	aM = (2 - l2) & 3
	if aM == 0 {
		ai = l2
		goto K
	}
	ag = l2
	ah = b + 72 + l2<<2
	aN = aM
L:
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ci == 0 {
		P = ag
		goto a
	}
	aO = ag + 1
	aP = aN + -1
	if aP != 0 {
		ag = aO
		ah = ah + 4
		aN = aP
		goto L
	}
	ai = aO
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ai
	q = b + 72 + ai<<2
M:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cj == 0 {
		P = p
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if ck != 0 {
		goto N
	}
	P = p + 1
	goto a
D:
	cg = m.G1
	ch = Fn12005(m, l3, aH, b+56, b+72, l2, R, cg+18317)
	a = m.M
	if ch < 0 {
		goto d
	}
	goto p
n:
	if l2 != 2 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto g
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cb = m.G1
	cc = Fn12005(m, l3, aH, b+56, b+72, l2, R, cb+18317)
	a = m.M
	if cc < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
E:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto o
N:
	cl = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cl == 0 {
		goto G
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cm == 0 {
		goto H
	}
	aQ = p + 4
	if aQ != 2 {
		p = aQ
		q = q + 16
		goto M
	}
	goto g
k:
	bW = 0
	u = bW
	v = aA
	i = aB
	w = aC
	x = aD
	y = aE
	z = aF
	A = bW
	goto b
l:
	aA = 0
	aB = av
	aC = aw
	aD = ax
	aE = ay
	aF = az
	goto k
q:
	av = bS
	aw = bT
	ax = bU
	ay = 0
	az = bV
	goto l
m:
	bS = as
	bT = 0
	bU = at
	bV = au
	goto q
h:
	as = V
	at = W
	au = 0
	goto m
r:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	V = bQ
	W = bR
	goto h
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		j = bM
		goto c
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	j = bO
	goto c
T:
	cN = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[301])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bv == 0 {
		goto U
	}
	cP = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	U = cP
V:
	if U != 0 {
		goto W
	}
	av = f
	aw = I
	ax = 414
	ay = d
	az = J
	goto l
s:
	av = bq
	aw = br
	ax = bs
	ay = bt
	az = 0
	goto l
X:
	cJ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[302])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bp == 0 {
		goto Y
	}
	cL = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	J = cL
Z:
	if J != 0 {
		goto T
	}
	bq = f
	br = I
	bs = s
	bt = d
	goto s
t:
	bS = bl
	bT = bm
	bU = bn
	bV = 0
	goto q
aa:
	bg = 0
	bh = Fn12050(m, k, n)
	a = m.M
	if bg <= bh {
		goto ab
	}
	H = 0
	u = n
	v = H
	i = H
	w = bg
	x = be
	y = H
	z = H
	A = H
	goto b
I:
	if aR == 0 {
		goto ac
	}
	cp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[303])))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		g = aj
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[303])))
	g = cr
ad:
	r = 410
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[304])))
	e = Fn11814(m, ct)
	a = m.M
	if e == 0 {
		V = g
		W = r
		goto h
	}
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[301])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aU == 0 {
		goto ae
	}
	cw = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	T = cw
af:
	if T == 0 {
		bl = g
		bm = e
		bn = r
		goto t
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bq = g
		br = e
		bs = r
		bt = T
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	C = m.Env.PyUnicode_Format(m, g, l)
	a = m.M
	if C != 0 {
		goto ah
	}
	aW = 0
	aA = l
	aB = g
	aC = e
	aD = r
	aE = aW
	aF = aW
	goto k
ac:
	cA = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[305])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bd == 0 {
		goto ai
	}
	cC = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	n = cC
aj:
	be = 411
	if n != 0 {
		goto aa
	}
	bf = be
	goto J
ae:
	cx = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	T = cx
	goto af
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G32
	if cy == cz {
		goto ak
	}
	a3 = b + 60
	am = 0
	D = e
	a4 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	E = Fn11812(m, D, a3, a4)
	a = m.M
	Fn11778(m, am)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if E == 0 {
		V = g
		W = r
		goto h
	}
	F = 0
	Fn11853(m, E, F, F, F)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		as = g
		at = r
		au = F
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	bb = 410
	G = 0
	if ba != 0 {
		u = G
		v = G
		i = g
		w = G
		x = bb
		y = G
		z = F
		A = G
		goto b
	}
	bP = E
	bQ = g
	bR = bb
	goto r
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	a3 = b + 56
	am = al
	D = ak
	a4 = 2
	goto al
ai:
	cD = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	n = cD
	goto aj
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bh == 0 {
		goto S
	}
	cE = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[306])))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		f = an
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[306])))
	f = cG
ao:
	s = 413
	I = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[304])))
	d = Fn11814(m, cI)
	a = m.M
	if d != 0 {
		goto X
	}
	bl = f
	bm = I
	bn = s
	goto t
Y:
	cM = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	J = cM
	goto Z
U:
	cQ = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	U = cQ
	goto V
W:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if h == 0 {
		aA = U
		aB = f
		aC = I
		aD = s
		aE = d
		aF = J
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	K = m.Env.PyUnicode_Format(m, f, h)
	a = m.M
	if K == 0 {
		ao = 0
		u = ao
		v = ao
		i = f
		w = I
		x = s
		y = d
		z = ao
		A = h
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G32
	if cR == cS {
		goto aq
	}
	bD = b + 60
	ar = 0
	bE = -2147483647
	L = d
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	N = Fn11812(m, L, bD, bE)
	a = m.M
	Fn11778(m, ar)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if N == 0 {
		V = f
		W = s
		goto h
	}
	O = 0
	Fn11853(m, N, O, O, O)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		as = f
		at = s
		au = O
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	bL = 413
	t = 0
	if bK == t {
		bP = N
		bQ = f
		bR = bL
		goto r
	}
	u = t
	v = t
	i = f
	w = t
	x = bL
	y = t
	z = O
	A = t
	goto b
aq:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz + 1
as:
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
at:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bD = b + 56
	ar = aq
	bE = 2
	L = ap
	goto ar
}
func Fn12226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	cU = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[308])))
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
	aK = v + 29060
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+106803, b)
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
	Fn11819(m, aN+9365, 1835, aN+1278)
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
	Fn11819(m, bI+9365, i, bI+1278)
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
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[305])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[309])))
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
	bW = Fn12005(m, l3, l1+l2<<2, b+64, b+56, l2, X, bV+9421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107423
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, F+106803, b+32)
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
	aK = v + 107423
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
	a0 = Fn12050(m, c, n)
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	a3 = 1853
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	x = Fn11812(m, ct, b+68, -2147483647)
	a = m.M
	if x == ae {
		y = a3
		z = c
		A = ae
		goto b
	}
	L = 0
	Fn11853(m, x, L, L, L)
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
	ag = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[311])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[312])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[314])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[315])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[316])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[317])))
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
func Fn12350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c4 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[318])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 89145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 107423
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, W+106803, b)
	a = m.M
b:
	b6 = m.G1
	Fn12287(m, b6+89140, 389, b6+3254)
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
	Fn12287(m, b1+89140, ad, b1+3254)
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
	Fn12287(m, bT+89140, e, bT+3254)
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
	m.Env.PyErr_SetString(m, c3, c1+59046)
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[319])))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cM = m.G33
	if cL == cM {
		f = aa
		goto O
	}
	bg = Fn12351(m, aa, cK)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[319])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cQ = m.G33
	if cP == cQ {
		j = ab
		goto P
	}
	bk = Fn12351(m, ab, cO)
	a = m.M
	if bk == 0 {
		goto v
	}
	j = bk
P:
	as = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[321])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(as+697376+au<<2)))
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
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[322])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[323])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	aN = 391
	cu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[325])))
	ak = 0
	l = Fn12282(m, cu, b+64, 1, ak, ak)
	a = m.M
	if l == ak {
		e = aN
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[324])))
	c = Fn12283(m, l, cw)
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
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[328])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[326])))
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
	ca = Fn12327(m, l3, l1+l2<<2, b+64, ah, b+52, l2, af, b9+89145, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 89145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107423
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, U+106803, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[329])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		P = c
		Q = ao
		R = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[329])))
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
	bb = Fn12289(m, ap)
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
	B = Fn12286(m, c0, b+60, -2147483647, bI)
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
	Fn12349(m, B)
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
