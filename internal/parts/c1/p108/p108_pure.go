//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p107"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 76187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29282
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, C+107279, b)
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
	Fn780(m, bF+76160, 1601, bF+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 76187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29282
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+107279, b+32)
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
	bO = Fn927(m, l3, am, b+56, Z, b+72, l2, B, bN+76187, Z)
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
	bJ = Fn927(m, l3, am, b+56, W, b+72, l2, B, bI+76187, W)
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
	Fn780(m, bw+76160, j, bw+2244)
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
	ct = m.Env.Py_EnterRecursiveCall(m, cs+14230)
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
	m.Env.PyErr_SetString(m, cx, cv+53532)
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
func Fn1319(m *base.Module) int32 {
	a := m.M
	var al, b, F, c, A, am, an, ao, ap, G, B, aq, ar, as, at, au int32
	var H, g, av, aw, ax, ay, az, aA, aB, aC, I, h, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, J, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT, K int32
	var i, aU, aV, aW, aX, aY, aZ, a0, a1, L, w, a2, a3, a4, a5, a6 int32
	var a7, N, x, a8, a9, ba, bb, bc, bd, O, e, be, bf, bg, bh, bi int32
	var P, bj, bk, bl, bm, Q, l, bn, bo, bp, bq, br, bs, bt, R, n int32
	var bu, bv, bw, bx, by, bz, bA, S, y, bB, bC, bD, bE, bF, bG, T int32
	var z, bH, bI, bJ, bK, bL, bM, U, o, bN, bO, bP, bQ, bR, bS, bT int32
	var V, p, bU, bV, bW, bX, bY, bZ, b0, W, q, b1, b2, b3, b4, b5 int32
	var b6, b7, X, r, b8, b9, ca, cb, cc, cd, ce, Y, s, cf, cg, ch int32
	var ci, cj, ck, cl, Z, j, cm, cn, co, cp, cq, cr, cs, ct, aa, t int32
	var cu, cv, cw, cx, cy, cz, cA, ab, u, cB, cC, cD, cE, cF, cG, cH int32
	var ac, v, cI, cJ, cK, cL, cM, cN, cO, ad, k, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, ae, d, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var af, ag, ah, D, ai, E, aj, ak, C int32
	var c8 int64
	al = m.G0
	b = al - 128
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		C = F
		goto b
	}
	A = m.G1
	c8 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	G = Fn1333(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158]))) = G
	if G == 0 {
		goto a
	}
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	H = Fn1333(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[163]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	I = Fn1333(m, b+84, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	J = Fn1333(m, b+80, b+96, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	K = Fn1333(m, b+76, b+96, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	L = Fn1333(m, b+72, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186]))) = L
	if L == 0 {
		goto a
	}
	w = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[155])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	N = Fn1333(m, b+68, b+96, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191]))) = N
	if N == 0 {
		goto a
	}
	x = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	O = Fn1333(m, b+64, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	Q = Fn1333(m, b+60, b+96, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203]))) = Q
	if Q == 0 {
		goto a
	}
	l = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	R = Fn1333(m, b+56, b+96, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211])))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	S = Fn1333(m, b+52, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	T = Fn1333(m, b+48, b+96, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217]))) = T
	if T == 0 {
		goto a
	}
	z = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	bL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[220])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[221])))
	U = Fn1333(m, b+44, b+96, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222]))) = U
	if U == 0 {
		goto a
	}
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	V = Fn1333(m, b+40, b+96, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	W = Fn1333(m, b+36, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	X = Fn1333(m, b+32, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236])))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	Y = Fn1333(m, b+28, b+96, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[237]))) = Y
	if Y == 0 {
		goto a
	}
	s = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[239])))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	Z = Fn1333(m, b+24, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[241]))) = Z
	if Z == 0 {
		goto a
	}
	j = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	aa = Fn1333(m, b+20, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244]))) = aa
	if aa == 0 {
		goto a
	}
	t = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224])))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	ab = Fn1333(m, b+16, b+96, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247]))) = ab
	if ab == 0 {
		goto a
	}
	u = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	ac = Fn1333(m, b+12, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[250]))) = ac
	if ac == 0 {
		goto a
	}
	v = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[252])))
	ad = Fn1333(m, b+8, b+96, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[253]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	ae = Fn1333(m, b+4, b+96, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257]))) = ae
	if ae == 0 {
		goto a
	}
	d = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	af = Fn1333(m, b, b+96, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265]))) = af
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		C = 0
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	D = 0
	if ah == D {
		ak = D
		goto c
	}
	C = D
b:
	m.G0 = b + 128
	return C
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = ak
	goto b
a:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		C = F
		goto b
	}
	E = -1
	aj = ai + E
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		C = E
		goto b
	}
	ak = E
	goto c
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bH, b, g, Z, aa, l, ab, ac, bI, Q, R, ad, ae, af, bJ int32
	var bK, n, ag, ah, ai, aj, ak, al, am, an, ao, ap, D, aq, E, bL int32
	var bM, bN, h, t, bO, bP, bQ, ar, as, at, F, S, bR, bS, bT, au int32
	var av, bU, bV, o, aw, ax, bW, ay, bX, az, bY, bZ, e, aA, aB, aC int32
	var i, b0, aD, T, U, b1, b2, aE, b3, b4, b5, b6, aF, G, aG, aH int32
	var aI, aJ, aK, aL, b7, aM, b8, aN, b9, ca, j, H, cb, aO, cc, aP int32
	var cd, ce, f, I, aQ, cf, aR, aS, aT, aU, cg, V, ch, A, aV, aW int32
	var ci, cj, ck, aX, aY, k, cl, aZ, cm, a0, cn, co, p, J, a1, cp int32
	var cq, W, X, a2, a3, a4, a5, a6, a7, y, B, a8, a9, ba, bb, bc int32
	var bd, Y, be, q, cr, bf, cs, bg, ct, cu, bh, bi, bj, bk, bl, bm int32
	var bn, r, u, v, w, bo, bp, K, L, N, bq, br, c, d, bs, z int32
	var C, bt, bu, O, bv, bw, bx, by, bz, bA, bB, P, cv, cw, cx, bC int32
	var bD, bE, bF, bG, x int32
	var cy int64
	_, _ = bN, cx
	s = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == s {
		x = s
		goto c
	}
	Z = 1
	if Z < l2 {
		goto F
	}
	aa = Z
G:
	l = m.Env.PyTuple_FromArray(m, l1+4, aa+-1)
	a = m.M
	if l != 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		x = s
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac == 0 {
		bB = s
		goto j
	}
	x = s
c:
	m.G0 = b + 80
	return x
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bG = m.G1
	Fn2266(m, bG+11707, 492, bG+777)
	a = m.M
	x = s
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 107899
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, P+107279, b+32)
	a = m.M
	goto b
j:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = bB
	goto c
H:
	bI = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto n
	}
	if l2 == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
I:
	ae = 1
	if l2 < ae {
		goto K
	}
	af = ae
L:
	bJ = m.G1
	bK = Fn2356(m, l3, l1+l2<<2, b+64, g, b+60, af, Q, bJ+12021, 1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK < 0 {
		goto M
	}
	if 0 < l2 {
		h = n
		goto e
	}
	ag = (1 - l2) & 7
	if ag == 0 {
		al = l2
		goto N
	}
	ah = l2
	ai = ag
O:
	if n == 0 {
		goto m
	}
	aj = ah + 1
	ak = ai + -1
	if ak != 0 {
		ah = aj
		ai = ak
		goto O
	}
	al = aj
N:
	if uint32(l2+6) < 7 {
		h = n
		goto e
	}
	am = al + -1
P:
	if n == 0 {
		goto m
	}
	an = am + 8
	if an != 0 {
		am = an
		goto P
	}
	h = n
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto Q
	}
	bO = m.G1
	bP = m.G6
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+53379)
	a = m.M
R:
	c = 0
	d = 493
a:
	bs = m.G1
	Fn2266(m, bs+11707, d, bs+777)
	a = m.M
	z = c
	C = 0
o:
	if z == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		x = C
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		x = C
		goto c
	}
	bB = C
	goto j
F:
	aa = l2
	goto G
n:
	if l2 < 1 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	h = D
	goto e
K:
	af = l2
	goto L
M:
	if n == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 12021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107899
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+107279, b)
	a = m.M
	goto b
U:
	bW = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[267])))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if az == 0 {
		goto V
	}
	bY = m.T0[az].(func(*base.Module, int32, int32) int32)(m, o, ay)
	a = m.M
	e = bY
W:
	if e != 0 {
		goto X
	}
	aA = 0
	r = o
	u = aA
	v = 493
	w = aA
d:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if w == 0 {
		c = u
		d = v
		goto a
	}
	K = u
	L = v
	N = w
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		c = K
		d = L
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		c = K
		d = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = K
	d = L
	goto a
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	as = b + 68
	at = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[268])))
	S = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[269])))
	if S != bR {
		goto aa
	}
	au = 24
ab:
	av = *(*int32)(unsafe.Add(a, uint32(F+au)))
	if av == 0 {
		goto r
	}
	bU = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, as, -2147483646, 0)
	a = m.M
	o = bU
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if o != 0 {
		goto U
	}
	goto R
r:
	bV = m.Env.PyObject_VectorcallDict(m, F, as, int32(-2147483646), int32(0))
	a = m.M
	o = bV
	goto ac
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bS&8 == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)+28))
	au = bT
	goto ab
V:
	bZ = m.Env.PyObject_GetAttr(m, o, ay)
	a = m.M
	e = bZ
	goto W
X:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	i = m.Env.PyDict_Copy(m, g)
	a = m.M
	if i == 0 {
		K = 0
		L = 493
		N = e
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b0)+64))
	if aD == 0 {
		goto ad
	}
	T = 0
	U = 493
	b1 = m.G1
	b2 = m.Env.Py_EnterRecursiveCall(m, b1+14230)
	a = m.M
	if b2 != 0 {
		r = i
		u = T
		v = U
		w = e
		goto d
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, e, l, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		G = aE
		goto u
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		r = i
		u = T
		v = U
		w = e
		goto d
	}
	b4 = m.G1
	b5 = m.G24
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+53532)
	a = m.M
	r = i
	u = T
	v = U
	w = e
	goto d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	b7 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[270])))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aN == 0 {
		goto ae
	}
	b9 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	j = b9
af:
	H = 494
	if j != 0 {
		goto ag
	}
	c = 0
	d = H
	goto a
ad:
	aF = m.Env.PyObject_Call(m, e, l, i)
	a = m.M
	if aF != 0 {
		G = aF
		goto u
	}
	r = i
	u = 0
	v = 493
	w = e
	goto d
ae:
	ca = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	j = ca
	goto af
ag:
	cb = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[271])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aP == 0 {
		goto ah
	}
	cd = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	f = cd
ai:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < I {
		goto y
	}
	aQ = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cf = m.G5
	if f != cf {
		goto ak
	}
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		q = aR
		goto z
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	q = aT
z:
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[272])))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if bg == 0 {
		goto al
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, h, bf, q)
	a = m.M
	bh = ct
am:
	bi = 0
	if bi <= bh {
		goto an
	}
	r = q
	u = f
	v = 495
	w = bi
	goto d
ah:
	ce = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	f = ce
	goto ai
h:
	cl = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[273])))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a0 == 0 {
		goto ao
	}
	cn = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, k, aZ)
	a = m.M
	p = cn
ap:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if p == 0 {
		goto aq
	}
	if 1073741823 < J {
		goto A
	}
	a1 = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cq = m.G32
	if cp == cq {
		goto ar
	}
	a6 = -2147483647
	a7 = b + 68
	y = 0
	B = p
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	a8 = 0
	a9 = Fn2257(m, B, a7, a6, a8)
	a = m.M
	if y == a8 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if a9 != 0 {
		q = a9
		goto z
	}
	c = f
	d = 495
	goto a
aj:
	if I <= 1073741823 {
		goto at
	}
	c = 0
	d = H
	goto a
ak:
	aU = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[274])))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[275])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if A == 0 {
		goto au
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		k = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aV + 1
	k = A
	goto h
au:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto C
	}
	ci = m.G20
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aW, cj)
	a = m.M
	if ck != 0 {
		goto av
	}
	c = f
	d = 495
	goto a
C:
	aX = Fn2273(m, V)
	a = m.M
	if aX != 0 {
		k = aX
		goto h
	}
	c = f
	d = 495
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
at:
	aY = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		c = 0
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = 0
	d = H
	goto a
ao:
	co = m.Env.PyObject_GetAttr(m, k, aZ)
	a = m.M
	p = co
	goto ap
aq:
	Y = 495
	if 1073741823 < J {
		c = f
		d = Y
		goto a
	}
	be = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		c = f
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = f
	d = Y
	goto a
ar:
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ax:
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
	a6 = 2
	a7 = b + 64
	y = X
	B = W
	goto as
al:
	cu = m.Env.PyObject_SetAttr(m, h, bf, q)
	a = m.M
	bh = cu
	goto am
an:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		z = f
		C = bl
		goto o
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	z = f
	C = bn
	goto o
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, c, P, aT, d, aU, aV, aW, aX, Q int32
	var aY, R, z, S, A, B, T, U, C, V, aZ, h, W, D, E, X int32
	var a0, Y, F, f, a1, a2, a3, q, G, Z, H, aa, a4, ab, I, ac int32
	var a5, ad, i, J, a6, K, a7, ae, af, ag, r, ah, ai, a8, a9, ba int32
	var aj, bb, bc, bd, j, ak, al, be, am, an, s, ao, ap, k, aq, ar int32
	var bf, L, t, as, at, bg, bh, l, au, av, aw, ax, ay, bi, az, bj int32
	var bk, bl, bm, bn, u, bo, N, aA, aB, bp, bq, br, bs, v, aC, aD int32
	var bt, bu, bv, bw, aE, aF, bx, O, g, n, aG, aH, aI, by, bz, bA int32
	var bB, bC, bD, bE, bF, o, p, w, bG, x, aJ, aK, y, aL, aM, e int32
	_, _, _, _ = bd, bh, bC, bG
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	if aO == 0 {
		goto y
	}
	aQ = m.G1
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+58699)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	aT = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 == d {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aW&64 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < Q {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aY&64 == 0 {
		goto o
	}
	R = 1
	if l1 == d {
		h = R
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= S {
		goto C
	}
	W = 0
D:
	K = W
p:
	if K == 0 {
		goto E
	}
A:
	a7 = Fn2488(m, c)
	a = m.M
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
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if 0 <= a7 {
		goto f
	}
a:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aL = Fn2469(m, l0, y, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL != 1 {
		goto F
	}
	e = aM
	goto b
f:
	bi = m.G5
	if l3 == bi {
		u = 0
		goto i
	}
	az = 0
	if l3 == az {
		u = az
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+68548)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[276])))
	if a9 != ba {
		goto G
	}
	aj = Fn2485(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	k = aj
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = k
	goto b
g:
	a6 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = a6
	goto p
o:
	if Q&67108864 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto I
	}
	J = 0
s:
	K = J
	goto p
c:
	W = h
	goto D
B:
	C = l1
J:
	if C == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if V != d {
		C = V
		goto J
	}
	h = R
	goto c
C:
	A = z + 16
	B = S + -1
L:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(T == d)
	if T == d {
		h = U
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto L
	}
	h = U
	goto c
K:
	aZ = m.G23
	h = base.B2i32(d == aZ)
	goto c
I:
	E = d + 16
	X = D
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a0 {
		goto N
	}
	Y = X + -1
	if Y != 0 {
		E = E + 4
		X = Y
		goto M
	}
	F = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a3&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		i = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Z < 1 {
		goto d
	}
	H = G + 16
	aa = Z
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == f {
		i = q
		goto e
	}
	ab = aa + -1
	if ab == 0 {
		goto d
	}
	H = H + 4
	aa = ab
	goto Q
N:
	J = 1
	goto s
e:
	J = i
	goto s
R:
	i = 0
	goto e
d:
	ad = F + 1
	if ad != D {
		F = ad
		goto O
	}
	goto R
P:
	I = l1
S:
	if I == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ac != f {
		I = ac
		goto S
	}
	i = q
	goto e
T:
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn2474(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[277])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	e = am
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	an = 1
X:
	s = Fn2476(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		k = s
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		k = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = s
	goto j
W:
	an = 2
	goto X
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = Fn2475(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn2469(m, l0, l, b+60)
	a = m.M
	if l == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = ay
		goto b
	}
	Fn2470(m, au, ay, 0)
	a = m.M
	e = ax
	goto b
i:
	bo = m.G5
	if l2 == bo {
		goto Y
	}
	N = l2
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if aB&1073741824 == 0 {
		goto aa
	}
	if N != 0 {
		goto ab
	}
	o = l1
	p = 0
	w = aA
m:
	m.Env.PyErr_SetObject(m, w, o)
	a = m.M
	if u == 0 {
		goto ac
	}
	bG = m.Env.PyException_SetTraceback(m, o, u)
	a = m.M
ac:
	if p == 0 {
		goto a
	}
	x = p
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
Y:
	N = 0
	goto Z
aa:
	if -1 < aB {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bs&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if aC&1073741824 == 0 {
		aE = aC
		goto v
	}
	aD = 0
	if v != l1 {
		goto af
	}
	o = l2
	p = aD
	w = l1
	goto m
ab:
	bp = m.G1
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+62056)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+48367)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if by&64 == 0 {
		goto ag
	}
	o = n
	p = n
	w = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	g = O
	goto n
v:
	if aE&67108864 == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		g = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
	g = l2
	goto n
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	aE = bw
	goto v
ae:
	bu = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bu
	goto x
af:
	bt = m.Env.PyObject_IsSubclass(m, v, l1)
	a = m.M
	switch bt + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		o = l2
		p = aD
		w = v
		goto m
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bx = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bx
	goto x
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+97449, b)
	a = m.M
	x = n
	goto ad
F:
	Fn2470(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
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
	c3 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[278])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 24194
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 107899
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+107279, b+48)
	a = m.M
a:
	cf = m.G1
	Fn2591(m, cf+24172, 484, cf+2886)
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
	Fn2591(m, cc+24172, K, cc+2886)
	a = m.M
	L = aK
	goto w
Q:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[279])))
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
	cj = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, ci+24194, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 24194
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 107899
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, O+107279, b+80)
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
	bC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[280])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[281])))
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
	bQ = 29282
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	c0 = m.G34
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bP+56102, b+32)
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
	cK = m.Env.PyErr_Format(m, cJ, cH+107363, b)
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
	bj = 29282
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bi+56102, b+16)
	a = m.M
	Z = ar
	goto h
ay:
	bj = 107899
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
	bQ = 107899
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
	c6 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[278])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 21364
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 107899
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+107279, b+48)
	a = m.M
a:
	ci = m.G1
	Fn2591(m, ci+21342, 495, ci+2886)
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
	Fn2591(m, cf+21342, K, cf+2886)
	a = m.M
	L = aK
	goto w
R:
	ct = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[279])))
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
	cm = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+108, l2, af, cl+21364, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 21364
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 107899
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, O+107279, b+80)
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
	bC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[280])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[281])))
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
	bT = 29282
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + bT
	c3 = m.G34
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bS+56102, b+32)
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
	cN = m.Env.PyErr_Format(m, cM, cK+107363, b)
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
	bj = 29282
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + bj
	cO = m.G34
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, bi+56102, b+16)
	a = m.M
	Z = ar
	goto h
aA:
	bj = 107899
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
	bT = 107899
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
	cD = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 60310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29282
	cp = m.G16
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, y+107279, b)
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
	Fn3552(m, bT+60280, 193, bT+3459)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 60310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29282
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+107279, b+32)
	a = m.M
	goto e
b:
	cs = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[288])))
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
	d = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[289])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[290])))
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
	x = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[287])))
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
	bW = Fn3650(m, l3, l1+l2<<2, b+64, b+112, l2, U, bV+60310)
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
	p = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[287])))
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
	Fn3552(m, bh+60280, 207, bh+3459)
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
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, ca, b, cb, ag, ah, aA, ai, cc, cd, t, I, ce, cf, cg, J int32
	var aB, s, aj, j, aC, ch, ci, aD, K, cj, ck, cl, aE, aF, aG, aH int32
	var L, N, O, cm, aI, ak, d, P, aJ, h, i, u, cn, co, aK, cp int32
	var al, aL, am, aM, aN, an, ao, aO, aP, cq, cr, cs, aQ, aR, aS, aT int32
	var aU, aV, aW, c, aX, aY, ct, cu, aZ, a0, Q, a1, cv, a2, ap, a3 int32
	var a4, x, cw, cx, cy, cz, aq, a5, a6, cA, cB, cC, R, a7, ar, a8 int32
	var a9, ba, as, y, z, bb, bc, g, bd, be, cD, at, v, A, bf, cE int32
	var cF, bg, bh, bi, bj, bk, e, f, bl, bm, bn, bo, bp, bq, cG, cH int32
	var k, br, bs, S, bt, bu, cI, cJ, T, bv, au, bw, bx, by, bz, bA int32
	var cK, cL, av, bB, bC, l, cM, aw, cN, ax, bD, bE, U, ay, bF, bG int32
	var bH, bI, bJ, cO, bK, bL, cP, cQ, cR, bM, bN, bO, V, bP, W, X int32
	var Y, Z, aa, w, ab, ac, ad, ae, bQ, bR, B, C, D, E, F, bS int32
	var bT, n, o, p, q, r, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, G, af, b7, b8, b9, H int32
	var cS int64
	_, _, _, _, _ = cg, cl, cz, cC, cR
	az = 0
	ca = m.G0
	b = ca - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	cb = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	if l3 == az {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto a
	}
	if ag == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 24403
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 107899
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, K+107279, b+48)
	a = m.M
a:
	b9 = m.G1
	Fn8167(m, b9+24387, 274, b9+1010)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
x:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		H = G
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		H = G
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b8
	if b8 != 0 {
		H = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	H = G
	goto d
c:
	b6 = m.G1
	Fn8167(m, b6+24387, 275, b6+1010)
	a = m.M
	G = aj
	goto x
b:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if p == 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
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
	if q == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
l:
	aJ = 0
	h = aJ
	i = aJ
	u = ak
R:
	if P != 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != co {
		goto T
	}
	if aK <= u {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cp+u<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if aL < 1073741824 {
		aN = aL
		an = al
		goto z
	}
	ao = al
A:
	c = ao
	aX = u + 1
U:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G13
	if aY == ct {
		goto V
	}
	cu = m.G11
	if aY != cu {
		goto W
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		x = aZ
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		a2 = a0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cv
X:
	ap = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a3 <= 1073741823 {
		a9 = a3
		ba = Q
		as = ap
		goto C
	}
	y = Q
	z = ap
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		e = y
		f = z
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc == 0 {
		bi = y
		bj = c
		bk = z
		goto E
	}
	e = y
	f = z
f:
	if h == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
Y:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	k = m.Env.PyObject_VectorcallMethod(m, cH, b+104, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	S = 0
	if k == S {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bt + 1
Z:
	bu = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	T = m.Env.PyObject_VectorcallMethod(m, cJ, b+104, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto o
	}
	au = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		bx = au
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw
aa:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if T == 0 {
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
ab:
	bA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	av = m.Env.PyObject_VectorcallMethod(m, cL, b+104, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if av == 0 {
		bF = T
		goto I
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto ac
	}
	aa = av
	w = e
	ab = T
	ac = f
	ad = S
	ae = 0
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	B = aa
	C = ab
	D = ad
	E = ae
	F = ac
ad:
	if F == 0 {
		n = B
		o = C
		p = d
		q = D
		r = E
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		n = B
		o = C
		p = d
		q = D
		r = E
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		n = B
		o = C
		p = d
		q = D
		r = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	n = B
	o = C
	p = d
	q = D
	r = E
	goto b
ae:
	aH = 0
	L = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if L != 0 {
		goto af
	}
	N = 0
	n = N
	o = aH
	p = N
	q = N
	r = N
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	aG = 0
	ak = aG
	d = s
	P = aG
	goto l
ah:
	if t == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
q:
	aj = 0
	j = m.Env.PyList_New(m, aj)
	a = m.M
	if j == aj {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ch = m.G11
	if aC == ch {
		goto ai
	}
	ci = m.G13
	if aC != ci {
		goto ae
	}
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if aD <= 1073741823 {
		goto ag
	}
	ak = 0
	d = s
	P = 0
	goto l
v:
	if l2 != 1 {
		goto Q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	s = J
	goto q
w:
	ai = 0
	cc = m.G1
	cd = Fn8404(m, l3, l1+l2<<2, b+104, ai, b+100, l2, ag, cc+24403, ai)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cd < ai {
		goto ah
	}
	if l2 != 0 {
		s = t
		goto q
	}
	if t != 0 {
		s = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I + 24403
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I + 107899
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, I+107279, b+80)
	a = m.M
	goto a
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	goto w
af:
	O = 0
	cm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cm)+112))
	if aI == O {
		n = O
		o = aH
		p = L
		q = O
		r = O
		goto b
	}
	ak = -1
	d = L
	P = aI
	goto l
r:
	if h == 0 {
		B = W
		C = X
		D = Y
		E = Z
		F = i
		goto ad
	}
	aa = W
	w = h
	ab = X
	ac = i
	ad = Y
	ae = Z
	goto p
g:
	bP = 0
	W = V
	X = c
	Y = bP
	Z = bP
	goto r
K:
	bO = 0
	W = bM
	X = bO
	Y = bO
	Z = bN
	goto r
L:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	cO = Fn8439(m)
	a = m.M
	if cO != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	bK = m.G1
	if v != 0 {
		goto am
	}
	bL = 29282
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + bL
	cP = m.G34
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bK+56102, b+32)
	a = m.M
al:
	bM = v
	bN = 0
	goto K
I:
	bG = 0
	aa = bG
	w = e
	ab = bF
	ac = f
	ad = S
	ae = bG
	goto p
ao:
	bF = 0
	goto I
e:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto N
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if h == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	G = j
	goto x
S:
	aO = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aO != 0 {
		c = aO
		aX = u
		goto U
	}
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto e
	}
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn8202(m, aP, cr)
	a = m.M
	if cs != 0 {
		goto ap
	}
	aQ = 0
	bM = aQ
	bN = aQ
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
	ao = an
	goto A
T:
	if aK <= u {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+u<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		ao = am
		goto A
	}
	aN = aM
	an = am
	goto z
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
E:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = bi
	f = bk
	goto f
W:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto aq
	}
	V = 0
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(as))) = a9 + 1
	y = ba
	z = as
	goto D
ar:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
as:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741824 <= a8 {
		y = R
		z = ar
		goto D
	}
	a9 = a8
	ba = R
	as = ar
	goto C
B:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cw = m.G1
	cx = m.G34
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+107363, b)
	a = m.M
	V = 0
	goto g
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ar
	}
	x = a4
	goto B
at:
	aq = 0
	if x < aq {
		V = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	a5 = m.G1
	if x == 1 {
		goto au
	}
	a6 = 29282
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	cA = m.G34
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, a5+56102, b+16)
	a = m.M
	V = aq
	goto g
au:
	a6 = 107899
	goto av
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	v = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if v == 0 {
		bH = 0
		goto L
	}
	A = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if A == 0 {
		bH = 1
		goto L
	}
	bf = 0
	cE = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cF = Fn8436(m, cE, 2)
	a = m.M
	if !(bf <= cF) {
		W = v
		X = bf
		Y = g
		Z = A
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		e = v
		f = A
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		e = v
		f = A
		goto f
	}
	bi = v
	bj = g
	bk = A
	goto E
G:
	goto ao
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	cM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cM <= aw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw + 1
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cN+aw<<2))) = l
	U = 0
u:
	ay = 0
	if U == ay {
		h = e
		i = f
		u = aX
		goto R
	}
	aa = ay
	w = e
	ab = ay
	ac = f
	ad = S
	ae = l
	goto p
aw:
	ax = m.Env.PyList_Append(m, j, l)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		U = ax
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		U = ax
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	U = ax
	goto u
am:
	bL = 107899
	goto an
}
func Fn8812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, ab, bD, F, ac, Q, ad, R, ae, bE, bF, S, af, T, ag int32
	var G, bG, bH, bI, bJ, bK, ah, U, V, ai, bL, aj, ak, W, u, v int32
	var bM, bN, bO, bP, al, d, c, bQ, bR, am, an, bS, bT, ao, ap, aq int32
	var ar, bU, X, bV, y, as, at, bW, bX, bY, au, i, bZ, av, b0, aw int32
	var b1, b2, s, ax, ay, az, aA, aB, aC, aD, b3, aE, b4, aF, b5, b6 int32
	var t, aG, b7, aH, b8, aI, b9, ca, w, cb, cc, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, cd, ce, cf, cg, ch, ci, cj, ck, cl, aR, cm, aS, cn int32
	var co, e, aT, H, cp, cq, h, aU, aV, x, cr, cs, aW, aX, aY, ct int32
	var Y, I, aZ, g, cu, a0, cv, cw, Z, a1, cx, cy, cz, cA, aa, a2 int32
	var J, a3, a4, a5, a6, a7, cB, cC, a8, cD, cE, z, a9, ba, bb, bc int32
	var j, k, l, n, bd, be, A, B, C, bf, bg, bh, bi, bj, bk, bl int32
	var p, q, r, bm, bn, bo, bp, bq, br, f, bs, o, K, bt, bu, L int32
	var bv, bw, D, N, cF, cG, cH, O, bx, by, P, bz, bA, bB, E int32
	var cI int64
	_, _ = bI, cH
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cI = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto n
	}
	ac = l1 + l2<<2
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
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 44768
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29282
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+107279, b)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bB = m.G1
	Fn8677(m, bB+44749, 313, bB+1614)
	a = m.M
	E = 0
g:
	m.G0 = b + 80
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 44768
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29282
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, N+107279, b+32)
	a = m.M
	goto e
I:
	D = u + 2
	goto c
J:
	D = u + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G27
	if bQ != bR {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	an = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ao != 0 {
		o = ao
		goto d
	}
	f = 321
a:
	bs = m.G1
	Fn8677(m, bs+44749, f, bs+1614)
	a = m.M
	o = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		E = o
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		E = o
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		E = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = o
	goto g
q:
	ah = (2 - l2) & 3
	if ah == 0 {
		W = l2
		goto M
	}
	U = l2
	V = b + 56 + l2<<2
	ai = ah
N:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if bL == 0 {
		D = U
		goto c
	}
	aj = U + 1
	ak = ai + -1
	if ak != 0 {
		U = aj
		V = V + 4
		ai = ak
		goto N
	}
	W = aj
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = W
	v = b + 56 + W<<2
O:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if bM == 0 {
		D = u
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bN != 0 {
		goto P
	}
	D = u + 1
	goto c
F:
	bJ = m.G1
	bK = Fn8778(m, l3, ac, b+64, b+56, l2, F, bJ+44768)
	a = m.M
	if bK < 0 {
		goto e
	}
	goto q
n:
	if l2 != 2 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto h
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bE = m.G1
	bF = Fn8778(m, l3, ac, b+64, b+56, l2, F, bE+44768)
	a = m.M
	if bF < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto q
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto o
P:
	bO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bP == 0 {
		goto J
	}
	al = u + 4
	if al != 2 {
		u = al
		v = v + 16
		goto O
	}
	goto h
K:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[299])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[300])))
	bV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bU, X, bV)
	a = m.M
	if y == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		i = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	i = y
r:
	bZ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[301])))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aw == 0 {
		goto V
	}
	b1 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = b1
W:
	if s != 0 {
		goto X
	}
	A = i
	B = 0
	C = 323
s:
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		p = B
		q = C
		r = 0
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	bh = 0
	if bg != 0 {
		p = B
		q = C
		r = bh
		goto i
	}
	bi = A
	bj = B
	bk = C
	bl = bh
Y:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	p = bj
	q = bk
	r = bl
i:
	if p == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if r == 0 {
		f = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		f = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		f = q
		goto a
	}
	bq = q
	br = r
Z:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	f = bq
	goto a
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, at, bX)
	a = m.M
	if bY != 0 {
		goto aa
	}
	f = 323
	goto a
t:
	au = Fn8673(m, X)
	a = m.M
	if au != 0 {
		i = au
		goto r
	}
	f = 323
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
V:
	b2 = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = b2
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	az = m.Env.PyObject_IsInstance(m, c, s)
	a = m.M
	if az != -1 {
		goto ab
	}
	aA = 0
	j = s
	k = aA
	l = 323
	n = aA
b:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		p = k
		q = l
		r = n
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		p = k
		q = l
		r = n
		goto i
	}
	bi = j
	bj = k
	bk = l
	bl = n
	goto Y
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if az == 0 {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
ad:
	b3 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[302])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aF == 0 {
		goto ae
	}
	b5 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	t = b5
af:
	aG = 324
	if t != 0 {
		goto ag
	}
	A = d
	B = 0
	C = aG
	goto s
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = m.G25
	if aQ == cd {
		goto w
	}
	ce = m.G25
	cf = m.Env.PyType_IsSubtype(m, aQ, ce)
	a = m.M
	if cf != 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if ch < 0 {
		goto x
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[303])))
	ck = m.Env.PyObject_HasAttrWithError(m, c, cj)
	a = m.M
	switch ck + 1 {
	case 0:
		f = 328
		goto a
	case 1:
		goto x
	default:
	}
w:
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[298])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto ah
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	e = cn
ai:
	if e != 0 {
		goto aj
	}
	f = 329
	goto a
ae:
	b6 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	t = b6
	goto af
ag:
	b7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[304])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aI == 0 {
		goto ak
	}
	b9 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	w = b9
al:
	if w != 0 {
		goto am
	}
	A = d
	B = t
	C = aG
	goto s
ak:
	ca = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	w = ca
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aJ = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aJ != 0 {
		o = aJ
		goto d
	}
	f = 324
	goto a
x:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	a8 = 332
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	z = Fn8663(m, cE, b+68, -2147483647)
	a = m.M
	if z == a7 {
		f = a8
		goto a
	}
	a9 = 0
	Fn8709(m, z, a9, a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		f = a8
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	bc = 332
	if bb != 0 {
		f = bc
		goto a
	}
	bq = bc
	br = z
	goto Z
ah:
	co = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	e = co
	goto ai
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
an:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), H)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	x = 329
	if h == 0 {
		j = e
		k = 0
		l = x
		n = H
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cs = m.G13
	if cr != cs {
		goto ao
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW <= 1073741823 {
		goto ap
	}
	g = h
m:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a0 == 0 {
		goto aq
	}
	cv = m.G1
	cw = m.Env.Py_EnterRecursiveCall(m, cv+14230)
	a = m.M
	if cw != 0 {
		j = e
		k = g
		l = x
		n = H
		goto b
	}
	Z = 0
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, g, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		J = a1
		goto C
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx != 0 {
		j = e
		k = g
		l = x
		n = Z
		goto b
	}
	cy = m.G1
	cz = m.G24
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+53532)
	a = m.M
	j = e
	k = g
	l = x
	n = Z
	goto b
D:
	if 1073741823 < Y {
		g = I
		goto m
	}
	aZ = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		g = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = I
	goto m
ao:
	aY = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if aY != 0 {
		goto ar
	}
	j = e
	k = 0
	l = x
	n = h
	goto b
ap:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	Y = aX
	I = h
	goto D
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = ct
	I = aY
	goto D
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		o = J
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		o = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = J
	goto d
aq:
	aa = 0
	a2 = m.Env.PyObject_Call(m, e, g, aa)
	a = m.M
	if a2 == aa {
		j = e
		k = g
		l = x
		n = aa
		goto b
	}
	J = a2
	goto C
}
func Fn9208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bG = m.Env.PyErr_Format(m, bF, X+68239, b)
	a = m.M
F:
	br = m.G1
	Fn8953(m, br+41831, 638, br+1770)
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
	u = Fn8941(m, B, ae, ad)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 13400
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aj+68239, b+32)
	a = m.M
M:
	j = 639
	k = 0
a:
	bm = m.G1
	Fn8953(m, bm+41831, j, bm+1770)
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
	Fn8953(m, bi+41831, z, bi+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 48845
	cr = m.G17
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a2+68239, b+96)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 78206
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, aR+68239, b+16)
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
	Fn8953(m, aU+41831, 638, aU+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 53738
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, aL+68239, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw + 53738
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, aw+68239, b+64)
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
	d = Fn8941(m, C, ap, aq)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax + 17963
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, ax+68239, b+128)
	a = m.M
	goto d
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 25101
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+68239, b+80)
	a = m.M
	j = 643
	k = d
	goto a
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G27
	b1 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[306])))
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
	x = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[306])))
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
	cw = m.Env.Py_EnterRecursiveCall(m, cv+14230)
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
	m.Env.PyErr_SetString(m, cA, cy+53532)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba + 72703
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, ba+68239, b+112)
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
		m.Env.PyErr_SetString(m, cH, cF+71826)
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
func Fn9253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[307])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 107899
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, G+107279, b)
	a = m.M
a:
	bp = m.G1
	Fn8953(m, bp+90598, 1077, bp+1770)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
p:
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[308])))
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
	bJ = Fn8943(m, y, bI)
	a = m.M
	if bJ != 0 {
		goto B
	}
	aD = 1079
C:
	Fn8944(m, y, j, i, k)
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
	Fn8953(m, bk+90598, x, bk+1770)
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
	bt = Fn9114(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bs+91234, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107899
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, E+107279, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[309])))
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
	Fn8953(m, W+90598, 1079, W+1770)
	a = m.M
	Fn9165(m, y, b+108, b+104, b+100)
	a = m.M
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8942(m, u, b+96, b+92, b+88)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[310])))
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
	bP = Fn8943(m, u, bO)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[311])))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		aA = Y
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[311])))
	aA = bS
T:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8944(m, u, bT, bU, bV)
	a = m.M
	aB = aA
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8912(m, bZ)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8912(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8912(m, b1)
	a = m.M
	Fn8944(m, y, j, i, k)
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
	Fn8944(m, u, b2, b3, b4)
	a = m.M
	aD = 1082
	goto C
R:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8912(m, bW)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8912(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8912(m, bY)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[309])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = 25
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = Fn9168(m, b+64, 3, cA+aL, aM<<(uint(aL)%32)>>31+int32(uint32(aM)>>2)&7)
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[314])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[314])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[314])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[316])))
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
	a3 = Fn9168(m, b+64, 5, cM+cN+35, aX<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(aX)>>(uint(a0)%32))&a1|(a2<<(uint(aY)%32)>>(uint(aZ)%32)+int32(uint32(a2)>>(uint(a0)%32))&a1))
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
	aa = Fn9176(m, B, cG)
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
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bh
	cK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[318])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 89621
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 29282
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, E+107279, c)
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
	Fn8953(m, bf+89546, 1114, bf+1770)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 89621
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 29282
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, H+107279, c+32)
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
	u = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[310])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[319])))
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
	Fn8912(m, e)
	a = m.M
	Fn8912(m, d)
	a = m.M
	a5 = m.G1
	Fn8953(m, a5+89546, f, a5+1770)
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
	bo = Fn9114(m, l3, aj, c+56, Q, c+72, l2, D, bn+89621, Q)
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
	bj = Fn9114(m, l3, aj, c+56, N, c+72, l2, D, bi+89621, N)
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
	v = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[308])))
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
	w = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[320])))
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
	x = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[321])))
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
	y = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[322])))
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
	Fn8986(m, ct, F, F, F)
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
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[323])))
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
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cl = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[324])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 65801
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107899
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+107279, b)
	a = m.M
b:
	aG = m.G1
	Fn10121(m, aG+65697, 454, aG+1036)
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
	Fn10121(m, bx+65697, j, bx+1036)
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
	Fn10223(m, n, b+76, b+72, b+68)
	a = m.M
	b9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[327])))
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
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[325])))
	P = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[326])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[328])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[327])))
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
	m.Env.PyErr_SetString(m, bK, bI+53379)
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
	bE = Fn10222(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, bD+65801, N)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 65801
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, t+107279, b+32)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[329])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[329])))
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
func Fn10644(m *base.Module, l0 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[330])))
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
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[330]))) = l0
	z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[331]))) = z
	K = 0
	if z != 0 {
		goto x
	}
	b = K
	c = 1
a:
	cN = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[330])))
	if bv == 0 {
		goto y
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[331])))
	if b^1|base.B2i32(cP == 0) != 0 {
		J = bv
		goto z
	}
	aa = m.G1
	Fn10654(m, aa+80693, c, aa+2990)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[330])))
	if bw == 0 {
		goto b
	}
	J = bw
z:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[330]))) = 0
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[330])))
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
	m.Env.PyErr_SetString(m, bE, bC+106409)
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
	ah = m.Env.PyImport_AddModuleRef(m, ag+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[332]))) = ah
	if ah == 0 {
		b = K
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[333]))) = aj
	if aj == 0 {
		b = K
		c = 1
		goto a
	}
	ak = 0
	L = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[330])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[332])))
	bH = m.Env.PyObject_SetAttrString(m, bF, L+89047, bG)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O + 80698
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O + 58501
	am = d + 48
	bJ = m.Env.PyOS_snprintf(m, am, int32(200), O+80033, d+al)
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
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[334]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+107899, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[335]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	Q = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+107899, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[336]))) = au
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
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(av+598560+A))))
	aw = bM & 63
	ax = 0
	B = m.Env.PyUnicode_DecodeUTF8(m, av+598704+S, aw, ax)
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
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+598704+ay, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[337]))) = aB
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+1023716+V)))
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
	aG = Fn10645(m, 0, aF+880416, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[338]))) = aG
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[338])))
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
	*(*int32)(unsafe.Add(a, uint32(bO+1023716+A+88))) = C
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[339])))
	if bY == 0 {
		goto L
	}
	W = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[330])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[340])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[341])))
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
	b4 = m.Env.PyDict_GetItemString(m, X, b3+80698)
	a = m.M
	if b4 != 0 {
		goto M
	}
	aK = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[330])))
	b6 = m.Env.PyDict_SetItemString(m, X, aK+80698, b5)
	a = m.M
	if b6 < 0 {
		goto c
	}
M:
	l = m.G1
	Y = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[343]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344]))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[345]))) = l + 1023932
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[346]))) = l + 1023916
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[347]))) = l + 1023912
	b7 = Fn10646(m)
	a = m.M
	if b7 < 0 {
		goto c
	}
	b8 = Fn10647(m)
	a = m.M
	if b8 < 0 {
		goto c
	}
	Z = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b9
	n = 1
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[349])))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[350])))
	s = Fn10648(m, ca, d+48, n, cb, n)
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
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[348])))
	u = Fn10649(m, s, aM)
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[331])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[351])))
	v = Fn10648(m, ch, p, p, p, p)
	a = m.M
	if v == 0 {
		b = n
		c = 3
		goto a
	}
	aT = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[331])))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[351])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[352])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[351])))
	q = Fn10650(m, cm)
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
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[334])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[353])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[354])))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[355])))
	g = Fn10651(m, f, cr, a3, a3, e, cs, ct)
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
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[356])))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[354])))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[331])))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[357])))
	r = Fn10652(m, cu, cv, cw, cx)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[358])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[353])))
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[334])))
	t = Fn10653(m, f, cE, cF, g, e)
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
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[331])))
	cI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[353])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[331])))
	cL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[359])))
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
	m.Env.PyErr_SetString(m, cU, cS+80693)
	a = m.M
	goto b
A:
	bz = 0
	goto B
}
func Fn11040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[360])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 79675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 107899
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, H+107279, b+16)
	a = m.M
b:
	bJ = m.G1
	Fn10833(m, bJ+79606, 218, bJ+3421)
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
	Fn10833(m, bC+79606, bz, bC+3421)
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
	Fn10833(m, by+79606, h, by+3421)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[364])))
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
	Fn10833(m, a7+79606, 223, a7+3421)
	a = m.M
	l = 0
	goto c
j:
	bZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[363])))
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
	an = Fn10840(m, R)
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
	bR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[361])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[362])))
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
	bN = Fn11022(m, l3, l1+l2<<2, b+80, Q, b+76, l2, O, bM+79675, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 79675
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 107899
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+107279, b+48)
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
	w = Fn10825(m, v, av, aw, ax)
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
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[365])))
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
	U = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[366])))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		e = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[366])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[368])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[369])))
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[370])))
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
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[361])))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[371])))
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
	a3 = Fn10840(m, Y)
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
	cx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[372])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[373])))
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
	cD = m.Env.PyErr_Format(m, cC, cA+78280, b)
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
	bm = Fn10825(m, A, bj, bk, bl)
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
func Fn11268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[374])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 51629
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 107899
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, F+107279, b+48)
	a = m.M
c:
	bw = m.G1
	Fn11201(m, bw+51587, 129, bw+1381)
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
	Fn11201(m, bt+51587, 130, bt+1381)
	a = m.M
	q = 0
	goto d
N:
	bK = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[375])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 59937
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, ai+68239, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 59937
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ab+68239, b)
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
	bA = Fn11247(m, l3, l1+l2<<2, b+112, b+108, l2, O, bz+51629, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C + 51629
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C + 107899
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+107279, b+80)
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
	Fn11201(m, bm+51587, o, bm+1381)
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
	Fn11201(m, bl+51587, 133, bl+1381)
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[376])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[377])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[378])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)+64))
	if a1 == 0 {
		goto ac
	}
	cw = m.G1
	cx = m.Env.Py_EnterRecursiveCall(m, cw+14230)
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
	m.Env.PyErr_SetString(m, cB, cz+53532)
	a = m.M
	goto f
j:
	az = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[379])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[380])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[381])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	aM = Fn11198(m, x, aK, aL)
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
	v = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[383])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 59937
	bT = m.G17
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, an+68239, b+32)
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[384])))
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
		bY = Fn11269(m, d, c)
		a = m.M
		H = bY
		goto I
	}
an:
	bZ = Fn11270(m, d, c)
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
	aC = Fn11203(m, T)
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
func Fn11658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	cr = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[387])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29282
	bJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto K
	}
	an = p + 7868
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
	bM = m.Env.PyErr_Format(m, bL, p+107279, b)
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
	Fn11548(m, bw+83997, 114, bw+1690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29282
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, D+107279, b+32)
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
	Fn11548(m, bf+83997, f, bf+1690)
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
	bB = Fn11644(m, l3, l1+l2<<2, b+64, b+96, l2, J, bA+87756)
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
	an = p + 8549
	goto L
M:
	ao = 3
	goto N
O:
	bO = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[388])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[389])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[390])))
	V = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[391])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[390])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[392])))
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
	j = Fn11570(m, s, aK, aL)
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
	aB = Fn11571(m, V)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[397])))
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
	aF = Fn11571(m, W)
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
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[393])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[394])))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[395])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[390])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[396])))
	h = Fn11544(m, t+897732, cg, ch, ci, cj)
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
func Fn12159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	cW = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[399])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 18513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 29282
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, S+107279, b)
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
	Fn11890(m, b8+18488, 407, b8+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 18513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29282
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Z+107279, b+32)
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[400])))
	aR = Fn12160(m, k, co)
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
	Fn11849(m, u)
	a = m.M
	Fn11849(m, z)
	a = m.M
	Fn11849(m, w)
	a = m.M
	Fn11849(m, y)
	a = m.M
	Fn11849(m, v)
	a = m.M
	Fn11849(m, A)
	a = m.M
	bX = m.G1
	Fn11890(m, bX+18488, x, bX+1278)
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
	ch = Fn12076(m, l3, aH, b+56, b+72, l2, R, cg+18513)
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
	cc = Fn12076(m, l3, aH, b+56, b+72, l2, R, cb+18513)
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
	bu = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[401])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[402])))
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
	bh = Fn12121(m, k, n)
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
	aj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[403])))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		g = aj
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[403])))
	g = cr
ad:
	r = 410
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[404])))
	e = Fn11885(m, ct)
	a = m.M
	if e == 0 {
		V = g
		W = r
		goto h
	}
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[401])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[405])))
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
	E = Fn11883(m, D, a3, a4)
	a = m.M
	Fn11849(m, am)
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
	Fn11924(m, E, F, F, F)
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
	an = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[406])))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		f = an
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[406])))
	f = cG
ao:
	s = 413
	I = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[404])))
	d = Fn11885(m, cI)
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
	N = Fn11883(m, L, bD, bE)
	a = m.M
	Fn11849(m, ar)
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
	Fn11924(m, N, O, O, O)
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
func Fn12243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, by, c, bz, S, T, ae, bA, bB, u, G, bC, bD, bE, H, af int32
	var w, ag, I, ah, bF, ai, aj, z, bG, J, bH, bI, bJ, ak, al, U int32
	var bK, am, an, ao, ap, aq, ar, b, as, bL, K, bM, at, bN, au, bO int32
	var bP, o, av, aw, bQ, ax, bR, ay, bS, bT, i, az, aA, aB, L, aC int32
	var bU, aD, aE, x, bV, bW, aF, aG, aH, aI, r, aJ, aK, bX, A, bY int32
	var bZ, b0, b1, b2, l, aL, aM, aN, aO, b3, b4, V, b5, b6, b7, B int32
	var N, aP, aQ, aR, b8, b9, W, aS, d, aT, aU, ca, cb, cc, cd, aV int32
	var aW, aX, v, aY, ce, aZ, X, cf, a0, cg, ch, p, a1, O, ci, a2 int32
	var cj, a3, ck, cl, j, a4, a5, a6, P, a7, cm, a8, a9, y, cn, co int32
	var ba, bb, bc, bd, s, be, bf, cp, C, cq, cr, cs, ct, cu, q, bg int32
	var bh, bi, bj, cv, cw, Y, cx, cy, cz, D, Q, bk, bl, bm, cA, cB int32
	var bn, t, bo, bp, bq, E, Z, aa, ab, ac, e, f, g, h, br, k int32
	var n, bs, bt, R, bu, bv, F int32
	var cC, bw, bx int64
	_, _, _, _, _, _, _ = bE, bG, bJ, bV, b9, cn, cB
	ad = 0
	by = m.G0
	c = by - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	bz = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cC
	if l3 == ad {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 63939
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 107899
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, J+107279, c)
	a = m.M
c:
	ar = m.G1
	Fn11890(m, ar+63916, 1070, ar+1278)
	a = m.M
	F = 0
d:
	m.G0 = c + 80
	return F
b:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if R == 0 {
		F = k
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		F = k
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = k
	goto d
a:
	Fn11849(m, f)
	a = m.M
	Fn11849(m, g)
	a = m.M
	br = m.G1
	Fn11890(m, br+63916, h, br+1278)
	a = m.M
	k = 0
	n = e
	goto b
e:
	e = aa
	f = ab
	g = 0
	h = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		K = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = bL
C:
	bM = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[410])))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if au == 0 {
		goto D
	}
	bO = m.T0[au].(func(*base.Module, int32, int32) int32)(m, K, at)
	a = m.M
	o = bO
E:
	av = 1081
	if o != 0 {
		goto F
	}
	aw = 0
	e = b
	f = aw
	g = aw
	h = av
	goto a
m:
	U = 0
	bK = *(*int32)(unsafe.Add(a, uint32(I)+152))
	am = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, I, U)
	a = m.M
	if am != 0 {
		b = am
		goto l
	}
	an = 1070
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		aa = ao
		ab = U
		ac = an
		goto e
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	aa = aq
	ab = U
	ac = an
	goto e
G:
	if u == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
f:
	ag = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[408])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[409])))
	if ah < 1 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bF != 12 {
		goto m
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[409]))) = aj
	z = *(*int32)(unsafe.Add(a, uint32(ai+1033060+aj<<2)+4072))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	bG = m.Env.PyObject_Init(m, z, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	b = z
	goto l
i:
	if l2 != 1 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	w = H
	goto f
j:
	bA = m.G1
	bB = Fn12076(m, l3, l1+l2<<2, c+64, c+76, l2, S, bA+63939)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bB < 0 {
		goto G
	}
	if l2 != 0 {
		w = u
		goto f
	}
	if u != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 63939
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 107899
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, G+107279, c+32)
	a = m.M
	goto c
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	goto j
D:
	bP = m.Env.PyObject_GetAttr(m, K, at)
	a = m.M
	o = bP
	goto E
F:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[411])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto J
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, ax)
	a = m.M
	i = bS
K:
	if i == 0 {
		aa = b
		ab = o
		ac = av
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[412])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[413])))
	if aC < 1 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bU != 20 {
		goto o
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[413]))) = aE
	x = *(*int32)(unsafe.Add(a, uint32(aD+1033060+aE<<2)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(x))) = bw
	bV = m.Env.PyObject_Init(m, x, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	r = x
L:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 1
M:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
N:
	bX = m.G2
	A = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[414])))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[415])))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[416])))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[417])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[418])))
	l = Fn12095(m, bY, bX+6829, bZ, r, b0, b1, b2)
	a = m.M
	if l == 0 {
		B = r
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(b4)
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = V
	if b3 == V {
		goto O
	}
	b5 = m.G1
	b6 = m.G34
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+58699)
	a = m.M
	e = b
	f = l
	g = V
	h = 1079
	goto a
J:
	bT = m.Env.PyObject_GetAttr(m, o, ax)
	a = m.M
	i = bT
	goto K
O:
	b8 = m.G5
	b9 = Fn11906(m, l, b8, c+64)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(W)
	aS = 1079
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == W {
		e = b
		f = l
		g = W
		h = aS
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ca = m.G26
	if d == ca {
		goto s
	}
	cb = m.G14
	if d == cb {
		goto s
	}
	cc = m.G5
	if d != cc {
		goto P
	}
s:
	cd = m.G26
	aX = base.B2i32(d == cd)
Q:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto R
	}
	if 1073741823 < v {
		goto t
	}
	aY = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ce = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[410])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a0 == 0 {
		goto S
	}
	cg = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, X, aZ)
	a = m.M
	p = cg
T:
	a1 = 1084
	O = 0
	if p != 0 {
		goto U
	}
	e = b
	f = 0
	g = O
	h = a1
	goto a
g:
	N = 1079
	aP = m.G1
	Fn11890(m, aP+36205, N, aP+1278)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ <= 1073741823 {
		goto V
	}
	e = b
	f = 0
	g = i
	h = N
	goto a
o:
	bW = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		r = aF
		goto L
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		B = aG
		goto g
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	B = aI
	goto g
V:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		e = b
		f = 0
		g = i
		h = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = b
	f = 0
	g = i
	h = N
	goto a
P:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aV <= aW {
		aX = aW
		goto Q
	}
	e = b
	f = aV
	g = d
	h = aS
	goto a
u:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	k = Z
	n = b
	goto b
U:
	ci = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[420])))
	cj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a3 == 0 {
		goto W
	}
	ck = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, p, a2)
	a = m.M
	j = ck
X:
	if j != 0 {
		goto Y
	}
	e = b
	f = 0
	g = p
	h = a1
	goto a
R:
	if 1073741823 < v {
		k = d
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		k = d
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		Z = d
		goto u
	}
	k = d
	n = b
	goto b
S:
	ch = m.Env.PyObject_GetAttr(m, X, aZ)
	a = m.M
	p = ch
	goto T
W:
	cl = m.Env.PyObject_GetAttr(m, p, a2)
	a = m.M
	j = cl
	goto X
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	a6 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[421])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[422])))
	if a7 < 1 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cm != 20 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[422]))) = a9
	y = *(*int32)(unsafe.Add(a, uint32(a8+1033060+a9<<2)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(y))) = bx
	cn = m.Env.PyObject_Init(m, y, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	s = y
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < be {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + 1
ab:
	cp = m.G2
	C = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[414])))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[424])))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[416])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[417])))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[418])))
	q = Fn12095(m, cq, cp+6830, cr, s, cs, ct, cu)
	a = m.M
	if q == 0 {
		D = s
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+60)))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(cw)
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	if cv == Y {
		goto ac
	}
	cx = m.G1
	cy = m.G34
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+58699)
	a = m.M
	bo = Y
ad:
	e = b
	f = bo
	g = q
	h = 1082
	goto a
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		k = t
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	if E == 1073741823 {
		k = t
		n = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	if E != 0 {
		k = t
		n = b
		goto b
	}
	Z = t
	goto u
ac:
	cA = m.G5
	cB = Fn11906(m, q, cA, c+64)
	a = m.M
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(bn)
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if t != 0 {
		goto ae
	}
	bo = bn
	goto ad
h:
	Q = 1082
	bk = m.G1
	Fn11890(m, bk+36205, Q, bk+1278)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		e = b
		f = j
		g = O
		h = Q
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		e = b
		f = j
		g = O
		h = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = b
	f = j
	g = O
	h = Q
	goto a
w:
	co = *(*int32)(unsafe.Add(a, uint32(P)+152))
	ba = m.T0[co].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if ba != 0 {
		s = ba
		goto Z
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		D = bb
		goto h
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	D = bd
	goto h
}
func Fn12297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	cU = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[426])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 9593
	b9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aI = v + 7868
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
	aK = v + 29282
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+107279, b)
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
	Fn11890(m, aN+9537, 1835, aN+1278)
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
	Fn11890(m, bI+9537, i, bI+1278)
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
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[405])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[427])))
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
	bW = Fn12076(m, l3, l1+l2<<2, b+64, b+56, l2, X, bV+9593)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 9593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107899
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, F+107279, b+32)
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
	aI = v + 8549
	goto O
P:
	aJ = 1
	goto Q
R:
	aK = v + 107899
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
	a0 = Fn12121(m, c, n)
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	a3 = 1853
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	x = Fn11883(m, ct, b+68, -2147483647)
	a = m.M
	if x == ae {
		y = a3
		z = c
		A = ae
		goto b
	}
	L = 0
	Fn11924(m, x, L, L, L)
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
	ag = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[429])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[430])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[432])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[433])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[434])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[435])))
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
func Fn12421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c4 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[436])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 89621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 107899
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, W+107279, b)
	a = m.M
b:
	b6 = m.G1
	Fn12358(m, b6+89616, 389, b6+3254)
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
	Fn12358(m, b1+89616, ad, b1+3254)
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
	Fn12358(m, bT+89616, e, bT+3254)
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
	m.Env.PyErr_SetString(m, c3, c1+59415)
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[437])))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cM = m.G33
	if cL == cM {
		f = aa
		goto O
	}
	bg = Fn12422(m, aa, cK)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[437])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cQ = m.G33
	if cP == cQ {
		j = ab
		goto P
	}
	bk = Fn12422(m, ab, cO)
	a = m.M
	if bk == 0 {
		goto v
	}
	j = bk
P:
	as = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[439])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(as+699808+au<<2)))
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
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[440])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[441])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	aN = 391
	cu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[443])))
	ak = 0
	l = Fn12353(m, cu, b+64, 1, ak, ak)
	a = m.M
	if l == ak {
		e = aN
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[442])))
	c = Fn12354(m, l, cw)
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
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[446])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[444])))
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
	ca = Fn12398(m, l3, l1+l2<<2, b+64, ah, b+52, l2, af, b9+89621, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 89621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107899
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, U+107279, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[447])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		P = c
		Q = ao
		R = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[447])))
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
	bb = Fn12360(m, ap)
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
	B = Fn12357(m, c0, b+60, -2147483647, bI)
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
	Fn12420(m, B)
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
